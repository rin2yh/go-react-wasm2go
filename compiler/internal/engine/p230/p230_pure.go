package p230

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p229"
	"unsafe"
)

func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, aD, b, E, r, F, aE, aF, s, c, g, aG, h, t, aH, G int32
	var H, I, aI, aJ, aK, J, aL, K, u, aM, aN, aO, L, i, aP, j int32
	var v, aQ, N, O, P, aR, aS, Q, k, aT, l, w, aU, R, S, T int32
	var aV, x, aW, aX, aY, aZ, a0, U, V, a1, a2, W, y, z, f, X int32
	var a3, a4, Y, a5, Z, a6, aa, ab, e, ac, a7, a8, a9, ba, ad, ae int32
	var n, bb, o, A, bc, af, ag, ah, bd, be, bf, bg, bh, bi, ai, aj int32
	var B, ak, al, bj, C, bk, bl, bm int32
	var d, bn, bo, bp, bq, am, an, br, bs, ao, bt, ap, aq, bu, bv, bw int64
	var bx, by, bz, bA, bB, p, bC, bD, bE, bF, bG, bH, ar, as, bI, bJ int64
	var bK, bL, bM, bN, at, au, av, aw, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var q, bW, bX, bY, bZ, ax, ay, b0, b1, b2, b3, az, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, aA int64
	var cg, ch, ci, aB, aC, cj, ck, cl, cm, cn, co float64
	_, _, _ = a2, a3, a9
	D = 0
	aD = m.G0
	b = aD - 2800
	m.G0 = b
	E = -1
	r = D
	F = D
n:
	if E == 1 {
		e = r
		ac = F
		goto e
	}
	if 33030144 <= uint32(b+736) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+736)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = r
	Fn8678(m, b+736)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto o
	}
	g = s
p:
	if g == 0 {
		h = s
		goto q
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aG
q:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(t)>>16) != h {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aH
	H = t & 65535
	I = H << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	ch = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = ch
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn9881(m, b+704, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	J = c + aK
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(J)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	ci = *(*float64)(unsafe.Add(a, uint32(J)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	Fn10157(m, b+672, b+320, 245976, 3141960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aq != 1 {
		goto s
	}
	if ap != 1 {
		goto b
	}
	if base.F64_ne(aB, aC) != 0 {
		goto b
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn9881(m, l0, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	m.G0 = b + 2800
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bm != 2 {
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto h
a:
	bi = int32(m.ExcTag)
	cd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bi == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
e:
	if ac != 0 {
		goto x
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+472, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = a8
y:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = ad + -1
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto z
	}
	n = ae
A:
	if n == 0 {
		o = ae
		goto B
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bb
B:
	if o == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != o {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	af = e + bc
	ag = A & 65535
	ah = ag << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	co = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = co
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	if base.I32_wrap_i64(az) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
o:
	g = base.I32_trunc_sat_f64_u(cg)
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	Fn9162(m, b+568, b+368, 264592, 3141888)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto r
b:
	L = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto E
	}
	i = L
F:
	if i == 0 {
		j = L
		goto G
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
G:
	if j == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(v)>>16) != j {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aQ
	O = v & 65535
	P = O << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	ck = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = ck
H:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn10157(m, b+624, b+192, 263232, 3142104)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	Q = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto I
	}
	k = Q
J:
	if k == 0 {
		l = Q
		goto K
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aT
K:
	if l == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(w)>>16) != l {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aU
	S = w & 65535
	T = S << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	cm = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = cm
L:
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	x = Fn10106(m, 0, 2)
	a = m.M
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9878(m, b+520, b+160, b+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	Fn10112(m, x, 0, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aX != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
s:
	K = base.I32_wrap_i64(ap)
	u = base.I32_wrap_i64(aq)
	if u&-129 != 67 {
		goto N
	}
	if K&-129 == 67 {
		goto O
	}
N:
	if u != K {
		goto b
	}
	if u != 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	aM = Fn10146(m, b+304, b+288)
	a = m.M
	if aM != 0 {
		goto b
	}
	goto c
P:
	if base.I32_trunc_sat_f64_u(aB) != base.I32_trunc_sat_f64_u(aC) {
		goto b
	}
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	aN = Fn10130(m, b+272, b+256)
	a = m.M
	if aN != 0 {
		goto c
	}
	goto b
E:
	i = base.I32_trunc_sat_f64_u(cj)
	goto F
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	Fn9162(m, b+552, b+208, 245536, 3142032)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto H
I:
	k = base.I32_trunc_sat_f64_u(cl)
	goto J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	Fn9162(m, b+536, b+176, 245536, 3142176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	Fn9166(m, b+488, b+112, 263232, b+96, 3142248, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = V
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if U < a1 {
		Z = V
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	a2 = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if W <= y {
		X = y
		goto Q
	}
	z = y
R:
	if z != 0 {
		goto S
	}
	f = 8
T:
	if f < W {
		z = f
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = f
	X = f
Q:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn8674(m, a4, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	if Y != 0 {
		goto U
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = a6 + Z*164 + -164
	ab = b + 388
	if ab == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	e = c
	ac = 0
	goto e
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = a5
	goto l
S:
	f = z << 1
	goto T
V:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 1
	ad = ba
	goto y
z:
	n = base.I32_trunc_sat_f64_u(cn)
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	Fn9162(m, b+424, b+48, 245536, 3142320)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	Fn9166(m, b+408, b+32, 263232, b+16, 3142392, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	bg = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bg != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	Fn10015(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
v:
	ai = int32(cd)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 388
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al == 0 {
		goto m
	}
	if ak == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if bj == ak {
		goto W
	}
	C = 0
X:
	if C != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(b)+2796))
		E = C
		r = bk
		F = aj
		goto n
	}
	Fn66(m, B, aj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	C = al
	goto X
u:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto h
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, V, s, c, e, W, f, o, X, t, u, v, Y, Z int32
	var aa, ab, ac, ad, ae, af, w, g, ag, h, p, ah, x, y, z, ai int32
	var A, aj, ak, al, am, an, ao, B, i, ap, j, q, aq, C, D, E int32
	var ar, F, as, at, au, av, G, k, aw, l, r, ax, H, I, J, ay int32
	var n, az, aA, K, aB, aC, aD, aE, aF, aG, aH int32
	var d, aI, aJ, aK, aL, L, N, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, O, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, P, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, Q, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, R int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, S float64
	T = m.G0
	b = T - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+784)) < 131073 {
		goto c
	}
	Fn8678(m, b+784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto h
	}
	e = s
i:
	if e == 0 {
		f = s
		goto j
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
j:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + X
	u = o & 65535
	v = u << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	cc = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cc
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	Fn9881(m, b+768, b+576, b+560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	aa = Fn10129(m, b+544, 143552, 5)
	a = m.M
	if aa != 0 {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	ab = Fn10129(m, b+528, 143568, 11)
	a = m.M
	if ab == 0 {
		goto m
	}
l:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	Fn10157(m, b+752, b+512, 97528, 3422400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	ad = Fn10129(m, b+496, 97744, 12)
	a = m.M
	if ad != 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	Fn10157(m, b+736, b+480, 97528, 3422472)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	af = Fn10129(m, b+464, 104040, 13)
	a = m.M
	if af == 0 {
		goto b
	}
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	w = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
q:
	if h == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(p)>>16) != h {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ah
	y = p & 65535
	z = y << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	ce = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ce
r:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	A = c + l1
	cf = *(*float64)(unsafe.Add(a, uint32(A)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cf
	O = int64(*(*uint8)(unsafe.Add(a, uint32(A)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	Fn10157(m, b+672, b+432, 238288, 3422616)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	Fn10157(m, b+656, b+416, 128032, 3422688)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	Fn10157(m, b+640, b+400, 128016, 3422760)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn9876(m, b+624, b+384, b+368, b+352, b+336)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	G = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto s
	}
	k = G
t:
	if k == 0 {
		l = G
		goto u
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
u:
	if l == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[13])))
	if int32(uint32(r)>>16) != l {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + ax
	I = r & 65535
	J = I << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	ck = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ck
v:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bR
	Fn9120(m, b+704, 2)
	a = m.M
	cl = *(*float64)(unsafe.Add(a, uint32(b)+704))
	n = c + base.I32_trunc_sat_f64_u(cl)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4682107539163185152
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aA)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if K != 0 {
		goto w
	}
	aB = Fn10115(m, 295016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aB)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	Fn9394(m, b+624, b+144, 2221872, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
x:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	aD = Fn10129(m, b+112, 123776, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	if aD != 0 {
		goto y
	}
	S = float64(8201)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = S
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn9933(m, b+624, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF != 0 {
		goto A
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(cb)
	goto i
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	Fn9162(m, b+624, b+592, 269624, 3422328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
m:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	Fn10157(m, b+752, b+320, 97528, 3422832)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	ao = Fn10129(m, b+304, 104024, 11)
	a = m.M
	if ao == 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	B = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if br == 7 {
		goto B
	}
	i = B
C:
	if i == 0 {
		j = B
		goto D
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
D:
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(q)>>16) != j {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aq
	D = q & 65535
	E = D << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bs
	ch = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ch
E:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	F = c + l1
	ci = *(*float64)(unsafe.Add(a, uint32(F)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ci
	P = int64(*(*uint8)(unsafe.Add(a, uint32(F)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	Fn10157(m, b+672, b+272, 237912, 3422976)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	Fn10157(m, b+656, b+256, 128032, 3423048)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	Fn10157(m, b+640, b+240, 128016, 3423120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	Fn9876(m, b+624, b+224, b+208, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
o:
	g = base.I32_trunc_sat_f64_u(cd)
	goto p
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	Fn9162(m, b+624, b+448, 245448, 3422544)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
B:
	i = base.I32_trunc_sat_f64_u(cg)
	goto C
g:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	Fn9162(m, b+624, b+288, 245448, 3422904)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto E
s:
	k = base.I32_trunc_sat_f64_u(cj)
	goto t
f:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	Fn9162(m, b+624, b+160, 270008, 3423192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(K)
	goto x
y:
	S = float64(5)
	goto z
A:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	Fn9166(m, b+624, b+16, 111736, b, 3423264, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2832
	return
}
func Fn240(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ah, a, ai, aj, c, d, ak, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var f, aW float64
	var g, aX, h, i, aY, aZ, a0, a1, j, k, l, a2, a3, a4, n, o int64
	var p, a5, a6, a7, q, r, s, a8, a9, ba, t, u, v, bb, bc, bd int64
	var w, x, y, be, bf, bg, z, A, B, bh, bi, bj, C, D, E, bk int64
	var bl, bm, F, G, H, bn, bo, bp, I, J, K, bq, br, bs, L, N int64
	var O, bt, bu, bv, P, Q, R, bw, bx, by, S, T, U, bz, bA, bB int64
	var V, W, X, bC, bD, bE, Y, Z, aa, bF, bG, bH, ab, ac, ad, bI int64
	var bJ, bK, ae, af, ag, bL, bM, bN, bO int64
	ah = m.G0
	a = ah - 3456
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ai-(a+1408)) < 131073 {
		goto b
	}
	Fn8678(m, a+1408)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[16]))
	d = Fn10114(m, l1, 1)
	b = m.M
	ak = Fn10113(m, c+5221, d)
	b = m.M
	f = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aX
	Fn10157(m, a+1376, a+816, 376, 5465472)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + an
	ao = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(ao)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = h
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a1
	Fn9136(m, a+1344, a+800, a+784, a+768, am)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn10113(m, c+5222, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(aq)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	k = 4681419794640011264
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a4
	Fn9430(m, a+1344, a+752, a+736, a+720)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn10113(m, c+5223, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(as)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = n
	o = 4694391489227128832
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a7
	Fn9430(m, a+1344, a+704, a+688, a+672)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn10113(m, c+5224, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(au)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = q
	r = 4694391626666082304
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	Fn9430(m, a+1344, a+656, a+640, a+624)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn10113(m, c+5225, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(aw)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = t
	u = 4694391764105035776
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bd
	Fn9430(m, a+1344, a+608, a+592, a+576)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn10113(m, c+5226, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(ay)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = w
	x = 4694391901543989248
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = y
	be = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bg
	Fn9430(m, a+1344, a+560, a+544, a+528)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn10113(m, c+5227, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(aA)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = z
	A = 4688680282235076608
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	Fn9430(m, a+1344, a+512, a+496, a+480)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn10113(m, c+5228, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(aC)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = C
	D = 4688680557112983552
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	Fn9430(m, a+1344, a+464, a+448, a+432)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn10113(m, c+5229, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(aE)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	G = 4694392038982942720
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = H
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bp
	Fn9430(m, a+1344, a+416, a+400, a+384)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn10113(m, c+5230, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(aG)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	J = 4693982264743165952
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = K
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bs
	Fn9430(m, a+1344, a+368, a+352, a+336)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn10113(m, c+5231, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aI)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = L
	N = 4693374509690912768
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bv
	Fn9430(m, a+1344, a+320, a+304, a+288)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn10113(m, c+5232, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(aK)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = P
	Q = 4688349191796162560
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = R
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = by
	Fn9430(m, a+1344, a+272, a+256, a+240)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn10113(m, c+5233, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aM)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = S
	T = 4694392176421896192
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bB
	Fn9430(m, a+1344, a+224, a+208, a+192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, c+5234, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(aO)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	W = 4686831865749831680
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bE
	Fn9430(m, a+1344, a+176, a+160, a+144)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn10113(m, c+5235, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(aQ)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	Z = 4694306002198069248
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aa
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bH
	Fn9430(m, a+1344, a+128, a+112, a+96)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn10113(m, c+5236, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(aS)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ab
	ac = 4694392313860849664
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bK
	Fn9430(m, a+1344, a+80, a+64, a+48)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn10113(m, c+5237, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(aU)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ae
	af = 4693374647129866240
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ag
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn9430(m, a+1344, a+32, a+16, a)
	b = m.M
	aV = m.ExcPending
	if aV == 0 {
		bO = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bO
		aW = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = aW
		m.G0 = a + 3456
		return
	}
a:
	return
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ao, a, ap, aq, ar, as, at, t, au, av, aw, u, ax, ay, az, v int32
	var w, aA, aB, e, g, aC, aD, x, y, j, h, aE, aF, aG, aH, d int32
	var z, aI, i, aJ, aK, A, aL, aM, B, aN, aO, C, aP int32
	var c, D, aQ, aR, E, F, aS, aT, G, aU, aV, H, I, aW, aX, k int64
	var aY, J, K, aZ, a0, a1, a2, a3, a4, L, N, a5, a6, l, a7, O int64
	var P, a8, a9, ba, bb, bc, bd, n, be, bf, bg, bh, bi, bj, Q, bk int64
	var bl, bm, bn, bo, R, bp, bq, S, T, U, br, bs, bt, bu, bv, bw int64
	var bx, by, V, W, X, bz, bA, bB, bC, bD, bE, bF, bG, Y, Z, bH int64
	var bI, aa, bJ, bK, bL, bM, ab, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, ac, ad, bW, bX, ae, af, bY, bZ, ag, o, ah, ai, aj, f float64
	var p, q, ak, r, al, am, s, an, b0, b1, b2 float64
	ao = m.G0
	a = ao - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ap-(a+848)) < 131073 {
		goto b
	}
	Fn8678(m, a+848)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	c = 0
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
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	Fn9878(m, a+832, a+528, a+512)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if base.I32_wrap_i64(E) != 4 {
		goto c
	}
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = F
	aS = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aT
	G = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = F
	Fn9070(m, a+816, 3, a+480, a+464)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ad = bU
d:
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = H
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = I
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = I
	Fn9878(m, a+688, a+448, a+432)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = k
	aY = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aY
	if base.I32_wrap_i64(k) != 4 {
		goto e
	}
	J = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = K
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = K
	Fn9070(m, a+688, 3, a+400, a+384)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a2
	bW = *(*float64)(unsafe.Add(b, uint32(a)+816))
	af = bW
f:
	L = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = L
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	a5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	Fn9878(m, a+688, a+368, a+352)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = l
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a7
	if base.I32_wrap_i64(l) != 4 {
		goto g
	}
	O = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = O
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = P
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	Fn9070(m, a+688, 3, a+320, a+304)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bb
	bY = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ag = bY
h:
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = n
	o = float64(1)
	ah = base.F64_sub(o, af)
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = ah
	ai = base.F64_sub(o, ag)
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = ai
	aj = base.F64_sub(o, ad)
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aj
	w = 0
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	aB = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	e = Fn10049(m, aB, 72)
	b = m.M
	g = aA + e
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 3
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(g))) = w
	be = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bf
	Fn10109(m, e, w, a+288)
	b = m.M
	bg = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bh
	Fn10109(m, e, 1, a+272)
	b = m.M
	bi = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	Fn10109(m, e, 2, a+256)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 3
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(e)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Q
	bk = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bk
	Fn8762(m, a+688, a+240)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	f = *(*float64)(unsafe.Add(b, uint32(a)+688))
	p = base.F64_sub(float64(1), f)
	q = base.F64_div(base.F64_sub(aj, f), p)
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = q
	ak = float64(0)
	if base.F64_gt(q, ak)|base.F64_lt(q, ak) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 0
i:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	r = base.F64_div(base.F64_sub(ah, f), p)
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = r
	al = float64(0)
	if base.F64_gt(r, al)|base.F64_lt(r, al) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 0
j:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bo
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = R
	am = base.F64_sub(ai, f)
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = am
	s = base.F64_div(am, p)
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = s
	an = float64(0)
	if base.F64_gt(s, an)|base.F64_lt(s, an) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 0
k:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	aD = 4
	x = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[19]))))
	j = x * 12
	h = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[20])))
	aE = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[21])))
	if uint32(aE) <= uint32(h) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[20]))) = h + y
	aF = *(*int32)(unsafe.Add(b, _consts[22]))
	aG = 72
	*(*uint8)(unsafe.Add(b, uint32(aF+int32(uint32(h)>>4)))) = uint8(aG)
	d = h
m:
	z = 0
	aI = *(*int32)(unsafe.Add(b, _consts[1]))
	i = aI + d
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = aD
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(i))) = z
	S = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if base.I32_wrap_i64(S) != 4 {
		goto n
	}
	T = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = U
	br = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	Fn9070(m, a+688, 2, a+208, a+192)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bu
o:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = by
	Fn10112(m, d, 0, a+176)
	b = m.M
	V = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if base.I32_wrap_i64(V) != 4 {
		goto p
	}
	W = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = X
	bz = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Fn9070(m, a+688, 2, a+144, a+128)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bC
q:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bG
	Fn10112(m, d, 1, a+112)
	b = m.M
	Y = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if base.I32_wrap_i64(Y) != 4 {
		goto r
	}
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = Z
	bH = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	aa = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	Fn9070(m, a+752, 2, a+80, a+64)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bM
	Fn10112(m, d, 2, a+48)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_mul(f, float64(100))
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	bN = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bN
	Fn10112(m, d, 3, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(d)
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aP == 0 {
		goto t
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bR
	Fn10004(m, l0, a+16, a)
	b = m.M
u:
	m.G0 = a + 2896
	return
a:
	return
c:
	if E == 1 {
		t = a + 832
		goto v
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aV
	Fn9067(m, a+688, a+496)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = a + 688
v:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	bV = *(*float64)(unsafe.Add(b, uint32(t)))
	ac = base.F64_div(bV, float64(255))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = ac
	ad = ac
	goto d
e:
	if k == 1 {
		u = a + 832
		goto w
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a4
	Fn9067(m, a+688, a+416)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = a + 688
w:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	bX = *(*float64)(unsafe.Add(b, uint32(u)))
	ae = base.F64_div(bX, float64(255))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = ae
	af = ae
	goto f
g:
	if l == 1 {
		v = a + 832
		goto x
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bd
	Fn9067(m, a+688, a+336)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = a + 688
x:
	bZ = *(*float64)(unsafe.Add(b, uint32(v)))
	ag = base.F64_div(bZ, float64(255))
	goto h
l:
	aH = Fn10019(m, y, 72)
	b = m.M
	d = aH
	goto m
n:
	if S == 1 {
		A = a + 800
		goto y
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bw
	Fn9067(m, a+688, a+224)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	A = a + 688
y:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	b0 = *(*float64)(unsafe.Add(b, uint32(A)))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_mul(b0, float64(100))
	goto o
p:
	if V == 1 {
		B = a + 784
		goto z
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bE
	Fn9067(m, a+688, a+160)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	B = a + 688
z:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	b1 = *(*float64)(unsafe.Add(b, uint32(B)))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_mul(b1, float64(100))
	goto q
r:
	if Y == 1 {
		C = a + 768
		goto A
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bK
	Fn9067(m, a+688, a+96)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = a + 688
A:
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	b2 = *(*float64)(unsafe.Add(b, uint32(C)))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_mul(b2, float64(100))
	goto s
t:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bT
	goto u
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, b, am, an, ao, r, d, e, ap, f, n, aq, s, t, u, ar int32
	var as, at, au, v, g, av, h, o, aw, w, x, y, ax, ay, az, aA int32
	var z, i, aB, j, p, aC, A, B, C, aD, aE, aF, aG, D, k, aH int32
	var l, q, aI, E, F, G, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var H, aT, aU, aV, aW, aX int32
	var c, aY, aZ, a0, a1, I, J, a2, a3, K, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, L, N, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, O, P int64
	var bm, bn, Q, R, bo, bp, bq, br, bs, bt, S, bu, bv, bw, bx, by int64
	var bz, T, U, bA, bB, V, W, bC, bD, bE, bF, bG, bH, X, bI, bJ int64
	var Y, bK, bL, Z, aa, bM, bN, ab, bO, bP, ac, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, ad, ae, b7, b8, b9, ca, af, ag, cb, cc, ah, ai, aj, ak float64
	var cd float64
	al = m.G0
	b = al - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ao != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4665805630013964288
n:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto o
	}
	e = r
p:
	if e == 0 {
		f = r
		goto q
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ap
q:
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != f {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	s = d + aq
	t = n & 65535
	u = t << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aZ
	b6 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b6
r:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	Fn10157(m, b+720, b+528, 97528, 3446592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	Fn1479(m, b+2800, b+512)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(K+-1) {
		goto s
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
h:
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(X+-1) {
		goto t
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l5)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto d
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto u
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9166(m, b+704, b+16, 111736, b, 3447096, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2816
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(b5)
	goto p
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	Fn9162(m, b+2800, b+544, 245536, 3446520)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto r
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	Fn10155(m, b+688, b+160, 245448, 3447168, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = d + l1
	cd = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cd
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	Fn10157(m, b+624, b+144, 236136, 3447240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	Fn10155(m, b+608, b+128, 245536, 3447312, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	Fn10157(m, b+592, b+112, 262944, 3447384)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	Fn9876(m, b+560, b+96, b+80, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	Fn10015(m, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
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
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	v = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto v
	}
	g = v
w:
	if g == 0 {
		h = v
		goto x
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = av
x:
	if h == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(o)>>16) != h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	w = d + aw
	x = o & 65535
	y = x << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a9
	b8 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b8
y:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	Fn9881(m, b+672, b+464, b+448)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if az == 0 {
		goto z
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	Fn9166(m, b+656, b+432, 111736, b+416, 3446736, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto A
	}
	i = z
B:
	if i == 0 {
		j = z
		goto C
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aB
C:
	if j == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(p)>>16) != j {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	A = d + aC
	B = p & 65535
	C = B << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bj
	ca = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ca
D:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	Fn10157(m, b+2800, b+384, 111736, 3446880)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = R
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	bs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	Fn9876(m, b+2800, b+368, b+352, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(S+-1) {
		goto E
	}
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto l
	}
	goto c
s:
	if K == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	au = Fn10003(m, b+496)
	a = m.M
	if au == 0 {
		goto h
	}
	goto g
v:
	g = base.I32_trunc_sat_f64_u(b7)
	goto w
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	Fn9162(m, b+2800, b+480, 269720, 3446664)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = base.I32_trunc_sat_f64_u(b9)
	goto B
k:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn9162(m, b+2800, b+400, 270152, 3446808)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto D
l:
	D = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto F
	}
	k = D
G:
	if k == 0 {
		l = D
		goto H
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aH
H:
	if l == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[26])))
	if int32(uint32(q)>>16) != l {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	E = d + aI
	F = q & 65535
	G = F << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bx
	cc = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = cc
I:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	Fn10157(m, b+2800, b+272, 111736, 3447024)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	Fn9876(m, b+2800, b+256, b+240, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
E:
	if S == 0 {
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	aG = Fn10003(m, b+304)
	a = m.M
	if aG == 0 {
		goto c
	}
	goto l
F:
	k = base.I32_trunc_sat_f64_u(cb)
	goto G
m:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	Fn9162(m, b+2800, b+288, 270184, 3446952)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto I
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(Y+-1) {
		goto J
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto b
	}
	goto i
t:
	if X == 0 {
		goto d
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	aN = Fn10003(m, b+192)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto d
J:
	if Y == 0 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	aO = Fn10003(m, b+176)
	a = m.M
	if aO != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, c, f, aq, ar, as, at, au, av, aw, g, h, t int32
	var ax, ay, az, aA, aB, u, i, aC, j, q, aD, v, w, x, aE, y int32
	var z, k, aF, l, r, aG, A, B, C, aH, aI, aJ, D, n, aK, o int32
	var s, aL, E, F, G, aM, H, aN, aO, aP, I, d, aQ, aR, J, aS int32
	var aT, aU int32
	var e, K, L, aV, aW, aX, aY, aZ, a0, N, O, P, a1, a2, a3, a4 int64
	var a5, a6, a7, Q, a8, a9, ba, R, S, bb, bc, bd, be, bf, bg, T int64
	var U, p, bh, bi, bj, bk, V, W, X, Y, Z, bl, bm, bn, bo, bp int64
	var aa, bq, br, bs, bt, ab, ac, bu, bv, ad, ae, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, af, bF, bG, ag, ah, ai, aj, bH, bI, bJ, bK, bL int64
	var ak, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, al int64
	var bX, bY, bZ, b0, b1, b2, am, b3, b4, b5, b6, b7, b8, b9, ca, cb float64
	var cc float64
	an = m.G0
	b = an - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+864)) < 131073 {
		goto b
	}
	Fn8678(m, b+864)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	bX = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	bY = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	Fn9876(m, b+816, b+608, b+592, b+576, b+560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn10157(m, b+800, b+544, 622176, 5853408)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if as != 72 {
		goto g
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	at = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bZ))+12))
	if at == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	Fn10157(m, b+704, b+464, 111680, 5853480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = b0
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	Fn9870(m, b+704, b+448, b+432, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	b1 = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = b1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	b2 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b2
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn9876(m, b+704, b+352, b+336, b+320, b+304)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = W
	X = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn9940(m, b+704, b+288, b+272)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+712)))
	if Z != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(am) == 0 {
		goto j
	}
i:
	u = 0
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto k
	}
	i = u
l:
	if i == 0 {
		j = u
		goto m
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
m:
	if j == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[31])))
	if int32(uint32(q)>>16) != j {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	v = c + aD
	w = q & 65535
	x = w << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	y = v + x + q&65528 + 8
	aa = bm
n:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	b4 = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b4
	z = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto o
	}
	k = z
p:
	if k == 0 {
		l = z
		goto q
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aF
q:
	if l == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != l {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	A = c + aG
	B = r & 65535
	C = B << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	b6 = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b6
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	Fn9881(m, b+704, b+224, b+208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	Fn9870(m, b+752, b+192, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto s
	}
	n = D
t:
	if n == 0 {
		o = D
		goto u
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aK
u:
	if o == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != o {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	E = c + aL
	F = s & 65535
	G = F << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	H = E + G + s&65528 + 8
	af = bB
v:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
	b8 = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b8
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	Fn10157(m, b+704, b+128, 111736, 5853768)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn3499(m, b+704, l1, b+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	Fn10157(m, b+784, b+96, 128032, 5853840)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	I = 6
	Fn9120(m, b+768, I)
	a = m.M
	cb = *(*float64)(unsafe.Add(a, uint32(b)+768))
	d = c + base.I32_trunc_sat_f64_u(cb)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693591525798445056
	cc = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cc
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bH)
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = am
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = b9
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if J != 0 {
		goto w
	}
	aS = Fn10115(m, 841096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aS)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	Fn9394(m, b+704, b+80, 2537448, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	Fn9876(m, b+704, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
j:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2912
	return
a:
	return
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	Fn10157(m, b+736, b+528, 111680, 6312912)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	Fn9870(m, b+704, b+512, b+496, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
h:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	g = Fn10049(m, aw, 72)
	a = m.M
	h = c + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	Fn10109(m, g, t, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(g)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	Fn9301(m, b+704, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
k:
	i = base.I32_trunc_sat_f64_u(b3)
	goto l
d:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	Fn9162(m, b+704, b+256, 597888, 5853552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	y = b + 704
	aa = bp
	goto n
o:
	k = base.I32_trunc_sat_f64_u(b5)
	goto p
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn9162(m, b+704, b+240, 597904, 5853624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto r
s:
	n = base.I32_trunc_sat_f64_u(b7)
	goto t
f:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	Fn9162(m, b+704, b+144, 599336, 5853696)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	H = b + 704
	af = bE
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto x
}
func Fn2332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, an, ao, ap, r, l, s, e, D, E, aq, t, F, G, ar int64
	var u, H, I, as, v, J, at, K, L, w, au, av, aw, ax, ay, az int64
	var N, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, O, x, aT, aU, P, aV, aW, aX, aY, aZ, n, a0 int64
	var a1, a2, a3, a4, a5, Q, a6, a7, a8, a9, R, ba, bb, bc, bd, be int64
	var bf, bg, S, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, bq int64
	var br, b, T, p, bs, bt, U, bu, bv, q, bw, bx, V, y, W, g int32
	var by, X, Y, Z, bz, bA, bB, aa, z, ab, bC, ac, ad, ae, bD, A int32
	var bE, bF, B, C, bG, bH, bI, bJ, bK, bL, h, bM, af, bN, ag, ah int32
	var bO, bP, ai, bQ, bR, aj, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4 int32
	var b5, d, ak, i, j, k, b6, b7, b8, al, am, b9, ca, cb float64
	_ = bx
	c = 0
	br = m.G0
	b = br - 672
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
	T = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if T != 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= bs {
		goto o
	}
	r = -2251799813685248
p:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	l = int64(uint64(r)>>43) & 255
g:
	s = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(p)
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	y = V + p
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ak
	i = *(*float64)(unsafe.Add(a, uint32(y)+8))
	g = V + W
	j = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k = *(*float64)(unsafe.Add(a, uint32(g)+24))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	switch Z + -1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	}
s:
	t = base.I64_extend_i32_u(Z)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
h:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	switch X + -1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	}
v:
	u = base.I64_extend_i32_u(X)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
i:
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	switch Y + -1 {
	case 0:
		goto w
	default:
	case 3:
		goto x
	}
y:
	v = base.I64_extend_i32_u(Y)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
j:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	J = l + -1
	if 3 < uint64(J) {
		goto c
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	K = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(K) {
		goto A
	}
	L = K
B:
	w = L
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	Fn9927(m, b+608, 2, bz+4357, b+416, by, b+400, b+384, 4, b+480)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bB != 1 {
		B = 0
		C = p
		goto C
	}
	aa = p
D:
	z = l1 + 64
E:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ab
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bC == ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aA == 38 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
H:
	A = z
I:
	aB = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	bE = *(*int32)(unsafe.Add(a, _consts[37]))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bF == 1 {
		goto E
	}
	B = bE
	C = aa
C:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	bG = Fn9956(m, b+368, b+352, B)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	bI = Fn9958(m, b+336)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(bK)+148)) = bI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn9957(m, b+576, b+320)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bG == 0 {
		goto J
	}
	if B != 2 {
		goto K
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
l:
	m.G0 = b + 672
	return
n:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	if T != 1 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	aa = bu
	goto D
o:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+bt)+168))
	if !(18444492273895866367 < uint64(f)) {
		d = base.F64_reinterpret_i64(f)
		l = 1
		goto g
	}
	if f&4398046511104 == 0 {
		r = f
		goto p
	}
	U = b + 560
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = b5
	l = an
	goto g
L:
	bv = m.G0
	q = bv - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(q))) = 33554836
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	bx = Fn9991(m, bw, 33554854, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.F64_ge(j, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto s
	}
M:
	aq = Fn9997(m, j)
	a = m.M
	t = aq
	goto h
q:
	D = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(D) {
		goto N
	}
	E = D
O:
	t = E
	goto h
N:
	E = 9221120237041090560
	goto O
u:
	if base.F64_ge(k, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto v
	}
P:
	ar = Fn9997(m, k)
	a = m.M
	u = ar
	goto i
t:
	F = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(F) {
		goto Q
	}
	G = F
R:
	u = G
	goto i
Q:
	G = 9221120237041090560
	goto R
x:
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto y
	}
S:
	as = Fn9997(m, i)
	a = m.M
	v = as
	goto j
w:
	H = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(H) {
		goto T
	}
	I = H
U:
	v = I
	goto j
T:
	I = 9221120237041090560
	goto U
c:
	w = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
z:
	if base.F64_ge(d, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	at = Fn9997(m, d)
	a = m.M
	w = at
	goto k
A:
	L = 9221120237041090560
	goto B
a:
	return
F:
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = bD
	goto H
G:
	b6 = *(*float64)(unsafe.Add(a, uint32(z)))
	ac = base.I32_trunc_sat_f64_u(b6)
	if ac != 0 {
		goto W
	}
	ad = 2
X:
	*(*int32)(unsafe.Add(a, _consts[37])) = ad
	if ac != 0 {
		goto Y
	}
	ae = l1 + 48
Z:
	A = ae
	goto I
W:
	ad = 1
	goto X
Y:
	ae = z
	goto Z
K:
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if x == 0 {
		goto m
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ai = base.I32_trunc_sat_f64_u(b7)
	if x != 7 {
		goto aa
	}
	if ai == 0 {
		goto m
	}
aa:
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	bR = Fn10113(m, bQ+4350, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(bR)
	aj = base.I32_wrap_i64(x)
	if aj == 81 {
		goto ab
	}
	if aj != 72 {
		goto ac
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+ai)+12))
	if bU == bS {
		goto ad
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	Fn10157(m, b+560, b+160, 97256, 4385976)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b8
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	Fn9870(m, b+560, b+144, b+128, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	cb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*float64)(unsafe.Add(a, uint32(l0))) = cb
	goto l
J:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto d
	}
	bM = 0
	af = *(*int32)(unsafe.Add(a, _consts[39]))
	if af == bM {
		goto d
	}
	if uint32(h) < uint32(af) {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, _consts[40]))
	ag = int32(uint32(h) >> 5)
	ah = bN + ag&134217472 + ag&224
	aR = *(*int64)(unsafe.Add(a, uint32(ah)))
	aS = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aS^-1) == 0 {
		goto d
	}
ae:
	bO = *(*int32)(unsafe.Add(a, _consts[41]))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(h)>>9)))) = uint8(bP)
d:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto l
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	Fn9106(m, b+560, b+208, b+192, b+176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
m:
	Fn10017(m, 42, 97192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn10157(m, b+560, b+48, 97256, 6247752)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ca
	S = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn9870(m, b+560, b+32, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
ab:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn8778(m, b+448, b+304)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(Q+-1) {
		goto af
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+448))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto f
	}
	goto e
ad:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn8733(m, b+560, b+96, b+80, b+64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn10157(m, b+560, b+272, 97256, 4386048)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b9
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	Fn9870(m, b+560, b+256, b+240, b+224)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
af:
	if Q == 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	bY = Fn10003(m, b+288)
	a = m.M
	if bY == 0 {
		goto e
	}
	goto f
	goto f
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, an, ao, ap, w, d, f, aq, g, o, ar, x, y, z int32
	var as, at, A, h, au, i, p, av, B, C, D, aw, ax, ay, az, aA int32
	var aB, E, q, aC, aD, aE, F, j, aF, k, r, aG, G, H, I, aH int32
	var J, aI, aJ, aK, K, e, L, aL, aM, aN, N, l, aO, n, s, aP int32
	var O, P, Q, aQ, aR, aS, aT int32
	var c, aU, aV, aW, aX, aY, aZ, a0, a1, R, S, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, t, u, T, U, bc, bd, be, bf, bg, bh, bi int64
	var bj, V, W, v, bk, X, bl, bm, bn, bo, bp, bq, br, bs, Y, bt int64
	var bu, bv, bw, bx, by, Z, aa, ab, bz, bA, bB, bC, bD, bE, bF, ac int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, ad, ae, af, ag, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, ah, ai, aj, ak, b7, b8, b9, ca, cb, cc, cd, ce float64
	al = m.G0
	b = al - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 0 {
		goto k
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	Fn9166(m, b+736, b+512, 111672, b+496, 3325344, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto l
	}
	f = w
m:
	if f == 0 {
		g = w
		goto n
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aq
n:
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(o)>>16) != g {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + ar
	y = o & 65535
	z = y << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	b4 = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b4
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	Fn10157(m, b+704, b+464, 263592, 3325488)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	A = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto p
	}
	h = A
q:
	if h == 0 {
		i = A
		goto r
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = au
r:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	B = d + av
	C = p & 65535
	D = C << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	b6 = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b6
s:
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	Fn9870(m, b+656, b+432, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ay == 0 {
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn9166(m, b+576, b+384, 111688, b+368, 3325632, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	Fn10157(m, b+576, b+352, 111688, 3325704)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	Fn10157(m, b+576, b+336, 368, 3325776)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bk
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ah = *(*float64)(unsafe.Add(a, uint32(l5)))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if v != 1 {
		goto u
	}
	if X != 1 {
		goto b
	}
	if base.F64_eq(ai, ah) != 0 {
		goto c
	}
b:
	F = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto v
	}
	j = F
w:
	if j == 0 {
		k = F
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aF
x:
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(r)>>16) != k {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + aG
	H = r & 65535
	I = H << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	b8 = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b8
y:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	J = d + l1
	b9 = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b9
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	Fn10157(m, b+624, b+224, 238032, 3325920)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	Fn10157(m, b+608, b+208, 111688, 3325992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	Fn10157(m, b+576, b+192, 368, 3326064)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cb = *(*float64)(unsafe.Add(a, uint32(l5)))
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	K = 2
	Fn9120(m, b+592, K)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+592))
	e = d + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cb
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ca
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if L != 0 {
		goto z
	}
	aL = Fn10115(m, 291744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aL)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn9394(m, b+576, b+176, 2219640, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
A:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	Fn9933(m, b+576, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	N = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto B
	}
	l = N
C:
	if l == 0 {
		n = N
		goto D
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aO
D:
	if n == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[46])))
	if int32(uint32(s)>>16) != n {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	O = d + aP
	P = s & 65535
	Q = P << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	ce = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ce
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	ag = 4681773837384155136
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		m.G0 = b + 2800
		return
	}
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = base.I32_trunc_sat_f64_u(b3)
	goto m
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	Fn9162(m, b+576, b+480, 245536, 3325416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(b5)
	goto q
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	Fn9162(m, b+576, b+448, 269720, 3325560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto s
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(Y+-1) {
		goto E
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto b
	}
	goto d
u:
	E = base.I32_wrap_i64(X)
	q = base.I32_wrap_i64(v)
	if q&-129 != 67 {
		goto F
	}
	if E&-129 == 67 {
		goto G
	}
F:
	if q != E {
		goto b
	}
	if q != 4 {
		goto H
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	aC = Fn10146(m, b+320, b+304)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto b
G:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	aD = Fn10130(m, b+288, b+272)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto c
H:
	if base.I32_trunc_sat_f64_u(ai) == base.I32_trunc_sat_f64_u(ah) {
		goto c
	}
	goto b
E:
	if Y == 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	aE = Fn10003(m, b+256)
	a = m.M
	if aE == 0 {
		goto d
	}
	goto b
v:
	j = base.I32_trunc_sat_f64_u(b7)
	goto w
h:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	Fn9162(m, b+576, b+240, 245448, 3325848)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(L)
	goto A
B:
	l = base.I32_trunc_sat_f64_u(cd)
	goto C
i:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+576, b+64, 245008, 3326136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3191(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ah, a, ai, aj, c, d, ak, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var f, aW float64
	var g, aX, h, i, aY, aZ, a0, a1, j, k, l, a2, a3, a4, n, o int64
	var p, a5, a6, a7, q, r, s, a8, a9, ba, t, u, v, bb, bc, bd int64
	var w, x, y, be, bf, bg, z, A, B, bh, bi, bj, C, D, E, bk int64
	var bl, bm, F, G, H, bn, bo, bp, I, J, K, bq, br, bs, L, N int64
	var O, bt, bu, bv, P, Q, R, bw, bx, by, S, T, U, bz, bA, bB int64
	var V, W, X, bC, bD, bE, Y, Z, aa, bF, bG, bH, ab, ac, ad, bI int64
	var bJ, bK, ae, af, ag, bL, bM, bN, bO int64
	ah = m.G0
	a = ah - 3456
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ai-(a+1408)) < 131073 {
		goto b
	}
	Fn8678(m, a+1408)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[16]))
	d = Fn10114(m, l1, 1)
	b = m.M
	ak = Fn10113(m, c+5202, d)
	b = m.M
	f = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aX
	Fn10157(m, a+1376, a+816, 376, 5465328)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + an
	ao = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(ao)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = h
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = a1
	Fn9136(m, a+1344, a+800, a+784, a+768, am)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn10113(m, c+5203, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(aq)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	k = 4681419794640011264
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a4
	Fn9430(m, a+1344, a+752, a+736, a+720)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn10113(m, c+5204, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(as)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = n
	o = 4694391489227128832
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a7
	Fn9430(m, a+1344, a+704, a+688, a+672)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn10113(m, c+5205, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(au)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = q
	r = 4694391626666082304
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	Fn9430(m, a+1344, a+656, a+640, a+624)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn10113(m, c+5206, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(aw)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = t
	u = 4694391764105035776
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bd
	Fn9430(m, a+1344, a+608, a+592, a+576)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn10113(m, c+5207, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(ay)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = w
	x = 4694391901543989248
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = y
	be = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bg
	Fn9430(m, a+1344, a+560, a+544, a+528)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn10113(m, c+5208, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(aA)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = z
	A = 4688680282235076608
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bj
	Fn9430(m, a+1344, a+512, a+496, a+480)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn10113(m, c+5209, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(aC)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = C
	D = 4688680557112983552
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	Fn9430(m, a+1344, a+464, a+448, a+432)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn10113(m, c+5210, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(aE)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	G = 4694392038982942720
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = H
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bp
	Fn9430(m, a+1344, a+416, a+400, a+384)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn10113(m, c+5211, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(aG)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	J = 4693982264743165952
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = K
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bs
	Fn9430(m, a+1344, a+368, a+352, a+336)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn10113(m, c+5212, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aI)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = L
	N = 4693374509690912768
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bv
	Fn9430(m, a+1344, a+320, a+304, a+288)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn10113(m, c+5213, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(aK)
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = P
	Q = 4688349191796162560
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = R
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = by
	Fn9430(m, a+1344, a+272, a+256, a+240)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn10113(m, c+5214, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aM)
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = S
	T = 4694392176421896192
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bB
	Fn9430(m, a+1344, a+224, a+208, a+192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, c+5215, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(aO)
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	W = 4686831865749831680
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bE
	Fn9430(m, a+1344, a+176, a+160, a+144)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn10113(m, c+5216, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_convert_i32_u(aQ)
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	Z = 4694306002198069248
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aa
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bH
	Fn9430(m, a+1344, a+128, a+112, a+96)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn10113(m, c+5217, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(aS)
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ab
	ac = 4694392313860849664
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bK
	Fn9430(m, a+1344, a+80, a+64, a+48)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn10113(m, c+5218, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(aU)
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ae
	af = 4693374647129866240
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ag
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn9430(m, a+1344, a+32, a+16, a)
	b = m.M
	aV = m.ExcPending
	if aV == 0 {
		bO = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bO
		aW = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = aW
		m.G0 = a + 3456
		return
	}
a:
	return
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, aD, b, E, r, F, aE, aF, s, c, g, aG, h, t, aH, G int32
	var H, I, aI, aJ, aK, J, aL, K, u, aM, aN, aO, L, i, aP, j int32
	var v, aQ, N, O, P, aR, aS, Q, k, aT, l, w, aU, R, S, T int32
	var aV, x, aW, aX, aY, aZ, a0, U, V, a1, a2, W, y, z, f, X int32
	var a3, a4, Y, a5, Z, a6, aa, ab, e, ac, a7, a8, a9, ba, ad, ae int32
	var n, bb, o, A, bc, af, ag, ah, bd, be, bf, bg, bh, bi, ai, aj int32
	var B, ak, al, bj, C, bk, bl, bm int32
	var d, bn, bo, bp, bq, am, an, br, bs, ao, bt, ap, aq, bu, bv, bw int64
	var bx, by, bz, bA, bB, p, bC, bD, bE, bF, bG, bH, ar, as, bI, bJ int64
	var bK, bL, bM, bN, at, au, av, aw, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var q, bW, bX, bY, bZ, ax, ay, b0, b1, b2, b3, az, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, aA int64
	var cg, ch, ci, aB, aC, cj, ck, cl, cm, cn, co float64
	_, _, _ = a2, a3, a9
	D = 0
	aD = m.G0
	b = aD - 2800
	m.G0 = b
	E = -1
	r = D
	F = D
n:
	if E == 1 {
		e = r
		ac = F
		goto e
	}
	if 33030144 <= uint32(b+736) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+736)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = r
	Fn8678(m, b+736)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto o
	}
	g = s
p:
	if g == 0 {
		h = s
		goto q
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aG
q:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(t)>>16) != h {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aH
	H = t & 65535
	I = H << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bo
	ch = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = ch
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn9881(m, b+704, b+352, b+336)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	J = c + aK
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(J)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	ci = *(*float64)(unsafe.Add(a, uint32(J)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	Fn10157(m, b+672, b+320, 245976, 3536304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aq != 1 {
		goto s
	}
	if ap != 1 {
		goto b
	}
	if base.F64_ne(aB, aC) != 0 {
		goto b
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn9881(m, l0, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	m.G0 = b + 2800
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bm != 2 {
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto h
a:
	bi = int32(m.ExcTag)
	cd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bi == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
e:
	if ac != 0 {
		goto x
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+472, b+80, b+64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 2
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = a8
y:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = ad + -1
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto z
	}
	n = ae
A:
	if n == 0 {
		o = ae
		goto B
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bb
B:
	if o == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[48])))
	if int32(uint32(A)>>16) != o {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	af = e + bc
	ag = A & 65535
	ah = ag << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	co = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = co
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	if base.I32_wrap_i64(az) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
o:
	g = base.I32_trunc_sat_f64_u(cg)
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	Fn9162(m, b+568, b+368, 264592, 3536232)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto r
b:
	L = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto E
	}
	i = L
F:
	if i == 0 {
		j = L
		goto G
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
G:
	if j == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(v)>>16) != j {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aQ
	O = v & 65535
	P = O << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	ck = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = ck
H:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn10157(m, b+624, b+192, 263232, 3536448)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	Q = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto I
	}
	k = Q
J:
	if k == 0 {
		l = Q
		goto K
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aT
K:
	if l == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(w)>>16) != l {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aU
	S = w & 65535
	T = S << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	cm = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = cm
L:
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	x = Fn10106(m, 0, 2)
	a = m.M
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9878(m, b+520, b+160, b+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	Fn10112(m, x, 0, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aX != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
s:
	K = base.I32_wrap_i64(ap)
	u = base.I32_wrap_i64(aq)
	if u&-129 != 67 {
		goto N
	}
	if K&-129 == 67 {
		goto O
	}
N:
	if u != K {
		goto b
	}
	if u != 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	aM = Fn10146(m, b+304, b+288)
	a = m.M
	if aM != 0 {
		goto b
	}
	goto c
P:
	if base.I32_trunc_sat_f64_u(aB) != base.I32_trunc_sat_f64_u(aC) {
		goto b
	}
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	by = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	aN = Fn10130(m, b+272, b+256)
	a = m.M
	if aN != 0 {
		goto c
	}
	goto b
E:
	i = base.I32_trunc_sat_f64_u(cj)
	goto F
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	Fn9162(m, b+552, b+208, 245536, 3536376)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto H
I:
	k = base.I32_trunc_sat_f64_u(cl)
	goto J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	Fn9162(m, b+536, b+176, 245536, 3536520)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	Fn9166(m, b+488, b+112, 263232, b+96, 3536592, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = V
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if U < a1 {
		Z = V
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = c
	a2 = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if W <= y {
		X = y
		goto Q
	}
	z = y
R:
	if z != 0 {
		goto S
	}
	f = 8
T:
	if f < W {
		z = f
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = f
	X = f
Q:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn8674(m, a4, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = Y
	if Y != 0 {
		goto U
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = a6 + Z*164 + -164
	ab = b + 388
	if ab == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	e = c
	ac = 0
	goto e
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = a5
	goto l
S:
	f = z << 1
	goto T
V:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 1
	ad = ba
	goto y
z:
	n = base.I32_trunc_sat_f64_u(cn)
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	Fn9162(m, b+424, b+48, 245536, 3536664)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	Fn9166(m, b+408, b+32, 263232, b+16, 3536736, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	bg = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if bg != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = e
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	Fn10015(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
v:
	ai = int32(cd)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 388
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al == 0 {
		goto m
	}
	if ak == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if bj == ak {
		goto W
	}
	C = 0
X:
	if C != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(b)+2796))
		E = C
		r = bk
		F = aj
		goto n
	}
	Fn66(m, B, aj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	C = al
	goto X
u:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto h
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, g, R, S, T, U, V, W, h, X, Y int32
	var Z, aa, ab, ac, i, j, ad, ae, k, l, d, af, e, f, n, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, o, aq, ar int32
	var c, p, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC, r, aD int64
	var aE, aF, aG, aH, s, t, aI, aJ, u, aK, aL, aM, aN, aO, v, aP int64
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, aZ, x, y, a0, a1, z int64
	var a2, a3, a4, a5, a6, A, a7, a8, a9, ba, bb, bc, bd, B, be, bf int64
	var bg, C, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, D, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, E, bX, bY, F, bZ, b0, b1, G, H, I, J, K, b2 float64
	L = m.G0
	b = L - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4634274385308418048
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = p
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if as != p {
		goto p
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bW, float64(65)) != 0 {
		goto d
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636033603912859648
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD != r {
		goto r
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bX, float64(90)) != 0 {
		goto e
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636526185122103296
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != u {
		goto t
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bY, float64(97)) != 0 {
		goto f
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4638285403726544896
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != w {
		goto v
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bZ, float64(122)) != 0 {
		goto g
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4679239875398991872
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != z {
		goto x
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(b0, float64(65535)) != 0 {
		goto h
	}
y:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ap + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b2
	D = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn4012(m, b+784, b+112, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
d:
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q != 1 {
		goto A
	}
	g = base.F64_eq(E, float64(36))
i:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(g)
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto B
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	P = Fn10149(m, b+624, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto q
	}
	goto d
A:
	if base.I32_wrap_i64(q) != 1 {
		g = 0
		goto i
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(E) == 36)
	goto i
B:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto C
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn10004(m, l0, b+560, b+544)
	a = m.M
	goto b
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	S = Fn10149(m, b+592, b+576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto s
	}
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v != 1 {
		goto D
	}
	h = base.F64_eq(F, float64(95))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto E
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
t:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	V = Fn10149(m, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto u
	}
	goto f
D:
	if base.I32_wrap_i64(v) != 1 {
		h = 0
		goto j
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(F) == 95)
	goto j
E:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto F
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
v:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Y = Fn10149(m, b+496, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto w
	}
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4640185359819341824
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a7 != A {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(b1, float64(170))
	if i != 0 {
		goto H
	}
	G = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	if i != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto J
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
x:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	ab = Fn10149(m, b+432, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto y
	}
	goto h
k:
	ae = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	I = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(d)
	if d == ae {
		goto m
	}
	if d != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto m
	}
K:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	e = Fn10049(m, af, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn10109(m, e, n, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(e)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	Fn9495(m, b+768, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d != 9 {
		goto L
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn8778(m, b+640, b+272)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(C+-1) {
		goto M
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+640))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto n
	}
o:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn8800(m, b+736, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
N:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
O:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	goto l
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	j = Fn10149(m, b+400, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if uint32(j) < 2 {
		goto P
	}
	H = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = H
	if 1 < uint32(j) {
		goto l
	}
	goto k
H:
	G = float64(1)
	goto I
P:
	H = float64(1)
	goto Q
m:
	Fn10017(m, 42, 97192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn10157(m, b+704, b+336, 97168, 6191448)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn9870(m, b+752, b+320, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto O
n:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn10157(m, b+720, b+240, 97168, 2693400)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	Fn9870(m, b+736, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto N
M:
	if C == 0 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	ah = Fn10003(m, b+256)
	a = m.M
	if ah == 0 {
		goto o
	}
	goto n
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
z:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, g, R, S, T, U, V, W, h, X, Y int32
	var Z, aa, ab, ac, i, j, ad, ae, k, l, d, af, e, f, n, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, o, aq, ar int32
	var c, p, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC, r, aD int64
	var aE, aF, aG, aH, s, t, aI, aJ, u, aK, aL, aM, aN, aO, v, aP int64
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, aZ, x, y, a0, a1, z int64
	var a2, a3, a4, a5, a6, A, a7, a8, a9, ba, bb, bc, bd, B, be, bf int64
	var bg, C, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, D, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, E, bX, bY, F, bZ, b0, b1, G, H, I, J, K, b2 float64
	L = m.G0
	b = L - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4634274385308418048
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = p
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if as != p {
		goto p
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bW, float64(65)) != 0 {
		goto d
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636033603912859648
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD != r {
		goto r
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bX, float64(90)) != 0 {
		goto e
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636526185122103296
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != u {
		goto t
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bY, float64(97)) != 0 {
		goto f
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4638285403726544896
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != w {
		goto v
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bZ, float64(122)) != 0 {
		goto g
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4679239875398991872
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != z {
		goto x
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(b0, float64(65535)) != 0 {
		goto h
	}
y:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ap + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(o)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b2
	D = int64(*(*uint8)(unsafe.Add(a, uint32(o)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn4273(m, b+784, b+112, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
d:
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q != 1 {
		goto A
	}
	g = base.F64_eq(E, float64(36))
i:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(g)
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto B
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	P = Fn10149(m, b+624, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto q
	}
	goto d
A:
	if base.I32_wrap_i64(q) != 1 {
		g = 0
		goto i
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(E) == 36)
	goto i
B:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto C
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn10004(m, l0, b+560, b+544)
	a = m.M
	goto b
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	S = Fn10149(m, b+592, b+576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto s
	}
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v != 1 {
		goto D
	}
	h = base.F64_eq(F, float64(95))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto E
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
t:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	V = Fn10149(m, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto u
	}
	goto f
D:
	if base.I32_wrap_i64(v) != 1 {
		h = 0
		goto j
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(F) == 95)
	goto j
E:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto F
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
v:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Y = Fn10149(m, b+496, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto w
	}
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4640185359819341824
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a7 != A {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(b1, float64(170))
	if i != 0 {
		goto H
	}
	G = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	if i != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto J
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
x:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	ab = Fn10149(m, b+432, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto y
	}
	goto h
k:
	ae = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	I = *(*float64)(unsafe.Add(a, uint32(l)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(d)
	if d == ae {
		goto m
	}
	if d != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto m
	}
K:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	e = Fn10049(m, af, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn10109(m, e, n, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(e)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	Fn9495(m, b+768, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d != 9 {
		goto L
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn8778(m, b+640, b+272)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(C+-1) {
		goto M
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+640))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto n
	}
o:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn8800(m, b+736, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
N:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
O:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	goto l
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	j = Fn10149(m, b+400, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if uint32(j) < 2 {
		goto P
	}
	H = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = H
	if 1 < uint32(j) {
		goto l
	}
	goto k
H:
	G = float64(1)
	goto I
P:
	H = float64(1)
	goto Q
m:
	Fn10017(m, 42, 97192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn10157(m, b+704, b+336, 97168, 6199512)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn9870(m, b+752, b+320, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto O
n:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn10157(m, b+720, b+240, 97168, 3028128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	Fn9870(m, b+736, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto N
M:
	if C == 0 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	ah = Fn10003(m, b+256)
	a = m.M
	if ah == 0 {
		goto o
	}
	goto n
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
z:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
}
func Fn4343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, g, R, S, T, U, V, W, h, X, Y int32
	var Z, aa, ab, ac, i, j, ad, ae, k, l, d, af, e, f, n, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, o, aq, ar int32
	var c, p, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC, r, aD int64
	var aE, aF, aG, aH, s, t, aI, aJ, u, aK, aL, aM, aN, aO, v, aP int64
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, aZ, x, y, a0, a1, z int64
	var a2, a3, a4, a5, a6, A, a7, a8, a9, ba, bb, bc, bd, B, be, bf int64
	var bg, C, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, D, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, E, bX, bY, F, bZ, b0, b1, G, H, I, J, K, b2 float64
	L = m.G0
	b = L - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4634274385308418048
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = p
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if as != p {
		goto p
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bW, float64(65)) != 0 {
		goto d
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636033603912859648
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD != r {
		goto r
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bX, float64(90)) != 0 {
		goto e
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4636526185122103296
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != u {
		goto t
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bY, float64(97)) != 0 {
		goto f
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4638285403726544896
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != w {
		goto v
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(bZ, float64(122)) != 0 {
		goto g
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4679239875398991872
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != z {
		goto x
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(b0, float64(65535)) != 0 {
		goto h
	}
y:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ap + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b2
	D = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn4342(m, b+784, b+112, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
d:
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q != 1 {
		goto A
	}
	g = base.F64_eq(E, float64(36))
i:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(g)
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto B
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	P = Fn10149(m, b+624, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto q
	}
	goto d
A:
	if base.I32_wrap_i64(q) != 1 {
		g = 0
		goto i
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(E) == 36)
	goto i
B:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto C
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn10004(m, l0, b+560, b+544)
	a = m.M
	goto b
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	S = Fn10149(m, b+592, b+576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto s
	}
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v != 1 {
		goto D
	}
	h = base.F64_eq(F, float64(95))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto E
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
t:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	V = Fn10149(m, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto u
	}
	goto f
D:
	if base.I32_wrap_i64(v) != 1 {
		h = 0
		goto j
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(F) == 95)
	goto j
E:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto F
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
v:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Y = Fn10149(m, b+496, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto w
	}
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4640185359819341824
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a7 != A {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(b1, float64(170))
	if i != 0 {
		goto H
	}
	G = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	if i != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto J
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
x:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	ab = Fn10149(m, b+432, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto y
	}
	goto h
k:
	ae = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	I = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(d)
	if d == ae {
		goto m
	}
	if d != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto m
	}
K:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	e = Fn10049(m, af, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn10109(m, e, n, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(e)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	Fn9495(m, b+768, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d != 9 {
		goto L
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn8778(m, b+640, b+272)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(C+-1) {
		goto M
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+640))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto n
	}
o:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	Fn8800(m, b+736, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
N:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
O:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	goto l
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	j = Fn10149(m, b+400, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if uint32(j) < 2 {
		goto P
	}
	H = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = H
	if 1 < uint32(j) {
		goto l
	}
	goto k
H:
	G = float64(1)
	goto I
P:
	H = float64(1)
	goto Q
m:
	Fn10017(m, 42, 97192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn10157(m, b+704, b+336, 97168, 6254664)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	Fn9870(m, b+752, b+320, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto O
n:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn10157(m, b+720, b+240, 97168, 4479936)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	Fn9870(m, b+736, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto N
M:
	if C == 0 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	ah = Fn10003(m, b+256)
	a = m.M
	if ah == 0 {
		goto o
	}
	goto n
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
z:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
}
func Fn4424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var E, a, F, G, H, I, J, K, L, N, O, P, g, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah int32
	var ai, i, aj, ak, al, am int32
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, j, k, az int64
	var aA, aB, aC, l, aD, aE, n, aF, aG, o, aH, aI, p, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, q int64
	var r, a1, a2, d, a3, a4, a5, a6, s, a7, a8, t, a9, ba, u, bb int64
	var bc, v, bd, be, e, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, w, bx, x, by, bz, y, bA, bB, z int64
	var A, bC, bD, B, f, C, D, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ float64
	_ = aa
	E = m.G0
	a = E - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(F-(a+1152)) < 131073 {
		goto f
	}
	Fn8678(m, a+1152)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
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
	an = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ao
	Fn10157(m, a+1136, a+768, 97528, 3267816)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aq
	I = Fn10129(m, a+752, 105048, 13)
	b = m.M
	if I == 0 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = as
	Fn10157(m, a+1120, a+736, 368, 3267888)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if K == 0 {
		goto j
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aw
	Fn10004(m, l0, a+720, a+704)
	b = m.M
b:
	m.G0 = a + 3200
	return
a:
	return
j:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bJ
	goto b
i:
	ax = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ay
	Fn10157(m, a+1008, a+688, 97528, 3267960)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	N = Fn10129(m, a+672, 104976, 17)
	b = m.M
	if N == 0 {
		goto k
	}
	az = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aA
	Fn10157(m, a+1120, a+656, 165592, 3268032)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aC
	Fn10157(m, a+1104, a+640, 368, 3268104)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if g < 6 {
		goto c
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bK) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = l
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aE
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	Fn9293(m, a+1088, a+624, a+608)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = o
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aI
	p = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	Fn9233(m, a+1072, a+592, a+576)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aK
	Fn10157(m, a+1056, a+560, 368, 3268176)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aM
	Fn10157(m, a+1040, a+544, 368, 3268248)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if aN != 1 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if aO != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	bL = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	bM = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(bL, bM)
m:
	V = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if V == 0 {
		goto n
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aW
	Fn10004(m, l0, a+496, a+480)
	b = m.M
	goto b
k:
	aZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a0
	Fn10157(m, a+1008, a+464, 97528, 3268320)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	X = Fn10129(m, a+448, 105072, 19)
	b = m.M
	if X == 0 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a2
	Fn10157(m, a+1120, a+432, 111656, 3268392)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[16]))
	aa = Fn10113(m, Z+1891, l2)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a6
	Fn4424(m, a+1104, a+416, l2, a+400, a+384, a+368)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if h < 6 {
		goto d
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bN) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = s
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a8
	t = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = s
	Fn9293(m, a+1088, a+352, a+336)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = u
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bc
	v = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = u
	Fn9233(m, a+1072, a+320, a+304)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = be
	Fn10157(m, a+1056, a+288, 111688, 3268464)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bi
	Fn4424(m, a+1040, a+272, l2, a+256, a+240, a+224)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if bj != 1 {
		goto h
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bk != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	bO = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	bP = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(bO, bP)
q:
	ah = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ah == 0 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bs
	Fn10004(m, l0, a+176, a+160)
	b = m.M
	goto b
c:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aG
	goto l
g:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aS
	Fn9558(m, a+1024, a+528, a+512)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
n:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aY
	goto b
o:
	bv = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bw
	Fn10157(m, a+1008, a+144, 97528, 3268536)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = w
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bx
	i = base.I32_wrap_i64(w)
	if i < 6 {
		goto e
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bQ) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = x
	by = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bz
	y = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = x
	Fn9293(m, a+1120, a+128, a+112)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
s:
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = z
	A = 4688714779412398080
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bD
	Fn9233(m, a+1104, a+96, a+80)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = B
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	D = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bF
	Fn9118(m, a+832, a+64, a+48, a+32, a+16)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bH
	Fn10015(m, a)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ba
	goto p
h:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bo
	Fn9558(m, a+1024, a+208, a+192)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
r:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bu
	goto b
e:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bB
	goto s
}
func Fn4687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, e, d, ae, af, s, f, ag, g, q, ah int32
	var t, u, v, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var w, h, av, i, r, aw, x, y, z, ax, ay, az, aA, aB int32
	var c, A, aC, aD, aE, aF, aG, B, aH, j, aI, aJ, aK, aL, aM, aN int64
	var C, aO, aP, aQ, aR, aS, aT, aU, D, E, k, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, l, F, a9, ba, bb, bc, bd int64
	var G, be, bf, n, H, bg, bh, bi, I, bj, bk, bl, bm, bn, o, bo int64
	var bp, bq, br, J, bs, bt, K, L, bu, bv, bw, bx, by, bz, bA, N int64
	var O, p, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var P, Q, bP, bQ int64
	var bR, bS, bT, R, S, bU, bV, bW, bX, T, U, bY, V, W, bZ, X float64
	var Y, b0, b1, b2 float64
	Z = m.G0
	b = Z - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+1056)) < 131073 {
		goto e
	}
	Fn8678(m, b+1056)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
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
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if A == c {
		goto f
	}
	if A != 7 {
		goto m
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto f
	}
m:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	Fn10157(m, b+880, b+672, 214592, 3680520)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	bS = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bS
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	Fn10157(m, b+1008, b+656, 317016, 3680592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bT
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	Fn9876(m, b+864, b+640, b+624, b+608, b+592)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(C+-1) {
		goto n
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+864))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
h:
	bX = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	bb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	Fn9876(m, b+816, b+416, b+400, b+384, b+368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(G+-1) {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+816))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto p
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 3104
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aQ
	bU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bU
	s = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aR == 7 {
		goto q
	}
	f = s
r:
	if f == 0 {
		g = s
		goto s
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = ag
s:
	if g == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[51])))
	if int32(uint32(q)>>16) != g {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	t = e + ah
	u = q & 65535
	v = u << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aS
	bW = *(*float64)(unsafe.Add(a, uint32(t+v+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bW
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	Fn10157(m, b+944, b+544, 317016, 3680736)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn9933(m, b+928, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	Fn10004(m, l0, b+448, b+432)
	a = m.M
	goto b
n:
	if C == 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	af = Fn10003(m, b+576)
	a = m.M
	if af == 0 {
		goto h
	}
	goto g
q:
	f = base.I32_trunc_sat_f64_u(bV)
	goto r
k:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	Fn9162(m, b+880, b+560, 428544, 3680664)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
u:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto b
i:
	bY = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bY
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	Fn9870(m, b+784, b+336, b+320, b+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(I+-1) {
		goto v
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+784))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto d
	}
c:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bw
	b0 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = b0
	w = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx == 7 {
		goto w
	}
	h = w
x:
	if h == 0 {
		i = w
		goto y
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = av
y:
	if i == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[52])))
	if int32(uint32(r)>>16) != i {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	x = e + aw
	y = r & 65535
	z = y << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	b2 = *(*float64)(unsafe.Add(a, uint32(x+z+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b2
z:
	N = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn10157(m, b+912, b+144, 317016, 3680952)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	bB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn9933(m, b+896, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto A
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
o:
	if G == 0 {
		goto j
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	ao = Fn10003(m, b+352)
	a = m.M
	if ao == 0 {
		goto j
	}
	goto i
d:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bl
	bZ = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bZ
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn10157(m, b+928, b+272, 368, 3680808)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	bo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn9870(m, b+752, b+256, b+240, b+224)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(J+-1) {
		goto B
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto c
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto D
	}
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
v:
	if I == 0 {
		goto d
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	aq = Fn10003(m, b+288)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto d
B:
	if J == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	at = Fn10003(m, b+208)
	a = m.M
	if at == 0 {
		goto c
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
w:
	h = base.I32_trunc_sat_f64_u(b1)
	goto x
l:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn9162(m, b+880, b+160, 428544, 3680880)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
A:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, g, l, az, c, A, aA, aB, aC, aD, aE int32
	var n, B, C, s, aF, aG, aH, D, aI, E, t, aJ, aK, aL, aM, F int32
	var d, f, aN, aO, aP, u, h, aQ, o, v, aR, G, H, I, J, aS int32
	var aT, aU, K, i, aV, p, w, aW, L, N, O, P, aX, aY, aZ, a0 int32
	var a1 int32
	var e, Q, a2, a3, R, a4, a5, a6, a7, a8, a9, ba, bb, S, bc, bd int64
	var T, U, V, W, be, x, X, Y, Z, aa, bf, y, bg, bh, bi, bj int64
	var bk, bl, bm, bn, ab, ac, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, ad, ae, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, q, af, ag, bP, bQ, bR, bS, ah, r, ai, aj, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ak, b8, b9 int64
	var ca, cb int64
	var al, am, cc, an, ao, j, k, cd, ap, aq, ar, as, z, ce, cf, at float64
	var cg, ch, ci float64
	au = m.G0
	b = au - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+704)) < 131073 {
		goto h
	}
	Fn8678(m, b+704)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Q+-1) {
		goto s
	}
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 852784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	Fn8752(m, b+688, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	g = b + 640
	l = b + 480
	az = m.G0
	c = az - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A == 6 {
		goto t
	}
	if A != 33 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	Fn8721(m, c+32, c+16)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	Fn8779(m, g, c)
	a = m.M
k:
	m.G0 = c + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(S+-1) {
		goto v
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243880)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if Q == 0 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	ax = Fn10003(m, b+512)
	a = m.M
	if ax == 0 {
		goto j
	}
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(cc))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[53]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto k
u:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto x
	}
	W = V
y:
	x = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	k = *(*float64)(unsafe.Add(a, uint32(l6)))
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto z
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto A
	}
	aa = Z
B:
	y = aa
o:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	Fn9895(m, b+672, b+448, b+432, b+416, 2, b+624)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	n = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if n < 6 {
		goto b
	}
	if n&2147483519 == 67 {
		goto b
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+672))
	B = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cd) != B) == B {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if ac != 1 {
		goto C
	}
	if ab != 1 {
		goto c
	}
	if base.F64_ne(aq, ap) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	z = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = z
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l2
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ce
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == F {
		goto D
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	af = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn9876(m, b+2752, b+192, b+176, b+160, b+144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = z
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	cf = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cf
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	ai = 4687606196813692928
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	Fn9876(m, b+2752, b+128, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	at = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(u) & 255
	cg = *(*float64)(unsafe.Add(a, uint32(l0)))
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bW == 7 {
		goto E
	}
	h = 0
F:
	if h == 0 {
		o = F
		goto G
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	o = aQ
G:
	if o == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(v)>>16) != o {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	G = d + aR
	H = v & 65535
	I = 3
	J = H << (uint(I) % 32)
	*(*float64)(unsafe.Add(a, uint32(G+J+v&65528)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(u)
	if uint32(u&255) < uint32(I) {
		goto q
	}
	Fn10056(m, h)
	a = m.M
q:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	Fn6089(m, b+672, b, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aU == 0 {
		goto H
	}
	K = 0
	ch = *(*float64)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b7 == 7 {
		goto I
	}
	i = K
J:
	if i == 0 {
		p = K
		goto K
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	p = aV
K:
	if p == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[59])))
	if int32(uint32(w)>>16) != p {
		goto r
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aW = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	L = d + aW
	N = w & 65535
	O = 3
	P = N << (uint(O) % 32)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(L+P+w&65528)+8)) = ci
	*(*uint8)(unsafe.Add(a, uint32(L+N+P&524224))) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < uint32(O) {
		goto g
	}
	Fn10056(m, i)
	a = m.M
g:
	m.G0 = b + 2768
	return
v:
	if S == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	aD = Fn10003(m, b+464)
	a = m.M
	if aD == 0 {
		goto m
	}
	goto l
e:
	x = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
w:
	if base.F64_ge(j, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	be = Fn9997(m, j)
	a = m.M
	x = be
	goto n
x:
	W = 9221120237041090560
	goto y
f:
	y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
z:
	if base.F64_ge(k, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
M:
	bf = Fn9997(m, k)
	a = m.M
	y = bf
	goto o
A:
	aa = 9221120237041090560
	goto B
c:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	Fn10157(m, b+656, b+336, 376, 5867736)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = n + -6
	if 27 < uint32(D) {
		goto d
	}
	if int32(1)<<(uint(D)%32)&134217731 == 0 {
		goto d
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	Fn8763(m, b+608, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	as = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ae != 1 {
		goto N
	}
	if ad != 1 {
		goto b
	}
	if base.F64_eq(ar, as) != 0 {
		goto d
	}
	goto b
C:
	C = base.I32_wrap_i64(ab)
	s = base.I32_wrap_i64(ac)
	if s&-129 != 67 {
		goto O
	}
	if C&-129 == 67 {
		goto P
	}
O:
	if s != C {
		goto c
	}
	if s != 4 {
		goto Q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	aF = Fn10146(m, b+400, b+384)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
P:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	aG = Fn10130(m, b+368, b+352)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(aq) != base.I32_trunc_sat_f64_u(ap) {
		goto c
	}
	goto b
d:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	Fn8763(m, b+592, b+240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	Fn9299(m, b+2752, b+224, b+208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
N:
	E = base.I32_wrap_i64(ad)
	t = base.I32_wrap_i64(ae)
	if t&-129 != 67 {
		goto R
	}
	if E&-129 == 67 {
		goto S
	}
R:
	if t != E {
		goto b
	}
	if t != 4 {
		goto T
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	aJ = Fn10146(m, b+304, b+288)
	a = m.M
	if aJ == 0 {
		goto d
	}
	goto b
S:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	aK = Fn10130(m, b+272, b+256)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto d
T:
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(as) {
		goto d
	}
	goto b
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 43, 262008)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	h = base.I32_trunc_sat_f64_u(cg)
	goto F
p:
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	Fn9166(m, b+2752, b+64, 368, b+48, 5867808, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto q
I:
	i = base.I32_trunc_sat_f64_u(ch)
	goto J
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	Fn9166(m, b+2752, b+16, 243488, b, 5868024, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, k, q, r, e, f, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, g, at, s, au, av, aw, t, d, u, ax, ay int32
	var az int32
	var c, v, aA, aB, l, aC, w, x, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var n, aL, y, z, aM, aN, aO, aP, aQ, aR, aS, aT, A, aU, aV, aW int64
	var B, C, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, a9 int64
	var o, ba, bb, bc, p, bd, E, F, be, bf, bg, bh, bi, bj, bk, bl int64
	var G, bm, h, bn, bo, bp, bq, br, bs, bt, H, bu, bv, bw, i, bx int64
	var by, bz, bA, bB, bC, bD, bE, I, bF, bG, bH, j, bI, bJ, bK, bL int64
	var J, K, bM, bN, L, N, bO, bP, bQ, bR, bS, bT float64
	O = m.G0
	b = O - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+944)) < 131073 {
		goto b
	}
	Fn8678(m, b+944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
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
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(v+-1) {
		goto g
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	if Y != 0 {
		goto h
	}
	Z = Fn10115(m, 477496)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(Z)
	aa = Fn10115(m, 477520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	Fn9552(m, b+752, b+512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	Fn9136(m, b+752, b+496, b+480, b+464, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	Fn9552(m, b+752, b+448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, _consts[60])) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, _consts[61])) = aT
h:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	k = 35131488
	q = 4310808
	r = 4310736
i:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	bM = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bM
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	Fn10157(m, b+880, b+432, 125840, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	Fn10157(m, b+864, b+416, 220888, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	Fn9870(m, b+928, b+400, b+384, b+368)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	Fn10157(m, b+752, b+352, 225600, 4310880)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	bN = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	Fn10157(m, b+752, b+336, 473984, 4310952)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	if 1 < uint64(o+-1) {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
k:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	t = 3
	Fn9120(m, b+816, t)
	a = m.M
	bR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = e + base.I32_trunc_sat_f64_u(bR)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bE)
	bS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bS
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bN
	bT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bT
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if u != 0 {
		goto l
	}
	ax = Fn10115(m, 477752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ax)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn9394(m, b+752, b+64, 2292288, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
m:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	bI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = b + 2992
		return
	}
a:
	return
c:
	S = *(*int32)(unsafe.Add(a, _consts[63]))
	if S != 0 {
		goto n
	}
	T = Fn10115(m, 477024)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(T)
	U = Fn10115(m, 477048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	aC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	Fn9552(m, b+752, b+592)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	Fn9136(m, b+752, b+576, b+560, b+544, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	Fn9552(m, b+752, b+528)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, _consts[63])) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, _consts[64])) = aK
n:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	k = 35131472
	q = 4310664
	r = 4310592
	goto i
g:
	if v == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	R = Fn10003(m, b+608)
	a = m.M
	if R == 0 {
		goto d
	}
	goto c
e:
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	if ak != 0 {
		goto o
	}
	al = Fn10115(m, 477640)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(al)
	am = Fn10115(m, 477664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	Fn9552(m, b+752, b+304)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	Fn9136(m, b+752, b+288, b+272, b+256, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn9552(m, b+752, b+240)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, _consts[65])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, _consts[66])) = bl
o:
	G = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn10157(m, b+800, b+224, 125840, 4311024)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn9870(m, b+784, b+208, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn10157(m, b+752, b+160, 473984, 4311096)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	Fn9120(m, b+768, 2)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	g = e + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bP
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if s != 0 {
		goto p
	}
	au = Fn10115(m, 477704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(au)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	Fn9394(m, b+752, b+144, 2292216, b+128)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
q:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn9870(m, b+848, b+112, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto k
j:
	if o == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	aj = Fn10003(m, b+320)
	a = m.M
	if aj == 0 {
		goto f
	}
	goto e
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto q
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	goto m
}
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, e, x, l, j, y, o, z, aj, ak, r, n int32
	var A, al, am, B, an, s, C, D, f, E, t, ao, ap, aq, F, ar int32
	var as, at, au, av, G, H, I, aw, J, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, K, L int32
	var c, N, O, aK, g, aL, u, P, aM, aN, h, i, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, v, a1, R, a2, a3, S int64
	var k, a4, a5, a6, T, U, a7, a8, a9, ba, p, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, V, bl, bm, W, X, bn, bo, bp, bq, br, bs int64
	var Y, Z, aa, ab, bt, bu, bv, bw, q, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, ac, bX, d, bY, bZ, b0, w, b1, ad, ae float64
	af = m.G0
	b = af - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+800)) < 131073 {
		goto i
	}
	Fn8678(m, b+800)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	ai = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 3
	l = Fn10114(m, ai, x)
	a = m.M
	j = e + l
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bT
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(x) {
		goto q
	}
	Fn10056(m, l)
	a = m.M
q:
	bU = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bU
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto r
	}
	Fn10056(m, l)
	a = m.M
r:
	Fn9120(m, b+640, 2)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*float64)(unsafe.Add(a, uint32(l0))) = bV
	y = Fn10115(m, 429880)
	a = m.M
	o = e + y
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1 {
		goto s
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	r = e
	n = aj
	A = z
t:
	if uint32(A) <= uint32(n) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(al) <= uint32(n) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+am)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	h = 1
	d = base.F64_reinterpret_i64(g)
j:
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	s = base.I32_wrap_i64(h)
	if uint32(s) < 3 {
		goto v
	}
	Fn10056(m, l)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 72 {
		goto w
	}
	if h != 1 {
		goto c
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(d)
x:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(bY)
	t = e + E
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ao) <= uint32(f) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ap) <= uint32(f) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aq+f<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	if base.I32_wrap_i64(v) != 0 {
		S = v
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(E)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	Fn9424(m, b+752, b+432, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	S = a3
z:
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	k = S
	w = b0
A:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	Fn8719(m, b+640, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto f
	}
	if k == 0 {
		goto m
	}
	G = base.I32_trunc_sat_f64_u(w)
	if k != 7 {
		goto B
	}
	if G == 0 {
		goto m
	}
B:
	H = Fn10114(m, l, 1)
	a = m.M
	I = e + H
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(I)+8)) = d
	aw = Fn10113(m, ak+2607, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aw)
	J = base.I32_wrap_i64(k)
	if J == 81 {
		goto C
	}
	if J != 72 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+G)+12))
	if ax == 0 {
		goto E
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	Fn10157(m, b+704, b+256, 97256, 3685776)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	Fn9870(m, b+720, b+240, b+224, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
F:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
n:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	if s != 1 {
		goto G
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn9292(m, b+640, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	K = n + 1
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if K < L {
		r = r + 8
		n = K
		A = L
		goto t
	}
s:
	m.G0 = b + 2848
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(y)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	Fn9424(m, b+640, b+544, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+640))
	h = aN
	d = bX
	goto j
u:
	if g&4398046511104 == 0 {
		goto H
	}
	B = b + 640
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = aL
	ac = bW
I:
	if base.I32_wrap_i64(u) != 0 {
		h = u
		d = ac
		goto j
	}
	goto b
H:
	u = int64(uint64(g)>>43) & 255
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto I
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	goto e
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	k = a0
	w = bZ
	goto A
c:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Fn9878(m, b+640, b+496, b+480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto g
w:
	if h != 1 {
		goto c
	}
	if C&-129 != 67 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	Fn9060(m, b+640, b+528, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto J
	}
	D = 0
K:
	f = D
	goto x
J:
	D = -1
	goto K
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	Fn9878(m, b+640, b+464, b+448)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
y:
	if i&4398046511104 != 0 {
		F = b + 640
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
o:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bE
	goto n
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	Fn9106(m, b+640, b+304, b+288, b+272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	goto o
m:
	Fn10017(m, 42, 97192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn10157(m, b+672, b+144, 97256, 6212688)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	Fn9870(m, b+736, b+128, b+112, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto n
C:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	Fn8778(m, b+576, b+400)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(V+-1) {
		goto L
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto p
	}
	goto h
E:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	Fn8733(m, b+640, b+192, b+176, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	goto F
p:
	W = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	Fn10157(m, b+656, b+368, 97256, 6212616)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	Fn9870(m, b+688, b+352, b+336, b+320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto o
L:
	if V == 0 {
		goto h
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	aB = Fn10003(m, b+384)
	a = m.M
	if aB == 0 {
		goto h
	}
	goto p
G:
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	Fn9292(m, b+640, b+80, b+64, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, d, h, c, ap, aq, ar, i, as, at int32
	var au, j, av, aw, ax, ay, az, k, aA, aB, aC, l, aD, aE, aF, aG int32
	var aH, aI, n, aJ, aK, aL, o, aM, aN, aO, p, aP, aQ, aR, q, aS int32
	var aT, aU, r, aV, aW, aX, s, aY, aZ, t, a0, a1, a2 int32
	var e, u, a3, a4, v, w, a5, a6, a7, a8, x, a9, ba, y, z, bb int64
	var bc, A, B, bd, be, C, D, bf, bg, E, F, bh, bi, G, H, bj int64
	var bk, I, J, bl, bm, K, L, bn, bo, N, O, bp, bq, P, Q, br int64
	var bs, R, S, bt, bu, T, U, bv, bw, V, W, bx, by, X, Y, bz int64
	var bA, Z, aa, bB, bC, ab, ac, ad, bD, bE, ae, af, bF, f, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var ag, ah, bU, bV, g, ai, bW float64
	aj = m.G0
	b = aj - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1040)) < 131073 {
		goto f
	}
	Fn8678(m, b+1040)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto g
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto e
	}
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	Fn10157(m, b+1024, b+656, 97528, 2648544)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	c = h + base.I32_trunc_sat_f64_u(bU)
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ap + -7 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 15:
		goto r
	}
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto s
	}
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 3088
	return
d:
	return
e:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto t
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if u == 0 {
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a4
	am = Fn10003(m, b+672)
	a = m.M
	if am != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(ae == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = g
	ai = float64(0)
	if base.F64_gt(g, ai)|base.F64_lt(g, ai) != 0 {
		goto w
	}
	t = h + l1
	bW = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bW
	af = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	Fn10157(m, b+992, b+160, 6328, 2648616)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	Fn9876(m, b+704, b+144, b+128, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bN
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto x
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
k:
	if d != 195 {
		goto y
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aW
z:
	if s != 74 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	ab = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	aY = Fn10130(m, b+640, b+624)
	a = m.M
	if aY != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto A
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aT
B:
	if r != 74 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	Z = 4681907428046929920
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	aV = Fn10130(m, b+608, b+592)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto C
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aQ
D:
	if q != 74 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	X = 4681956906070179840
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	aS = Fn10130(m, b+576, b+560)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto E
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = aN
F:
	if p != 74 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	V = 4681955256802738176
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	aP = Fn10130(m, b+544, b+528)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto a
n:
	if d != 195 {
		goto G
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aK
H:
	if o != 74 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	T = 4681899181709721600
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	aM = Fn10130(m, b+512, b+496)
	a = m.M
	if aM != 0 {
		goto b
	}
	goto a
r:
	if d != 195 {
		goto I
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aH
J:
	if n != 74 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	br = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	R = 4681905229023674368
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	aJ = Fn10130(m, b+480, b+464)
	a = m.M
	if aJ != 0 {
		goto b
	}
	goto a
p:
	if d != 195 {
		goto K
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = aB
L:
	if l != 74 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	I = 4681951958267854848
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	aD = Fn10130(m, b+448, b+432)
	a = m.M
	if aD != 0 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	K = 4681953607535296512
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	aE = Fn10130(m, b+416, b+400)
	a = m.M
	if aE != 0 {
		goto b
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	N = 4681908527558557696
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aF = Fn10130(m, b+384, b+368)
	a = m.M
	if aF != 0 {
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	P = 4681910176825999360
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	aG = Fn10130(m, b+352, b+336)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto M
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ay
N:
	if k != 74 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	G = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	aA = Fn10130(m, b+320, b+304)
	a = m.M
	if aA != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto O
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = at
P:
	if j != 74 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	A = 4681901930488791040
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	av = Fn10130(m, b+288, b+272)
	a = m.M
	if av != 0 {
		goto b
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	C = 4681950309000413184
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	aw = Fn10130(m, b+256, b+240)
	a = m.M
	if aw != 0 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	E = 4681903579756232704
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	ax = Fn10130(m, b+224, b+208)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto Q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = aq
R:
	if i != 74 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = x
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	y = 4681900830977163264
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	as = Fn10130(m, b+192, b+176)
	a = m.M
	if as != 0 {
		goto b
	}
	goto a
Q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ar
	goto R
O:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = au
	goto P
M:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = az
	goto N
K:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aC
	goto L
I:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aI
	goto J
G:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aL
	goto H
E:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aO
	goto F
C:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aR
	goto D
A:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = aU
	goto B
y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aX
	goto z
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
u:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(ae == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bV) == 0))
	goto v
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto c
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var P, a, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq, ar, as int32
	var at, au, av int32
	var c, aw, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, h, aY int64
	var aZ, a0, a1, a2, a3, i, a4, a5, j, k, a6, a7, a8, a9, d, ba int64
	var bb, bc, bd, be, bf, l, bg, bh, n, o, bi, bj, p, q, r, s int64
	var t, e, u, bk, bl, v, w, bm, bn, x, bo, bp, y, z, A, B int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, C, D, bM, bN int64
	var E, F, G, H, I, J, K, L, N, O float64
	_ = ah
	P = m.G0
	a = P - 3184
	m.G0 = a
	if 33030144 <= uint32(a+1136) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Q-(a+1136)) < 131073 {
		goto d
	}
	Fn8678(m, a+1136)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	c = 0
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
	aw = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ax
	Fn10157(m, a+1120, a+736, 104176, 5395056)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aB
	Fn9881(m, a+944, a+720, a+704)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(g+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+944))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	aS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aT
	Fn10157(m, a+1104, a+576, 105616, 5395416)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aX
	Fn9881(m, a+928, a+560, a+544)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(h+-1) {
		goto l
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+928))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
b:
	av = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if av == 0 {
		goto m
	}
	C = 2
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = C
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	bM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bN
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 3184
	return
a:
	return
e:
	aE = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aF
	Fn10157(m, a+1104, a+672, 214592, 5395272)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aH
	Fn10157(m, a+1088, a+656, 368, 5395344)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aL
	Fn7444(m, a+1072, a+640, a+624)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if Y == 0 {
		goto n
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aP
	Fn10004(m, l0, a+608, a+592)
	b = m.M
	goto c
k:
	if g == 0 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aD
	U = Fn10003(m, a+688)
	b = m.M
	if U == 0 {
		goto f
	}
	goto e
n:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aR
	goto c
g:
	a0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a1
	Fn10157(m, a+1088, a+512, 214592, 5395488)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a3
	Fn10157(m, a+1072, a+496, 130528, 5395560)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(i+-1) {
		goto o
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto b
	}
h:
	j = 4682411554128265216
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = k
	a6 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	Fn9900(m, a+912, a+464, a+448)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = a9
	ag = *(*int32)(unsafe.Add(b, _consts[16]))
	ah = Fn10113(m, ag+8534, l2)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bf
	Fn7441(m, a+880, a+432, l2, a+416, a+400, a+384, a+368)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if 1 < uint64(l+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+880))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
q:
	n = 4682409355105009664
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = o
	bi = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	Fn9900(m, a+912, a+336, a+320)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	Fn10157(m, a+912, a+304, 214592, 5395632)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = s
	t = 4694306139637022720
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = r
	Fn9329(m, a+1024, a+288, a+272)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bl
	Fn10157(m, a+912, a+256, 97528, 5395704)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = v
	f = Fn10129(m, a+240, 102208, 10)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_s(f)
	if f == 0 {
		goto r
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bn
	Fn8778(m, a+784, a+224)
	b = m.M
	x = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(x+-1) {
		goto s
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+784))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto i
	}
j:
	by = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bz
	Fn10157(m, a+992, a+96, 368, 5395848)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bD
	Fn8800(m, a+1008, a+80, a+64)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
t:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bF
r:
	au = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if au == 0 {
		goto u
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bJ
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto c
l:
	if h == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aZ
	ab = Fn10003(m, a+528)
	b = m.M
	if ab == 0 {
		goto b
	}
	goto g
o:
	if i == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a5
	ae = Fn10003(m, a+480)
	b = m.M
	if ae != 0 {
		goto b
	}
	goto h
p:
	if l == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bh
	aj = Fn10003(m, a+352)
	b = m.M
	if aj == 0 {
		goto b
	}
	goto q
i:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = z
	A = 4681413747326058496
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	Fn9303(m, a+976, a+192, a+176, 1389047385)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = br
	Fn10157(m, a+960, a+160, 368, 5395776)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bx
	Fn9870(m, a+1008, a+144, a+128, a+112)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
s:
	if x == 0 {
		goto j
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bp
	ao = Fn10003(m, a+208)
	b = m.M
	if ao == 0 {
		goto j
	}
	goto i
u:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bL
	goto c
m:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
}
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, aD, aE, C, c, h, aF, i, s, aG, D, E, F, aH, aI int32
	var G, j, aJ, k, t, aK, H, I, J, aL, aM, aN, aO, aP, aQ, K int32
	var aR, aS, aT, aU, L, N, O, aV, P, Q, R, S, g, aW, l, u int32
	var aX, T, U, V, W, aY, aZ, a0, X, n, a1, o, v, a2, Y, Z int32
	var aa, a3, a4, ab, p, a5, q, w, a6, ac, ad, ae, a7, a8, a9, ba int32
	var bb int32
	var d, bc, bd, be, bf, bg, bh, x, y, af, ag, bi, bj, bk, bl, bm int64
	var bn, ah, ai, bo, bp, bq, br, bs, bt, aj, ak, bu, bv, al, bw, bx int64
	var by, am, an, bz, bA, bB, bC, bD, bE, bF, bG, bH, r, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, ao, bR, bS, bT, bU, bV, bW, bX, bY, ap int64
	var aq, ar, as, bZ, b0, b1, b2, b3, b4, b5, b6, at, au, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, av int64
	var ch, ci, cj, ck, cl, cm, e, aw, z, ax, f, ay, A, az, B, cn float64
	var aA, aB, co, cp, cq, cr float64
	aC = m.G0
	b = aC - 2736
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+656)) < 131073 {
		goto c
	}
	Fn8678(m, b+656)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto k
	}
	h = C
l:
	if h == 0 {
		i = C
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aF
m:
	if i == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[68])))
	if int32(uint32(s)>>16) != i {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + aG
	E = s & 65535
	F = E << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bf
	ci = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = ci
n:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	af = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	Fn9870(m, b+2720, b+448, b+432, b+416)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	G = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bk == 7 {
		goto o
	}
	j = G
p:
	if j == 0 {
		k = G
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aJ
q:
	if k == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[69])))
	if int32(uint32(t)>>16) != k {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aK
	I = t & 65535
	J = I << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bl
	ck = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = ck
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	Fn9881(m, b+2720, b+384, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	Fn10157(m, b+640, b+352, 97528, 3949440)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	aO = Fn10129(m, b+336, 97848, 23)
	a = m.M
	if aO == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto t
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	ak = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn9303(m, b+608, b+320, b+304, 1230706525)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	K = c + l1
	cl = *(*float64)(unsafe.Add(a, uint32(K)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cl
	al = int64(*(*uint8)(unsafe.Add(a, uint32(K)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn10157(m, b+560, b+288, 442360, 6224424)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	Fn10157(m, b+544, b+272, 442448, 6224496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if base.I32_wrap_i64(am) == 4 {
		goto u
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if an&4294967295 != 4 {
		goto v
	}
u:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	Fn9070(m, b+2720, 7, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	r = bD
	B = cm
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = B
	S = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bI == 7 {
		goto x
	}
	g = S
y:
	if g == 0 {
		l = S
		goto z
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	l = aW
z:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[70])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + aX
	U = u & 65535
	V = 3
	W = U << (uint(V) % 32)
	*(*float64)(unsafe.Add(a, uint32(T+W+u&65528)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < uint32(V) {
		goto g
	}
	Fn10056(m, g)
	a = m.M
g:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
b:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	ab = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b3 == 7 {
		goto A
	}
	p = ab
B:
	if p == 0 {
		q = ab
		goto C
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a5
C:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[71])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + a6
	ad = w & 65535
	ae = ad << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b4
	cr = *(*float64)(unsafe.Add(a, uint32(ac+ae+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cr
D:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	Fn10157(m, b+592, b+48, 127912, 3949800)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	Fn9870(m, b+2720, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto E
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
F:
	m.G0 = b + 2736
	return
a:
	return
k:
	h = base.I32_trunc_sat_f64_u(ch)
	goto l
d:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn9162(m, b+2720, b+464, 444056, 3949296)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(cj)
	goto p
e:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	Fn9162(m, b+2720, b+400, 444040, 3949368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	Fn10157(m, b+624, b+160, 128088, 3949584)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(ao+-1) {
		goto G
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto i
	}
	goto b
v:
	if am == 1 {
		L = b + 608
		goto H
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	Fn9067(m, b+2720, b+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = b + 2720
H:
	e = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
J:
	if an == 1 {
		P = b + 544
		goto K
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	Fn9067(m, b+496, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = b + 496
K:
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
M:
	r = 1
	B = base.F64_convert_i32_s(R | O)
	goto w
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		N = 0
		goto N
	}
	aw = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aw)), e)
	if base.F64_lt(z, float64(0)) != 0 {
		goto O
	}
	ax = z
P:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
N:
	O = N
	goto J
O:
	ax = base.F64_add(z, aw)
	goto P
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		Q = 0
		goto Q
	}
	ay = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ay)), f)
	if base.F64_lt(A, float64(0)) != 0 {
		goto R
	}
	az = A
S:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
Q:
	R = Q
	goto M
R:
	az = base.F64_add(A, ay)
	goto S
x:
	g = base.I32_trunc_sat_f64_u(cn)
	goto y
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn9166(m, b+2720, b+192, 444232, b+176, 3949512, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto g
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	X = 0
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bV == 7 {
		goto T
	}
	n = X
U:
	if n == 0 {
		o = X
		goto V
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a1
V:
	if o == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[72])))
	if int32(uint32(v)>>16) != o {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + a2
	Z = v & 65535
	aa = Z << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bW
	cp = *(*float64)(unsafe.Add(a, uint32(Y+aa+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = cp
W:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	ar = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	Fn9870(m, b+2720, b+112, b+96, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
G:
	if ao == 0 {
		goto b
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	a0 = Fn10003(m, b+144)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto i
T:
	n = base.I32_trunc_sat_f64_u(co)
	goto U
j:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bY
	Fn9162(m, b+2720, b+128, 444056, 3949656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto W
A:
	p = base.I32_trunc_sat_f64_u(cq)
	goto B
h:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	Fn9162(m, b+2720, b+64, 443768, 3949728)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto D
E:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto F
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, d, ag, f, ah, e, c, i, ai, aj, ak, r, j int32
	var al, s, am, an, ao, ap, aq, ar, as, at, au, av, t, u, aw, v int32
	var w, ax, x, y, ay, z, A, az, aA, aB, aC, aD, aE, aF, aG, B int32
	var h, aH, C, aI, aJ, aK, aL int32
	var g, aM, aN, D, aO, aP, aQ, E, F, aR, aS, aT, aU, aV, aW, aX int64
	var aY, G, aZ, a0, a1, a2, a3, H, a4, a5, a6, a7, a8, I, a9, ba int64
	var bb, bc, bd, J, be, bf, bg, K, k, bh, L, N, l, bi, O, P int64
	var n, bj, Q, o, bk, R, S, bl, bm, p, bn, bo, bp, q, bq, br int64
	var bs, T, bt, bu, U, bv, bw, V, W, bx, by, X, bz, bA, bB, Y int64
	var Z int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR float64
	var bS, bT, aa, ab, ac float64
	ad = m.G0
	b = ad - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	d = Fn10114(m, l1, 13)
	a = m.M
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = Fn10113(m, f+2601, ag)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ah)
	Fn10056(m, d)
	a = m.M
	ai = Fn10113(m, f+2603, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(ai)
	Fn10056(m, d)
	a = m.M
	aj = Fn10113(m, f+2602, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(aj)
	Fn10056(m, d)
	a = m.M
	ak = Fn10113(m, f+2605, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(ak)
	Fn10056(m, d)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
	r = 2
	Fn9120(m, b+656, r)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = e + base.I32_trunc_sat_f64_u(bC)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(al)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if s != 0 {
		goto d
	}
	am = Fn10115(m, 429160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(am)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	Fn9394(m, b+576, b+464, 2252616, b+448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	Fn9304(m, b+576, b+432, b+416, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn10113(m, f+2619, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	Fn9166(m, b+672, b+384, 429184, b+368, 3685848, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	bD = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bD
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn9166(m, b+576, b+352, 429912, b+336, 3685920, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	bE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bE
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	Fn9166(m, b+576, b+320, 429928, b+304, 3685992, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	bF = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bF
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn9166(m, b+576, b+288, 221328, b+272, 3686064, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	bG = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bG
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Fn9166(m, b+576, b+256, 429952, b+240, 3686136, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(t)
	u = e + t
	K = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1744)))
	bH = *(*float64)(unsafe.Add(a, uint32(u)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	Fn9881(m, b+576, b+224, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+576))
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bI
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(v)
	w = e + v
	N = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1760)))
	bJ = *(*float64)(unsafe.Add(a, uint32(w)+1752))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9881(m, b+576, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = bK
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(x)
	y = e + x
	P = int64(*(*uint8)(unsafe.Add(a, uint32(y)+576)))
	bL = *(*float64)(unsafe.Add(a, uint32(y)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bL
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn9881(m, b+624, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(z)
	A = e + z
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1776)))
	bM = *(*float64)(unsafe.Add(a, uint32(A)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	Fn9881(m, b+576, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+576))
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bN
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if S == 0 {
		goto c
	}
	if S != 7 {
		goto j
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto c
	}
j:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	Fn10157(m, b+576, b+96, 128504, 3686208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	bP = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bP
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn10157(m, b+576, b+80, 177664, 3686280)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bQ
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn10157(m, b+608, b+64, 112280, 3686352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bR
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	Fn10157(m, b+576, b+48, 178208, 3686424)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+576))
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bS
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	Fn10157(m, b+576, b+32, 217904, 3686496)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bT
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aF = Fn10113(m, f+2617, d)
	a = m.M
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	aa = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aa
	aG = Fn10113(m, f+2618, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	ab = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ab
	B = 2
	Fn9120(m, b+576, B)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	ac = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = e + base.I32_trunc_sat_f64_u(ac)
	aH = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aH)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	if C != 0 {
		goto p
	}
	aI = Fn10115(m, 430008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aI)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn9394(m, b+576, b+16, 2253048, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = ac
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2736
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(C)
	goto q
}
func Fn9375(m *base.Module) int32 {
	b := m.M
	var ax, a, f, ay, az, aA, c, e, g, h, i, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var j int32
	var k, l, n, o, p, d, aW, q, r, s, t, aX, aY, u, v, w int64
	var x, aZ, a0, y, z, A, B, a1, a2, C, D, E, F, a3, a4, G int64
	var H, I, J, a5, a6, K, L, N, O, a7, a8, P, Q, R, S, a9 int64
	var ba, T, U, V, W, bb, bc, X, Y, Z, aa, bd, be, ab, ac, ad int64
	var ae, bf, bg, af, ag, ah, ai, bh, bi, aj, ak, al, am, bj, bk, an int64
	var ao, ap, aq, bl, bm, ar, as, bn, bo, bp, bq, at, au, br, bs, bt int64
	var bu, av, aw, bv, bw, bx, by int64
	_ = aR
	ax = m.G0
	a = ax - 1392
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[75]))
	if f != 0 {
		j = f
		goto b
	}
	ay = 0
	az = *(*int32)(unsafe.Add(b, _consts[1]))
	aA = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	c = Fn10049(m, aA, 7)
	b = m.M
	e = az + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = ay
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474978283520
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[75])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(c)
	k = 4678197675814813696
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = k
	l = 4681257066919100416
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d
	Fn9341(m, a+1312, a+816, a+800, a+784, a+768, 3)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 4679241662105387008
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	s = 4681258716186542080
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = t
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aY
	Fn9338(m, a+1312, a+752, a+736, a+720, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = v
	w = 4681256517163286528
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a0
	Fn9338(m, a+1312, a+704, a+688, a+672, 10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	y = 4678206471907835904
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = z
	A = 4681254867895844864
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = B
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a2
	Fn9338(m, a+1312, a+656, a+640, a+624, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = D
	E = 4681251569360961536
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a4
	Fn9338(m, a+1312, a+608, a+592, a+576, 10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = 4679383499105370112
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	I = 4681252668872589312
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = J
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a6
	Fn9338(m, a+1312, a+560, a+544, a+528, 10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = 4679384598616997888
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = L
	N = 4681252119116775424
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = O
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	Fn9338(m, a+1312, a+512, a+496, a+480, 10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = 4679358760093745152
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = Q
	R = 4681254318140030976
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = S
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	Fn9338(m, a+1312, a+464, a+448, a+432, 10)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = 4679242761617014784
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = U
	V = 4681253768384217088
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bc
	Fn9338(m, a+1312, a+416, a+400, a+384, 10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 4679388996663508992
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = Y
	Z = 4681258166430728192
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = be
	Fn9338(m, a+1312, a+368, a+352, a+336, 10)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ab = 4679390096175136768
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ac
	ad = 4681253218628403200
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bg
	Fn9338(m, a+1312, a+320, a+304, a+288, 10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	af = 4679391195686764544
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ag
	ah = 4681255417651658752
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ai
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bi
	Fn9338(m, a+1312, a+272, a+256, a+240, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aj = 4679392295198392320
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	al = 4681255967407472640
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = am
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bk
	Fn9338(m, a+1312, a+224, a+208, a+192, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	an = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ao
	ap = 4681257616674914304
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aq
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bm
	Fn9338(m, a+1312, a+176, a+160, a+144, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ar = 4681251019605147648
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ar
	as = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = as
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bo
	bp = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bq
	Fn9338(m, a+1312, a+128, a+112, a+96, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4635329916471083008
	aQ = *(*int32)(unsafe.Add(b, _consts[79]))
	if aQ != 0 {
		goto e
	}
	aR = Fn9374(m)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = at
	au = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = au
	br = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = at
	Fn9338(m, a+1312, a+80, a+64, a+48, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	av = 4676866167233576960
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aw
	*(*int64)(unsafe.Add(b, uint32(a))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bw
	bx = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = by
	Fn9338(m, a+1312, a+32, a+16, a, 2)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[75]))
	j = aV
b:
	m.G0 = a + 1392
	return j
c:
	i = g
	goto d
a:
	return 0
}
func Fn10025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, b, i, j, k, c, l, n, d, o, p, q int32
	e = l1
	if l0 < 1 {
		goto a
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if g == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	b = int32(uint32(l0) >> 13)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	switch i + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l0)>>4)))) = uint8(e)
	goto a
d:
	if l0&8191 != 0 {
		goto a
	}
	goto b
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	c = k + b*12
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if l&8 == j {
		d = b
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = n
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	p = base.I32_rem_u_s(l0-d<<13, o)
	if p == 0 {
		goto b
	}
	goto a
	goto a
}

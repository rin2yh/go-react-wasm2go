package p241

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p240"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198328)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+992)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949216)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1259, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198400, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198184)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195264)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949072)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1257, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198256, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2199048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1056)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195696)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949936)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1269, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2199120, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198616)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195480)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1263, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198688, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, d, c, ae, af, ag, r, ah, ai, aj, ak int32
	var al, h, am, i, s, an, u, v, w, x, ao, ap, aq, ar, as int32
	var y, z, at, au, A, j, B, av, aw, ax, ay, az, C, D, e, E int64
	var aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, F, f, G, H int64
	var aL, aM, l, I, aN, aO, aP, aQ, aR, aS, aT, J, n, K, aU, aV int64
	var aW, aX, L, o, N, aY, aZ, a0, a1, O, P, g, Q, t, R, a2 int64
	var a3, a4, a5, S, p, T, a6, a7, a8, a9, ba, bb, U, q, V, bc int64
	var bd, be, bf, bg, bh, bi, bj int64
	var W, X, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, Y, bu, bv, bw float64
	var bx, by float64
	Z = m.G0
	b = Z - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+1056)) < 131073 {
		goto c
	}
	Fn8678(m, b+1056)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(z+-1) {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 893952)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ad = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = A
	bk = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bk
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = B
	bl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ay
	Fn9876(m, b+3120, b+688, b+672, b+656, b+640)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = az
	bm = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bm
	C = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = C
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aA
	bn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	Fn9121(m, b+992, b+624, b+608, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn9933(m, b+3120, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	bo = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bo
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	bp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bp
	r = Fn10106(m, 0, 2)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	H = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	Fn9121(m, b+896, b+496, b+480, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	Fn10112(m, r, 0, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+r))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = l
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	Fn9933(m, b+3120, b+432, b+416, b+400, b+384, b+368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	bq = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bq
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	br = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	Fn9876(m, b+3120, b+352, b+336, b+320, b+304)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = L
	bs = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bs
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	bt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	Fn9876(m, b+3120, b+288, b+272, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn8869(m, b+1040, b+224, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if base.I32_wrap_i64(t) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = Y
	if t == 7 {
		goto i
	}
	h = 0
j:
	if h == 0 {
		i = ad
		goto k
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = am
k:
	if i == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != i {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	an = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	u = d + an
	v = s & 65535
	w = 3
	x = v << (uint(w) % 32)
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(u+x+s&65528)+8)) = bu
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(w) {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	bv = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bv
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	bw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn9933(m, b+3120, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	bx = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bx
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	by = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	Fn9933(m, b+3120, b+64, b+48, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 3136
	return
g:
	if z == 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	ac = Fn10003(m, b+704)
	a = m.M
	if ac == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = base.I32_trunc_sat_f64_u(Y)
	goto j
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn9166(m, b+3120, b+176, 261248, b+160, 6102096, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var O, a, P, Q, R, S, T, j, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, k, d, l, n, o, ao, ap, aq, ar, as, at, au, av, p, e int64
	var q, aw, ax, ay, r, s, az, aA, f, aB, aC, aD, aE, aF, t, aG int64
	var aH, aI, aJ, aK, aL, u, aM, aN, aO, aP, aQ, aR, aS, v, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, w, g, x int64
	var a8, a9, y, h, z, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, i, bn, bo, bp, bq, br, A, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE int64
	var B, C, D, E, F, bF, bG, G, H, I, bH, bI, J, bJ, K, L float64
	var N float64
	_, _ = ab, ak
	O = m.G0
	a = O - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto e
	}
	P = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(P-(a+864)) < 131073 {
		goto e
	}
	Fn8678(m, a+864)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	k = 4691429611060330496
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = k
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = d
	l = 4691426037647540224
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = l
	Fn9329(m, a+848, a+576, a+560)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = n
	o = 4691430023377190912
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = o
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ao
	aq = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = o
	Fn9898(m, a+736, a+544, a+528, a+512)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l3))) = at
	au = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = av
	T = Fn10129(m, a+496, 266488, 6)
	b = m.M
	if T != 0 {
		goto i
	}
	j = 447456
j:
	U = Fn10115(m, j)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(U)
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	aw = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aw
	Fn9878(m, a+800, a+480, a+464)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ay
	r = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	az = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aA
	Fn9878(m, a+736, a+448, a+432)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	aB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aC
	B = *(*float64)(unsafe.Add(b, uint32(a)+784))
	Fn9889(m, a+672, a+416, a+400)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(t+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+672))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(a)+824))
	ak = base.B2i32(i != 1)
	if i != 1 {
		goto l
	}
	bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bn == 1 {
		goto m
	}
l:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = br
	Fn9558(m, a+736, a+80, a+64)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = A
	bs = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bs
	if i != 1 {
		goto g
	}
	if A != 1 {
		goto g
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+816))
	bI = *(*float64)(unsafe.Add(b, uint32(a)+848))
	L = bH
	N = bI
n:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_add(N, L)
o:
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if an == 0 {
		goto p
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bC
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 2912
	return
a:
	return
i:
	j = 447424
	goto j
f:
	aI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aL
	Fn9889(m, a+656, a+368, a+352)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(u+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+656))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto d
	}
r:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a7
	af = Fn10129(m, a+320, 136408, 1)
	b = m.M
	if af == 0 {
		goto s
	}
	w = 4683926956029247488
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g
	x = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	Fn9329(m, a+736, a+304, a+288)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a9
t:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bf
	ai = Fn10129(m, a+240, 136408, 1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 195
	if ai != 0 {
		goto u
	}
	I = float64(447504)
v:
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = I
	bg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	Fn9898(m, a+736, a+224, a+208, a+192)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l3))) = bm
	goto b
k:
	if t == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	Y = Fn10003(m, a+384)
	b = m.M
	if Y == 0 {
		goto b
	}
	goto f
d:
	ab = base.B2i32(f != 1)
	if f != 1 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if aO == 1 {
		goto x
	}
w:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aS
	Fn9558(m, a+736, a+176, a+160)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = v
	aT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aT
	if f != 1 {
		goto h
	}
	if v != 1 {
		goto h
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+848))
	H = bF
y:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_add(H, B)
z:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ae == 0 {
		goto A
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a3
	Fn10004(m, l0, a+112, a+96)
	b = m.M
	goto c
q:
	if u == 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aa = Fn10003(m, a+336)
	b = m.M
	if aa != 0 {
		goto r
	}
	goto d
h:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aX
	Fn9558(m, a+736, a+144, a+128)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aZ
	goto z
x:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bG = *(*float64)(unsafe.Add(b, uint32(l3)))
	G = base.F64_add(B, bG)
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = G
	H = G
	goto y
A:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a5
	goto c
s:
	y = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = y
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h
	z = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	Fn9329(m, a+736, a+272, a+256)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bb
	goto t
u:
	I = float64(447488)
	goto v
g:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bw
	Fn9558(m, a+736, a+48, a+32)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = by
	goto o
m:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	J = *(*float64)(unsafe.Add(b, uint32(a)+816))
	bJ = *(*float64)(unsafe.Add(b, uint32(l3)))
	K = base.F64_add(J, bJ)
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = K
	L = J
	N = K
	goto n
p:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bE
	goto c
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, j, o, p, at, au, k, av, q int32
	var aw, l, r, s, ax, t, d, ay, u, v, w, x, az, e, aA, y int32
	var aB, aC, aD, aE, aF, aG, f, g, z, A, aH, aI, aJ int32
	var c, B, C, aK, aL, D, aM, aN, E, F, G, H, I, J, aO, aP int64
	var aQ, aR, aS, K, L, N, O, P, aT, aU, aV, aW, aX, aY, Q, R int64
	var S, T, aZ, a0, a1, a2, h, a3, a4, U, a5, a6, a7, V, a8, a9 int64
	var ba, bb, bc, W, bd, be, bf, X, Y, Z, aa, ab, bg, bh, bi, bj int64
	var bk, bl, ac, bm, bn, bo, ad, ae, af, ag, bp, bq, br, bs, ah int64
	var ai, aj, bt, bu, bv, bw, bx, i, ak, al, by, n, bz, bA, bB, bC float64
	var bD, bE float64
	am = m.G0
	b = am - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	C = 4681370866372575232
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	Fn9239(m, b+720, b+512, -498112278)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aq != 6 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn8778(m, b+544, b+416)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(D+-1) {
		goto i
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto d
	}
e:
	Q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(l+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(r)
	s = l + r
	R = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	bw = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn9870(m, b+704, b+304, b+288, b+272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = l
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+704))
	h = a2
	i = bx
	d = t
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h
	if 1 < uint64(h+-1) {
		goto l
	}
	ak = float64(0)
	if base.F64_gt(i, ak)|base.F64_lt(i, ak) == 1 {
		goto f
	}
g:
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	al = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = al
	u = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(u)
	v = d + u
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	by = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	w = 0
	x = Fn10106(m, w, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+x))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(x)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn9873(m, b+2784, b+240, b+224, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = al
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = n
	e = d + l1
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	y = d + aA
	W = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	bz = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	Fn9878(m, b+688, b+192, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aC != 72 {
		goto n
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bA))+12))
	if aD == 0 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+624, b+96, 111680, 2747040)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bB
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9870(m, b+656, b+80, b+64, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 2800
	return
a:
	return
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	Fn10157(m, b+640, b+496, 96720, 6191808)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(k+l1)))
	q = k + av
	bu = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	Fn9876(m, b+2784, b+480, b+464, b+448, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	h = aY
	i = bv
	d = k
	goto k
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	Fn10157(m, b+672, b+384, 96720, 2746968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	p = j + o
	J = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	bt = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn9876(m, b+704, b+368, b+352, b+336, b+320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = j
	goto j
i:
	if D == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	ar = Fn10003(m, b+400)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto d
f:
	n = base.F64_convert_i32_u(l1)
	goto m
l:
	if h == 0 {
		goto g
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	ay = Fn10003(m, b+256)
	a = m.M
	if ay == 0 {
		goto g
	}
	goto f
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn10157(m, b+2784, b+160, 111680, 6191880)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	bD = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bD
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn9870(m, b+2784, b+144, b+128, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = n
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bC
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	f = Fn10049(m, aG, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	z = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn10109(m, f, A, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(f)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn9301(m, b+656, b+z, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, p, d, h, ac, i, l, ad, q, r, s, ae, t int32
	var u, v, af, ag, ah, ai, aj, ak, al, am, an, w, f, ao, j, n int32
	var ap, x, y, z, aq, ar, as, at, au, A, g, av, k, o, aw, B int32
	var C, D, ax, ay, E, az, aA, aB, aC, aD, aE, aF, aG int32
	var c, aH, aI, aJ, aK, aL, F, G, H, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, I, a2, a3, J, a4, a5, K int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, L, bf, bg, N, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, O, bq, br, bs, P, Q, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, R, S, e, T, U, V, W, bD, bE int64
	var bF, bG, bH, X, Y, bI, bJ, bK float64
	Z = m.G0
	b = Z - 2928
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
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
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto i
	}
	h = p
j:
	if h == 0 {
		i = p
		goto k
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ac
k:
	if i == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(l)>>16) != i {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	q = d + ad
	r = l & 65535
	s = r << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	t = q + s + l&65528 + 8
	F = aI
l:
	if base.I32_wrap_i64(F) != 0 {
		goto b
	}
	bG = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.I32_trunc_sat_f64_u(bG) != 0 {
		goto b
	}
	G = 37
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	u = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(u)
	v = d + u
	H = int64(*(*uint8)(unsafe.Add(a, uint32(v)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	bH = *(*float64)(unsafe.Add(a, uint32(v)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bH
	if H != 9 {
		goto m
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	Fn10157(m, b+736, b+416, 3152, 3118560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	Fn9603(m, b+752, b+400, b+384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(I+-1) {
		goto o
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto e
	}
b:
	E = d + l1
	bK = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bK
	O = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	Fn10157(m, b+800, b+112, 376, 3118776)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn8763(m, b+544, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	Q = 4686694151918452736
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	Fn9218(m, b+784, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn9870(m, b+2912, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
		m.G0 = b + 2928
		return
	}
a:
	return
i:
	h = base.I32_trunc_sat_f64_u(bF)
	goto j
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	Fn9162(m, b+2912, b+512, 276920, 3118488)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2920)))
	t = b + 2912
	F = aL
	goto l
p:
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	U = 4688502161351376896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	W = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	Fn9118(m, b+624, b+192, b+176, b+160, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	Fn10015(m, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	Fn10157(m, b+720, b+496, 45176, 6200664)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	Fn10157(m, b+704, b+480, 3152, 6200736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	Fn9870(m, b+752, b+464, b+448, b+432)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
e:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	Fn9878(m, b+688, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	am = Fn10129(m, b+320, 269744, 4)
	a = m.M
	if am == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4688377779098484736
	w = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto t
	}
	f = w
u:
	if f == 0 {
		j = w
		goto v
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	j = ao
v:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(n)>>16) != j {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + ap
	y = n & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+n&65528)+8)) = 4688377779098484736
	aq = 195
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(aq)
	Fn10056(m, f)
	a = m.M
w:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	goto b
o:
	if I == 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	ak = Fn10003(m, b+368)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto e
s:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	Fn9878(m, b+656, b+272, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	at = Fn10129(m, b+240, 276968, 6)
	a = m.M
	if at == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4688501886473469952
	A = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto x
	}
	g = A
y:
	if g == 0 {
		k = A
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	k = av
z:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	B = d + aw
	C = o & 65535
	D = C << 3
	*(*int64)(unsafe.Add(a, uint32(B+D+o&65528)+8)) = 4688501886473469952
	ax = 195
	*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))) = uint8(ax)
	Fn10056(m, g)
	a = m.M
h:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bp
	goto b
t:
	f = base.I32_trunc_sat_f64_u(bI)
	goto u
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn9166(m, b+2912, b+304, 276920, b+288, 3118632, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
x:
	g = base.I32_trunc_sat_f64_u(bJ)
	goto y
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn9166(m, b+2912, b+224, 276920, b+208, 3118704, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var af, a, ag, ah, ai, aj, ak, al, am, an, p, ao, ap, aq, ar, as int32
	var at, au, q, av, r, aw, ax, ay, az, aA, aB, y, k, z, A, s int32
	var aC, aD, i, B, C, aE, aF, aG, D, E, F, G, H, aH, I, J int32
	var aI, aJ, aK int32
	var c, l, K, L, N, aL, aM, aN, aO, t, aP, aQ, u, aR, aS, aT int64
	var O, aU, aV, P, aW, aX, v, aY, Q, R, aZ, a0, a1, a2, a3, a4 int64
	var S, d, T, U, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var n, bh, bi, bj, bk, V, W, bl, bm, bn, bo, bp, bq, X, g, Y int64
	var Z, aa, ab, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, e, ac, w, bA, bB, bC, bD, f, bE, bF, o, bG, h, j, bH float64
	var ad, x, ae float64
	af = m.G0
	a = af - 2960
	m.G0 = a
	if 33030144 <= uint32(a+912) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ag-(a+912)) < 131073 {
		goto d
	}
	Fn8678(m, a+912)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = l
	K = 4694606993506172928
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	Fn9329(m, a+880, a+528, a+512)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = N
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = L
	Fn9898(m, a+896, a+496, a+480, a+464)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = int64(*(*uint32)(unsafe.Add(b, uint32(a)+904)))
	if t != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	ak = *(*int32)(unsafe.Add(b, _consts[0]))
	bz = *(*float64)(unsafe.Add(b, uint32(a)+896))
	al = *(*int32)(unsafe.Add(b, uint32(ak+base.I32_trunc_sat_f64_u(bz))))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(al)
	p = a + 880
e:
	e = *(*float64)(unsafe.Add(b, uint32(p)))
	if base.F64_gt(e, float64(0)) == 0 {
		goto b
	}
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto b
	}
	ao = base.I32_rem_s(base.I32_trunc_sat_f64_s(e), int32(2))
	w = base.F64_convert_i32_s(ao)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = w
	if base.F64_ne(w, float64(0)) != 0 {
		goto f
	}
	if t != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	bA = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+base.I32_trunc_sat_f64_u(bA))))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aq)
	q = a + 880
h:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	bC = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_mul(bC, float64(0.5))
n:
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = S
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	U = 4680778779361017856
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = T
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	Fn9513(m, a+848, a+320, a+304, a+288, a+272, a+256)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	bD = *(*float64)(unsafe.Add(b, uint32(a)+896))
	f = float64(0)
c:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = f
	if t != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	aw = *(*int32)(unsafe.Add(b, uint32(r+base.I32_trunc_sat_f64_u(bD))))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(aw)
p:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if bb != 1 {
		goto i
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if bc != 1 {
		goto i
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+880))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.F64_lt(bE, bF) != 0 {
		goto j
	}
q:
	aK = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aK == 0 {
		goto r
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bw
	Fn10004(m, l0, a+192, a+176)
	b = m.M
s:
	m.G0 = a + 2960
	return
a:
	return
f:
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = X
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	Z = 4694607062225649664
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g
	ab = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	Fn9118(m, a+704, a+64, a+48, a+32, a+16)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	Fn10015(m, a)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aX
	Fn9872(m, a+736, a+384)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = v
	aY = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aY
	if base.I32_wrap_i64(v) != 4 {
		goto t
	}
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = R
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = R
	Fn9070(m, a+736, 3, a+352, a+336)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a2
	goto n
u:
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	aU = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aV
	P = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = O
	Fn9070(m, a+864, 4, a+416, a+400)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.F64_ne(bB, float64(0)) != 0 {
		goto f
	}
	goto g
l:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aQ
	Fn9872(m, a+736, a+448)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	aR = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aR
	if base.I32_wrap_i64(u) == 4 {
		goto u
	}
	if u == 1 {
		p = a + 880
		goto e
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aT
	Fn9067(m, a+736, a+432)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = a + 736
	goto e
b:
	ac = base.F64_trunc(base.F64_mul(e, float64(0.5)))
	w = base.F64_copysign(base.F64_sub(e, base.F64_add(ac, ac)), e)
	goto m
t:
	if v == 1 {
		q = a + 880
		goto h
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a4
	Fn9067(m, a+736, a+368)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = a + 736
	goto h
o:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a8
	Fn9872(m, a+736, a+240)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ba
	goto p
j:
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = f
	o = base.F64_add(f, float64(2))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = o
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	bh = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	bj = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bk
	bG = *(*float64)(unsafe.Add(b, uint32(a)+848))
	Fn9874(m, a+800, a+160, a+144, a+128)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	W = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	bl = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bm
	h = Fn9548(m, a+112, a+96)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = base.F64_mul(f, float64(0.5))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto k
	}
	k = base.I32_trunc_sat_f64_u(j)
v:
	if base.F64_ne(j, base.F64_convert_i32_u(k)) != 0 {
		f = o
		goto c
	}
	z = r + base.I32_trunc_sat_f64_u(bG)
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != -1 {
		H = A
		goto w
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bo
	s = a + 80
	aC = 0
	aD = m.G0
	i = aD - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	bH = *(*float64)(unsafe.Add(b, uint32(s)))
	C = B + base.I32_trunc_sat_f64_u(bH)
	aE = *(*int32)(unsafe.Add(b, uint32(C)+4))
	aF = *(*int32)(unsafe.Add(b, uint32(C)+8))
	aG = *(*int32)(unsafe.Add(b, uint32(aE-aF+B)))
	if aG&2147483647 == 2147483646 {
		G = aC
		goto x
	}
	bp = *(*int64)(unsafe.Add(b, uint32(s)+8))
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(s)))
	*(*int64)(unsafe.Add(b, uint32(i))) = bq
	D = Fn9061(m, i)
	b = m.M
	E = 0
	if E < D {
		goto y
	}
	F = E
z:
	G = F
x:
	m.G0 = i + 16
	H = G
w:
	if uint32(H) <= uint32(k) {
		f = o
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(z)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	*(*uint8)(unsafe.Add(b, uint32(r+aH+k)+4)) = uint8(J)
	f = o
	goto c
i:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bg
	ay = Fn10149(m, a+224, a+208)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto q
	}
	goto j
k:
	if base.F64_gt(j, float64(0)) != 0 {
		goto C
	}
	y = 0
D:
	k = y
	goto v
C:
	y = -1
	goto D
y:
	F = D
	goto z
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		I = 0
		goto E
	}
	ad = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ad)), h)
	if base.F64_lt(x, float64(0)) != 0 {
		goto F
	}
	ae = x
G:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
E:
	J = I
	goto B
F:
	ae = base.F64_add(x, ad)
	goto G
r:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(l0))) = by
	goto s
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198904)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195624)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949792)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1267, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198976, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, i, d, e, L, f, g, N, j, k, l, O, n int32
	var P, Q, R, S, T, o, U, p, q, r, V, W, X, Y, Z, aa int32
	var ab, h, s, ac, ad, ae, af, ag, ah, ai int32
	var c, t, aj, ak, al, am, an, u, v, w, ao, ap, aq, ar, x, y int64
	var as, at, z, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, A, ba, bb int64
	var B, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, C, D, bW, E, F, bX, G, H float64
	I = m.G0
	b = I - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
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
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if t == c {
		goto k
	}
	if t != 2 {
		goto e
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bS) != 1 {
		goto e
	}
k:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aj == 7 {
		goto l
	}
	e = i
m:
	if e == 0 {
		f = i
		goto n
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = L
n:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + N
	k = g & 65535
	l = k << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	u = ak
	n = j + l + g&65528 + 8
o:
	bU = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l5))) = bU
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	w = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	Fn9888(m, b+848, b+672, b+656)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if Q != 72 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+848))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bV))))
	D = base.F64_convert_i32_u(S)
q:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ne(D, float64(1)) != 0 {
		h = o
		goto b
	}
	q = o
r:
	r = q + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(r)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	bW = *(*float64)(unsafe.Add(a, uint32(r)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bW
	if y != 6 {
		goto s
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn8778(m, b+720, b+208)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(z+-1) {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+720))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto g
	}
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn9876(m, b+800, b+80, b+64, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
u:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto w
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2912
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bT)
	goto m
f:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	Fn9162(m, b+752, b+688, 263232, 4156512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	u = an
	n = b + 752
	goto o
b:
	s = h + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(s)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	bX = *(*float64)(unsafe.Add(a, uint32(s)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bX
	if A != 6 {
		goto x
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	Fn8778(m, b+704, b+528)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(B+-1) {
		goto y
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+704))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto i
	}
j:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	Fn9876(m, b+800, b+400, b+384, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
z:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bL
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto B
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto c
C:
	if base.I32_wrap_i64(x) == 1 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	h = U
	goto b
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	Fn9872(m, b+752, b+640)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+752))
	x = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if x != 1 {
		goto C
	}
	D = C
	goto q
D:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.I32_trunc_sat_f64_u(C) != 1 {
		h = p
		goto b
	}
	q = p
	goto r
s:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn10157(m, b+768, b+304, 96720, 6234936)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn9933(m, b+816, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto v
g:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	Fn10157(m, b+784, b+176, 96720, 4156584)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn9933(m, b+800, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto u
t:
	if z == 0 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	V = Fn10003(m, b+192)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto c
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	Fn10157(m, b+768, b+624, 96720, 6235008)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn9933(m, b+816, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
i:
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	Fn10157(m, b+784, b+496, 96720, 4156656)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	Fn9933(m, b+800, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto z
y:
	if B == 0 {
		goto j
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	ac = Fn10003(m, b+512)
	a = m.M
	if ac == 0 {
		goto j
	}
	goto i
B:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto c
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198760)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1040)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195552)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949648)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1265, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198832, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198472)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1008)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195408)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2949360)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1261, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198544, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn4469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ae, a, af, ag, ah, i, B, p, C, D, j, ai, aj, E, ak, F int32
	var t, al, am, G, q, H, l, u, I, an, ao, J, ap, aq, K, L int32
	var e, N, v, ar, as, at, O, au, av, aw, ax, ay, P, az, aA, aB int32
	var aC, Q, R, aD, aE, S, aF int32
	var c, T, f, aG, w, U, aH, aI, n, aJ, aK, aL, aM, aN, aO, g int64
	var aP, x, V, aQ, aR, k, aS, aT, h, aU, y, W, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, r, a9, z, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, s, X, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, Y, bH, o, bI, bJ, Z, bK, d, bL, bM, aa, bN, A, ab float64
	var ac, ad float64
	ae = m.G0
	a = ae - 2704
	m.G0 = a
	if 33030144 <= uint32(a+640) {
		goto j
	}
	af = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(af-(a+640)) < 131073 {
		goto j
	}
	Fn8678(m, a+640)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	bF = *(*float64)(unsafe.Add(b, uint32(l3)))
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	Fn9311(m, a+624, a+448, a+432)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	B = base.I32_trunc_sat_f64_u(bF)
	p = i + B
	C = *(*int32)(unsafe.Add(b, uint32(p)))
	if C < 1 {
		goto k
	}
	D = C
	j = 0
r:
	if uint32(D) <= uint32(j) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(ai) <= uint32(j) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(p)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+aj+j<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	o = base.F64_reinterpret_i64(f)
	n = 1
l:
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aK
	F = j + 1
	t = base.I32_wrap_i64(n)
m:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aM
	Fn10157(m, a+592, a+400, 430656, 3743448)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aO
	Fn9551(m, a+2688, a+384)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	G = base.I32_trunc_sat_f64_u(bI)
	q = i + G
	H = *(*int32)(unsafe.Add(b, uint32(q)))
	if H < 1 {
		goto t
	}
	l = 0
	u = i
	I = H
u:
	if uint32(I) <= uint32(l) {
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(an) <= uint32(l) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(q)+4))
	g = *(*int64)(unsafe.Add(b, uint32(u+ao)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	d = base.F64_reinterpret_i64(g)
	k = 1
n:
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = d
	aS = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aT
	Fn10157(m, a+544, a+352, 430656, 3743520)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if K != 72 {
		goto w
	}
	if k != 1 {
		goto h
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_u(d)
x:
	if 2147483646 < uint32(e) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+544))
	N = base.I32_trunc_sat_f64_u(bL)
	v = i + N
	ar = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(ar) <= uint32(e) {
		goto e
	}
	as = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(as) <= uint32(e) {
		goto e
	}
	at = *(*int32)(unsafe.Add(b, uint32(v)+4))
	h = *(*int64)(unsafe.Add(b, uint32(i+at+e<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	A = base.F64_reinterpret_i64(h)
	r = 1
q:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a9
	Fn10157(m, a+2688, a+224, 139696, 3743592)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = o
	ab = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if z != 1 {
		goto z
	}
	if n != 1 {
		goto b
	}
	if base.F64_eq(ab, o) != 0 {
		goto f
	}
b:
	Q = l + 1
	R = *(*int32)(unsafe.Add(b, uint32(q)))
	if Q < R {
		l = Q
		u = u + 8
		I = R
		goto u
	}
t:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bw
	Fn10157(m, a+2688, a+48, 317016, 3743664)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	X = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = s
	if 1 < uint64(s+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+592))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto i
	}
	goto m
a:
	return
k:
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aF == 0 {
		goto B
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bC
	Fn10004(m, l0, a+16, a)
	b = m.M
C:
	m.G0 = a + 2704
	return
c:
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(B)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = U
	aH = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aH
	Fn9424(m, a+2688, a+416, j)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	o = bH
	n = aI
	goto l
s:
	if f&4398046511104 == 0 {
		goto D
	}
	E = a + 2688
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	Y = bG
	w = aG
E:
	if base.I32_wrap_i64(w) != 0 {
		o = Y
		n = w
		goto l
	}
	goto c
D:
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	w = int64(uint64(f)>>43) & 255
	goto E
F:
	S = *(*int32)(unsafe.Add(b, uint32(p)))
	if F < S {
		D = S
		j = F
		goto r
	}
	goto k
d:
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(G)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = V
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aQ
	Fn9424(m, a+2688, a+368, l)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	d = bK
	k = aR
	goto n
v:
	if g&4398046511104 == 0 {
		goto G
	}
	J = a + 2688
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	Z = bJ
	x = aP
H:
	if base.I32_wrap_i64(x) != 0 {
		d = Z
		k = x
		goto n
	}
	goto d
G:
	Z = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	x = int64(uint64(g)>>43) & 255
	goto H
g:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	A = bN
	r = a8
	goto q
h:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a7
	Fn9878(m, a+2688, a+304, a+288)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
w:
	if K&-129 != 67 {
		goto h
	}
	if k != 1 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a3
	Fn9060(m, a+2688, a+336, a+320)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto I
	}
	L = 0
J:
	e = L
	goto x
I:
	L = -1
	goto J
p:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aZ
	Fn9878(m, a+2688, a+272, a+256)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(N)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	aV = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aV
	Fn9424(m, a+2688, a+240, e)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
y:
	if h&4398046511104 == 0 {
		goto K
	}
	O = a + 2688
	*(*int64)(unsafe.Add(b, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	aa = bM
	y = aU
L:
	if base.I32_wrap_i64(y) != 0 {
		A = aa
		r = y
		goto q
	}
	goto e
K:
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	y = int64(uint64(h)>>43) & 255
	goto L
f:
	if base.I32_wrap_i64(k) != 1 {
		goto M
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bo
	Fn9292(m, a+2688, a+96, a+80, a+64)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
z:
	P = base.I32_wrap_i64(z)
	if P&-129 != 67 {
		goto N
	}
	if t&-129 == 67 {
		goto O
	}
N:
	if P != t {
		goto b
	}
	if t != 4 {
		goto P
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = be
	az = Fn10146(m, a+208, a+192)
	b = m.M
	if az == 0 {
		goto f
	}
	goto b
O:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bi
	aA = Fn10130(m, a+176, a+160)
	b = m.M
	if aA == 0 {
		goto b
	}
	goto f
P:
	if base.I32_trunc_sat_f64_u(ab) == base.I32_trunc_sat_f64_u(o) {
		goto f
	}
	goto b
M:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bu
	Fn9292(m, a+2688, a+144, a+128, a+112)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
i:
	goto F
A:
	if s == 0 {
		goto i
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = by
	aE = Fn10003(m, a+32)
	b = m.M
	if aE != 0 {
		goto m
	}
	goto i
B:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bE
	goto C
}
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, v, d, am, w, an, ao, ap, E, aq, ar, F, as int32
	var at, au, av, aw, G, H, g, ax, I, ay, az, j, l, aA, e, J int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, aK, f, n, aL, aM, aN, K, aO, aP, L, aQ, aR, aS, aT, o int64
	var aU, aV, aW, aX, aY, aZ, a0, p, N, a1, O, q, a2, r, a3, a4 int64
	var a5, a6, P, a7, x, h, Q, R, a8, a9, ba, s, y, S, t, bb int64
	var bc, bd, T, be, bf, bg, U, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var V, bq, br, bs, bt, W, X, bu, bv, Y, Z, aa, ab, bw, z, ac int64
	var ad, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, A, u, bG, bH, bI, bJ, bK, bL, B, bM, bN, bO, C, i, ae float64
	var af, D, bP, ag, k, bQ, bR, ah, ai float64
	_ = am
	aj = m.G0
	b = aj - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+720)) < 131073 {
		goto d
	}
	Fn8678(m, b+720)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	bF = *(*float64)(unsafe.Add(a, uint32(d)+2184))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2192)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bF
	A = base.F64_convert_i32_u(l1)
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = base.B2i32(f == c)
	if f == c {
		goto o
	}
	w = base.I32_trunc_sat_f64_u(u)
	if f != 7 {
		goto e
	}
	if w != 0 {
		goto e
	}
o:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	Fn8719(m, b+560, b+408)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bG, float64(0)) != 0 {
		goto p
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	bH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bH
	if f == c {
		goto q
	}
	E = base.I32_trunc_sat_f64_u(u)
r:
	if f != 7 {
		goto f
	}
	if E != 0 {
		goto f
	}
q:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
s:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn9870(m, b+560, b+280, b+264, b+248)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+560))
	x = aY
	C = bL
t:
	if f == c {
		Q = x
		ae = C
		goto u
	}
	h = x
	i = C
g:
	if f != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto h
	}
	Q = h
	ae = i
u:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	y = Q
	D = ae
i:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = A
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	bP = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	Fn9881(m, b+560, b+216, b+200)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	T = y
	ag = D
v:
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	G = 3
	Fn9120(m, b+624, G)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	H = base.I32_trunc_sat_f64_u(k)
	g = v + H
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ag
	ax = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681374714663272448
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(T)
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bQ
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bg)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	I = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	if I != 0 {
		goto w
	}
	ay = Fn10115(m, 721568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ay)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn9394(m, b+560, b+184, 2476032, b+168)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	j = b + 464
	l = b + 152
	aA = m.G0
	e = aA - 48
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if J == 6 {
		goto y
	}
	if J != 33 {
		goto z
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bn
	Fn8721(m, e+32, e+16)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bp
	Fn8779(m, j, e)
	a = m.M
j:
	m.G0 = e + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(V+-1) {
		goto A
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn10157(m, b+656, b+232, 513560, 5484408)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	s = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	if s == 0 {
		y = h
		D = i
		goto i
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if s != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		y = h
		D = i
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = af
	T = h
	ag = i
	goto v
b:
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = A
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	bM = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = A
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	bN = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bN
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	Fn9881(m, b+592, b+376, b+360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	Fn9870(m, b+560, b+344, b+328, b+312)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	bO = *(*float64)(unsafe.Add(a, uint32(b)+672))
	x = P
	C = bO
	goto t
m:
	if f != 7 {
		goto C
	}
	if F == 0 {
		goto b
	}
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	Fn10157(m, b+672, b+392, 45304, 5483760)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if p == 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if p != 7 {
		h = p
		i = B
		goto g
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		h = p
		i = B
		goto g
	}
	goto b
p:
	if f == c {
		goto b
	}
	F = base.I32_trunc_sat_f64_u(u)
	goto m
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn10157(m, b+640, b+296, 45304, 5483688)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	goto s
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aN
	Fn10157(m, b+560, b+440, 45304, 5483472)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bI
	K = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn8719(m, b+560, b+424)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bJ, float64(0)) != 0 {
		F = w
		goto m
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	bK = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bK
	E = w
	goto r
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(I)
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(bR))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[31]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aD)>>4) & 1)
	goto j
z:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
k:
	Fn9120(m, b+608, 4)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	Fn10157(m, b+560, b+120, 376, 5484480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9306(m, b+560, b+104, b+88)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	aa = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aa) {
		goto E
	}
	ab = aa
F:
	z = ab
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn9895(m, b+576, b+72, b+56, b+40, 1, b+456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto G
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	Fn10004(m, l0, b+24, b+8)
	a = m.M
H:
	m.G0 = b + 2768
	return
A:
	if V == 0 {
		goto l
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	aE = Fn10003(m, b+136)
	a = m.M
	if aE == 0 {
		goto l
	}
	goto k
c:
	z = Y<<43 | base.I64_extend_i32_u(H) | -2251799813685248
	goto n
D:
	if base.F64_ge(k, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	bw = Fn9997(m, k)
	a = m.M
	z = bw
	goto n
E:
	ab = 9221120237041090560
	goto F
G:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto H
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, c, z, A, B, f, g, C, D, E, d int32
	var F, G, H, h, I, J, K, L, N, O, P, Q int32
	var e, j, R, k, l, S, n, T, U, V, W, X, o, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, p, q, ai, aj, ak, al, am, an int64
	var ao, r, ap, aq, s, t, u, ar float64
	v = m.G0
	b = v - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	ao = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn10129(m, b+192, 265928, 1)
	a = m.M
	if z == y {
		goto h
	}
	Fn5927(m, b+288, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5935(m, b+304, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f = base.I32_wrap_i64(k)
	if f|128 != 195 {
		goto e
	}
	g = i + base.I32_trunc_sat_f64_u(r)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != 1 {
		goto e
	}
	if f != 195 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d = D
j:
	if d&65534 == 8204 {
		goto b
	}
	if d == 36 {
		goto b
	}
	if d == 95 {
		goto b
	}
e:
	ap = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ap
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	Fn10157(m, b+240, b+176, 569648, 4489152)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn9870(m, b+224, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(o+-1) {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
f:
	Fn5939(m, b+208, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn10015(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn5927(m, b+320, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn5930(m, b+256, l1, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn10015(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h)
	if h&127 != 67 {
		goto l
	}
	if f&-129 != 67 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn10122(m, b+240, b+64, b+48)
	a = m.M
m:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+240))
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = ar
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto g
	}
	Fn10056(m, l1)
	a = m.M
g:
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4686878869871919104
	Fn10056(m, l1)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2384
	return
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d = E
	goto j
k:
	if o == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	H = Fn10003(m, b+112)
	a = m.M
	if H == 0 {
		goto f
	}
	goto b
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9559(m, b+240, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
l:
	if k != 1 {
		goto c
	}
	if h != 1 {
		goto c
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(r, u)
	goto g
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, as, z, c, e, at, f, r, au, A, B, C, av int32
	var aw, ax, D, g, ay, h, s, az, E, F, G, aA, H, aB, I, i int32
	var aC, j, t, aD, J, K, L, aE, aF, aG, N, k, aH, l, u, aI int32
	var O, P, Q, aJ, aK, aL, aM, R, n, aN, o, v, aO, S, T, U int32
	var aP, aQ, V, p, aR, q, w, aS, W, X, Y, aT, aU, aV int32
	var d, aW, aX, aY, aZ, a0, a1, Z, aa, a2, a3, ab, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, ac, ad, ae, bc, bd, be, bf, bg, af, ag, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, ah, ai, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, aj, ak, bF, bG, bH, bI, bJ, bK int64
	var x, y, al, am, bL, bM, bN, bO int64
	var bP, bQ, an, ao, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 float64
	ap = m.G0
	b = ap - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	Fn9907(m, b+448, b+400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto l
	}
	e = z
m:
	if e == 0 {
		f = z
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = at
n:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + au
	B = r & 65535
	C = B << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	bQ = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bQ
o:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	Fn9881(m, b+432, b+368, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(ab+-1) {
		goto p
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto e
	}
b:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	N = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if br == 7 {
		goto q
	}
	k = N
r:
	if k == 0 {
		l = N
		goto s
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aH
s:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aI
	P = u & 65535
	Q = P << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	bX = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bX
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9881(m, b+544, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aL == 0 {
		goto u
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn9166(m, b+528, b+144, 141216, b+128, 3407496, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto v
	}
	n = R
w:
	if n == 0 {
		o = R
		goto x
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aN
x:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aO
	T = v & 65535
	U = T << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bZ = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bZ
y:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn9881(m, b+448, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto z
	}
	p = V
A:
	if p == 0 {
		q = V
		goto B
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aR
B:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[35])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + aS
	X = w & 65535
	Y = X << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bI
	b1 = *(*float64)(unsafe.Add(a, uint32(W+Y+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = b1
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	al = 4681564380419063808
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		m.G0 = b + 2640
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bP)
	goto m
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9162(m, b+448, b+384, 267976, 3407064)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto o
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	D = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto C
	}
	g = D
D:
	if g == 0 {
		h = D
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ay
E:
	if h == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[36])))
	if int32(uint32(s)>>16) != h {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + az
	F = s & 65535
	G = F << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	bS = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
F:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	H = c + l1
	bT = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bT
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	Fn10157(m, b+496, b+304, 236536, 3407208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto G
	}
	i = I
H:
	if i == 0 {
		j = I
		goto I
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
I:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aD
	K = t & 65535
	L = K << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bV = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bV
J:
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn10157(m, b+464, b+272, 245768, 3407352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn9876(m, b+448, b+256, b+240, b+224, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
p:
	if ab == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	ax = Fn10003(m, b+336)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto e
C:
	g = base.I32_trunc_sat_f64_u(bR)
	goto D
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	Fn9162(m, b+448, b+320, 245448, 3407136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto F
G:
	i = base.I32_trunc_sat_f64_u(bU)
	goto H
k:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn9162(m, b+448, b+288, 245536, 3407280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto J
q:
	k = base.I32_trunc_sat_f64_u(bW)
	goto r
f:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn9162(m, b+448, b+192, 277096, 3407424)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto t
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = base.I32_trunc_sat_f64_u(bY)
	goto w
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Fn9162(m, b+448, b+112, 268064, 3407568)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto y
z:
	p = base.I32_trunc_sat_f64_u(b0)
	goto A
h:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn9162(m, b+448, b+64, 245008, 3407640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, D, c, e, aw, f, r, ax, E, F, G, ay, az int32
	var H, g, aA, h, s, aB, I, J, K, aC, aD, aE, L, i, aF, j int32
	var t, aG, N, O, P, aH, aI, Q, k, aJ, l, u, aK, R, S, T int32
	var aL, aM, aN, U, n, aO, o, v, aP, V, W, X, aQ, aR, Y, p int32
	var aS, q, w, aT, Z, aa, ab, aU, aV, aW int32
	var d, aX, aY, aZ, a0, ac, ad, a1, a2, a3, a4, a5, a6, a7, a8, x int64
	var y, ae, af, a9, ba, ag, bb, bc, bd, be, bf, bg, ah, ai, aj, ak int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, al, am, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, z, A, an, ao, bA, bB, bC, bD, bE, bF, B int64
	var C, ap, aq, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, ar, as, bO, bP, bQ, bR, bS, bT, bU, bV float64
	at = m.G0
	b = at - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto l
	}
	e = D
m:
	if e == 0 {
		f = D
		goto n
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aw
n:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	E = c + ax
	F = r & 65535
	G = F << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	bL = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bL
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	Fn9870(m, b+608, b+416, b+400, b+384)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto p
	}
	g = H
q:
	if g == 0 {
		h = H
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
r:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + aB
	J = s & 65535
	K = J << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	bN = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bN
s:
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	ae = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	Fn9870(m, b+512, b+352, b+336, b+320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ag+-1) {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+512))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto e
	}
f:
	Q = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto u
	}
	k = Q
v:
	if k == 0 {
		l = Q
		goto w
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
w:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+616)))
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aK
	S = u & 65535
	T = S << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bn
	bR = *(*float64)(unsafe.Add(a, uint32(R+T+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bR
x:
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	Fn9881(m, b+576, b+192, b+176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if bm == 0 {
		goto y
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	Fn9166(m, b+560, b+160, 368, b+144, 3264936, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto z
	}
	n = U
A:
	if n == 0 {
		o = U
		goto B
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aO
B:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + aP
	W = v & 65535
	X = W << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	bT = *(*float64)(unsafe.Add(a, uint32(V+X+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bT
C:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	an = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9870(m, b+528, b+112, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 7 {
		goto D
	}
	p = Y
E:
	if p == 0 {
		q = Y
		goto F
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aS
F:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + aT
	aa = w & 65535
	ab = aa << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	bV = *(*float64)(unsafe.Add(a, uint32(Z+ab+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bV
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	ap = 4681901930488791040
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
G:
	m.G0 = b + 2672
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bK)
	goto m
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	Fn9162(m, b+528, b+432, 269176, 3264648)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(bM)
	goto q
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	Fn9162(m, b+528, b+368, 264544, 3264720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto s
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto H
	}
	i = L
I:
	if i == 0 {
		j = L
		goto J
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
J:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[43])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aG
	O = t & 65535
	P = O << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bP = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bP
K:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	ak = 4681910176825999360
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	Fn9876(m, l0, b+272, b+256, b+240, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto G
t:
	if ag == 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	aE = Fn10003(m, b+304)
	a = m.M
	if aE == 0 {
		goto f
	}
	goto e
H:
	i = base.I32_trunc_sat_f64_u(bO)
	goto I
k:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn9162(m, b+528, b+288, 245008, 3264792)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto K
u:
	k = base.I32_trunc_sat_f64_u(bQ)
	goto v
g:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	Fn9162(m, b+528, b+208, 289088, 3264864)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto x
z:
	n = base.I32_trunc_sat_f64_u(bS)
	goto A
h:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	Fn9162(m, b+528, b+128, 268080, 3265008)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto C
D:
	p = base.I32_trunc_sat_f64_u(bU)
	goto E
i:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn9162(m, b+528, b+64, 245008, 3265080)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, g, K, L, h, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, i, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am int32
	var c, f, an, ao, ap, aq, j, k, ar, as, at, au, d, av, aw, ax int64
	var ay, az, aA, aB, aC, l, aD, aE, aF, aG, aH, aI, n, o, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, p, q, aR, aS, aT, aU, e, aV, aW, aX int64
	var aY, aZ, a0, r, s, t, u, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, v, bd, be, w, x, y, z, bf, bg, bh, bi, A, B int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC int64
	var bD, C, D, bE, E, F float64
	G = m.G0
	b = G - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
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
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if J != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4683507217465344000
l:
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if f == 0 {
		goto e
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = base.I32_trunc_sat_f64_u(bD)
	if f != 7 {
		goto m
	}
	if g == 0 {
		goto e
	}
m:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = Fn10113(m, K+5888, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(L)
	h = base.I32_wrap_i64(f)
	if h == 81 {
		goto n
	}
	if h != 72 {
		goto o
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O+g)+12))
	if P == N {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn10157(m, b+768, b+480, 97256, 5512632)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	Fn9870(m, b+800, b+464, b+448, b+432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if i == 81 {
		goto r
	}
	if i != 72 {
		goto s
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(bE))+12))
	if ac == aa {
		goto t
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Fn10157(m, b+752, b+176, 97264, 5512776)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn9870(m, b+784, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ba
g:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto v
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn10004(m, l0, b+16, b)
	a = m.M
w:
	m.G0 = b + 2896
	return
a:
	return
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a0
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	Fn9106(m, b+800, b+528, b+512, b+496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn10157(m, b+736, b+368, 97256, 6293184)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	Fn9870(m, b+816, b+352, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
n:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	Fn8778(m, b+688, b+624)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(l+-1) {
		goto x
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto i
	}
	goto b
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	Fn8733(m, b+800, b+416, b+400, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
i:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	Fn10157(m, b+768, b+592, 97256, 5512704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	Fn9870(m, b+800, b+576, b+560, b+544)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
x:
	if l == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	T = Fn10003(m, b+608)
	a = m.M
	if T == 0 {
		goto b
	}
	goto i
j:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bw
	goto g
c:
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	Fn9179(m, b+784, b+208, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
s:
	A = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn10157(m, b+720, b+80, 97264, 6293256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn9870(m, b+640, b+64, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	goto g
r:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	Fn8778(m, b+656, b+304)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(v+-1) {
		goto y
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+656))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto k
	}
	goto c
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn9192(m, b+784, b+112, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
k:
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	Fn10157(m, b+752, b+272, 97264, 5512848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9870(m, b+784, b+256, b+240, b+224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto j
y:
	if v == 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	ag = Fn10003(m, b+288)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto k
v:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto w
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, ap, c, z, aq, ar, as, at, d, au, e, n, av int32
	var A, B, C, aw, ax, ay, az, aA, D, f, aB, g, o, aC, E, F int32
	var G, aD, aE, aF, aG, H, h, aH, i, p, aI, I, J, K, aJ, aK int32
	var L, j, aL, k, q, aM, N, O, P, aN, aO int32
	var aP, aQ, aR, Q, R, S, T, aS, aT, U, V, aU, aV, aW, aX float64
	var W, aY, aZ, a0, X, Y, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, r, s, Z, l, aa, bh, bi, ab, bj, bk int64
	var bl, bm, ac, bn, bo, bp, bq, br, bs, t, u, ad, ae, bt, bu, af int64
	var bv, bw, ag, ah, bx, by, bz, bA, bB, bC, v, w, ai, aj, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, x, y, ak, al, bL, bM, bN, bO int64
	am = m.G0
	b = am - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+768)) < 131073 {
		goto d
	}
	Fn8678(m, b+768)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	ap = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = c + l1
	aP = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aP
	W = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn10157(m, b+720, b+512, 376, 2967576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	Fn8763(m, b+688, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	Y = 4687663371418337280
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	Fn9218(m, b+704, b+480, b+464, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	Fn9870(m, l0, b+432, b+416, b+400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bc
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto l
	}
	d = 0
m:
	if d == 0 {
		e = ap
		goto n
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = au
n:
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(n)>>16) != e {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + av
	B = n & 65535
	C = B << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	aR = *(*float64)(unsafe.Add(a, uint32(A+C+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aR
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	Z = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	aa = 4687651276790431744
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn9876(m, b+640, b+368, b+352, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ab+-1) {
		goto p
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+640))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto f
	}
c:
	m.G0 = b + 2816
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(aQ)
	goto m
e:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn9162(m, b+656, b+384, 244760, 2967648)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto o
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	Fn10157(m, b+752, b+288, 146256, 2967720)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ac+-1) {
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+752))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto g
	}
b:
	L = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH == 7 {
		goto r
	}
	j = L
s:
	if j == 0 {
		k = L
		goto t
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aL
t:
	if k == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[45])))
	if int32(uint32(q)>>16) != k {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aM
	O = q & 65535
	P = O << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	aX = *(*float64)(unsafe.Add(a, uint32(N+P+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aX
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	ak = 4687666669953220608
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9876(m, b+656, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
p:
	if ab == 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	ay = Fn10003(m, b+304)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto f
g:
	D = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto u
	}
	f = D
v:
	if f == 0 {
		g = D
		goto w
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aB
w:
	if g == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(o)>>16) != g {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aC
	F = o & 65535
	G = F << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	aT = *(*float64)(unsafe.Add(a, uint32(E+G+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aT
x:
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	ad = 4687665020685778944
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	Fn9870(m, b+592, b+240, b+224, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(af+-1) {
		goto y
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto b
	}
z:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	ah = 4684265330732695552
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn8736(m, b+656, b+176, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto A
	}
	h = H
B:
	if h == 0 {
		i = H
		goto C
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aH
C:
	if i == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != i {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aI
	J = p & 65535
	K = J << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	aV = *(*float64)(unsafe.Add(a, uint32(I+K+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aV
D:
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	ai = 4687665570441592832
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn9876(m, b+656, b+128, b+112, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
q:
	if ac == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	aA = Fn10003(m, b+272)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto g
u:
	f = base.I32_trunc_sat_f64_u(aS)
	goto v
j:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn9162(m, b+656, b+256, 245184, 2967792)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
y:
	if af == 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	aF = Fn10003(m, b+192)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto z
A:
	h = base.I32_trunc_sat_f64_u(aU)
	goto B
k:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	Fn9162(m, b+656, b+144, 244464, 2967864)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
r:
	j = base.I32_trunc_sat_f64_u(aW)
	goto s
h:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn9162(m, b+656, b+64, 244464, 2967936)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, ai, aj, j, k, d, q, ak, al, am int32
	var f, g, r, an, ao, ap, aq, ar, as, at, au, s, l, e, av, t int32
	var aw, ax, ay, h, i, u, az, aA int32
	var c, v, w, x, aB, aC, y, aD, aE, aF, aG, z, aH, aI, aJ, n int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, A, aS, aT, aU, aV, aW, B, aX int64
	var aY, aZ, C, D, a0, a1, a2, a3, E, F, a4, a5, G, a6, a7, a8 int64
	var a9, o, ba, bb, bc, bd, p, be, bf, bg, bh, H, I, bi, bj, bk int64
	var bl, J, bm, bn, bo, bp, bq, K, br, bs, bt, L, N, O, P, bu int64
	var bv, bw, bx int64
	var Q, R, S, T, U, V, by, bz, W, X, Y, Z, aa, ab, bA, bB float64
	ac = m.G0
	b = ac - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+704)) < 131073 {
		goto h
	}
	Fn8678(m, b+704)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v&4294967167 != 67 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	Fn9305(m, b+688, b+432, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(y+-1) {
		goto m
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+688))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto i
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	n = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	if 1 < uint64(n+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+688))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto f
	}
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = 2
	Fn9120(m, b+624, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+624))
	d = k + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	if q != 0 {
		goto o
	}
	ak = Fn10115(m, 483360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ak)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn9394(m, b+544, b+336, 2294664, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
p:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	f = Fn10049(m, am, 72)
	a = m.M
	g = k + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	Fn10109(m, f, r, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(f)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn9309(m, b+608, b+288, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	D = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	Fn9304(m, b+544, b+256, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 1 {
		goto d
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	F = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn9305(m, b+592, b+208, b+192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(G+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+592))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto k
	}
e:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	if 1 < uint64(p+-1) {
		goto r
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto g
	}
l:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = 2
	Fn9120(m, b+544, s)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = l + base.I32_trunc_sat_f64_u(bB)
	av = 258
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(av)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bA
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if t != 0 {
		goto s
	}
	aw = Fn10115(m, 483392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	Fn9394(m, b+544, b+112, 2294736, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
t:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	h = Fn10049(m, ay, 72)
	a = m.M
	i = l + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn10109(m, h, u, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9309(m, b+544, b+64, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	O = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9304(m, b+544, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2752
	return
a:
	return
i:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn10157(m, b+672, b+384, 3048, 4335576)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(z+-1) {
		goto u
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+672))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto c
	}
	goto b
m:
	if y == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	ag = Fn10003(m, b+400)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto i
u:
	if z == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	ai = Fn10003(m, b+368)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto c
f:
	Fn9120(m, b+640, 2)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aP
	goto j
n:
	if n == 0 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	aj = Fn10003(m, b+352)
	a = m.M
	if aj != 0 {
		goto j
	}
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto p
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	Fn10157(m, b+544, b+160, 3048, 4335648)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	if 1 < uint64(o+-1) {
		goto v
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto e
	}
	goto d
q:
	if G == 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	ar = Fn10003(m, b+176)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto k
v:
	if o == 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	at = Fn10003(m, b+144)
	a = m.M
	if at == 0 {
		goto d
	}
	goto e
g:
	Fn9120(m, b+544, 2)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	goto l
r:
	if p == 0 {
		goto g
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	au = Fn10003(m, b+128)
	a = m.M
	if au != 0 {
		goto l
	}
	goto g
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto t
}
func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, d, g, e, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, h, am, an, ao, i, ap, j, k, aq, ar, as, l, n, at, o int32
	var p, au, q, r, av, aw, ax, ay, s, az, aA, t, f, aB, u, aC int32
	var aD, aE, aF int32
	var c, v, aG, aH, aI, aJ, aK, aL, w, x, aM, aN, aO, y, aP, aQ int64
	var z, A, B, C, D, aR, aS, aT, aU, aV, E, F, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, K, a2, a3, a4, a5, a6, L, a7, a8, a9 int64
	var ba, N, O, bb, bc, bd, P, be, bf, bg, Q, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, R, bq, br, bs, bt, bu, S, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, T int64
	var bG, U, V, bH, bI, bJ, bK, W, X, bL, bM, bN, bO, bP, Y, bQ float64
	Z = m.G0
	b = Z - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = d + g
	bG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bG
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	ac = Fn10129(m, b+496, 6328, 7)
	a = m.M
	if ac != 0 {
		goto j
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	ad = Fn10129(m, b+480, 96784, 10)
	a = m.M
	if ad == 0 {
		goto k
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
b:
	m.G0 = b + 2784
	return
a:
	return
k:
	af = Fn9364(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(af)
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Fn10157(m, b+704, b+464, 96544, 2198040)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai != 6 {
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn8778(m, b+576, b+368)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(y+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(j)
	k = d + j
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+928)))
	bK = *(*float64)(unsafe.Add(a, uint32(k)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(L+-1) {
		goto q
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = d + l
	bL = *(*float64)(unsafe.Add(a, uint32(n)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn8774(m, b+560, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	p = d + o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9878(m, b+656, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	r = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(r)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bO
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(r)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9878(m, b+528, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	aw = Fn10154(m, b+96, b+80)
	a = m.M
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto b
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn10157(m, b+560, b+448, 96720, 6195192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + ao
	bJ = *(*float64)(unsafe.Add(a, uint32(i)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn10157(m, b+640, b+336, 96720, 2948928)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + al
	bH = *(*float64)(unsafe.Add(a, uint32(h)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bH
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn9876(m, b+672, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
n:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aj = Fn10003(m, b+352)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto s
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
q:
	if L == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + ay
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	bP = *(*float64)(unsafe.Add(a, uint32(s)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bP
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = Fn10113(m, az+1255, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	Y = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Y
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = d + base.I32_trunc_sat_f64_u(bQ)
	aB = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if u != 0 {
		goto t
	}
	aC = Fn10115(m, 220288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aC)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+560, b+64, 2198112, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
u:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	Fn9304(m, b+560, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto b
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto u
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto b
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, an, f, ao, c, ap, aq, ar, o, p, as, at, au int32
	var av, q, aw, ax, ay, r, az, aA, aB, s, t, aC, aD, aE, u, aF int32
	var aG, h, aH, d, v, aI, k, w, l, x, aJ, aK, aL, e, y, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var z, A, B, C, a0, a1, D, E, a2, a3, F, G, a4, a5, H, I int64
	var a6, a7, J, K, a8, a9, L, N, ba, bb, O, P, bc, bd, be, bf int64
	var Q, g, bg, bh, bi, R, n, bj, S, T, bk, bl, i, bm, bn, bo int64
	var bp, U, V, bq, br, bs, bt, bu, bv, W, bw, bx, by, bz, bA, X int64
	var bB, bC, bD, bE, Y, Z, bF, bG, aa, ab, bH, bI, ac, ad, bJ, bK int64
	var bL, bM int64
	var bN, ae, af, j, ag, bO, ah, bP, ai, aj float64
	_ = aI
	ak = m.G0
	b = ak - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+800)) < 131073 {
		goto f
	}
	Fn8678(m, b+800)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 0 {
		goto k
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = ao + base.I32_trunc_sat_f64_u(bN)
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ap + -4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	}
a:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
b:
	m.G0 = b + 2848
	return
c:
	return
q:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	ad = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	aZ = Fn10130(m, b+64, b+48)
	a = m.M
	if aZ == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695097032094777344
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695099231118032896
	goto b
r:
	if p == 98 {
		goto q
	}
	goto a
s:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ab = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	aY = Fn10130(m, b+480, b+464)
	a = m.M
	if aY == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695098818801172480
	goto b
t:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	T = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aM = Fn10130(m, b+352, b+336)
	a = m.M
	if aM == 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	aN = Fn10154(m, b+320, b+304)
	a = m.M
	if aN == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695098475203788800
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695097375692161024
	goto b
w:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	P = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	aG = Fn10130(m, b+32, b+16)
	a = m.M
	if aG == 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	h = b + 784
	aH = m.G0
	d = aH - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == 1 {
		goto x
	}
	ae = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(h))) = ae
	if Q != 1 {
		goto z
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)))
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	bg = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	v = Fn10151(m, d+16, d)
	a = m.M
	if v != 2 {
		e = v
		goto d
	}
	aI = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto A
	}
	j = af
B:
	if base.I32_wrap_i64(g) == 2 {
		goto C
	}
	R = g
D:
	k = base.I32_wrap_i64(R)
	w = k & -129
	if w != 67 {
		goto g
	}
	if k != 1 {
		goto g
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto h
	}
	e = 0
d:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto E
	}
	ag = float64(1)
F:
	*(*float64)(unsafe.Add(a, uint32(h))) = ag
z:
	m.G0 = d + 32
	bO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	y = base.F64_ne(bO, float64(0))
	if y != 0 {
		goto G
	}
	n = 67
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	if y != 0 {
		goto I
	}
	ah = float64(797400)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ah
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	goto b
o:
	if f != 195 {
		goto K
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = aD
L:
	if u != 102 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	N = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	aF = Fn10130(m, b+512, b+496)
	a = m.M
	if aF == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695098200325881856
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695097788009021440
	goto b
l:
	if f != 195 {
		goto M
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = aA
N:
	t = s & 65535
	if t == 110 {
		goto s
	}
	if t != 118 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	K = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	aC = Fn10130(m, b+448, b+432)
	a = m.M
	if aC == 0 {
		goto a
	}
	goto i
p:
	if f != 195 {
		goto O
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = ax
P:
	if r != 117 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	I = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	az = Fn10130(m, b+416, b+400)
	a = m.M
	if az != 0 {
		goto i
	}
	goto a
n:
	if f != 195 {
		goto Q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = au
R:
	if q != 98 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	G = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	aw = Fn10130(m, b+384, b+368)
	a = m.M
	if aw == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695097513131114496
	goto b
m:
	if f != 195 {
		goto S
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aq
T:
	p = o & 65535
	switch p + -110 {
	case 0:
		goto w
	case 1:
		goto t
	case 2, 3, 4:
		goto a
	case 5:
		goto U
	default:
		goto r
	}
S:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ar
	goto T
U:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	C = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	as = Fn10130(m, b+128, b+112)
	a = m.M
	if as != 0 {
		goto v
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	E = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	at = Fn10130(m, b+96, b+80)
	a = m.M
	if at == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695098337764835328
	goto b
Q:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = av
	goto R
O:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = ay
	goto P
M:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = aB
	goto N
K:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = aE
	goto L
x:
	ae = float64(1)
	goto y
A:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	goto B
h:
	x = base.I32_trunc_sat_f64_u(j)
	if x != 0 {
		goto V
	}
	e = 1
	goto d
g:
	l = 0
	if k != 1 {
		e = l
		goto d
	}
	if w != 67 {
		e = l
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = l
		goto d
	}
	goto h
C:
	R = 1
	goto D
V:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+x)))
	e = base.B2i32(aL == aJ)
	goto d
E:
	ag = float64(0)
	goto F
G:
	n = 195
	goto H
I:
	ah = float64(432352)
	goto J
u:
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	aO = Fn10154(m, b+288, b+272)
	a = m.M
	if aO != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695098818801172480
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	Fn8719(m, b+560, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bP, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695099093679079424
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	Fn8763(m, b+544, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = Fn9364(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aR)
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	aT = Fn10154(m, b+224, b+208)
	a = m.M
	if aT != 0 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	Fn10157(m, b+784, b+192, 80, 5716464)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(X+-1) {
		goto W
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto e
	}
j:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	Fn10157(m, b+560, b+160, 80, 5716536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn10157(m, b+768, b+144, 368, 5716608)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto b
W:
	if X == 0 {
		goto e
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	aV = Fn10003(m, b+176)
	a = m.M
	if aV == 0 {
		goto e
	}
	goto j
	goto j
}
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, C, ay, az, aA, D, aB, aC, aD, E int32
	var aE, aF, aG, F, h, q, i, c, G, aH, j, d, H, aI, k, e int32
	var I, aJ, aK, J, K, r, l, aL, aM, aN, aO, f, L, aP, n, o int32
	var aQ int32
	var p, N, aR, aS, O, P, aT, aU, Q, aV, aW, R, S, aX, aY, s int64
	var aZ, T, U, a0, a1, a2, a3, a4, a5, V, W, a6, a7, t, a8, X int64
	var Y, a9, ba, bb, bc, bd, be, Z, aa, bf, bg, u, bh, ab, ac, bi int64
	var bj, bk, bl, bm, bn, ad, bo, bp, ae, bq, af, br, bs, ag, bt, ah int64
	var bu, bv, ai, bw, aj, v, ak, al, w, am, an, x, ao, bx, by, bz int64
	var bA, bB, bC int64
	var bD, bE, ap, y, bF, bG, aq, z, bH, bI, ar, A, bJ, bK, g, B float64
	var bL, bM, bN float64
	as = m.G0
	b = as - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	Fn9878(m, b+656, b+432, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if base.I32_wrap_i64(O) != 4 {
		goto c
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	Q = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Fn9070(m, b+640, 3, b+384, b+368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	y = bD
d:
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	Fn9878(m, b+592, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aZ
	if base.I32_wrap_i64(s) != 4 {
		goto e
	}
	T = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn9070(m, b+592, 3, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	bF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	z = bF
f:
	V = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn9878(m, b+592, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	if base.I32_wrap_i64(t) != 4 {
		goto g
	}
	X = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn9070(m, b+592, 3, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bH = *(*float64)(unsafe.Add(a, uint32(b)+640))
	A = bH
h:
	Z = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	Fn9878(m, b+592, b+192, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	if base.I32_wrap_i64(u) != 4 {
		goto i
	}
	ab = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9070(m, b+592, 3, b+144, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = bJ
j:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	B = base.F64_sub(float64(1), g)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(base.F64_mul(y, B), g)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	i = Fn10049(m, q, 72)
	a = m.M
	c = h + i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + 16
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	Fn10109(m, i, G, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(i)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn8762(m, b+592, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(base.F64_mul(z, B), g)
	bL = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = Fn10049(m, q, 72)
	a = m.M
	d = h + j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j + 16
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn10109(m, j, H, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(j)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	bt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn8762(m, b+592, b+64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(base.F64_mul(A, B), g)
	bM = *(*float64)(unsafe.Add(a, uint32(b)+592))
	k = Fn10049(m, q, 72)
	a = m.M
	e = h + k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k + 16
	I = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	Fn10109(m, k, I, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(k)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	Fn8762(m, b+592, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aK = 3
	J = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[52]))))
	r = J * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	if uint32(aL) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))) = l + K
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	aN = 72
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(l)>>4)))) = uint8(aN)
	f = l
l:
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aP + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	o = h + f
	aj = base.I64_reinterpret_f64(base.F64_mul(base.F64_sub(float64(1), bM), float64(255)))
	if 18444492273895866367 < uint64(aj) {
		goto m
	}
	v = aj
n:
	if v == 0 {
		goto o
	}
	ak = v
p:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ak
	al = base.I64_reinterpret_f64(base.F64_mul(base.F64_sub(float64(1), bL), float64(255)))
	if 18444492273895866367 < uint64(al) {
		goto q
	}
	w = al
r:
	if w == 0 {
		goto s
	}
	am = w
t:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = am
	an = base.I64_reinterpret_f64(base.F64_mul(base.F64_sub(float64(1), bN), float64(255)))
	if 18444492273895866367 < uint64(an) {
		goto u
	}
	x = an
v:
	if x == 0 {
		goto w
	}
	ao = x
x:
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 0 {
		goto y
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn10004(m, l0, b+16, b)
	a = m.M
z:
	m.G0 = b + 2720
	return
a:
	return
c:
	if O == 1 {
		C = b + 656
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	Fn9067(m, b+592, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = b + 592
A:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	bE = *(*float64)(unsafe.Add(a, uint32(C)))
	ap = base.F64_div(bE, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ap
	y = ap
	goto d
e:
	if s == 1 {
		D = b + 656
		goto B
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	Fn9067(m, b+592, b+320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = b + 592
B:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	bG = *(*float64)(unsafe.Add(a, uint32(D)))
	aq = base.F64_div(bG, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aq
	z = aq
	goto f
g:
	if t == 1 {
		E = b + 656
		goto C
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	Fn9067(m, b+592, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = b + 592
C:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	bI = *(*float64)(unsafe.Add(a, uint32(E)))
	ar = base.F64_div(bI, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ar
	A = ar
	goto h
i:
	if u == 1 {
		F = b + 656
		goto D
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn9067(m, b+592, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = b + 592
D:
	bK = *(*float64)(unsafe.Add(a, uint32(F)))
	g = base.F64_div(bK, float64(100))
	goto j
k:
	aO = Fn10019(m, K, 72)
	a = m.M
	f = aO
	goto l
m:
	v = 9221120237041090560
	goto n
o:
	ak = -2243003720663040
	goto p
q:
	w = 9221120237041090560
	goto r
s:
	am = -2243003720663040
	goto t
u:
	x = 9221120237041090560
	goto v
w:
	ao = -2243003720663040
	goto x
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto z
}
func Fn8791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, cv, cw, h, cx, cy, cz, cA, cB, aJ, cC, cD, cE, cF, aK, aL int64
	var cG, cH, aM, cI, cJ, cK, cL, cM, cN, q, aN, cO, cP, aO, cQ, cR int64
	var aP, aQ, cS, cT, cU, cV, cW int64
	var cX, b, cY, cZ, A, X, aR, j, B, Y, aS, aT, aU, aV, Z, aW int32
	var aa, r, aX, aY, aZ, a0, C, ab, s, a1, a2, a3, ac, ad, a4, a5 int32
	var a6, a7, a8, c0, ae, D, a9, ba, c1, bb, E, af, c2, bc, ag, bd int32
	var be, t, bf, bg, g, bh, c, e, F, c3, ah, u, bi, bj, bk, bl int32
	var G, bm, c4, c5, bn, bo, v, ai, c6, bp, c7, bq, br, c8, bs, H int32
	var c9, aj, ak, I, bt, bu, da, J, al, K, db, bv, w, bw, bx, dc int32
	var by, bz, dd, bA, am, de, df, bB, an, bC, bD, x, bE, dg, dh, ao int32
	var ap, aq, di, bF, dj, k, dk, bG, dl, dm, dn, L, ar, do, dp, bH int32
	var bI, bJ, bK, bL, l, dq, as, at, dr, bM, n, au, bN, bO, N, O int32
	var av, ds, bP, P, aw, o, dt, du, dv, dw, dx, y, bQ, Q, ax, dy int32
	var bR, bS, bT, bU, dz, ay, bV, bW, bX, bY, bZ, b0, b1, dA, b2, b3 int32
	var b4, az, dB, R, b5, dC, b6, b7, dD, b8, b9, aA, dE, S, i, ca int32
	var cb, cc, aB, dF, cd, dG, aC, d, ce, aD, dH, aE, dI, T, cf, U int32
	var cg, dJ, ch, ci, aF, V, dK, dL, dM, W, dN, aG, cj, dO, dP, dQ int32
	var dR, ck, cl, dS, cm, cn, dT, dU, dV, co, dW, dX, dY, dZ, d0, d1 int32
	var d2, cp, cq, aH, d3, d4, cr, cs int32
	var d5, f, ct, d6, z, p, cu, d7, d8 float64
	aI = 0
	cX = m.G0
	b = cX - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cY != 9 {
		goto i
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	Fn8778(m, b+288, b+224)
	a = m.M
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(d5) != 0 {
		goto i
	}
	Fn9435(m, b+240, 9)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+240))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.I32_wrap_i64(h)
	if A == 5 {
		g = 0
		goto j
	}
	X = base.I32_trunc_sat_f64_u(f)
	aR = 2147483647
	if uint32(X) < uint32(aR) {
		goto u
	}
	j = aR
v:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(B+X)))
	if A != 67 {
		goto w
	}
	aS = 1
	aT = Y << (uint(aS) % 32)
	if aS <= aT {
		goto x
	}
	t = 374761393
g:
	bf = (int32(uint32(t)>>15) ^ t) * -2048144777
	bg = (int32(uint32(bf)>>13) ^ bf) * -1028477379
	g = int32(uint32(bg)>>16) ^ bg
j:
	bh = base.I32_trunc_sat_f64_u(ct)
	if bh == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + bh
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if F != 0 {
		goto y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ct
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = c3 * 20
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = ah + u
	if A != 5 {
		goto z
	}
	if ah < 1 {
		goto a
	}
	bj = base.I32_trunc_sat_f64_u(f)
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto A
	}
	bl = bk
B:
	G = u
C:
	bm = c + G
	c4 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if c4 != bl {
		goto D
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	if c5&255 == 5 {
		k = G
		goto c
	}
D:
	bn = G + 20
	if bn < bi {
		G = bn
		goto C
	}
a:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	Fn9290(m, l0, b+16, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto f
	}
b:
	m.G0 = b + 304
	return
w:
	ae = Y + j
	if Y < 4 {
		E = j
		af = 374761393
		goto E
	}
	D = j
	a9 = 374761393
F:
	ba = D + 4
	c1 = *(*int32)(unsafe.Add(a, uint32(B+4+D)))
	bb = base.I32_rotl(c1*-1028477379+a9, int32(17)) * 668265263
	if D+8 <= ae {
		D = ba
		a9 = bb
		goto F
	}
	E = ba
	af = bb
E:
	if ae == E {
		ag = af
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(B+E)+4))
	bc = -1
	ag = base.I32_rotl(c2&int32(int64(bc<<(uint((ae-E)<<3)%32))^int64(bc))*-1028477379+af, int32(17)) * 668265263
G:
	bd = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	be = (int32(uint32(bd)>>13) ^ bd) * -1028477379
	g = int32(uint32(be)>>16) ^ be
	goto j
i:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn9290(m, l0, b+208, b+192)
	a = m.M
	c0 = m.ExcPending
	if c0 == 0 {
		goto b
	}
f:
	return
u:
	j = X
	goto v
x:
	aU = aT + j
	aV = 0
	Z = aV
	aW = aV
	aa = 374761393
	r = j + 2
H:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(B+r+2))))
	aY = int32(int64(aX&255<<(uint(Z)%32)) | int64(aW))
	aZ = Z + 8
	if aZ != 32 {
		C = aZ
		ab = aY
		s = aa
		goto I
	}
	a0 = 0
	C = a0
	ab = a0
	s = base.I32_rotl(aY*-1028477379+aa, int32(17)) * 668265263
I:
	a1 = int32(uint32(aX) >> 8)
	if a1 == 0 {
		ac = C
		ad = ab
		goto J
	}
	a2 = int32(int64(a1<<(uint(C)%32)) | int64(ab))
	a3 = C + 8
	if a3 == 32 {
		goto K
	}
	ac = a3
	ad = a2
J:
	if aU <= r {
		goto L
	}
	a6 = ac
	a7 = ad
	a8 = s
M:
	Z = a6
	aW = a7
	aa = a8
	r = r + 2
	goto H
L:
	if ac == 0 {
		t = s
		goto g
	}
	t = base.I32_rotl(ad*-1028477379+s, int32(17)) * 668265263
	goto g
K:
	a4 = base.I32_rotl(a2*-1028477379+s, int32(17)) * 668265263
	a5 = 0
	if r < aU {
		a6 = a5
		a7 = a5
		a8 = a4
		goto M
	}
	t = a4
	goto g
e:
	i = S + -1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if ca != 0 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cc = i * 20
	aB = c + cb + cc
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aB+16))))
	if dF&1 != 0 {
		goto O
	}
	cu = *(*float64)(unsafe.Add(a, uint32(aB)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	if q != 58 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	cd = b + 288
	dG = m.G0
	aC = dG - 16
	m.G0 = aC
	d7 = *(*float64)(unsafe.Add(a, uint32(b+32)))
	d = base.I32_trunc_sat_f64_u(d7)
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = ce + d
	dH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ce+dH)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if dI != 0 {
		goto d
	}
	if aE != 0 {
		goto Q
	}
	T = 195
R:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	U = cf << (uint(aE) % 32)
	cg = int32(int64(U) + int64(int32(4)))
	if uint32(cg) < 8193 {
		goto S
	}
	dJ = Fn10019(m, cg, T)
	a = m.M
	W = dJ
k:
	dN = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = aG + W
	*(*int32)(unsafe.Add(a, uint32(cj))) = cf
	if U == dN {
		goto T
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aG+d)+4))
	base.MemoryCopy(m, cj+4, aG+dO+12, U)
T:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dQ+d)+8)) = W
	if d == dP {
		goto d
	}
	dR = 0
	ck = *(*int32)(unsafe.Add(a, _consts[56]))
	if ck == dR {
		goto d
	}
	cl = int32(uint32(d) >> 4)
	if uint32(d) < uint32(ck) {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, _consts[57]))
	cm = int32(uint32(d) >> 5)
	cn = dS + cm&134217472 + cm&224
	cO = *(*int64)(unsafe.Add(a, uint32(cn)))
	cP = *(*int64)(unsafe.Add(a, uint32(cn)+16))
	if cO&(int64(1)<<(uint(base.I64_extend_i32_u(cl))%64))&(cP^-1) == 0 {
		goto V
	}
U:
	dT = *(*int32)(unsafe.Add(a, _consts[58]))
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(dT+int32(uint32(d)>>9)))) = uint8(dU)
V:
	dV = *(*int32)(unsafe.Add(a, _consts[55]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(dV+cl))))
	if co == 58 {
		goto d
	}
	if co == 246 {
		goto d
	}
	Fn10053(m, d, 58)
	a = m.M
d:
	if aE != 0 {
		goto W
	}
	aO = 195
X:
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = aO
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+d)+8))
	*(*float64)(unsafe.Add(a, uint32(cd))) = base.F64_convert_i32_u(dX)
	m.G0 = aC + 16
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto b
Y:
	S = ar + 1
	goto e
l:
	if aA != 0 {
		S = aA
		goto e
	}
	goto a
m:
	if base.F64_lt(p, float64(0)) != 0 {
		goto Z
	}
	b8 = 2147483647
aa:
	if base.F64_ne(p, p) != 0 {
		goto ab
	}
	b9 = b8
ac:
	aA = b9
	goto l
y:
	if A != 5 {
		goto ad
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bG == 0 {
		goto a
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[59]))
	dn = *(*int32)(unsafe.Add(a, uint32(c+dm+F*24)+8))
	L = dn + c + 17
	ar = dl
ae:
	do = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if do != base.I32_trunc_sat_f64_u(f) {
		goto af
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dp&255 == 5 {
		goto Y
	}
af:
	bH = ar + 1
	if bG != bH {
		L = L + 12
		ar = bH
		goto ae
	}
	goto a
c:
	if k == 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-dk), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aA = base.I32_trunc_sat_f64_s(p)
	goto l
z:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bo&8 != 0 {
		goto ag
	}
	if ah < 1 {
		goto a
	}
	v = u
ah:
	ai = c + v
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c6 != g {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bp == base.I32_trunc_sat_f64_u(f) {
		k = v
		goto c
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	cC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	c7 = Fn10130(m, b+96, b+80)
	a = m.M
	if c7 != 0 {
		k = v
		goto c
	}
ai:
	bq = v + 20
	if bq < bi {
		v = bq
		goto ah
	}
	goto a
A:
	bl = bj
	goto B
ag:
	if bo&32 == 0 {
		goto aj
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	br = b + 288
	c8 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = *(*float64)(unsafe.Add(a, uint32(b+144)))
	H = bs + base.I32_trunc_sat_f64_u(d6)
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bs + c9
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = int32(1) << (uint(ak) % 32)
	if bu < 16 {
		J = c8
		goto n
	}
	if 15 < uint32(I) {
		goto ak
	}
	z = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
al:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(z)
n:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto am
	}
	base.MemoryFill(m, al, int32(0), J)
am:
	if bt < 1 {
		goto an
	}
	K = 0
ao:
	db = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bv = db
ap:
	w = bv & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bu < 32769 {
		goto aq
	}
	bw = 2
	bx = al + int32(uint32(w)>>(uint(bw)%32))*20 + w<<(uint(bw)%32)&12
	dc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dc != 0 {
		goto p
	}
	by = K + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	am = by
ar:
	if am != bt {
		K = am
		goto ao
	}
an:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = aK
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = aK
	de = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	df = de & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(df)
aj:
	bB = c + u
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+19)))
	bC = int32(int64(bB) + int64(int32(20)<<(uint(an)%32)))
	bD = g
as:
	x = bD & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto at
	}
	bE = 2
	dg = *(*int32)(unsafe.Add(a, uint32(bC+int32(uint32(x)>>(uint(bE)%32))*20+x<<(uint(bE)%32)&12)))
	ao = dg
au:
	if ao == 0 {
		goto a
	}
	ap = u + -20 + ao*20
	aq = c + ap
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	if di != g {
		goto av
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bF == base.I32_trunc_sat_f64_u(f) {
		k = ap
		goto c
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	cG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	dj = Fn10130(m, b+128, b+112)
	a = m.M
	if dj != 0 {
		k = ap
		goto c
	}
av:
	bD = x + 1
	goto as
o:
	da = Fn10005(m, z)
	a = m.M
	J = da
	goto n
ak:
	z = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto al
aw:
	bA = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(bA)
	am = bA
	goto ar
p:
	bv = w + 1
	goto ap
aq:
	bz = al + w>>3*20 + w<<1&14
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if dd == 0 {
		goto aw
	}
	goto p
at:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bC+x>>3*20+x<<1&14))))
	ao = dh
	goto au
ad:
	if F == 1 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[59]))
	bJ = F * 24
	bK = bI + bJ
	bL = c + bK
	l = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+6)))
	if 11 < uint32(l) {
		goto ax
	}
	if l == 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	as = c + dq + 8
	at = 0
ay:
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if dr == g {
		goto az
	}
	bM = at + 1
	if l != bM {
		as = as + 12
		at = bM
		goto ay
	}
	goto a
q:
	dC = *(*int32)(unsafe.Add(a, uint32(c+b5+bJ)+8))
	b6 = c + dC + R*12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == base.I32_trunc_sat_f64_u(f) {
		S = R
		goto e
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(b6+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	cI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	dD = Fn10130(m, b+176, b+160)
	a = m.M
	if dD == 0 {
		goto a
	}
	S = R
	goto e
az:
	R = at + 1
	b5 = bI
	goto q
ax:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	au = n + bK
	bN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	N = 32
aA:
	O = N << 1
	if N < l<<1 {
		N = O
		goto aA
	}
	av = N + -1
	if bN != 0 {
		bV = bN
		goto aB
	}
	if uint32(O) < 8193 {
		goto aC
	}
	ds = Fn10019(m, O, 0)
	a = m.M
	y = ds
h:
	bQ = 2147483647
	if uint32(y) < uint32(bQ) {
		goto aD
	}
	Q = bQ
aE:
	if l < 1 {
		goto aF
	}
	ax = 0
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(n+bO+8+ax*12)))
	bR = dy
aH:
	bS = bR & av
	bT = 1
	bU = n + Q + bS<<(uint(bT)%32)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if dz != 0 {
		bR = bS + bT
		goto aH
	}
	ay = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(ay)
	if ay < l {
		ax = ay
		goto aG
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = Q
	bV = Q
aB:
	bW = n + bV
	bX = g & av
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bW+bX<<1))))
	if bY == 0 {
		goto r
	}
	bZ = bY
	b0 = bX
aI:
	b1 = bZ & 65535
	dA = *(*int32)(unsafe.Add(a, uint32(n+bO+-4+b1*12)))
	if dA == g {
		goto aJ
	}
	b2 = 1
	b3 = (b0 + b2) & av
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bW+b3<<(uint(b2)%32)))))
	if b4 == 0 {
		goto r
	}
	bZ = b4
	b0 = b3
	goto aI
s:
	if az == 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, _consts[59]))
	R = az
	b5 = dB
	goto q
aC:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>3))+uint32(_consts[60]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<1)+uint32(_consts[52]))))
	aw = bP * 12
	o = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53])))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[54])))
	if uint32(dt) <= uint32(o) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53]))) = o + P
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[55]))
	dw = 254
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(o)>>4)))) = uint8(dw)
	if P == du {
		y = o
		goto h
	}
	base.MemoryFill(m, n+o, int32(0), P)
	y = o
	goto h
aK:
	dx = Fn10019(m, P, 0)
	a = m.M
	y = dx
	goto h
aD:
	Q = y
	goto aE
r:
	az = 0
	goto s
aJ:
	az = b1
	goto s
Z:
	b8 = -2147483648
	goto aa
ab:
	b9 = 0
	goto ac
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = c + d4
	cs = i << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(cr+i+cs&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	d8 = *(*float64)(unsafe.Add(a, uint32(cr+cs+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = d8
	goto b
t:
	aH = *(*int32)(unsafe.Add(a, uint32(c+cp+cq)))
	if aH != 0 {
		goto aM
	}
	aP = 0
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(aH)
	if aH != 0 {
		goto aO
	}
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
N:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[59]))
	d0 = *(*int32)(unsafe.Add(a, uint32(c+dZ+ca*24)+8))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d0+i*12+16))))
	if d1&1 == dY {
		goto aL
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cp = i<<3 + i&-8 + 8
	cq = d2
	goto t
O:
	cp = cc + 8
	cq = cb
	goto t
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = cu
	goto b
Q:
	T = 67
	goto R
S:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(U)+int64(int32(11))))>>3))+uint32(_consts[60]))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[52]))))
	aF = ch * 12
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[53])))
	dK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[54])))
	if !(uint32(dK) <= uint32(V)) {
		*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[53]))) = V + ci
		dL = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*uint8)(unsafe.Add(a, uint32(dL+int32(uint32(V)>>4)))) = uint8(T)
		W = V
		goto k
	}
	dM = Fn10019(m, ci, T)
	a = m.M
	W = dM
	goto k
W:
	aO = 67
	goto X
aM:
	aP = 6
	goto aN
aO:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn9361(m *base.Module) int32 {
	b := m.M
	var al, a, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE int32
	var d, e, f, g, h, i, j, aF, aG, k, l, n, o, aH, aI, p int64
	var q, r, s, aJ, aK, t, u, v, w, aL, aM, x, y, c, aN, aO int64
	var z, A, B, C, aP, aQ, D, E, F, G, aR, aS, H, I, J, K int64
	var aT, aU, L, N, O, P, aV, aW, Q, R, S, T, aX, aY, U, V int64
	var W, X, aZ, a0, Y, Z, aa, ab, a1, a2, ac, ad, ae, af, a3, a4 int64
	var ag, ah, ai, aj, a5, a6, ak, a7, a8, a9, ba, bb int64
	al = m.G0
	a = al - 1264
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d
	am = *(*int32)(unsafe.Add(b, _consts[61]))
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 1
	e = 4680771082779623424
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f
	Fn9295(m, a+1248, a+720)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = g
	h = 4679071787558895616
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = h
	i = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = i
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aG
	Fn9136(m, a+1184, a+704, a+688, a+672, 0)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 4679320277186772992
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = l
	n = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aI
	Fn9136(m, a+1184, a+656, a+640, a+624, 0)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = 4679321926454214656
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = q
	r = -4503599627370496
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aK
	Fn9136(m, a+1184, a+608, a+592, a+576, 0)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = 4679323575721656320
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = u
	v = 9218868437227405311
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = w
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aM
	Fn9136(m, a+1184, a+560, a+544, a+528, 0)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 4679324675233284096
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = y
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aO
	Fn9136(m, a+1184, a+512, a+496, a+480, 0)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = 4679325774744911872
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = A
	B = 4845873199050653695
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = B
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = C
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aQ
	Fn9136(m, a+1184, a+464, a+448, a+432, 0)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 4679327424012353536
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = E
	F = -4377498837804122113
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = G
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aS
	Fn9136(m, a+1184, a+416, a+400, a+384, 0)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 4679329073279795200
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = I
	J = 4372995238176751616
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = K
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aU
	Fn9136(m, a+1184, a+368, a+352, a+336, 0)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 4679092678279823360
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = N
	O = 4680872787605192704
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = P
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aW
	Fn9136(m, a+1184, a+320, a+304, a+288, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = 4679094877303078912
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = R
	S = 4680871688093564928
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aY
	Fn9136(m, a+1184, a+272, a+256, a+240, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = 4679330172791422976
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	W = 4680872237849378816
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a0
	Fn9136(m, a+1184, a+224, a+208, a+192, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = 4679331272303050752
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = Z
	aa = 4680873337361006592
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ab
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a2
	Fn9136(m, a+1184, a+176, a+160, a+144, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = 4679097076326334464
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ad
	ae = 4680874436872634368
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = af
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a4
	Fn9136(m, a+1184, a+128, a+112, a+96, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ag = 4679099275349590016
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ah
	ai = 4680873887116820480
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aj
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a6
	Fn9136(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = 4645322278144311296
	aC = Fn9362(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(aC)
	ak = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ak
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bb
	Fn9136(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1264
	return 87816
a:
	return 0
}
func Fn9874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, g, y, z, A, B, k, C, D, E, F, l, n int32
	var G, H, I, J, K, L, N, O, o, p, P, Q, R, S, T, U int32
	var q, r, V, W, X, h, Y, Z, aa, i, ab, ac, ad, j, ae, af int32
	var ag, ah int32
	var c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, d, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var s, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, e, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var f, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, t, u, bU, bV float64
	_, _, _ = Z, ac, af
	v = m.G0
	b = v - 2992
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 71 < g {
		goto h
	}
	switch g + -13 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if g == 67 {
		goto k
	}
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	Fn10157(m, b+848, b+144, 1236488, 6357632)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if S == 6 {
		goto m
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn9875(m, b+816, b+128, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
b:
	m.G0 = b + 2992
	return
a:
	return
k:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn9617(m, l0, b+288, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
f:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	goto b
c:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	Fn9180(m, b+864, b+592, b+576, b+560)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
n:
	ad = m.G0
	j = ad - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(j))) = 33554836
	ae = *(*int32)(unsafe.Add(a, _consts[62]))
	af = Fn9991(m, ae, 33554854, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = m.G0
	i = aa - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	ab = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = Fn9991(m, ab, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = m.G0
	h = X - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	Z = Fn9991(m, Y, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a1
	Fn8778(m, b+800, b+784)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(s+-1) {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+800))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto g
	}
	goto c
s:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bS))+12))
	if C == B {
		goto t
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	Fn10157(m, b+880, b+496, 1236488, 6352448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if E == 6 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn9875(m, b+816, b+480, b+464, b+448, b+432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
w:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto b
j:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn8952(m, l0, b+240, b+224, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn9069(m, l0, b+192, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	if g == 72 {
		goto s
	}
	if g == 81 {
		goto q
	}
	if g != 195 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn9528(m, l0, b+544, b+528, b+512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
t:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	Fn8738(m, b+896, b+336, b+320, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto w
u:
	bT = *(*float64)(unsafe.Add(a, uint32(b)+880))
	l = base.I32_trunc_sat_f64_u(bT)
	n = *(*int32)(unsafe.Add(a, uint32(k+l)))
	if 10033 <= uint32(n) {
		goto p
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[63])))
	m.T0[G].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+816, base.I64_extend_i32_u(l)|8589934592, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto v
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	Fn10157(m, b+832, b+752, 1236488, 6357560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if L == 6 {
		goto x
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	Fn9875(m, b+816, b+736, b+720, b+704, b+688)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bl
	goto f
r:
	if s == 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	J = Fn10003(m, b+768)
	a = m.M
	if J == 0 {
		goto c
	}
	goto g
x:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	o = base.I32_trunc_sat_f64_u(bU)
	p = *(*int32)(unsafe.Add(a, uint32(O+o)))
	if 10033 <= uint32(p) {
		goto o
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = e
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	P = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[63])))
	m.T0[P].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+816, base.I64_extend_i32_u(o)|8589934592, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
m:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+848))
	q = base.I32_trunc_sat_f64_u(bV)
	r = *(*int32)(unsafe.Add(a, uint32(U+q)))
	if 10033 <= uint32(r) {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = f
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	V = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[63])))
	m.T0[V].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+816, base.I64_extend_i32_u(q)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}

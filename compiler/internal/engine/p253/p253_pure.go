package p253

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p252"
	"unsafe"
)

func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, W, g, q, d, X, e, c, r, h, Y, s, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, t, u, ai, v, w, aj, x, y int32
	var ak, z, A, al, am, an, ao, ap, aq, ar, as, at, au int32
	var f, B, av, aw, ax, C, D, ay, az, aA, aB, E, aC, i, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, G, j, aO, H, I, k int64
	var aP, J, K, l, aQ, L, N, n, aR, O, P, o, aS, aT, aU, Q int64
	var p, aV, aW, aX, R, aY, aZ, a0, a1, a2, a3, S int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be float64
	_ = W
	T = m.G0
	b = T - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 6
	d = Fn10114(m, l1, q)
	a = m.M
	X = Fn10113(m, g+4769, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	r = 2
	Fn9120(m, b+624, r)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	h = e + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if s != 0 {
		goto c
	}
	Z = Fn10115(m, 538256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Z)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn9394(m, b+640, b+400, 2328144, b+384)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn9304(m, b+640, b+368, b+352, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	if base.I32_wrap_i64(E) == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Fn9166(m, b+528, b+320, 244040, b+304, 4472520, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	ad = Fn10113(m, g+4774, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn9166(m, b+640, b+288, 538280, b+272, 4472736, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, g+4773, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ag)
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	Fn9166(m, b+528, b+256, 538296, b+240, 4472952, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(t)
	u = e + t
	G = int64(*(*uint8)(unsafe.Add(a, uint32(u)+3840)))
	a5 = *(*float64)(unsafe.Add(a, uint32(u)+3832))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn9881(m, b+528, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a6
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(v)
	w = e + v
	I = int64(*(*uint8)(unsafe.Add(a, uint32(w)+3696)))
	a7 = *(*float64)(unsafe.Add(a, uint32(w)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn9881(m, b+528, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	J = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a8
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(x)
	y = e + x
	K = int64(*(*uint8)(unsafe.Add(a, uint32(y)+3792)))
	a9 = *(*float64)(unsafe.Add(a, uint32(y)+3784))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn9881(m, b+528, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+528))
	L = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ba
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(z)
	A = e + z
	N = int64(*(*uint8)(unsafe.Add(a, uint32(A)+3424)))
	bb = *(*float64)(unsafe.Add(a, uint32(A)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn9881(m, b+528, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+528))
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bc
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn9881(m, b+528, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aU
	an = Fn10113(m, g+4771, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(an)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn9870(m, b+528, b+64, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+528))
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = be
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	ap = Fn10113(m, g+4772, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aq == 0 {
		goto l
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9166(m, b+576, b+16, 244040, b, 4473600, 1)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
		m.G0 = b + 2704
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, E, d, n, F, p, aq, ar, as, at, au, av, q int32
	var aw, G, ax, ay, az, aA, aB, aC, H, u, I, r, v, aD, J, K int32
	var w, x, y, z, e, f, A, aE, aF, aG, L, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, j, aR, c, N, O, aS, B, aT, P, Q, R int32
	var g, aU, aV, aW, S, aX, aY, aZ, a0, C, k, T, a1, a2, a3, U int32
	var s, a4, V, W, a5, a6, a7, a8, h, X, Y, a9, ba, bb, bc, bd int64
	var be, Z, bf, bg, bh, D, bi, bj, o, aa, bk, bl, bm, i, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, bA, ad, ae int64
	var bB, bC, af, ag, bD, bE, ah, bF, bG, bH, t, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ai int64
	var bQ, bR, bS, aj, ak, bT, l, bU, al, bV, bW, bX, am, bY float64
	_, _ = as, az
	an = m.G0
	b = an - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ao-(b+464)) < 131073 {
		goto k
	}
	Fn8678(m, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V & 4294967295
	if W != 7 {
		q = E
		goto f
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	n = base.I32_trunc_sat_f64_u(bQ)
	F = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = n
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	aq = Fn9094(m, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		q = n
		goto f
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au+p*24)+22)))
	if av == 0 {
		goto o
	}
	q = n
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn8826(m, b+432, b+288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = base.I32_trunc_sat_f64_u(bR)
	ax = *(*int32)(unsafe.Add(a, uint32(d+G)))
	H = E
	u = q
	I = G
	r = 65536
	v = ax
p:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 0 {
		goto q
	}
	J = d + l1
	K = d + u
	w = d + I
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = base.I32_trunc_sat_f64_u(bS)
	y = d + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = H + d + 9
	f = 0
	A = d
r:
	if r != 65536 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aF) <= uint32(f) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+aG)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
u:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aJ {
		goto d
	}
	if W != 7 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == aD {
		goto d
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn9434(m, b+368, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
c:
	U = f + 1
	if v != U {
		e = e + 12
		f = U
		A = A + 8
		goto r
	}
q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2512
	return
a:
	return
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB+p*24)+8))
	H = aC + 8
	u = n
	I = 0
	r = p
	v = ay
	goto p
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	goto h
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aH&4 == 0 {
		goto c
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aI = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aI)
	goto u
t:
	if h&4398046511104 != 0 {
		L = b + 384
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
d:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bT = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if z == 72 {
		goto x
	}
	if z != 7 {
		goto y
	}
	if u != x {
		goto b
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	if aO != base.I32_trunc_sat_f64_u(l) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_wrap_i64(D) != aP {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aQ&1 != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	j = b + 384
	aR = m.G0
	c = aR - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+176)))
	O = N + base.I32_trunc_sat_f64_u(bU)
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if aT != 0 {
		goto z
	}
	P = B + f*20
	al = *(*float64)(unsafe.Add(a, uint32(P)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if o != 58 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn10127(m, c+32, c)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
l:
	m.G0 = c + 48
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = bz
	am = bW
B:
	C = 2
	Fn9120(m, b+384, C)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if T != 0 {
		goto C
	}
	a1 = Fn10115(m, 437704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9394(m, b+384, b+96, 2257944, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9933(m, b+384, b+64, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
w:
	if Z == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aM = Fn10003(m, b+240)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	ad = ac & 4294967295
	if ad != 0 {
		af = ad
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(x)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn9424(m, b+400, b+192, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	af = bC
E:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = af
	am = bX
	goto B
j:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto e
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9878(m, b+384, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
y:
	if z&-129 != 67 {
		goto b
	}
	if D != 1 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9060(m, b+384, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
x:
	if D != 1 {
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(l)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(g) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(g) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	goto e
z:
	Q = f << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	bV = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(j))) = bV
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(j))) = al
	goto l
m:
	if base.F64_gt(l, float64(0)) != 0 {
		goto H
	}
	R = 0
I:
	g = R
	goto F
H:
	R = -1
	goto I
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn9878(m, b+384, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
G:
	if i&4398046511104 != 0 {
		S = b + 384
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
C:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto D
}
func Fn1073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, k, ad, f, ae, p, af, ag, ah, ai, aj, ak, al int32
	var h, am, d, q, an, l, r, n, s, ao, ap, aq, e, t, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var i, u, aF, v, aG, aH, w, x, aI, aJ, y, z, aK, aL, A, B int64
	var aM, aN, C, aO, aP, D, g, aQ, aR, aS, E, o, aT, F, aU, aV int64
	var G, H, aW, aX, I, J, aY, aZ, K, a0, a1, L, N, a2, a3, a4 int64
	var a5, O, a6, a7, a8, a9, ba, P, bb, bc, bd, be, Q, R, bf, bg int64
	var S, bh, bi, T, bj, bk int64
	var c, U, V, j, W, bl, X, bm, Y, Z float64
	_ = an
	aa = m.G0
	b = aa - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+672)) < 131073 {
		goto f
	}
	Fn8678(m, b+672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k {
	case 0:
		goto k
	case 1:
		c = float64(216)
		goto d
	case 2:
		goto l
	case 3:
		goto g
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	if k == 67 {
		goto p
	}
	if k != 195 {
		goto g
	}
p:
	c = float64(2856)
d:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	f = ad + base.I32_trunc_sat_f64_u(c)
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	switch ae + -6 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
a:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
b:
	m.G0 = b + 2720
	return
c:
	return
l:
	c = float64(96584)
	goto d
g:
	c = float64(111656)
	goto d
m:
	c = float64(96632)
	goto d
n:
	c = float64(96616)
	goto d
o:
	c = float64(96600)
	goto d
k:
	c = float64(536)
	goto d
u:
	if p != 98 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	T = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aE = Fn10130(m, b+128, b+112)
	a = m.M
	if aE == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681376913686528000
	goto b
v:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	K = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	at = Fn10130(m, b+320, b+304)
	a = m.M
	if at == 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn8719(m, b+480, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694846274724167680
	goto b
x:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	G = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	ar = Fn10130(m, b+96, b+80)
	a = m.M
	if ar == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694845931126784000
	goto b
z:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	C = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	al = Fn10130(m, b+32, b+16)
	a = m.M
	if al == 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	h = b + 480
	am = m.G0
	d = am - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	D = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if D == 1 {
		goto A
	}
	U = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(h))) = U
	if D != 1 {
		goto C
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	aQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aS
	q = Fn10151(m, d+16, d)
	a = m.M
	if q != 2 {
		e = q
		goto e
	}
	an = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto D
	}
	j = V
E:
	if base.I32_wrap_i64(g) == 2 {
		goto F
	}
	E = g
G:
	l = base.I32_wrap_i64(E)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
e:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto H
	}
	W = float64(1)
I:
	*(*float64)(unsafe.Add(a, uint32(h))) = W
C:
	m.G0 = d + 32
	bl = *(*float64)(unsafe.Add(a, uint32(b)+480))
	t = base.F64_ne(bl, float64(0))
	if t != 0 {
		goto J
	}
	o = 67
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	if t != 0 {
		goto L
	}
	X = float64(768176)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = X
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	goto b
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj != 117 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	A = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	ak = Fn10130(m, b+416, b+400)
	a = m.M
	if ak == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4647925921678884864
	goto b
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah != 102 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	y = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	ai = Fn10130(m, b+384, b+368)
	a = m.M
	if ai == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694846137285214208
	goto b
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af != 98 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	w = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	ag = Fn10130(m, b+352, b+336)
	a = m.M
	if ag == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681373615151644672
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch p + -110 {
	case 0:
		goto z
	case 1:
		goto v
	case 2, 3, 4:
		goto a
	case 5:
		goto x
	default:
		goto u
	}
A:
	U = float64(1)
	goto B
D:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V))
	goto E
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto N
	}
	e = 1
	goto e
h:
	n = 0
	if l != 1 {
		e = n
		goto e
	}
	if r != 67 {
		e = n
		goto e
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto e
	}
	goto i
F:
	E = 1
	goto G
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+s)))
	e = base.B2i32(aq == ao)
	goto e
H:
	W = float64(0)
	goto I
J:
	o = 195
	goto K
L:
	X = float64(432352)
	goto M
y:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	I = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	as = Fn10130(m, b+64, b+48)
	a = m.M
	if as == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681375814174900224
	goto b
w:
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	av = Fn10154(m, b+272, b+256)
	a = m.M
	if av != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn8763(m, b+448, b+240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = Fn9364(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ax)
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	az = Fn10154(m, b+224, b+208)
	a = m.M
	if az != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn10157(m, b+640, b+192, 80, 5664480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(P+-1) {
		goto O
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto a
	}
j:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn10157(m, b+480, b+160, 80, 5664552)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn10157(m, b+624, b+144, 368, 5664624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
O:
	if P == 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	aB = Fn10003(m, b+176)
	a = m.M
	if aB == 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, g, Q int32
	var R, S, l, d, T, n, U, V, W, X, o, e, Y, p, Z, aa int32
	var ab, h, i, q, r, ac, ad, ae, s, t, f, af, u, ag, ah, ai int32
	var c, aj, ak, al, am, j, an, ao, ap, aq, ar, as, v, at, au, av int64
	var aw, ax, ay, az, aA, w, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, x, aQ, aR, aS, aT, aU, y, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, z, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf int64
	var bg, A, k, B, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs float64
	var bt float64
	C = m.G0
	b = C - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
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
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	Fn10157(m, b+560, b+384, 710344, 5628192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if G != 72 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(bg))))
	k = base.F64_convert_i32_u(I)
f:
	B = float64(0)
	if base.F64_gt(k, B)|base.F64_lt(k, B) != 1 {
		goto c
	}
b:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	m.G0 = b + 2640
	return
a:
	return
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	Fn10157(m, b+544, b+336, 3152, 5628264)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if N != 0 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn10157(m, b+2624, b+320, 710344, 5628336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	if base.I32_wrap_i64(v) != 72 {
		goto g
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Q = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bi))+12))
	if Q == P {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn10157(m, b+2624, b+192, 111680, 5628408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bj
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	Fn10157(m, b+496, b+176, 3152, 5628480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	l = 4
	Fn9120(m, b+480, l)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = g + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aA)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694478831682060288
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694676056580292608
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bl
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bk
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if n != 0 {
		goto i
	}
	U = Fn10115(m, 757496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(U)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn9394(m, b+2624, b+160, 2503392, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn9870(m, b+2624, b+128, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	if j == 0 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	K = Fn10003(m, b+352)
	a = m.M
	if K != 0 {
		goto b
	}
	goto c
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	Fn9872(m, b+2624, b+368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = A
	if 1 < uint64(j+-1) {
		goto k
	}
	k = A
	goto f
g:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn10157(m, b+2624, b+304, 111680, 6309600)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bq
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	Fn10157(m, b+2624, b+288, 3152, 6309672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = 4
	Fn9120(m, b+464, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = t + base.I32_trunc_sat_f64_u(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(a3)
	af = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694478831682060288
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694676056580292608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = br
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bs
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	if u != 0 {
		goto l
	}
	ag = Fn10115(m, 908992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ag)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn9394(m, b+2624, b+272, 5628624, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	Fn9870(m, b+2624, b+240, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn10157(m, b+528, b+80, 3152, 5628552)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	bn = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	o = 4
	Fn9120(m, b+496, o)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = g + base.I32_trunc_sat_f64_u(bo)
	Y = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aO)
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694478831682060288
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694676056580292608
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bn
	bp = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bp
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if p != 0 {
		goto n
	}
	Z = Fn10115(m, 757544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Z)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn9394(m, b+2624, b+64, 2503464, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	h = Fn10049(m, ab, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	q = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn10109(m, h, r, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9301(m, b+2624, b+q, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto j
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto o
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto m
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, o, c, e, S, f, k, T, p, q, r, U, V int32
	var W, s, X, Y, Z, aa, ab, ac, ad, ae, t, g, af, h, l, ag int32
	var u, v, w, ah, ai, x, i, aj, j, n, ak, y, z, A, al, am int32
	var an, ao int32
	var d, ap, aq, ar, as, B, C, at, au, av, aw, ax, ay, az, aA, D int64
	var aB, aC, aD, E, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, F, G, be, bf, bg, bh, bi, bj int64
	var H, I, bk, bl, J, K, bm, bn, bo, bp, bq, br, L int64
	var bs, bt, bu, N, O, bv, bw, bx, by float64
	P = m.G0
	b = P - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Q-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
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
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ap == 7 {
		goto h
	}
	e = o
i:
	if e == 0 {
		f = o
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = S
j:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + T
	q = k & 65535
	r = q << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	bt = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bt
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	Fn10157(m, b+544, b+432, 136208, 3911064)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	Fn9870(m, b+592, b+416, b+400, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = c + l1
	bu = *(*float64)(unsafe.Add(a, uint32(s)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	Fn10157(m, b+560, b+368, 445096, 3911136)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if Y != 6 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn8778(m, b+480, b+272)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(E+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+480))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	Fn9870(m, b+528, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
o:
	t = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ba == 7 {
		goto p
	}
	g = t
q:
	if g == 0 {
		h = t
		goto r
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
r:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + ag
	v = l & 65535
	w = v << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bw = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bw
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	Fn9881(m, b+464, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bg == 7 {
		goto t
	}
	i = x
u:
	if i == 0 {
		j = x
		goto v
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aj
v:
	if j == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[13])))
	if int32(uint32(n)>>16) != j {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ak
	z = n & 65535
	A = z << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	by = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = by
w:
	H = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn10157(m, b+464, b+48, 127048, 3911424)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto x
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
y:
	m.G0 = b + 2656
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bs)
	goto i
c:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	Fn9162(m, b+592, b+448, 444960, 3910992)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn10157(m, b+496, b+352, 96720, 6223560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn9876(m, b+464, b+336, b+320, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	goto o
d:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn10157(m, b+512, b+240, 96720, 3911208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn9876(m, b+528, b+224, b+208, b+192, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
m:
	if E == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Z = Fn10003(m, b+256)
	a = m.M
	if Z == 0 {
		goto e
	}
	goto d
p:
	g = base.I32_trunc_sat_f64_u(bv)
	goto q
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn9162(m, b+464, b+112, 444040, 3911280)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(bx)
	goto u
g:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	Fn9162(m, b+464, b+64, 443768, 3911352)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto w
x:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto y
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, E, d, n, F, p, aq, ar, as, at, au, av, q int32
	var aw, G, ax, ay, az, aA, aB, aC, H, u, I, r, v, aD, J, K int32
	var w, x, y, z, e, f, A, aE, aF, aG, L, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, j, aR, c, N, O, aS, B, aT, P, Q, R int32
	var g, aU, aV, aW, S, aX, aY, aZ, a0, C, k, T, a1, a2, a3, U int32
	var s, a4, V, W, a5, a6, a7, a8, h, X, Y, a9, ba, bb, bc, bd int64
	var be, Z, bf, bg, bh, D, bi, bj, o, aa, bk, bl, bm, i, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, bA, ad, ae int64
	var bB, bC, af, ag, bD, bE, ah, bF, bG, bH, t, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ai int64
	var bQ, bR, bS, aj, ak, bT, l, bU, al, bV, bW, bX, am, bY float64
	_, _ = as, az
	an = m.G0
	b = an - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ao-(b+464)) < 131073 {
		goto k
	}
	Fn8678(m, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V & 4294967295
	if W != 7 {
		q = E
		goto f
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	n = base.I32_trunc_sat_f64_u(bQ)
	F = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = n
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	aq = Fn9094(m, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		q = n
		goto f
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au+p*24)+22)))
	if av == 0 {
		goto o
	}
	q = n
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn8826(m, b+432, b+288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = base.I32_trunc_sat_f64_u(bR)
	ax = *(*int32)(unsafe.Add(a, uint32(d+G)))
	H = E
	u = q
	I = G
	r = 65536
	v = ax
p:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 0 {
		goto q
	}
	J = d + l1
	K = d + u
	w = d + I
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = base.I32_trunc_sat_f64_u(bS)
	y = d + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = H + d + 9
	f = 0
	A = d
r:
	if r != 65536 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aF) <= uint32(f) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+aG)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
u:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aJ {
		goto d
	}
	if W != 7 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == aD {
		goto d
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn9434(m, b+368, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
c:
	U = f + 1
	if v != U {
		e = e + 12
		f = U
		A = A + 8
		goto r
	}
q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2512
	return
a:
	return
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB+p*24)+8))
	H = aC + 8
	u = n
	I = 0
	r = p
	v = ay
	goto p
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	goto h
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aH&4 == 0 {
		goto c
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aI = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aI)
	goto u
t:
	if h&4398046511104 != 0 {
		L = b + 384
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
d:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bT = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if z == 72 {
		goto x
	}
	if z != 7 {
		goto y
	}
	if u != x {
		goto b
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	if aO != base.I32_trunc_sat_f64_u(l) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_wrap_i64(D) != aP {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aQ&1 != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	j = b + 384
	aR = m.G0
	c = aR - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+176)))
	O = N + base.I32_trunc_sat_f64_u(bU)
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if aT != 0 {
		goto z
	}
	P = B + f*20
	al = *(*float64)(unsafe.Add(a, uint32(P)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if o != 58 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn10127(m, c+32, c)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
l:
	m.G0 = c + 48
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = bz
	am = bW
B:
	C = 2
	Fn9120(m, b+384, C)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if T != 0 {
		goto C
	}
	a1 = Fn10115(m, 439664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9394(m, b+384, b+96, 2259312, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9933(m, b+384, b+64, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
w:
	if Z == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aM = Fn10003(m, b+240)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	ad = ac & 4294967295
	if ad != 0 {
		af = ad
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(x)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn9424(m, b+400, b+192, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	af = bC
E:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = af
	am = bX
	goto B
j:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto e
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9878(m, b+384, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
y:
	if z&-129 != 67 {
		goto b
	}
	if D != 1 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9060(m, b+384, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
x:
	if D != 1 {
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(l)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(g) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(g) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	goto e
z:
	Q = f << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	bV = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(j))) = bV
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(j))) = al
	goto l
m:
	if base.F64_gt(l, float64(0)) != 0 {
		goto H
	}
	R = 0
I:
	g = R
	goto F
H:
	R = -1
	goto I
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn9878(m, b+384, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
G:
	if i&4398046511104 != 0 {
		S = b + 384
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
C:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto D
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var S, a, T, U, V, p, W, X, Y, Z, aa, ab, ac, ad, j, ae int32
	var af, ag, ah, ai, aj, ak int32
	var c, q, al, am, an, ao, r, s, t, ap, aq, ar, as, at, au, av int64
	var u, v, w, x, y, z, aw, ax, e, ay, az, k, aA, aB, A, aC int64
	var aD, aE, aF, B, aG, aH, C, aI, aJ, D, E, aK, aL, aM, aN, aO int64
	var aP, F, G, aQ, aR, f, aS, aT, l, H, I, aU, aV, J, aW, aX int64
	var d, i, K, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, g, L, n, N, O, a8, h, P, o, Q, R float64
	S = m.G0
	a = S - 2816
	m.G0 = a
	if 33030144 <= uint32(a+752) {
		goto f
	}
	T = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(T-(a+752)) < 131073 {
		goto f
	}
	Fn8678(m, a+752)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	V = *(*int32)(unsafe.Add(b, _consts[1]))
	p = V + l1
	a6 = *(*float64)(unsafe.Add(b, uint32(p)+40))
	q = int64(*(*uint8)(unsafe.Add(b, uint32(p)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = a6
	if q != 9 {
		goto l
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ao
	Fn9603(m, a+704, a+400, a+384)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	u = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = v
	w = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = x
	Fn9878(m, a+688, a+368, a+352)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = y
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	aw = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ax
	Fn9878(m, a+2800, a+336, a+320)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	e = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = g
	if 1 < uint64(e+-1) {
		goto n
	}
	L = float64(0)
	if base.F64_gt(g, L)|base.F64_lt(g, L) != 1 {
		goto c
	}
	n = g
	k = e
g:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = n
	aA = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aB
	Fn2009(m, a+592, a+288)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(A+-1) {
		goto o
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+592))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(b, uint32(a)+696))
	if j < 6 {
		goto d
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+688))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a8) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = B
	aG = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aH
	C = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	Fn9293(m, a+672, a+256, a+240)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	D = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = E
	aK = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aL
	Fn9233(m, a+2800, a+224, a+208)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aN
q:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aP
	F = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = G
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = G
	Fn9878(m, a+2800, a+192, a+176)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	f = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = h
	if 1 < uint64(f+-1) {
		goto r
	}
	P = float64(0)
	if base.F64_gt(h, P)|base.F64_lt(h, P) != 1 {
		goto e
	}
	o = h
	l = f
j:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = o
	H = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = H
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = I
	aU = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	Fn9878(m, a+640, a+144, a+128)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+648))
	if 1 < uint64(J+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+640))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
k:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	K = 4691254926150467584
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	aY = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	Fn2013(m, l0, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = a + 2816
		return
	}
a:
	return
l:
	r = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = r
	Fn10157(m, a+2800, a+464, 45176, 6215712)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = a7
	t = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = t
	ap = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = at
	Fn9870(m, a+2800, a+448, a+432, a+416)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = av
	goto m
c:
	n = float64(0)
	k = 195
	goto g
n:
	if e == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = az
	ab = Fn10003(m, a+304)
	b = m.M
	if ab != 0 {
		n = g
		k = e
		goto g
	}
	goto c
h:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aF
	goto q
o:
	if A == 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aD
	ad = Fn10003(m, a+272)
	b = m.M
	if ad == 0 {
		goto i
	}
	goto h
d:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aJ
	goto p
e:
	o = float64(0)
	l = 195
	goto j
r:
	if f == 0 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	ah = Fn10003(m, a+160)
	b = m.M
	if ah != 0 {
		o = h
		l = f
		goto j
	}
	goto e
b:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 0
	goto k
s:
	if J == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aX
	aj = Fn10003(m, a+112)
	b = m.M
	if aj != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, E, d, n, F, p, aq, ar, as, at, au, av, q int32
	var aw, G, ax, ay, az, aA, aB, aC, H, u, I, r, v, aD, J, K int32
	var w, x, y, z, e, f, A, aE, aF, aG, L, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, j, aR, c, N, O, aS, B, aT, P, Q, R int32
	var g, aU, aV, aW, S, aX, aY, aZ, a0, C, k, T, a1, a2, a3, U int32
	var s, a4, V, W, a5, a6, a7, a8, h, X, Y, a9, ba, bb, bc, bd int64
	var be, Z, bf, bg, bh, D, bi, bj, o, aa, bk, bl, bm, i, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, bA, ad, ae int64
	var bB, bC, af, ag, bD, bE, ah, bF, bG, bH, t, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ai int64
	var bQ, bR, bS, aj, ak, bT, l, bU, al, bV, bW, bX, am, bY float64
	_, _ = as, az
	an = m.G0
	b = an - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ao-(b+464)) < 131073 {
		goto k
	}
	Fn8678(m, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V & 4294967295
	if W != 7 {
		q = E
		goto f
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	n = base.I32_trunc_sat_f64_u(bQ)
	F = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = n
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	aq = Fn9094(m, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		q = n
		goto f
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au+p*24)+22)))
	if av == 0 {
		goto o
	}
	q = n
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn8826(m, b+432, b+288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = base.I32_trunc_sat_f64_u(bR)
	ax = *(*int32)(unsafe.Add(a, uint32(d+G)))
	H = E
	u = q
	I = G
	r = 65536
	v = ax
p:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 0 {
		goto q
	}
	J = d + l1
	K = d + u
	w = d + I
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = base.I32_trunc_sat_f64_u(bS)
	y = d + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = H + d + 9
	f = 0
	A = d
r:
	if r != 65536 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aF) <= uint32(f) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+aG)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
u:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aJ {
		goto d
	}
	if W != 7 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == aD {
		goto d
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn9434(m, b+368, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
c:
	U = f + 1
	if v != U {
		e = e + 12
		f = U
		A = A + 8
		goto r
	}
q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2512
	return
a:
	return
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB+p*24)+8))
	H = aC + 8
	u = n
	I = 0
	r = p
	v = ay
	goto p
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	goto h
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aH&4 == 0 {
		goto c
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aI = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aI)
	goto u
t:
	if h&4398046511104 != 0 {
		L = b + 384
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
d:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bT = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if z == 72 {
		goto x
	}
	if z != 7 {
		goto y
	}
	if u != x {
		goto b
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	if aO != base.I32_trunc_sat_f64_u(l) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_wrap_i64(D) != aP {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aQ&1 != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	j = b + 384
	aR = m.G0
	c = aR - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+176)))
	O = N + base.I32_trunc_sat_f64_u(bU)
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if aT != 0 {
		goto z
	}
	P = B + f*20
	al = *(*float64)(unsafe.Add(a, uint32(P)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if o != 58 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn10127(m, c+32, c)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
l:
	m.G0 = c + 48
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = bz
	am = bW
B:
	C = 2
	Fn9120(m, b+384, C)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if T != 0 {
		goto C
	}
	a1 = Fn10115(m, 435912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9394(m, b+384, b+96, 2256720, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9933(m, b+384, b+64, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
w:
	if Z == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aM = Fn10003(m, b+240)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	ad = ac & 4294967295
	if ad != 0 {
		af = ad
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(x)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn9424(m, b+400, b+192, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	af = bC
E:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = af
	am = bX
	goto B
j:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto e
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9878(m, b+384, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
y:
	if z&-129 != 67 {
		goto b
	}
	if D != 1 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9060(m, b+384, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
x:
	if D != 1 {
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(l)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(g) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(g) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	goto e
z:
	Q = f << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	bV = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(j))) = bV
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(j))) = al
	goto l
m:
	if base.F64_gt(l, float64(0)) != 0 {
		goto H
	}
	R = 0
I:
	g = R
	goto F
H:
	R = -1
	goto I
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn9878(m, b+384, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
G:
	if i&4398046511104 != 0 {
		S = b + 384
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
C:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto D
}
func Fn3175(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var S, a, T, U, V, W, j, k, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var f, as, at, au, av, aw, ax, l, n, ay, az, aA, aB, aC, aD, aE int64
	var c, o, aF, aG, p, q, aH, aI, aJ, r, aK, aL, aM, aN, s, t int64
	var aO, aP, u, aQ, aR, aS, aT, aU, aV, v, w, aW, aX, x, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, y, z, a6, a7, A, a8, a9, g, ba, bb int64
	var bc, B, C, bd, be, D, E int64
	var F, G, H, I, bf, d, bg, bh, h, J, K, i, L, N, O, P float64
	var Q, R, bi, e float64
	S = m.G0
	a = S - 2624
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto g
	}
	T = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(T-(a+560)) < 131073 {
		goto g
	}
	Fn8678(m, a+560)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f
	as = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = at
	Fn10157(m, a+544, a+400, 111360, 3697080)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ax
	Fn9881(m, a+464, a+384, a+368)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(l+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+464))
	G = float64(0)
	j = base.F64_gt(F, G) | base.F64_lt(F, G)
	if j != 0 {
		goto h
	}
	if j != 0 {
		goto o
	}
	H = float64(1)
p:
	d = H
	c = 2
f:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if o == 0 {
		goto i
	}
	if o != 7 {
		goto q
	}
	bg = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto i
	}
q:
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aG
	Fn10157(m, a+2608, a+304, 428544, 3697296)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	aH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aI
	Fn10157(m, a+2608, a+288, 130592, 3697368)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aJ
	bh = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = bh
r:
	r = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(r+-1) {
		goto s
	}
	h = float64(0)
	J = *(*float64)(unsafe.Add(b, uint32(a)+512))
	if base.F64_gt(J, h)|base.F64_lt(J, h) == 1 {
		goto j
	}
	e = h
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2624
	return
a:
	return
h:
	aA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aB
	Fn10157(m, a+528, a+336, 214592, 3697152)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	Fn10157(m, a+2608, a+320, 127168, 3697224)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	bf = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	d = bf
	c = aE
	goto f
n:
	n = 2
	if base.B2i32(l == 0) == 0 {
		goto t
	}
	d = float64(1)
	c = n
	goto f
o:
	H = float64(0)
	goto p
t:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = az
	k = Fn10003(m, a+352)
	b = m.M
	if k != 0 {
		goto h
	}
	if k != 0 {
		goto u
	}
	I = float64(1)
v:
	d = I
	c = n
	goto f
u:
	I = float64(0)
	goto v
d:
	e = float64(1)
	goto c
i:
	Fn10017(m, 42, 96968)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96968)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	Fn10157(m, a+2608, a+256, 104064, 3697584)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	aO = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aP
	Fn9881(m, a+448, a+240, a+224)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(u+-1) {
		goto x
	}
	i = float64(0)
	L = *(*float64)(unsafe.Add(b, uint32(a)+448))
	if base.F64_gt(L, i)|base.F64_lt(L, i) == 1 {
		e = i
		goto c
	}
k:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aT
	af = Fn10129(m, a+192, 127160, 4)
	b = m.M
	if af == 0 {
		goto e
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aV
	Fn10157(m, a+2608, a+176, 103888, 3697656)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = v
	aW = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	Fn9881(m, a+432, a+160, a+144)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(x+-1) {
		goto y
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+432))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto e
	}
	goto d
s:
	K = float64(0)
	if r == 0 {
		e = K
		goto c
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	ab = Fn10003(m, a+272)
	b = m.M
	if ab == 0 {
		e = K
		goto c
	}
	goto j
x:
	if u == 0 {
		goto k
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aR
	ae = Fn10003(m, a+208)
	b = m.M
	if ae == 0 {
		goto k
	}
	e = float64(0)
	goto c
e:
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = d
	if uint64(c+-1) < 2 {
		goto z
	}
	if c == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	aj = Fn10003(m, a+112)
	b = m.M
	if aj != 0 {
		goto l
	}
b:
	g = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	ba = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ba
	if g == 0 {
		goto m
	}
	if g != 7 {
		goto A
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+480))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto m
	}
A:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bc
	Fn10157(m, a+2608, a+16, 428544, 3697440)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	bd = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = be
	Fn10157(m, a+2608, a, 130592, 3697512)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	goto r
y:
	if x == 0 {
		goto e
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aZ
	ai = Fn10003(m, a+128)
	b = m.M
	if ai != 0 {
		goto d
	}
	goto e
l:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a3
	ak = Fn10129(m, a+96, 127048, 4)
	b = m.M
	if ak == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	Fn10157(m, a+2608, a+80, 105600, 3697728)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	Fn9881(m, a+416, a+64, a+48)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(A+-1) {
		goto B
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+416))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto d
	}
	goto b
z:
	P = float64(0)
	if base.F64_gt(d, P)|base.F64_lt(d, P) != 1 {
		goto b
	}
	goto l
B:
	if A == 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a9
	an = Fn10003(m, a+32)
	b = m.M
	if an != 0 {
		goto d
	}
	goto b
m:
	goto w
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, l, U, V, W, X, Y, Z, aa int32
	var ab, n, ac, o, ad, ae, af, ag, ah, p, ai, g, aj, ak, al, am int32
	var an, q int32
	var c, r, ao, ap, aq, ar, s, as, at, t, au, av, aw, u, ax, ay int64
	var az, aA, v, w, aB, aC, aD, aE, aF, aG, x, y, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, h, aQ, aR, k, aS, aT, aU, aV, aW, z, aX int64
	var aY, aZ, a0, a1, a2, A, a3, a4, a5, e, a6, a7, B, a8, a9, ba int64
	var bb, bc, bd, be, bf, f, bg int64
	var C, D, E, F, bh, G, H, bi, bj, bk, i, I, J, bl, bm, bn float64
	var d, K, bo, bp, L, j float64
	N = m.G0
	b = N - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	c = 0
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
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(r+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	m.G0 = b + 2624
	return
a:
	return
c:
	az = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	Fn10157(m, b+2608, b+320, 48232, 4369992)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn10157(m, b+528, b+304, 488616, 4370064)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn9881(m, b+512, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn10157(m, b+496, b+256, 488616, 4370136)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(x) == 4 {
		goto p
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if y&4294967295 != 4 {
		goto q
	}
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn9070(m, b+2608, 1, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	h = aL
	i = bi
r:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn10157(m, b+2608, b+176, 488352, 4370208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	if 1 < uint64(k+-1) {
		goto s
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+544))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ai + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	bn = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bn
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9878(m, b+2608, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = d
	if 1 < uint64(e+-1) {
		goto t
	}
	K = float64(0)
	if base.F64_gt(d, K)|base.F64_lt(d, K) == 1 {
		goto j
	}
	f = e
	j = d
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = j
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	goto o
g:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn10157(m, b+544, b+400, 488352, 4369920)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(s+-1) {
		goto u
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+544))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto e
	}
	goto c
n:
	if r == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	Q = Fn10003(m, b+416)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	l = T + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	bh = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bh
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	Fn9878(m, b+464, b+368, b+352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(u+-1) {
		goto v
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+464))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto c
	}
	goto b
u:
	if s == 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	S = Fn10003(m, b+384)
	a = m.M
	if S != 0 {
		goto c
	}
	goto e
v:
	if u == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	V = Fn10003(m, b+336)
	a = m.M
	if V != 0 {
		goto c
	}
	goto b
q:
	if x == 1 {
		n = b + 512
		goto w
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn9067(m, b+2608, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = b + 2608
w:
	bj = *(*float64)(unsafe.Add(a, uint32(n)))
	if y == 1 {
		o = b + 496
		goto x
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	Fn9067(m, b+448, b+224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = b + 448
x:
	bk = *(*float64)(unsafe.Add(a, uint32(o)))
	h = 1
	i = base.F64_sub(bj, bk)
	goto r
k:
	f = 2
	j = L
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = i
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn10157(m, b+2608, b+144, 488352, 4370280)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aY != 1 {
		goto l
	}
	if z != 1 {
		goto l
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+496))
	p = base.F64_gt(bl, bm)
y:
	L = base.F64_convert_i32_u(p)
	goto k
s:
	if k == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	ae = Fn10003(m, b+160)
	a = m.M
	if ae == 0 {
		goto i
	}
	goto h
l:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	ag = Fn10149(m, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = base.B2i32(ag == 1)
	goto y
j:
	bo = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bo
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn9878(m, b+432, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	if h != 1 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bb != 1 {
		goto m
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = base.F64_gt(i, bp)
z:
	L = base.F64_convert_i32_u(q)
	goto k
t:
	if e == 0 {
		f = 0
		j = d
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	ak = Fn10003(m, b+64)
	a = m.M
	if ak == 0 {
		f = e
		j = d
		goto d
	}
	goto j
m:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	am = Fn10149(m, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = base.B2i32(am == 1)
	goto z
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, v, c, e, ac, f, l, ad, w, x, y, ae, af int32
	var ag, n, z, ah, ai, aj, ak, A, g, al, h, o, am, B, C, D int32
	var an, ao, ap, aq, p, E, ar, as, at, au, av, q, F, aw, G, i int32
	var ax, j, r, ay, H, I, J, az, aA, aB, aC, aD, aE int32
	var d, aF, aG, aH, aI, K, L, aJ, aK, N, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, O, P, aT, aU, aV, aW, aX, aY, aZ, a0, s, t, Q, R int64
	var a1, a2, S, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, T, U, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, u, V, W, bt, bu, X, Y, bv, bw, k float64
	Z = m.G0
	b = Z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto k
	}
	e = v
l:
	if e == 0 {
		f = v
		goto m
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
m:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ad
	x = l & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	bs = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bs
n:
	K = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn9881(m, b+416, b+336, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(N+-1) {
		goto o
	}
	u = float64(0)
	V = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(V, u)|base.F64_lt(V, u) == 1 {
		goto e
	}
	k = u
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2576
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(br)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	Fn9162(m, b+432, b+352, 279672, 3452928)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	n = 0
	z = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+z))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(z)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ah == n {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn9166(m, b+464, b+288, 146936, b+272, 3453000, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto s
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn9166(m, b+496, b+256, 46288, b+240, 3453072, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	A = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto t
	}
	g = A
u:
	if g == 0 {
		h = A
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
v:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + am
	C = o & 65535
	D = C << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	bu = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bu
w:
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	Q = 4688824455697268736
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn9870(m, b+384, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(S+-1) {
		goto x
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto g
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 0
	F = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+F))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	if av == q {
		goto q
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn9166(m, b+432, b+112, 146384, b+96, 3453288, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
y:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	G = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto z
	}
	i = G
A:
	if i == 0 {
		j = G
		goto B
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ax
B:
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != j {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + ay
	I = r & 65535
	J = I << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bw = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bw
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn9870(m, b+448, b+64, b+48, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aB == 0 {
		goto p
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn9166(m, b+432, b+16, 146776, b, 3453432, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = float64(1)
	goto b
o:
	W = float64(0)
	if N == 0 {
		k = W
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	ag = Fn10003(m, b+304)
	a = m.M
	if ag == 0 {
		k = W
		goto b
	}
	goto e
C:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = base.I32_trunc_sat_f64_u(bt)
	goto u
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	Fn9162(m, b+432, b+224, 245184, 3453144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 0
	E = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+E))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(E)
	if aq == p {
		goto C
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn9166(m, b+432, b+144, 146424, b+128, 3453216, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto y
x:
	if S == 0 {
		goto h
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	ap = Fn10003(m, b+160)
	a = m.M
	if ap == 0 {
		goto h
	}
	goto g
z:
	i = base.I32_trunc_sat_f64_u(bv)
	goto A
i:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	Fn9162(m, b+432, b+80, 280040, 3453360)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, e, h, d, A, k, B, C, D, E, l, n, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, o, ab, ac, ad, ae, af int32
	var c, p, q, ag, ah, ai, aj, ak, al, am, r, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE, f, aF int64
	var g, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, t, a8, u int64
	var v, i, j, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, w, bk, bl, bm, bn float64
	x = m.G0
	b = x - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	d = e + h
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bh
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + A
	bi = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bi
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	Fn10157(m, b+704, b+496, 721248, 5621568)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	Fn10157(m, b+688, b+480, 721928, 5621640)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	Fn10157(m, b+672, b+464, 740440, 5621712)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	E = Fn10129(m, b+448, 128088, 8)
	a = m.M
	if E == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l)
	n = e + l
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bj = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	Fn10157(m, b+608, b+432, 721248, 5621784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	Fn10157(m, b+592, b+416, 721928, 5621856)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn10157(m, b+576, b+400, 455464, 5621928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	Fn9876(m, b+656, b+384, b+368, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if J != 33 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if K != 0 {
		w = float64(87832)
		goto i
	}
	L = Fn9365(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = base.F64_convert_i32_u(L)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = w
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9164(m, b+544, b+304, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	bk = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto k
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	if f == 0 {
		goto d
	}
	if f != 7 {
		goto l
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto d
	}
l:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn10113(m, R+6336, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(S)
	if base.I32_wrap_i64(f) != 32 {
		goto m
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	Fn8768(m, b+544, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
n:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
b:
	m.G0 = b + 2784
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn10157(m, b+544, b+112, 3152, 5622216)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Z != 0 {
		goto e
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bm) != 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+544, b+320, 32, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn10157(m, b+624, b+272, 3152, 5622144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn4049(m, l0, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn10157(m, b+560, b+224, 54560, 6309456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn9870(m, b+544, b+208, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	goto n
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + aa
	bn = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bn
	t = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn10157(m, b+544, b+96, 721248, 5622288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn10157(m, b+544, b+80, 721928, 5622360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn10157(m, b+640, b+64, 455464, 5622432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, Y, Z, n, e, f, aa, g, k, ab, o, p, q int32
	var ac, ad, ae, af, ag, ah, ai, r, aj, ak, s, al, d, t, h, am int32
	var i, l, an, u, v, w, ao, ap, aq, ar, j, x, as, at, au, av int32
	var aw int32
	var c, ax, ay, y, az, aA, aB, aC, aD, aE, aF, aG, z, A, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, B, C, aT, aU, D, E int64
	var aV, aW, F, aX, aY, aZ, a0, a1, a2, a3, a4, G, H, a5, a6, a7 int64
	var a8, a9, ba, I, bb, J, K, L, N, bc, bd, be, bf, O, P, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, Q int64
	var R, S, bq, br, T, U, bs, bt, bu float64
	V = m.G0
	b = V - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(W-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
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
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	Fn10157(m, b+672, b+464, 153424, 3204240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(y+-1) {
		goto j
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto e
	}
b:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 4684511621337317376
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	Fn8736(m, b+560, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	E = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	Fn9906(m, b+528, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(F+-1) {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+528))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		d = r
		goto f
	}
	j = r
c:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	x = j + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	bu = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	Fn10157(m, b+560, b+160, 376, 3204744)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn8763(m, b+496, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 4688562222174044160
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn9218(m, b+560, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn9924(m, b+560, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
		m.G0 = b + 2736
		return
	}
a:
	return
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto l
	}
	f = n
m:
	if f == 0 {
		g = n
		goto n
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aa
n:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + ab
	p = k & 65535
	q = p << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	br = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = br
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn10157(m, b+608, b+416, 153424, 3204384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	Fn10157(m, b+592, b+400, 128032, 3204456)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	Fn10157(m, b+576, b+384, 128016, 3204528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn9870(m, b+560, b+368, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
j:
	if y == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	Z = Fn10003(m, b+448)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto e
l:
	f = base.I32_trunc_sat_f64_u(bq)
	goto m
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	Fn9162(m, b+560, b+432, 227976, 3204312)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	t = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto q
	}
	h = t
r:
	if h == 0 {
		i = t
		goto s
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = am
s:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	u = d + an
	v = l & 65535
	w = v << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	bt = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bt
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn9881(m, b+640, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aq == 0 {
		goto p
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn9166(m, b+624, b+192, 127936, b+176, 3204672, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = d
	goto c
k:
	if F == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		j = aj
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	ak = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	al = Fn10003(m, b+256)
	a = m.M
	if al == ak {
		j = s
		goto c
	}
	d = s
	goto f
q:
	h = base.I32_trunc_sat_f64_u(bs)
	goto r
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn9162(m, b+560, b+240, 277256, 3204600)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, d, e, af, ag, ah, ai, h, j, i, aj, ak, f int32
	var al, am, k, l, an, n, ao, o, ap, g, aq, ar, as, p, at, au int32
	var av, aw, q, r, s, t, ax, ay, u, v, w, x, y, az, z, A int32
	var aA, B int32
	var c, aB, aC, C, aD, aE, D, E, aF, aG, F, aH, aI, G, H, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, I, aV, aW, aX, aY int64
	var aZ, J, K, a0, a1, L, a2, a3, N, O, P, a4, a5, Q, R, S int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, T, bn int64
	var U, bo, V, W, bp, X, Y, Z, bq, aa, br, ab, bs, bt float64
	ac = m.G0
	b = ac - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ad-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	U = *(*float64)(unsafe.Add(a, uint32(e)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = U
	if C != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	af = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(U))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(af)
	h = b + 528
e:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	bo = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(bo, float64(-1))
p:
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	W = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H != 1 {
		goto q
	}
	f = base.B2i32(G != 1) | base.F64_ne(V, W)
c:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	al = Fn10129(m, b+224, 127616, 2)
	a = m.M
	if al == 0 {
		goto r
	}
	if f != 0 {
		goto f
	}
	k = 24
	l = 32
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + an
	bp = *(*float64)(unsafe.Add(a, uint32(n+k)))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bp
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
b:
	m.G0 = b + 2640
	return
a:
	return
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	Fn9872(m, b+528, b+384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(D) != 4 {
		goto t
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	Fn9070(m, b+512, 1, b+352, b+336)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
t:
	if D == 1 {
		h = b + 528
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	Fn9067(m, b+448, b+368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = b + 448
	goto e
g:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	B = d + aA
	bt = *(*float64)(unsafe.Add(a, uint32(B+z)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(B+A))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bt
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	goto b
h:
	z = 72
	A = 80
	goto g
i:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	K = 4692555098650312704
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn9903(m, b+432, b+192, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(L+-1) {
		goto u
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto j
	}
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn4338(m, b+576, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	v = d + u
	if g != 0 {
		goto v
	}
	w = 104
w:
	ab = *(*float64)(unsafe.Add(a, uint32(v+w)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	if g != 0 {
		goto x
	}
	x = 112
y:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v+x))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(y) & 255
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bi != 1 {
		goto l
	}
	if y&255 != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bs = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(bs, ab)
	goto b
z:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	o = 1
	ap = Fn10129(m, b+304, 127608, o)
	a = m.M
	if ap != 0 {
		goto h
	}
	g = o
	goto i
r:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	ao = Fn10129(m, b+208, 127608, 1)
	a = m.M
	if ao == 0 {
		g = f
		goto i
	}
	if f != 0 {
		goto h
	}
	z = 56
	A = 64
	goto g
f:
	k = 40
	l = 48
	goto s
A:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	am = Fn10129(m, b+320, 127616, 2)
	a = m.M
	if am == 0 {
		goto z
	}
	goto f
q:
	j = base.I32_wrap_i64(G)
	i = base.I32_wrap_i64(H)
	if i&-129 != 67 {
		goto B
	}
	if j&-129 == 67 {
		aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
		aj = Fn10130(m, b+256, b+240)
		a = m.M
		f = base.B2i32(aj == 0)
		goto c
	}
B:
	if i != j {
		goto A
	}
	if i == 4 {
		aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
		ak = Fn10146(m, b+288, b+272)
		a = m.M
		f = base.B2i32(ak != 0)
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(W))
	goto c
j:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	p = d + as
	N = int64(*(*uint8)(unsafe.Add(a, uint32(p)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(p)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Z
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9877(m, b+448, b+144, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn4338(m, b+448, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	if N != 1 {
		goto m
	}
	if S != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	bq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(Z, bq)
C:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	q = d + aw
	if g != 0 {
		goto D
	}
	r = 104
E:
	aa = *(*float64)(unsafe.Add(a, uint32(q+r)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aa
	if g != 0 {
		goto F
	}
	s = 112
G:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(t) & 255
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bb != 1 {
		goto n
	}
	if t&255 != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	br = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(br, aa)
	goto b
u:
	if L == 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	ar = Fn10003(m, b+160)
	a = m.M
	if ar == 0 {
		goto k
	}
	goto j
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn9558(m, b+496, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
D:
	r = 120
	goto E
F:
	s = 128
	goto G
n:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	Fn9558(m, l0, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
v:
	w = 120
	goto w
x:
	x = 128
	goto y
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9558(m, l0, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, j, Y, k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var c, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, d, av, aw int64
	var ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, f, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, aU, aV, n, o, g, h int64
	var p, q, aW, aX, aY, aZ, a0, r, s, t, u, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, v int64
	var i, w, x, y, z, A, B, C, D, E, F float64
	G = m.G0
	b = G - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+640)) < 131073 {
		goto f
	}
	Fn8678(m, b+640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	J = Fn10129(m, b+416, 132904, 5)
	a = m.M
	if J != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	Fn10157(m, b+624, b+400, 139696, 3717744)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	L = Fn10129(m, b+384, 147544, 5)
	a = m.M
	if L != 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	N = Fn10129(m, b+368, 124288, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 2
	i = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	w = float64(0)
	if base.F64_gt(i, w)|base.F64_lt(i, w) != 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	Fn10157(m, b+608, b+352, 139696, 3717816)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	P = Fn10129(m, b+336, 124288, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(P)
l:
	d = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	if 1 < uint64(d+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto c
	}
g:
	e = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	if 1 < uint64(e+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+608))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
h:
	f = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	if 1 < uint64(f+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto e
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(l+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto j
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2688
	return
a:
	return
c:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn10157(m, b+592, b+304, 139696, 3717888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	S = Fn10129(m, b+288, 123784, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(S)
	goto g
m:
	if d == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Q = Fn10003(m, b+320)
	a = m.M
	if Q != 0 {
		goto g
	}
	goto c
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn10157(m, b+576, b+256, 139696, 3717960)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	V = Fn10129(m, b+240, 139328, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(V)
	goto h
n:
	if e == 0 {
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	T = Fn10003(m, b+272)
	a = m.M
	if T != 0 {
		goto h
	}
	goto d
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn10157(m, b+560, b+208, 139696, 3718032)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	j = Fn10129(m, b+192, 132904, 5)
	a = m.M
	if j == 0 {
		k = j
		goto q
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	Y = Fn10129(m, b+176, 123784, 5)
	a = m.M
	k = Y
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(k)
	goto i
o:
	if f == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	W = Fn10003(m, b+224)
	a = m.M
	if W != 0 {
		goto i
	}
	goto e
j:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn10155(m, b+544, b+144, 430584, 3718104, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn10157(m, b+544, b+128, 430896, 3718176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn10157(m, b+544, b+112, 434144, 3718248)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aW&4294967167 != 67 {
		goto r
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4691202424470241280
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4683926956029247488
	Fn10143(m, b+528, 3, b+448)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	if ae != 0 {
		F = float64(87904)
		goto s
	}
	af = Fn9382(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(af)
s:
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9933(m, b+432, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn10015(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Z = Fn10003(m, b+160)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto j
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn9072(m, b+496, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, h, ad int32
	var ae, i, af, ag, ah, ai, l, j, n, aj, f, o, p, e, ak, q int32
	var al, am, r, d, an, ao, s, ap, aq, ar, as int32
	var c, at, au, t, u, av, aw, ax, ay, v, w, az, aA, aB, aC, aD int64
	var aE, aF, aG, g, aH, aI, aJ, aK, x, y, z, A, aL, B, C, aM int64
	var aN, aO, aP, aQ, aR, D, E, aS, aT, aU, F, G, aV, aW, aX, aY int64
	var aZ, a0, k, H, a1, a2, a3, a4, a5, I, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, J int64
	var bf, K, L, N, bg, bh, O, bi, P, bj, bk float64
	Q = m.G0
	b = Q - 2704
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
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
	T = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if T != 72 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(bf))))
	L = base.F64_convert_i32_u(V)
h:
	if base.F64_gt(L, float64(0)) != 0 {
		goto d
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto i
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
j:
	m.G0 = b + 2704
	return
a:
	return
d:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn9878(m, b+608, b+320, b+304)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn10157(m, b+592, b+288, 712648, 5456256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn5067(m, b+2688, b+272, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if g == 0 {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if g != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto f
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	if g&4294967167 != 67 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aI
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	Fn10143(m, b+2688, 3, b+464)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	h = base.I32_wrap_i64(A)
	if h < 6 {
		goto b
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0) != 0 {
		goto b
	}
	if h|128 == 195 {
		goto b
	}
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	Fn9293(m, b+2688, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
n:
	D = 4694369911311433728
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn9233(m, b+2688, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	i = Fn10106(m, 0, 2)
	a = m.M
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	Fn9878(m, b+576, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	Fn10157(m, b+560, b+128, 214592, 5456688)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10157(m, b+2688, b+112, 128032, 5456760)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if k != 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ai
p:
	n = j + l1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))))
	bi = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	P = bi
	f = j
	o = aj
q:
	p = 3
	Fn9120(m, b+544, p)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = f + base.I32_trunc_sat_f64_u(bj)
	ak = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694370735945154560
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if q != 0 {
		goto r
	}
	al = Fn10115(m, 712904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(al)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn9394(m, b+2688, b+96, 2471424, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	Fn10112(m, i, 0, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+i))) = 1
	r = 4
	Fn9120(m, b+528, r)
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = f + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aU)
	an = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(an)
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694369361555619840
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693767447658889216
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bh
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(i)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if s != 0 {
		goto t
	}
	ap = Fn10115(m, 712944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ap)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9394(m, b+2688, b+48, 2471496, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn5065(m, b+2688, l1, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	X = Fn10149(m, b+352, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 1 {
		goto e
	}
	goto d
g:
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	Fn9872(m, b+2688, b+368)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = u
	if t != u {
		goto v
	}
	L = K
	goto h
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	goto n
f:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 0
	goto b
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn9072(m, b+2672, b+240)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
o:
	O = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		j = l
		goto p
	}
w:
	P = O
	f = l
	o = base.I32_wrap_i64(k)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto u
i:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto j
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, K, L, N, O, P, Q, R, h, S, T, U, V int32
	var d, e, i, j, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak int32
	var c, k, l, al, am, an, ao, ap, aq, ar, as, n, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, q int64
	var a0, a1, r, s, t, u, a2, a3, v, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, w, x, f, g, y, z, be, bf, bg, bh, A int64
	var B, C, bi, D, E, bj, F, G float64
	H = m.G0
	a = H - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(I-(a+800)) < 131073 {
		goto e
	}
	Fn8678(m, a+800)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	l = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = l
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	Fn9900(m, a+784, a+544, a+528)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ao
	Fn10157(m, a+768, a+512, 111328, 3706512)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = as
	Fn9881(m, a+624, a+496, a+480)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(n+-1) {
		goto i
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+624))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
j:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aT
	Fn10157(m, a+752, a+448, 217832, 3706728)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	Fn9881(m, a+592, a+432, a+416)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(p+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+592))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
b:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2848
	return
a:
	return
g:
	Fn10017(m, 42, 96968)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aw
	Fn10157(m, a+752, a+176, 431136, 3706584)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(a)+760))
	if Q != 72 {
		goto l
	}
	R = 0
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+752))
	S = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(bi))+12))
	if S == R {
		goto m
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ay
	Fn10157(m, a+688, a+96, 111680, 3706656)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aE
	Fn9870(m, a+720, a+80, a+64, a+48)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	if n == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	O = Fn10003(m, a+464)
	b = m.M
	if O != 0 {
		goto j
	}
	goto d
l:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aL
	Fn10157(m, a+656, a+160, 111680, 6213552)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aR
	Fn9870(m, a+736, a+144, a+128, a+112)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
m:
	V = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	d = Fn10049(m, V, 72)
	b = m.M
	e = h + d
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	i = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d + i
	j = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = j
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	Fn10109(m, d, j, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(d)
	o = 72
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	aH = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a))) = aJ
	Fn9301(m, a+720, a+i, a)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	if q != 7 {
		goto n
	}
	bj = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto g
	}
n:
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a1
	Fn10157(m, a+736, a+384, 268120, 3706800)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	Fn10157(m, a+576, a+368, 433000, 3706872)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a3
	Fn9881(m, a+720, a+352, a+336)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if 1 < uint64(v+-1) {
		goto o
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+720))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto c
	}
h:
	w = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	Fn10157(m, a+576, a+256, 433048, 3707016)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g
	y = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	be = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bh
	Fn9876(m, a+576, a+240, a+224, a+208, a+192)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	if p == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	ab = Fn10003(m, a+400)
	b = m.M
	if ab == 0 {
		goto b
	}
	goto f
c:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a7
	Fn10157(m, a+704, a+304, 433024, 3706944)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bb
	Fn9881(m, a+576, a+288, a+272)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bd
	goto h
o:
	if v == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a5
	af = Fn10003(m, a+320)
	b = m.M
	if af != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, h, J, e, d, K, k, i int32
	var L, N, O, P, Q, R, S, T, f, g, l, n, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad int32
	var c, j, ae, af, o, p, ag, ah, q, ai, aj, ak, al, am, an, r int64
	var ao, s, t, ap, aq, ar, as, at, au, av, aw, ax, ay, u, az, aA int64
	var aB, aC, aD, aE, aF, v, aG, aH, aI, w, aJ, aK, aL, aM, aN, x int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, y int64
	var a9, ba, bb, z, A, bc, bd, be, bf, bg float64
	B = m.G0
	b = B - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+768)) < 131073 {
		goto e
	}
	Fn8678(m, b+768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if j != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(a9))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(F)
	h = b + 752
f:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	ba = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_add(ba, float64(-1))
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	Fn9878(m, b+720, b+432, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	bb = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bb
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	Fn10157(m, b+688, b+400, 125840, 2980320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+720))
	s = *(*int64)(unsafe.Add(a, uint32(b)+696))
	A = *(*float64)(unsafe.Add(a, uint32(b)+688))
	t = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if t != 1 {
		goto i
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(z, A) != 0 {
		goto d
	}
c:
	if j != 72 {
		goto j
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bc))+12))
	if O == 0 {
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn10157(m, b+656, b+128, 111680, 2980464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bd
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn10157(m, b+608, b+112, 125840, 2980536)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn9870(m, b+528, b+96, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2816
	return
a:
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	Fn9872(m, b+752, b+496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if base.I32_wrap_i64(o) != 4 {
		goto l
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	Fn9070(m, b+736, 1, b+464, b+448)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
l:
	if o == 1 {
		h = b + 752
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	Fn9067(m, b+528, b+480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = b + 528
	goto f
d:
	if j != 72 {
		goto m
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bg))+12))
	if Y == 0 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	Fn10157(m, b+672, b+272, 212544, 2980392)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn9881(m, b+528, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	k = base.I32_wrap_i64(s)
	i = base.I32_wrap_i64(t)
	if i&-129 != 67 {
		goto o
	}
	if k&-129 == 67 {
		goto p
	}
o:
	if i != k {
		goto c
	}
	if i != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	L = Fn10146(m, b+384, b+368)
	a = m.M
	if L == 0 {
		goto d
	}
	goto c
q:
	if base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(A) {
		goto d
	}
	goto c
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	N = Fn10130(m, b+352, b+336)
	a = m.M
	if N == 0 {
		goto c
	}
	goto d
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn10157(m, b+592, b+208, 111680, 6198072)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bf
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn10157(m, b+560, b+192, 125840, 6198144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn9870(m, b+528, b+176, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	be = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn10157(m, b+640, b+48, 125840, 2980608)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	f = Fn10049(m, T, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	l = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn10109(m, f, n, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(f)
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	Fn9301(m, b+528, b+l, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn10157(m, b+656, b+320, 212544, 6198000)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn9881(m, b+528, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn8734(m, b+528, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, u, c, e, al, f, p, am, v, w, x int32
	var an, ao, ap, y, g, aq, h, q, ar, z, A, B, as, at, C, i int32
	var au, j, r, av, D, E, F, aw, ax, G, k, ay, l, s, az, H int32
	var I, J, aA, aB, K, n, aC, o, t, aD, L, N, O, aE, aF, aG int32
	var aH int32
	var d, P, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var Q, R, aW, aX, aY, aZ, S, a0, a1, a2, a3, a4, a5, T, U, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, V, W, X, Y, be, bf, bg, bh, bi int64
	var bj, Z, aa, bk, bl, bm, bn, bo, bp, bq, br, ab, ac, bs, bt, bu int64
	var bv, bw, bx, ad int64
	var by, bz, bA, ae, af, bB, bC, bD, bE, bF, bG, bH, bI float64
	ag = m.G0
	b = ag - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ah-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P == d {
		goto d
	}
	if P != 7 {
		goto k
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto d
	}
k:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	Fn10157(m, b+400, b+320, 111736, 3854040)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn10157(m, b+368, b+304, 175344, 3854112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto l
	}
	e = u
m:
	if e == 0 {
		f = u
		goto n
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = al
n:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + am
	w = p & 65535
	x = w << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	bA = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bA
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn9870(m, b+352, b+272, b+256, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(S+-1) {
		goto p
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+384))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto f
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG == 0 {
		goto q
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
r:
	m.G0 = b + 2480
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = base.I32_trunc_sat_f64_u(bz)
	goto m
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn9162(m, b+352, b+288, 443768, 3854184)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto o
f:
	y = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto s
	}
	g = y
t:
	if g == 0 {
		h = y
		goto u
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
u:
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(q)>>16) != h {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ar
	A = q & 65535
	B = A << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	bC = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bC
v:
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn9881(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	C = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto w
	}
	i = C
x:
	if i == 0 {
		j = C
		goto y
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
y:
	if j == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != j {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + av
	E = r & 65535
	F = E << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bE = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bE
z:
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn9870(m, b+352, b+144, b+128, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto A
	}
	k = G
B:
	if k == 0 {
		l = G
		goto C
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
C:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + az
	I = s & 65535
	J = I << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bG = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bG
D:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn9881(m, b+352, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	K = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto E
	}
	n = K
F:
	if n == 0 {
		o = K
		goto G
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aC
G:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aD
	N = t & 65535
	O = N << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bI = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bI
H:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
p:
	if S == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	ap = Fn10003(m, b+224)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto f
s:
	g = base.I32_trunc_sat_f64_u(bB)
	goto t
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn9162(m, b+352, b+208, 444040, 3854256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(bD)
	goto x
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn9162(m, b+352, b+160, 444056, 3854328)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto z
A:
	k = base.I32_trunc_sat_f64_u(bF)
	goto B
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	Fn9162(m, b+352, b+96, 444040, 3854400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
E:
	n = base.I32_trunc_sat_f64_u(bH)
	goto F
j:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	Fn9162(m, b+352, b+48, 443768, 3854472)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto H
q:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto r
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, e, h, f, u, v, L, p, N, O, w, P, Q int32
	var x, d, R, y, S, T, U, i, V, W, z, X, Y, Z, aa, ab int32
	var A, g, B, ac, ad, ae, af int32
	var c, C, ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as int64
	var j, at, au, av, aw, ax, ay, E, az, aA, k, aB, aC, aD, aE, aF int64
	var aG, aH, aI, l, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, n, q, F int64
	var aS, aT, aU, o, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8 int64
	var a9, G, ba, r, bb, bc, H, bd, s, t, be float64
	I = m.G0
	b = I - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 2)
	a = m.M
	f = e + h
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a9
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto d
	}
	Fn10056(m, h)
	a = m.M
d:
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+v))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	G = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = G
	L = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(L)
	Fn10056(m, h)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn10113(m, p+8520, h)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	Fn10157(m, b+800, b+432, 217536, 5402904)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	w = 0
	P = Fn10113(m, p+8521, w)
	a = m.M
	Q = Fn10113(m, p+8522, w)
	a = m.M
	x = 5
	Fn9120(m, b+768, x)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+768))
	d = e + base.I32_trunc_sat_f64_u(ba)
	R = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(Q)
	r = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = r
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if y != 0 {
		goto e
	}
	S = Fn10115(m, 706296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(S)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	am = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	Fn9394(m, b+528, b+416, 2466096, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	i = e + U
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	bb = *(*float64)(unsafe.Add(a, uint32(i)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bb
	as = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	bc = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bc
	Fn9120(m, b+704, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	Fn9876(m, b+688, b+384, b+368, b+352, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	z = e + W
	E = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	H = *(*float64)(unsafe.Add(a, uint32(z)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = H
	Fn9120(m, b+640, 2)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	Fn10157(m, b+624, b+320, 455032, 5403120)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn9876(m, b+608, b+304, b+288, b+272, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn10157(m, b+592, b+240, 455032, 5403192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn9876(m, b+528, b+224, b+208, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn10157(m, b+528, b+160, 222304, 5403264)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if n == 0 {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if n != 7 {
		q = n
		t = s
		goto c
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		q = n
		t = s
		goto c
	}
g:
	q = 7
	t = float64(0)
c:
	A = 2
	Fn9120(m, b+576, A)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = e + base.I32_trunc_sat_f64_u(be)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bd
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if B != 0 {
		goto h
	}
	ac = Fn10115(m, 706352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn9394(m, b+528, b+144, 2466168, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn9876(m, b+560, b+112, b+96, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn9876(m, b+528, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = b + 2880
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto i
}
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, p, c, e, ae, f, l, af, q, r, s, ag, ah int32
	var ai, aj, ak, t, g, al, h, n, am, u, v, w, an, ao, ap, x int32
	var aq, ar, as, at, y, i, au, j, o, av, z, A, B, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, C, D, aF, aG, aH, aI, E, F, aJ int64
	var aK, aL, aM, G, H, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, I, J, K, L, N, O, aZ, a0, P, a1, Q, R, S, T, a2 int64
	var a3, a4, a5, U, V, W, k, X, a6, a7, a8, a9, ba, bb, bc, bd int64
	var Y, Z, be, bf, bg, bh, aa int64
	var bi, bj, bk, bl, bm, bn, bo, bp float64
	ab = m.G0
	b = ab - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto h
	}
	e = p
i:
	if e == 0 {
		f = p
		goto j
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ae
j:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + af
	r = l & 65535
	s = r << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	bj = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bj
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn10157(m, b+608, b+416, 135176, 3190056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	Fn10157(m, b+592, b+400, 207456, 3190128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if E == 0 {
		goto l
	}
	if E != 7 {
		goto d
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bk) != 0 {
		goto d
	}
l:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
m:
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	Fn9933(m, b+544, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV == 7 {
		goto n
	}
	g = t
o:
	if g == 0 {
		h = t
		goto p
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
p:
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(n)>>16) != h {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + am
	v = n & 65535
	w = v << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	bm = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bm
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn10157(m, b+624, b+272, 214544, 3190344)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = 4647767592004485120
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn9870(m, b+544, b+256, b+240, b+224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = c + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	bn = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn10157(m, b+544, b+208, 376, 3190416)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn8763(m, b+496, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	T = 4688553426081021952
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	Fn9218(m, b+544, b+176, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9933(m, b+544, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto r
	}
	i = y
s:
	if i == 0 {
		j = y
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
t:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + av
	A = o & 65535
	B = A << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	bp = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bp
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn10157(m, b+640, b+32, 214584, 3190560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn9881(m, b+544, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 2720
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bi)
	goto i
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	Fn9162(m, b+544, b+432, 269408, 3189984)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto k
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn10157(m, b+560, b+384, 269256, 3190200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bl)
	goto o
e:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	Fn9162(m, b+544, b+288, 268120, 3190272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bo)
	goto s
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	Fn9162(m, b+544, b+48, 268120, 3190488)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, z, h, A, B, C, D, E, F, i, G int32
	var H, I, J, d, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad int32
	var c, ae, af, ag, ah, j, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, g, k, ax, ay, l, az, aA, aB, aC, aD, aE int64
	var aF, n, aG, aH, aI, aJ, aK, o, p, aL, aM, aN, aO, aP, aQ, q int64
	var aR, aS, aT, aU, aV, e, aW, f, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, r, bf, bg, bh int64
	var bi, bj, bk, s, bl, t, bm, bn, bo float64
	u = m.G0
	b = u - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	Fn10157(m, b+688, b+496, 743256, 5625096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	y = Fn10129(m, b+480, 683032, 8)
	a = m.M
	if y == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	h = z + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	Fn10157(m, b+640, b+464, 721248, 5625168)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	Fn10157(m, b+624, b+448, 721928, 5625240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	Fn10157(m, b+592, b+432, 455464, 5625312)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	Fn9876(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 2752
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	Fn10157(m, b+544, b+352, 3152, 5625384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	k = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	if base.I32_wrap_i64(g) != 0 {
		goto e
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	i = F + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bk = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn10157(m, b+608, b+32, 721296, 5625456)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if H == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9166(m, b+592, b+16, 3152, b, 5625528, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto b
e:
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	d = J + l1
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bl
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	Fn10157(m, b+656, b+336, 721248, 5625600)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn10157(m, b+640, b+320, 721928, 5625672)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	Fn10157(m, b+608, b+304, 455464, 5625744)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn9876(m, b+576, b+288, b+272, b+256, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if P != 33 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	if Q != 0 {
		t = float64(87832)
		goto i
	}
	R = Fn9365(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = base.F64_convert_i32_u(R)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = t
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	Fn9164(m, b+544, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	bm = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bm, float64(0)) != 0 {
		goto k
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto l
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto d
	}
l:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn10113(m, W+6346, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(X)
	if base.I32_wrap_i64(e) != 32 {
		goto m
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn8768(m, b+544, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
n:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+544, b+224, 32, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	bo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bo
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn6961(m, l0, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn10157(m, b+560, b+144, 54560, 6309528)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn9870(m, b+544, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	goto n
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, E, o, F, G, s, H, I, J, K, L int32
	var f, ak, al, am, N, an, ao, ap, aq, t, O, P, g, Q, u, ar int32
	var as, at, R, au, av, aw, ax, v, ay, az, aA int32
	var l, p, S, T, aB, aC, aD, aE, U, h, w, i, aF, x, V, aG int64
	var aH, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, j, aY, z, W, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, q, bd, be, bf, bg, bh, bi, bj, bk, X, d, bl int64
	var bm, bn, bo, bp, bq int64
	var br, bs, Y, A, Z, bt, aa, c, B, k, C, bu, ab, bv, D, n float64
	var bw, bx, ac, by, r, ad, ae, e float64
	af = m.G0
	b = af - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ag-(b+464)) < 131073 {
		goto i
	}
	Fn8678(m, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(p) != 4 {
		goto p
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn9070(m, b+448, 1, b+336, b+320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = br
q:
	Z = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_ge(A, float64(0)) != 0 {
		goto r
	}
	d = p
	e = Z
b:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l6))) = e
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2528
	return
a:
	return
p:
	if p == 1 {
		E = l6
		goto u
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Fn9067(m, b+2512, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = b + 2512
u:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	bs = *(*float64)(unsafe.Add(a, uint32(E)))
	Y = base.F64_add(bs, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = Y
	A = Y
	goto q
r:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	F = o + l1
	bt = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = base.I32_trunc_sat_f64_u(bt)
	s = o + G
	aa = *(*float64)(unsafe.Add(a, uint32(l5)))
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	I = base.I32_wrap_i64(U)
	J = -129
	K = 67
	w = p
	B = A
	C = Z
	h = w
	c = B
	k = C
v:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if H != 72 {
		goto w
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(c)
x:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ak) <= uint32(f) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(al) <= uint32(f) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(o+am+f<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	D = base.F64_reinterpret_i64(i)
	y = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = D
g:
	n = *(*float64)(unsafe.Add(a, uint32(F)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	t = int32(*(*uint8)(unsafe.Add(a, uint32(F)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(t) & 255
	O = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if O != 72 {
		goto z
	}
	if t&255 != 1 {
		goto h
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(n)
A:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(n, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Q = base.I32_trunc_sat_f64_u(bw)
	u = o + Q
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ar) <= uint32(g) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(as) <= uint32(g) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int64)(unsafe.Add(a, uint32(o+at+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	ad = base.F64_reinterpret_i64(j)
C:
	if U != 1 {
		d = h
		e = k
		goto b
	}
	if base.F64_eq(ad, aa) != 0 {
		goto e
	}
	d = h
	e = k
	goto b
D:
	d = X
	e = c
	goto b
w:
	if H&J != K {
		goto E
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	Fn9060(m, b+2512, b+272, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	goto g
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	L = 0
G:
	f = L
	goto x
F:
	L = -1
	goto G
k:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn9878(m, b+432, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	Fn9424(m, b+2512, b+208, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	D = bv
	y = aH
	goto l
y:
	if i&4398046511104 == 0 {
		goto H
	}
	N = b + 2512
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	ab = bu
	x = aF
I:
	if base.I32_wrap_i64(x) != 0 {
		D = ab
		y = x
		goto l
	}
	goto c
H:
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	x = int64(uint64(i)>>43) & 255
	goto I
E:
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn9878(m, b+2512, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	goto g
e:
	X = 1
	ae = base.F64_add(c, float64(-1))
	if base.F64_ge(ae, float64(0)) != 0 {
		w = X
		B = ae
		C = c
		h = w
		c = B
		k = C
		goto v
	}
	goto D
J:
	v = base.I32_wrap_i64(q)
	if v&-129 != 67 {
		goto K
	}
	if I&J == K {
		goto L
	}
K:
	if v != I {
		d = h
		e = k
		goto b
	}
	if v != 4 {
		goto M
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	ay = Fn10146(m, b+80, b+64)
	a = m.M
	if ay == 0 {
		goto e
	}
	d = h
	e = k
	goto b
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = q
	if q != 1 {
		goto J
	}
	ad = r
	goto C
f:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	r = by
	q = bc
	goto o
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	Fn9878(m, b+2512, b+160, b+144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
z:
	if O&-129 != 67 {
		goto h
	}
	if t&255 != 1 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn9060(m, b+2512, b+192, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
m:
	if base.F64_gt(n, float64(0)) != 0 {
		goto N
	}
	P = 0
O:
	g = P
	goto A
N:
	P = -1
	goto O
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn9878(m, b+2512, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(Q)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn9424(m, b+2512, b+96, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
B:
	if j&4398046511104 == 0 {
		goto P
	}
	R = b + 2512
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	ac = bx
	z = aY
Q:
	if base.I32_wrap_i64(z) != 0 {
		r = ac
		q = z
		goto o
	}
	goto d
P:
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	z = int64(uint64(j)>>43) & 255
	goto Q
L:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	az = Fn10130(m, b+48, b+32)
	a = m.M
	if az == 0 {
		d = h
		e = k
		goto b
	}
	goto e
M:
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(aa) {
		goto e
	}
	d = h
	e = k
	goto b
s:
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto t
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, E, d, n, F, p, aq, ar, as, at, au, av, q int32
	var aw, G, ax, ay, az, aA, aB, aC, H, u, I, r, v, aD, J, K int32
	var w, x, y, z, e, f, A, aE, aF, aG, L, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, j, aR, c, N, O, aS, B, aT, P, Q, R int32
	var g, aU, aV, aW, S, aX, aY, aZ, a0, C, k, T, a1, a2, a3, U int32
	var s, a4, V, W, a5, a6, a7, a8, h, X, Y, a9, ba, bb, bc, bd int64
	var be, Z, bf, bg, bh, D, bi, bj, o, aa, bk, bl, bm, i, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, bA, ad, ae int64
	var bB, bC, af, ag, bD, bE, ah, bF, bG, bH, t, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ai int64
	var bQ, bR, bS, aj, ak, bT, l, bU, al, bV, bW, bX, am, bY float64
	_, _ = as, az
	an = m.G0
	b = an - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ao-(b+464)) < 131073 {
		goto k
	}
	Fn8678(m, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V & 4294967295
	if W != 7 {
		q = E
		goto f
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	n = base.I32_trunc_sat_f64_u(bQ)
	F = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = n
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	aq = Fn9094(m, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		q = n
		goto f
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au+p*24)+22)))
	if av == 0 {
		goto o
	}
	q = n
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn8826(m, b+432, b+288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = base.I32_trunc_sat_f64_u(bR)
	ax = *(*int32)(unsafe.Add(a, uint32(d+G)))
	H = E
	u = q
	I = G
	r = 65536
	v = ax
p:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 0 {
		goto q
	}
	J = d + l1
	K = d + u
	w = d + I
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = base.I32_trunc_sat_f64_u(bS)
	y = d + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = H + d + 9
	f = 0
	A = d
r:
	if r != 65536 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aF) <= uint32(f) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+aG)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
u:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aJ {
		goto d
	}
	if W != 7 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == aD {
		goto d
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn9434(m, b+368, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
c:
	U = f + 1
	if v != U {
		e = e + 12
		f = U
		A = A + 8
		goto r
	}
q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2512
	return
a:
	return
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB+p*24)+8))
	H = aC + 8
	u = n
	I = 0
	r = p
	v = ay
	goto p
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	goto h
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aH&4 == 0 {
		goto c
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aI = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aI)
	goto u
t:
	if h&4398046511104 != 0 {
		L = b + 384
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
d:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bT = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if z == 72 {
		goto x
	}
	if z != 7 {
		goto y
	}
	if u != x {
		goto b
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	if aO != base.I32_trunc_sat_f64_u(l) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_wrap_i64(D) != aP {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aQ&1 != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	j = b + 384
	aR = m.G0
	c = aR - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+176)))
	O = N + base.I32_trunc_sat_f64_u(bU)
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if aT != 0 {
		goto z
	}
	P = B + f*20
	al = *(*float64)(unsafe.Add(a, uint32(P)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if o != 58 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn10127(m, c+32, c)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
l:
	m.G0 = c + 48
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = bz
	am = bW
B:
	C = 2
	Fn9120(m, b+384, C)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if T != 0 {
		goto C
	}
	a1 = Fn10115(m, 536248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9394(m, b+384, b+96, 2326056, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9933(m, b+384, b+64, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
w:
	if Z == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aM = Fn10003(m, b+240)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	ad = ac & 4294967295
	if ad != 0 {
		af = ad
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(x)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn9424(m, b+400, b+192, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	af = bC
E:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = af
	am = bX
	goto B
j:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto e
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9878(m, b+384, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
y:
	if z&-129 != 67 {
		goto b
	}
	if D != 1 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9060(m, b+384, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
x:
	if D != 1 {
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(l)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(g) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(g) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	goto e
z:
	Q = f << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	bV = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(j))) = bV
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(j))) = al
	goto l
m:
	if base.F64_gt(l, float64(0)) != 0 {
		goto H
	}
	R = 0
I:
	g = R
	goto F
H:
	R = -1
	goto I
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn9878(m, b+384, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
G:
	if i&4398046511104 != 0 {
		S = b + 384
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
C:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto D
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, c, ad, ae, C, af, ag, e, ah, ai, aj int32
	var ak, al, am int32
	var f, D, E, p, an, ao, q, ap, F, aq, ar, as, at, au, G, av int64
	var r, s, aw, t, ax, k, H, I, J, ay, u, l, K, L, N, az int64
	var v, O, P, Q, aA, w, aB, aC, aD, aE, aF, aG, aH, aI, aJ, x int64
	var aK, n, R, S, T, aL, y, U, V, W, aM, z, X, Y, Z, aN int64
	var A, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var g, a0, a1, a2, a3, h, d, a4, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 4
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = o + base.I32_trunc_sat_f64_u(a0)
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ap)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681588019919060992
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if C != 0 {
		goto p
	}
	af = Fn10115(m, 192368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn9394(m, b+352, b+192, 2178600, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
q:
	e = o + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn10157(m, b+352, b+160, 99704, 2819832)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2819904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	d = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	a4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn10157(m, b+352, b+80, 127048, 2819976)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto J
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ay = Fn9997(m, h)
	a = m.M
	u = ay
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	az = Fn9997(m, d)
	a = m.M
	v = az
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aA = Fn9997(m, g)
	a = m.M
	w = aA
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aL = Fn9997(m, i)
	a = m.M
	y = aL
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aM = Fn9997(m, d)
	a = m.M
	z = aM
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aN = Fn9997(m, j)
	a = m.M
	A = aN
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto K
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, o, f, ag, ah, ai, B, aj, ak, C, D, al, E int32
	var am, an, F, G, ao, H, x, ap, aq, i, ar, as, I, at, au, av int32
	var aw int32
	var g, h, p, q, J, r, ax, ay, az, aA, aB, aC, aD, j, aE, aF int64
	var K, L, s, N, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, O int64
	var P, aQ, aR, aS, aT, aU, aV, aW, aX, Q, aY, aZ, R, S, t, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh int64
	var e, u, v, bi, l, T, y, z, bj, bk, d, U, V, W, X, Y float64
	var Z, n, w, aa, bl, bm, A, ab, ac float64
	_, _ = ag, ah
	ad = m.G0
	b = ad - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ae-(b+496)) < 131073 {
		goto j
	}
	Fn8678(m, b+496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if h != 1 {
		goto p
	}
	u = float64(1)
	p = 2
	if base.F64_eq(e, float64(10)) != 0 {
		d = u
		c = p
		goto a
	}
	if base.F64_eq(e, float64(107)) != 0 {
		d = u
		c = p
		goto a
	}
	if base.F64_eq(e, float64(238)) != 0 {
		d = u
		c = p
		goto a
	}
	if base.F64_ne(e, float64(145)) != 0 {
		goto d
	}
	d = u
	c = p
a:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	if 1 < uint64(c+-1) {
		goto q
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+480))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto e
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	if uint64(c+-1) < 2 {
		w = d
		R = c
		goto k
	}
	if c == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	ar = Fn10003(m, b+224)
	a = m.M
	if ar == 0 {
		goto f
	}
	A = d
	k = c
l:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	if 1 < uint64(k+-1) {
		goto s
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto g
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto t
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2560
	return
b:
	return
d:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ai + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	bi = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	Fn9933(m, b+2544, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = l
	if 1 < uint64(j+-1) {
		goto v
	}
	T = float64(0)
	if base.F64_gt(l, T)|base.F64_lt(l, T) != 1 {
		goto h
	}
	d = l
	c = j
	goto a
p:
	o = base.I32_trunc_sat_f64_u(e)
	v = float64(1)
	q = 2
	f = base.I32_wrap_i64(h)
	ag = base.B2i32(f != 1)
	if f != 1 {
		goto w
	}
	if o == 10 {
		d = v
		c = q
		goto a
	}
w:
	if f != 1 {
		goto x
	}
	if o == 107 {
		d = v
		c = q
		goto a
	}
x:
	ah = base.B2i32(f != 1)
	if f != 1 {
		goto y
	}
	if o == 238 {
		d = v
		c = q
		goto a
	}
y:
	if f != 1 {
		goto d
	}
	if o == 145 {
		d = v
		c = q
		goto a
	}
	goto d
h:
	if h != 1 {
		goto z
	}
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	C = base.F64_eq(e, float64(8))
	if C != 0 {
		goto A
	}
	y = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = y
	if C != 0 {
		goto n
	}
	d = y
	c = K
	goto a
v:
	if j == 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	ak = Fn10003(m, b+304)
	a = m.M
	if ak != 0 {
		d = l
		c = j
		goto a
	}
	goto h
n:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	E = al + l1
	bj = *(*float64)(unsafe.Add(a, uint32(E)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bj
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	N = int64(*(*uint8)(unsafe.Add(a, uint32(E)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn9870(m, b+480, b+288, b+272, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = bk
	c = aJ
	goto a
z:
	if base.I32_wrap_i64(h) == 1 {
		goto C
	}
	d = float64(0)
	c = 2
	goto a
A:
	y = float64(1)
	goto B
C:
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	D = base.I32_trunc_sat_f64_u(e)
	if D == 8 {
		goto D
	}
	z = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	if D != 8 {
		d = z
		c = L
		goto a
	}
	goto n
D:
	z = float64(1)
	goto E
f:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	I = as + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(I)+48)))
	bl = *(*float64)(unsafe.Add(a, uint32(I)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9933(m, b+2544, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	A = bm
	k = a7
	goto l
k:
	aa = float64(0)
	if base.F64_gt(w, aa)|base.F64_lt(w, aa) == 1 {
		A = w
		k = R
		goto l
	}
	goto f
e:
	if h != 1 {
		goto F
	}
	F = base.F64_eq(e, float64(28))
	if F != 0 {
		goto o
	}
	if F != 0 {
		goto G
	}
	W = float64(0)
H:
	n = W
i:
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = n
	w = n
	R = Q
	goto k
q:
	if c == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	an = Fn10003(m, b+240)
	a = m.M
	if an != 0 {
		goto r
	}
	goto e
o:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn10157(m, b+448, b+208, 97168, 3787512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if P != 1 {
		goto I
	}
	i = base.B2i32(O == 1) & base.F64_eq(Y, Z)
c:
	n = base.F64_convert_i32_s(i)
	goto i
F:
	if base.I32_wrap_i64(h) != 1 {
		n = float64(0)
		goto i
	}
	G = base.I32_trunc_sat_f64_u(e)
	if G == 28 {
		goto o
	}
	if G == 28 {
		goto J
	}
	X = float64(0)
K:
	n = X
	goto i
G:
	W = float64(1)
	goto H
J:
	X = float64(1)
	goto K
I:
	H = base.I32_wrap_i64(O)
	x = base.I32_wrap_i64(P)
	if x&-129 != 67 {
		goto L
	}
	if H&-129 == 67 {
		aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
		ap = Fn10130(m, b+160, b+144)
		a = m.M
		i = ap
		goto c
	}
L:
	if x != H {
		i = 0
		goto c
	}
	if x == 4 {
		aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
		aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
		aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
		aq = Fn10146(m, b+192, b+176)
		a = m.M
		i = base.B2i32(aq == 0)
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(Y) == base.I32_trunc_sat_f64_u(Z))
	goto c
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn7837(m, b+464, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto m
s:
	if k == 0 {
		goto g
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	au = Fn10003(m, b+48)
	a = m.M
	if au != 0 {
		goto m
	}
	goto g
t:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto u
}
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, E, d, n, F, p, aq, ar, as, at, au, av, q int32
	var aw, G, ax, ay, az, aA, aB, aC, H, u, I, r, v, aD, J, K int32
	var w, x, y, z, e, f, A, aE, aF, aG, L, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, j, aR, c, N, O, aS, B, aT, P, Q, R int32
	var g, aU, aV, aW, S, aX, aY, aZ, a0, C, k, T, a1, a2, a3, U int32
	var s, a4, V, W, a5, a6, a7, a8, h, X, Y, a9, ba, bb, bc, bd int64
	var be, Z, bf, bg, bh, D, bi, bj, o, aa, bk, bl, bm, i, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ab, ac, bA, ad, ae int64
	var bB, bC, af, ag, bD, bE, ah, bF, bG, bH, t, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, ai int64
	var bQ, bR, bS, aj, ak, bT, l, bU, al, bV, bW, bX, am, bY float64
	_, _ = as, az
	an = m.G0
	b = an - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ao-(b+464)) < 131073 {
		goto k
	}
	Fn8678(m, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V & 4294967295
	if W != 7 {
		q = E
		goto f
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	n = base.I32_trunc_sat_f64_u(bQ)
	F = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = n
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	aq = Fn9094(m, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		q = n
		goto f
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au+p*24)+22)))
	if av == 0 {
		goto o
	}
	q = n
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn8826(m, b+432, b+288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = base.I32_trunc_sat_f64_u(bR)
	ax = *(*int32)(unsafe.Add(a, uint32(d+G)))
	H = E
	u = q
	I = G
	r = 65536
	v = ax
p:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if v == 0 {
		goto q
	}
	J = d + l1
	K = d + u
	w = d + I
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = base.I32_trunc_sat_f64_u(bS)
	y = d + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = H + d + 9
	f = 0
	A = d
r:
	if r != 65536 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aE) <= uint32(f) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aF) <= uint32(f) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+aG)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
u:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aJ {
		goto d
	}
	if W != 7 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK == aD {
		goto d
	}
v:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn9434(m, b+368, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto w
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto d
	}
c:
	U = f + 1
	if v != U {
		e = e + 12
		f = U
		A = A + 8
		goto r
	}
q:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2512
	return
a:
	return
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB+p*24)+8))
	H = aC + 8
	u = n
	I = 0
	r = p
	v = ay
	goto p
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	goto h
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aH&4 == 0 {
		goto c
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aI = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aI)
	goto u
t:
	if h&4398046511104 != 0 {
		L = b + 384
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
d:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bT = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	l = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if z == 72 {
		goto x
	}
	if z != 7 {
		goto y
	}
	if u != x {
		goto b
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+-5)))
	if aO != base.I32_trunc_sat_f64_u(l) {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_wrap_i64(D) != aP {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if aQ&1 != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	j = b + 384
	aR = m.G0
	c = aR - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b+176)))
	O = N + base.I32_trunc_sat_f64_u(bU)
	aS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = N + aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if aT != 0 {
		goto z
	}
	P = B + f*20
	al = *(*float64)(unsafe.Add(a, uint32(P)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if o != 58 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn10127(m, c+32, c)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
l:
	m.G0 = c + 48
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = bz
	am = bW
B:
	C = 2
	Fn9120(m, b+384, C)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = d + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if T != 0 {
		goto C
	}
	a1 = Fn10115(m, 553736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn9394(m, b+384, b+96, 2334192, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9933(m, b+384, b+64, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
w:
	if Z == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aM = Fn10003(m, b+240)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bA
	ad = ac & 4294967295
	if ad != 0 {
		af = ad
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(x)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn9424(m, b+400, b+192, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	af = bC
E:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = af
	am = bX
	goto B
j:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto e
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9878(m, b+384, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
y:
	if z&-129 != 67 {
		goto b
	}
	if D != 1 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9060(m, b+384, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
x:
	if D != 1 {
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(l)
F:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aU) <= uint32(g) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aV) <= uint32(g) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aW+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	goto e
z:
	Q = f << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(B+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	bV = *(*float64)(unsafe.Add(a, uint32(B+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(j))) = bV
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(j))) = al
	goto l
m:
	if base.F64_gt(l, float64(0)) != 0 {
		goto H
	}
	R = 0
I:
	g = R
	goto F
H:
	R = -1
	goto I
n:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn9878(m, b+384, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
G:
	if i&4398046511104 != 0 {
		S = b + 384
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
C:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(T)
	goto D
}
func Fn8767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, ac, b, x, l, n, o, y, ad, z, h, i, g, ae, A, B int32
	var af, ag, C, p, q, j, D, ah, ai, E, aj, F, ak, G, H, d int32
	var e, c, I, al, am, an, ao, ap, aq, J, ar, as, at, au, K, av int32
	var aw, ax, ay, r, s, L, N, O, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, P, Q, t, R, S, aJ, u, aK, aL, aM, aN int32
	var f, T, U, aO, aP, aQ, aR, aS, aT, aU, aV, v, aW, aX, aY, aZ int64
	var a0, w, a1, a2, a3, a4, a5, V, W, X, a6, a7, a8, Y, Z, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var aa int64
	var bq, br, ab float64
	_, _, _, _, _ = ae, ag, ah, aD, aF
	k = 0
	ac = m.G0
	b = ac - 624
	m.G0 = b
	x = -1
	l = k
	n = k
	o = k
	y = k
g:
	if x == 1 {
		d = l
		e = n
		c = o
		I = y
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = o
	ad = 0
	z = 3
	h = Fn10114(m, ad, z)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	g = i + h
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bq
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(z) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	Fn10056(m, h)
	a = m.M
h:
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = br
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	Fn10056(m, h)
	a = m.M
i:
	ae = 0
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = B
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	if A < af {
		F = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = h
	ag = 0
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if C <= p {
		D = p
		goto j
	}
	q = p
k:
	if q != 0 {
		goto l
	}
	j = 8
m:
	if j < C {
		q = j
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = j
	D = j
j:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	E = Fn8674(m, ai, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	if E != 0 {
		goto n
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 624
	return
d:
	goto o
a:
	aI = int32(m.ExcTag)
	bp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aI == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if I != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	al = Fn9956(m, b+296, b+280, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(an)
	ab = base.F64_convert_i32_s(al)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ab
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn9957(m, b+560, b+264)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	ap = Fn9959(m, b+248)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	ar = Fn10113(m, J+2, c)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ar)
	as = Fn10113(m, J+3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(as)
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	Fn8768(m, b+496, b+232, b+216, b+200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aE + -1
	goto d
c:
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	G = ak + F*164 + -164
	H = b + 364
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	d = g
	e = i
	c = h
	I = 0
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	F = aj
	goto c
l:
	j = q << 1
	goto m
t:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	Fn9168(m, b+592, b+344, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	Fn9506(m, b+368, b+312)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if au != 32 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	av = Fn10113(m, K+4, c)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(av)
	aw = Fn10113(m, K+5, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn8768(m, b+480, b+40, b+24, b+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	r = Fn10049(m, ay, 7)
	a = m.M
	s = e + r
	*(*int64)(unsafe.Add(a, uint32(s))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	L = r + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto v
	}
	O = N
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(r)
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	X = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn9183(m, b+448, b+184, b+168, b+152, 344506837)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn9183(m, b+416, b+136, b+120, b+104, 931225541)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn9167(m, b+400, b+88, b+72)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	Fn9506(m, b+384, b+56)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
v:
	O = L
	goto w
p:
	P = int32(bp)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 364
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S == 0 {
		goto f
	}
	if R == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ == R {
		goto x
	}
	u = 0
y:
	if u != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(b)+620))
		aL = *(*int32)(unsafe.Add(a, uint32(b)+616))
		aM = *(*int32)(unsafe.Add(a, uint32(b)+612))
		x = u
		l = aM
		n = aL
		o = aK
		y = Q
		goto g
	}
	Fn66(m, t, Q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	u = S
	goto y
}
func Fn9650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, r, s, j, e, T, U, V, W, X, Y, Z, t int32
	var u, o, l, aa, ab, ac, ad, k, v, ae, n, w, f, x, p, af int32
	var ag, ah, y, ai, aj, ak, al, am, z, g, A, q, an, ao, ap, B int32
	var aq, ar, as, at, au int32
	var d, av, aw, C, D, ax, ay, az, aA, aB, aC, h, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E, F, aT, G int64
	var aU, aV, aW, aX, aY, H, I, i, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, J, K, bf, L, bg, bh, bi, bj int64
	var bk, N, bl, bm, bn int64
	var c, bo, O, P, bp, bq float64
	_, _ = T, U
	Q = m.G0
	b = Q - 2576
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+496)) < 131073 {
		goto h
	}
	Fn8678(m, b+496)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	r = 0
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s+j))) = r
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = base.B2i32(e != 72)
	U = base.B2i32(e&-129 != 67)
	c = float64(0)
n:
	if e != 72 {
		goto o
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bo))))
	P = base.F64_convert_i32_u(V)
p:
	if base.F64_lt(c, P) != 0 {
		goto i
	}
q:
	m.G0 = b + 2576
	return
a:
	return
i:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	Z = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[50]))))
	o = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	if uint32(aa) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = l + u
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	ac = 72
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l)>>4)))) = uint8(ac)
	k = l
s:
	v = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	n = ae + k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	if e != 72 {
		goto t
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(bp)
	p = j + x
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(af) <= uint32(f) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ag) <= uint32(f) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+ah+f<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	if base.I32_wrap_i64(F) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(x)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	Fn9424(m, b+432, b+192, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
d:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn10157(m, b+2560, b+176, 1110632, 6337608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn10112(m, k, 0, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = c
	if e != 72 {
		goto x
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	g = base.I32_trunc_sat_f64_u(c)
y:
	if 2147483646 < uint32(g) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto m
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bq)
	q = j + A
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(an) <= uint32(g) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ao) <= uint32(g) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+ap+g<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	if base.I32_wrap_i64(K) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(A)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	Fn9424(m, b+384, b+48, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
A:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	Fn10112(m, k, 1, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(k)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	Fn9643(m, b+2560, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto n
B:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	X = Fn10149(m, b+320, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto q
	}
	goto i
o:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	Fn9872(m, b+2560, b+336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = O
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = D
	if C != D {
		goto B
	}
	P = O
	goto p
r:
	ad = Fn10019(m, u, 72)
	a = m.M
	k = ad
	goto s
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = E
	goto c
t:
	if e&-129 != 67 {
		goto C
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9060(m, b+2560, b+256, b+240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	goto d
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto D
	}
	w = 0
E:
	f = w
	goto u
D:
	w = -1
	goto E
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn9878(m, b+448, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
v:
	if h&4398046511104 != 0 {
		y = b + 2560
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
C:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	Fn9878(m, b+2560, b+288, b+272)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	goto d
e:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = J
	goto f
x:
	if e&-129 != 67 {
		goto F
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	Fn9060(m, b+2560, b+112, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	goto g
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto G
	}
	z = 0
H:
	g = z
	goto y
G:
	z = -1
	goto H
m:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn9878(m, b+400, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
z:
	if i&4398046511104 != 0 {
		B = b + 2560
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
F:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn9878(m, b+2560, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	goto g
}
func Fn9777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, d int32
	var ak, al, f, am, an, g, ao, ap, aq, ar, as, h, at, au, av, aw int64
	var ax, i, ay, az, aA, aB, aC, j, aD, aE, aF, aG, aH, k, aI, aJ int64
	var aK, aL, aM, l, aN, aO, aP, aQ, aR, n, aS, aT, aU, aV, aW, o int64
	var aX, aY, aZ, a0, a1, p, a2, a3, a4, a5, a6, q, a7, a8, a9, ba int64
	var bb, r, bc, bd, be, bf, bg, s, t, u, v, w, x, y int64
	var z, A, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, B, C, D float64
	var E, F, G, H, c float64
	I = m.G0
	b = I - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+384)) < 131073 {
		goto j
	}
	Fn8678(m, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn9773(m, b+2432, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(f+-1) {
		goto w
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
a:
	c = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2448
	return
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638707616191610880
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao != g {
		goto x
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(bh, float64(128)) != 0 {
		goto k
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4665729213955833856
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = o
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX != o {
		goto z
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bo, float64(8192)) != 0 {
		goto l
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4667981013769519104
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 != q {
		goto A
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bq, float64(12288)) != 0 {
		goto m
	}
g:
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s != 1 {
		goto B
	}
	if base.F64_eq(B, float64(161)) != 0 {
		goto a
	}
n:
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto C
	}
	if base.F64_eq(C, float64(167)) != 0 {
		goto a
	}
o:
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u != 1 {
		goto D
	}
	if base.F64_eq(D, float64(171)) != 0 {
		goto a
	}
p:
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto E
	}
	if base.F64_eq(E, float64(182)) != 0 {
		goto a
	}
q:
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto F
	}
	if base.F64_eq(F, float64(183)) != 0 {
		goto a
	}
r:
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto G
	}
	if base.F64_eq(G, float64(187)) != 0 {
		goto a
	}
s:
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto H
	}
	d = base.F64_eq(H, float64(191))
t:
	c = base.F64_convert_i32_u(d)
	goto e
w:
	if f == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	N = Fn10003(m, b+352)
	a = m.M
	if N != 0 {
		goto a
	}
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4631952216750555136
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at != h {
		goto I
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bi, float64(48)) != 0 {
		goto u
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4634274385308418048
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD != j {
		goto J
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bk, float64(65)) != 0 {
		goto v
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636526185122103296
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN != l {
		goto K
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(bm, float64(97)) == 0 {
		goto a
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638285403726544896
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS != n {
		goto M
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(bn, float64(122))
N:
	c = base.F64_convert_i32_u(e ^ 1)
	goto e
x:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	O = Fn10149(m, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != -1 {
		goto y
	}
	goto k
c:
	c = float64(0)
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4633218854145753088
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay != i {
		goto O
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bj, float64(57)) == 0 {
		goto h
	}
	goto c
I:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Q = Fn10149(m, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if 1 < uint32(Q) {
		goto h
	}
	goto u
O:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	S = Fn10149(m, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S < 1 {
		goto c
	}
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636033603912859648
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI != k {
		goto P
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bl, float64(90)) != 0 {
		goto c
	}
	goto i
J:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	U = Fn10149(m, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 1 < uint32(U) {
		goto i
	}
	goto v
P:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	W = Fn10149(m, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 1 {
		goto c
	}
	goto i
K:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Y = Fn10149(m, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 1 < uint32(Y) {
		goto a
	}
	goto L
M:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aa = Fn10149(m, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = base.B2i32(aa < 1)
	goto N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4665790236851175424
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 != p {
		goto Q
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(bp, float64(8303)) != 0 {
		goto a
	}
	goto f
z:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	ac = Fn10149(m, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 1 < uint32(ac) {
		goto f
	}
	goto l
Q:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	ae = Fn10149(m, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae < 1 {
		goto a
	}
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4668015648385794048
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc != r {
		goto R
	}
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(br, float64(12351)) != 0 {
		goto a
	}
	goto g
A:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	ag = Fn10149(m, b+240, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 1 < uint32(ag) {
		goto g
	}
	goto m
R:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	ai = Fn10149(m, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai < 1 {
		goto a
	}
	goto g
B:
	if base.I32_wrap_i64(s) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(B) == 161 {
		goto a
	}
	goto n
C:
	if base.I32_wrap_i64(t) != 1 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(C) == 167 {
		goto a
	}
	goto o
D:
	if base.I32_wrap_i64(u) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(D) == 171 {
		goto a
	}
	goto p
E:
	if base.I32_wrap_i64(v) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(E) == 182 {
		goto a
	}
	goto q
F:
	if base.I32_wrap_i64(w) != 1 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(F) == 183 {
		goto a
	}
	goto r
G:
	if base.I32_wrap_i64(x) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(G) == 187 {
		goto a
	}
	goto s
H:
	if base.I32_wrap_i64(y) != 1 {
		d = 0
		goto t
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(H) == 191)
	goto t
}
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, e, K, L, k, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, n, am, an int32
	var d, ao, ap, aq, ar, as, o, at, p, au, av, aw, ax, q, ay, az int64
	var aA, aB, aC, r, s, t, aD, aE, aF, aG, aH, aI, aJ, f, aK, aL int64
	var aM, aN, aO, u, v, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, c int64
	var w, aZ, a0, a1, a2, x, a3, a4, a5, a6, a7, y, z, A, a8, a9 int64
	var ba, bb, bc, bd, B, C, be, bf, bg, bh, bi, bj int64
	var g, bk, bl, bm, bn, bo, bp, h, bq, br, i, bs, bt, j, bu, bv float64
	var bw, bx, D, E, by, bz, F, G float64
	H = m.G0
	b = H - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+512)) < 131073 {
		goto e
	}
	Fn8678(m, b+512)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 195 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao != 1 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(g, float64(0)) == 0 {
		goto c
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = L + base.I32_trunc_sat_f64_u(bk)
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(g, base.F64_convert_i32_s(N)) == K {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(g))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(O)
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677832637954392064
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = p
	if o != p {
		goto i
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ge(bl, float64(55296)) != 0 {
		goto f
	}
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
j:
	m.G0 = b + 2576
	return
a:
	return
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	Fn9869(m, b+480, b+384, b+368)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677973238003793920
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ay != q {
		goto k
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_le(bm, float64(56319)) == 0 {
		goto b
	}
l:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(bn, float64(1))
n:
	if e != 72 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(bo))))
	h = base.F64_convert_i32_u(W)
	f = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = h
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aK != 1 {
		goto g
	}
	if f != 1 {
		goto g
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_lt(bq, h) == 0 {
		goto b
	}
q:
	if r != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(br, float64(1))
s:
	if e != 195 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aT != 1 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ge(i, float64(0)) == 0 {
		goto d
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = ac + base.I32_trunc_sat_f64_u(bs)
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(i, base.F64_convert_i32_s(ad)) == ab {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(i))+4)))
	j = base.F64_convert_i32_u(ae)
	c = 1
t:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677973375442747392
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = w
	if c != w {
		goto u
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ge(bu, float64(56320)) == 0 {
		goto b
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4678113975492149248
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = x
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if a3 != x {
		goto w
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_le(bv, float64(57343)) == 0 {
		goto b
	}
x:
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(y) != 4 {
		goto y
	}
	z = 4677832637954392064
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn9070(m, b+2560, 1, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	bw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	E = bw
z:
	if base.I32_wrap_i64(c) != 4 {
		goto A
	}
	B = 4677973375442747392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9070(m, b+2560, 1, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	G = by
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_add(base.F64_mul(E, float64(1024)), G), float64(65536))
	goto j
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Q = Fn10149(m, b+352, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 1 < uint32(Q) {
		goto b
	}
	goto f
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	S = Fn10149(m, b+320, b+304)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto b
	}
	goto l
m:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	Fn9558(m, b+2560, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	goto n
o:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn9872(m, b+2560, b+256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	h = bp
	f = aJ
	goto p
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Y = Fn10149(m, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto b
	}
	goto q
r:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn9558(m, b+2560, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	goto s
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	Fn9869(m, b+2560, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	j = bt
	c = aY
	goto t
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	ag = Fn10149(m, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 1 < uint32(ag) {
		goto b
	}
	goto v
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	ai = Fn10149(m, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		goto b
	}
	goto x
y:
	if y == 1 {
		n = b + 496
		goto C
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn9067(m, b+2560, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = b + 2560
C:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bx = *(*float64)(unsafe.Add(a, uint32(n)))
	D = base.F64_add(bx, float64(-55296))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = D
	E = D
	goto z
A:
	if c == 1 {
		F = j
		goto D
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	Fn9067(m, b+2560, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	F = bz
D:
	G = base.F64_add(F, float64(-56320))
	goto B
}
func Fn10006(m *base.Module, l0 float64) int32 {
	var a int32
	if base.F64_gt(l0, float64(0)) != 0 {
		a = -1
	} else {
		a = 0
	}
	return a
}

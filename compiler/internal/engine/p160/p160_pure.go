package p160

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p159"
	"math"
	"unsafe"
)

func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, d, f, z, c, i, A, B, C int32
	var D, E, F, G, H int32
	var g, I, J, K, L, N, O, j, P, Q, R, S, T, U, V, W int64
	var k, l, n, o, X, h, Y, Z, aa, ab, ac, ad int64
	var p, ae, q, r, e float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(t-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if w != 0 {
		p = float64(87904)
		goto i
	}
	x = Fn9382(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(x)
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
h:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 6 {
		goto j
	}
	if i != 33 {
		goto k
	}
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	Fn8721(m, c+32, c+16)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(ae))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 4)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn10157(m, b+176, b+88, 376, 4181640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = k + -1
	if 3 < uint64(l) {
		goto b
	}
	switch base.I32_wrap_i64(l) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	n = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(n) {
		goto n
	}
	o = n
o:
	h = o
g:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2256
	return
l:
	if j == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
b:
	h = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
m:
	if base.F64_ge(e, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	X = Fn9997(m, e)
	a = m.M
	h = X
	goto g
n:
	o = 9221120237041090560
	goto o
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, bb, bc, j, F, s, K, bd, be, bf, bg int32
	var L, d, p, bh, N, bi, bj, O, k, q, bk, P, bl, bm, G, bn int32
	var Q, bo, bp, R, e, S, T, bq, br, l, U, V, bs, bt, W, f int32
	var X, Y, bu, bv, Z, r, bw, aa, bx, by, ab, ac, bz, bA, ad, g int32
	var ae, af, bB, bC, bD, bE, bF, bG, t, u, ag, bH, bI, bJ, bK, ah int32
	var i, n, bL, ai, bM, bN, H, aj, ak, bO, bP, al, h, am, an, bQ int32
	var bR, bS, bT, bU, bV, v, w, ao, bW, bX, bY, ap, aq, bZ, b0, ar int32
	var o, b1, as, b2, b3, b4, b5, b6, b7, x, y, at, au, b8, b9, ca int32
	var c, cb, cc, cd, ce, cf, cg, ch, ci, av, cj, ck, cl, aw, cm, cn int64
	var co, ax, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, z, cz, cA, cB int64
	var cC, cD, cE, cF, cG, ay, cH, cI, cJ, az, cK, cL, aA, cM, cN, cO int64
	var cP, cQ, A, cR, cS, cT, cU, cV, cW, cX, cY, aB, cZ, c0, c1, aC int64
	var aD, c2, c3, c4, c5, c6, aE, c7, c8, c9, da, db, B, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, aF, do, dp, dq, dr, ds, aG int64
	var dt, du, I, J, dv, dw, dx, dy, dz, dA, aH, dB, dC, dD, aI, aJ int64
	var aK, aL, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, C, dX, dY, dZ, d0, d1, d2, d3, d4, aN int64
	var d5, d6, d7, d8, d9, aO, ea, eb, aP, aQ, ec, ed, ee, ef, eg, eh int64
	var aR, ei, ej, ek, aS, aT, aU, aV, el, em, en, eo, aW, ep, eq, er int64
	var es, et, D, eu, ev, ew, ex, ey, ez, eA, aX, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, aY, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, aZ int64
	var a0, eZ, E, e0, a1, e1, e2, a2, e3, e4, e5, a3, e6, e7, e8, e9 float64
	var fa, fb, fc, a4, fd, fe, ff, fg, fh, fi, a5, fj, fk, fl float64
	a6 = m.G0
	b = a6 - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1904) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(a7-(b+1904)) < 131073 {
		goto c
	}
	Fn8678(m, b+1904)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cc
	Fn10157(m, b+1888, b+1312, 139696, 5253864)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	ba = Fn10129(m, b+1296, 605104, 12)
	a = m.M
	if ba != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	bb = Fn10129(m, b+288, 604472, 18)
	a = m.M
	if bb == 0 {
		goto b
	}
	bc = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	F = j + l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(F)+48)))
	a0 = *(*float64)(unsafe.Add(a, uint32(F)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = base.I64_extend_i32_u(s)
	if s == bc {
		goto f
	}
	K = base.I32_trunc_sat_f64_u(a0)
	if s != 7 {
		goto d
	}
	if K != 0 {
		goto d
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 3952
	return
d:
	aW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aW
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(ap)
	aq = j + ap
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+1616)))
	fj = *(*float64)(unsafe.Add(a, uint32(aq)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ep
	Fn9120(m, b+1792, 2)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = et
	Fn10157(m, b+1760, b+272, 141216, 5254512)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ez
	Fn9876(m, b+1744, b+256, b+240, b+224, b+208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ar = 2
	Fn9120(m, b+1728, ar)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	o = j + base.I32_trunc_sat_f64_u(fk)
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693371692192366592
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = fl
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(eA)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if as != 0 {
		goto g
	}
	b2 = Fn10115(m, 689616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(b2)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	Fn9394(m, b+1600, b+192, 2449032, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
h:
	if s != 72 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+K)+12))
	if b4 == 0 {
		goto j
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eF
	Fn10157(m, b+1632, b+96, 111680, 5254584)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	Fn9870(m, b+1696, b+80, b+64, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
e:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ci
	Fn10157(m, b+1600, b+1280, 368, 5253936)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eZ
	av = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cj
	bf = Fn10129(m, b+1264, 130592, 3)
	a = m.M
	if bf != 0 {
		goto k
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cl
	bg = Fn10129(m, b+1104, 433968, 3)
	a = m.M
	if bg == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = E
	L = 2
	Fn9120(m, b+1840, L)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	p = d + base.I32_trunc_sat_f64_u(e0)
	bh = 50115
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4691199125935357952
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if N != 0 {
		goto m
	}
	bi = Fn10115(m, 689376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bi)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = co
	Fn9394(m, b+1600, b+1088, 2448600, b+1072)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
n:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cL
	aA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aA
	l = d + l1
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(U)
	V = d + U
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(V)+1616)))
	e5 = *(*float64)(unsafe.Add(a, uint32(V)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cM
	Fn9120(m, b+1760, 2)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cQ
	Fn10157(m, b+1728, b+1056, 594416, 5254080)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cW
	Fn9876(m, b+1712, b+1040, b+1024, b+1008, b+992)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	W = 4
	Fn9120(m, b+1696, W)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	f = d + base.I32_trunc_sat_f64_u(a3)
	X = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4682032222616682496
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = e6
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4682411554128265216
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(X)
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = e7
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(cY)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(W)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if Y != 0 {
		goto o
	}
	bu = Fn10115(m, 689408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bu)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c1
	Fn9394(m, b+1600, b+976, 2448672, b+960)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
p:
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = a3
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto q
	}
	Fn10056(m, l1)
	a = m.M
q:
	Z = 2
	Fn9120(m, b+1856, Z)
	a = m.M
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	r = d + base.I32_trunc_sat_f64_u(e8)
	bw = 50115
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4691199125935357952
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if aa != 0 {
		goto r
	}
	bx = Fn10115(m, 689456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(bx)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c4
	Fn9394(m, b+1600, b+944, 2448744, b+928)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
s:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c6
	aE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aE
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ab)
	ac = d + ab
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+1616)))
	e9 = *(*float64)(unsafe.Add(a, uint32(ac)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c7
	Fn9120(m, b+1776, 2)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = db
	Fn10157(m, b+1744, b+912, 594416, 5254152)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dh
	Fn9876(m, b+1600, b+896, b+880, b+864, b+848)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dj
	ad = 4
	Fn9120(m, b+1600, ad)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dl
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	g = d + base.I32_trunc_sat_f64_u(fa)
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4682032222616682496
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fb
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4682411554128265216
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ae)
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fc
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dn)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ad)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if af != 0 {
		goto t
	}
	bB = Fn10115(m, 689488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(bB)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	do = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dq
	Fn9394(m, b+1600, b+832, 2448816, b+816)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = E
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ds
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	a4 = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aG
	if aG != 72 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a4))+12))
	if bD == 0 {
		goto w
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = du
	Fn10157(m, b+1600, b+736, 111680, 5254224)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = I
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dy
	Fn9870(m, b+1808, b+720, b+704, b+688)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
l:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dJ
	Fn10157(m, b+1856, b+624, 368, 5254296)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dL
	ah = 2
	Fn9120(m, b+1824, ah)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	n = i + base.I32_trunc_sat_f64_u(fd)
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = fe
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dM)
	bL = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4658498825491578880
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if ai != 0 {
		goto x
	}
	bM = Fn10115(m, 689536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bM)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dP
	Fn9394(m, b+1600, b+608, 2448888, b+592)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
y:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	H = i + l1
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aj)
	ak = i + aj
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+1616)))
	ff = *(*float64)(unsafe.Add(a, uint32(ak)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dS
	Fn9120(m, b+1744, 2)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	Fn10157(m, b+1712, b+576, 594416, 5254368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d2
	Fn9876(m, b+1696, b+560, b+544, b+528, b+512)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	al = 4
	Fn9120(m, b+1648, al)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	h = i + base.I32_trunc_sat_f64_u(fg)
	am = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4682032222616682496
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fh
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4682411554128265216
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(d3)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(am)
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = fi
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(d4)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if an != 0 {
		goto z
	}
	bQ = Fn10115(m, 689568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bQ)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d7
	Fn9394(m, b+1600, b+496, 2448960, b+480)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(l1)
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d9
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(H)+48)))
	a5 = *(*float64)(unsafe.Add(a, uint32(H)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aO
	if aO != 72 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(a5))+12))
	if bS == 0 {
		goto C
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eb
	Fn10157(m, b+1776, b+400, 111680, 5254440)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ef
	Fn9870(m, b+1808, b+384, b+368, b+352)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(N)
	goto n
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	a1 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = a1
	O = 2
	Fn9120(m, b+1840, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	q = k + base.I32_trunc_sat_f64_u(e1)
	bk = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4683710627116482560
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if P != 0 {
		goto D
	}
	bl = Fn10115(m, 689296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bl)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cr
	Fn9394(m, b+1600, b+1248, 2448456, b+1232)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
E:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = a1
	G = k + l1
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	Q = k + bn
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1616)))
	e2 = *(*float64)(unsafe.Add(a, uint32(Q)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cu
	Fn9120(m, b+1760, 2)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cy
	Fn10157(m, b+1728, b+1216, 594416, 5254008)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = z
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cE
	Fn9876(m, b+1712, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	R = 4
	Fn9120(m, b+1696, R)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	e = k + base.I32_trunc_sat_f64_u(a2)
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4682032222616682496
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = e3
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4682411554128265216
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(S)
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = e4
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cG)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(R)
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if T != 0 {
		goto F
	}
	bq = Fn10115(m, 689328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bq)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	Fn9394(m, b+1600, b+1136, 2448528, b+1120)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
G:
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = a2
	az = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
D:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(P)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(T)
	goto G
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Y)
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aa)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(af)
	goto u
v:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	Fn10157(m, b+1600, b+800, 111680, 6283032)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aK
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dH
	Fn9870(m, b+1824, b+784, b+768, b+752)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
w:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	t = Fn10049(m, bG, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dA
	Fn10109(m, t, ag, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(t)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dD
	Fn9301(m, b+1808, b+656, b+640)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
x:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ai)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(an)
	goto A
B:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	Fn10157(m, b+1600, b+464, 111680, 6283104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	el = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	Fn9870(m, b+1600, b+448, b+432, b+416)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
C:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	v = Fn10049(m, bV, 72)
	a = m.M
	w = i + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eh
	Fn10109(m, v, ao, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(v)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ek
	Fn9301(m, b+1808, b+320, b+304)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(as)
	goto h
i:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	Fn10157(m, b+1616, b+160, 111680, 6283176)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eY
	Fn9870(m, b+1712, b+144, b+128, b+112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
j:
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	x = Fn10049(m, b7, 72)
	a = m.M
	y = j + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	at = 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	Fn10109(m, x, au, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(x)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9301(m, b+1696, b+at, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, bG, e, bH, i, bI, d, c, bJ, L, t, bK, N, bL int32
	var bM, bN, bO, O, j, bP, P, bQ, bR, bS, bT, bU, bV, bW, Q, k int32
	var bX, R, bY, bZ, b0, b1, S, l, b2, T, b3, b4, b5, b6, b7, U int32
	var n, b8, V, b9, ca, cb, cc, W, o, cd, X, ce, cf, cg, ch, Y int32
	var p, ci, Z, cj, ck, cl, aa, ab, cm, ac, ad, cn, ae, af, co, ag int32
	var ah, cp, ai, aj, cq, ak, al, cr, am, an, cs, ao, ap, ct, aq, ar int32
	var cu, as, at, cv, cw, cx, q, u, cy, g, au, cz, cA, cB, cC, cD int32
	var cE, cF, av, v, aw, ax, cG, cH, r, w, cI, h, ay, cJ, cK, cL int32
	var cM, az, cN, cO, cP, cQ, cR, cS int32
	var f, cT, cU, aA, cV, cW, cX, aB, aC, cY, cZ, c0, c1, c2, c3, aD int64
	var c4, c5, c6, aE, aF, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, aG, dj, dk, dl, aH, aI, dm, dn, do, dp, dq, dr, ds, dt, aJ int64
	var du, dv, dw, aK, aL, dx, dy, dz, dA, aM, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, aN, dK, dL, dM, aO, aP, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, aQ, dV, dW, dX, aR, aS, dY, dZ, d0, d1, d2, d3, d4, d5, aT int64
	var d6, d7, d8, aU, aV, d9, ea, eb, ec, aW, x, ed, aX, aY, y, ee int64
	var aZ, a0, z, ef, a1, A, eg, a2, a3, B, eh, a4, a5, C, ei, a6 int64
	var a7, D, ej, a8, a9, E, ek, ba, bb, F, el, bc, bd, G, em, en int64
	var eo, H, ep, eq, er, I, J, es, et, eu, ev, be, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, bf, bg, eG, eH, bh, eI, eJ, eK, eL, bi int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, bj, eV, eW, eX, eY, eZ, e0 int64
	var bk, bl, e1, e2, bm, bn, bo, bp, e3, K, bq, br, e4, e5, bs, bt int64
	var e6, bu, e7, bv, e8, bw, e9, fa, bx, fb, by, fc, bz, fd, fe, ff float64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv float64
	var fw, fx, bA, bB, fy, s, fz, bC, bD, fA float64
	bE = m.G0
	b = bE - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bF-(b+1856)) < 131073 {
		goto d
	}
	Fn8678(m, b+1856)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	e = Fn10114(m, l1, 12)
	a = m.M
	bH = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	bI = Fn10113(m, i+4312, bH)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + d
	bJ = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(bI)
	Fn10056(m, e)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cU
	L = 2
	Fn9120(m, b+1824, L)
	a = m.M
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	t = d + base.I32_trunc_sat_f64_u(e6)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4607182418800017408
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bK)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if N != 0 {
		goto k
	}
	bL = Fn10115(m, 502016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bL)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aA
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cX
	Fn9394(m, b+1696, b+1248, 2305104, b+1232)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
l:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aB
	aC = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aC
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c1
	Fn9304(m, b+1696, b+1216, b+1200, b+1184)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c3
	bO = Fn10113(m, i+4305, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	bu = base.F64_convert_i32_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bu
	O = 2
	Fn9120(m, b+1808, O)
	a = m.M
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	j = d + base.I32_trunc_sat_f64_u(e7)
	bP = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(bP)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bu
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if P != 0 {
		goto m
	}
	bQ = Fn10115(m, 502040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(bQ)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c6
	Fn9394(m, b+1696, b+1168, 2305176, b+1152)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
n:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aE
	aF = 4692159549342220288
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aF
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = da
	Fn9304(m, b+1696, b+1136, b+1120, b+1104)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn10113(m, i+4325, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU == 0 {
		goto o
	}
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = de
	Fn9166(m, b+1840, b+1088, 6328, b+1072, 4379784, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dg
	bW = Fn10113(m, i+4306, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	bv = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bv
	Q = 2
	Fn9120(m, b+1696, Q)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = di
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	k = d + base.I32_trunc_sat_f64_u(e8)
	bX = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bX)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if R != 0 {
		goto p
	}
	bY = Fn10115(m, 502816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bY)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dl
	Fn9394(m, b+1696, b+1056, 2305536, b+1040)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
q:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	aI = 4692381650691031040
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aI
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	do = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dp
	Fn9304(m, b+1696, b+1024, b+1008, b+992)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dr
	b1 = Fn10113(m, i+4307, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	bw = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bw
	S = 2
	Fn9120(m, b+1696, S)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dt
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	l = d + base.I32_trunc_sat_f64_u(e9)
	b2 = 1538
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(b2)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if T != 0 {
		goto r
	}
	b3 = Fn10115(m, 502848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(b3)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aJ
	du = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dw
	Fn9394(m, b+1696, b+976, 2305608, b+960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
s:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aK
	aL = 4692167383362568192
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aL
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dA
	Fn9304(m, b+1696, b+944, b+928, b+912)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aM
	fa = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = fa
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	Fn9166(m, b+1696, b+896, 502880, b+880, 4380000, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dH
	b7 = Fn10113(m, i+4308, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	bx = base.F64_convert_i32_u(b7)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bx
	U = 2
	Fn9120(m, b+1696, U)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dJ
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	n = d + base.I32_trunc_sat_f64_u(fb)
	b8 = 1538
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(b8)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if V != 0 {
		goto t
	}
	b9 = Fn10115(m, 502904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(b9)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dM
	Fn9394(m, b+1696, b+864, 2305680, b+848)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
u:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	aP = 4692359797897428992
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aP
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dQ
	Fn9304(m, b+1696, b+832, b+816, b+800)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dS
	cc = Fn10113(m, i+4309, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	by = base.F64_convert_i32_u(cc)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = by
	W = 2
	Fn9120(m, b+1696, W)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dU
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	o = d + base.I32_trunc_sat_f64_u(fc)
	cd = 1538
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cd)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = by
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if X != 0 {
		goto v
	}
	ce = Fn10115(m, 502936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ce)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dX
	Fn9394(m, b+1696, b+784, 2305752, b+768)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
w:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	aS = 4692164634583498752
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aS
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d1
	Fn9304(m, b+1696, b+752, b+736, b+720)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d3
	ch = Fn10113(m, i+4310, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	bz = base.F64_convert_i32_u(ch)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bz
	Y = 2
	Fn9120(m, b+1696, Y)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d5
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	p = d + base.I32_trunc_sat_f64_u(fd)
	ci = 1538
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(ci)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = bz
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if Z != 0 {
		goto x
	}
	cj = Fn10115(m, 502968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(cj)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d8
	Fn9394(m, b+1696, b+704, 2305824, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
y:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aU
	aV = 4692142919228850176
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aV
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ec
	Fn9304(m, b+1696, b+672, b+656, b+640)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+3200)))
	fe = *(*float64)(unsafe.Add(a, uint32(ab)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aW
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ed
	Fn9881(m, b+1696, b+624, b+608)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = ff
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto z
	}
	Fn10056(m, e)
	a = m.M
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ac)
	ad = d + ac
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+3088)))
	fg = *(*float64)(unsafe.Add(a, uint32(ad)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fg
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ee
	Fn9881(m, b+1776, b+592, b+576)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = fh
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto A
	}
	Fn10056(m, e)
	a = m.M
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ae)
	af = d + ae
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+3216)))
	fi = *(*float64)(unsafe.Add(a, uint32(af)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fi
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ef
	Fn9881(m, b+1760, b+560, b+544)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ag)
	ah = d + ag
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+3136)))
	fj = *(*float64)(unsafe.Add(a, uint32(ah)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eg
	Fn9881(m, b+1696, b+528, b+512)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = fk
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto B
	}
	Fn10056(m, e)
	a = m.M
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ai)
	aj = d + ai
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+3104)))
	fl = *(*float64)(unsafe.Add(a, uint32(aj)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a3
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	Fn9881(m, b+1696, b+496, b+480)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = fm
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto C
	}
	Fn10056(m, e)
	a = m.M
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ak)
	al = d + ak
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+3232)))
	fn = *(*float64)(unsafe.Add(a, uint32(al)+3224))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a5
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	Fn9881(m, b+1696, b+464, b+448)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fo
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto D
	}
	Fn10056(m, e)
	a = m.M
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(am)
	an = d + am
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(an)+3120)))
	fp = *(*float64)(unsafe.Add(a, uint32(an)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a7
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	Fn9881(m, b+1696, b+432, b+416)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = fq
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto E
	}
	Fn10056(m, e)
	a = m.M
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ao)
	ap = d + ao
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+3248)))
	fr = *(*float64)(unsafe.Add(a, uint32(ap)+3240))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a9
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ek
	Fn9881(m, b+1696, b+400, b+384)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = fs
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto F
	}
	Fn10056(m, e)
	a = m.M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aq)
	ar = d + aq
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+3264)))
	ft = *(*float64)(unsafe.Add(a, uint32(ar)+3256))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bb
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	el = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = el
	Fn9881(m, b+1696, b+368, b+352)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = fu
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto G
	}
	Fn10056(m, e)
	a = m.M
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(as)
	at = d + as
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(at)+3280)))
	fv = *(*float64)(unsafe.Add(a, uint32(at)+3272))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fv
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	em = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	Fn9881(m, b+1744, b+336, b+320)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	Fn10157(m, b+1696, b+304, 501808, 4380288)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = H
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ep
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = fw
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto H
	}
	Fn10056(m, e)
	a = m.M
H:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = er
	Fn10157(m, b+1696, b+288, 487272, 4380360)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	q = b + 1312
	u = b + 272
	cy = m.G0
	g = cy - 48
	m.G0 = g
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if au == 6 {
		goto I
	}
	if au != 33 {
		goto J
	}
	es = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = et
	Fn8721(m, g+32, g+16)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = ev
	Fn8779(m, q, g)
	a = m.M
e:
	m.G0 = g + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(be+-1) {
		goto K
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(N)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(P)
	goto n
b:
	Fn10017(m, 42, 243456)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(R)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(T)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(V)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(X)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(Z)
	goto y
I:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = *(*float64)(unsafe.Add(a, uint32(u)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(fx))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cB)>>4) & 1)
	goto e
J:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto e
f:
	Fn9120(m, b+1696, 4)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	Fn10157(m, b+1728, b+240, 376, 4380432)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eF
	Fn9306(m, b+1696, b+224, b+208)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = -536561673864968
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	Fn9895(m, b+1696, b+192, b+176, b+160, 1, b+1304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = fy
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto L
	}
	Fn10056(m, e)
	a = m.M
L:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eJ
	Fn9120(m, b+1696, 2)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eL
	s = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	av = base.I32_trunc_sat_f64_u(s)
	v = d + av
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4634204016564240384
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if ax != 0 {
		goto M
	}
	cG = Fn10115(m, 503000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1288)) = base.F64_convert_i32_u(cG)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	Fn9394(m, b+1696, b+144, 2305896, b+128)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
N:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eQ
	r = b + 1272
	w = b + 112
	cI = m.G0
	h = cI - 48
	m.G0 = h
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ay == 6 {
		goto O
	}
	if ay != 33 {
		goto P
	}
	eR = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eS
	Fn8721(m, h+32, h+16)
	a = m.M
	eT = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = eU
	Fn8779(m, r, h)
	a = m.M
h:
	m.G0 = h + 48
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	if 1 < uint64(bj+-1) {
		goto Q
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1272))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto i
	}
	goto b
K:
	if be == 0 {
		goto g
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ex
	cC = Fn10003(m, b+256)
	a = m.M
	if cC == 0 {
		goto g
	}
	goto f
M:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ax)
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fz = *(*float64)(unsafe.Add(a, uint32(w)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+base.I32_trunc_sat_f64_u(fz))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(cL)>>4) & 1)
	goto h
P:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto h
i:
	az = b + 1696
	Fn9120(m, az, 4)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	Fn10157(m, az, b+80, 376, 4380504)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bl
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn9306(m, b+1696, b+64, b+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto c
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto R
	}
	bo = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bo) {
		goto S
	}
	bp = bo
T:
	K = bp
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e5
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn9895(m, b+1696, b+32, b+16, b, 1, b+1264)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = fA
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto U
	}
	Fn10056(m, e)
	a = m.M
U:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 3904
	return
Q:
	if bj == 0 {
		goto b
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	cM = Fn10003(m, b+96)
	a = m.M
	if cM == 0 {
		goto b
	}
	goto i
c:
	K = bm<<43 | base.I64_extend_i32_u(av) | -2251799813685248
	goto j
R:
	if base.F64_ge(s, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	e3 = Fn9997(m, s)
	a = m.M
	K = e3
	goto j
S:
	bp = 9221120237041090560
	goto T
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, aZ, a0, a1, E, F, g, a2, G, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, H, bi int32
	var bj, bk, bl, I, n, d, bm, bn, J, bo, bp, bq, br, bs, bt, o int32
	var p, K, bu, bv, bw, bx, by, L, N, h, bz, O, bA, bB, bC, bD int32
	var bE, bF, bG, P, Q, i, bH, R, bI, bJ, bK, bL, bM, bN, bO, S int32
	var y, bP, q, r, bQ, T, j, bR, U, bS, bT, bU, V, bV, bW, bX int32
	var bY, bZ, W, s, e, b0, b1, X, b2, b3, b4, b5, b6, b7, t, u int32
	var Y, Z, b8, b9, ca int32
	var c, aa, ab, cb, cc, cd, ce, cf, cg, ch, ci, ac, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, ad, cs, ct, cu, cv, cw, cx, cy, cz, cA, ae int64
	var cB, cC, cD, cE, cF, cG, cH, cI, af, cJ, cK, cL, cM, ag, ah, cN int64
	var cO, ai, cP, cQ, cR, cS, cT, cU, cV, cW, aj, cX, cY, cZ, c0, k int64
	var ak, c1, c2, c3, c4, c5, c6, c7, al, am, an, c8, c9, da, db, v int64
	var z, dc, ao, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var ap, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, aq, dK, dL, dM, dN, dO, dP, dQ, ar, as, dR int64
	var dS, at, dT, dU, dV, dW, dX, dY, dZ, d0, d1, au, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, av, ed, ee, ef, eg, eh, ei, ej, ek int64
	var f, aw, el, em, en, eo, ax, ep, eq, er, es, et, eu, ev, l, ay int64
	var ew, ex, az, ey, ez, eA, eB, eC, aA, aB, aC, eD, eE, eF, eG, eH int64
	var eI, w, x, eJ, eK, eL, aD, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, aE, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var aF, aG, fa, fb, aH, aI, aJ, aK, aL, aM, aN, aO, fc, A, B, fd float64
	var fe, ff, fg, aP, aQ, fh, fi, aR, aS, fj, fk, fl, C, D, fm, fn float64
	var fo float64
	aT = m.G0
	b = aT - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aU-(b+2048)) < 131073 {
		goto g
	}
	Fn8678(m, b+2048)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa
	ab = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ab
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ab
	Fn9900(m, b+2032, b+1360, b+1344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ce
	Fn10157(m, b+2016, b+1328, 107440, 4551720)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	Fn9881(m, b+1744, b+1312, b+1296)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(ac+-1) {
		goto u
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto h
	}
i:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	Fn10157(m, b+2000, b+1200, 214592, 4551936)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cA
	Fn10157(m, b+1984, b+1184, 130528, 4552008)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(ae+-1) {
		goto v
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto j
	}
c:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dQ
	Fn10157(m, b+1712, b+608, 104176, 4552656)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dS
	Fn9881(m, b+1552, b+592, b+576)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(at+-1) {
		goto w
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto k
	}
l:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	Fn10157(m, b+1952, b+480, 106000, 4552872)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ec
	Fn9881(m, b+1520, b+464, b+448)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(av+-1) {
		goto x
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto m
	}
n:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ev
	Fn10157(m, b+1712, b+272, 262976, 4553088)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = l
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ay
	if l == 0 {
		goto y
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	V = base.I32_trunc_sat_f64_u(fl)
	if l != 7 {
		goto o
	}
	if V != 0 {
		goto o
	}
y:
	Fn10017(m, 42, 97192)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 4096
	return
h:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cm
	Fn10157(m, b+2000, b+1264, 214592, 4551792)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = co
	Fn10157(m, b+1984, b+1248, 3152, 4551864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cq
	E = 2
	Fn9120(m, b+1952, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	g = F + base.I32_trunc_sat_f64_u(fa)
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4658498825491578880
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fb
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cr)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	if G != 0 {
		goto z
	}
	a3 = Fn10115(m, 596024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(a3)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ad
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cu
	Fn9394(m, b+1712, b+1232, 2349672, b+1216)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
A:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto b
u:
	if ac == 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ck
	aZ = Fn10003(m, b+1280)
	a = m.M
	if aZ == 0 {
		goto i
	}
	goto h
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	goto A
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cE
	Fn10157(m, b+1968, b+1152, 101728, 4552080)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cI
	Fn9881(m, b+1696, b+1136, b+1120)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(af+-1) {
		goto B
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto c
	}
C:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cM
	Fn10157(m, b+1712, b+1088, 104176, 4552152)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ag
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cO
	Fn9881(m, b+1680, b+1072, b+1056)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(ai+-1) {
		goto D
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto d
	}
e:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dE
	Fn3501(m, b+1792, l1, b+960, b+944)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dG
	L = 2
	Fn9120(m, b+1712, L)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dI
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	h = N + base.I32_trunc_sat_f64_u(ff)
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683706229069971456
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fg
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dJ)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	if O != 0 {
		goto E
	}
	bA = Fn10115(m, 596208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bA)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aq
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dM
	Fn9394(m, b+1712, b+928, 2349816, b+912)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
F:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
	goto b
v:
	if ae == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cC
	a7 = Fn10003(m, b+1168)
	a = m.M
	if a7 == 0 {
		goto c
	}
	goto j
B:
	if af == 0 {
		goto c
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cK
	ba = Fn10003(m, b+1104)
	a = m.M
	if ba == 0 {
		goto c
	}
	goto C
d:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	Fn10157(m, b+1952, b+1024, 105616, 4552224)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cW
	Fn9881(m, b+1664, b+1008, b+992)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(aj+-1) {
		goto G
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto e
	}
p:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c0
	Fn10157(m, b+1712, b+896, 262976, 4552296)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ak
	if k == 0 {
		goto q
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	H = base.I32_trunc_sat_f64_u(fc)
	if k != 7 {
		goto H
	}
	if H == 0 {
		goto q
	}
H:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c2
	Fn10157(m, b+1920, b+880, 97528, 4552368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if c3&4294967167 != 67 {
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c5
J:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4693367294145855488
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4693367843901669376
	Fn10143(m, b+1888, 3, b+1616)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c9
	Fn10157(m, b+1872, b+848, 214592, 4552440)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = db
	Fn10157(m, b+1712, b+832, 128032, 4552512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if v == 0 {
		goto K
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if v != 7 {
		B = A
		z = v
		goto r
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		B = A
		z = v
		goto r
	}
K:
	B = float64(0)
	z = 7
r:
	I = 4
	Fn9120(m, b+1856, I)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	d = n + base.I32_trunc_sat_f64_u(fd)
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = fe
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dc)
	bm = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bm)
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	if J != 0 {
		goto L
	}
	bo = Fn10115(m, 596160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(bo)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = df
	Fn9394(m, b+1712, b+816, 2349744, b+800)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
M:
	if base.I32_wrap_i64(k) != 72 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+H)+12))
	if bq == 0 {
		goto O
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dh
	Fn10157(m, b+1808, b+720, 111680, 4552584)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dn
	Fn9870(m, b+1824, b+704, b+688, b+672)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
D:
	if ai == 0 {
		goto d
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	bd = Fn10003(m, b+1040)
	a = m.M
	if bd != 0 {
		goto e
	}
	goto d
G:
	if aj == 0 {
		goto p
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cY
	bg = Fn10003(m, b+976)
	a = m.M
	if bg != 0 {
		goto e
	}
	goto p
q:
	Fn10017(m, 42, 97192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c7
	Fn9072(m, b+1712, b+864)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
L:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto M
N:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = du
	Fn10157(m, b+1776, b+784, 111680, 6259992)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dA
	Fn9870(m, b+1840, b+768, b+752, b+736)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto s
O:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	o = Fn10049(m, bt, 72)
	a = m.M
	p = n + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	do = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dp
	Fn10109(m, o, K, b+656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(o)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ds
	Fn9301(m, b+1824, b+640, b+624)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto s
E:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto F
k:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	Fn10157(m, b+1952, b+544, 214592, 4552728)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dY
	Fn10157(m, b+1936, b+528, 368, 4552800)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d0
	P = 2
	Fn9120(m, b+1904, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	i = Q + base.I32_trunc_sat_f64_u(fh)
	bH = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4685546261779054592
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fi
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(d1)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	if R != 0 {
		goto P
	}
	bI = Fn10115(m, 596240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bI)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d4
	Fn9394(m, b+1712, b+512, 2349888, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
Q:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto b
w:
	if at == 0 {
		goto l
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	bE = Fn10003(m, b+560)
	a = m.M
	if bE == 0 {
		goto l
	}
	goto k
P:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(R)
	goto Q
m:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eg
	Fn10157(m, b+1936, b+416, 214592, 4552944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ei
	Fn10157(m, b+1920, b+400, 3152, 4553016)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	S = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	q = Fn10049(m, bP, 72)
	a = m.M
	r = y + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ek
	Fn10109(m, q, S, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	el = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = en
	Fn9185(m, b+1904, b+368, b+352, b+336, b+320)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = 2
	Fn9120(m, b+1888, T)
	a = m.M
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	j = y + base.I32_trunc_sat_f64_u(fj)
	bR = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4685546261779054592
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = fk
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eo)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	if U != 0 {
		goto R
	}
	bS = Fn10115(m, 596272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(bS)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = er
	Fn9394(m, b+1712, b+304, 2349960, b+288)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
S:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
x:
	if av == 0 {
		goto n
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ee
	bM = Fn10003(m, b+432)
	a = m.M
	if bM == 0 {
		goto n
	}
	goto m
R:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(U)
	goto S
o:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ex
	Fn10157(m, b+1712, b+256, 97528, 4553160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = az
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ey
	if az&4294967167 != 67 {
		goto T
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eA
U:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 4693367294145855488
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4693367843901669376
	Fn10143(m, b+1712, 3, b+1408)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	Fn10157(m, b+1936, b+224, 214592, 4553232)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eI
	Fn10157(m, b+1920, b+208, 128032, 4553304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if w == 0 {
		goto V
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if w != 7 {
		D = C
		x = w
		goto t
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		D = C
		x = w
		goto t
	}
V:
	D = float64(0)
	x = 7
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = x
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eJ
	W = 4
	Fn9120(m, b+1872, W)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	e = s + base.I32_trunc_sat_f64_u(fm)
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fn
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693368118779576320
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(eK)
	b0 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(b0)
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fo
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(eL)
	b1 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if X != 0 {
		goto W
	}
	b2 = Fn10115(m, 596304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(b2)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	Fn9394(m, b+1712, b+192, 2350032, b+176)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
X:
	if base.I32_wrap_i64(l) != 72 {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s+V)+12))
	if b4 == 0 {
		goto Z
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eQ
	Fn10157(m, b+1856, b+96, 111680, 4553376)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eW
	Fn9870(m, b+1712, b+80, b+64, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
T:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eC
	Fn9072(m, b+1712, b+240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto U
W:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(X)
	goto X
Y:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	Fn10157(m, b+1776, b+160, 111680, 6260064)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e9
	Fn9870(m, b+1712, b+144, b+128, b+112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto f
Z:
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	t = Fn10049(m, b7, 72)
	a = m.M
	u = s + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eY
	Fn10109(m, t, Z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(t)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b))) = e1
	Fn9301(m, b+1712, b+Y, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bm, a, bn, bo, bp, bq, br, bs, F, e, q, Y, G, d, Z, bt int32
	var bu, aa, bv, H, bw, bx, by, ab, bz, bA, bB, bC, h, t, bD, ac int32
	var bE, bF, ad, I, bG, bH, bI, ae, bJ, bK, bL, J, bM, bN, bO, af int32
	var K, f, ag, bP, bQ, ah, bR, L, bS, bT, bU, ai, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, u int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var c, cE, cF, cG, cH, aj, ak, cI, cJ, cK, cL, v, i, cM, cN, cO int64
	var cP, j, al, am, cQ, cR, cS, cT, cU, cV, cW, an, ao, ap, cX, aq int64
	var cY, cZ, N, ar, as, c0, c1, at, au, O, av, c2, c3, c4, c5, c6 int64
	var z, k, aw, ax, ay, c7, c8, az, aA, c9, da, db, aB, P, dc, aC int64
	var dd, de, aD, Q, R, df, dg, dh, di, aE, aF, aG, dj, dk, dl, dm int64
	var l, n, dn, do, dp, dq, o, aH, aI, dr, ds, dt, du, dv, aJ, dw int64
	var dx, dy, dz, S, dA, r, aK, aL, aM, dB, T, dC, dD, dE, dF, dG int64
	var dH, aN, aO, dI, dJ, A, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, aP, dW, dX, dY, U, V, dZ, d0, d1, d2, B, d3, d4, d5 int64
	var d6, d7, aQ, aR, d8, aS, d9, aT, C, aU, ea, eb, s, aV, aW, aX int64
	var ec, W, ed, ee, ef, eg, eh, ei, ej, ek, el, em, D, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, aY, ez, eA, eB, eC, eD, eE int64
	var eF, E, eG, eH, eI, eJ, eK, eL, eM, aZ, a0, a1, a2, eN, eO, a3 int64
	var a4, eP, eQ, eR, eS, a5, a6, a7, a8, eT, eU, g, a9, eV, eW, eX int64
	var eY int64
	var eZ, ba, w, e0, bb, bc, e1, e2, e3, e4, e5, e6, X, bd, p, e7 float64
	var be, bf, e8, bg, bh, x, e9, fa, bi, fb, y, bj, bk, fc, fd, bl float64
	bm = m.G0
	a = bm - 3872
	m.G0 = a
	if 33030144 <= uint32(a+1824) {
		goto v
	}
	bn = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(bn-(a+1824)) < 131073 {
		goto v
	}
	Fn8678(m, a+1824)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	cE = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cF
	Fn10157(m, a+1808, a+1200, 127048, 5087616)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cH
	Fn10157(m, a+1792, a+1184, 622128, 5087688)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aj
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	ak = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1800)))
	if ak == 72 {
		goto C
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cJ
	Fn9115(m, a+1776, a+1168)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cL
	Fn10116(m, a+1152)
	b = m.M
C:
	bs = 0
	F = *(*int32)(unsafe.Add(b, _consts[14]))
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	q = e + l2
	Y = base.I32_trunc_sat_f64_u(eZ)
	G = e + Y
	ba = base.F64_convert_i32_u(l2)
	v = 0
	w = float64(0)
	d = bs
b:
	if ak != 72 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(b, uint32(G)))
	if Z <= d {
		goto d
	}
	if uint32(Z) <= uint32(d) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bt) <= uint32(d) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, uint32(G)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+bu+d<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = i
f:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ap
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cX
	if base.I32_wrap_i64(ap) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(Y)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aq
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cY
	Fn9424(m, a+1744, a+1088, d)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
F:
	h = d + 1
g:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cZ
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = N
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ar
	t = base.I32_wrap_i64(ar)
	if uint32(t+-80) < 12 {
		aw = N
		goto w
	}
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	as = 0
	if t == 72 {
		z = as
		goto h
	}
	if t == 195 {
		z = as
		goto h
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c1
	Fn9115(m, a+1520, a+1072)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = at
	Fn10116(m, a+1056)
	b = m.M
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	ac = base.I32_trunc_sat_f64_u(e3)
	O = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	av = O & 4294967295
	if av != 0 {
		goto G
	}
	if ac == 0 {
		z = O
		goto h
	}
G:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c3
	Fn8912(m, a+1520, a+1024)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c5
	Fn9207(m, a+1520, a+1008)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	X = e4
	J = base.B2i32(av == 0) | base.B2i32(ac != 0)
	Q = c6
	R = O
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = X
	if R != 0 {
		goto H
	}
	if J == 0 {
		goto I
	}
H:
	Fn10117(m)
	b = m.M
	df = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dg
	Fn9116(m, a+1520, a+928)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
I:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = di
	Fn10157(m, a+1520, a+912, 622176, 5087760)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aF
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = bd
	aG = aF & 4294967295
	if aG == 72 {
		goto J
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dk
	Fn9115(m, a+1696, a+896)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dm
	Fn10116(m, a+880)
	b = m.M
J:
	af = base.I32_trunc_sat_f64_u(bd)
	K = e + af
	f = 0
	l = v
	p = w
y:
	if aG != 72 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(b, uint32(K)))
	if ag <= f {
		goto i
	}
	if uint32(ag) <= uint32(f) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(bP) <= uint32(f) {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(K)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+bQ+f<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = n
k:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aR
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d8
	if base.I32_wrap_i64(aR) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(af)
	aS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aS
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d9
	Fn9424(m, a+1648, a+512, f)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
M:
	u = f + 1
l:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aT
	C = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = C
	y = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	aU = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if 1 < uint64(aU+-1) {
		goto N
	}
	bj = *(*float64)(unsafe.Add(b, uint32(l6)))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto m
	}
n:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eM
	Fn10157(m, a+1520, a+208, 3152, 5087904)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aZ
	Fn10157(m, a+1520, a+192, 139696, 5087976)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a1
	cv = Fn10129(m, a+176, 98512, 12)
	b = m.M
	if cv != 0 {
		goto O
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eO
	Fn10157(m, a+1520, a+160, 3152, 5088048)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a3
	Fn10157(m, a+1600, a+144, 139696, 5088120)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eQ
	cy = Fn10129(m, a+128, 98552, 18)
	b = m.M
	if cy == 0 {
		f = u
		goto y
	}
O:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eS
	Fn10157(m, a+1520, a+112, 3152, 5088192)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a5
	Fn10157(m, a+1520, a+96, 597000, 5088264)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	Fn10157(m, a+1520, a+80, 596928, 5088336)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eU
	if l == 6 {
		bl = p
		goto P
	}
	cC = Fn10113(m, F+8149, l2)
	b = m.M
	bl = base.F64_convert_i32_u(cC)
P:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g
	a9 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a9
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eY
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a9
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	Fn4521(m, a+1520, a+64, l2, a+48, a+32, a+16, a)
	b = m.M
	cD = m.ExcPending
	if cD == 0 {
		f = u
		l = 6
		p = bl
		goto y
	}
a:
	return
e:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ao
	goto f
d:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if cS != 0 {
		goto Q
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.I32_trunc_sat_f64_u(e1) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	b = m.M
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cU
	Fn9116(m, a+1520, a+1104)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
R:
	bB = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bB == 0 {
		goto S
	}
	cV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cW
T:
	m.G0 = a + 3872
	return
D:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cN
	Fn9207(m, a+1520, a+1136)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cP
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	H = e + base.I32_trunc_sat_f64_u(e0)
	bw = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(bw) < 3 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(bx) <= 2 {
		goto o
	}
	by = *(*int32)(unsafe.Add(b, uint32(H)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+by)+16))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = j
p:
	am = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(am+-1) {
		goto V
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		h = d
		goto g
	}
	goto d
E:
	if i&4398046511104 != 0 {
		aa = a + 1520
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
o:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = al
	goto p
U:
	if j&4398046511104 != 0 {
		ab = a + 1488
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
V:
	if am == 0 {
		h = d
		goto g
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cR
	bz = Fn10003(m, a+1120)
	b = m.M
	if bz == 0 {
		h = d
		goto g
	}
	goto d
S:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	goto T
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = P
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dc
	if base.I32_wrap_i64(P) != 0 {
		aD = P
		goto W
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(ad)
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aC
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dd
	Fn9424(m, a+1712, a+1040, 1)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	aD = de
W:
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	X = e6
	J = 0
	Q = aD
	R = z
	goto x
q:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aB
	goto c
w:
	if t&-129 != 67 {
		goto X
	}
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ay
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ay
	Fn9060(m, a+1520, a+960, a+944)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
Y:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	X = e5
	J = 0
	Q = db
	R = aw
	goto x
h:
	if t != 72 {
		aw = z
		goto w
	}
	ad = base.I32_trunc_sat_f64_u(e2)
	I = e + ad
	bG = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(bG) < 2 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(bH) <= 1 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(b, uint32(I)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bI)+8))
	if k == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+1520)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		ae = a + 1520
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
X:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = az
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aA
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aA
	Fn9878(m, a+1520, a+992, a+976)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto Y
j:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aQ
	goto k
i:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = l
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if dt != 0 {
		goto Z
	}
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	if base.I32_trunc_sat_f64_u(e8) == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	b = m.M
	du = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dv
	Fn9116(m, a+1520, a+832)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
aa:
	aJ = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if 1 < uint64(aJ+-1) {
		goto ab
	}
	bg = *(*float64)(unsafe.Add(b, uint32(l6)))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		v = l
		w = p
		d = h
		goto b
	}
z:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dz
	Fn10157(m, a+1520, a+800, 622144, 5088408)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = S
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dA
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = r
	bZ = *(*int32)(unsafe.Add(b, uint32(q)))
	x = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	aK = S + -1
	if 3 < uint64(aK) {
		goto r
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ac
	}
	aL = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(aL) {
		goto ad
	}
	aM = aL
ae:
	T = aM
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = T
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dH
	Fn9927(m, a+1520, 2, F+7374, a+784, bZ, a+768, a+752, 1, a+1232)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aN
	Fn9115(m, a+1680, a+736)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dJ
	Fn10116(m, a+720)
	b = m.M
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = A
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dL
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	b2 = Fn9956(m, a+704, a+688, 0)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		bi = e9
		goto af
	}
ag:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dN
	Fn9957(m, a+1520, a+672)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dR
	b5 = Fn9958(m, a+656)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto ah
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dT
	Fn9477(m, a+1520, a+640)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dV
ah:
	aP = int64(*(*uint8)(unsafe.Add(b, uint32(q)+64)))
	fa = *(*float64)(unsafe.Add(b, uint32(q)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = fa
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aP
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dY
	Fn10157(m, a+1520, a+624, 673000, 5088480)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = U
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d2
	Fn9870(m, a+1520, a+608, a+592, a+576)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = B
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d4
	ca = Fn9956(m, a+560, a+544, 0)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 37
	bi = ba
af:
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = bi
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if d5 != 0 {
		goto ai
	}
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	if base.I32_trunc_sat_f64_u(fb) == 0 {
		v = l
		w = p
		d = h
		goto b
	}
ai:
	Fn10117(m)
	b = m.M
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d7
	Fn9116(m, a+1520, a+528)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	v = l
	w = p
	d = h
	goto b
K:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = do
	Fn9207(m, a+1520, a+864)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dq
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	L = e + base.I32_trunc_sat_f64_u(e7)
	bS = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(bS) < 3 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(bT) <= 2 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(b, uint32(L)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+bU)+16))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = o
t:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if 1 < uint64(aI+-1) {
		goto ak
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		u = f
		goto l
	}
	goto i
L:
	if n&4398046511104 != 0 {
		ah = a + 1520
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto k
s:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aH
	goto t
aj:
	if o&4398046511104 != 0 {
		ai = a + 1408
		*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
ak:
	if aI == 0 {
		u = f
		goto l
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ds
	bV = Fn10003(m, a+848)
	b = m.M
	if bV == 0 {
		u = f
		goto l
	}
	goto i
ab:
	if aJ == 0 {
		goto z
	}
	dw = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dx
	bX = Fn10003(m, a+816)
	b = m.M
	if bX != 0 {
		v = l
		w = p
		d = h
		goto b
	}
	goto z
r:
	T = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto A
ac:
	if base.F64_ge(x, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto r
	}
al:
	dB = Fn9997(m, x)
	b = m.M
	T = dB
	goto A
ad:
	aM = 9221120237041090560
	goto ae
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = ba
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = s
	cf = *(*int32)(unsafe.Add(b, uint32(q)))
	aV = C + -1
	if 3 < uint64(aV) {
		goto u
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto am
	}
	aW = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(aW) {
		goto an
	}
	aX = aW
ao:
	W = aX
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = W
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ei
	Fn9927(m, a+1632, 2, F+7351, a+480, cf, a+464, a+448, 1, a+1352)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ek
	Fn9115(m, a+1616, a+432)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = em
	Fn10116(m, a+416)
	b = m.M
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = D
	en = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eo
	ci = Fn9956(m, a+400, a+384, 0)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto ap
	}
aq:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eq
	Fn9957(m, a+1584, a+368)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = es
	cl = Fn9958(m, a+352)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto ar
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eu
	Fn9477(m, a+1520, a+336)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ew
ar:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ey
	fc = *(*float64)(unsafe.Add(b, uint32(q)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fc
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(q)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aY
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ez
	Fn10157(m, a+1552, a+320, 673000, 5087832)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eF
	Fn9870(m, a+1520, a+304, a+288, a+272)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eH
	cq = Fn9956(m, a+256, a+240, 0)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto aq
	}
ap:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if eI != 0 {
		goto as
	}
	fd = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(fd) == 0 {
		goto n
	}
as:
	Fn10117(m)
	b = m.M
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eK
	Fn9116(m, a+1520, a+224)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto n
N:
	if aU == 0 {
		goto m
	}
	ea = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eb
	ce = Fn10003(m, a+496)
	b = m.M
	if ce != 0 {
		goto n
	}
	goto m
u:
	W = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto B
am:
	if base.F64_ge(y, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto u
	}
at:
	ec = Fn9997(m, y)
	b = m.M
	W = ec
	goto B
an:
	aX = 9221120237041090560
	goto ao
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bM, b, bN, bO, e, j, c, bP, R, p, v, bQ, f, S, bR, bS int32
	var bT, bU, bV, bW, bX, bY, T, q, w, bZ, g, U, b0, b1, b2, b3 int32
	var V, b4, b5, b6, b7, b8, W, X, C, b9, Y, x, Z, aa, ab, ac int32
	var D, ca, ad, y, ae, af, ag, E, cb, ah, cc, cd, ce, cf, cg, ch int32
	var ai, aj, ci, cj, ck, cl, cm, cn, co, ak, al, k, am, F, cp, cq int32
	var cr, an, cs, ct, cu, cv, ao, cw, cx, cy, ap, cz, cA, aq, cB, cC int32
	var cD, cE, cF, cG, ar, cH, cI, cJ, cK, cL, cM, as, cN, cO, cP, cQ int32
	var cR, cS, cT, cU int32
	var d, n, at, cV, cW, cX, cY, cZ, au, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, av, aw, ax, ay, c8, G, az, aA, aB, c9, H, aC, aD, da, db int64
	var aE, dc, dd, de, df, dg, aF, dh, di, dj, dk, dl, dm, aG, aH, dn int64
	var do, aI, aJ, aK, aL, dp, I, aM, aN, aO, dq, J, aP, aQ, dr, ds int64
	var dt, du, dv, dw, aR, z, dx, dy, dz, dA, dB, dC, dD, aS, dE, dF int64
	var aT, aU, dG, dH, aV, o, aW, aX, aY, aZ, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, a0, dQ, dR, dS, dT, dU, dV, dW, a1, dX, l, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, a2, a3, ee int64
	var a4, ef, eg, eh, a5, K, a6, ei, ej, ek, a7, el, a8, em, en, eo int64
	var ep, a9, eq, L, er, es, et, eu, ev, ba, bb, ew, ex, bc, ey, N int64
	var ez, eA, eB, bd, eC, O, eD, eE, eF, eG, eH, eI, eJ, be, eK, A int64
	var eL, eM, eN, eO, eP, eQ, bf, eR, eS, bg, bh, eT, eU, bi, eV, P int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, bj, e4, B, e5, e6, e7, e8, e9 int64
	var fa, bk, fb, fc, bl, bm, fd, fe, bn, bo, ff, fg int64
	var h, fh, fi, bp, bq, r, fj, fk, br, bs, s, bt, bu, fl, bv, bw float64
	var bx, by, fm, bz, bA, bB, bC, bD, t, Q, u, fn, bE, bF, i, fo float64
	var fp, fq, fr, fs, ft, fu, fv, fw, bG, bH, fx, fy, fz, bI, bJ, fA float64
	var fB, fC, fD, bK, bL float64
	bM = m.G0
	b = bM - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1760) {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bN-(b+1760)) < 131073 {
		goto p
	}
	Fn8678(m, b+1760)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 5)
	a = m.M
	c = e + j
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = h
	n = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto K
	}
	Fn10056(m, j)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	R = e + bP
	at = int64(*(*uint8)(unsafe.Add(a, uint32(R)+64)))
	fh = *(*float64)(unsafe.Add(a, uint32(R)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cV
	p = b + 1584
	v = b + 1248
	bQ = m.G0
	f = bQ - 48
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if S == 6 {
		goto L
	}
	if S != 33 {
		goto M
	}
	cW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	Fn8721(m, f+32, f+16)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	Fn8779(m, p, f)
	a = m.M
q:
	m.G0 = f + 48
	au = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(au+-1) {
		goto N
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto r
	}
s:
	Fn10017(m, 42, 243456)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
L:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	fi = *(*float64)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+base.I32_trunc_sat_f64_u(fi))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(bT)>>4) & 1)
	goto q
M:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto q
r:
	Fn9120(m, b+1728, 8)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c3
	Fn10157(m, b+1712, b+1216, 376, 4237800)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c7
	Fn9306(m, b+3808, b+1200, b+1184)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l4)))
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto h
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	ax = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ax) {
		goto P
	}
	ay = ax
Q:
	G = ay
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = G
	az = n + -1
	if 3 < uint64(az) {
		goto i
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	aA = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aA) {
		goto S
	}
	aB = aA
T:
	H = aB
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = H
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	da = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aD
	Fn9895(m, l4, b+1168, b+1152, b+1136, 2, b+1568)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	T = e + bY
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(T)+368)))
	fj = *(*float64)(unsafe.Add(a, uint32(T)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dc
	q = b + 1552
	w = b + 1120
	bZ = m.G0
	g = bZ - 48
	m.G0 = g
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if U == 6 {
		goto U
	}
	if U != 33 {
		goto V
	}
	dd = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = de
	Fn8721(m, g+32, g+16)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = dg
	Fn8779(m, q, g)
	a = m.M
v:
	m.G0 = g + 48
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(aF+-1) {
		goto W
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if au == 0 {
		goto s
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c1
	bU = Fn10003(m, b+1232)
	a = m.M
	if bU == 0 {
		goto s
	}
	goto r
h:
	G = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto t
O:
	if base.F64_ge(r, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto h
	}
X:
	c8 = Fn9997(m, r)
	a = m.M
	G = c8
	goto t
P:
	ay = 9221120237041090560
	goto Q
i:
	H = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
R:
	if base.F64_ge(h, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
Y:
	c9 = Fn9997(m, h)
	a = m.M
	H = c9
	goto u
S:
	aB = 9221120237041090560
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(w)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(fk))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(b2)>>4) & 1)
	goto v
V:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto v
w:
	V = b + 3808
	Fn9120(m, V, 8)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dm
	Fn10157(m, V, b+1088, 376, 4237872)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aH
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aG
	Fn9306(m, b+3808, b+1072, b+1056)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l5)))
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto j
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	aK = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aK) {
		goto aa
	}
	aL = aK
ab:
	I = aL
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = I
	aM = n + -1
	if 3 < uint64(aM) {
		goto k
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ac
	}
	aN = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aN) {
		goto ad
	}
	aO = aN
ae:
	J = aO
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = J
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	Fn9895(m, l5, b+1040, b+1024, b+1008, 2, b+1536)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = du
	b7 = Fn10129(m, b+992, 127432, 1)
	a = m.M
	if b7 != 0 {
		goto af
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dw
	b8 = Fn10129(m, b+976, 127440, 1)
	a = m.M
	if b8 == 0 {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = e + W
	C = int32(*(*uint8)(unsafe.Add(a, uint32(X)+288)))
	bt = *(*float64)(unsafe.Add(a, uint32(X)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bt
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = base.I64_extend_i32_u(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(C)
	if uint32(C) < 3 {
		Y = W
		goto ah
	}
	Fn10056(m, j)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b9
ah:
	x = e + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+272)))
	bu = *(*float64)(unsafe.Add(a, uint32(x)+264))
	fl = *(*float64)(unsafe.Add(a, uint32(x)+248))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+256)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = fl
	bv = float64(127440)
	bw = float64(127456)
	if 2 < uint32(aa) {
		ag = Z
		bB = bw
		bC = bu
		bD = bv
		goto A
	}
	E = Z
	t = bw
	Q = bu
	u = bv
B:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = e + cb
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+384)))
	fn = *(*float64)(unsafe.Add(a, uint32(ah)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = fn
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = z
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dD
	Fn9933(m, b+1440, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(aS+-1) {
		goto ai
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto C
	}
D:
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	ai = base.I32_trunc_sat_f64_u(t)
	aj = base.I32_trunc_sat_f64_u(u)
	i = float64(0)
aj:
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	Fn10157(m, b+1744, b+832, 3128, 4237944)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if cj != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 1
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	ck = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fo))))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(ck)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = i
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = a0
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if dQ != a0 {
		goto am
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_lt(i, fp) != 0 {
		goto E
	}
an:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS == 0 {
		goto ao
	}
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bn
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fg
	Fn10004(m, l0, b+768, b+752)
	a = m.M
b:
	m.G0 = b + 3824
	return
W:
	if aF == 0 {
		goto x
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = di
	b3 = Fn10003(m, b+1104)
	a = m.M
	if b3 == 0 {
		goto x
	}
	goto w
j:
	I = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto y
Z:
	if base.F64_ge(s, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto j
	}
ap:
	dp = Fn9997(m, s)
	a = m.M
	I = dp
	goto y
aa:
	aL = 9221120237041090560
	goto ab
k:
	J = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
ac:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
aq:
	dq = Fn9997(m, h)
	a = m.M
	J = dq
	goto z
ad:
	aO = 9221120237041090560
	goto ae
ag:
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	aX = 4691808942571913216
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o
	aZ = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn9125(m, b+1520, b+64, b+48, b+32, b+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	Fn10015(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10056(m, j)
	a = m.M
	E = ag
	t = bB
	Q = bC
	u = bD
	goto B
af:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = e + ab
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+256)))
	bx = *(*float64)(unsafe.Add(a, uint32(ac)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bx
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = base.I64_extend_i32_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
	if uint32(D) < 3 {
		ad = ab
		goto ar
	}
	Fn10056(m, j)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ca
ar:
	y = e + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+304)))
	by = *(*float64)(unsafe.Add(a, uint32(y)+296))
	fm = *(*float64)(unsafe.Add(a, uint32(y)+280))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y)+288)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = fm
	bz = float64(127432)
	bA = float64(127448)
	if uint32(af) <= 2 {
		E = ae
		t = bA
		Q = by
		u = bz
		goto B
	}
	ag = ae
	bB = bA
	bC = by
	bD = bz
	goto A
C:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce == 0 {
		goto as
	}
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dH
	Fn10004(m, l0, b+864, b+848)
	a = m.M
	goto b
ai:
	if aS == 0 {
		goto D
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dF
	cd = Fn10003(m, b+880)
	a = m.M
	if cd == 0 {
		goto D
	}
	goto C
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ak:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dN
	Fn9872(m, b+3808, b+816)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dP
	goto al
E:
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dW
	Fn10157(m, b+3808, b+736, 3128, 4238016)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a1
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = i
	ak = base.I32_wrap_i64(a1)
	if ak != 72 {
		goto at
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto F
	}
	k = base.I32_trunc_sat_f64_u(i)
au:
	if 2147483646 < uint32(k) {
		goto G
	}
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto G
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	am = base.I32_trunc_sat_f64_u(fq)
	F = e + am
	cp = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cp) <= uint32(k) {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cq) <= uint32(k) {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+cr+k<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = l
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a3
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ee
	if base.I32_wrap_i64(a3) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(am)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ef
	Fn9424(m, b+1664, b+624, k)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
aw:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eh
n:
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	ao = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	Fn10056(m, j)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	Fn10056(m, j)
	a = m.M
	if a5 == K {
		goto H
	}
	if a5 != 7 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(fr) == 0 {
		goto H
	}
ax:
	cw = Fn10113(m, ch+3856, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(cw)
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ek
	Fn9892(m, b+3808, b+608, b+592)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	el = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = el
	Fn10157(m, b+1696, b+576, 131160, 4238520)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = u
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if a8 == 1 {
		goto e
	}
	ap = base.I32_wrap_i64(a8)
	if ap&-129 == 67 {
		goto ay
	}
	if ap != 195 {
		goto e
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(ft) != aj {
		goto e
	}
o:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cC == 0 {
		goto az
	}
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
	Fn10004(m, l0, b+480, b+464)
	a = m.M
	goto b
am:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dU
	cm = Fn10149(m, b+800, b+784)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto an
	}
	goto E
l:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = a2
	goto m
at:
	if ak&-129 != 67 {
		goto aA
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d5
	Fn9060(m, b+3808, b+688, b+672)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d7
	goto n
F:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aB
	}
	al = 0
aC:
	k = al
	goto au
aB:
	al = -1
	goto aC
G:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d1
	Fn9878(m, b+1680, b+656, b+640)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto n
av:
	if l&4398046511104 != 0 {
		an = b + 3808
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aA:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eb
	Fn9878(m, b+3808, b+720, b+704)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ed
	goto n
f:
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	fw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ey
	Fn10157(m, b+3808, b+448, 131160, 4238664)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = N
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ez
	if 1 < uint64(N+-1) {
		goto aD
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto I
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = Q
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(E) & 255
	fz = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = fz
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eK
	Fn10157(m, b+1632, b+368, 468544, 4238808)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eN
	Fn9876(m, b+1360, b+352, b+336, b+320, b+304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(bf+-1) {
		goto aE
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto c
	}
aF:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto aG
	}
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eU
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto b
H:
	Fn10017(m, 42, 97192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eq
	Fn10157(m, b+3808, b+528, 131160, 4238592)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = t
	if L == 1 {
		goto f
	}
	aq = base.I32_wrap_i64(L)
	if aq&-129 == 67 {
		goto aH
	}
	if aq != 195 {
		goto f
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(fv) == ai {
		goto o
	}
	goto f
ay:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ep
	cz = Fn10130(m, b+560, b+544)
	a = m.M
	if cz != 0 {
		goto o
	}
	goto e
aH:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ev
	cB = Fn10130(m, b+512, b+496)
	a = m.M
	if cB == 0 {
		goto f
	}
	goto o
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	fA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	Fn10157(m, b+3808, b+240, 131160, 4238880)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = P
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = t
	if P == 1 {
		goto d
	}
	as = base.I32_wrap_i64(P)
	if as&-129 == 67 {
		goto aI
	}
	if as != 195 {
		goto d
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(fB) == ai {
		goto J
	}
d:
	i = base.F64_add(i, float64(1))
	goto aj
I:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	fx = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eC
	Fn10157(m, b+3808, b+416, 131160, 4238736)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = O
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = u
	if O == 1 {
		goto c
	}
	ar = base.I32_wrap_i64(O)
	if ar&-129 == 67 {
		goto aJ
	}
	if ar != 195 {
		goto c
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(fy) == aj {
		goto g
	}
	goto c
aD:
	if N == 0 {
		goto g
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eB
	cF = Fn10003(m, b+432)
	a = m.M
	if cF == 0 {
		goto g
	}
	goto I
aJ:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eH
	cH = Fn10130(m, b+400, b+384)
	a = m.M
	if cH == 0 {
		goto c
	}
	goto g
aE:
	if bf == 0 {
		goto c
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eS
	cK = Fn10003(m, b+288)
	a = m.M
	if cK == 0 {
		goto c
	}
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
J:
	fC = *(*float64)(unsafe.Add(a, uint32(c)+72))
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e3
	fD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = fC
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bj
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	Fn10157(m, b+1600, b+192, 468544, 4238952)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e7
	Fn9876(m, b+1312, b+176, b+160, b+144, b+128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bk+-1) {
		goto aK
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto d
	}
aL:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto aM
	}
	bl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bl
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto b
aI:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e0
	cN = Fn10130(m, b+224, b+208)
	a = m.M
	if cN == 0 {
		goto d
	}
	goto J
aK:
	if bk == 0 {
		goto d
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	cQ = Fn10003(m, b+112)
	a = m.M
	if cQ == 0 {
		goto d
	}
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, b, bg, bh, bi, H, d, I, J, bj, bk, K, bl, bm, bn, bo int32
	var bp, bq, br, bs, L, y, bt, e, N, bu, bv, O, bw, z, bx, by int32
	var bz, P, bA, bB, bC, Q, bD, bE, i, q, bF, R, bG, bH, S, A int32
	var bI, bJ, bK, T, bL, bM, bN, U, bO, bP, bQ, bR, bS, bT, bU, V int32
	var W, B, bV, bW, bX, X, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, Y, f, ca, Z, cb, cc, cd, ce, cf, cg, aa, g, ch, ab int32
	var ci, cj, s, t, ac, ad, ck, cl, cm, cn, co, ae, h, cp, af, cq int32
	var cr, cs int32
	var c, ct, cu, ag, cv, cw, cx, ah, ai, aj, cy, cz, cA, cB, cC, u int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ak, al, cP, am int64
	var cQ, cR, cS, cT, j, cU, cV, cW, cX, k, an, ao, cY, cZ, c0, c1 int64
	var c2, c3, c4, ap, aq, ar, v, c5, c6, c7, c8, c9, as, at, au, da int64
	var av, db, dc, C, D, aw, dd, de, ax, ay, E, az, df, dg, dh, di int64
	var dj, w, l, F, aA, dk, dl, aB, aC, aD, dm, dn, do, dp, aE, aF int64
	var dq, aG, dr, ds, dt, G, du, aH, aI, dv, dw, dx, dy, aJ, aK, aL int64
	var dz, dA, aM, aN, aO, aP, dB, dC, dD, dE, aQ, dF, n, aR, aS, dG int64
	var dH, dI, dJ, aT, aU, dK, dL, dM, dN, aV, aW, dO, aX, dP, dQ, dR int64
	var aY, aZ, dS, dT, r, dU, dV, dW, dX, dY, o, a0, a1, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, a2, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, a3, el, em, en, a4, a5, eo, ep, eq, a6, er, es int64
	var et, eu, ev, a7, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, a8, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY int64
	var a9, eZ, e0, e1, ba, bb, e2, bc, bd, e3, e4, e5, be, e6, e7, e8 float64
	var x, e9, p, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl float64
	bf = m.G0
	b = bf - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bg-(b+1776)) < 131073 {
		goto o
	}
	Fn8678(m, b+1776)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cu
	Fn5721(m, b+1760, l1, b+1168)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	H = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn10106(m, H, 2)
	a = m.M
	J = d + I
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	a9 = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = a9
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cx
	Fn9212(m, b+1712, b+1152, b+1136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = a9
	bk = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	bl = Fn10113(m, K+7391, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == bk {
		goto u
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	Fn10157(m, b+1408, b+1120, 97256, 5153784)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eZ
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	Fn9870(m, b+1696, b+1104, b+1088, b+1072)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
v:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cM
	Fn10157(m, b+1728, b+1008, 127048, 5153856)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cO
	Fn10157(m, b+1712, b+992, 622128, 5153928)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = al
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cP
	am = al & 4294967295
	if am == 72 {
		goto w
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cR
	Fn9115(m, b+1680, b+976)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cT
	Fn10116(m, b+960)
	a = m.M
w:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	L = base.I32_trunc_sat_f64_u(e0)
	y = d + L
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	e = 0
b:
	if am != 72 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N <= e {
		goto d
	}
	if uint32(N) <= uint32(e) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bu) <= uint32(e) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bv+e<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = au
	da = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = da
	if base.I32_wrap_i64(au) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(L)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	db = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = db
	Fn9424(m, b+1648, b+816, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
z:
	i = e + 1
g:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dc
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = D
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bd
	q = base.I32_wrap_i64(D)
	if uint32(q+-80) < 12 {
		F = C
		goto p
	}
	aw = 0
	if q == 72 {
		w = aw
		goto h
	}
	if q == 195 {
		w = aw
		goto h
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = de
	Fn9115(m, b+1408, b+800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	Fn10116(m, b+784)
	a = m.M
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	R = base.I32_trunc_sat_f64_u(e3)
	E = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	az = E & 4294967295
	if az != 0 {
		goto A
	}
	if R == 0 {
		w = E
		goto h
	}
A:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dg
	Fn8912(m, b+1408, b+752)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = di
	Fn9207(m, b+1408, b+736)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	U = base.B2i32(az == 0) | base.B2i32(R != 0)
	be = e4
	aH = dj
	aI = E
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = be
	if aI != 0 {
		goto C
	}
	if U == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dw
	Fn9116(m, b+1408, b+656)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
D:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dy
	Fn10157(m, b+1408, b+640, 622144, 5154000)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	Fn5542(m, b+1568, l1, b+624)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if aL == 0 {
		e = i
		goto b
	}
	if aL != 7 {
		goto E
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(e6) == 0 {
		e = i
		goto b
	}
E:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dA
	Fn10157(m, b+1408, b+608, 127048, 5154072)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	Fn10157(m, b+1408, b+592, 622128, 5154144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dC
	Fn9900(m, b+1552, b+576, b+560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dE
	Fn10157(m, b+1408, b+544, 622176, 5154216)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dF
	V = base.I32_wrap_i64(aQ)
	if V != 72 {
		goto F
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	W = base.I32_trunc_sat_f64_u(e7)
	B = d + W
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if bV == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bW == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bX)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n
j:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aW
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dO
	if base.I32_wrap_i64(aW) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(W)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	Fn9424(m, b+1536, b+464, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
H:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dR
q:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if aY == 0 {
		goto I
	}
	if aY != 7 {
		goto r
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(e8) != 0 {
		goto r
	}
I:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aZ
s:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	Fn10157(m, b+1520, b+432, 622144, 5154360)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dX
	Fn10157(m, b+1408, b+416, 111736, 5154432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	p = e9
	o = dY
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if b4 != 72 {
		goto J
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fa))+12))
	if b5 == 0 {
		goto K
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	Fn10157(m, b+1408, b+256, 111680, 5154504)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dZ
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = fb
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d1
	Fn10157(m, b+1408, b+240, 111736, 5154576)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	Fn10157(m, b+1504, b+224, 622144, 5154648)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d6
	Fn10157(m, b+1488, b+208, 111736, 5154720)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	Y = 4
	Fn9120(m, b+1472, Y)
	a = m.M
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	f = d + base.I32_trunc_sat_f64_u(fe)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(d7)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = fc
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694070844148678656
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fd
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = p
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if Z != 0 {
		goto L
	}
	cb = Fn10115(m, 677984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(cb)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ea
	Fn9394(m, b+1408, b+192, 2434488, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
M:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eg
	Fn9870(m, b+1408, b+160, b+144, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ei
N:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eC
	e = i
	goto b
a:
	return
u:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	Fn8733(m, b+1408, b+1056, b+1040, b+1024)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cI
	goto v
e:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = at
	goto f
d:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if c0 != 0 {
		goto O
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(e2) == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	Fn9116(m, b+1408, b+912)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
P:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c4
	bC = Fn10113(m, K+7392, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bC)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aq
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ar
	Q = d + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = v
	bc = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bc
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
	Fn1734(m, b+1408, l1, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 3824
	return
x:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cV
	Fn9207(m, b+1408, b+944)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cX
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	z = d + base.I32_trunc_sat_f64_u(e1)
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bx) < 3 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(by) <= 2 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bz)+16))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = k
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(ao+-1) {
		goto R
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		i = e
		goto g
	}
	goto d
y:
	if j&4398046511104 != 0 {
		O = b + 1408
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
k:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = an
	goto l
Q:
	if k&4398046511104 != 0 {
		P = b + 1360
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
R:
	if ao == 0 {
		i = e
		goto g
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cZ
	bA = Fn10003(m, b+928)
	a = m.M
	if bA == 0 {
		i = e
		goto g
	}
	goto d
m:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	U = 0
	be = e5
	aH = du
	aI = G
	goto B
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aF
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dq
	if base.I32_wrap_i64(aF) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(S)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dr
	Fn9424(m, b+1584, b+768, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
S:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dt
	G = w
	goto m
n:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aE
	goto c
p:
	if q&-129 != 67 {
		goto T
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aA
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	Fn9060(m, b+1600, b+688, b+672)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	G = F
	goto m
h:
	if q != 72 {
		F = w
		goto p
	}
	S = base.I32_trunc_sat_f64_u(bd)
	A = d + S
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bI) < 2 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bJ) <= 1 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bK)+8))
	if l == 0 {
		goto n
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
		goto c
	}
	if l&4398046511104 != 0 {
		T = b + 1408
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
T:
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	Fn9878(m, b+1408, b+720, b+704)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dp
	G = F
	goto m
i:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aV
	goto j
F:
	if V&-129 != 67 {
		goto U
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	Fn9060(m, b+1408, b+496, b+480)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dJ
	goto q
G:
	if n&4398046511104 != 0 {
		X = b + 1408
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
U:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	Fn9878(m, b+1408, b+528, b+512)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dN
	goto q
r:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dT
	Fn10157(m, b+1408, b+448, 111736, 5154288)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = r
	x = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = x
	if r == 0 {
		goto s
	}
	if r != 7 {
		p = x
		o = r
		goto t
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		p = x
		o = r
		goto t
	}
	goto s
J:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	Fn10157(m, b+1408, b+400, 111680, 6279936)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eF
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fi
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eH
	Fn10157(m, b+1408, b+384, 111736, 6280008)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eJ
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	Fn10157(m, b+1456, b+368, 622144, 6280080)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eM
	Fn10157(m, b+1408, b+352, 111736, 6280152)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	ae = 4
	Fn9120(m, b+1440, ae)
	a = m.M
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	h = d + base.I32_trunc_sat_f64_u(fl)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(eN)
	cp = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eK)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fj
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694070844148678656
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fk
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = p
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if af != 0 {
		goto V
	}
	cq = Fn10115(m, 905944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(cq)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eQ
	Fn9394(m, b+1408, b+336, 5155008, b+320)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
W:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eW
	Fn9870(m, b+1408, b+304, b+288, b+272)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eY
	e = i
	goto b
K:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ek
	Fn10157(m, b+1408, b+112, 111736, 5154792)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a3
	el = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	Fn10157(m, b+1408, b+96, 622144, 5154864)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn10157(m, b+1408, b+80, 111736, 5154936)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = p
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	aa = 4
	Fn9120(m, b+1408, aa)
	a = m.M
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eq
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	g = d + base.I32_trunc_sat_f64_u(fh)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(eo)
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ff
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694070844148678656
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fg
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = p
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if ab != 0 {
		goto X
	}
	ci = Fn10115(m, 678032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ci)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	er = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = et
	Fn9394(m, b+1408, b+64, 2434560, b+48)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
Y:
	s = Fn10049(m, bt, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ev
	Fn10109(m, s, ad, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(s)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
	Fn9301(m, b+1408, b+ac, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eA
	goto N
L:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto M
X:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ab)
	goto Y
V:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(af)
	goto W
}
func Fn5737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, bq, br, d, f, bs, bt, O, p, P, bu, bv, bw, bx, by int32
	var bz, bA, Q, v, e, R, bB, bC, S, bD, w, bE, bF, bG, T, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, g, i, bQ, U, V, x, bR, bS int32
	var bT, W, bU, bV, bW, X, y, bX, bY, bZ, Y, b0, b1, b2, b3, b4 int32
	var Z, b5, b6, b7, b8, aa, b9, ab, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, ac, ad, z, co, cp, cq, ae, cr, cs, ct int32
	var cu, cv, cw, af, h, cx, cy, ag, cz, cA, cB int32
	var c, ah, ai, cC, cD, cE, cF, aj, q, ak, cG, cH, cI, cJ, cK, cL int64
	var al, cM, cN, cO, cP, cQ, cR, cS, cT, cU, am, an, cV, cW, cX, cY int64
	var j, cZ, c0, c1, c2, k, ao, ap, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, aq, ar, dm, as, dn int64
	var do, dp, dq, A, B, at, dr, ds, au, av, C, aw, r, l, dt, D int64
	var ax, du, dv, E, F, ay, dw, dx, az, aA, aB, dy, dz, dA, dB, G int64
	var dC, n, aC, aD, dD, dE, aE, aF, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, aG, H, dP, aH, dQ, dR, aI, aJ, aK, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, aL, d0, d1, d2, d3, s, aM, aN, aO, d4, d5, d6, d7 int64
	var d8, t, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aP, ej, ek, aQ int64
	var aR, aS, el, em, en, eo, ep, eq, er, aT, aU, aV, aW, es, et, eu int64
	var ev, ew, ex, u, ey, ez, eA, eB, eC, eD, eE, eF, aX, eG, eH, aY int64
	var eI, aZ, a0, eJ, eK, a1, eL, o, eM, I, a2, eN, eO, J, a3, eP int64
	var eQ, a4, a5, a6, eR, eS, eT, eU, a7, eV, eW, a8, eX, eY, a9, ba int64
	var eZ, e0, e1, e2, e3, e4, e5, bb, bc, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, bd, be, fo, K, fp, fq, bf float64
	var fr, L, fs, ft, fu, fv, bg, bh, bi, bj, fw, bk, bl, fx, bm, bn float64
	var fy, fz, fA, bo, fB, N, fC, fD, fE, fF float64
	bp = m.G0
	b = bp - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bq-(b+1872)) < 131073 {
		goto o
	}
	Fn8678(m, b+1872)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	ff = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	fg = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cD
	Fn9876(m, b+1808, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	fh = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = q
	fi = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cH
	Fn9876(m, b+1760, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	O = 2
	Fn9120(m, b+1744, O)
	a = m.M
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	p = d + base.I32_trunc_sat_f64_u(fj)
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = fk
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cK)
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = fl
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(cL)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if P != 0 {
		goto C
	}
	bu = Fn10115(m, 842024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bu)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cO
	Fn9394(m, b+1536, b+1136, 2538456, b+1120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
D:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cS
	Fn4997(m, b+1728, l1, b+1104)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	Fn10157(m, b+1856, b+1088, 622128, 2538528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = am
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if an == 72 {
		goto E
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cW
	Fn9115(m, b+1840, b+1072)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cY
	Fn10116(m, b+1056)
	a = m.M
E:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	Q = base.I32_trunc_sat_f64_u(fm)
	v = d + Q
	e = bz
b:
	if an != 72 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R <= e {
		goto e
	}
	if uint32(R) <= uint32(e) {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bB) <= uint32(e) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bC+e<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ar
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dm
	if base.I32_wrap_i64(ar) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(Q)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dn
	Fn9424(m, b+1536, b+880, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dp
H:
	g = e + 1
h:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dq
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = B
	K = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = K
	i = base.I32_wrap_i64(B)
	if uint32(i+-80) < 12 {
		F = A
		goto p
	}
	at = 0
	if i == 72 {
		r = at
		goto q
	}
	if i == 195 {
		r = at
		goto q
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ds
	Fn9115(m, b+1536, b+864)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	Fn10116(m, b+848)
	a = m.M
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	U = base.I32_trunc_sat_f64_u(fp)
	C = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	aw = C & 4294967295
	if aw != 0 {
		goto r
	}
	if U != 0 {
		goto r
	}
	r = C
q:
	if i != 72 {
		F = r
		goto p
	}
	V = base.I32_trunc_sat_f64_u(K)
	x = d + V
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if bR == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bS == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bT)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	E = 1
	L = base.F64_reinterpret_i64(l)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = L
	G = r
t:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dC
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fs
	if i != 72 {
		goto J
	}
	X = base.I32_trunc_sat_f64_u(K)
	y = d + X
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bX) < 2 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bY) <= 1 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bZ)+8))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = n
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = H
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dP
	if base.I32_wrap_i64(H) != 0 {
		aI = H
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(X)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dQ
	Fn9424(m, b+1776, b+656, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	aI = dR
L:
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aJ = aI
	bg = fv
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bg
	Z = 0
	aK = G
N:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dT
	if aK != 0 {
		goto O
	}
	if Z == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dV
	Fn9116(m, b+1536, b+640)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
P:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dZ
	Fn9886(m, b+1392, b+624, b+608)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aL+-1) {
		goto Q
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		e = g
		goto b
	}
u:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d3
	Fn10157(m, b+1536, b+576, 622176, 5858736)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = s
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bj
	if s == 0 {
		goto v
	}
	aa = base.I32_trunc_sat_f64_u(bj)
	if s != 7 {
		goto R
	}
	if aa == 0 {
		goto v
	}
R:
	b9 = Fn10113(m, bA+7411, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(b9)
	ab = base.I32_wrap_i64(s)
	if ab == 81 {
		goto S
	}
	if ab != 72 {
		goto T
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d+aa)+12))
	if ca == 0 {
		goto U
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	Fn10157(m, b+1536, b+416, 266656, 5858952)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fw
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d8
	Fn9870(m, b+1664, b+400, b+384, b+368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
V:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eg
w:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(aX+-1) {
		goto W
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		e = g
		goto b
	}
X:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	fy = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eI
	Fn10157(m, b+1536, b+224, 592584, 5859096)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aZ
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eK
	Fn10157(m, b+1536, b+208, 622176, 5859168)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a1
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eL
	ac = base.I32_wrap_i64(a1)
	if ac != 72 {
		goto Y
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	ad = base.I32_trunc_sat_f64_u(fz)
	z = d + ad
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if co == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cp == 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cq)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto Z
	}
	J = 1
	N = base.F64_reinterpret_i64(o)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = N
y:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if a7 == 0 {
		goto k
	}
	if a7 != 7 {
		goto aa
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(fC) == 0 {
		goto k
	}
aa:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	Fn10157(m, b+1632, b+112, 128032, 5859240)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if a8 == 0 {
		goto k
	}
	if a8 != 7 {
		goto z
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(fD) != 0 {
		goto z
	}
k:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eY
	Fn10157(m, b+1536, b+96, 622144, 5859312)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn10157(m, b+1600, b+80, 128032, 5859384)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e0
z:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e2
	af = 4
	Fn9120(m, b+1536, af)
	a = m.M
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e4
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	h = d + base.I32_trunc_sat_f64_u(fE)
	cx = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695480418055487488
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fF
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(e5)
	cy = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(cy)
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bb
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if ag != 0 {
		goto ab
	}
	cz = Fn10115(m, 842144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(cz)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	Fn9394(m, b+1536, b+64, 2538600, b+48)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
ac:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn9870(m, b+1536, b+32, b+16, b)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		e = g
		goto b
	}
a:
	return
C:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(P)
	goto D
f:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aq
	goto g
e:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if c5 != 0 {
		goto ad
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c7
	Fn9116(m, b+1536, b+1008)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
ae:
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = db
	Fn9166(m, b+1536, b+992, 622128, b+976, 2538672, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	Fn5738(m, b+1536, b+960)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	Fn5739(m, b+1536, b+944)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dh
	Fn5740(m, b+1536, l1, b+928)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	Fn5741(m, b+1536, l1, b+912)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dl
	Fn5742(m, b+1536, l1, b+896)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = b + 3920
	return
F:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c0
	Fn9207(m, b+1536, b+1040)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c2
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	w = d + base.I32_trunc_sat_f64_u(fn)
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bE) < 3 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bF) <= 2 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bG)+16))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(ap+-1) {
		goto ag
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		g = e
		goto h
	}
	goto e
G:
	if j&4398046511104 != 0 {
		S = b + 1536
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
l:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ao
	goto m
af:
	if k&4398046511104 != 0 {
		T = b + 1504
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
ag:
	if ap == 0 {
		g = e
		goto h
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c4
	bH = Fn10003(m, b+1024)
	a = m.M
	if bH == 0 {
		g = e
		goto h
	}
	goto e
i:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aG
	goto j
r:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dJ
	Fn9207(m, b+1536, b+816)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dK
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = fu
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dM
	Fn9207(m, b+1536, b+800)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dO
	Z = base.B2i32(aw == 0) | base.B2i32(U != 0)
	aK = C
	goto N
p:
	if i&-129 != 67 {
		goto ah
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ay
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	Fn9060(m, b+1792, b+752, b+736)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	G = F
	goto t
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(V)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	du = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = du
	Fn9424(m, b+1536, b+832, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	E = dv
	L = fr
	goto s
I:
	if l&4398046511104 == 0 {
		goto ai
	}
	W = b + 1536
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	D = dt
	bf = fq
aj:
	if base.I32_wrap_i64(D) != 0 {
		E = D
		L = bf
		goto s
	}
	goto c
ai:
	D = int64(uint64(l)>>43) & 255
	bf = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aj
ah:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aB
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	Fn9878(m, b+1536, b+784, b+768)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dB
	G = F
	goto t
J:
	if i&-129 != 67 {
		goto ak
	}
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aD
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	Fn9060(m, b+1536, b+688, b+672)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
al:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aJ = dH
	bg = ft
	goto M
K:
	if n&4398046511104 != 0 {
		Y = b + 1536
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
ak:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aF
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	Fn9878(m, b+1536, b+720, b+704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto al
Q:
	if aL == 0 {
		goto u
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d1
	b7 = Fn10003(m, b+592)
	a = m.M
	if b7 != 0 {
		e = g
		goto b
	}
	goto u
A:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eF
	goto w
n:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = u
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	Fn9629(m, b+1536, b+464, b+448, b+432)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eD
	goto A
v:
	Fn10017(m, 42, 97192)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	Fn10157(m, b+1616, b+304, 266656, 6313272)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	es = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	Fn9870(m, b+1536, b+288, b+272, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ex
	goto w
S:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ei
	Fn8778(m, b+1360, b+560)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(aP+-1) {
		goto am
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto B
	}
	goto n
U:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = t
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	Fn9195(m, b+1536, b+352, b+336, b+320)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ee
	goto V
B:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	Fn10157(m, b+1536, b+528, 266656, 5859024)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fx
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	el = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ep
	Fn9870(m, b+1536, b+512, b+496, b+480)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = er
	goto A
am:
	if aP == 0 {
		goto n
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ek
	ce = Fn10003(m, b+544)
	a = m.M
	if ce == 0 {
		goto n
	}
	goto B
W:
	if aX == 0 {
		e = g
		goto b
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	cl = Fn10003(m, b+240)
	a = m.M
	if cl == 0 {
		e = g
		goto b
	}
	goto X
Y:
	if ac&-129 != 67 {
		goto an
	}
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a3
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn9060(m, b+1648, b+160, b+144)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto y
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(ad)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	Fn9424(m, b+1536, b+128, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	J = eO
	N = fB
	goto x
Z:
	if o&4398046511104 == 0 {
		goto ao
	}
	ae = b + 1536
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	I = eM
	bo = fA
ap:
	if base.I32_wrap_i64(I) != 0 {
		J = I
		N = bo
		goto x
	}
	goto d
ao:
	I = int64(uint64(o)>>43) & 255
	bo = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto ap
an:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a6
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn9878(m, b+1536, b+192, b+176)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eU
	goto y
ab:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ag)
	goto ac
}
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var bb, a, bc, bd, be, bf, bg, P, Q, d, y, R, C, S, e, T int32
	var bh, bi, U, bj, D, bk, bl, bm, V, bn, bo, bp, bq, i, u, br int32
	var W, E, s, bs, bt, bu, X, Y, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, Z, bF, aa, bG, bH, bI, ab, F, f, ac, bJ, bK, ad, bL int32
	var G, bM, bN, bO, ae, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, v, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, af, t, ag, cj, ck, cl, cm, cn int32
	var c, co, cp, cq, cr, ah, ai, cs, ct, cu, cv, w, j, cw, cx, cy int64
	var cz, k, aj, ak, cA, cB, cC, cD, cE, cF, cG, al, am, an, cH, ao int64
	var cI, cJ, H, ap, aq, cK, cL, ar, as, I, at, z, l, J, au, cM int64
	var cN, av, cO, cP, cQ, cR, cS, cT, aw, ax, cU, cV, cW, cX, ay, az int64
	var cY, cZ, c0, c1, aA, aB, c2, c3, c4, c5, aC, aD, c6, aE, c7, c8 int64
	var c9, n, aF, aG, da, aH, db, dc, dd, K, de, df, aI, dg, dh, di int64
	var dj, dk, dl, L, aJ, aK, aL, dm, dn, do, dp, o, p, dq, dr, ds int64
	var dt, q, aM, aN, du, dv, dw, dx, dy, dz, dA, aO, aP, aQ, aR, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, aS, dL, dM, g, aT, dN, dO int64
	var dP, dQ, dR, dS, aU, aV, dT, aW, dU, N, O, aX, aY, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, aZ, a0, a1, a2, d5, d6, d7, d8, A int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, a3, ex, ey, ez, B, eA, eB, eC int64
	var eD, eE, eF, h, eG, eH, eI, eJ, eK, eL int64
	var eM, x, eN, a4, a5, eO, eP, eQ, eR, r, eS, a6, a7, eT, a8, a9 float64
	var eU, eV, eW, eX, eY, ba float64
	bb = m.G0
	a = bb - 4096
	m.G0 = a
	if 33030144 <= uint32(a+2048) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(bc-(a+2048)) < 131073 {
		goto s
	}
	Fn8678(m, a+2048)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	co = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cp
	Fn10157(m, a+2032, a+1200, 127048, 5175672)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cr
	Fn10157(m, a+2016, a+1184, 622128, 5175744)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ah
	eM = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	ai = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2024)))
	if ai == 72 {
		goto A
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ct
	Fn9115(m, a+2000, a+1168)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cv
	Fn10116(m, a+1152)
	b = m.M
A:
	P = 0
	Q = *(*int32)(unsafe.Add(b, _consts[14]))
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	y = d + l2
	R = base.I32_trunc_sat_f64_u(eM)
	C = d + R
	S = P
	w = 0
	x = float64(0)
	e = P
b:
	if ai != 72 {
		goto B
	}
	T = *(*int32)(unsafe.Add(b, uint32(C)))
	if T <= e {
		goto c
	}
	if uint32(T) <= uint32(e) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bh) <= uint32(e) {
		goto d
	}
	bi = *(*int32)(unsafe.Add(b, uint32(C)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bi+e<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = j
e:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = an
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cH
	if base.I32_wrap_i64(an) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(R)
	ao = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ao
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cI
	Fn9424(m, a+1968, a+1088, e)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
D:
	i = e + 1
f:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cJ
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = H
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ap
	u = base.I32_wrap_i64(ap)
	if uint32(u+-80) < 12 {
		J = H
		goto t
	}
	eP = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	aq = 0
	if u == 72 {
		z = aq
		goto u
	}
	if u == 195 {
		z = aq
		goto u
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cL
	Fn9115(m, a+1520, a+1072)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ar
	Fn10116(m, a+1056)
	b = m.M
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	W = base.I32_trunc_sat_f64_u(eQ)
	I = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	at = I & 4294967295
	if at != 0 {
		goto v
	}
	if W != 0 {
		goto v
	}
	z = I
u:
	if u != 72 {
		J = z
		goto t
	}
	E = base.I32_trunc_sat_f64_u(eP)
	s = d + E
	bs = *(*int32)(unsafe.Add(b, uint32(s)))
	if bs == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if bt == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bu)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = l
h:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aD
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c6
	if base.I32_wrap_i64(aD) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(E)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aE
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c7
	Fn9424(m, a+1936, a+1040, 0)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
F:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c9
	bC = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(bC) < 2 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(bD) <= 1 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(b, uint32(s)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+bE)+8))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = n
j:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aG
	da = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = da
	if base.I32_wrap_i64(aG) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(E)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aH
	db = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = db
	Fn9424(m, a+1904, a+1024, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
H:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dd
	K = z
w:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = df
	aa = 0
	aI = K
I:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dh
	if aI != 0 {
		goto J
	}
	if aa == 0 {
		goto K
	}
J:
	Fn10117(m)
	b = m.M
	di = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dj
	Fn9116(m, a+1520, a+848)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
K:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dl
	Fn10157(m, a+1520, a+832, 622176, 5175816)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aJ
	aL = L & 4294967295
	if aL == 72 {
		goto L
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dn
	Fn9115(m, a+1888, a+816)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dp
	Fn10116(m, a+800)
	b = m.M
L:
	eR = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	ab = base.I32_trunc_sat_f64_u(eR)
	F = d + ab
	f = 0
	o = w
	r = x
x:
	if aL != 72 {
		goto M
	}
	ac = *(*int32)(unsafe.Add(b, uint32(F)))
	if ac <= f {
		goto k
	}
	if uint32(ac) <= uint32(f) {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(bJ) <= uint32(f) {
		goto l
	}
	bK = *(*int32)(unsafe.Add(b, uint32(F)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+bK+f<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = p
m:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aV
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dT
	if base.I32_wrap_i64(aV) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(ab)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aW
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dU
	Fn9424(m, a+1840, a+512, f)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
O:
	v = f + 1
n:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = N
	Fn10157(m, a+1520, a+496, 3152, 5175888)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aX
	Fn10157(m, a+1824, a+480, 139696, 5175960)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dW
	b3 = Fn10129(m, a+464, 98552, 18)
	b = m.M
	if b3 != 0 {
		goto P
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dY
	Fn10157(m, a+1808, a+448, 3152, 5176032)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d0
	Fn10157(m, a+1792, a+432, 139696, 5176104)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d2
	b6 = Fn10129(m, a+416, 98512, 12)
	b = m.M
	if b6 == 0 {
		f = v
		goto x
	}
P:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d4
	Fn10157(m, a+1520, a+400, 3152, 5176176)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aZ
	Fn10157(m, a+1520, a+384, 597000, 5176248)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	Fn10157(m, a+1776, a+368, 596928, 5176320)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = d6
	d7 = int64(*(*uint8)(unsafe.Add(b, uint32(y)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d7
	eU = *(*float64)(unsafe.Add(b, uint32(y)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = eU
	d8 = int64(*(*uint8)(unsafe.Add(b, uint32(y)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d8
	eV = *(*float64)(unsafe.Add(b, uint32(y)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = eV
	Fn9120(m, a+1712, 2)
	b = m.M
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ee
	Fn9876(m, a+1696, a+352, a+336, a+320, a+304)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eg
	Fn10157(m, a+1680, a+288, 3152, 5176392)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ei
	Fn10157(m, a+1664, a+272, 597000, 5176464)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ek
	Fn10157(m, a+1520, a+256, 596928, 5176536)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = em
	eW = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	en = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	Fn10157(m, a+1648, a+240, 3152, 5176608)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ep
	Fn10157(m, a+1632, a+224, 597000, 5176680)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = er
	Fn10157(m, a+1616, a+208, 596928, 5176752)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = et
	Fn10157(m, a+1600, a+192, 127048, 5176824)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ev
	Fn10157(m, a+1520, a+176, 622128, 5176896)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	af = 2
	Fn9120(m, a+1584, af)
	b = m.M
	eY = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	t = d + base.I32_trunc_sat_f64_u(eY)
	*(*uint8)(unsafe.Add(b, uint32(t)+16)) = uint8(en)
	*(*uint8)(unsafe.Add(b, uint32(t)+17)) = uint8(ew)
	*(*float64)(unsafe.Add(b, uint32(t)+32)) = eX
	*(*float64)(unsafe.Add(b, uint32(t)+24)) = eW
	*(*uint16)(unsafe.Add(b, uint32(t))) = uint16(af)
	ag = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[40])))
	if ag != 0 {
		goto Q
	}
	cj = Fn10115(m, 680592)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(cj)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a3
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ez
	Fn9394(m, a+1520, a+160, 2437728, a+144)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
R:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = B
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eF
	Fn9876(m, a+1568, a+128, a+112, a+96, a+80)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if o == 6 {
		ba = r
		goto S
	}
	cm = Fn10113(m, Q+8187, l2)
	b = m.M
	ba = base.F64_convert_i32_u(cm)
S:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = h
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a))) = eL
	Fn5882(m, a+1520, a+64, l2, a+48, a+32, a+16, a)
	b = m.M
	cn = m.ExcPending
	if cn == 0 {
		f = v
		o = 6
		r = ba
		goto x
	}
a:
	return
d:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = am
	goto e
c:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if cC != 0 {
		goto T
	}
	eO = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.I32_trunc_sat_f64_u(eO) == 0 {
		goto U
	}
T:
	Fn10117(m)
	b = m.M
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cE
	Fn9116(m, a+1520, a+1104)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
U:
	bp = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bp == 0 {
		goto V
	}
	cF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cG
W:
	m.G0 = a + 4096
	return
B:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cx
	Fn9207(m, a+1520, a+1136)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cz
	eN = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	D = d + base.I32_trunc_sat_f64_u(eN)
	bk = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bk) < 3 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bl) <= 2 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bm)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = k
p:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(ak+-1) {
		goto Y
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		i = e
		goto f
	}
	goto c
C:
	if j&4398046511104 != 0 {
		U = a + 1520
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
o:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aj
	goto p
X:
	if k&4398046511104 != 0 {
		V = a + 1488
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
Y:
	if ak == 0 {
		i = e
		goto f
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cB
	bn = Fn10003(m, a+1120)
	b = m.M
	if bn == 0 {
		i = e
		goto f
	}
	goto c
V:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
	goto W
g:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aC
	goto h
y:
	if Y != 67 {
		goto Z
	}
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ay
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = az
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = az
	Fn9060(m, a+1520, a+880, a+864)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c1
	K = J
	goto w
aa:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aw
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ax
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ax
	Fn9060(m, a+1520, a+944, a+928)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = cX
	goto y
v:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cP
	Fn9207(m, a+1520, a+1008)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cR
	Fn9207(m, a+1520, a+992)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = cT
	aa = base.B2i32(at == 0) | base.B2i32(W != 0)
	aI = I
	goto I
t:
	Y = u & -129
	if Y == 67 {
		goto aa
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = au
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cN
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = au
	Fn9878(m, a+1952, a+976, a+960)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto y
E:
	if l&4398046511104 != 0 {
		X = a + 1520
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
Z:
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aA
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aB
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aB
	Fn9878(m, a+1520, a+912, a+896)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c5
	K = J
	goto w
i:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aF
	goto j
G:
	if n&4398046511104 != 0 {
		Z = a + 1520
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
l:
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	goto m
k:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = o
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if dw != 0 {
		goto ab
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	b = m.M
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dy
	Fn9116(m, a+1520, a+752)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
ac:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dA
	Fn10157(m, a+1520, a+736, 622144, 5176968)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aO
	Fn10157(m, a+1520, a+720, 139696, 5177040)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aQ
	bT = Fn10129(m, a+704, 128088, 8)
	b = m.M
	if bT == 0 {
		w = o
		x = r
		e = i
		goto b
	}
	dB = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dC
	Fn10157(m, a+1520, a+688, 680416, 5177112)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dG
	Fn10157(m, a+1872, a+672, 111736, 5177184)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dK
	Fn9886(m, a+1264, a+656, a+640)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(aS+-1) {
		goto ad
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		w = o
		x = r
		e = i
		goto b
	}
z:
	if S&1 != 0 {
		goto ae
	}
	bY = Fn10113(m, Q+8189, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bY)
ae:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = g
	aT = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	dR = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = g
	Fn6192(m, a+1520, a+608, l2, a+592, a+576, a+560, a+544, a+528)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	S = 1
	w = o
	x = r
	e = i
	goto b
M:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dr
	Fn9207(m, a+1520, a+784)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dt
	eS = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	G = d + base.I32_trunc_sat_f64_u(eS)
	bM = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(bM) < 3 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bN) <= 2 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(b, uint32(G)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+bO)+16))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = q
r:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(aN+-1) {
		goto ag
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		v = f
		goto n
	}
	goto k
N:
	if p&4398046511104 != 0 {
		ad = a + 1520
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
q:
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aM
	goto r
af:
	if q&4398046511104 != 0 {
		ae = a + 1360
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
ag:
	if aN == 0 {
		v = f
		goto n
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dv
	bP = Fn10003(m, a+768)
	b = m.M
	if bP == 0 {
		v = f
		goto n
	}
	goto k
ad:
	if aS == 0 {
		goto z
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dM
	bX = Fn10003(m, a+624)
	b = m.M
	if bX != 0 {
		w = o
		x = r
		e = i
		goto b
	}
	goto z
Q:
	*(*uint16)(unsafe.Add(b, uint32(t)+6)) = uint16(ag)
	goto R
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bc, b, bd, be, bf, Q, R, S, B, d, T, o, bg, U, bh, bi int32
	var bj, bk, bl, bm, V, W, u, bn, X, bo, bp, bq, Y, v, br, Z int32
	var bs, bt, aa, bu, w, bv, ab, ac, bw, bx, by, bz, ad, f, ae, C int32
	var bA, bB, bC, af, bD, bE, bF, bG, bH, ag, g, ah, D, bI, bJ, bK int32
	var ai, bL, bM, bN, bO, bP, bQ, E, bR, bS, bT, bU, bV, aj, x, ak int32
	var F, p, al, bW, bX, am, bY, bZ, b0, an, ao, h, ap, G, b1, b2 int32
	var b3, aq, b4, b5, b6, b7, y, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ar, as, ci, cj int32
	var c, at, au, av, ck, cl, cm, cn, co, aw, cp, cq, cr, cs, ax, ct int64
	var cu, cv, cw, cx, cy, cz, ay, cA, cB, cC, az, aA, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, aB, cL, cM, cN, aC, aD, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, i, c3, H, aE, c4, c5, I int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var z, dm, dn, do, dp, j, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, aF, aG, dG, aH, dH, dI, dJ, dK, dL, dM int64
	var dN, J, dO, dP, dQ, dR, dS, aI, dT, dU, aJ, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, k, aK, aL, d9, aM, ea, eb int64
	var ec, q, aN, aO, ed, ee, l, ef, K, aP, eg, eh, L, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, aQ, eC, eD, aR, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, r, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, A, fd, fe, ff, aS, aT, fg int64
	var fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, n, e, ft, fu, fv, fw, fx, fy, aU, fz, N float64
	var fA, aV, aW, aX, aY, aZ, a0, a1, a2, fB, s, a3, a4, fC, fD, a5 float64
	var fE, O, a6, a7, a8, a9, t, ba, fF, P, bb float64
	_ = bv
	bc = m.G0
	b = bc - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bd-(b+1616)) < 131073 {
		goto t
	}
	Fn8678(m, b+1616)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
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
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if at == c {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	B = base.I32_wrap_i64(at)
	d = bf
I:
	T = 2
	Fn9120(m, b+1584, T)
	a = m.M
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	o = d + base.I32_trunc_sat_f64_u(fo)
	bg = 514
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bg)
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = au
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if U != 0 {
		goto J
	}
	bh = Fn10115(m, 429240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bh)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = av
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cm
	Fn9394(m, b+3664, b+1216, 2252688, b+1200)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
K:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = co
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aw != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	fp = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fp))))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bj)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = 0
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ax
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if ct != ax {
		goto N
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	V = base.F64_gt(fq, float64(0))
O:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cz
	W = 2
	Fn9120(m, b+1568, W)
	a = m.M
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	u = d + base.I32_trunc_sat_f64_u(fr)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bn)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if X != 0 {
		goto P
	}
	bo = Fn10115(m, 429272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bo)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cC
	Fn9394(m, b+3664, b+1136, 2252760, b+1120)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
Q:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	aA = 4691117624635949056
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cG
	Fn9304(m, b+3664, b+1104, b+1088, b+1072)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cI
	Y = 2
	Fn9120(m, b+3664, Y)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cK
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	v = d + base.I32_trunc_sat_f64_u(fs)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(br)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if Z != 0 {
		goto R
	}
	bs = Fn10115(m, 429296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bs)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cN
	Fn9394(m, b+3664, b+1056, 2252832, b+1040)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
S:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	aD = 4691117349758042112
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aD
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cR
	aa = d + l1
	Fn9304(m, b+3664, b+1024, b+1008, b+992)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	w = base.I32_wrap_i64(aw)
	bv = base.B2i32(w != 72)
	ab = -129
	ac = 67
	n = base.F64_convert_i32_u(V)
	e = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = e
	if w != 72 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	ft = *(*float64)(unsafe.Add(a, uint32(l4)))
	bw = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ft))))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bw)
V:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if cW != 1 {
		goto u
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if cX != 1 {
		goto u
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.F64_lt(fu, fv) != 0 {
		goto v
	}
W:
	bb = float64(0)
	if base.F64_gt(n, bb)|base.F64_lt(n, bb) != 1 {
		goto X
	}
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aS
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aT
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aS
	Fn9166(m, b+3664, b+928, 429352, b+912, 2252976, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
X:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cj == 0 {
		goto Y
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	Fn10004(m, l0, b+896, b+880)
	a = m.M
Z:
	m.G0 = b + 3680
	return
a:
	return
H:
	Q = 0
	R = Fn10106(m, Q, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(R)
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R+S))) = Q
	B = 72
	d = S
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(U)
	goto K
L:
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cq
	Fn9872(m, b+3664, b+1184)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cs
	goto M
N:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cx
	bl = Fn10149(m, b+1168, b+1152)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = base.B2i32(bl == 1)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(X)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(Z)
	goto S
U:
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cT
	Fn9872(m, b+3664, b+976)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cV
	goto V
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(l1)
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c2
	fw = *(*float64)(unsafe.Add(a, uint32(aa)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = e
	if w != 72 {
		goto aa
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto w
	}
	f = base.I32_trunc_sat_f64_u(e)
ab:
	if 2147483646 < uint32(f) {
		goto x
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto x
	}
	fx = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = base.I32_trunc_sat_f64_u(fx)
	C = d + ae
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bA) <= uint32(f) {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bB) <= uint32(f) {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bC+f<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	I = 1
	N = base.F64_reinterpret_i64(i)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = N
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = z
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	do = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dp
	Fn9870(m, b+1552, b+752, b+736, b+720)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e
	if B != 72 {
		goto ad
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto z
	}
	g = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(g) {
		goto A
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto A
	}
	fA = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = base.I32_trunc_sat_f64_u(fA)
	D = d + ah
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bI) <= uint32(g) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bJ) <= uint32(g) {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bK+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = j
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dG
	if base.I32_wrap_i64(aG) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ah)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dH
	Fn9424(m, b+1504, b+608, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ag:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dJ
g:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = n
	aV = float64(0)
	if base.F64_gt(n, aV)|base.F64_lt(n, aV) != 1 {
		aY = n
		goto ah
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dN
	Fn10157(m, b+3664, b+592, 429352, 3685488)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = J
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dO
	if 1 < uint64(J+-1) {
		goto ai
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aX = float64(0)
	E = base.F64_gt(aW, aX) | base.F64_lt(aW, aX)
B:
	aY = base.F64_convert_i32_s(E)
ah:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dS
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aI+-1) {
		goto aj
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto h
	}
i:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d2
	Fn7051(m, b+1456, b+528, b+512, b+496)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
j:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d6
	Fn7047(m, b+3664, b+480, b+464)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d8
	Fn9551(m, b+1536, b+448)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aj = base.I32_trunc_sat_f64_u(fB)
	x = d + aj
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if ak < 1 {
		goto ak
	}
	F = d
	p = 0
	al = ak
al:
	if uint32(al) <= uint32(p) {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bW) <= uint32(p) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(F+bX)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = k
l:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aL
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d9
	if base.I32_wrap_i64(aL) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aj)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ea
	Fn9424(m, b+3664, b+432, p)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ec
an:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	s = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	Fn7043(m, b+3664, b+416)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(aO+-1) {
		goto ao
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto m
	}
C:
	ar = p + 1
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar < as {
		F = F + 8
		p = ar
		al = as
		goto al
	}
ak:
	n = aY
	e = base.F64_add(e, float64(1))
	goto T
u:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c1
	by = Fn10149(m, b+960, b+944)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != -1 {
		goto W
	}
	goto v
aa:
	if w&ab != ac {
		goto ap
	}
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dd
	Fn9060(m, b+3664, b+832, b+816)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = df
	goto d
w:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aq
	}
	ad = 0
ar:
	f = ad
	goto ab
aq:
	ad = -1
	goto ar
x:
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	Fn9878(m, b+1488, b+800, b+784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(ae)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c4
	Fn9424(m, b+3664, b+768, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	I = c5
	N = fz
	goto y
ac:
	if i&4398046511104 == 0 {
		goto as
	}
	af = b + 3664
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	H = c3
	aU = fy
at:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		N = aU
		goto y
	}
	goto b
as:
	H = int64(uint64(i)>>43) & 255
	aU = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto at
ap:
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	Fn9878(m, b+3664, b+864, b+848)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dl
	goto d
e:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aF
	goto f
ad:
	if B&ab != ac {
		goto au
	}
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	Fn9060(m, b+3664, b+672, b+656)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dz
	goto g
z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto av
	}
	ag = 0
aw:
	g = ag
	goto ae
av:
	ag = -1
	goto aw
A:
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dt
	Fn9878(m, b+1520, b+640, b+624)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto g
af:
	if j&4398046511104 != 0 {
		ai = b + 3664
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
au:
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dD
	Fn9878(m, b+3664, b+704, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dF
	goto g
ai:
	if base.B2i32(J == 0) != 0 {
		E = 0
		goto B
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dQ
	bQ = Fn10003(m, b+576)
	a = m.M
	E = bQ
	goto B
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aJ+-1) {
		goto ax
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto i
	}
	goto j
aj:
	if aI == 0 {
		goto h
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	bR = Fn10003(m, b+560)
	a = m.M
	if bR != 0 {
		goto i
	}
	goto h
ax:
	if aJ == 0 {
		goto j
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	bS = Fn10003(m, b+544)
	a = m.M
	if bS == 0 {
		goto j
	}
	goto i
k:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aK
	goto l
am:
	if k&4398046511104 != 0 {
		am = b + 3664
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if an != 72 {
		goto ay
	}
	if q != 1 {
		goto n
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto D
	}
	h = base.I32_trunc_sat_f64_u(s)
az:
	if 2147483646 < uint32(h) {
		goto E
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto E
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ap = base.I32_trunc_sat_f64_u(fC)
	G = d + ap
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(b1) <= uint32(h) {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(b2) <= uint32(h) {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+b3+h<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto aA
	}
	L = 1
	O = base.F64_reinterpret_i64(l)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = O
	y = 1
o:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eB
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aQ+-1) {
		goto aB
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto p
	}
q:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eL
	Fn7051(m, b+1440, b+240, b+224, b+208)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
r:
	if y == 0 {
		goto aC
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	Fn9290(m, b+3664, b+160, b+144)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eR
aD:
	t = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	r = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = t
	if 1 < uint64(r+-1) {
		goto aE
	}
	ba = float64(0)
	if base.F64_gt(t, ba)|base.F64_lt(t, ba) != 1 {
		goto s
	}
	A = r
	P = t
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ff
	Fn7047(m, b+3664, b+16, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto C
ao:
	if aO == 0 {
		goto m
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	b0 = Fn10003(m, b+400)
	a = m.M
	if b0 != 0 {
		goto C
	}
	goto m
n:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	Fn9878(m, b+3664, b+352, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ez
	y = base.B2i32(base.I32_wrap_i64(q) == 1)
	goto o
ay:
	if an&-129 != 67 {
		goto n
	}
	if q != 1 {
		goto n
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	Fn9060(m, b+3664, b+384, b+368)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = et
	y = 1
	goto o
D:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aF
	}
	ao = 0
aG:
	h = ao
	goto az
aF:
	ao = -1
	goto aG
E:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = el
	Fn9878(m, b+3664, b+320, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = en
	y = 1
	goto o
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ap)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eg
	Fn9424(m, b+3664, b+288, h)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	L = eh
	O = fE
	goto F
aA:
	if l&4398046511104 == 0 {
		goto aH
	}
	aq = b + 3664
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	K = ef
	a5 = fD
aI:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		O = a5
		goto F
	}
	goto c
aH:
	K = int64(uint64(l)>>43) & 255
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aI
p:
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aR+-1) {
		goto aJ
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto q
	}
	goto r
aB:
	if aQ == 0 {
		goto p
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	b8 = Fn10003(m, b+272)
	a = m.M
	if b8 != 0 {
		goto q
	}
	goto p
aJ:
	if aR == 0 {
		goto r
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	b9 = Fn10003(m, b+256)
	a = m.M
	if b9 == 0 {
		goto r
	}
	goto q
aC:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eV
	Fn9290(m, b+3664, b+192, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eX
	goto aD
s:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	Fn9120(m, b+1408, 2)
	a = m.M
	if ce != 1 {
		goto aK
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	Fn9292(m, b+3664, b+64, b+48, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
aL:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	A = fc
	P = fF
	goto G
aE:
	if r == 0 {
		goto s
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eZ
	cd = Fn10003(m, b+128)
	a = m.M
	if cd != 0 {
		A = r
		P = t
		goto G
	}
	goto s
aK:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	Fn9292(m, b+3664, b+112, b+96, b+80)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto aL
Y:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	goto Z
}
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cy, oE, cz, fG, fH, fI, fJ, oF, cA, fK, fL, fM, fN, oG, cB, fO int64
	var fP, fQ, fR, oH, cC, fS, fT, fU, fV, oI, cD, fW, fX, fY, fZ, oJ int64
	var cE, f0, f1, f2, f3, oK, cF, f4, f5, f6, f7, oL, cG, f8, f9, ga int64
	var gb, oM, cH, gc, gd, ge, gf, oN, gg, oO, oP, bO, bP, oQ, oR, oS int64
	var cI, gh, gi, gj, gk, oT, cJ, gl, gm, gn, gp, oU, cK, gq, gr, gs int64
	var gt, cL, gu, oV, oW, cM, gv, gw, gx, gy, bQ, gz, gA, gB, oX, oY int64
	var cN, gC, gD, gE, gF, oZ, o0, o1, o2, cO, gG, gH, gI, gJ, o3, cP int64
	var gK, gL, gM, gN, o4, cQ, gO, gP, gQ, gR, gS, o5, cR, gT, gU, gV int64
	var gW, gX, bR, W, X, bS, Y, Z, o6, cS, gY, gZ, g0, g1, g2, aw int64
	var bT, g3, cT, o7, cU, cV, cW, o8, cX, cY, q, cZ, g4, r, g5, o9 int64
	var pa, bU, bV, pb, pc, g6, g7, pd, g8, pe, g9, ha, hb, pf, pg, hc int64
	var hd, ph, pi, pj, pk, pl, pm, he, hf, pn, hg, po, hh, hi, pp, pq int64
	var hj, hk, pr, ps, pt, pu, hl, hm, pv, hn, pw, ho, hp, px, py, hq int64
	var hr, pz, pA, pB, pC, hs, ht, pD, hu, pE, hv, hw, hx, pF, pG, hy int64
	var hz, pH, pI, pJ, pK, pL, pM, hA, hB, pN, hC, pO, hD, hE, hF, pP int64
	var pQ, hG, hH, pR, pS, pT, pU, hI, hJ, pV, hK, pW, hL, hM, pX, pY int64
	var pZ, p0, p1, p2, hN, hO, p3, hP, p4, hQ, hR, hS, p5, p6, hT, hU int64
	var p7, p8, p9, qa, hV, hW, qb, hX, qc, hY, hZ, qd, qe, qf, qg, qh int64
	var qi, qj, bW, h0, h1, c0, h2, qk, ql, h3, h4, qm, qn, h5, qo, qp int64
	var h6, h7, qq, qr, qs, qt, qu, qv, qw, qx, h8, qy, qz, h9, ia, qA int64
	var qB, qC, qD, qE, qF, qG, qH, ib, qI, qJ, ic, id, ie, qK, qL, qM int64
	var qN, qO, qP, ig, ih, qQ, ii, qR, ij, ik, qS, qT, qU, qV, bX, c1 int64
	var c2, il, s, im, qW, qX, bY, bZ, in, t, io, qY, qZ, b0, b1, q0 int64
	var q1, q2, q3, ip, iq, q4, q5, ir, q6, is, q7, q8, q9, ra, rb, rc int64
	var L, N, it, iu, iv, iw, ix, u, iy, rd, re, b2, b3, rf, rg, rh int64
	var ri, rj, rk, iz, v, iA, rl, rm, b4, b5, rn, ro, rp, rq, rr, rs int64
	var iB, w, iC, rt, ru, b6, b7, rv, rw, rx, ry, rz, rA, iD, x, iE int64
	var rB, rC, b8, b9, rD, rE, rF, rG, rH, rI, D, E, rJ, rK, rL, rM int64
	var rN, aa, F, i, c3, iF, iG, iH, iI, rO, iJ, iK, G, p, rP, rQ int64
	var rR, rS, rT, rU, ca, y, h, c4, iL, iM, iN, H, ab, O, c5, iO int64
	var iP, rV, c6, rW, c7, ax, ay, iQ, iR, rX, rY, iS, iT, rZ, r0, az int64
	var aA, r1, r2, r3, r4, P, e, f int64
	var r5, b, iU, iV, ac, z, iW, c8, r6, r7, iX, iY, c9, r8, r9, da int32
	var iZ, aB, db, dc, i0, i1, aC, dd, de, sa, sb, i2, i3, df, sc, sd int32
	var dg, i4, aD, dh, di, i5, i6, ad, c, i7, dj, se, sf, i8, i9, dk int32
	var sg, sh, dl, ja, aE, dm, dn, jb, jc, jd, do, si, sj, je, jf, dp int32
	var sk, sl, dq, jg, aF, dr, ds, jh, ji, jj, dt, sm, sn, jk, jl, du int32
	var so, sp, dv, jm, aG, dw, dx, jn, jo, jp, jq, dy, sq, sr, jr, js int32
	var dz, ss, st, dA, jt, aH, dB, dC, ju, jv, jw, dD, su, sv, jx, jy int32
	var dE, sw, sx, dF, jz, aI, dG, dH, jA, jB, jC, dI, sy, sz, jD, jE int32
	var dJ, sA, sB, dK, jF, aJ, dL, dM, jG, jH, jI, dN, sC, sD, jJ, jK int32
	var dO, sE, sF, dP, jL, aK, dQ, dR, jM, jN, jO, cb, jP, sG, sH, sI int32
	var aL, jQ, Q, jR, dS, sJ, sK, jS, jT, dT, sL, sM, dU, jU, aM, dV int32
	var dW, jV, jW, jX, dX, sN, sO, jY, jZ, dY, sP, sQ, dZ, j0, aN, d0 int32
	var d1, j1, j2, j3, d2, sR, sS, j4, j5, d3, sT, sU, d4, j6, aO, d5 int32
	var d6, j7, j8, j9, sV, cc, d7, sW, sX, ka, kb, d8, sY, sZ, d9, kc int32
	var aP, ea, eb, kd, ke, ae, s0, s1, s2, ec, s3, s4, kf, kg, ed, s5 int32
	var s6, ee, kh, aQ, ef, eg, ki, kj, kk, kl, km, cd, eh, s7, s8, ei int32
	var ej, kn, ko, kp, ek, s9, ta, el, kq, aR, em, en, kr, ks, kt, ku int32
	var aS, eo, tb, tc, kv, kw, ep, td, te, eq, kx, aT, er, es, ky, kz int32
	var et, kA, eu, ev, tf, tg, kB, kC, ew, th, ti, ex, kD, aU, ey, ez int32
	var kE, kF, eA, eB, tj, tk, kG, kH, eC, tl, tm, eD, kI, aV, eE, eF int32
	var kJ, kK, eG, kL, kM, kN, kO, kP, kQ, R, eH, ce, cf, cg, kR, kS int32
	var tn, kT, eI, aW, eJ, eK, af, ag, A, ah, I, kU, to, kV, kW, kX int32
	var eL, tp, kY, tq, ai, aj, ak, al, am, eM, tr, ts, kZ, k0, eN, tt int32
	var tu, eO, k1, aX, eP, eQ, k2, k3, S, eR, k4, eS, eT, k5, ch, ci int32
	var cj, tv, k6, k7, eU, eV, eW, eX, tw, eY, eZ, e0, e1, ck, e2, T int32
	var aY, k8, tx, aZ, k9, la, ty, a0, lb, lc, ld, le, lf, tz, a1, lg int32
	var lh, tA, a2, li, lj, lk, ll, lm, tB, a3, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, e3, lA, lB, lC, lD, lE, lF, e4, J int32
	var lG, tC, a4, lH, lI, lJ, lK, lL, e5, tD, a5, lM, lN, tE, a6, lO int32
	var lP, lQ, lR, lS, e6, tF, a7, lT, lU, cl, tG, a8, lV, lW, lX, lY int32
	var cm, lZ, l4, tH, a9, l5, l6, l7, l8, l9, tI, ba, ma, mb, cn, tJ int32
	var bb, mc, md, me, mf, e7, e8, bc, mg, tK, e9, fa, mh, fb, tL, fc int32
	var co, fd, fe, cp, mi, mj, mk, ml, mm, cq, cr, ff, mn, fg, fh, fi int32
	var mo, mp, mq, bd, an, mr, ms, cs, fj, tM, B, mt, mu, ao, mv, ct int32
	var mw, mx, fk, my, mz, fl, mA, mB, mC, tN, tO, mD, mE, mF, d, mG int32
	var be, bf, ap, mH, fm, C, k, U, mI, fn, mJ, mK, mL, mM, mN, tP int32
	var V, fo, mO, cu, mP, fp, cv, mQ, mR, mS, mT, aq, bg, fq, mU, mV int32
	var tQ, cw, fr, mW, mX, tR, mY, mZ, m0, m1, m2, m3, tS, ar, bh, l int32
	var as, m4, tT, bi, m5, m6, m7, m8, fs, m9, ft, tU, bj, na, nb, tV int32
	var nc, bk, nd, ne, fu, nf, fv, tW, bl, ng, nh, tX, ni, bm, nj, nk int32
	var cx, nl, fw, tY, bn, nm, nn, tZ, no, bo, np, t0, bp, nq, nr, ns int32
	var nt, nu, bq, nv, nw, t1, K, nx, n, ny, nz, nA, nB, br, t2, bs int32
	var nC, nD, o, nE, nF, nG, nH, bt, t3, bu, nI, nJ, t4, nK, bv, nL int32
	var t5, nM, bw, nN, t6, nO, bx, nP, fx, nQ, t7, by, nR, nS, t8, nT int32
	var bz, nU, t9, bA, nV, nW, ua, nX, bB, nY, ub, bC, nZ, n0, uc, n1 int32
	var bD, n2, ud, bE, n3, n4, ue, n5, bF, n6, uf, n7, bG, n8, ug, n9 int32
	var bH, oa, ob, oc, od, oe, at, fy, uh, of, ui, og, bI, oh, uj, oi int32
	var bJ, oj, ok, ol, om, on, au, oo, op, oq, or, os, ot, av, bK, uk int32
	var fz, fA, j, ou, ul, g, ov, ow, ox, oy, bL, um, fB, fC, fD int32
	var fE, oz, oA, bM, fF, oB, oC, bN, oD float64
	_ = uh
	cy = 0
	r5 = m.G0
	b = r5 - 9088
	m.G0 = b
	switch l2 {
	case 0:
		ac = -149
		z = 24
		iW = 0
		goto i
	case 1:
		goto ar
	case 2:
		goto as
	default:
		e = cy
		f = cy
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	m.G0 = b + 9088
	return
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c8 == r6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c8 + 1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	aC = r7
au:
	if uint32(aC+-9) < 5 {
		goto i
	}
	switch aC + -32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto av
	}
	ad = aC
	c = 1
G:
	i7 = ad & -33
	if i7 != 73 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dj == se {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj + 1
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	jd = sf
ay:
	if jd&-33 != 78 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	si = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if do == si {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = do + 1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	jj = sj
aA:
	if jj&-33 != 70 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dt == sm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dt + 1
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	jp = sn
aC:
	jq = jp & -33
	if jq != 73 {
		jP = -3
		goto aD
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy == sq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	jw = sr
aF:
	if jw&-33 == 78 {
		goto aG
	}
	cb = -4
p:
	if l3 == 0 {
		goto e
	}
	jP = cb
aD:
	oN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oN < 0 {
		goto j
	}
	sG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sG + -1
	if l3 == 0 {
		goto j
	}
	if jq != 73 {
		goto j
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sH + jP + 3
j:
	sI = m.G0
	aL = sI - 16
	m.G0 = aL
	jQ = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(c), math.Float32frombits(uint32(0x7f800000))))
	Q = jQ & 2147483647
	if 2130706431 < uint32(Q+-8388608) {
		goto aH
	}
	bO = base.I64_extend_i32_u(Q)<<25 + 4575657221408423936
	bP = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO | base.I64_extend_i32_u(jQ&-2147483648)<<32
	m.G0 = aL + 16
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	oR = *(*int64)(unsafe.Add(a, uint32(b)))
	e = oR
	f = oQ
	goto a
H:
	ac = iU
	z = iV
	iW = 1
	goto i
as:
	iU = -16494
	iV = 113
	goto H
ar:
	iU = -1074
	iV = 53
	goto H
av:
	if aC == 45 {
		goto aI
	}
	dd = 1
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if de == sa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = de + 1
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ad = sb
	c = dd
	goto G
at:
	oE = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cz = oE + base.I64_extend_i32_s(iX-iY)
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fG == 0 {
		goto aL
	}
	if fG <= cz {
		da = iX
		iZ = iY
		goto aM
	}
aL:
	c9 = Fn9845(m, l1)
	a = m.M
	if -1 < c9 {
		goto aN
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	da = r8
	iZ = r9
aM:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = da
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cz + base.I64_extend_i32_s(iZ-da)
	i1 = -1
aO:
	aC = i1
	goto au
aN:
	fH = cz + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fI == 0 {
		dc = db
		goto I
	}
	fJ = fI - fH
	if base.I64_extend_i32_s(db-aB) <= fJ {
		dc = db
		goto I
	}
	dc = aB + base.I32_wrap_i64(fJ)
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fH + base.I64_extend_i32_s(i0-aB)
	if uint32(i0) < uint32(aB) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(aB+-1))) = uint8(c9)
aP:
	i1 = c9
	goto aO
aI:
	dd = -1
	goto aJ
aK:
	oF = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cA = oF + base.I64_extend_i32_s(i2-i3)
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fK == 0 {
		goto aQ
	}
	if fK <= cA {
		dg = i2
		i4 = i3
		goto aR
	}
aQ:
	df = Fn9845(m, l1)
	a = m.M
	if -1 < df {
		goto aS
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dg = sc
	i4 = sd
aR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dg
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cA + base.I64_extend_i32_s(i4-dg)
	i6 = -1
aT:
	ad = i6
	c = dd
	goto G
aS:
	fL = cA + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fM == 0 {
		di = dh
		goto J
	}
	fN = fM - fL
	if base.I64_extend_i32_s(dh-aD) <= fN {
		di = dh
		goto J
	}
	di = aD + base.I32_wrap_i64(fN)
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = di
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fL + base.I64_extend_i32_s(i5-aD)
	if uint32(i5) < uint32(aD) {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(aD+-1))) = uint8(df)
aU:
	i6 = df
	goto aT
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	um = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(um - fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		fD = fC
		goto K
	}
	if base.I64_extend_i32_s(fC-fB) <= P {
		fD = fC
		goto K
	}
	fD = fB + base.I32_wrap_i64(P)
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fD
	e = P
	f = 0
	goto a
aV:
	if ad != 48 {
		goto aW
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec == s3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	kk = s4
aY:
	if kk&-33 != 88 {
		goto aZ
	}
	Fn9851(m, b+16, l1, z, ac, c, l3)
	a = m.M
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = o0
	f = oZ
	goto a
e:
	gB = 0
	oX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oX < gB {
		goto a0
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s2 + -1
a0:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	P = gB
	goto r
aw:
	if i7 != 78 {
		goto aV
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dS == sJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dS + 1
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jX = sK
a2:
	if jX&-33 != 65 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dX == sN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dX + 1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	j3 = sO
a4:
	if j3&-33 != 78 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d2 == sR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d2 + 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	j9 = sS
a6:
	if j9 != 40 {
		goto a7
	}
	cc = 1
a8:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d7 == sW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d7 + 1
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ae = sX
ba:
	if uint32(ae+-48) < 10 {
		goto s
	}
	if uint32(ae+-65) < 26 {
		goto s
	}
	if ae == 95 {
		goto s
	}
	if 26 <= uint32(ae+-97) {
		goto bb
	}
s:
	cc = cc + 1
	goto a8
ax:
	oG = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cB = oG + base.I64_extend_i32_s(i8-i9)
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fO == 0 {
		goto bc
	}
	if fO <= cB {
		dl = i8
		ja = i9
		goto bd
	}
bc:
	dk = Fn9845(m, l1)
	a = m.M
	if -1 < dk {
		goto be
	}
	sg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dl = sg
	ja = sh
bd:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dl
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cB + base.I64_extend_i32_s(ja-dl)
	jc = -1
bf:
	jd = jc
	goto ay
be:
	fP = cB + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fQ == 0 {
		dn = dm
		goto L
	}
	fR = fQ - fP
	if base.I64_extend_i32_s(dm-aE) <= fR {
		dn = dm
		goto L
	}
	dn = aE + base.I32_wrap_i64(fR)
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dn
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fP + base.I64_extend_i32_s(jb-aE)
	if uint32(jb) < uint32(aE) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(aE+-1))) = uint8(dk)
bg:
	jc = dk
	goto bf
az:
	oH = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	je = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cC = oH + base.I64_extend_i32_s(je-jf)
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto bh
	}
	if fS <= cC {
		dq = je
		jg = jf
		goto bi
	}
bh:
	dp = Fn9845(m, l1)
	a = m.M
	if -1 < dp {
		goto bj
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dq = sk
	jg = sl
bi:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cC + base.I64_extend_i32_s(jg-dq)
	ji = -1
bk:
	jj = ji
	goto aA
bj:
	fT = cC + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fU == 0 {
		ds = dr
		goto M
	}
	fV = fU - fT
	if base.I64_extend_i32_s(dr-aF) <= fV {
		ds = dr
		goto M
	}
	ds = aF + base.I32_wrap_i64(fV)
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ds
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fT + base.I64_extend_i32_s(jh-aF)
	if uint32(jh) < uint32(aF) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(aF+-1))) = uint8(dp)
bl:
	ji = dp
	goto bk
aB:
	oI = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cD = oI + base.I64_extend_i32_s(jk-jl)
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fW == 0 {
		goto bm
	}
	if fW <= cD {
		dv = jk
		jm = jl
		goto bn
	}
bm:
	du = Fn9845(m, l1)
	a = m.M
	if -1 < du {
		goto bo
	}
	so = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = so
	jm = sp
bn:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dv
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cD + base.I64_extend_i32_s(jm-dv)
	jo = -1
bp:
	jp = jo
	goto aC
bo:
	fX = cD + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fY == 0 {
		dx = dw
		goto N
	}
	fZ = fY - fX
	if base.I64_extend_i32_s(dw-aG) <= fZ {
		dx = dw
		goto N
	}
	dx = aG + base.I32_wrap_i64(fZ)
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dx
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fX + base.I64_extend_i32_s(jn-aG)
	if uint32(jn) < uint32(aG) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+-1))) = uint8(du)
bq:
	jo = du
	goto bp
aE:
	oJ = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	js = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cE = oJ + base.I64_extend_i32_s(jr-js)
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f0 == 0 {
		goto br
	}
	if f0 <= cE {
		dA = jr
		jt = js
		goto bs
	}
br:
	dz = Fn9845(m, l1)
	a = m.M
	if -1 < dz {
		goto bt
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	st = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dA = ss
	jt = st
bs:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dA
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cE + base.I64_extend_i32_s(jt-dA)
	jv = -1
bu:
	jw = jv
	goto aF
bt:
	f1 = cE + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f2 == 0 {
		dC = dB
		goto O
	}
	f3 = f2 - f1
	if base.I64_extend_i32_s(dB-aH) <= f3 {
		dC = dB
		goto O
	}
	dC = aH + base.I32_wrap_i64(f3)
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dC
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f1 + base.I64_extend_i32_s(ju-aH)
	if uint32(ju) < uint32(aH) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(aH+-1))) = uint8(dz)
bv:
	jv = dz
	goto bu
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	su = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD == su {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	jC = sv
bx:
	if jC&-33 == 73 {
		goto by
	}
	cb = -5
	goto p
bw:
	oK = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cF = oK + base.I64_extend_i32_s(jx-jy)
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f4 == 0 {
		goto bz
	}
	if f4 <= cF {
		dF = jx
		jz = jy
		goto bA
	}
bz:
	dE = Fn9845(m, l1)
	a = m.M
	if -1 < dE {
		goto bB
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dF = sw
	jz = sx
bA:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dF
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cF + base.I64_extend_i32_s(jz-dF)
	jB = -1
bC:
	jC = jB
	goto bx
bB:
	f5 = cF + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f6 == 0 {
		dH = dG
		goto P
	}
	f7 = f6 - f5
	if base.I64_extend_i32_s(dG-aI) <= f7 {
		dH = dG
		goto P
	}
	dH = aI + base.I32_wrap_i64(f7)
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dH
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f5 + base.I64_extend_i32_s(jA-aI)
	if uint32(jA) < uint32(aI) {
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(aI+-1))) = uint8(dE)
bD:
	jB = dE
	goto bC
by:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI == sy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	jI = sz
bF:
	if jI&-33 == 84 {
		goto bG
	}
	cb = -6
	goto p
bE:
	oL = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cG = oL + base.I64_extend_i32_s(jD-jE)
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f8 == 0 {
		goto bH
	}
	if f8 <= cG {
		dK = jD
		jF = jE
		goto bI
	}
bH:
	dJ = Fn9845(m, l1)
	a = m.M
	if -1 < dJ {
		goto bJ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dK = sA
	jF = sB
bI:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dK
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cG + base.I64_extend_i32_s(jF-dK)
	jH = -1
bK:
	jI = jH
	goto bF
bJ:
	f9 = cG + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ga == 0 {
		dM = dL
		goto Q
	}
	gb = ga - f9
	if base.I64_extend_i32_s(dL-aJ) <= gb {
		dM = dL
		goto Q
	}
	dM = aJ + base.I32_wrap_i64(gb)
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dM
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f9 + base.I64_extend_i32_s(jG-aJ)
	if uint32(jG) < uint32(aJ) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(aJ+-1))) = uint8(dJ)
bL:
	jH = dJ
	goto bK
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN == sC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	jO = sD
bN:
	if jO&-33 == 89 {
		goto j
	}
	cb = -7
	goto p
bM:
	oM = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cH = oM + base.I64_extend_i32_s(jJ-jK)
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gc == 0 {
		goto bO
	}
	if gc <= cH {
		dP = jJ
		jL = jK
		goto bP
	}
bO:
	dO = Fn9845(m, l1)
	a = m.M
	if -1 < dO {
		goto bQ
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dP = sE
	jL = sF
bP:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dP
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cH + base.I64_extend_i32_s(jL-dP)
	jN = -1
bR:
	jO = jN
	goto bN
bQ:
	gd = cH + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ge == 0 {
		dR = dQ
		goto R
	}
	gf = ge - gd
	if base.I64_extend_i32_s(dQ-aK) <= gf {
		dR = dQ
		goto R
	}
	dR = aK + base.I32_wrap_i64(gf)
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dR
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gd + base.I64_extend_i32_s(jM-aK)
	if uint32(jM) < uint32(aK) {
		goto bS
	}
	*(*uint8)(unsafe.Add(a, uint32(aK+-1))) = uint8(dO)
bS:
	jN = dO
	goto bR
aH:
	if !(uint32(Q) < 2139095040) {
		bO = base.I64_extend_i32_u(Q)<<25 | 9223090561878065152
		bP = 0
		goto q
	}
	if Q == 0 {
		gg = 0
		bO = gg
		bP = gg
		goto q
	}
	jR = (base.I32_clz(Q) + 56) & 63
	Fn17984(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
	a = m.M
	oO = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	oP = *(*int64)(unsafe.Add(a, uint32(aL)))
	bO = oO ^ 281474976710656 | base.I64_extend_i32_u(16257-jR)<<48
	bP = oP
	goto q
a1:
	oS = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cI = oS + base.I64_extend_i32_s(jS-jT)
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto bT
	}
	if gh <= cI {
		dU = jS
		jU = jT
		goto bU
	}
bT:
	dT = Fn9845(m, l1)
	a = m.M
	if -1 < dT {
		goto bV
	}
	sL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dU = sL
	jU = sM
bU:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dU
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cI + base.I64_extend_i32_s(jU-dU)
	jW = -1
bW:
	jX = jW
	goto a2
bV:
	gi = cI + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gj == 0 {
		dW = dV
		goto S
	}
	gk = gj - gi
	if base.I64_extend_i32_s(dV-aM) <= gk {
		dW = dV
		goto S
	}
	dW = aM + base.I32_wrap_i64(gk)
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dW
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gi + base.I64_extend_i32_s(jV-aM)
	if uint32(jV) < uint32(aM) {
		goto bX
	}
	*(*uint8)(unsafe.Add(a, uint32(aM+-1))) = uint8(dT)
bX:
	jW = dT
	goto bW
a3:
	oT = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cJ = oT + base.I64_extend_i32_s(jY-jZ)
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gl == 0 {
		goto bY
	}
	if gl <= cJ {
		dZ = jY
		j0 = jZ
		goto bZ
	}
bY:
	dY = Fn9845(m, l1)
	a = m.M
	if -1 < dY {
		goto b0
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dZ = sP
	j0 = sQ
bZ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dZ
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cJ + base.I64_extend_i32_s(j0-dZ)
	j2 = -1
b1:
	j3 = j2
	goto a4
b0:
	gm = cJ + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gn == 0 {
		d1 = d0
		goto T
	}
	gp = gn - gm
	if base.I64_extend_i32_s(d0-aN) <= gp {
		d1 = d0
		goto T
	}
	d1 = aN + base.I32_wrap_i64(gp)
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d1
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gm + base.I64_extend_i32_s(j1-aN)
	if uint32(j1) < uint32(aN) {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(aN+-1))) = uint8(dY)
b2:
	j2 = dY
	goto b1
a5:
	oU = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cK = oU + base.I64_extend_i32_s(j4-j5)
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gq == 0 {
		goto b3
	}
	if gq <= cK {
		d4 = j4
		j6 = j5
		goto b4
	}
b3:
	d3 = Fn9845(m, l1)
	a = m.M
	if -1 < d3 {
		goto b5
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d4 = sT
	j6 = sU
b4:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d4
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cK + base.I64_extend_i32_s(j6-d4)
	j8 = -1
b6:
	j9 = j8
	goto a6
b5:
	gr = cK + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gs == 0 {
		d6 = d5
		goto U
	}
	gt = gs - gr
	if base.I64_extend_i32_s(d5-aO) <= gt {
		d6 = d5
		goto U
	}
	d6 = aO + base.I32_wrap_i64(gt)
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d6
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gr + base.I64_extend_i32_s(j7-aO)
	if uint32(j7) < uint32(aO) {
		goto b7
	}
	*(*uint8)(unsafe.Add(a, uint32(aO+-1))) = uint8(d3)
b7:
	j8 = d3
	goto b6
a7:
	cL = 0
	gu = 9223231299366420480
	oV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oV < cL {
		e = cL
		f = gu
		goto a
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sV + -1
	e = cL
	f = gu
	goto a
bb:
	bQ = 9223231299366420480
	if ae == 41 {
		e = cy
		f = bQ
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gz < 0 {
		goto b8
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s0 + -1
b8:
	if l3 == 0 {
		goto b9
	}
	if cc != 0 {
		goto ca
	}
	e = 0
	f = bQ
	goto a
a9:
	oW = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cM = oW + base.I64_extend_i32_s(ka-kb)
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv == 0 {
		goto cb
	}
	if gv <= cM {
		d9 = ka
		kc = kb
		goto cc
	}
cb:
	d8 = Fn9845(m, l1)
	a = m.M
	if -1 < d8 {
		goto cd
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d9 = sY
	kc = sZ
cc:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d9
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cM + base.I64_extend_i32_s(kc-d9)
	ke = -1
ce:
	ae = ke
	goto ba
cd:
	gw = cM + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gx == 0 {
		eb = ea
		goto V
	}
	gy = gx - gw
	if base.I64_extend_i32_s(ea-aP) <= gy {
		eb = ea
		goto V
	}
	eb = aP + base.I32_wrap_i64(gy)
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eb
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gw + base.I64_extend_i32_s(kd-aP)
	if uint32(kd) < uint32(aP) {
		goto cf
	}
	*(*uint8)(unsafe.Add(a, uint32(aP+-1))) = uint8(d8)
cf:
	ke = d8
	goto ce
b9:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	P = 0
	goto r
ca:
	gA = 0
	if !(gA <= gz) {
		e = 0
		f = bQ
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s1 - cc
	e = gA
	f = bQ
	goto a
t:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = kR
	kS = R + -48
	tn = base.B2i32(R == 46)
	if R == 46 {
		goto W
	}
	if uint32(kS) <= 9 {
		goto W
	}
	kT = 0
	eS = R
	g2 = bR
	aw = 0
	eT = ce
	k5 = cg
	ch = kR
	ci = kT
	cj = kT
cg:
	if k5 != 0 {
		goto ch
	}
	bT = aw
ci:
	if eT == 0 {
		goto X
	}
	if eS&-33 != 69 {
		goto X
	}
	g3 = Fn9852(m, l1, l3)
	a = m.M
	if g3 != int64(-9223372036854775807-1) {
		cU = g3
		goto Y
	}
	if l3 == 0 {
		goto Z
	}
	cT = 0
	o7 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o7 < cT {
		cU = cT
		goto Y
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tv + -1
	cU = cT
Y:
	q = cU + bT
	cZ = aw
	ck = ch
	e2 = ci
	T = cj
cj:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+896))
	if aY != 0 {
		goto ck
	}
	k8 = b + 32
	tx = m.G0
	aZ = tx - 16
	m.G0 = aZ
	g4 = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(c)))
	r = g4 & 9223372036854775807
	if 9214364837600034815 < uint64(r+-4503599627370496) {
		goto cl
	}
	bU = int64(uint64(r)>>4) + 4323455642275676160
	bV = r << 60
u:
	*(*int64)(unsafe.Add(a, uint32(k8))) = bV
	*(*int64)(unsafe.Add(a, uint32(k8)+8)) = bU | g4&int64(-9223372036854775807-1)
	m.G0 = aZ + 16
	pb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = pc
	f = pb
	goto a
aa:
	R = kM
	bR = 0
	eH = kN
	ce = kO
	cf = kP
	cg = kQ
	goto t
ab:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ev == tf {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ev + 1
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	eA = tg
cn:
	if eA == 48 {
		goto co
	}
	kM = eA
	kN = et
	kO = kA
	kP = eu
	kQ = 1
	goto aa
ac:
	ku = eh - z
	aS = kt
ad:
	if aS == 48 {
		goto cp
	}
	if aS != 46 {
		goto cq
	}
	et = eh
	kA = 1
	eu = ku
	goto ab
cr:
	o2 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cO = o2 + base.I64_extend_i32_s(ko-kp)
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gG == 0 {
		goto cs
	}
	if gG <= cO {
		el = ko
		kq = kp
		goto ct
	}
cs:
	ek = Fn9845(m, l1)
	a = m.M
	if -1 < ek {
		goto cu
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = s9
	kq = ta
ct:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = el
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cO + base.I64_extend_i32_s(kq-el)
	ks = -1
cv:
	kt = ks
	goto ac
aW:
	ei = 0
	ej = ei - ac
	kn = ej - z
	if ad == 46 {
		et = ej
		kA = ei
		eu = kn
		goto ab
	}
	R = ad
	bR = 0
	eH = ej
	ce = ei
	cf = kn
	cg = 0
	goto t
aX:
	oY = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cN = oY + base.I64_extend_i32_s(kf-kg)
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gC == 0 {
		goto cw
	}
	if gC <= cN {
		ee = kf
		kh = kg
		goto cx
	}
cw:
	ed = Fn9845(m, l1)
	a = m.M
	if -1 < ed {
		goto cy
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ee = s5
	kh = s6
cx:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ee
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cN + base.I64_extend_i32_s(kh-ee)
	kj = -1
cz:
	kk = kj
	goto aY
cy:
	gD = cN + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gE == 0 {
		eg = ef
		goto ae
	}
	gF = gE - gD
	if base.I64_extend_i32_s(ef-aQ) <= gF {
		eg = ef
		goto ae
	}
	eg = aQ + base.I32_wrap_i64(gF)
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eg
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gD + base.I64_extend_i32_s(ki-aQ)
	if uint32(ki) < uint32(aQ) {
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ+-1))) = uint8(ed)
cA:
	kj = ed
	goto cz
aZ:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o1 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o1 < 0 {
		cd = kl
		goto cB
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = km
	cd = km
cB:
	eh = 0 - ac
	s7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cd == s7 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cd + 1
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	kt = s8
	goto ac
cu:
	gH = cO + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gI == 0 {
		en = em
		goto af
	}
	gJ = gI - gH
	if base.I64_extend_i32_s(em-aR) <= gJ {
		en = em
		goto af
	}
	en = aR + base.I32_wrap_i64(gJ)
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = en
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gH + base.I64_extend_i32_s(kr-aR)
	if uint32(kr) < uint32(aR) {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(aR+-1))) = uint8(ek)
cC:
	ks = ek
	goto cv
cq:
	kM = aS
	kN = eh
	kO = 1
	kP = ku
	kQ = 0
	goto aa
cp:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eo != tb {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eo + 1
		tc = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
		aS = tc
		goto ad
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cP = o3 + base.I64_extend_i32_s(kv-kw)
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gK == 0 {
		goto cD
	}
	if gK <= cP {
		eq = kv
		kx = kw
		goto cE
	}
cD:
	ep = Fn9845(m, l1)
	a = m.M
	if -1 < ep {
		goto cF
	}
	td = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	te = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eq = td
	kx = te
cE:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cP + base.I64_extend_i32_s(kx-eq)
	kz = -1
cG:
	aS = kz
	goto ad
cF:
	gL = cP + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gM == 0 {
		es = er
		goto ag
	}
	gN = gM - gL
	if base.I64_extend_i32_s(er-aT) <= gN {
		es = er
		goto ag
	}
	es = aT + base.I32_wrap_i64(gN)
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = es
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gL + base.I64_extend_i32_s(ky-aT)
	if uint32(ky) < uint32(aT) {
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(aT+-1))) = uint8(ep)
cH:
	kz = ep
	goto cG
cm:
	o4 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cQ = o4 + base.I64_extend_i32_s(kB-kC)
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gO == 0 {
		goto cI
	}
	if gO <= cQ {
		ex = kB
		kD = kC
		goto cJ
	}
cI:
	ew = Fn9845(m, l1)
	a = m.M
	if -1 < ew {
		goto cK
	}
	th = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ex = th
	kD = ti
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ex
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cQ + base.I64_extend_i32_s(kD-ex)
	kF = -1
cL:
	eA = kF
	goto cn
cK:
	gP = cQ + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gQ == 0 {
		ez = ey
		goto ah
	}
	gR = gQ - gP
	if base.I64_extend_i32_s(ey-aU) <= gR {
		ez = ey
		goto ah
	}
	ez = aU + base.I32_wrap_i64(gR)
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ez
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gP + base.I64_extend_i32_s(kE-aU)
	if uint32(kE) < uint32(aU) {
		goto cM
	}
	*(*uint8)(unsafe.Add(a, uint32(aU+-1))) = uint8(ew)
cM:
	kF = ew
	goto cL
co:
	gS = 0
cN:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eB == tj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eB + 1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eG = tk
cP:
	gX = gS + -1
	if eG == 48 {
		gS = gX
		goto cN
	}
	kL = 1
	R = eG
	bR = gX
	eH = et
	ce = kL
	cf = eu
	cg = kL
	goto t
cO:
	o5 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cR = o5 + base.I64_extend_i32_s(kG-kH)
	gT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gT == 0 {
		goto cQ
	}
	if gT <= cR {
		eD = kG
		kI = kH
		goto cR
	}
cQ:
	eC = Fn9845(m, l1)
	a = m.M
	if -1 < eC {
		goto cS
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eD = tl
	kI = tm
cR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eD
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cR + base.I64_extend_i32_s(kI-eD)
	kK = -1
cT:
	eG = kK
	goto cP
cS:
	gU = cR + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gV == 0 {
		eF = eE
		goto ai
	}
	gW = gV - gU
	if base.I64_extend_i32_s(eE-aV) <= gW {
		eF = eE
		goto ai
	}
	eF = aV + base.I32_wrap_i64(gW)
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eF
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gU + base.I64_extend_i32_s(kJ-aV)
	if uint32(kJ) < uint32(aV) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aV+-1))) = uint8(eC)
cU:
	kK = eC
	goto cT
Z:
	P = 0
	goto r
v:
	if eY == 0 {
		q = cX
		cZ = cY
		ck = eZ
		e2 = e0
		T = e1
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	goto Z
aj:
	o8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o8 < 0 {
		cX = cV
		cY = cW
		eY = eU
		eZ = eV
		e0 = eW
		e1 = eX
		goto v
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tw + -1
	cX = cV
	cY = cW
	eY = eU
	eZ = eV
	e0 = eW
	e1 = eX
	goto v
W:
	eI = 0
	aW = R
	W = bR
	X = 0
	eJ = tn
	eK = kS
	af = ce
	ag = cg
	A = eI
	ah = eI
	I = eI
ak:
	if eJ&1 == 0 {
		goto cV
	}
	if ag != 0 {
		goto cW
	}
	Y = X
	Z = X
	ai = af
	aj = 1
	ak = A
	al = ah
	am = I
w:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eM == tr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eM + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	S = ts
cY:
	eR = S + -48
	k4 = base.B2i32(S == 46)
	if S == 46 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	if uint32(eR) < 10 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	eS = S
	g2 = Y
	aw = Z
	eT = ai
	k5 = aj
	ch = ak
	ci = al
	cj = am
	goto cg
cV:
	bS = X + 1
	if 2044 < A {
		goto cZ
	}
	kU = b + 896 + A<<2
	if I == 0 {
		kV = eK
		goto c0
	}
	to = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = aW + to*10 + -48
c0:
	if aW == 48 {
		goto c1
	}
	kW = base.I32_wrap_i64(bS)
c2:
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	kX = 1
	eL = I + kX
	tp = base.B2i32(eL == 9)
	if eL == 9 {
		goto c3
	}
	kY = eL
c4:
	Y = W
	Z = bS
	ai = kX
	aj = ag
	ak = A + tp
	al = kW
	am = kY
	goto w
cW:
	cV = W
	cW = X
	eU = base.B2i32(af == 0)
	eV = A
	eW = ah
	eX = I
	goto aj
cZ:
	if aW == 48 {
		Y = W
		Z = bS
		ai = af
		aj = ag
		ak = A
		al = ah
		am = I
		goto w
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = tq | 1
	Y = W
	Z = bS
	ai = af
	aj = ag
	ak = A
	al = 18396
	am = I
	goto w
c1:
	kW = ah
	goto c2
c3:
	kY = 0
	goto c4
cX:
	o6 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cS = o6 + base.I64_extend_i32_s(kZ-k0)
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gY == 0 {
		goto c5
	}
	if gY <= cS {
		eO = kZ
		k1 = k0
		goto c6
	}
c5:
	eN = Fn9845(m, l1)
	a = m.M
	if -1 < eN {
		goto c7
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eO = tt
	k1 = tu
c6:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eO
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cS + base.I64_extend_i32_s(k1-eO)
	k3 = -1
c8:
	S = k3
	goto cY
c7:
	gZ = cS + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		eQ = eP
		goto al
	}
	g1 = g0 - gZ
	if base.I64_extend_i32_s(eP-aX) <= g1 {
		eQ = eP
		goto al
	}
	eQ = aX + base.I32_wrap_i64(g1)
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eQ
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gZ + base.I64_extend_i32_s(k2-aX)
	if uint32(k2) < uint32(aX) {
		goto c9
	}
	*(*uint8)(unsafe.Add(a, uint32(aX+-1))) = uint8(eN)
c9:
	k3 = eN
	goto c8
ch:
	bT = g2
	goto ci
X:
	k6 = 0
	k7 = base.B2i32(eT == k6)
	if eS < k6 {
		cX = bT
		cY = aw
		eY = k7
		eZ = ch
		e0 = ci
		e1 = cj
		goto v
	}
	cV = bT
	cW = aw
	eU = k7
	eV = ch
	eW = ci
	eX = cj
	goto aj
ck:
	if 9 < cZ {
		goto x
	}
	if q != cZ {
		goto x
	}
	if iW|base.B2i32(int32(uint32(aY)>>(uint(z)%32)) == 0) != 1 {
		goto x
	}
	la = b + 80
	ty = m.G0
	a0 = ty - 16
	m.G0 = a0
	if c != 0 {
		goto da
	}
	g6 = 0
	g9 = g6
	ha = g6
db:
	*(*int64)(unsafe.Add(a, uint32(la))) = g9
	*(*int64)(unsafe.Add(a, uint32(la)+8)) = ha
	m.G0 = a0 + 16
	lf = b + 64
	tz = m.G0
	a1 = tz - 16
	m.G0 = a1
	if aY != 0 {
		goto dc
	}
	hb = 0
	hc = hb
	hd = hb
dd:
	*(*int64)(unsafe.Add(a, uint32(lf))) = hc
	*(*int64)(unsafe.Add(a, uint32(lf)+8)) = hd
	m.G0 = a1 + 16
	ph = *(*int64)(unsafe.Add(a, uint32(b)+80))
	pi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	pk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Fn17967(m, b+48, ph, pi, pj, pk)
	a = m.M
	pl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	pm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	e = pm
	f = pl
	goto a
cl:
	if !(uint64(r) < 9218868437227405312) {
		bU = int64(uint64(r)>>4) | 9223090561878065152
		bV = r << 60
		goto u
	}
	if base.B2i32(r == 0) != 0 {
		g5 = 0
		bU = g5
		bV = g5
		goto u
	}
	k9 = base.I32_wrap_i64(base.I64_clz(r))
	Fn17984(m, aZ, r, 0, k9+49)
	a = m.M
	o9 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	pa = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bU = base.I64_extend_i32_u(15361-(k9+117)&127)<<48 | (o9 ^ 281474976710656)
	bV = pa
	goto u
x:
	if q <= base.I64_extend_i32_u(int32(uint32(eH)>>1)) {
		goto de
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	lh = b + 128
	tA = m.G0
	a2 = tA - 16
	m.G0 = a2
	if c != 0 {
		goto df
	}
	he = 0
	hh = he
	hi = he
dg:
	*(*int64)(unsafe.Add(a, uint32(lh))) = hh
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = hi
	m.G0 = a2 + 16
	pp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	pq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hj = -1
	hk = 9223090561878065151
	Fn17967(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn17967(m, b+96, pr, ps, hj, hk)
	a = m.M
	pt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	pu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	e = pu
	f = pt
	goto a
da:
	lb = 31
	lc = c >> (uint(lb) % 32)
	ld = c ^ lc - lc
	g7 = 0
	le = base.I32_clz(ld) ^ lb
	Fn17984(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
	a = m.M
	pd = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if c < 0 {
		goto dh
	}
	g8 = g7
di:
	pe = *(*int64)(unsafe.Add(a, uint32(a0)))
	g9 = pe
	ha = base.I64_extend_i32_u(le)<<48 + (pd ^ 281474976710656) + 4611404543450677248 | g8
	goto db
dh:
	g8 = int64(-9223372036854775807 - 1)
	goto di
dc:
	lg = base.I32_clz(aY) ^ 31
	Fn17984(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
	a = m.M
	pf = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	pg = *(*int64)(unsafe.Add(a, uint32(a1)))
	hc = pg
	hd = base.I64_extend_i32_u(lg)<<48 + (pf ^ 281474976710656) + 4611404543450677248
	goto dd
de:
	if base.I64_extend_i32_s(ac+-226) <= q {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	lm = b + 176
	tB = m.G0
	a3 = tB - 16
	m.G0 = a3
	if c != 0 {
		goto dk
	}
	hl = 0
	ho = hl
	hp = hl
dl:
	*(*int64)(unsafe.Add(a, uint32(lm))) = ho
	*(*int64)(unsafe.Add(a, uint32(lm)+8)) = hp
	m.G0 = a3 + 16
	px = *(*int64)(unsafe.Add(a, uint32(b)+176))
	py = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hq = 0
	hr = 281474976710656
	Fn17967(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn17967(m, b+144, pz, pA, hq, hr)
	a = m.M
	pB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	pC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	e = pC
	f = pB
	goto a
df:
	li = 31
	lj = c >> (uint(li) % 32)
	lk = c ^ lj - lj
	hf = 0
	ll = base.I32_clz(lk) ^ li
	Fn17984(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
	a = m.M
	pn = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if c < 0 {
		goto dm
	}
	hg = hf
dn:
	po = *(*int64)(unsafe.Add(a, uint32(a2)))
	hh = po
	hi = base.I64_extend_i32_u(ll)<<48 + (pn ^ 281474976710656) + 4611404543450677248 | hg
	goto dg
dm:
	hg = int64(-9223372036854775807 - 1)
	goto dn
dj:
	if T == 0 {
		e4 = ck
		goto do
	}
	if 8 < T {
		goto dp
	}
	lr = b + 896 + ck<<2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = (1 - T) & 7
	if lt != 0 {
		goto dq
	}
	e3 = ls
	lA = T
dr:
	if uint32(T+-2) < 7 {
		lF = e3
		goto ds
	}
	lB = e3
	lC = lA + -9
dt:
	lD = lB * 100000000
	lE = lC + 8
	if lE != 0 {
		lB = lD
		lC = lE
		goto dt
	}
	lF = lD
ds:
	*(*int32)(unsafe.Add(a, uint32(lr))) = lF
dp:
	e4 = ck + 1
do:
	J = base.I32_wrap_i64(q)
	if 9 <= e2 {
		goto k
	}
	if 17 < q {
		goto k
	}
	if J < e2 {
		goto k
	}
	if q != 9 {
		goto du
	}
	lG = b + 224
	tC = m.G0
	a4 = tC - 16
	m.G0 = a4
	if c != 0 {
		goto dv
	}
	hs = 0
	hv = hs
	hw = hs
dw:
	*(*int64)(unsafe.Add(a, uint32(lG))) = hv
	*(*int64)(unsafe.Add(a, uint32(lG)+8)) = hw
	m.G0 = a4 + 16
	lL = b + 208
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tD = m.G0
	a5 = tD - 16
	m.G0 = a5
	if e5 != 0 {
		goto dx
	}
	hx = 0
	hy = hx
	hz = hx
dy:
	*(*int64)(unsafe.Add(a, uint32(lL))) = hy
	*(*int64)(unsafe.Add(a, uint32(lL)+8)) = hz
	m.G0 = a5 + 16
	pH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	pI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	pK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn17967(m, b+192, pH, pI, pJ, pK)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	e = pM
	f = pL
	goto a
dk:
	ln = 31
	lo = c >> (uint(ln) % 32)
	lp = c ^ lo - lo
	hm = 0
	lq = base.I32_clz(lp) ^ ln
	Fn17984(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
	a = m.M
	pv = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if c < 0 {
		goto dz
	}
	hn = hm
dA:
	pw = *(*int64)(unsafe.Add(a, uint32(a3)))
	ho = pw
	hp = base.I64_extend_i32_u(lq)<<48 + (pv ^ 281474976710656) + 4611404543450677248 | hn
	goto dl
dz:
	hn = int64(-9223372036854775807 - 1)
	goto dA
dq:
	lu = ls
	lv = T
	lw = lt
dB:
	lx = lv + 1
	ly = lu * 10
	lz = lw + -1
	if lz != 0 {
		lu = ly
		lv = lx
		lw = lz
		goto dB
	}
	e3 = ly
	lA = lx
	goto dr
k:
	e7 = e4<<2 + (b + 896) + 4
	e8 = e4 + 1
dC:
	bc = e8 + -1
	mg = e7 + -4
	tK = *(*int32)(unsafe.Add(a, uint32(e7+-8)))
	if tK == 0 {
		e7 = mg
		e8 = bc
		goto dC
	}
	e9 = base.I32_rem_s(J, int32(9))
	if e9 != 0 {
		goto dD
	}
	mo = J
	mp = 0
	mq = bc
dE:
	bd = mo
	an = mp
	mr = mq
	ms = 0
dF:
	cs = mr
	fj = ms
dG:
	if bd < 36 {
		goto dH
	}
	if bd != 36 {
		goto am
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b+896+an<<2)))
	if 10384592 < uint32(tM) {
		goto am
	}
dH:
	B = cs
	mt = cs + 2047
	mu = 0
dI:
	ao = mt & 2047
	mv = b + 896 + ao<<2
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(mv))))
	bW = qj<<29 + base.I64_extend_i32_u(mu)
	if 1000000001 <= uint64(bW) {
		goto dJ
	}
	c0 = bW
	ct = 0
dK:
	*(*uint32)(unsafe.Add(a, uint32(mv))) = uint32(c0)
	if c0 == 0 {
		goto dL
	}
	mw = B
dM:
	if ao == an {
		goto dN
	}
	mx = mw
dO:
	fk = (B + -1) & 2047
	if ao != fk {
		goto dP
	}
	my = mx
dQ:
	if ao != an {
		B = my
		mt = ao + -1
		mu = ct
		goto dI
	}
	mz = fj + -29
	if ct == 0 {
		cs = B
		fj = mz
		goto dG
	}
	fl = (an + -1) & 2047
	if fl == B {
		goto dR
	}
	mD = B
dS:
	*(*int32)(unsafe.Add(a, uint32(b+896+fl<<2))) = ct
	bd = bd + 9
	an = fl
	mr = mD
	ms = mz
	goto dF
du:
	if 8 < q {
		goto dT
	}
	lN = b + 304
	tE = m.G0
	a6 = tE - 16
	m.G0 = a6
	if c != 0 {
		goto dU
	}
	hA = 0
	hD = hA
	hE = hA
dV:
	*(*int64)(unsafe.Add(a, uint32(lN))) = hD
	*(*int64)(unsafe.Add(a, uint32(lN)+8)) = hE
	m.G0 = a6 + 16
	lS = b + 288
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tF = m.G0
	a7 = tF - 16
	m.G0 = a7
	if e6 != 0 {
		goto dW
	}
	hF = 0
	hG = hF
	hH = hF
dX:
	*(*int64)(unsafe.Add(a, uint32(lS))) = hG
	*(*int64)(unsafe.Add(a, uint32(lS)+8)) = hH
	m.G0 = a7 + 16
	pR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	pS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn17967(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[46])))
	tG = m.G0
	a8 = tG - 16
	m.G0 = a8
	if cl != 0 {
		goto dY
	}
	hI = 0
	hL = hI
	hM = hI
dZ:
	*(*int64)(unsafe.Add(a, uint32(lU))) = hL
	*(*int64)(unsafe.Add(a, uint32(lU)+8)) = hM
	m.G0 = a8 + 16
	pX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	Fn17966(m, b+240, pX, pY, pZ, p0)
	a = m.M
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	e = p2
	f = p1
	goto a
dv:
	lH = 31
	lI = c >> (uint(lH) % 32)
	lJ = c ^ lI - lI
	ht = 0
	lK = base.I32_clz(lJ) ^ lH
	Fn17984(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
	a = m.M
	pD = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if c < 0 {
		goto d0
	}
	hu = ht
d1:
	pE = *(*int64)(unsafe.Add(a, uint32(a4)))
	hv = pE
	hw = base.I64_extend_i32_u(lK)<<48 + (pD ^ 281474976710656) + 4611404543450677248 | hu
	goto dw
d0:
	hu = int64(-9223372036854775807 - 1)
	goto d1
dx:
	lM = base.I32_clz(e5) ^ 31
	Fn17984(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
	a = m.M
	pF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	pG = *(*int64)(unsafe.Add(a, uint32(a5)))
	hy = pG
	hz = base.I64_extend_i32_u(lM)<<48 + (pF ^ 281474976710656) + 4611404543450677248
	goto dy
dT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+896))
	lZ = z + J*-3 + 27
	if 30 < lZ {
		goto d2
	}
	if int32(uint32(cm)>>(uint(lZ)%32)) != 0 {
		goto k
	}
d2:
	l4 = b + 384
	tH = m.G0
	a9 = tH - 16
	m.G0 = a9
	if c != 0 {
		goto d3
	}
	hN = 0
	hQ = hN
	hR = hN
d4:
	*(*int64)(unsafe.Add(a, uint32(l4))) = hQ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hR
	m.G0 = a9 + 16
	l9 = b + 368
	tI = m.G0
	ba = tI - 16
	m.G0 = ba
	if cm != 0 {
		goto d5
	}
	hS = 0
	hT = hS
	hU = hS
d6:
	*(*int64)(unsafe.Add(a, uint32(l9))) = hT
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = hU
	m.G0 = ba + 16
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	qa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn17967(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[47])))
	tJ = m.G0
	bb = tJ - 16
	m.G0 = bb
	if cn != 0 {
		goto d7
	}
	hV = 0
	hY = hV
	hZ = hV
d8:
	*(*int64)(unsafe.Add(a, uint32(mb))) = hY
	*(*int64)(unsafe.Add(a, uint32(mb)+8)) = hZ
	m.G0 = bb + 16
	qd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	qe = *(*int64)(unsafe.Add(a, uint32(b)+360))
	qf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	qg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn17967(m, b+320, qd, qe, qf, qg)
	a = m.M
	qh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	e = qi
	f = qh
	goto a
dU:
	lO = 31
	lP = c >> (uint(lO) % 32)
	lQ = c ^ lP - lP
	hB = 0
	lR = base.I32_clz(lQ) ^ lO
	Fn17984(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if c < 0 {
		goto d9
	}
	hC = hB
ea:
	pO = *(*int64)(unsafe.Add(a, uint32(a6)))
	hD = pO
	hE = base.I64_extend_i32_u(lR)<<48 + (pN ^ 281474976710656) + 4611404543450677248 | hC
	goto dV
d9:
	hC = int64(-9223372036854775807 - 1)
	goto ea
dW:
	lT = base.I32_clz(e6) ^ 31
	Fn17984(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	pQ = *(*int64)(unsafe.Add(a, uint32(a7)))
	hG = pQ
	hH = base.I64_extend_i32_u(lT)<<48 + (pP ^ 281474976710656) + 4611404543450677248
	goto dX
dY:
	lV = 31
	lW = cl >> (uint(lV) % 32)
	lX = cl ^ lW - lW
	hJ = 0
	lY = base.I32_clz(lX) ^ lV
	Fn17984(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if cl < 0 {
		goto eb
	}
	hK = hJ
ec:
	pW = *(*int64)(unsafe.Add(a, uint32(a8)))
	hL = pW
	hM = base.I64_extend_i32_u(lY)<<48 + (pV ^ 281474976710656) + 4611404543450677248 | hK
	goto dZ
eb:
	hK = int64(-9223372036854775807 - 1)
	goto ec
d3:
	l5 = 31
	l6 = c >> (uint(l5) % 32)
	l7 = c ^ l6 - l6
	hO = 0
	l8 = base.I32_clz(l7) ^ l5
	Fn17984(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
	a = m.M
	p3 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if c < 0 {
		goto ed
	}
	hP = hO
ee:
	p4 = *(*int64)(unsafe.Add(a, uint32(a9)))
	hQ = p4
	hR = base.I64_extend_i32_u(l8)<<48 + (p3 ^ 281474976710656) + 4611404543450677248 | hP
	goto d4
ed:
	hP = int64(-9223372036854775807 - 1)
	goto ee
d5:
	ma = base.I32_clz(cm) ^ 31
	Fn17984(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
	a = m.M
	p5 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	p6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	hT = p6
	hU = base.I64_extend_i32_u(ma)<<48 + (p5 ^ 281474976710656) + 4611404543450677248
	goto d6
d7:
	mc = 31
	md = cn >> (uint(mc) % 32)
	me = cn ^ md - md
	hW = 0
	mf = base.I32_clz(me) ^ mc
	Fn17984(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
	a = m.M
	qb = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if cn < 0 {
		goto ef
	}
	hX = hW
eg:
	qc = *(*int64)(unsafe.Add(a, uint32(bb)))
	hY = qc
	hZ = base.I64_extend_i32_u(mf)<<48 + (qb ^ 281474976710656) + 4611404543450677248 | hX
	goto d8
ef:
	hX = int64(-9223372036854775807 - 1)
	goto eg
dD:
	if q < 0 {
		goto eh
	}
	fa = e9
ei:
	if bc != 0 {
		goto ej
	}
	mh = 0
	fg = J
	fh = mh
	fi = mh
an:
	mo = fg - fa + 9
	mp = fh
	mq = fi
	goto dE
eh:
	fa = e9 + 9
	goto ei
ej:
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[46])))
	tL = base.I32_div_s(int32(1000000000), fb)
	fc = 0
	co = b + 896
	fd = fc
	fe = J
	cp = fc
	mi = fc
ek:
	mj = *(*int32)(unsafe.Add(a, uint32(co)))
	mk = base.I32_div_u_s(mj, fb)
	ml = mk + mi
	*(*int32)(unsafe.Add(a, uint32(co))) = ml
	mm = base.B2i32(fd == cp) & base.B2i32(ml == 0)
	if mm != 0 {
		goto el
	}
	cq = cp
em:
	if mm != 0 {
		goto en
	}
	cr = fe
eo:
	ff = (mj - mk*fb) * tL
	mn = fd + 1
	if bc != mn {
		co = co + 4
		fd = mn
		fe = cr
		cp = cq
		mi = ff
		goto ek
	}
	if ff == 0 {
		fg = cr
		fh = cq
		fi = bc
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = ff
	fg = cr
	fh = cq
	fi = e8 + 0
	goto an
el:
	cq = (cp + 1) & 2047
	goto em
en:
	cr = fe + -9
	goto eo
ep:
	mE = bd
	mF = an
	d = cs
	mG = fj
eq:
	be = b + 896
	bf = 2047
	ap = 2
	mH = be + (d+-1)&bf<<(uint(ap)%32)
	fm = (d + 1) & bf
	C = mE
	k = mF
	U = mG
ao:
	mI = k & 2047
	if mI == d {
		goto er
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+896+mI<<2)))
	if uint32(fn) < 10384593 {
		goto d
	}
	if fn != 10384593 {
		goto b
	}
	mJ = (k + 1) & 2047
	if mJ == d {
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b+896+mJ<<2)))
	if uint32(mK) < 717069655 {
		goto d
	}
	if mK != 717069655 {
		goto b
	}
	mL = (k + 2) & 2047
	if mL == d {
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b+896+mL<<2)))
	if uint32(mM) < 257060992 {
		goto d
	}
	if mM != 257060992 {
		goto b
	}
	mN = (k + 3) & 2047
	if mN == d {
		goto d
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b+896+mN<<2)))
	if 658440191 < uint32(tP) {
		goto b
	}
	if C != 36 {
		goto b
	}
	ar = 10384593
	bh = d
	l = k
	as = U
y:
	m4 = b + 880
	tT = m.G0
	bi = tT - 16
	m.G0 = bi
	if ar != 0 {
		goto es
	}
	h2 = 0
	h3 = h2
	h4 = h2
et:
	*(*int64)(unsafe.Add(a, uint32(m4))) = h3
	*(*int64)(unsafe.Add(a, uint32(m4)+8)) = h4
	m.G0 = bi + 16
	qm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	m6 = (l + 1) & 2047
	if m6 != bh {
		fs = bh
		goto eu
	}
	m7 = 2
	m8 = (l + m7) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+m8<<(uint(m7)%32)+-4))) = 0
	fs = m8
eu:
	m9 = b + 864
	ft = *(*int32)(unsafe.Add(a, uint32(b+896+m6<<2)))
	tU = m.G0
	bj = tU - 16
	m.G0 = bj
	if ft != 0 {
		goto ev
	}
	h5 = 0
	h6 = h5
	h7 = h5
ew:
	*(*int64)(unsafe.Add(a, uint32(m9))) = h6
	*(*int64)(unsafe.Add(a, uint32(m9)+8)) = h7
	m.G0 = bj + 16
	Fn17967(m, b+848, qn, qm, 0, 4619810130798575616)
	a = m.M
	nb = b + 832
	qq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	tV = m.G0
	nc = 16
	bk = tV - nc
	m.G0 = bk
	Fn17969(m, bk, qq, qr, qs, qt)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	qv = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = qv
	*(*int64)(unsafe.Add(a, uint32(nb)+8)) = qu
	m.G0 = bk + nc
	qw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	nd = (l + 2) & 2047
	if nd != fs {
		fu = fs
		goto ex
	}
	ne = (l + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+ne<<2+-4))) = 0
	fu = ne
ex:
	nf = b + 816
	fv = *(*int32)(unsafe.Add(a, uint32(b+896+nd<<2)))
	tW = m.G0
	bl = tW - 16
	m.G0 = bl
	if fv != 0 {
		goto ey
	}
	h8 = 0
	h9 = h8
	ia = h8
ez:
	*(*int64)(unsafe.Add(a, uint32(nf))) = h9
	*(*int64)(unsafe.Add(a, uint32(nf)+8)) = ia
	m.G0 = bl + 16
	Fn17967(m, b+800, qx, qw, 0, 4619810130798575616)
	a = m.M
	nh = b + 784
	qA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	qB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	qC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	tX = m.G0
	ni = 16
	bm = tX - ni
	m.G0 = bm
	Fn17969(m, bm, qA, qB, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(nh))) = qF
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = qE
	m.G0 = bm + ni
	qG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	nj = (l + 3) & 2047
	if nj != fu {
		cx = fu
		goto eA
	}
	nk = (l + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+nk<<2+-4))) = 0
	cx = nk
eA:
	nl = b + 768
	fw = *(*int32)(unsafe.Add(a, uint32(b+896+nj<<2)))
	tY = m.G0
	bn = tY - 16
	m.G0 = bn
	if fw != 0 {
		goto eB
	}
	ib = 0
	ic = ib
	id = ib
eC:
	*(*int64)(unsafe.Add(a, uint32(nl))) = ic
	*(*int64)(unsafe.Add(a, uint32(nl)+8)) = id
	m.G0 = bn + 16
	ie = 0
	Fn17967(m, b+752, qH, qG, ie, 4619810130798575616)
	a = m.M
	nn = b + 736
	qK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	qM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	qN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	tZ = m.G0
	no = 16
	bo = tZ - no
	m.G0 = bo
	Fn17969(m, bo, qK, qL, qM, qN)
	a = m.M
	qO = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(nn))) = qP
	*(*int64)(unsafe.Add(a, uint32(nn)+8)) = qO
	m.G0 = bo + no
	np = b + 720
	t0 = m.G0
	bp = t0 - 16
	m.G0 = bp
	if c != 0 {
		goto eD
	}
	ig = 0
	ij = ig
	ik = ig
eE:
	*(*int64)(unsafe.Add(a, uint32(np))) = ij
	*(*int64)(unsafe.Add(a, uint32(np)+8)) = ik
	m.G0 = bp + 16
	qS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	qU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	qV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn17967(m, b+704, qS, qT, qU, qV)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	nu = as + 113
	bq = nu - ac
	nv = 0
	if nv < bq {
		goto eF
	}
	nw = nv
eG:
	t1 = base.B2i32(bq < z)
	if bq < z {
		goto eH
	}
	K = z
eI:
	if uint32(K) <= 112 {
		goto eJ
	}
	c2 = 0
	L = ie
	N = c2
	it = bX
	iu = c1
	iv = c2
	iw = c2
eK:
	nP = (l + 4) & 2047
	if nP == cx {
		G = L
		p = N
		goto eL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+896+nP<<2)))
	if 499999999 < uint32(fx) {
		goto eM
	}
	if fx != 0 {
		goto eN
	}
	if (l+5)&2047 == cx {
		D = L
		E = N
		goto l
	}
eN:
	nQ = b + 512
	t7 = m.G0
	by = t7 - 16
	m.G0 = by
	ix = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.25)))
	u = ix & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto eO
	}
	b2 = int64(uint64(u)>>4) + 4323455642275676160
	b3 = u << 60
z:
	*(*int64)(unsafe.Add(a, uint32(nQ))) = b3
	*(*int64)(unsafe.Add(a, uint32(nQ)+8)) = b2 | ix&int64(-9223372036854775807-1)
	m.G0 = by + 16
	nS = b + 496
	rf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	rg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	t8 = m.G0
	nT = 16
	bz = t8 - nT
	m.G0 = bz
	Fn17969(m, bz, L, N, rf, rg)
	a = m.M
	rh = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ri = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(nS))) = ri
	*(*int64)(unsafe.Add(a, uint32(nS)+8)) = rh
	m.G0 = bz + nT
	rj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	rk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	D = rk
	E = rj
l:
	n6 = b + 480
	uf = m.G0
	n7 = 16
	bG = uf - n7
	m.G0 = bG
	Fn17961(m, bG, D, E, 0, 4611404543450677248)
	a = m.M
	rJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	rK = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = rK
	*(*int64)(unsafe.Add(a, uint32(n6)+8)) = rJ
	m.G0 = bG + n7
	n8 = b + 464
	ug = m.G0
	n9 = 16
	bH = ug - n9
	m.G0 = bH
	Fn17969(m, bH, D, E, 0, 4611404543450677248)
	a = m.M
	rL = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	rM = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = rM
	*(*int64)(unsafe.Add(a, uint32(n8)+8)) = rL
	m.G0 = bH + n9
	rN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	i = 0
	c3 = F & 9223372036854775807
	iF = 9223090561878065152
	if c3 == iF {
		goto eP
	}
	oa = base.B2i32(uint64(iF) < uint64(c3))
eQ:
	if oa != 0 {
		at = 35128272
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 35128280
f:
	iG = *(*int64)(unsafe.Add(a, uint32(at)))
	if iG&4294967296 == 0 {
		goto eS
	}
	fy = base.I32_wrap_i64(iG)
eT:
	if fy != 0 {
		goto eU
	}
	iH = rN
eV:
	uh = base.B2i32(111 < uint32(K))
	if 111 < uint32(K) {
		goto eW
	}
	iI = iH
eX:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if fy != 0 {
		goto eY
	}
	iJ = rO
eZ:
	if 111 < uint32(K) {
		goto e0
	}
	iK = iJ
e1:
	G = iK
	p = iI
eL:
	of = b + 448
	ui = m.G0
	og = 16
	bI = ui - og
	m.G0 = bI
	Fn17969(m, bI, iu, it, G, p)
	a = m.M
	rP = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	rQ = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(of))) = rQ
	*(*int64)(unsafe.Add(a, uint32(of)+8)) = rP
	m.G0 = bI + og
	oh = b + 432
	rR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	rS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	uj = m.G0
	oi = 16
	bJ = uj - oi
	m.G0 = bJ
	Fn17969(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	rU = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(oh))) = rU
	*(*int64)(unsafe.Add(a, uint32(oh)+8)) = rT
	m.G0 = bJ + oi
	ca = *(*int64)(unsafe.Add(a, uint32(b)+440))
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if nu&2147483647 <= cf+-2 {
		ax = ca
		j = as
		ay = y
		goto ap
	}
	h = 0
	Fn17967(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 35128272
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 35128280
g:
	iM = *(*int64)(unsafe.Add(a, uint32(au)))
	if iM&4294967296 == 0 {
		goto e5
	}
	oo = base.I32_wrap_i64(iM)
e6:
	iN = 9223372036854775807
	H = ca & iN
	ab = 0
	O = 4643211215818981376
	c5 = H & iN
	iO = 9223090561878065152
	if c5 == iO {
		goto e7
	}
	op = base.B2i32(uint64(iO) < uint64(c5))
e8:
	if op != 0 {
		av = 35128272
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 35128280
h:
	iP = *(*int64)(unsafe.Add(a, uint32(av)))
	if iP&4294967296 == 0 {
		goto fa
	}
	bK = base.I32_wrap_i64(iP)
fb:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	uk = base.B2i32(-1 < bK)
	if -1 < bK {
		goto fc
	}
	c6 = ca
fd:
	rW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < bK {
		goto fe
	}
	c7 = y
ff:
	fz = as + uk
	if cf < fz+110 {
		goto fg
	}
	fA = 0
	if t1&(base.B2i32(K != bq)|base.B2i32(bK < fA))&base.B2i32(oo != fA) == fA {
		ax = c6
		j = fz
		ay = c7
		goto ap
	}
fg:
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	ax = c6
	j = fz
	ay = c7
ap:
	ou = b + 400
	ul = m.G0
	g = ul - 80
	m.G0 = g
	if j < 16384 {
		goto fh
	}
	Fn17967(m, g+32, ay, ax, 0, 9222809086901354496)
	a = m.M
	iQ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	iR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if 32767 <= uint32(j) {
		goto fi
	}
	az = iR
	aA = iQ
	bL = j + -16383
m:
	Fn17967(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
	a = m.M
	r1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ou)+8)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ou))) = r2
	m.G0 = g + 80
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	e = r4
	f = r3
	goto a
am:
	goto ep
dJ:
	h0 = 1000000000
	h1 = base.I64_div_u_s(bW, h0)
	c0 = bW - h1*h0
	ct = base.I32_wrap_i64(h1)
	goto dK
dL:
	mw = ao
	goto dM
dN:
	mx = B
	goto dO
dP:
	my = B
	goto dQ
dR:
	mA = b + 896
	mB = 2
	mC = mA + (B+2046)&2047<<(uint(mB)%32)
	tN = *(*int32)(unsafe.Add(a, uint32(mC)))
	tO = *(*int32)(unsafe.Add(a, uint32(mA+fk<<(uint(mB)%32))))
	*(*int32)(unsafe.Add(a, uint32(mC))) = tN | tO
	mD = fk
	goto dS
aq:
	m1 = b + 896
	m2 = (d + 1) & 2047
	m3 = 2
	*(*int32)(unsafe.Add(a, uint32(m1+m2<<(uint(m3)%32)+-4))) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(m1+d<<(uint(m3)%32))))
	ar = tS
	bh = m2
	l = mZ
	as = m0
	goto y
fj:
	cw = V + U
fk:
	if uint32(d) < 2048 {
		goto fl
	}
	fr = *(*int32)(unsafe.Add(a, uint32(be+d&bf<<(uint(ap)%32))))
	if uint32(fr) < 10384593 {
		goto A
	}
	if fr != 10384593 {
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(be+fm<<(uint(ap)%32))))
	if uint32(mW) < 717069655 {
		goto A
	}
	if mW != 717069655 {
		goto c
	}
	mX = *(*int32)(unsafe.Add(a, uint32(be+(d+ap)&bf<<(uint(ap)%32))))
	if uint32(mX) < 257060992 {
		goto A
	}
	if mX != 257060992 {
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(be+(d+3)&bf<<(uint(ap)%32))))
	if 658440191 < uint32(tR) {
		goto c
	}
	if mV == 0 {
		goto c
	}
	mY = 10384593
fm:
	ar = mY
	bh = d
	l = d
	as = cw
	goto y
b:
	if 45 < C {
		goto fn
	}
	V = 1
fo:
	if k == d {
		goto fp
	}
	fo = V + U
	mO = -1
	cu = k
	mP = 0
	fp = C
	cv = k
fq:
	mQ = b + 896 + cu<<2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = int32(uint32(mR)>>(uint(V)%32)) + mP
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS
	mT = base.B2i32(cu == cv) & base.B2i32(mS == 0)
	if mT != 0 {
		goto fr
	}
	aq = cv
fs:
	if mT != 0 {
		goto ft
	}
	bg = fp
fu:
	fq = mR & int32(int64(mO<<(uint(V)%32))^int64(mO)) * int32(base.Ui32(int32(1000000000))>>(uint(V)%32))
	mU = (cu + 1) & 2047
	if mU != d {
		cu = mU
		mP = fq
		fp = bg
		cv = aq
		goto fq
	}
	if fq != 0 {
		goto fv
	}
	C = bg
	k = aq
	U = fo
	goto ao
er:
	if C == 36 {
		mZ = k
		m0 = U
		goto aq
	}
	goto b
d:
	if C != 36 {
		goto b
	}
	ar = fn
	bh = d
	l = k
	as = U
	goto y
fn:
	V = 9
	goto fo
fv:
	if fm == aq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b+896+d<<2))) = fq
	mE = bg
	mF = aq
	d = fm
	mG = fo
	goto eq
fp:
	mV = base.B2i32(C == 36)
	goto fj
fr:
	aq = (cv + 1) & 2047
	goto fs
ft:
	bg = fp + -9
	goto fu
fw:
	tQ = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = tQ | 1
	C = bg
	k = aq
	U = fo
	goto ao
fx:
	mZ = d
	m0 = cw
	goto aq
c:
	cw = cw + V
	goto fk
fl:
	if C == 36 {
		goto fx
	}
	goto c
A:
	if mV == 0 {
		goto c
	}
	mY = fr
	goto fm
es:
	m5 = base.I32_clz(ar) ^ 31
	Fn17984(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn17984(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn17984(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn17984(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bn)))
	ic = qJ
	id = base.I64_extend_i32_u(nm)<<48 + (qI ^ 281474976710656) + 4611404543450677248
	goto eC
eD:
	nq = 31
	nr = c >> (uint(nq) % 32)
	ns = c ^ nr - nr
	ih = 0
	nt = base.I32_clz(ns) ^ nq
	Fn17984(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if c < 0 {
		goto fy
	}
	ii = ih
fz:
	qR = *(*int64)(unsafe.Add(a, uint32(bp)))
	ij = qR
	ik = base.I64_extend_i32_u(nt)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | ii
	goto eE
fy:
	ii = int64(-9223372036854775807 - 1)
	goto fz
eJ:
	nx = b + 688
	fE = float64(1)
	n = 225 - K
	if n < 1024 {
		goto fA
	}
	oz = base.F64_mul(fE, float64(8.98846567431158e+307))
	if 2047 <= uint32(n) {
		goto fB
	}
	bM = oz
	br = n + -1023
n:
	t2 = m.G0
	bs = t2 - 16
	m.G0 = bs
	il = base.I64_reinterpret_f64(base.F64_mul(bM, base.F64_reinterpret_i64(base.I64_extend_i32_u(br+1023)<<52)))
	s = il & 9223372036854775807
	if 9214364837600034815 < uint64(s+-4503599627370496) {
		goto fC
	}
	bY = int64(uint64(s)>>4) + 4323455642275676160
	bZ = s << 60
B:
	*(*int64)(unsafe.Add(a, uint32(nx))) = bZ
	*(*int64)(unsafe.Add(a, uint32(nx)+8)) = bY | il&int64(-9223372036854775807-1)
	m.G0 = bs + 16
	nD = b + 672
	fF = float64(1)
	o = 113 - K
	if o < 1024 {
		goto fD
	}
	oB = base.F64_mul(fF, float64(8.98846567431158e+307))
	if 2047 <= uint32(o) {
		goto fE
	}
	bN = oB
	bt = o + -1023
o:
	t3 = m.G0
	bu = t3 - 16
	m.G0 = bu
	in = base.I64_reinterpret_f64(base.F64_mul(bN, base.F64_reinterpret_i64(base.I64_extend_i32_u(bt+1023)<<52)))
	t = in & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto fF
	}
	b0 = int64(uint64(t)>>4) + 4323455642275676160
	b1 = t << 60
C:
	*(*int64)(unsafe.Add(a, uint32(nD))) = b1
	*(*int64)(unsafe.Add(a, uint32(nD)+8)) = b0 | in&int64(-9223372036854775807-1)
	m.G0 = bu + 16
	nJ = b + 656
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	t4 = m.G0
	nK = 16
	bv = t4 - nK
	m.G0 = bv
	Fn17961(m, bv, c1, bX, q0, q1)
	a = m.M
	q2 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	q3 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(nJ))) = q3
	*(*int64)(unsafe.Add(a, uint32(nJ)+8)) = q2
	m.G0 = bv + nK
	nL = b + 640
	ip = *(*int64)(unsafe.Add(a, uint32(b)+656))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	t5 = m.G0
	nM = 16
	bw = t5 - nM
	m.G0 = bw
	Fn17969(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
	a = m.M
	q4 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	q5 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(nL))) = q5
	*(*int64)(unsafe.Add(a, uint32(nL)+8)) = q4
	m.G0 = bw + nM
	nN = b + 624
	ir = *(*int64)(unsafe.Add(a, uint32(b)+688))
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	is = q6&9223372036854775807 | bX&int64(-9223372036854775807-1)
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	t6 = m.G0
	nO = 16
	bx = t6 - nO
	m.G0 = bx
	Fn17969(m, bx, ir, is, q7, q8)
	a = m.M
	q9 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	ra = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = ra
	*(*int64)(unsafe.Add(a, uint32(nN)+8)) = q9
	m.G0 = bx + nO
	rb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	rc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	L = ip
	N = iq
	it = rb
	iu = rc
	iv = ir
	iw = is
	goto eK
eF:
	nw = bq
	goto eG
eH:
	K = nw
	goto eI
fA:
	if -1023 < n {
		bM = fE
		br = n
		goto n
	}
	oA = base.F64_mul(fE, float64(2.004168360008973e-292))
	if uint32(n) <= 4294965304 {
		goto fG
	}
	bM = oA
	br = n + 969
	goto n
fB:
	ny = 3069
	if uint32(n) < uint32(ny) {
		goto fH
	}
	nz = ny
fI:
	bM = base.F64_mul(oz, float64(8.98846567431158e+307))
	br = nz + -2046
	goto n
fH:
	nz = n
	goto fI
fG:
	nA = -2960
	if uint32(nA) < uint32(n) {
		goto fJ
	}
	nB = nA
fK:
	bM = base.F64_mul(oA, float64(2.004168360008973e-292))
	br = nB + 1938
	goto n
fJ:
	nB = n
	goto fK
fC:
	if !(uint64(s) < 9218868437227405312) {
		bY = int64(uint64(s)>>4) | 9223090561878065152
		bZ = s << 60
		goto B
	}
	if base.B2i32(s == 0) != 0 {
		im = 0
		bY = im
		bZ = im
		goto B
	}
	nC = base.I32_wrap_i64(base.I64_clz(s))
	Fn17984(m, bs, s, 0, nC+49)
	a = m.M
	qW = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(bs)))
	bY = base.I64_extend_i32_u(15361-(nC+117)&127)<<48 | (qW ^ 281474976710656)
	bZ = qX
	goto B
fD:
	if -1023 < o {
		bN = fF
		bt = o
		goto o
	}
	oC = base.F64_mul(fF, float64(2.004168360008973e-292))
	if uint32(o) <= 4294965304 {
		goto fL
	}
	bN = oC
	bt = o + 969
	goto o
fE:
	nE = 3069
	if uint32(o) < uint32(nE) {
		goto fM
	}
	nF = nE
fN:
	bN = base.F64_mul(oB, float64(8.98846567431158e+307))
	bt = nF + -2046
	goto o
fM:
	nF = o
	goto fN
fL:
	nG = -2960
	if uint32(nG) < uint32(o) {
		goto fO
	}
	nH = nG
fP:
	bN = base.F64_mul(oC, float64(2.004168360008973e-292))
	bt = nH + 1938
	goto o
fO:
	nH = o
	goto fP
fF:
	if !(uint64(t) < 9218868437227405312) {
		b0 = int64(uint64(t)>>4) | 9223090561878065152
		b1 = t << 60
		goto C
	}
	if base.B2i32(t == 0) != 0 {
		io = 0
		b0 = io
		b1 = io
		goto C
	}
	nI = base.I32_wrap_i64(base.I64_clz(t))
	Fn17984(m, bu, t, 0, nI+49)
	a = m.M
	qY = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	qZ = *(*int64)(unsafe.Add(a, uint32(bu)))
	b0 = base.I64_extend_i32_u(15361-(nI+117)&127)<<48 | (qY ^ 281474976710656)
	b1 = qZ
	goto C
eM:
	if fx == 500000000 {
		goto fQ
	}
	nU = b + 608
	t9 = m.G0
	bA = t9 - 16
	m.G0 = bA
	iz = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.75)))
	v = iz & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto fR
	}
	b4 = int64(uint64(v)>>4) + 4323455642275676160
	b5 = v << 60
D:
	*(*int64)(unsafe.Add(a, uint32(nU))) = b5
	*(*int64)(unsafe.Add(a, uint32(nU)+8)) = b4 | iz&int64(-9223372036854775807-1)
	m.G0 = bA + 16
	nW = b + 592
	rn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	ro = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ua = m.G0
	nX = 16
	bB = ua - nX
	m.G0 = bB
	Fn17969(m, bB, L, N, rn, ro)
	a = m.M
	rp = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	rq = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(nW))) = rq
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = rp
	m.G0 = bB + nX
	rr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	rs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	D = rs
	E = rr
	goto l
eO:
	if !(uint64(u) < 9218868437227405312) {
		b2 = int64(uint64(u)>>4) | 9223090561878065152
		b3 = u << 60
		goto z
	}
	if base.B2i32(u == 0) != 0 {
		iy = 0
		b2 = iy
		b3 = iy
		goto z
	}
	nR = base.I32_wrap_i64(base.I64_clz(u))
	Fn17984(m, by, u, 0, nR+49)
	a = m.M
	rd = *(*int64)(unsafe.Add(a, uint32(by)+8))
	re = *(*int64)(unsafe.Add(a, uint32(by)))
	b2 = base.I64_extend_i32_u(15361-(nR+117)&127)<<48 | (rd ^ 281474976710656)
	b3 = re
	goto z
fQ:
	oD = base.F64_convert_i32_s(c)
	if (l+5)&2047 != cx {
		goto fS
	}
	nY = b + 544
	ub = m.G0
	bC = ub - 16
	m.G0 = bC
	iB = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.5)))
	w = iB & 9223372036854775807
	if 9214364837600034815 < uint64(w+-4503599627370496) {
		goto fT
	}
	b6 = int64(uint64(w)>>4) + 4323455642275676160
	b7 = w << 60
E:
	*(*int64)(unsafe.Add(a, uint32(nY))) = b7
	*(*int64)(unsafe.Add(a, uint32(nY)+8)) = b6 | iB&int64(-9223372036854775807-1)
	m.G0 = bC + 16
	n0 = b + 528
	rv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	rw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	uc = m.G0
	n1 = 16
	bD = uc - n1
	m.G0 = bD
	Fn17969(m, bD, L, N, rv, rw)
	a = m.M
	rx = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	ry = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(n0))) = ry
	*(*int64)(unsafe.Add(a, uint32(n0)+8)) = rx
	m.G0 = bD + n1
	rz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	rA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	D = rA
	E = rz
	goto l
fR:
	if !(uint64(v) < 9218868437227405312) {
		b4 = int64(uint64(v)>>4) | 9223090561878065152
		b5 = v << 60
		goto D
	}
	if base.B2i32(v == 0) != 0 {
		iA = 0
		b4 = iA
		b5 = iA
		goto D
	}
	nV = base.I32_wrap_i64(base.I64_clz(v))
	Fn17984(m, bA, v, 0, nV+49)
	a = m.M
	rl = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bA)))
	b4 = base.I64_extend_i32_u(15361-(nV+117)&127)<<48 | (rl ^ 281474976710656)
	b5 = rm
	goto D
fS:
	n2 = b + 576
	ud = m.G0
	bE = ud - 16
	m.G0 = bE
	iD = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.75)))
	x = iD & 9223372036854775807
	if 9214364837600034815 < uint64(x+-4503599627370496) {
		goto fU
	}
	b8 = int64(uint64(x)>>4) + 4323455642275676160
	b9 = x << 60
F:
	*(*int64)(unsafe.Add(a, uint32(n2))) = b9
	*(*int64)(unsafe.Add(a, uint32(n2)+8)) = b8 | iD&int64(-9223372036854775807-1)
	m.G0 = bE + 16
	n4 = b + 560
	rD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	rE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	ue = m.G0
	n5 = 16
	bF = ue - n5
	m.G0 = bF
	Fn17969(m, bF, L, N, rD, rE)
	a = m.M
	rF = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	rG = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = rG
	*(*int64)(unsafe.Add(a, uint32(n4)+8)) = rF
	m.G0 = bF + n5
	rH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	rI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	D = rI
	E = rH
	goto l
fT:
	if !(uint64(w) < 9218868437227405312) {
		b6 = int64(uint64(w)>>4) | 9223090561878065152
		b7 = w << 60
		goto E
	}
	if base.B2i32(w == 0) != 0 {
		iC = 0
		b6 = iC
		b7 = iC
		goto E
	}
	nZ = base.I32_wrap_i64(base.I64_clz(w))
	Fn17984(m, bC, w, 0, nZ+49)
	a = m.M
	rt = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	ru = *(*int64)(unsafe.Add(a, uint32(bC)))
	b6 = base.I64_extend_i32_u(15361-(nZ+117)&127)<<48 | (rt ^ 281474976710656)
	b7 = ru
	goto E
fU:
	if !(uint64(x) < 9218868437227405312) {
		b8 = int64(uint64(x)>>4) | 9223090561878065152
		b9 = x << 60
		goto F
	}
	if base.B2i32(x == 0) != 0 {
		iE = 0
		b8 = iE
		b9 = iE
		goto F
	}
	n3 = base.I32_wrap_i64(base.I64_clz(x))
	Fn17984(m, bE, x, 0, n3+49)
	a = m.M
	rB = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	rC = *(*int64)(unsafe.Add(a, uint32(bE)))
	b8 = base.I64_extend_i32_u(15361-(n3+117)&127)<<48 | (rB ^ 281474976710656)
	b9 = rC
	goto F
eP:
	oa = base.B2i32(aa != i)
	goto eQ
eR:
	if i&F < 0 {
		goto fV
	}
	if F == i {
		goto fW
	}
	ob = base.B2i32(F < i)
fX:
	if ob == 0 {
		goto fY
	}
	at = 35128288
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 35128296
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 35128296
f3:
	at = od
	goto f
fV:
	if F == i {
		goto f4
	}
	oc = base.B2i32(i < F)
f5:
	if oc == 0 {
		goto fZ
	}
	at = 35128288
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 35128280
	goto f3
f0:
	oe = 35128280
	goto f1
eS:
	fy = 1
	goto eT
eU:
	iH = E
	goto eV
eW:
	iI = E
	goto eX
eY:
	iJ = D
	goto eZ
e0:
	iK = D
	goto e1
e2:
	oj = base.B2i32(G != h)
	goto e3
e4:
	if h&p < 0 {
		goto f6
	}
	if p == h {
		goto f7
	}
	ok = base.B2i32(p < h)
f8:
	if ok == 0 {
		goto f9
	}
	au = 35128288
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 35128296
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 35128296
ge:
	au = om
	goto g
f6:
	if p == h {
		goto gf
	}
	ol = base.B2i32(h < p)
gg:
	if ol == 0 {
		goto ga
	}
	au = 35128288
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 35128280
	goto ge
gb:
	on = 35128280
	goto gc
e5:
	oo = 1
	goto e6
e7:
	op = base.B2i32(y != ab)
	goto e8
e9:
	if O&H < 0 {
		goto gh
	}
	if H == O {
		goto gi
	}
	oq = base.B2i32(H < O)
gj:
	if oq == 0 {
		goto gk
	}
	av = 35128288
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 35128296
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 35128296
gq:
	av = os
	goto h
gh:
	if H == O {
		goto gr
	}
	or = base.B2i32(O < H)
gs:
	if or == 0 {
		goto gl
	}
	av = 35128288
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 35128280
	goto gq
gm:
	ot = 35128280
	goto gn
fa:
	bK = -1
	goto fb
fc:
	c6 = rV
	goto fd
fe:
	c7 = rW
	goto ff
fh:
	if -16383 < j {
		az = ay
		aA = ax
		bL = j
		goto m
	}
	Fn17967(m, g+64, ay, ax, 0, 32088147345014784)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(g)+72))
	iT = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if uint32(j) <= 4294934644 {
		goto gt
	}
	az = iT
	aA = iS
	bL = j + 16269
	goto m
fi:
	Fn17967(m, g+16, iR, iQ, 0, 9222809086901354496)
	a = m.M
	ov = 49149
	if uint32(j) < uint32(ov) {
		goto gu
	}
	ow = ov
gv:
	rX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	rY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	az = rY
	aA = rX
	bL = ow + -32766
	goto m
gu:
	ow = j
	goto gv
gt:
	Fn17967(m, g+48, iT, iS, 0, 32088147345014784)
	a = m.M
	ox = -48920
	if uint32(ox) < uint32(j) {
		goto gw
	}
	oy = ox
gx:
	rZ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	r0 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	az = r0
	aA = rZ
	bL = oy + 32538
	goto m
gw:
	oy = j
	goto gx
}

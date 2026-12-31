package p25

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p24"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) {
	a := m.M
	var aT, b, aU, aV, h, J, K, v, l, aW, aX, aY, aZ, d, a0, n int32
	var L, N, a1, O, a2, P, Q, a3, o, a4, R, a5, S, T, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, U, V, bq, W, br, X, bs, Y, Z, bt, aa, ab, w, p int32
	var bu, bv, bw, bx, q, by, bz, r, ac, ad, ae, i, bA, bB, af, bC int32
	var bD, f, bE, j, x, ag, y, bF, bG, bH, z, A, B, bI, bJ, ah int32
	var ai, bK, aj, bL, ak, al, C, s, bM, bN, bO, bP, t, bQ, bR, u int32
	var am, an, ao, c, bS, bT, ap, bU, bV, g, bW, k, D, aq, E, bX int32
	var bY, bZ, F, G, H, b0, b1, ar, as, b2, b3, at, b4, au, av, b5 int32
	var b6, b7, b8, b9, ca, cb, cc int32
	var e, aw, ax, cd, ce, cf, cg, ay, ch, ci, cj, ck, cl, az, cm, cn int64
	var co, cp, aA, cq, cr, cs, ct, cu, cv, cw, aB, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, aC, cI, cJ, cK, cL, aD, cM, cN, aE, cO int64
	var cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, cY, cZ, aG, c0, c1, c2 int64
	var c3, c4, aH, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aI, aJ int64
	var dg, aK, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var aL, aM, aN, dv, aO, dw, dx, dy, dz, I, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, aP, dJ, dK, aQ, dL, dM, dN, dO, aR, aS, dP, dQ, dR float64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0 float64
	aT = m.G0
	b = aT - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aU-(b+544)) < 131073 {
		goto d
	}
	Fn465(m, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	v = J * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(aW) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = l + K
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = 37
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(l)>>4)))) = uint8(aY)
	d = l
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0+d))) = l1
	n = d + 32
	L = 0
h:
	N = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a1 + n
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = aw
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = a2 + n
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = aw
	Q = L + 2
	if 2 != Q {
		n = n + 32
		L = Q
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a3+d)+4)) = 2
	o = h + d
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = dG
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto b
	}
	a4 = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R == a4 {
		goto b
	}
	if uint32(d) < uint32(R) {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	S = int32(uint32(d) >> 5)
	T = a5 + S&134217472 + S&224
	cd = *(*int64)(unsafe.Add(a, uint32(T)))
	ce = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if cd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ce^-1) == 0 {
		goto b
	}
i:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(d)>>9)))) = uint8(a7)
b:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	Fn2092(m, b+2592, b+400, 88832, 1203840)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dH
	if base.I32_wrap_i64(ay) != 1 {
		goto j
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
k:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	dI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(dI, float64(1))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	if base.I32_wrap_i64(az) == 0 {
		goto l
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	Fn718(m, b+496, b+368, 88832, b+352, 1203912, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l7)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if aA != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto e
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn2092(m, b+528, b+272, 88016, 1203984)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bc != 1 {
		goto m
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ct
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dJ, float64(1))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	if base.I32_wrap_i64(aB) == 0 {
		goto o
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn718(m, b+2592, b+240, 88016, b+224, 1204056, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
	aQ = *(*float64)(unsafe.Add(a, uint32(l14)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l14)+8)))
	if aD != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto r
	}
q:
	cM = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn2092(m, b+2592, b+208, 88688, 1204272)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cO
	if base.I32_wrap_i64(aE) != 1 {
		goto s
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cQ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dL, float64(1))
	cT = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	aF = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	if base.I32_wrap_i64(aF) == 0 {
		goto u
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	Fn718(m, b+2592, b+176, 88688, b+160, 1204344, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	Fn2092(m, b+2592, b+144, 88688, 1204416)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dM
	if base.I32_wrap_i64(aG) != 1 {
		goto v
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(dN, float64(1))
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c4
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	if base.I32_wrap_i64(aH) == 0 {
		goto x
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	Fn718(m, b+2592, b+112, 88688, b+96, 1204488, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(l4)))
	bp = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = Fn1963(m, bp, 6)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + bq
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = U + 271
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	aR = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aR
	br = 0
	X = Fn1963(m, br, 6)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + bs
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = U + 272
	Z = b + 480
	bt = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	w = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bu) <= uint32(p) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = p + ab
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = 7
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(p)>>4)))) = uint8(bw)
	q = p
z:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(q)
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bz + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ac = q + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto A
	}
	ae = ad
B:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	aS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = h + base.I32_trunc_sat_f64_u(aS)
	bA = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bA)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aR
	bB = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bB)
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if af != 0 {
		goto C
	}
	bC = 0
	bD = m.G0
	f = bD - 32
	m.G0 = f
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	x = Fn2053(m, j, j)
	a = m.M
	ag = j << 3
	if ag == bC {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bF, y+104920, ag)
D:
	if j < 1 {
		goto E
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 104920
	A = bG
	B = bH
F:
	aI = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aI&-8796093022208 != -1618481116086272 {
		ah = B
		goto G
	}
	bI = Fn2062(m, base.I32_wrap_i64(aI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bI)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	dg = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dg
	Fn2059(m, x, A, f)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bJ
G:
	ai = A + 1
	if j != ai {
		z = z + 8
		A = ai
		B = ah
		goto F
	}
E:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(x)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	Fn994(m, b+2592, b+80, 1061064, b+64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
H:
	dP = *(*float64)(unsafe.Add(a, uint32(l3)))
	dQ = *(*float64)(unsafe.Add(a, uint32(l15)))
	dR = *(*float64)(unsafe.Add(a, uint32(l13)))
	dS = *(*float64)(unsafe.Add(a, uint32(l12)))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(l11)))
	dq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	dU = *(*float64)(unsafe.Add(a, uint32(l10)))
	dr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dV = *(*float64)(unsafe.Add(a, uint32(l9)))
	dW = *(*float64)(unsafe.Add(a, uint32(l8)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aj = b + 464
	bL = 16
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[2]))))
	C = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bM) <= uint32(s) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = s + al
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(s)>>4)))) = uint8(bO)
	t = s
J:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(t)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bR + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	am = t + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto K
	}
	ao = an
L:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	dX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = h + base.I32_trunc_sat_f64_u(dX)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(df)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dO
	dY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = dY
	dt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dt)
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dZ
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aS
	du = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(du)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aP
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ds)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aL
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = dW
	bS = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(bS)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = dV
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(dr)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dU
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dq)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = dT
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dS
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = dR
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = aQ
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = dQ
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dP
	bT = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bT)
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if ap != 0 {
		goto M
	}
	bU = 0
	bV = m.G0
	g = bV - 32
	m.G0 = g
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[15])))
	D = Fn2053(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bU {
		goto N
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bX, E+104960, aq)
N:
	if k < 1 {
		goto O
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	F = 104960
	G = bY
	H = bZ
P:
	aM = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aM&-8796093022208 != -1618481116086272 {
		ar = H
		goto Q
	}
	b0 = Fn2062(m, base.I32_wrap_i64(aM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(b0)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aN
	dv = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dv
	Fn2059(m, D, G, g)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = b1
Q:
	as = G + 1
	if k != as {
		F = F + 8
		G = as
		H = ar
		goto P
	}
O:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(D)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	dw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	Fn994(m, b+2592, b+48, 1061136, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
R:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(I)
	d0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = d0
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	b3 = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if at == b3 {
		goto c
	}
	if uint32(d) < uint32(at) {
		goto S
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(uint32(d) >> 5)
	av = b4 + au&134217472 + au&224
	dA = *(*int64)(unsafe.Add(a, uint32(av)))
	dB = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if dA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dB^-1) == 0 {
		goto c
	}
S:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(d)>>9)))) = uint8(b6)
c:
	dC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dF
	Fn1311(m, b+2592, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
f:
	aZ = Fn1985(m, K, 37)
	a = m.M
	d = aZ
	goto g
j:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	Fn740(m, b+448, b+384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
x:
	Fn1983(m, 42, 72808)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1983(m, 42, 72808)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1983(m, 42, 72808)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1983(m, 42, 72808)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1983(m, 42, 72808)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	Fn2092(m, b+528, b+336, 88688, 1204128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bg != 1 {
		goto U
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cE
V:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	dK = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(dK, float64(1))
	cH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	if base.I32_wrap_i64(aC) == 0 {
		goto T
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	Fn718(m, b+2592, b+304, 88688, b+288, 1204200, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto p
m:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn740(m, b+2592, b+256)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
U:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	Fn740(m, b+2592, b+320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto V
s:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	Fn740(m, b+2592, b+192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto t
v:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	Fn740(m, b+448, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto w
y:
	bx = Fn1985(m, ab, 7)
	a = m.M
	q = bx
	goto z
A:
	ae = ac
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(af)
	goto H
I:
	bP = Fn1985(m, al, 7)
	a = m.M
	t = bP
	goto J
K:
	ao = am
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ap)
	goto R
}
func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, bq, br, i, W, X, B, l, bs, bt, bu, bv, d, bw, Y int32
	var bx, Z, by, n, aa, bz, ab, bA, ac, ad, bB, bC, ae, af, bD, bE int32
	var C, bF, bG, bH, o, bI, D, bJ, bK, bL, p, bM, E, bN, bO, bP int32
	var q, bQ, bR, bS, bT, bU, bV, ag, ah, bW, ai, bX, aj, bY, ak, bZ int32
	var al, b0, am, b1, an, ao, F, r, b2, b3, b4, b5, s, b6, b7, t int32
	var ap, aq, ar, h, b8, b9, as, ca, cb, f, cc, j, G, at, H, cd int32
	var ce, cf, I, J, K, cg, ch, au, av, ci, cj, ck, cl, cm, cn, co int32
	var aw, ax, L, u, cp, cq, cr, cs, k, ct, ay, v, az, aA, cu, cv int32
	var cw, aB, aC, N, w, cx, cy, cz, cA, g, aD, cB, x, aE, cC, aF int32
	var cD, O, aG, aH, cE, cF, aI, cG, cH, cI, cJ int32
	var c, aJ, cK, cL, aK, y, cM, cN, cO, aL, cP, cQ, P, cR, cS, aM int64
	var cT, cU, Q, cV, cW, R, cX, cY, cZ, S, aN, aO, c0, c1, c2, c3 int64
	var c4, c5, aP, c6, c7, c8, c9, da, db, dc, aQ, z, dd, de, df, dg int64
	var aR, aS, dh, aT, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aU int64
	var dt, aV, aW, du, dv, dw, dx, aX, aY, dy, dz, dA, dB, dC, dD, aZ int64
	var a0, a1, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, a2, a3, a4, a5, a6, A, a7, dV, dW, a8, a9, dX, dY int64
	var dZ, d0, ba, bb int64
	var d1, d2, bc, bd, be, bf, T, bg, bh, bi, bj, U, bk, bl, bm, bn float64
	var V, d3, bo, d4, d5, d6, e float64
	bp = m.G0
	b = bp - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bq-(b+896)) < 131073 {
		goto i
	}
	Fn465(m, b+896)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	B = W * 12
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(bs) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = l + X
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = 37
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(l)>>4)))) = uint8(bu)
	d = l
p:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bw+d))) = l1
	Y = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bx + d + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(Y)
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(by+d)+4)) = 1
	n = i + d
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = d1
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aJ)
	aa = base.I32_wrap_i64(aJ)
	if uint32(aa) < 3 {
		goto c
	}
	bz = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab == bz {
		goto c
	}
	if uint32(d) < uint32(ab) {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = int32(uint32(d) >> 5)
	ad = bA + ac&134217472 + ac&224
	cK = *(*int64)(unsafe.Add(a, uint32(ad)))
	cL = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if cK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cL^-1) == 0 {
		goto c
	}
q:
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(d)>>9)))) = uint8(bC)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ae)
	af = i + ae
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(af)+304)))
	d2 = *(*float64)(unsafe.Add(a, uint32(af)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	Fn1302(m, b+880, b+608, b+592)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	Fn2092(m, b+864, b+576, 108272, 1248768)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aL+-1) {
		goto r
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto j
	}
b:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ds
	Fn2092(m, b+720, b+256, 88664, 1249416)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aU
	dt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dt
	switch base.I32_wrap_i64(aU) + -72 {
	case 0:
		goto s
	default:
	case 9:
		goto t
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	Fn2092(m, b+720, b+176, 33264, 1269648)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d6
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	Fn1291(m, b+720, b+160, b+144, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dI
k:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dM
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	L = aw * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	cp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(cp) <= uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = u + ax
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = 72
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(u)>>4)))) = uint8(cr)
	k = u
v:
	ct = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ay + k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	az = k + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(i+k))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(k)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if cu == aA {
		goto w
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	Fn718(m, b+720, b+112, 88664, b+96, 1249488, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dS
	cw = 4
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[2]))))
	N = aB * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(cx) <= uint32(w) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = w + aC
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(w)>>4)))) = uint8(cz)
	g = w
y:
	aD = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	x = cB + g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	dT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dU
	aE = b + 80
	e = *(*float64)(unsafe.Add(a, uint32(aE)))
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto d
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	a4 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a4) {
		goto A
	}
	a5 = a4
B:
	A = a5
l:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = cF + g
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	if A == 0 {
		goto C
	}
	a7 = A
D:
	*(*int64)(unsafe.Add(a, uint32(aI+cE)+16)) = a7
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	Fn2092(m, b+720, b+64, 4384, 1249560)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn2059(m, g, 1, b+48)
	a = m.M
	dX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	Fn2059(m, g, 2, b+32)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	Fn2092(m, b+720, b+16, 73256, 1249632)
	a = m.M
	cH = m.ExcPending
	if cH == 0 {
		ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(b)+720))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
		*(*int64)(unsafe.Add(a, uint32(b))) = bb
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
		Fn2059(m, g, 3, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
		m.G0 = b + 2944
		return
	}
a:
	return
o:
	bv = Fn1985(m, X, 37)
	a = m.M
	d = bv
	goto p
w:
	Fn1983(m, 42, 72808)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1983(m, 42, 72808)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	Fn2092(m, b+848, b+544, 108256, 1248840)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aM+-1) {
		goto F
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		goto e
	}
	goto b
r:
	if aL == 0 {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cQ
	C = b + 560
	P = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if P != 1 {
		goto G
	}
	be = *(*float64)(unsafe.Add(a, uint32(C)))
	bf = float64(0)
	o = base.F64_gt(be, bf) | base.F64_lt(be, bf)
f:
	if o == 0 {
		goto b
	}
	goto j
G:
	T = *(*float64)(unsafe.Add(a, uint32(C)))
	if P&-129 == 67 {
		bF = 0
		bG = *(*int32)(unsafe.Add(a, _consts[0]))
		bH = *(*int32)(unsafe.Add(a, uint32(bG+base.I32_trunc_sat_f64_u(T))))
		o = base.B2i32(bH != bF)
		goto f
	}
	if P == 4 {
		o = base.F64_ne(T, float64(0))
		goto f
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(T) != 0)
	goto f
e:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cW
	Fn2092(m, b+720, b+512, 108240, 1248912)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	cX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	if 1 < uint64(R+-1) {
		goto H
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto m
	}
	goto b
F:
	if aM == 0 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cU
	D = b + 528
	Q = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if Q != 1 {
		goto I
	}
	bi = *(*float64)(unsafe.Add(a, uint32(D)))
	bj = float64(0)
	p = base.F64_gt(bi, bj) | base.F64_lt(bi, bj)
g:
	if p != 0 {
		goto b
	}
	goto e
I:
	U = *(*float64)(unsafe.Add(a, uint32(D)))
	if Q&-129 == 67 {
		bJ = 0
		bK = *(*int32)(unsafe.Add(a, _consts[0]))
		bL = *(*int32)(unsafe.Add(a, uint32(bK+base.I32_trunc_sat_f64_u(U))))
		p = base.B2i32(bL != bJ)
		goto g
	}
	if Q == 4 {
		p = base.F64_ne(U, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(U) != 0)
	goto g
m:
	if aa == 0 {
		goto E
	}
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	Fn718(m, b+720, b+480, 108256, b+464, 1248984, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c5
	Fn2092(m, b+720, b+448, 108272, 1249056)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c6
	if base.I32_wrap_i64(aP) != 9 {
		goto J
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	Fn826(m, b+832, b+416)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
K:
	db = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dc
	Fn2092(m, b+816, b+400, 106232, 1249200)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = Fn1963(m, bV, 6)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = ah + bW
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag + 407
	bX = 0
	aj = Fn1963(m, bX, 6)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = aj + bY
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ak))) = ag + 408
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	al = i + bZ
	d3 = *(*float64)(unsafe.Add(a, uint32(al)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	bo = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bo
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(al)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	Fn1291(m, b+720, b+384, b+368, b+352)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	am = b + 768
	b1 = 3
	an = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	F = an * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(b2) <= uint32(r) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = r + ao
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	b4 = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(r)>>4)))) = uint8(b4)
	s = r
M:
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(s)
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = b7 + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	ap = s + 16
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto N
	}
	ar = aq
O:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	h = i + base.I32_trunc_sat_f64_u(d5)
	b8 = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(b8)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bo
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = d4
	b9 = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(b9)
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if as != 0 {
		goto P
	}
	ca = 0
	cb = m.G0
	f = cb - 32
	m.G0 = f
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[19])))
	G = Fn2053(m, j, j)
	a = m.M
	at = j << 3
	if at == ca {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+cd, H+108392, at)
Q:
	if j < 1 {
		goto R
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 108392
	J = ce
	K = cf
S:
	aR = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aR&-8796093022208 != -1618481116086272 {
		au = K
		goto T
	}
	cg = Fn2062(m, base.I32_wrap_i64(aR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cg)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aS
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dh
	Fn2059(m, G, J, f)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	au = ch
T:
	av = J + 1
	if j != av {
		I = I + 8
		J = av
		K = au
		goto S
	}
R:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(G)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	di = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dk
	Fn994(m, b+720, b+336, 1064952, b+320)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
U:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dq
	Fn1291(m, b+720, b+304, b+288, b+272)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
H:
	if R == 0 {
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cZ
	E = b + 496
	S = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if S != 1 {
		goto V
	}
	bm = *(*float64)(unsafe.Add(a, uint32(E)))
	bn = float64(0)
	q = base.F64_gt(bm, bn) | base.F64_lt(bm, bn)
h:
	if q == 0 {
		goto b
	}
	goto m
V:
	V = *(*float64)(unsafe.Add(a, uint32(E)))
	if S&-129 == 67 {
		bN = 0
		bO = *(*int32)(unsafe.Add(a, _consts[0]))
		bP = *(*int32)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(V))))
		q = base.B2i32(bP != bN)
		goto h
	}
	if S == 4 {
		q = base.F64_ne(V, float64(0))
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto h
J:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	Fn2092(m, b+832, b+432, 32872, 1249128)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto K
L:
	b5 = Fn1985(m, ao, 7)
	a = m.M
	s = b5
	goto M
N:
	ar = ap
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(as)
	goto U
t:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	dy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	Fn729(m, b+720, b+240, b+224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dB
	goto k
s:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	du = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn761(m, b+720, b+208, b+192)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dx
	goto k
u:
	cs = Fn1985(m, ax, 72)
	a = m.M
	k = cs
	goto v
x:
	cA = Fn1985(m, aC, 72)
	a = m.M
	g = cA
	goto y
d:
	A = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
W:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
X:
	A = base.I64_extend_i32_u(aH) | -2212217395085312
	goto l
A:
	a5 = 9221120237041090560
	goto B
n:
	cC = 0
	aF = Fn1963(m, cC, 4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aF + cD
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(e, float64(0))
	if uint64(a6) < 4294967296 {
		goto Y
	}
	aG = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aG
	aH = aF
	goto X
Y:
	aG = 1
	goto Z
C:
	a7 = -2243003720663040
	goto D
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, aB, c, j, aC, aD, aE, e, aF, aG, aH, aI, aJ int32
	var k, aK, aL, aM, f, l, aN, aO, aP, g, aQ, aR, aS, aT, aU, n int32
	var aV, aW, aX, h, aY, aZ, a0, o, a1, a2, a3, i, a4, a5 int32
	var d, F, a6, a7, G, a8, a9, p, H, I, J, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, K, L, bj, bk, bl, bm, bn, bo, N, bp, bq, br int64
	var bs, bt, q, bu, bv, r, O, bw, bx, P, by, bz, s, Q, R, S int64
	var T, U, bA, bB, bC, bD, bE, bF, bG, V, W, bH, bI, bJ, bK, bL int64
	var bM, X, bN, bO, bP, bQ, bR, t, bS, bT, u, Y, bU, bV, bW, bX int64
	var bY, bZ, Z, b0, b1, b2, b3, b4, v, b5, b6, w, aa, ab, ac, b7 int64
	var b8, b9, ad, ae, af, ca, cb, cc int64
	var cd, ag, ah, ai, aj, ak, x, ce, cf, cg, ch, y, al, am, an, z float64
	var ci, ao, ap, aq, ar, A, cj, ck, cl, cm, B, as, at, au, C, cn float64
	var co, D, av, aw, ax, E, cp, cq float64
	ay = m.G0
	b = ay - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(az-(b+864)) < 131073 {
		goto h
	}
	Fn465(m, b+864)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aB + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	cd = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	ag = base.F64_convert_i32_u(l1)
	if F != 6 {
		goto u
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	Fn572(m, b+768, b+624)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(G+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
j:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	ch = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	Fn1291(m, b+2912, b+512, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	y = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	al = float64(0)
	if base.F64_gt(y, al)|base.F64_lt(y, al) == 1 {
		goto l
	}
m:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = O
	ci = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ci
	if O != 6 {
		goto x
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	Fn572(m, b+752, b+368)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(P+-1) {
		goto y
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
o:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	cm = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	bP = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn1291(m, b+2912, b+256, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
p:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	B = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = t
	if 1 < uint64(t+-1) {
		goto z
	}
	as = float64(0)
	if base.F64_gt(B, as)|base.F64_lt(B, as) == 1 {
		goto q
	}
r:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	cn = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cn
	if Y != 9 {
		goto A
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn827(m, b+2912, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
B:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = v
	if 1 < uint64(v+-1) {
		goto C
	}
	av = float64(0)
	if base.F64_gt(D, av)|base.F64_lt(D, av) == 1 {
		goto s
	}
t:
	cq = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cq
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	Fn1294(m, b+2912, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2928
	return
a:
	return
u:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	Fn2092(m, b+2912, b+704, 72288, 1252584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cf
	K = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cg = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn1298(m, b+2912, b+688, b+672, b+656, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto k
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	Fn2092(m, b+816, b+592, 72288, 1089720)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ce
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	be = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn1298(m, b+2912, b+576, b+560, b+544, b+528)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
v:
	if G == 0 {
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	j = b + 608
	p = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if p != 1 {
		goto D
	}
	aj = *(*float64)(unsafe.Add(a, uint32(j)))
	ak = float64(0)
	e = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
c:
	if e == 0 {
		goto j
	}
	goto i
D:
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	if p&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[0]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(x))))
		e = base.B2i32(aE != aC)
		goto c
	}
	if p == 4 {
		e = base.F64_ne(x, float64(0))
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
w:
	if q == 0 {
		goto m
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	k = b + 464
	r = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if r != 1 {
		goto E
	}
	am = *(*float64)(unsafe.Add(a, uint32(k)))
	an = float64(0)
	f = base.F64_gt(am, an) | base.F64_lt(am, an)
d:
	if f == 0 {
		goto m
	}
	goto l
E:
	z = *(*float64)(unsafe.Add(a, uint32(k)))
	if r&-129 == 67 {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[0]))
		aM = *(*int32)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(z))))
		f = base.B2i32(aM != aK)
		goto d
	}
	if r == 4 {
		f = base.F64_ne(z, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
x:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn2092(m, b+2912, b+448, 72288, 1252656)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ck
	V = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cl = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn1298(m, b+2912, b+432, b+416, b+400, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn2092(m, b+2912, b+336, 72288, 1089792)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	cj = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cj
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	Fn1298(m, b+2912, b+320, b+304, b+288, b+272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
y:
	if P == 0 {
		goto o
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	l = b + 352
	s = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if s != 1 {
		goto F
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l)))
	ar = float64(0)
	g = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
e:
	if g == 0 {
		goto o
	}
	goto n
F:
	A = *(*float64)(unsafe.Add(a, uint32(l)))
	if s&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[0]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(A))))
		g = base.B2i32(aP != aN)
		goto e
	}
	if s == 4 {
		g = base.F64_ne(A, float64(0))
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
z:
	if t == 0 {
		goto r
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	n = b + 208
	u = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if u != 1 {
		goto G
	}
	at = *(*float64)(unsafe.Add(a, uint32(n)))
	au = float64(0)
	h = base.F64_gt(at, au) | base.F64_lt(at, au)
f:
	if h == 0 {
		goto r
	}
	goto q
G:
	C = *(*float64)(unsafe.Add(a, uint32(n)))
	if u&-129 == 67 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[0]))
		aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(C))))
		h = base.B2i32(aX != aV)
		goto f
	}
	if u == 4 {
		h = base.F64_ne(C, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto f
A:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	Fn2092(m, b+2912, b+192, 46184, 1252728)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = co
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	Fn1291(m, b+2912, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
s:
	cp = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cp
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	Fn1294(m, l0, b+80, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
C:
	if v == 0 {
		goto t
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	o = b + 96
	w = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if w != 1 {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(o)))
	ax = float64(0)
	i = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
g:
	if i == 0 {
		goto t
	}
	goto s
H:
	E = *(*float64)(unsafe.Add(a, uint32(o)))
	if w&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[0]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(E))))
		i = base.B2i32(a3 != a1)
		goto g
	}
	if w == 4 {
		i = base.F64_ne(E, float64(0))
		goto g
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(E) != 0)
	goto g
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, a8, b, ab, k, j, l, ac, a9, ba, bb, ad, q, bc, bd, c int32
	var ae, C, be, bf, bg, af, ag, ah, ai, D, bh, E, F, bi, bj, v int32
	var bk, bl, bm, r, s, bn, bo, bp, G, bq, br, aj, ak, bs, bt, al int32
	var H, I, w, am, bu, bv, an, bw, ao, bx, ap, aq, f, g, h, ar int32
	var by, bz, J, bA, bB, bC, A, bD, as, bE, at, bF, bG, bH, bI, bJ int32
	var K, bK, t, bL, d, au, L, bM, bN, bO, av, aw, ax, ay, N, bP int32
	var O, P, bQ, bR, bS, bT, bU, bV, x, bW, az, u, bX, bY, e, aA int32
	var Q, bZ, b0, b1, aB, aC, aD, aE, R, b2, S, T, b3, b4, y, b5 int32
	var b6, aF, aG, U, aH, aI, b7, V, b8, b9, ca, cb int32
	var i, cc, cd, ce, cf, aJ, n, aK, aL, cg, ch, ci, cj, ck, aM, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aN, cw, cx, cy, cz, cA int64
	var cB, aO, cC, aP, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, aQ, cR, cS, W, cT, cU, B, aR, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, X, c3, c4, aS, o, aT, aU, c5, c6, c7, c8, c9, aV, da int64
	var db, dc, dd, aW, p, aX, aY, de, df, dg, dh, di, aZ, dj, dk, dl int64
	var dm, dn, do, dp int64
	var dq, dr, ds, a0, a1, Y, dt, a2, a3, a4, a5, Z, du, dv, dw, dx float64
	var dy, aa, dz, dA, dB, dC, a6, a7 float64
	_, _, _, _, _ = br, bt, bu, bG, bI
	z = 0
	a8 = m.G0
	b = a8 - 2704
	m.G0 = b
	ab = -1
	k = z
	j = z
	l = z
	ac = z
t:
	if ab == 1 {
		f = k
		g = j
		h = l
		ar = ac
		goto k
	}
	if 33030144 <= uint32(b+640) {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(a9-(b+640)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	Fn465(m, b+640)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	Fn2092(m, b+624, b+376, 99976, 1158552)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ad != 33 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	ce = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
	q = b + 512
	bc = 0
	bd = m.G0
	c = bd - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dq = *(*float64)(unsafe.Add(a, uint32(b+360)))
	C = ae + base.I32_trunc_sat_f64_u(dq)
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be == bc {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bf != 0 {
		goto w
	}
v:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
c:
	aL = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	cg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg
	af = base.I32_wrap_i64(aL)
	if af == 33 {
		goto x
	}
	if af != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
m:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	ag = b + 344
	ah = 7648
	ai = 8
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aM&-129 == 67 {
		goto z
	}
	v = 0
d:
	a1 = base.F64_convert_i32_s(v)
A:
	if base.F64_eq(a1, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn2092(m, b+608, b+328, 100432, 1158624)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if bl != 1 {
		goto B
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
C:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	Y = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_add(Y, float64(1))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	r = b + 600
	s = b + 584
	if base.I32_wrap_i64(aN) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	Fn1983(m, 42, 72808)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 2704
	return
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
e:
	goto F
a:
	b6 = int32(m.ExcTag)
	dp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b6 == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
k:
	if ar != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	Fn2092(m, b+592, b+120, 99976, 1158840)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn1291(m, b+560, b+104, b+88, b+72)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(aQ+-1) {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto o
	}
b:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bH + -1
	goto n
u:
	if ad == 6 {
		goto K
	}
	a0 = float64(0)
L:
	a1 = a0
	goto A
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ae+bg)))
	if n == 0 {
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aK
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aK
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn1964(m, c+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto m
x:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	dr = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto m
z:
	ds = *(*float64)(unsafe.Add(a, uint32(ag)))
	D = base.I32_trunc_sat_f64_u(ds)
	if ah == D {
		v = 1
		goto d
	}
	bh = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi != ai {
		goto M
	}
	if aM == 195 {
		goto N
	}
	bj = Fn2073(m, ah, D, ai)
	a = m.M
	v = bj
	goto d
M:
	v = bh
	goto d
N:
	cl = *(*int64)(unsafe.Add(a, uint32(F+4)))
	cm = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	cn = *(*int64)(unsafe.Add(a, uint32(F+4)))
	co = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	v = base.B2i32(cl == cm) & base.B2i32(cn == co)
	goto d
K:
	a0 = float64(1)
	goto L
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = l
	ct = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	Fn740(m, b+496, b+312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn718(m, b+480, b+296, 100432, b+280, 1158696, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	Fn2092(m, b+464, b+264, 89896, 1158768)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	cC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Y
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	G = b + 616
	if aO != aP {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	dt = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(Y, dt)
P:
	br = 0
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ak
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
	if aj < bs {
		ao = ak
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	bt = 0
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	if al <= H {
		am = H
		goto Q
	}
	I = H
R:
	if I != 0 {
		goto S
	}
	w = 8
T:
	if w < al {
		I = w
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = w
	am = w
Q:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	an = Fn461(m, bv, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = an
	if an != 0 {
		goto U
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	cD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	Fn602(m, l2, b+248, b+232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto P
p:
	bx = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = bx + ao*164 + -164
	aq = b + 396
	if aq == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	f = r
	g = G
	h = s
	ar = 0
	goto k
U:
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	ao = bw
	goto p
S:
	w = I << 1
	goto T
V:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bJ + -1
	c2 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	X = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	K = base.I32_wrap_i64(X)
	if K != 33 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	c3 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	bK = 0
	c4 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	t = b + 416
	bL = m.G0
	d = bL - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(b+216)))
	L = au + base.I32_trunc_sat_f64_u(dw)
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if bM == bK {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bN != 0 {
		goto Y
	}
X:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aS
f:
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c5
	av = base.I32_wrap_i64(aU)
	if av == 33 {
		goto Z
	}
	if av != 6 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
q:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	aw = b + 200
	ax = 7664
	ay = 6
	aV = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aV&-129 == 67 {
		goto ab
	}
	x = 0
g:
	aa = base.F64_convert_i32_s(x)
ac:
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aa
	if base.F64_eq(aa, float64(0)) != 0 {
		goto e
	}
	if X&4294967295 != 7 {
		goto ad
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto e
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	da = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	Fn2092(m, b+592, b+184, 31320, 1158984)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az != 33 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	u = b + 400
	bX = 0
	bY = m.G0
	e = bY - 48
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, uint32(b+168)))
	Q = aA + base.I32_trunc_sat_f64_u(dA)
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bZ == bX {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b0 != 0 {
		goto ag
	}
af:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aW
h:
	aY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
	de = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = de
	aB = base.I32_wrap_i64(aY)
	if aB == 33 {
		goto ah
	}
	if aB != 6 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665131079630323712
r:
	m.G0 = e + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	aC = b + 152
	aD = 7648
	aE = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if aZ&-129 == 67 {
		goto aj
	}
	y = 0
i:
	a7 = base.F64_convert_i32_s(y)
ak:
	if base.F64_eq(a7, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	dn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	Fn1981(m, b+136)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn2092(m, b+448, b+40, 85752, 1158912)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	if B == 0 {
		goto b
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	as = base.B2i32(B != 7) | base.B2i32(base.I32_trunc_sat_f64_u(du) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(as)
	if as != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bE + l1
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(at)+704)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cV
	dv = *(*float64)(unsafe.Add(a, uint32(at)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn1315(m, b+432, b+24, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
J:
	if aQ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	J = b + 56
	W = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if W != 1 {
		goto al
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(J)))
	a5 = float64(0)
	A = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
j:
	if A == 0 {
		goto b
	}
	goto o
al:
	Z = *(*float64)(unsafe.Add(a, uint32(J)))
	if W&-129 == 67 {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[0]))
		bC = *(*int32)(unsafe.Add(a, uint32(bB+base.I32_trunc_sat_f64_u(Z))))
		A = base.B2i32(bC != bA)
		goto j
	}
	if W == 4 {
		A = base.F64_ne(Z, float64(0))
		goto j
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto j
W:
	aa = base.F64_convert_i32_u(base.B2i32(2 < uint32(K&-5)) & base.B2i32(K&-129 != 67))
	goto ac
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(au+bO)))
	if o == 0 {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aT
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aT
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto f
	}
	if o&4398046511104 != 0 {
		Fn1964(m, d+32, o)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
aa:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto q
Z:
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c7
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	dx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	goto q
ab:
	dy = *(*float64)(unsafe.Add(a, uint32(aw)))
	N = base.I32_trunc_sat_f64_u(dy)
	if ax == N {
		x = 1
		goto g
	}
	bP = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = O + N
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ != ay {
		goto am
	}
	if aV == 195 {
		goto an
	}
	bR = Fn2073(m, ax, N, ay)
	a = m.M
	x = bR
	goto g
am:
	x = bP
	goto g
an:
	bS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	bU = *(*int32)(unsafe.Add(a, uint32(P+6)))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	x = base.B2i32(bS == bT) & base.B2i32(bU == bV)
	goto g
ae:
	if az == 6 {
		goto ao
	}
	a6 = float64(0)
ap:
	a7 = a6
	goto ak
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aA+b1)))
	if p == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aX
		goto h
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
		goto h
	}
	if p&4398046511104 != 0 {
		Fn1964(m, e+32, p)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
ai:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665148671816368128
	goto r
ah:
	df = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	dB = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dB))
	goto r
aj:
	dC = *(*float64)(unsafe.Add(a, uint32(aC)))
	R = base.I32_trunc_sat_f64_u(dC)
	if aD == R {
		y = 1
		goto i
	}
	b2 = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = S + R
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b3 != aE {
		goto aq
	}
	if aZ == 195 {
		goto ar
	}
	b4 = Fn2073(m, aD, R, aE)
	a = m.M
	y = b4
	goto i
aq:
	y = b2
	goto i
ar:
	dj = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	dl = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	y = base.B2i32(dj == dk) & base.B2i32(dl == dm)
	goto i
ao:
	a6 = float64(1)
	goto ap
G:
	aF = int32(dp)
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = b + 396
	aI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aI == 0 {
		goto s
	}
	if aH == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == aH {
		goto as
	}
	V = 0
at:
	if V != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+2700))
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+2696))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+2692))
		ab = V
		k = b9
		j = ca
		l = b8
		ac = aG
		goto t
	}
	Fn23(m, U, aG)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	V = aI
	goto at
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, au, i, e, av, aw, ax, ay, az, aA int32
	var aB, aC, B, aD, C, D, p, l, aE, aF, aG, aH, n, aI, aJ, o int32
	var E, F, G, c, aK, aL, H, aM, aN, f, aO, k, q, I, r, aP int32
	var aQ, aR, s, t, u, aS, aT, J, K, aU, aV, aW, aX, aY, aZ, v int32
	var L, g, N, w, a0, a1, a2, O, a3, a4, a5, a6, a7, a8, x, a9 int32
	var ba, bb, bc int32
	var j, bd, be, bf, P, Q, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, R, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, S, T, bI, U, bJ, bK, bL, bM, bN, bO, bP, V, bQ int64
	var bR, W, X, bS, bT, bU, bV, h, bW, y, Y, bX, bY, z, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, Z, aa, cl, cm, ab, ac, ad, ae, af, cn, co, cp int64
	var ag int64
	var cq, cr, cs, ct, ah, cu, cv, cw, cx, cy, cz, d, ai, aj, ak, al float64
	var cA, am, cB, A, an float64
	ao = m.G0
	b = ao - 2816
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ap-(b+736)) < 131073 {
		goto e
	}
	Fn465(m, b+736)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	Fn2092(m, b+2800, b+512, 88336, 1115496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if bf != 1 {
		goto c
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_ne(cq, float64(0)) != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if as == 0 {
		goto j
	}
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	Fn718(m, b+2800, b+496, 88336, b+480, 1115568, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	Fn2092(m, b+2800, b+464, 72792, 1115640)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cr
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + l1
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bl
	cs = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cs
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bn
	Fn2092(m, b+688, b+448, 72792, 1115712)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn2092(m, b+2800, b+432, 86672, 1115784)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Fn2092(m, b+2800, b+416, 76752, 1115856)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ah
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	Fn2092(m, b+656, b+400, 76856, 1115928)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn2092(m, b+2800, b+384, 76840, 1116000)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Fn2092(m, b+2800, b+368, 77176, 1116072)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Fn2092(m, b+2800, b+352, 89944, 1116144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Fn2092(m, b+2800, b+336, 77120, 1116216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	B = b + 640
	aD = 16
	C = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	p = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(aE) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = l + D
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = 7
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l)>>4)))) = uint8(aG)
	n = l
l:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(n)
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aD)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	E = n + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto m
	}
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	cz = *(*float64)(unsafe.Add(a, uint32(b)+640))
	c = i + base.I32_trunc_sat_f64_u(cz)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4680019566582038528
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4680034959744827392
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ct
	aK = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cu
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = cv
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cw
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = cx
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cy
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bH)
	aL = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if H != 0 {
		goto o
	}
	aM = 0
	aN = m.G0
	f = aN - 32
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[29])))
	q = Fn2053(m, k, k)
	a = m.M
	I = k << 3
	if I == aM {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aP, r+89976, I)
p:
	if k < 1 {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 89976
	t = aQ
	u = aR
r:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		J = u
		goto s
	}
	aS = Fn2062(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(aS)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	bI = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = bI
	Fn2059(m, q, t, f)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aT
s:
	K = t + 1
	if k != K {
		s = s + 8
		t = K
		u = J
		goto r
	}
q:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(q)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	Fn994(m, b+2800, b+320, 1055376, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
t:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	Fn236(m, b+2800, l1, b+288, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = d
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	ai = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	if V != 72 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(ai))))
	ak = base.F64_convert_i32_u(aW)
w:
	if base.F64_lt(d, ak) != 0 {
		goto f
	}
x:
	an = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = an
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = base.I64_extend_i32_u(x)
	if x == 72 {
		goto y
	}
	if x == 0 {
		goto z
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	cl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn718(m, b+2800, b+160, 304, b+144, 1116288, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto A
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
B:
	m.G0 = b + 2816
	return
a:
	return
j:
	Fn1983(m, 42, 72808)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = Fn1985(m, D, 7)
	a = m.M
	n = aH
	goto l
m:
	G = E
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(H)
	goto t
f:
	al = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = al
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(v)
	if v != 72 {
		goto C
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	N = base.I32_trunc_sat_f64_u(al)
	w = i + N
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a0) <= uint32(g) {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a1) <= uint32(g) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+a2+g<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	z = 1
	A = base.F64_reinterpret_i64(h)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = A
d:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	Fn144(m, b+2800, l1, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto u
F:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	aY = Fn2087(m, b+240, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != -1 {
		goto x
	}
	goto f
v:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn1299(m, b+2800, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	W = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = aj
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = X
	if W != X {
		goto F
	}
	ak = aj
	goto w
C:
	if v&127 != 67 {
		goto G
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn688(m, b+2800, b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	goto d
g:
	if base.F64_gt(d, float64(0)) != 0 {
		goto H
	}
	L = 0
I:
	g = L
	goto D
H:
	L = -1
	goto I
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn1292(m, b+2800, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(N)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	Fn1086(m, b+2800, b+32, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	z = bY
	A = cB
	goto i
E:
	if h&4398046511104 == 0 {
		goto J
	}
	O = b + 2800
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	y = bW
	am = cA
K:
	if base.I32_wrap_i64(y) != 0 {
		z = y
		A = am
		goto i
	}
	goto b
J:
	y = int64(uint64(h)>>43) & 255
	am = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto K
G:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	Fn1292(m, b+2800, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	goto d
z:
	Fn1983(m, 42, 72808)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	Fn700(m, b+2800, b+208, b+192, b+176)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
A:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto B
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, au, b, I, l, n, t, u, v, J, av, aw, ax, ay, i, o int32
	var p, q, az, w, x, aA, aB, K, L, aC, aD, N, y, z, k, O int32
	var aE, aF, P, aG, Q, aH, R, S, c, d, e, f, g, T, aI, aJ int32
	var aK, aL, A, aM, aN, aO, r, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, B, C, D, a6, U, V, E, W int32
	var X, a7, F, a8, a9, ba, bb, bc, bd int32
	var h, Y, be, bf, bg, Z, bh, aa, ab, ac, ad, ae, bi, bj, bk, bl int64
	var af, ag, ah, bm, bn, ai, bo, bp, G, s, bq, br, bs, bt, aj, ak int64
	var al, bu, bv, bw, bx, by, bz, am, bA, bB, bC, bD, an, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, ao, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var ap, bW, bX int64
	var bY, bZ, b0, b1, aq, ar, as, at, H, b2, b3, b4, b5 float64
	_, _, _, _, _ = aD, aE, aQ, aS, aU
	j = 0
	au = m.G0
	b = au - 2736
	m.G0 = b
	I = -1
	l = j
	n = j
	t = j
	u = j
	v = j
	J = j
l:
	if I == 1 {
		c = l
		d = n
		e = t
		f = u
		g = v
		T = J
		goto g
	}
	if 33030144 <= uint32(b+656) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(av-(b+656)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = v
	Fn465(m, b+656)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ax
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ay + l1
	bY = *(*float64)(unsafe.Add(a, uint32(i)+88))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = l
	o = b + 632
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	p = i + 96
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	q = i + 88
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	Fn2092(m, b+608, b+304, 73096, 1080072)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	bZ = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	w = i + 112
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = w
	x = i + 104
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	Fn2092(m, b+488, b+288, 76344, 1080144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = L
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	if K < aC {
		Q = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = q
	aD = 0
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	if N <= y {
		O = y
		goto m
	}
	z = y
n:
	if z != 0 {
		goto o
	}
	k = 8
p:
	if k < N {
		z = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = k
	O = k
m:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	P = Fn461(m, aF, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = P
	if P != 0 {
		goto q
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 2736
	return
r:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
s:
	if ao == 0 {
		goto t
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto c
a:
	a6 = int32(m.ExcTag)
	bT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a6 == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto w
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	b0 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b0
	if ac != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1983(m, 42, 72808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	aH = *(*int32)(unsafe.Add(a, _consts[23]))
	R = aH + Q*164 + -164
	S = b + 324
	if S == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	c = x
	d = w
	e = o
	f = p
	g = q
	T = 0
	goto g
q:
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = aG
	goto i
o:
	k = z << 1
	goto p
y:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	b2 = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b2
	if al != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1983(m, 42, 72808)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aV + -1
	goto d
w:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aT + -1
	aj = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 1
	goto d
x:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn718(m, b+472, b+272, 73096, b+256, 1080216, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	b1 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = b1
	if af != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1983(m, 42, 72808)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
A:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	ah = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn718(m, b+440, b+240, 76344, b+224, 1080288, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ai+-1) {
		goto B
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto e
	}
C:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1302(m, b+408, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aR + -1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = 2
	goto d
B:
	if ai == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	A = b + 208
	G = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if G != 1 {
		goto D
	}
	as = *(*float64)(unsafe.Add(a, uint32(A)))
	at = float64(0)
	r = base.F64_gt(as, at) | base.F64_lt(as, at)
f:
	if r == 0 {
		goto e
	}
	goto C
D:
	H = *(*float64)(unsafe.Add(a, uint32(A)))
	if G&-129 == 67 {
		aM = 0
		aN = *(*int32)(unsafe.Add(a, _consts[0]))
		aO = *(*int32)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(H))))
		r = base.B2i32(aO != aM)
		goto f
	}
	if G == 4 {
		r = base.F64_ne(H, float64(0))
		goto f
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn718(m, b+360, b+160, 73096, b+144, 1080360, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	b3 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = b3
	if am != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	Fn1983(m, 42, 72808)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn718(m, b+344, b+128, 76344, b+112, 1080432, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	b4 = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	Fn2092(m, b+520, b+96, 76336, 1080504)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	Fn2092(m, b+504, b+80, 76184, 1080576)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	Fn1302(m, b+328, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	if a3 != 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	Fn1981(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if a5 != 2 {
		goto s
	}
	if ao == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2716)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2724)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2728)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2732)) = g
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	B = b + 32
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto j
	}
	if C&2147483519 == 67 {
		goto j
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b5) != 0) != 0 {
		D = B
		goto G
	}
j:
	D = b + 16
G:
	bR = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
u:
	U = int32(bT)
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	W = b + 324
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if X == 0 {
		goto k
	}
	if W == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 == W {
		goto H
	}
	F = 0
I:
	if F != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+2732))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2728))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2724))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2720))
		bc = *(*int32)(unsafe.Add(a, uint32(b)+2716))
		I = F
		l = bb
		n = bc
		t = ba
		u = a9
		v = a8
		J = V
		goto l
	}
	Fn23(m, E, V)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	F = X
	goto I
t:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto c
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, R, S, aR, aS, aT, T, U, aU, aV, V, t, u, j, W int32
	var aW, aX, X, aY, Y, aZ, Z, aa, ab, a0, ac, v, a1, w, a2, a3 int32
	var a4, a5, ad, a6, a7, a8, a9, d, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, ae, x, br, bs, bt, l, e int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, y, bQ, bR, z, bS, bT, bU, bV, bW, n int32
	var af, ag, bX, ah, ai, A, o, bY, bZ, b0, b1, p, b2, b3, q, aj int32
	var ak, al, r, b4, am, b5, b6, f, b7, k, B, an, C, b8, b9, ca int32
	var D, E, F, cb, cc, ao, ap, cd, ce, cf, G, H, I, cg, aq, ar int32
	var J, as, at, ch, K, ci int32
	var c, au, cj, s, ck, cl, g, cm, cn, co, cp, av, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, h, cB, cC, L, cD, cE, cF, N, cG int64
	var cH, cI, cJ, aw, ax, cK, cL, cM, cN, ay, az, cO, cP, aA, aB, cQ int64
	var cR, cS, cT, aC, aD, cU, cV, cW, cX, cY, cZ, aE, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, aF, aG, dc, aH, dd, de, df, aI int64
	var aJ, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var O, dt, P, du, i, aK, aL, aM, aN, Q, dv, dw, dx, dy, aO, aP float64
	var dz, dA, dB, dC float64
	_, _, _, _, _, _, _ = aT, aV, aW, a9, bK, bM, bO
	aQ = m.G0
	b = aQ - 2944
	m.G0 = b
	R = -1
	S = 0
r:
	if R == 1 {
		ab = S
		goto f
	}
	if 33030144 <= uint32(b+896) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aR-(b+896)) < 131073 {
		goto g
	}
	Fn465(m, b+896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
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
	aT = 0
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	U = T + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = U
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	aU = *(*int32)(unsafe.Add(a, _consts[22]))
	if T < aU {
		Y = U
		goto h
	}
	aV = 0
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if V <= t {
		W = t
		goto s
	}
	u = t
t:
	if u != 0 {
		goto u
	}
	j = 8
v:
	if j < V {
		u = j
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = j
	W = j
s:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	X = Fn461(m, aX, W*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = X
	if X != 0 {
		goto w
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 2944
	return
x:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto i
a:
	cg = int32(m.ExcTag)
	dq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cg == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
f:
	if ab != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	O = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = O
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 0
	a0 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ac + l1
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	dt = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dt
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	w = a0
	s = au
	P = float64(0)
j:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn2092(m, b+832, b+280, 73696, 1194264)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if w&1 == 0 {
		a3 = 0
		a4 = Fn1963(m, a3, 6)
		a = m.M
		a5 = *(*int32)(unsafe.Add(a, _consts[0]))
		ad = a4 + a5
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(ad))) = a1 + 254
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	Fn200(m, b+800, b+264, a6, b+248, b+232, b+216)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if s&4294967167 != 67 {
		goto B
	}
	if av&4294967167 != 67 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	Fn2068(m, b+784, b+168, b+152)
	a = m.M
k:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	h = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a9 = base.B2i32(h&-129 != 67)
	if h&-129 != 67 {
		goto l
	}
	d = base.I32_trunc_sat_f64_u(i)
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	if ba != d {
		goto C
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bb
C:
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	if bc != d {
		goto D
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bd
D:
	be = *(*int32)(unsafe.Add(a, _consts[34]))
	if be != d {
		goto E
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = bf
E:
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	if bg != d {
		goto F
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = bh
F:
	bi = *(*int32)(unsafe.Add(a, _consts[38]))
	if bi != d {
		goto G
	}
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bj
G:
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	if bk != d {
		goto H
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bl
H:
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	if bm != d {
		goto I
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = bn
I:
	bo = *(*int32)(unsafe.Add(a, _consts[44]))
	if bo != d {
		goto l
	}
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = bp
l:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn2092(m, b+768, b+136, 101200, 1194336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	if 1 < uint64(L+-1) {
		goto J
	}
	ae = 1
	aK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == ae {
		w = ae
		s = h
		P = i
		goto j
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = O
	if h&-129 != 67 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(i)
	bu = *(*int32)(unsafe.Add(a, _consts[30]))
	if bu != e {
		goto K
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bv
K:
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	if bw != e {
		goto L
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bx
L:
	by = *(*int32)(unsafe.Add(a, _consts[34]))
	if by != e {
		goto M
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = bz
M:
	bA = *(*int32)(unsafe.Add(a, _consts[36]))
	if bA != e {
		goto N
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = bB
N:
	bC = *(*int32)(unsafe.Add(a, _consts[38]))
	if bC != e {
		goto O
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bD
O:
	bE = *(*int32)(unsafe.Add(a, _consts[40]))
	if bE != e {
		goto P
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bF
P:
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	if bG != e {
		goto Q
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = bH
Q:
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	if bI != e {
		goto n
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = bJ
n:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bL + -1
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	aP = O
	n = ac
R:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aP
	af = n + l1
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c6
	dz = *(*float64)(unsafe.Add(a, uint32(af)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dz
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c8
	ag = b + 560
	bX = 2
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[2]))))
	A = ah * 12
	o = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bY) <= uint32(o) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = o + ai
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(o)>>4)))) = uint8(b0)
	p = o
T:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_u(p)
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	q = b3 + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bX)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	aj = p + 16
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto U
	}
	al = ak
V:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = da
	dA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	r = n + base.I32_trunc_sat_f64_u(dA)
	dB = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = dB
	db = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(db)
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(b4)
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if am != 0 {
		goto W
	}
	b5 = 0
	b6 = m.G0
	f = b6 - 32
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[47])))
	B = Fn2053(m, k, k)
	a = m.M
	an = k << 3
	if an == b5 {
		goto X
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+b8, C+104632, an)
X:
	if k < 1 {
		goto Y
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 104632
	E = b9
	F = ca
Z:
	aF = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if aF&-8796093022208 != -1618481116086272 {
		ao = F
		goto aa
	}
	cb = Fn2062(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cb)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
	dc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dc
	Fn2059(m, B, E, f)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cc
aa:
	ap = E + 1
	if k != ap {
		D = D + 8
		E = ap
		F = ao
		goto Z
	}
Y:
	m.G0 = f + 32
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(B)
	dd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn994(m, b+528, b+104, 1060632, b+88)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ab:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	aJ = 4681698520837652480
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	di = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn663(m, b+496, b+72, b+56, b+40)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto x
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	G = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H < 6 {
		goto o
	}
	if H&2147483519 == 67 {
		goto o
	}
	dC = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dC) != 0) != 0 {
		I = G
		goto ac
	}
o:
	I = b + 8
ac:
	do = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto i
h:
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = aZ + Y*164 + -164
	aa = b + 492
	if aa == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = 0
	goto f
w:
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = aY
	goto h
u:
	j = u << 1
	goto v
ad:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bN + -1
	cG = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	bO = 8
	cH = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	Fn2092(m, b+848, b+472, 344, 1194408)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if y < 6 {
		goto c
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
		goto c
	}
	if y|128 == 195 {
		goto c
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	ax = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ax
	cK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	Fn651(m, b+832, b+456, b+440)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
ae:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	az = 4681923370965532672
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	Fn888(m, b+800, b+424, b+408)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if z < 6 {
		goto d
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dw) == 0) != 0 {
		goto d
	}
	if z|128 == 195 {
		goto d
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	aB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	Fn651(m, b+784, b+392, b+376)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
af:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	cU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn888(m, b+768, b+360, b+344)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	Fn2092(m, b+720, b+328, 104120, 1194480)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if cY != 1 {
		goto p
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if cZ != 1 {
		goto p
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aO = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = aO
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
ag:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = base.F64_convert_i32_u(l1)
	n = bW
	goto R
b:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	Fn847(m, b+672, b+200, b+184)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	goto k
B:
	if s != 1 {
		goto b
	}
	if av != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	du = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(P, du)
	goto k
J:
	if L == 0 {
		goto m
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	x = b + 120
	N = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if N != 1 {
		goto ah
	}
	aM = *(*float64)(unsafe.Add(a, uint32(x)))
	aN = float64(0)
	l = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
e:
	if l != 0 {
		w = 1
		s = h
		P = i
		goto j
	}
	goto m
ah:
	Q = *(*float64)(unsafe.Add(a, uint32(x)))
	if N&-129 == 67 {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[0]))
		bt = *(*int32)(unsafe.Add(a, uint32(bs+base.I32_trunc_sat_f64_u(Q))))
		l = base.B2i32(bt != br)
		goto e
	}
	if N == 4 {
		l = base.F64_ne(Q, float64(0))
		goto e
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto e
c:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	goto ae
d:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cT
	goto af
p:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	Fn602(m, b+576, b+312, b+296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	goto ag
S:
	b1 = Fn1985(m, ai, 7)
	a = m.M
	p = b1
	goto T
U:
	al = aj
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(am)
	goto ab
y:
	aq = int32(dq)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 492
	at = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if at == 0 {
		goto q
	}
	if as == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if ch == as {
		goto ai
	}
	K = 0
aj:
	if K != 0 {
		goto ak
	}
	Fn23(m, J, ar)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	R = K
	S = ar
	goto r
q:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	K = at
	goto aj
}
func Fn224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, b, bs, bt, D, n, bu, bv, c, W, E, bw, bx, by, X, Y int32
	var Z, aa, F, bz, G, H, bA, bB, bC, bD, bE, bF, o, ab, bG, bH int32
	var s, ac, I, bI, bJ, bK, t, J, bL, bM, bN, bO, ad, ae, bP, bQ int32
	var af, ag, ah, K, u, bR, bS, bT, p, v, ai, bU, aj, bV, L, ak int32
	var al, bW, bX, am, bY, bZ, b0, b1, an, ao, ap, N, w, b2, b3, b4 int32
	var q, x, aq, b5, ar, b6, O, as, at, b7, b8, au, b9, ca, cb, cc int32
	var cd, av, aw, ax, P, y, ce, cf, cg, r, z, ay, ch, az, ci, Q int32
	var aA, aB, cj, ck, aC, cl, cm, cn int32
	var d, R, aD, co, cp, aE, l, aF, aG, cq, cr, cs, ct, cu, aH, aI int64
	var aJ, cv, cw, cx, cy, cz, aK, S, aL, cA, cB, T, U, aM, aN, cC int64
	var cD, cE, cF, aO, aP, cG, cH, aQ, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, aR, aS, aT, aU, aV, A, aW, aX, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, aY, aZ, a0, a1, a2, a3, a4, a5, B, a6, j, a7 int64
	var a8, a9, c2, e, c3, c4, c5, c6, ba, bb, bc, bd, be, bf, bg, C int64
	var bh, k, bi, bj, bk, c7, f, c8, c9, da, db int64
	var dc, dd, de, df, dg, bl, dh, di, bm, bn, bo, bp, bq, V, dj, dk float64
	var g, h, i float64
	br = m.G0
	b = br - 5248
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bs-(b+1120)) < 131073 {
		goto j
	}
	Fn465(m, b+1120)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
j:
	d = 0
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
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if R == d {
		goto b
	}
	if R != 7 {
		goto x
	}
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto b
	}
x:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD == 0 {
		goto y
	}
	if aD != 7 {
		goto k
	}
	dd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dd) != 0 {
		goto k
	}
y:
	D = base.I32_wrap_i64(R)
	if D != 33 {
		goto z
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cp
	n = b + 864
	bu = 0
	bv = m.G0
	c = bv - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	de = *(*float64)(unsafe.Add(a, uint32(b+480)))
	E = W + base.I32_trunc_sat_f64_u(de)
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if bw == bu {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bx != 0 {
		goto B
	}
A:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
c:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cq
	X = base.I32_wrap_i64(aG)
	if X == 33 {
		goto C
	}
	if X != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665131079630323712
l:
	m.G0 = c + 48
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	Y = b + 464
	Z = 7664
	aa = 6
	aH = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aH&-129 == 67 {
		goto E
	}
	o = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	if o != 0 {
		goto F
	}
	bl = float64(1)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bl
	if o != 0 {
		goto m
	}
n:
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	av = 72
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	P = aw * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	ce = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(ce) <= uint32(y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = y + ax
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(y)>>4)))) = uint8(av)
	r = y
I:
	z = cd + r
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	ba = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	ay = b + 144
	i = *(*float64)(unsafe.Add(a, uint32(ay)))
	bc = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	bd = bc + -1
	if 3 < uint64(bd) {
		goto e
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	be = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(be) {
		goto K
	}
	bf = be
L:
	C = bf
o:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = ck + r
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	if C == 0 {
		goto M
	}
	bh = C
N:
	*(*int64)(unsafe.Add(a, uint32(aC+cj)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	bi = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(r)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	Fn232(m, b+1088, b+128, b+112, b+96, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	Fn742(m, b+752, b+64, b+48, b+32, b+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	Fn1981(m, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	Fn1983(m, 42, 73624)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	an = 72
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[2]))))
	N = ao * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(b2) <= uint32(w) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = w + ap
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(w)>>4)))) = uint8(an)
	q = w
P:
	x = b1 + q
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aZ = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	aq = b + 640
	h = *(*float64)(unsafe.Add(a, uint32(aq)))
	a1 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	a2 = a1 + -1
	if 3 < uint64(a2) {
		goto f
	}
	switch base.I32_wrap_i64(a2) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	a3 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(a3) {
		goto R
	}
	a4 = a3
S:
	B = a4
q:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = b8 + q
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	if B == 0 {
		goto T
	}
	a6 = B
U:
	*(*int64)(unsafe.Add(a, uint32(au+b7)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	a7 = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(q)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	Fn232(m, b+1104, b+624, b+608, b+592, b+576)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c4
	Fn742(m, b+928, b+560, b+544, b+528, b+512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn1981(m, b+496)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 5248
	return
m:
	aI = 4681022870942384128
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aJ
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn604(m, b+3200, b+448, b+432)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(dh, float64(0)) != 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	Fn2092(m, b+1104, b+416, 91480, 1133136)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cz
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	di = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = base.I32_trunc_sat_f64_u(di)
	S = aK & 4294967295
	if S == 7 {
		goto V
	}
	ac = base.B2i32(s != 0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u((base.B2i32(S != 0) | ac) & 1)
X:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aL+-1) {
		goto Y
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto r
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	ab = base.B2i32(uint32(D&-5) < 3) | base.B2i32(D&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(ab)
	if ab != 0 {
		goto n
	}
	goto m
B:
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(W+by)))
	if l == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aF
		goto c
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
		goto c
	}
	if l&4398046511104 != 0 {
		Fn1964(m, c+32, l)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665148671816368128
	goto l
C:
	cr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cs
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	df = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(df))
	goto l
E:
	dg = *(*float64)(unsafe.Add(a, uint32(Y)))
	F = base.I32_trunc_sat_f64_u(dg)
	if Z == F {
		o = 1
		goto d
	}
	bz = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = G + F
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if bA != aa {
		goto Z
	}
	if aH == 195 {
		goto aa
	}
	bB = Fn2073(m, Z, F, aa)
	a = m.M
	o = bB
	goto d
Z:
	o = bz
	goto d
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	bE = *(*int32)(unsafe.Add(a, uint32(H+6)))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	o = base.B2i32(bC == bD) & base.B2i32(bE == bF)
	goto d
F:
	bl = float64(0)
	goto G
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	if s != 0 {
		goto ab
	}
	bm = float64(0)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bm
	if s == 0 {
		goto X
	}
	ac = 1
	goto W
ab:
	bm = float64(1)
	goto ac
r:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto p
	}
	if U != 7 {
		goto ad
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dj) == 0 {
		goto p
	}
ad:
	J = base.I32_wrap_i64(S)
	if J < 6 {
		goto g
	}
	if base.B2i32(J == 7)&base.B2i32(s == 0) != 0 {
		goto g
	}
	if J|128 == 195 {
		goto g
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	aN = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	Fn651(m, b+1072, b+384, b+368)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
ae:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	Fn888(m, b+1056, b+352, b+336)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3200) {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bN-(b+3200)) < 131073 {
		goto s
	}
	Fn465(m, b+3200)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
s:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = ad + l1
	dk = *(*float64)(unsafe.Add(a, uint32(ae)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = dk
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	Fn2092(m, b+3168, b+320, 86240, 1089504)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	Fn1291(m, b+1040, b+304, b+288, b+272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) != 72 {
		goto af
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ag = 72
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[2]))))
	K = af * 12
	u = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(bR) <= uint32(u) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = u + ah
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(u)>>4)))) = uint8(ag)
	p = u
ah:
	v = ad + p
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	ai = b + 192
	g = *(*float64)(unsafe.Add(a, uint32(ai)))
	aR = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto h
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ai
	}
	aT = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aT) {
		goto aj
	}
	aU = aT
ak:
	A = aU
t:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bX + p
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	if A == 0 {
		goto al
	}
	aW = A
am:
	*(*int64)(unsafe.Add(a, uint32(am+bW)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(p)
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	Fn660(m, b+3200, b+176, b+160)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
Y:
	if aL == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	I = b + 400
	T = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if T != 1 {
		goto an
	}
	bp = *(*float64)(unsafe.Add(a, uint32(I)))
	bq = float64(0)
	t = base.F64_gt(bp, bq) | base.F64_lt(bp, bq)
i:
	if t == 0 {
		goto b
	}
	goto r
an:
	V = *(*float64)(unsafe.Add(a, uint32(I)))
	if T&-129 == 67 {
		bI = 0
		bJ = *(*int32)(unsafe.Add(a, _consts[0]))
		bK = *(*int32)(unsafe.Add(a, uint32(bJ+base.I32_trunc_sat_f64_u(V))))
		t = base.B2i32(bK != bI)
		goto i
	}
	if T == 4 {
		t = base.F64_ne(V, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto i
g:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	goto ae
af:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	Fn2092(m, b+1024, b+256, 108416, 1255680)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	Fn1291(m, b+3200, b+240, b+224, b+208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
ag:
	bT = Fn1985(m, ah, ag)
	a = m.M
	p = bT
	goto ah
h:
	A = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ai:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
ao:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	al = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ap:
	A = base.I64_extend_i32_u(al) | -2212217395085312
	goto t
aj:
	aU = 9221120237041090560
	goto ak
u:
	bU = 0
	aj = Fn1963(m, bU, 4)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aj + bV
	aV = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(g, float64(0))
	if uint64(aV) < 4294967296 {
		goto aq
	}
	ak = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	al = aj
	goto ap
aq:
	ak = 1
	goto ar
al:
	aW = -2243003720663040
	goto am
O:
	b4 = Fn1985(m, ap, an)
	a = m.M
	q = b4
	goto P
f:
	B = a1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
as:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
at:
	B = base.I64_extend_i32_u(at) | -2212217395085312
	goto q
R:
	a4 = 9221120237041090560
	goto S
v:
	b5 = 0
	ar = Fn1963(m, b5, 4)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ar + b6
	a5 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(h, float64(0))
	if uint64(a5) < 4294967296 {
		goto au
	}
	as = 2
av:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	at = ar
	goto at
au:
	as = 1
	goto av
T:
	a6 = -2243003720663040
	goto U
H:
	cg = Fn1985(m, ax, av)
	a = m.M
	r = cg
	goto I
e:
	C = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
J:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
aw:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
ax:
	C = base.I64_extend_i32_u(aB) | -2212217395085312
	goto o
K:
	bf = 9221120237041090560
	goto L
w:
	ch = 0
	az = Fn1963(m, ch, 4)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = az + ci
	bg = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(i, float64(0))
	if uint64(bg) < 4294967296 {
		goto ay
	}
	aA = 2
az:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aA
	aB = az
	goto ax
ay:
	aA = 1
	goto az
M:
	bh = -2243003720663040
	goto N
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, av, aw, v, w, x, h, ax, i, j, ay, az, aA int32
	var aB, aC, aD, g, aE, aF, aG, k, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, y, z, A, l, aS, n, o, aT, aU, aV, aW, aX, aY int32
	var d, aZ, a0, a1, B, C, D, p, a2, q, r, a3, a4, a5, a6, a7 int32
	var a8, e, a9, ba, bb, E, F, G, s, bc, t, u, bd, be, bf, bg int32
	var bh, bi, f, bj, bk, bl int32
	var c, bm, bn, H, bo, bp, bq, br, I, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, J, bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, O, P, bR, bS, bT, bU, bV, bW, Q, bX int64
	var bY, bZ, b0, b1, b2, R, b3, b4, b5, b6, b7, b8, b9, ca, S, T int64
	var U, V, cb, cc, cd, ce, W, X, Y, cf, cg, ch, ci, Z, aa, ab int64
	var ac, cj, ck, cl, cm, cn, co, ad, ae, af, cp, cq, cr, cs, ag, ah int64
	var ct, cu, cv, cw, cx, cy, cz, cA, ai, aj, ak, cB, cC, al, am, cD int64
	var cE, cF, cG, an int64
	var ao, cH, cI, cJ, cK, cL, cM, cN, ap, cO, aq, cP, ar float64
	as = m.G0
	b = as - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(at-(b+960)) < 131073 {
		goto g
	}
	Fn465(m, b+960)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	Fn2092(m, b+784, b+656, 102032, 1157040)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+784))
	H = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l3))) = ao
	if base.I32_wrap_i64(H) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto h
	}
l:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	Fn2092(m, b+944, b+640, 320, 1157112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = br
	v = b + 624
	w = 102536
	x = 4
	I = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if I&-129 == 67 {
		goto m
	}
	g = 0
b:
	if g != 0 {
		goto n
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	Fn2092(m, b+912, b+608, 102560, 1157184)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bw != 1 {
		goto i
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_ne(cI, float64(0)) != 0 {
		goto i
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	Fn2092(m, b+880, b+592, 320, 1157256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
j:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	P = 4681783183232991232
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	Fn221(m, b+784, l1, b+448, b+432, b+416)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn2092(m, b+784, b+400, 102560, 1157472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	if base.I32_wrap_i64(Q) != 1 {
		goto o
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bZ
p:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cM = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cM, float64(1))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	if base.I32_wrap_i64(R) == 0 {
		goto q
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	Fn718(m, b+784, b+368, 102560, b+352, 1157544, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	Fn2092(m, b+784, b+336, 102592, 1157616)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	U = 4681785382256246784
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	Fn221(m, b+784, l1, b+320, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	Fn2092(m, b+784, b+272, 102608, 1157688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	y = b + 256
	z = 102624
	A = 4
	Y = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if Y&-129 == 67 {
		goto r
	}
	d = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 2
	if d != 0 {
		goto s
	}
	ap = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ap
	if d != 0 {
		goto u
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	Fn2092(m, b+784, b+240, 102608, 1157760)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = 4681789230546944000
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	Fn221(m, b+784, l1, b+224, b+208, b+192)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
u:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	Fn2092(m, b+784, b+176, 102648, 1157832)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	B = b + 160
	C = 102624
	D = 4
	af = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if af&-129 == 67 {
		goto v
	}
	e = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if e != 0 {
		goto w
	}
	aq = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aq
	if e != 0 {
		goto y
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	Fn2092(m, b+816, b+144, 102648, 1157904)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	ah = 4681790879814385664
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	Fn221(m, b+784, l1, b+128, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cy
y:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn2092(m, b+784, b+80, 102672, 1157976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	E = b + 64
	F = 102624
	G = 4
	ak = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if ak&-129 == 67 {
		goto z
	}
	f = 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	if f != 0 {
		goto A
	}
	ar = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	if f != 0 {
		goto h
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cC
	Fn2092(m, b+800, b+48, 102672, 1158048)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	am = 4681793078837641216
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	Fn221(m, b+784, l1, b+32, b+16, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
h:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 3008
	return
a:
	return
q:
	Fn1983(m, 42, 72808)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cH = *(*float64)(unsafe.Add(a, uint32(v)))
	h = base.I32_trunc_sat_f64_u(cH)
	if w == h {
		g = 1
		goto b
	}
	ax = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = i + h
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay != x {
		goto C
	}
	if I == 195 {
		goto D
	}
	az = Fn2073(m, w, h, x)
	a = m.M
	g = az
	goto b
C:
	g = ax
	goto b
D:
	aA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	g = base.B2i32(aA == aB) & base.B2i32(aC == aD)
	goto b
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn2092(m, b+880, b+576, 320, 1157328)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if k < 6 {
		goto f
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cJ) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	K = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn651(m, b+864, b+560, b+544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
E:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	N = 4680913469535420416
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	Fn888(m, b+848, b+528, b+512)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	Fn2092(m, b+832, b+496, 102560, 1157400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bL != 1 {
		goto k
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bM != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	cK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(cK, cL)
	goto j
f:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	goto E
k:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	Fn602(m, b+896, b+480, b+464)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto j
o:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	Fn740(m, b+784, b+384)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
r:
	cN = *(*float64)(unsafe.Add(a, uint32(y)))
	l = base.I32_trunc_sat_f64_u(cN)
	if z == l {
		d = 1
		goto c
	}
	aS = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT != A {
		goto F
	}
	if Y == 195 {
		goto G
	}
	aU = Fn2073(m, z, l, A)
	a = m.M
	d = aU
	goto c
F:
	d = aS
	goto c
G:
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	d = base.B2i32(aV == aW) & base.B2i32(aX == aY)
	goto c
s:
	ap = float64(0)
	goto t
v:
	cO = *(*float64)(unsafe.Add(a, uint32(B)))
	p = base.I32_trunc_sat_f64_u(cO)
	if C == p {
		e = 1
		goto d
	}
	a2 = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + p
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3 != D {
		goto H
	}
	if af == 195 {
		goto I
	}
	a4 = Fn2073(m, C, p, D)
	a = m.M
	e = a4
	goto d
H:
	e = a2
	goto d
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	e = base.B2i32(a5 == a6) & base.B2i32(a7 == a8)
	goto d
w:
	aq = float64(0)
	goto x
z:
	cP = *(*float64)(unsafe.Add(a, uint32(E)))
	s = base.I32_trunc_sat_f64_u(cP)
	if F == s {
		f = 1
		goto e
	}
	bc = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + s
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if bd != G {
		goto J
	}
	if ak == 195 {
		goto K
	}
	be = Fn2073(m, F, s, G)
	a = m.M
	f = be
	goto e
J:
	f = bc
	goto e
K:
	bf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	bh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	f = base.B2i32(bf == bg) & base.B2i32(bh == bi)
	goto e
A:
	ar = float64(0)
	goto B
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aF, b, aG, aH, u, aI, aJ, aK, aL, v, f, j, aM, aN, F, G int32
	var w, k, aO, aP, aQ, h, l, H, aR, I, aS, x, J, K, aT, aU int32
	var L, aV, aW, aX, N, O, y, n, aY, aZ, a0, i, o, P, a1, Q int32
	var a2, z, R, S, a3, a4, T, a5, a6, a7, p, a8, a9, ba, A, bb int32
	var bc, bd, q, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var g, bp, bq, br, bs, bt, U, bu, bv, V, W, bw, bx, X, by, bz int64
	var bA, bB, bC, bD, bE, Y, Z, aa, ab, ac, r, ad, ae, bF, bG, bH int64
	var bI, bJ, af, ag, ah, bK, bL, bM, bN, bO, bP, ai, aj, ak, al, am int64
	var s, an, ao, bQ, bR, bS, bT, bU, B, C, ap, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, aq, b5, b6, D, b7, b8, b9, ar, t, as, ca int64
	var cb, cc, cd, ce, cf, cg, ch, at, au, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, av, aw, cw, cx, cy, cz, cA, cB, ax int64
	var ay, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, az int64
	var cM, cN, aA, cO, cP, cQ, c, cR, d, cS, cT, e, cU, cV, aB, aC float64
	var aD, aE, E, cW float64
	aF = m.G0
	b = aF - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aG-(b+896)) < 131073 {
		goto h
	}
	Fn465(m, b+896)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	u = 1
	bp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if bp != 1 {
		goto q
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.F64_eq(cM, float64(0)) != 0 {
		p = u
		goto c
	}
q:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = br
	Fn2092(m, b+2944, b+704, 100000, 1154736)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if aJ != 7 {
		goto r
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		p = u
		goto c
	}
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	Fn2092(m, b+2944, b+688, 89536, 1154808)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aA
	if base.I32_wrap_i64(U) != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		p = u
		goto c
	}
s:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	Fn2092(m, b+2944, b+672, 88664, 1154880)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cO
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = v + l1
	W = V & 4294967295
	j = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cP = *(*float64)(unsafe.Add(a, uint32(l7)))
	bx = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(l8)))
	c = float64(0)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = c
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = X
	if bw != X {
		goto t
	}
	if base.F64_lt(c, cP) != 0 {
		goto i
	}
u:
	p = 0
c:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	Fn2092(m, b+2944, b+400, 101296, 1154952)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = b0
	*(*float64)(unsafe.Add(a, uint32(l7))) = cV
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 0 {
		goto v
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b4
	Fn718(m, b+2944, b+384, 101296, b+368, 1155024, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aq+-1) {
		goto w
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l6)))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto j
	}
k:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cv
	if p != 0 {
		goto x
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn276(m, b+2944, l1, b+144, b+128, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
d:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn718(m, b+2944, b+16, 101296, b, 1155456, 1)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		m.G0 = b + 2960
		return
	}
a:
	return
i:
	if bx != 1 {
		goto l
	}
	if base.F64_ne(c, cQ) != 0 {
		goto l
	}
	if W != 72 {
		goto y
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bC
	cR = *(*float64)(unsafe.Add(a, uint32(f)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cR
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[2]))))
	w = j * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(aO) <= uint32(k) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = k + G
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(k)>>4)))) = uint8(F)
	h = k
A:
	l = v + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	H = b + 560
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	Y = *(*int64)(unsafe.Add(a, uint32(H)+8))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto e
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	aa = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aa) {
		goto C
	}
	ab = aa
D:
	r = ab
m:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aU + h
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	if r == 0 {
		goto E
	}
	ad = r
F:
	*(*int64)(unsafe.Add(a, uint32(L+aT)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	Fn660(m, b+2944, b+544, b+528)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
t:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bB
	aM = Fn2087(m, b+656, b+640)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto u
	}
	goto i
l:
	if W != 72 {
		goto G
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3008)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	cT = *(*float64)(unsafe.Add(a, uint32(f)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cT
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[2]))))
	y = j * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(aY) <= uint32(n) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = n + O
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(n)>>4)))) = uint8(N)
	i = n
I:
	o = v + i
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	P = b + 448
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	ai = *(*int64)(unsafe.Add(a, uint32(P)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	ak = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ak) {
		goto K
	}
	al = ak
L:
	s = al
n:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a4 + i
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	if s == 0 {
		goto M
	}
	an = s
N:
	*(*int64)(unsafe.Add(a, uint32(T+a3)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(i)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	Fn660(m, b+2944, b+432, b+416)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
y:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	Fn2092(m, b+864, b+624, 108416, 1257336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	cS = *(*float64)(unsafe.Add(a, uint32(f)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cS
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	Fn1291(m, b+2944, b+608, b+592, b+576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
z:
	aQ = Fn1985(m, G, F)
	a = m.M
	h = aQ
	goto A
e:
	r = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
B:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	r = base.I64_extend_i32_u(K) | -2212217395085312
	goto m
C:
	ab = 9221120237041090560
	goto D
o:
	aR = 0
	I = Fn1963(m, aR, 4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	x = I + aS
	ac = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(d, float64(0))
	if uint64(ac) < 4294967296 {
		goto Q
	}
	J = 2
R:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	K = I
	goto P
Q:
	J = 1
	goto R
E:
	ad = -2243003720663040
	goto F
G:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	Fn2092(m, b+2944, b+512, 108416, 1257408)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	cU = *(*float64)(unsafe.Add(a, uint32(f)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cU
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3008)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	Fn1291(m, b+2944, b+496, b+480, b+464)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
H:
	a0 = Fn1985(m, O, N)
	a = m.M
	i = a0
	goto I
f:
	s = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
J:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	s = base.I64_extend_i32_u(S) | -2212217395085312
	goto n
K:
	al = 9221120237041090560
	goto L
p:
	a1 = 0
	Q = Fn1963(m, a1, 4)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Q + a2
	am = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(am) < 4294967296 {
		goto U
	}
	R = 2
V:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	S = Q
	goto T
U:
	R = 1
	goto V
M:
	an = -2243003720663040
	goto N
W:
	Fn1983(m, 42, 72808)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1983(m, 42, 72808)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	Fn2092(m, b+2944, b+336, 99960, 1155096)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = b9
	*(*float64)(unsafe.Add(a, uint32(l4))) = cW
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	Fn246(m, b+2944, l1, b+320, b+304, b+288)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	if bf == 0 {
		goto W
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	Fn718(m, b+848, b+272, 99960, b+256, 1155312, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn276(m, b+2944, l1, b+240, b+224, b+208, b+192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	Fn718(m, b+2944, b+176, 99960, b+160, 1155384, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
w:
	if aq == 0 {
		goto k
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	A = b + 352
	D = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if D != 1 {
		goto X
	}
	aD = *(*float64)(unsafe.Add(a, uint32(A)))
	aE = float64(0)
	q = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
g:
	if q == 0 {
		goto k
	}
	goto j
X:
	E = *(*float64)(unsafe.Add(a, uint32(A)))
	if D&-129 == 67 {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[0]))
		bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(E))))
		q = base.B2i32(bd != bb)
		goto g
	}
	if D == 4 {
		q = base.F64_ne(E, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(E) != 0)
	goto g
x:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	ay = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ay
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn315(m, b+2944, l1, b+80, b+64, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, aW, aX, B, l, aY, aZ, t, n, a0, e, U, V, a1 int32
	var C, u, o, a2, f, W, X, a3, D, v, p, a4, g, Y, Z, a5 int32
	var E, w, q, a6, h, aa, ab, a7, F, x, r, a8, i, ac, ad, a9 int32
	var G, y, s, ba, j, ae, af, bb, H, bc, ag, bd, be, bf, bg, ah int32
	var bh, bi, bj, bk, ai, bl, bm, bn, bo, aj, bp, bq, br, bs, ak, bt int32
	var bu, bv, bw, al, bx, by, bz, bA, am, an, ao, L, I, bB, bC, bD int32
	var z, J, ap, bE, aq, bF, N, ar, as, bG, bH, at, bI, bJ, bK, bL int32
	var au, bM, bN, bO int32
	var av, bP, bQ, aw, O, bR, bS, ax, ay, bT, bU, bV, bW, bX, P, bY int64
	var bZ, az, aA, b0, b1, b2, b3, b4, Q, b5, b6, aB, aC, b7, b8, b9 int64
	var ca, cb, R, cc, cd, aD, aE, ce, cf, cg, ch, ci, S, cj, ck, aF int64
	var aG, cl, cm, cn, co, cp, T, cq, cr, aH, aI, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aJ, aK int64
	var aL, aM, aN, aO, aP, K, aQ, k, aR, aS, aT, c1, c, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da int64
	var A, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp float64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, d float64
	var dF float64
	_, _ = aY, aZ
	aU = m.G0
	b = aU - 4992
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aV-(b+864)) < 131073 {
		goto l
	}
	Fn465(m, b+864)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	Fn2092(m, b+848, b+576, 90312, 1118952)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if aw != 1 {
		goto v
	}
	if base.F64_eq(A, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(A, float64(1)) != 0 {
		goto b
	}
	if base.F64_eq(A, float64(3)) != 0 {
		goto b
	}
	if base.F64_ne(A, float64(2)) != 0 {
		goto d
	}
b:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bL + l1
	dF = *(*float64)(unsafe.Add(a, uint32(au)+1288))
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(au)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dF
	if 33030144 <= uint32(b+2944) {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bM-(b+2944)) < 131073 {
		goto m
	}
	Fn465(m, b+2944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
m:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn144(m, b+2928, l1, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 4992
	return
a:
	return
d:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	ax = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	t = b + 560
	n = b + 544
	a0 = m.G0
	e = a0 - 32
	m.G0 = e
	ay = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if ay != O {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(n)+8))
	db = *(*float64)(unsafe.Add(a, uint32(t)))
	dc = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(bT == 1) & base.F64_eq(db, dc)
e:
	m.G0 = e + 32
	if C != 0 {
		goto x
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	az = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	u = b + 496
	o = b + 480
	a2 = m.G0
	f = a2 - 32
	m.G0 = f
	aA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aA != P {
		goto y
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	df = *(*float64)(unsafe.Add(a, uint32(u)))
	dg = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(b0 == 1) & base.F64_eq(df, dg)
f:
	m.G0 = f + 32
	if D != 0 {
		goto z
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	aB = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	v = b + 432
	p = b + 416
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	aC = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if aC != Q {
		goto A
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	dj = *(*float64)(unsafe.Add(a, uint32(v)))
	dk = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(b7 == 1) & base.F64_eq(dj, dk)
g:
	m.G0 = g + 32
	if E != 0 {
		goto B
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	cc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	aD = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	w = b + 368
	q = b + 352
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	aE = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if aE != R {
		goto C
	}
	ce = *(*int64)(unsafe.Add(a, uint32(q)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(w)))
	do = *(*float64)(unsafe.Add(a, uint32(q)))
	F = base.B2i32(ce == 1) & base.F64_eq(dn, do)
h:
	m.G0 = h + 32
	if F != 0 {
		goto D
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	aF = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	x = b + 304
	r = b + 288
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	aG = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if aG != S {
		goto E
	}
	cl = *(*int64)(unsafe.Add(a, uint32(r)+8))
	dr = *(*float64)(unsafe.Add(a, uint32(x)))
	ds = *(*float64)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(cl == 1) & base.F64_eq(dr, ds)
i:
	m.G0 = i + 32
	if G != 0 {
		goto F
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	cq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	aH = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	y = b + 240
	s = b + 224
	ba = m.G0
	j = ba - 32
	m.G0 = j
	aI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aI != T {
		goto G
	}
	cs = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(y)))
	dw = *(*float64)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(cs == 1) & base.F64_eq(dv, dw)
j:
	m.G0 = j + 32
	if H == 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bc + l1
	dz = *(*float64)(unsafe.Add(a, uint32(ag)+1384))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cx
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dz
	if 33030144 <= uint32(b+2944) {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bd-(b+2944)) < 131073 {
		goto n
	}
	Fn465(m, b+2944)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
n:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	Fn144(m, b+2928, l1, b+208, b+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
v:
	B = base.I32_trunc_sat_f64_u(A)
	l = base.I32_wrap_i64(aw)
	aY = base.B2i32(l != 1)
	if l != 1 {
		goto I
	}
	if B == 0 {
		goto b
	}
I:
	if l != 1 {
		goto J
	}
	if B == 1 {
		goto b
	}
J:
	aZ = base.B2i32(l != 1)
	if l != 1 {
		goto K
	}
	if B == 3 {
		goto b
	}
K:
	if l != 1 {
		goto d
	}
	if B == 2 {
		goto b
	}
	goto d
H:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	am = 72
	an = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	L = an * 12
	I = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(bB) <= uint32(I) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = I + ao
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(I)>>4)))) = uint8(am)
	z = I
M:
	J = bA + z
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	aJ = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	ap = b + 176
	d = *(*float64)(unsafe.Add(a, uint32(ap)))
	aL = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto k
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto N
	}
	aN = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aN) {
		goto O
	}
	aO = aN
P:
	K = aO
o:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bH + z
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	if K == 0 {
		goto Q
	}
	aQ = K
R:
	*(*int64)(unsafe.Add(a, uint32(at+bG)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	aR = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(z)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn232(m, b+832, b+160, b+144, b+128, b+112)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	Fn742(m, b+640, b+96, b+80, b+64, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	Fn1981(m, b+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bw + l1
	dE = *(*float64)(unsafe.Add(a, uint32(al)+1368))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(al)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cW
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dE
	if 33030144 <= uint32(b+2944) {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bx-(b+2944)) < 131073 {
		goto p
	}
	Fn465(m, b+2944)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
p:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	Fn144(m, b+2928, l1, b+272, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
D:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bs + l1
	dD = *(*float64)(unsafe.Add(a, uint32(ak)+1352))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dD
	if 33030144 <= uint32(b+2944) {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bt-(b+2944)) < 131073 {
		goto q
	}
	Fn465(m, b+2944)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cV
	Fn144(m, b+2928, l1, b+336, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
B:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bo + l1
	dC = *(*float64)(unsafe.Add(a, uint32(aj)+1336))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+1344)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dC
	if 33030144 <= uint32(b+2944) {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bp-(b+2944)) < 131073 {
		goto r
	}
	Fn465(m, b+2944)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
r:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cQ
	Fn144(m, b+2928, l1, b+400, b+384)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
z:
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bk + l1
	dB = *(*float64)(unsafe.Add(a, uint32(ai)+1320))
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+1328)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dB
	if 33030144 <= uint32(b+2944) {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bl-(b+2944)) < 131073 {
		goto s
	}
	Fn465(m, b+2944)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
s:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	Fn144(m, b+2928, l1, b+464, b+448)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
x:
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bg + l1
	dA = *(*float64)(unsafe.Add(a, uint32(ah)+1304))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dA
	if 33030144 <= uint32(b+2944) {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bh-(b+2944)) < 131073 {
		goto t
	}
	Fn465(m, b+2944)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
t:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	Fn144(m, b+2928, l1, b+528, b+512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
w:
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = base.I32_wrap_i64(ay)
	if V&-129 != 67 {
		goto S
	}
	if U&-129 == 67 {
		bU = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bX
		a1 = Fn2075(m, e+16, e)
		a = m.M
		C = a1
		goto e
	}
S:
	if V != U {
		C = 0
		goto e
	}
	dd = *(*float64)(unsafe.Add(a, uint32(t)))
	de = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(dd) == base.I32_trunc_sat_f64_u(de))
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	X = base.I32_wrap_i64(aA)
	if X&-129 != 67 {
		goto T
	}
	if W&-129 == 67 {
		b1 = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = b2
		b3 = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(f))) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
		a3 = Fn2075(m, f+16, f)
		a = m.M
		D = a3
		goto f
	}
T:
	if X != W {
		D = 0
		goto f
	}
	dh = *(*float64)(unsafe.Add(a, uint32(u)))
	di = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(base.I32_trunc_sat_f64_u(dh) == base.I32_trunc_sat_f64_u(di))
	goto f
A:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = base.I32_wrap_i64(aC)
	if Z&-129 != 67 {
		goto U
	}
	if Y&-129 == 67 {
		b8 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = b9
		ca = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(g))) = ca
		cb = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cb
		a5 = Fn2075(m, g+16, g)
		a = m.M
		E = a5
		goto g
	}
U:
	if Z != Y {
		E = 0
		goto g
	}
	dl = *(*float64)(unsafe.Add(a, uint32(v)))
	dm = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(dl) == base.I32_trunc_sat_f64_u(dm))
	goto g
C:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = base.I32_wrap_i64(aE)
	if ab&-129 != 67 {
		goto V
	}
	if aa&-129 == 67 {
		cf = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ci
		a7 = Fn2075(m, h+16, h)
		a = m.M
		F = a7
		goto h
	}
V:
	if ab != aa {
		F = 0
		goto h
	}
	dp = *(*float64)(unsafe.Add(a, uint32(w)))
	dq = *(*float64)(unsafe.Add(a, uint32(q)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(dp) == base.I32_trunc_sat_f64_u(dq))
	goto h
E:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = base.I32_wrap_i64(aG)
	if ad&-129 != 67 {
		goto W
	}
	if ac&-129 == 67 {
		cm = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = cn
		co = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(i))) = co
		cp = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cp
		a9 = Fn2075(m, i+16, i)
		a = m.M
		G = a9
		goto i
	}
W:
	if ad != ac {
		G = 0
		goto i
	}
	dt = *(*float64)(unsafe.Add(a, uint32(x)))
	du = *(*float64)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(dt) == base.I32_trunc_sat_f64_u(du))
	goto i
G:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = base.I32_wrap_i64(aI)
	if af&-129 != 67 {
		goto X
	}
	if ae&-129 == 67 {
		ct = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ct
		cu = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cw
		bb = Fn2075(m, j+16, j)
		a = m.M
		H = bb
		goto j
	}
X:
	if af != ae {
		H = 0
		goto j
	}
	dx = *(*float64)(unsafe.Add(a, uint32(y)))
	dy = *(*float64)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(dx) == base.I32_trunc_sat_f64_u(dy))
	goto j
L:
	bD = Fn1985(m, ao, am)
	a = m.M
	z = bD
	goto M
k:
	K = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto o
N:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto k
	}
Y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Z:
	K = base.I64_extend_i32_u(as) | -2212217395085312
	goto o
O:
	aO = 9221120237041090560
	goto P
u:
	bE = 0
	aq = Fn1963(m, bE, 4)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aq + bF
	aP = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(d, float64(0))
	if uint64(aP) < 4294967296 {
		goto aa
	}
	ar = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ar
	as = aq
	goto Z
aa:
	ar = 1
	goto ab
Q:
	aQ = -2243003720663040
	goto R
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bZ, b, b0, b1, az, q, b2, b3, c, aA, Y, b4, b5, b6, aB, aC int32
	var aD, aE, Z, b7, aa, ab, b8, b9, ca, cb, cc, cd, x, ce, cf, aF int32
	var ac, cg, aG, ch, aH, aI, aJ, aK, ad, ci, ae, af, cj, ck, cl, cm int32
	var cn, co, y, cp, cq, aL, aM, aN, aO, ag, cr, ah, ai, cs, ct, cu int32
	var cv, cw, cx, z, aj, cy, cz, cA, J, cB, cC, aP, aQ, aR, aS, ak int32
	var cD, al, am, cE, cF, cG, cH, cI, cJ, A, aT, aU, aV, aW, an, K int32
	var cK, cL, cM, B, L, aX, cN, aY, cO, ao, aZ, a0, cP, cQ, a1, cR int32
	var cS, cT, a2, ap, a3, cU, C, r, cV, f, a4, a5, cW, N, a6, a7 int32
	var a8, aq, cX, ar, as, cY, cZ, c0, c1, c2, c3, D, c4, c5, a9, E int32
	var s, c6, g, ba, bb, c7, O, c8, c9, bc, F, t, da, h, bd, be int32
	var db, P, dc, G, u, dd, i, bf, bg, de, Q, df, dg, bh, dh, H int32
	var v, di, j, bi, bj, dj, R, dk, I, w, dl, k, bk, bl, dm, S int32
	var dn, do, dp, bm, at, dq, dr, bn, ds, bo, dt, du, bp int32
	var T, o, bq, dv, dw, br, p, bs, bt, dx, dy, dz, dA, d, dB, bu int64
	var dC, dD, bv, dE, dF, bw, bx, dG, dH, au, dI, dJ, by, dK, dL, bz int64
	var bA, bB, bC, bD, U, bE, l, bF, dM, dN, dO, V, dP, dQ, bG, dR int64
	var dS, dT, dU, dV, dW, dX, bH, bI, bJ, bK, dY, dZ, bL, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, bM, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, av, W, ej, bN, ek, el, em, en, eo, ep, eq, er, es, X, et int64
	var eu, bO, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bP, eG, eH int64
	var eI, eJ, eK, eL, eM, bQ, eN, eO, eP, eQ, eR, bR int64
	var eS, eT, eU, n, eV, eW, eX, eY, eZ, e0, e1, e2, bS, bT, bU, bV float64
	var aw, ax, e3, e4, e, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff float64
	var fg, fh, fi, fj, fk, fl, ay, fm, fn, fo, fp, fq, fr, fs, ft, fu float64
	var fv, fw, fx, fy, bW, bX, bY, fz float64
	bZ = m.G0
	b = bZ - 4800
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(b0-(b+704)) < 131073 {
		goto s
	}
	Fn465(m, b+704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
s:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = T
	o = 195
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = base.I32_wrap_i64(bq)
	switch az {
	case 0:
		goto H
	case 1:
		n = float64(2784)
		d = o
		goto b
	case 2:
		goto I
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 33:
		goto M
	case 67:
		goto t
	default:
	}
	if az == 195 {
		goto t
	}
J:
	n = float64(7664)
	d = o
b:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	dB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dB
	aC = b + 496
	aD = 240
	aE = 6
	bu = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if bu&-129 == 67 {
		goto N
	}
	x = 0
d:
	if x == 0 {
		goto O
	}
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ce-(b+2752)) < 131073 {
		goto u
	}
	Fn465(m, b+2752)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
u:
	aF = 4
	ac = base.I32_trunc_sat_f64_u(eW) << (uint(aF) % 32)
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cg + base.I32_trunc_sat_f64_u(eX)
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51]))) = ch
	if bq&4294967295 == 195 {
		goto P
	}
	aH = 5
Q:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))) = aH
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[53]))) = base.F64_convert_i32_u(aG + 4)
c:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 4800
	return
a:
	return
t:
	n = float64(240)
	d = o
	goto b
M:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	q = b + 2752
	b2 = 0
	b3 = m.G0
	c = b3 - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = *(*float64)(unsafe.Add(a, uint32(b+512)))
	Y = aA + base.I32_trunc_sat_f64_u(eS)
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b4 == b2 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if b5 != 0 {
		goto S
	}
R:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = br
e:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	dx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dx
	aB = base.I32_wrap_i64(bt)
	if aB == 33 {
		goto T
	}
	if aB != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
v:
	m.G0 = c + 48
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	n = eU
	d = dA
	goto b
K:
	n = float64(69544)
	d = o
	goto b
L:
	n = float64(69528)
	d = o
	goto b
H:
	n = float64(2584)
	d = o
	goto b
I:
	n = float64(69512)
	d = o
	goto b
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aA+b6)))
	if p == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bs
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn1964(m, c+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto v
T:
	dy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dz
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	eT = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eT))
	goto v
O:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	aI = b + 480
	aJ = 2784
	aK = 6
	bv = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if bv&-129 == 67 {
		goto V
	}
	y = 0
f:
	if y == 0 {
		goto W
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 33030144 <= uint32(b+2752) {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cp-(b+2752)) < 131073 {
		goto w
	}
	Fn465(m, b+2752)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
w:
	aL = base.I32_trunc_sat_f64_u(eZ) << 4
	*(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[52]))) = 3
	*(*float64)(unsafe.Add(a, uint32(aL)+uint32(_consts[53]))) = e0
	goto c
N:
	eV = *(*float64)(unsafe.Add(a, uint32(aC)))
	Z = base.I32_trunc_sat_f64_u(eV)
	if aD == Z {
		x = 1
		goto d
	}
	b7 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aa + Z
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b8 != aE {
		goto X
	}
	if bu == 195 {
		goto Y
	}
	b9 = Fn2073(m, aD, Z, aE)
	a = m.M
	x = b9
	goto d
X:
	x = b7
	goto d
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa+244)))
	cc = *(*int32)(unsafe.Add(a, uint32(ab+6)))
	cd = *(*int32)(unsafe.Add(a, uint32(aa+246)))
	x = base.B2i32(ca == cb) & base.B2i32(cc == cd)
	goto d
P:
	aH = aF
	goto Q
W:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	aM = b + 464
	aN = 69512
	aO = 7
	bw = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if bw&-129 == 67 {
		goto Z
	}
	z = 0
g:
	if z == 0 {
		goto aa
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bx+-1) {
		goto ab
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto j
	}
	ax = float64(1)
x:
	if 33030144 <= uint32(b+2752) {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cB-(b+2752)) < 131073 {
		goto y
	}
	Fn465(m, b+2752)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
y:
	aP = base.I32_trunc_sat_f64_u(e2) << 4
	*(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[52]))) = 2
	*(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[53]))) = ax
	goto c
V:
	eY = *(*float64)(unsafe.Add(a, uint32(aI)))
	ad = base.I32_trunc_sat_f64_u(eY)
	if aJ == ad {
		y = 1
		goto f
	}
	ci = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ae + ad
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if cj != aK {
		goto ac
	}
	if bv == 195 {
		goto ad
	}
	ck = Fn2073(m, aJ, ad, aK)
	a = m.M
	y = ck
	goto f
ac:
	y = ci
	goto f
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ae+2788)))
	cn = *(*int32)(unsafe.Add(a, uint32(af+6)))
	co = *(*int32)(unsafe.Add(a, uint32(ae+2790)))
	y = base.B2i32(cl == cm) & base.B2i32(cn == co)
	goto f
aa:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	aQ = b + 432
	aR = 69560
	aS = 6
	by = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if by&-129 == 67 {
		goto ae
	}
	A = 0
h:
	if A == 0 {
		goto af
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aV = 72
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	an = aU * 12
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(cK) <= uint32(K) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = K + aW
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(K)>>4)))) = uint8(aV)
	B = K
ah:
	L = aT + B
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	aX = b + 416
	e = *(*float64)(unsafe.Add(a, uint32(aX)))
	bz = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto k
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ai
	}
	bB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bB) {
		goto aj
	}
	bC = bB
ak:
	U = bC
z:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = cQ + B
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	if U == 0 {
		goto al
	}
	bE = U
am:
	*(*int64)(unsafe.Add(a, uint32(a1+cP)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(B)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	dO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn750(m, b+2752, b+400, b+384, b+368, b+352)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if 33030144 <= uint32(b+2752) {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cS-(b+2752)) < 131073 {
		goto A
	}
	Fn465(m, b+2752)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
A:
	a2 = 4
	ap = base.I32_trunc_sat_f64_u(e4) << (uint(a2) % 32)
	a3 = aT + base.I32_trunc_sat_f64_u(e5)
	cU = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51]))) = cU
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[53]))) = base.F64_convert_i32_u(a3 + a2)
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52]))) = 11
	goto c
Z:
	e1 = *(*float64)(unsafe.Add(a, uint32(aM)))
	ag = base.I32_trunc_sat_f64_u(e1)
	if aN == ag {
		z = 1
		goto g
	}
	cr = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = ah + ag
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cs != aO {
		goto an
	}
	if bw == 195 {
		goto ao
	}
	ct = Fn2073(m, aN, ag, aO)
	a = m.M
	z = ct
	goto g
an:
	z = cr
	goto g
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[54])))
	cw = *(*int32)(unsafe.Add(a, uint32(ai+7)))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
	z = base.B2i32(cu == cv) & base.B2i32(cw == cx)
	goto g
j:
	ax = float64(0)
	goto x
ab:
	if bx == 0 {
		goto j
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	aj = b + 448
	au = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if au != 1 {
		goto ap
	}
	bU = *(*float64)(unsafe.Add(a, uint32(aj)))
	bV = float64(0)
	J = base.F64_gt(bU, bV) | base.F64_lt(bU, bV)
l:
	if J == 0 {
		goto j
	}
	ax = float64(1)
	goto x
ap:
	aw = *(*float64)(unsafe.Add(a, uint32(aj)))
	if au&-129 == 67 {
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[0]))
		cA = *(*int32)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(aw))))
		J = base.B2i32(cA != cy)
		goto l
	}
	if au == 4 {
		J = base.F64_ne(aw, float64(0))
		goto l
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto l
af:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	C = b + 336
	r = b + 320
	cV = m.G0
	f = cV - 32
	m.G0 = f
	bG = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if bG != 1 {
		goto aq
	}
	dR = *(*int64)(unsafe.Add(a, uint32(r)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(C)))
	e7 = *(*float64)(unsafe.Add(a, uint32(r)))
	N = base.B2i32(dR == 1) & base.F64_eq(e6, e7)
m:
	m.G0 = f + 32
	if N != 0 {
		goto ar
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dX
	a6 = b + 304
	a7 = 69544
	a8 = 6
	bH = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bH&-129 == 67 {
		goto as
	}
	D = 0
i:
	if D == 0 {
		goto at
	}
ar:
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(c4-(b+2752)) < 131073 {
		goto B
	}
	Fn465(m, b+2752)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
B:
	a9 = base.I32_trunc_sat_f64_u(fb) << 4
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[52]))) = bI
	*(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[53]))) = bI
	goto c
ae:
	e3 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	ak = base.I32_trunc_sat_f64_u(e3)
	if aR == ak {
		A = 1
		goto h
	}
	cD = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = al + ak
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if cE != aS {
		goto au
	}
	if by == 195 {
		goto av
	}
	cF = Fn2073(m, aR, ak, aS)
	a = m.M
	A = cF
	goto h
au:
	A = cD
	goto h
av:
	cG = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[56])))
	cI = *(*int32)(unsafe.Add(a, uint32(am+6)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[57])))
	A = base.B2i32(cG == cH) & base.B2i32(cI == cJ)
	goto h
ag:
	cM = Fn1985(m, aW, aV)
	a = m.M
	B = cM
	goto ah
k:
	U = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto z
ai:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
aw:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ax:
	U = base.I64_extend_i32_u(a0) | -2212217395085312
	goto z
aj:
	bC = 9221120237041090560
	goto ak
C:
	cN = 0
	aY = Fn1963(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = aY + cO
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(e, float64(0))
	if uint64(bD) < 4294967296 {
		goto ay
	}
	aZ = 2
az:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aZ
	a0 = aY
	goto ax
ay:
	aZ = 1
	goto az
al:
	bE = -2243003720663040
	goto am
at:
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	E = b + 288
	s = b + 272
	c6 = m.G0
	g = c6 - 32
	m.G0 = g
	bL = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if bL != 1 {
		goto aA
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(E)))
	fd = *(*float64)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(d0 == 1) & base.F64_eq(fc, fd)
n:
	m.G0 = g + 32
	if O == 0 {
		goto aB
	}
	fg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(c8-(b+2752)) < 131073 {
		goto D
	}
	Fn465(m, b+2752)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
D:
	bc = base.I32_trunc_sat_f64_u(fg) << 4
	*(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[53]))) = 0
	goto c
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = base.I32_wrap_i64(bG)
	if a5&-129 != 67 {
		goto aC
	}
	if a4&-129 == 67 {
		dS = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dS
		dT = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dV
		cW = Fn2075(m, f+16, f)
		a = m.M
		N = cW
		goto m
	}
aC:
	if a5 != a4 {
		N = 0
		goto m
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(C)))
	e9 = *(*float64)(unsafe.Add(a, uint32(r)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(e8) == base.I32_trunc_sat_f64_u(e9))
	goto m
as:
	fa = *(*float64)(unsafe.Add(a, uint32(a6)))
	aq = base.I32_trunc_sat_f64_u(fa)
	if a7 == aq {
		D = 1
		goto i
	}
	cX = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = ar + aq
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if cY != a8 {
		goto aD
	}
	if bH == 195 {
		goto aE
	}
	cZ = Fn2073(m, a7, aq, a8)
	a = m.M
	D = cZ
	goto i
aD:
	D = cX
	goto i
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	c2 = *(*int32)(unsafe.Add(a, uint32(as+6)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[59])))
	D = base.B2i32(c0 == c1) & base.B2i32(c2 == c3)
	goto i
aB:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	F = b + 256
	t = b + 240
	da = m.G0
	h = da - 32
	m.G0 = h
	bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if bM != 1 {
		goto aF
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fh = *(*float64)(unsafe.Add(a, uint32(F)))
	fi = *(*float64)(unsafe.Add(a, uint32(t)))
	P = base.B2i32(d9 == 1) & base.F64_eq(fh, fi)
o:
	m.G0 = h + 32
	if P == 0 {
		goto aG
	}
	ay = float64(0)
	av = 1
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	ej = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	G = b + 192
	u = b + 176
	dd = m.G0
	i = dd - 32
	m.G0 = i
	bN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if bN != 1 {
		goto aI
	}
	ek = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(G)))
	fn = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(ek == 1) & base.F64_eq(fm, fn)
p:
	m.G0 = i + 32
	if Q != 0 {
		goto aJ
	}
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(df-(b+2752)) < 131073 {
		goto E
	}
	Fn465(m, b+2752)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
E:
	bh = base.I32_trunc_sat_f64_u(fq) << 4
	*(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[52]))) = 6
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[53]))) = ay
	goto c
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = base.I32_wrap_i64(bL)
	if bb&-129 != 67 {
		goto aK
	}
	if ba&-129 == 67 {
		d1 = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g))) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = d4
		c7 = Fn2075(m, g+16, g)
		a = m.M
		O = c7
		goto n
	}
aK:
	if bb != ba {
		O = 0
		goto n
	}
	fe = *(*float64)(unsafe.Add(a, uint32(E)))
	ff = *(*float64)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(fe) == base.I32_trunc_sat_f64_u(ff))
	goto n
aG:
	ee = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	Fn1289(m, b+2752, b+224, b+208)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ay = fl
	av = ei
	goto aH
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = base.I32_wrap_i64(bM)
	if be&-129 != 67 {
		goto aL
	}
	if bd&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ed
		db = Fn2075(m, h+16, h)
		a = m.M
		P = db
		goto o
	}
aL:
	if be != bd {
		P = 0
		goto o
	}
	fj = *(*float64)(unsafe.Add(a, uint32(F)))
	fk = *(*float64)(unsafe.Add(a, uint32(t)))
	P = base.B2i32(base.I32_trunc_sat_f64_u(fj) == base.I32_trunc_sat_f64_u(fk))
	goto o
aJ:
	ep = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = es
	Fn1289(m, b+656, b+160, b+144)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	et = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	H = b + 128
	v = b + 112
	di = m.G0
	j = di - 32
	m.G0 = j
	bO = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if bO != 1 {
		goto aM
	}
	ev = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fr = *(*float64)(unsafe.Add(a, uint32(H)))
	fs = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(ev == 1) & base.F64_eq(fr, fs)
q:
	m.G0 = j + 32
	if R != 0 {
		goto aN
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eB
	Fn468(m, b+528, b+96)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	I = b + 80
	w = b + 64
	dl = m.G0
	k = dl - 32
	m.G0 = k
	bP = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bP != 1 {
		goto aO
	}
	eG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(I)))
	fw = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(eG == 1) & base.F64_eq(fv, fw)
r:
	m.G0 = k + 32
	if S != 0 {
		goto aP
	}
aN:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	dn = Fn2111(m, b+48)
	a = m.M
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	bW = base.F64_convert_i32_u(dn)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bW
	eN = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn1296(m, b+2752, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bY = bW
aQ:
	fz = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 33030144 <= uint32(b+2752) {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dt-(b+2752)) < 131073 {
		goto F
	}
	Fn465(m, b+2752)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
F:
	bp = base.I32_trunc_sat_f64_u(fz) << 4
	*(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[52]))) = 8
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[53]))) = bY
	goto c
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = base.I32_wrap_i64(bN)
	if bg&-129 != 67 {
		goto aR
	}
	if bf&-129 == 67 {
		el = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = el
		em = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = em
		en = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(i))) = en
		eo = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eo
		de = Fn2075(m, i+16, i)
		a = m.M
		Q = de
		goto p
	}
aR:
	if bg != bf {
		Q = 0
		goto p
	}
	fo = *(*float64)(unsafe.Add(a, uint32(G)))
	fp = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(fo) == base.I32_trunc_sat_f64_u(fp))
	goto p
aP:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+656))
	dp = *(*int32)(unsafe.Add(a, _consts[66]))
	bm = dp + base.I32_trunc_sat_f64_u(bX)<<2
	at = *(*int32)(unsafe.Add(a, uint32(bm)))
	if at < 1 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, _consts[67]))
	if at == dq {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, _consts[68]))
	bn = dr + at<<2
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ds + bo
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
G:
	bY = bX
	goto aQ
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bj = base.I32_wrap_i64(bO)
	if bj&-129 != 67 {
		goto aS
	}
	if bi&-129 == 67 {
		ew = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(j))) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ez
		dj = Fn2075(m, j+16, j)
		a = m.M
		R = dj
		goto q
	}
aS:
	if bj != bi {
		R = 0
		goto q
	}
	ft = *(*float64)(unsafe.Add(a, uint32(H)))
	fu = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(ft) == base.I32_trunc_sat_f64_u(fu))
	goto q
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = base.I32_wrap_i64(bP)
	if bl&-129 != 67 {
		goto aT
	}
	if bk&-129 == 67 {
		eH = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(k))) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eK
		dm = Fn2075(m, k+16, k)
		a = m.M
		S = dm
		goto r
	}
aT:
	if bl != bk {
		S = 0
		goto r
	}
	fx = *(*float64)(unsafe.Add(a, uint32(I)))
	fy = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(fx) == base.I32_trunc_sat_f64_u(fy))
	goto r
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b5, b, b6, b7, R, h, aq, t, ar, as, b8, k, n, b9, ca, cb int32
	var S, cc, at, T, u, cd, ce, au, cf, cg, ch, ci, av, aw, U, v int32
	var cj, ck, cl, ax, cm, l, o, cn, co, cp, V, cq, ay, W, w, cr int32
	var cs, az, ct, cu, cv, cw, x, cx, cy, aA, y, aB, z, X, aC, aD int32
	var cz, aE, aF, aG, cA, A, aH, cB, aI, aJ, Y, B, cC, cD, cE, cF int32
	var C, cG, cH, aK, aL, D, Z, aM, aN, cI, aO, aP, aQ, cJ, cK, cL int32
	var cM, aR, cN, aS, cO, cP, cQ, cR, cS, aT, cT, aU, cU, aa, aV, aW int32
	var ab, E, cV, cW, cX, cY, p, cZ, aX, F, aY, c0, G, c1, c2, aZ int32
	var a0, ac, H, c3, c4, c5, q, I, a1, c6, a2, c7, ad, a3, a4, c8 int32
	var c9, a5, da, db, a6, a7, ae, J, dc, dd, de, r, K, a8, df, a9 int32
	var dg, af, ba, bb, dh, di, bc, dj, dk, bd, dl, dm, dn, do, dp, dq int32
	var dr int32
	var c, ds, dt, be, ag, du, dv, bf, bg, ah, bh, ai, bi, bj, L, bk int64
	var bl, bm, dw, dx, dy, bn, aj, dz, dA, bo, bp, ak, bq, al, br, bs int64
	var N, bt, bu, bv, dB, bw, dC, bx, by, bz, bA, i, dD, dE, bB, bC int64
	var bD, dF, dG, dH, j, dI, O, bE, am, bF, bG, bH, dJ, dK, bI, dL int64
	var dM, dN, dO, bJ, dP, dQ, bK, bL, bM, bN, bO, P, bP, g, bQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, bR, bS, bT, bU, bV, Q, bW, bX int64
	var d0, d1, d2, bY, bZ, d3, d4 int64
	var d5, d, d6, b0, b1, b2, d7, an, ao, ap, b3, d8, s, e, f, b4 float64
	var d9 float64
	_, _, _, _, _, _, _ = ca, cf, ci, co, ct, cw, dp
	b5 = m.G0
	b = b5 - 6656
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(b6-(b+512)) < 131073 {
		goto f
	}
	Fn465(m, b+512)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	d5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(d5) << 4
	d = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[53])))
	h = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[51])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[52])))
	switch aq {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	default:
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	if aq == 7 {
		goto N
	}
	b4 = float64(0)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b4
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	Fn474(m, l0, b+16, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
b:
	m.G0 = b + 6656
	return
a:
	return
g:
	bd = 33030144
	if uint32(bd) <= uint32(b+2560) {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dl-(b+2560)) < 131073 {
		goto h
	}
	Fn465(m, b+2560)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
h:
	if uint32(bd) <= uint32(b+4608) {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dn-(b+4608)) < 131073 {
		goto i
	}
	Fn465(m, b+4608)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, _consts[53])) = d
	dp = 0
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	d9 = *(*float64)(unsafe.Add(a, _consts[69]))
	if 33030144 <= uint32(b+4608) {
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dq-(b+4608)) < 131073 {
		goto j
	}
	Fn465(m, b+4608)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
j:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(d9), int32(1))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = b3
	goto b
M:
	if 33030144 <= uint32(b+4608) {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cQ-(b+4608)) < 131073 {
		goto k
	}
	Fn465(m, b+4608)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
k:
	cS = *(*int32)(unsafe.Add(a, _consts[70]))
	aT = base.I32_trunc_sat_f64_u(d)
	if uint32(cS) <= uint32(aT) {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, _consts[71]))
	j = *(*int64)(unsafe.Add(a, uint32(cT+aT<<3)))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto P
	}
	ap = base.F64_reinterpret_i64(j)
	am = 1
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	goto b
L:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	dF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	Fn474(m, b+400, b+64, b+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	Fn1981(m, b+32)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if 33030144 <= uint32(b+4608) {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cK-(b+4608)) < 131073 {
		goto n
	}
	Fn465(m, b+4608)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
n:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	cM = *(*int32)(unsafe.Add(a, _consts[72]))
	aR = base.I32_trunc_sat_f64_u(d)
	if uint32(cM) <= uint32(aR) {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, _consts[73]))
	i = *(*int64)(unsafe.Add(a, uint32(cN+aR<<3)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i
o:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	b1 = float64(0)
	if base.F64_ne(d, b1) != 0 {
		goto R
	}
	b2 = b1
S:
	*(*float64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
E:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*float64)(unsafe.Add(a, uint32(l0))) = b0
	goto b
I:
	A = base.I32_trunc_sat_f64_u(d)
	aH = h + 4
	if uint32(aH) < 8193 {
		goto T
	}
	cB = Fn1985(m, aH, 195)
	a = m.M
	C = cB
q:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = cH + C
	*(*int32)(unsafe.Add(a, uint32(aK))) = h
	if h == cG {
		goto U
	}
	base.MemoryCopy(m, aK+4, A, h)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = base.F64_convert_i32_u(C)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if A == 0 {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(A+-8)))
	aL = int32(1) << (uint(base.I32_wrap_i64(bx)) % 32)
	D = A - aL
	Z = int32(int64(base.I32_wrap_i64(int64(uint64(bx)>>5))) + int64(aL))
	if 32768 < uint32(Z+4) {
		goto V
	}
	aM = 32 - base.I32_clz(Z+3)
	aN = aM & 65535 << 2
	cI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aM)&65535)%64))+-4))) = cI
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76]))) = D
W:
	b0 = d6
	by = dC
	goto p
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
J:
	t = h << 1
	ar = t + 4
	if uint32(ar) < 8193 {
		goto X
	}
	as = 67
	b8 = m.G0
	k = b8 - 32
	m.G0 = k
	n = ar
s:
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b9 != 0 {
		goto Y
	}
	Fn1987(m)
	a = m.M
	goto s
c:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = cy + x
	*(*int32)(unsafe.Add(a, uint32(aA))) = h
	y = base.I32_trunc_sat_f64_u(d)
	if t == cx {
		goto Z
	}
	base.MemoryCopy(m, aA+4, y, t)
Z:
	if y == 0 {
		goto t
	}
	bw = *(*int64)(unsafe.Add(a, uint32(y+-8)))
	aB = int32(1) << (uint(base.I32_wrap_i64(bw)) % 32)
	z = y - aB
	X = int32(int64(base.I32_wrap_i64(int64(uint64(bw)>>5))) + int64(aB))
	if 32768 < uint32(X+4) {
		goto aa
	}
	aC = 32 - base.I32_clz(X+3)
	aD = aC & 65535 << 2
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aC)&65535)%64))+-4))) = cz
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76]))) = z
ab:
	b0 = base.F64_convert_i32_u(x)
	by = 67
	goto p
X:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+11)>>3))+uint32(_consts[77]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	U = av * 12
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if uint32(cj) <= uint32(v) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = v + aw
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	cl = 67
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(v)>>4)))) = uint8(cl)
	x = v
	goto c
ad:
	x = au
	goto c
ae:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cg
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	dw = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dw) >> 20)
	ch = *(*int32)(unsafe.Add(a, _consts[80]))
	ci = Fn1957(m, ch, 33561946, k)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = k + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = u + at
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(u)>>4)))) = uint8(as)
	au = u
	goto u
Y:
	ca = 0
	ds = *(*int64)(unsafe.Add(a, _consts[81]))
	dt = *(*int64)(unsafe.Add(a, _consts[82]))
	be = ds + dt
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	du = *(*int64)(unsafe.Add(a, _consts[84]))
	if du < 51 {
		ai = ag
		goto ag
	}
	dv = *(*int64)(unsafe.Add(a, _consts[85]))
	bf = dv << 1
	bg = 134217728
	if bf < bg {
		goto ah
	}
	ah = bg
ai:
	if ag < ah {
		goto aj
	}
	bh = ag
ak:
	ai = bh
ag:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(bj) < uint64(bi) {
		goto al
	}
	L = 0
am:
	bk = 1048576
	if uint64(bk) < uint64(L) {
		goto an
	}
	bl = bk
ao:
	if uint64(L) < uint64(ai) {
		goto ap
	}
	bm = ai
aq:
	if be < bm {
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, be)
	a = m.M
ar:
	if uint32(n) < 8193 {
		goto as
	}
	cb = Fn2007(m, n, as)
	a = m.M
	au = cb
	goto u
ah:
	ah = bf
	goto ai
aj:
	bh = ah
	goto ak
al:
	L = int64(uint64(bi-bj) >> 2)
	goto am
an:
	bl = L
	goto ao
ap:
	bm = bl
	goto aq
as:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[77]))))
	cc = Fn2005(m, S)
	a = m.M
	if cc == 0 {
		goto ae
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	T = S * 12
	u = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	cd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(cd) <= uint32(u) {
		n = at
		goto s
	}
	goto af
ac:
	ax = 67
	cm = m.G0
	l = cm - 32
	m.G0 = l
	o = aw
v:
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	if cn != 0 {
		goto at
	}
	Fn1987(m)
	a = m.M
	goto v
au:
	x = az
	goto c
av:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cu
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	dB = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dB) >> 20)
	cv = *(*int32)(unsafe.Add(a, _consts[80]))
	cw = Fn1957(m, cv, 33561946, l)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = l + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = w + ay
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cs+int32(uint32(w)>>4)))) = uint8(ax)
	az = w
	goto w
at:
	co = 0
	dx = *(*int64)(unsafe.Add(a, _consts[81]))
	dy = *(*int64)(unsafe.Add(a, _consts[82]))
	bn = dx + dy
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	dz = *(*int64)(unsafe.Add(a, _consts[84]))
	if dz < 51 {
		al = aj
		goto ax
	}
	dA = *(*int64)(unsafe.Add(a, _consts[85]))
	bo = dA << 1
	bp = 134217728
	if bo < bp {
		goto ay
	}
	ak = bp
az:
	if aj < ak {
		goto aA
	}
	bq = aj
aB:
	al = bq
ax:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(bs) < uint64(br) {
		goto aC
	}
	N = 0
aD:
	bt = 1048576
	if uint64(bt) < uint64(N) {
		goto aE
	}
	bu = bt
aF:
	if uint64(N) < uint64(al) {
		goto aG
	}
	bv = al
aH:
	if bn < bv {
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn2006(m, bn)
	a = m.M
aI:
	if uint32(o) < 8193 {
		goto aJ
	}
	cp = Fn2007(m, o, ax)
	a = m.M
	az = cp
	goto w
ay:
	ak = bo
	goto az
aA:
	bq = ak
	goto aB
aC:
	N = int64(uint64(br-bs) >> 2)
	goto aD
aE:
	bu = N
	goto aF
aG:
	bv = bu
	goto aH
aJ:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[77]))))
	cq = Fn2005(m, V)
	a = m.M
	if cq == 0 {
		goto av
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[2]))))
	W = V * 12
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if uint32(cr) <= uint32(w) {
		o = ay
		goto v
	}
	goto aw
t:
	goto ab
aa:
	aE = 16
	aF = 32 - base.I32_clz(int32(uint32(X+65543)>>(uint(aE)%32))+-1)
	aG = aF & 65535 << 2
	cA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aF)&65535)%64))<<(uint(aE)%32)+-4))) = cA
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86]))) = z
	goto t
T:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+11)>>3))+uint32(_consts[77]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[2]))))
	Y = aI * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if !(uint32(cC) <= uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = B + aJ
		cD = *(*int32)(unsafe.Add(a, _consts[5]))
		cE = 195
		*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(B)>>4)))) = uint8(cE)
		C = B
		goto q
	}
	cF = Fn1985(m, aJ, 195)
	a = m.M
	C = cF
	goto q
r:
	goto W
V:
	aO = 16
	aP = 32 - base.I32_clz(int32(uint32(Z+65543)>>(uint(aO)%32))+-1)
	aQ = aP & 65535 << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aP)&65535)%64))<<(uint(aO)%32)+-4))) = cJ
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[86]))) = D
	goto r
R:
	b2 = float64(1)
	goto S
Q:
	if i&4398046511104 != 0 {
		aS = b + 2560
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto o
aK:
	cU = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[2]))))
	ab = aV * 12
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(cV) <= uint32(E) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = E + aW
	cW = *(*int32)(unsafe.Add(a, _consts[5]))
	cX = 72
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(E)>>4)))) = uint8(cX)
	p = E
aM:
	cZ = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aX + p
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	aY = p + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(aa+p))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	bF = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	b3 = base.F64_convert_i32_u(p)
	Fn475(m, b+480, b+288, b+272)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = s
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bI
	if dK != bI {
		goto aO
	}
	if base.F64_lt(s, d8) != 0 {
		goto x
	}
	goto g
y:
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto aK
	}
	ap = ao
	am = bE
	goto m
z:
	if base.I32_wrap_i64(O) != 0 {
		ap = an
		am = O
		goto m
	}
	ao = an
	bE = O
	goto y
aP:
	an = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	O = int64(uint64(j)>>43) & 255
	goto z
l:
	ao = float64(0)
	bE = 0
	goto y
P:
	if j&4398046511104 == 0 {
		goto aP
	}
	aU = b + 2560
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	an = d7
	O = dI
	goto z
aL:
	cY = Fn1985(m, aW, 72)
	a = m.M
	p = cY
	goto aM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = b3
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = s
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[2]))))
	ac = G * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(c3) <= uint32(H) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = H + a0
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(H)>>4)))) = uint8(aZ)
	q = H
aR:
	I = aa + q
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	dP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dQ
	a1 = b + 224
	e = *(*float64)(unsafe.Add(a, uint32(a1)))
	bK = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto d
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aS
	}
	bM = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bM) {
		goto aT
	}
	bN = bM
aU:
	P = bN
A:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = c9 + q
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	if P == 0 {
		goto aV
	}
	bP = P
aW:
	*(*int64)(unsafe.Add(a, uint32(a5+c8)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	dR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	Fn750(m, b+432, b+208, b+192, b+176, b+160)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	Fn475(m, b+416, b+144, b+128)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[2]))))
	ae = G * 12
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	dc = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(dc) <= uint32(J) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = J + a7
	dd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(J)>>4)))) = uint8(a6)
	r = J
aY:
	K = aa + r
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	dY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	a8 = b + 112
	f = *(*float64)(unsafe.Add(a, uint32(a8)))
	bR = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto e
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aZ
	}
	bT = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bT) {
		goto a0
	}
	bU = bT
a1:
	Q = bU
B:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = di + r
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	if Q == 0 {
		goto a2
	}
	bW = Q
a3:
	*(*int64)(unsafe.Add(a, uint32(bc+dh)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(r)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	Fn660(m, b+4608, b+96, b+80)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	s = base.F64_add(s, float64(1))
	goto aN
aO:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	c1 = Fn2087(m, b+256, b+240)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != -1 {
		goto g
	}
	goto x
aQ:
	c5 = Fn1985(m, a0, aZ)
	a = m.M
	q = c5
	goto aR
d:
	P = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto A
aS:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
a4:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
a5:
	P = base.I64_extend_i32_u(a4) | -2212217395085312
	goto A
aT:
	bN = 9221120237041090560
	goto aU
C:
	c6 = 0
	a2 = Fn1963(m, c6, 4)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a2 + c7
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(e, float64(0))
	if uint64(bO) < 4294967296 {
		goto a6
	}
	a3 = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a3
	a4 = a2
	goto a5
a6:
	a3 = 1
	goto a7
aV:
	bP = -2243003720663040
	goto aW
aX:
	de = Fn1985(m, a7, a6)
	a = m.M
	r = de
	goto aY
e:
	Q = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
aZ:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
a8:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a9:
	Q = base.I64_extend_i32_u(bb) | -2212217395085312
	goto B
a0:
	bU = 9221120237041090560
	goto a1
D:
	df = 0
	a9 = Fn1963(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	af = a9 + dg
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(f, float64(0))
	if uint64(bV) < 4294967296 {
		goto ba
	}
	ba = 2
bb:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ba
	bb = a9
	goto a9
ba:
	ba = 1
	goto bb
a2:
	bW = -2243003720663040
	goto a3
N:
	b4 = float64(1)
	goto O
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, d, r, e, s, t int32
	var u int32
	var v, w, x float64
	var y, f, g int64
	_ = n
	h = m.G0
	b = h - 4128
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+32) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(i-(b+32)) < 131073 {
		goto b
	}
	Fn465(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2080) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(k-(b+2080)) < 131073 {
		goto c
	}
	Fn465(m, b+2080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[53])) = v
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.B2i32(33030144 <= uint32(b+2080))
	if 33030144 <= uint32(b+2080) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(o-(b+2080)) < 131073 {
		goto d
	}
	Fn465(m, b+2080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = q + base.I32_trunc_sat_f64_u(w)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	if y == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[88])) = e
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_convert_i32_u(d + 4)
	x = *(*float64)(unsafe.Add(a, _consts[90]))
	if 33030144 <= uint32(b+2080) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(s-(b+2080)) < 131073 {
		goto e
	}
	Fn465(m, b+2080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(x), int32(2))
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn473(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 4128
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aM, b, aN, aO, S, aP, aQ, z, aR, aS, aT, q, aU, aV, aW, aX int32
	var aY, T, aZ, a0, U, a1, V, W, A, r, a2, a3, a4, a5, s, a6 int32
	var a7, t, X, Y, Z, a8, a9, e, ba, n, u, aa, B, bb, bc, bd int32
	var C, D, E, be, bf, ab, ac, v, w, ad, ae, F, af, o, ag, G int32
	var bg, bh, ah, bi, bj, ai, g, bk, bl, bm, aj, bn, bo, bp, bq, br int32
	var bs, bt, ak, al, bu, bv, bw, am, l, bx, by, c, an, H, bz, bA int32
	var bB, ao, ap, aq, ar, I, bC, J, K, bD, bE, p, bF, bG int32
	var d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, L, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, at, au, b5, h, b6 int64
	var N, av, b7, b8, i, aw, b9, ca, cb, cc, cd, ce, j, cf, O, ax int64
	var cg, ch, P, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ay, k, az, aA, cV, cW int64
	var cX, cY, cZ, aB, c0, c1, c2, c3, aC, x, c4, c5, c6, c7, c8, y int64
	var c9, da, db, dc, dd, de, df, dg int64
	var aD, aE, aF, aG, Q, dh, aH, di, dj, aI, dk, f, dl, dm, aJ, dn float64
	var R, do, dp, dq, dr, aK, aL float64
	_, _ = bu, bv
	aM = m.G0
	b = aM - 4944
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aN-(b+832)) < 131073 {
		goto j
	}
	Fn465(m, b+832)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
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
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S != 5 {
		goto t
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn663(m, b+2896, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4944
	return
a:
	return
t:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	Fn479(m, b+2896, b+624, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(as+-1) {
		goto u
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto k
	}
l:
	U = b + 800
	a1 = 2
	V = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[2]))))
	A = V * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(a2) <= uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = r + W
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(r)>>4)))) = uint8(a4)
	s = r
w:
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_convert_i32_u(s)
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = a7 + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(a1)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	X = s + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto x
	}
	Z = Y
y:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	a8 = 0
	a9 = m.G0
	e = a9 - 32
	m.G0 = e
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[91])))
	u = Fn2053(m, n, n)
	a = m.M
	aa = n << 3
	if aa == a8 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(B+u)+4))
	base.MemoryCopy(m, B+bb, B+69648, aa)
z:
	if n < 1 {
		goto A
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	C = 69648
	D = bc
	E = bd
B:
	at = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if at&-8796093022208 != -1618481116086272 {
		ab = E
		goto C
	}
	be = Fn2062(m, base.I32_wrap_i64(at))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(be)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b5
	Fn2059(m, u, D, e)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bf
C:
	ac = D + 1
	if n != ac {
		C = C + 8
		D = ac
		E = ab
		goto B
	}
A:
	m.G0 = e + 32
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	aH = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aH
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = u + v
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad < 1 {
		goto D
	}
	di = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = base.I32_trunc_sat_f64_u(di)
	F = v + ae
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	o = 0
	ag = ad
	G = v
E:
	if uint32(ag) <= uint32(o) {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bg) <= uint32(o) {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(G+bh)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	i = 1
	f = base.F64_reinterpret_i64(h)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	Fn604(m, b+2896, b+480, b+464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_eq(dl, float64(0)) != 0 {
		goto n
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	if af != 72 {
		goto G
	}
	if i != 1 {
		goto g
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(f)
H:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bk) <= uint32(g) {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bl) <= uint32(g) {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(v+bm+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	P = 1
	R = base.F64_reinterpret_i64(j)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = R
h:
	br = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if br != 1 {
		goto J
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn650(m, b+2896, b+288, b+272, b+256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
n:
	ak = o + 1
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak < al {
		o = ak
		ag = al
		G = G + 8
		goto E
	}
D:
	bu = 8
	cK = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	bv = 0
	cL = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	Fn647(m, b+2896, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	do = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = do
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 33 {
		goto K
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	l = b + 672
	bx = 0
	by = m.G0
	c = by - 48
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(b+208)))
	H = an + base.I32_trunc_sat_f64_u(dp)
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if bz == bx {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bA != 0 {
		goto M
	}
L:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
d:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	cV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cV
	ao = base.I32_wrap_i64(aA)
	if ao == 33 {
		goto N
	}
	if ao != 6 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
r:
	m.G0 = c + 48
	cY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	ap = b + 192
	aq = 69528
	ar = 8
	aB = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aB&-129 == 67 {
		goto P
	}
	p = 0
e:
	aL = base.F64_convert_i32_s(p)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aL
	aC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c8
	Fn1298(m, b+736, b+176, b+160, b+144, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	Fn1921(m, b+2896, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
k:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	Fn663(m, b+2896, b+576, b+560, b+544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S&-129 != 67 {
		goto f
	}
	if 33030144 <= uint32(b+2896) {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aV-(b+2896)) < 131073 {
		goto s
	}
	Fn465(m, b+2896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
s:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	Fn647(m, b+2880, b+528, b+512)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[98]))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	T = aY + base.I32_trunc_sat_f64_u(dh)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a0 = aZ | 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a0)
	goto f
u:
	if as == 0 {
		goto l
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	z = b + 592
	L = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if L != 1 {
		goto R
	}
	aF = *(*float64)(unsafe.Add(a, uint32(z)))
	aG = float64(0)
	q = base.F64_gt(aF, aG) | base.F64_lt(aF, aG)
i:
	if q == 0 {
		goto l
	}
	goto k
R:
	Q = *(*float64)(unsafe.Add(a, uint32(z)))
	if L&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[0]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(Q))))
		q = base.B2i32(aT != aR)
		goto i
	}
	if L == 4 {
		q = base.F64_ne(Q, float64(0))
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto i
v:
	a5 = Fn1985(m, W, 7)
	a = m.M
	s = a5
	goto w
x:
	Z = X
	goto y
b:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aH
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b7
	Fn1086(m, b+2896, b+496, o)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	i = b8
	f = dk
	goto m
F:
	if h&4398046511104 == 0 {
		goto S
	}
	ah = b + 2896
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	N = b6
	aI = dj
T:
	if base.I32_wrap_i64(N) != 0 {
		i = N
		f = aI
		goto m
	}
	goto b
S:
	N = int64(uint64(h)>>43) & 255
	aI = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto T
g:
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn1292(m, b+2896, b+416, b+400)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	goto h
G:
	if af&-129 != 67 {
		goto g
	}
	if i != 1 {
		goto g
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn688(m, b+2896, b+448, b+432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	goto h
o:
	if base.F64_gt(f, float64(0)) != 0 {
		goto U
	}
	ai = 0
V:
	g = ai
	goto H
U:
	ai = -1
	goto V
p:
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cl
	Fn1292(m, b+720, b+384, b+368)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ae)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	Fn1086(m, b+2896, b+352, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	P = ch
	R = dn
	goto q
I:
	if j&4398046511104 == 0 {
		goto W
	}
	aj = b + 2896
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	O = cf
	aJ = dm
X:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		R = aJ
		goto q
	}
	goto c
W:
	O = int64(uint64(j)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto X
J:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cJ
	Fn650(m, b+2896, b+336, b+320, b+304)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto n
K:
	if am == 6 {
		goto Y
	}
	aK = float64(0)
Z:
	aL = aK
	goto Q
M:
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(an+bB)))
	if k == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn1964(m, c+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
O:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto r
N:
	cW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cX
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	dq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dq))
	goto r
P:
	dr = *(*float64)(unsafe.Add(a, uint32(ap)))
	I = base.I32_trunc_sat_f64_u(dr)
	if aq == I {
		p = 1
		goto e
	}
	bC = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + I
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if bD != ar {
		goto aa
	}
	if aB == 195 {
		goto ab
	}
	bE = Fn2073(m, aq, I, ar)
	a = m.M
	p = bE
	goto e
aa:
	p = bC
	goto e
ab:
	c0 = *(*int64)(unsafe.Add(a, uint32(K+4)))
	c1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	c2 = *(*int64)(unsafe.Add(a, uint32(K+4)))
	c3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	p = base.B2i32(c0 == c1) & base.B2i32(c2 == c3)
	goto e
Y:
	aK = float64(1)
	goto Z
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn625(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[100]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[101]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[103]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn1180(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[103]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[104]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[101]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[101]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[103]))
	do = *(*int32)(unsafe.Add(a, _consts[104]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[100]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[105]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[106]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn2072(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[105]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn1302(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[105]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[106]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[105]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[106]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[105]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn2072(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[105]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn1302(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn1985(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[100])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[100]))
	cR = ey
	cS = cQ
	goto V
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, ab, ac, n, ad, bx, by, bz, bA, bB, bC, B, ae, af, bD, bE int64
	var ag, ah, bF, bG, bH, bI, ai, o, bJ, aj, ak, p, bK, bL, bM, bN int64
	var al, bO, bP, C, bQ, bR, am, an, ao, bS, bT, bU, ap, aq, ar, as int64
	var bV, at, au, av, bW, aw, ax, bX, bY, bZ, b0, b1, b2, ay, az, b3 int64
	var b4, b5, b6, aA int64
	var b7, b, D, aB, c, b8, b9, ca, cb, cc, E, cd, ce, aC, aD, aE int32
	var F, q, cf, cg, ch, r, d, ci, cj, aF, aG, aH, aI, ck, cl, cm int32
	var cn, co, s, cp, cq, G, cr, cs, ct, t, cu, cv, H, aJ, I, aK int32
	var aL, u, cw, aM, aN, J, K, cx, aO, L, aP, aQ, f, g, aR, v int32
	var aS, cy, aT, h, N, cz, aU, cA, aV, aW, cB, aX, w, cC, O, P int32
	var x, aY, aZ, cD, y, Q, z, cE, a0, i, a1, a2, cF, a3, a4, cG int32
	var a5, R, cH, cI, a6, S, a7, a8, j, a9, cJ, cK, T, U, V, cL int32
	var ba, cM, k, cN, bb, bc, bd, be, A, cO, W, X, cP, bf, bg, cQ int32
	var bh, bi, cR, bj, bk, cS, bl, bm, bn, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, bo, bp, bq, br, Y, bs, bt, bu, bv, Z, c5 float64
	var bw, c6, l, e, c7 float64
	aa = 0
	b7 = m.G0
	b = b7 - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = base.I32_wrap_i64(ab)
	if D&-129 == 67 {
		goto e
	}
	if D < 6 {
		goto e
	}
	ac = ab & 4294967295
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = base.I32_trunc_sat_f64_u(c0)
	if base.B2i32(ac == 7)&base.B2i32(aB == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c1))))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(b8)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	b9 = Fn2088(m, b+464, b+448)
	a = m.M
	switch b9 {
	case 0, 2:
		goto s
	default:
	}
	Fn1983(m, 42, 48432)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 48528)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 688
	return
b:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	Fn779(m, b+672, b+256)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(c7, float64(0)) != 0 {
		goto t
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	Fn715(m, b+672, b+240, b+224, b+208, 14)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
f:
	Fn1983(m, 42, 40064)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1983(m, 42, 48488)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 48376)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cb = Fn947(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if ac != 7 {
		goto v
	}
	if cb == aB {
		goto u
	}
v:
	if D != 33 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4676879361373110272
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&-129 == 67 {
		goto f
	}
	if E < 6 {
		goto f
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(c2) == 0) != 0 {
		goto f
	}
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	Fn664(m, b+592, b+192, b+176)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ce != 0 {
		goto l
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(c3) != 0 {
		goto l
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = 7
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[2]))))
	F = aD * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(cf) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = q + aE
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(q)>>4)))) = uint8(aC)
	r = q
y:
	d = c + r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bC)
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ci)
	cj = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cj)
	aF = r + 16
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto z
	}
	aH = aG
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c4
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(r)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	if aI != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = 4509406423154692
	ae = 4697260149423734784
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	Fn994(m, b+672, b+80, 1049840, b+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
C:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	ah = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	Fn778(m, b+672, b+48, b+32, b+16)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ai+-1) {
		goto D
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto g
	}
	goto c
a:
	return
w:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn653(m, b+672, b+432)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	H = base.I32_trunc_sat_f64_u(c5)
	bw = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bw
	aJ = 48360
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	aK = I + aJ
	if I < 4 {
		J = 374761393
		K = aJ
		goto E
	}
	aL = 374761393
	u = 48364
F:
	cw = *(*int32)(unsafe.Add(a, uint32(c+u)))
	aM = base.I32_rotl(cw*-1028477379+aL, int32(17)) * 668265263
	aN = u + 4
	if aN <= aK {
		aL = aM
		u = aN
		goto F
	}
	J = aM
	K = u + 0
E:
	if K == aK {
		L = J
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+K)+4))
	aO = -1
	L = base.I32_rotl(cx&int32(int64(aO<<(uint(I<<3)%32))^int64(aO))*-1028477379+J, int32(17)) * 668265263
G:
	if H == 0 {
		goto b
	}
	aP = (int32(uint32(L)>>15) ^ L) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	f = int32(uint32(aQ)>>16) ^ aQ
	g = c + H
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	switch aR {
	case 0:
		goto H
	case 1:
		goto b
	default:
	}
	bb = *(*int32)(unsafe.Add(a, _consts[105]))
	bc = aR * 24
	bd = bb + bc
	be = c + bd
	A = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if 11 < uint32(A) {
		goto I
	}
	if A == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(be)+8))
	W = 0
	X = c + cO + 8
J:
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if cP == f {
		goto K
	}
	bf = W + 1
	if A != bf {
		W = bf
		X = X + 12
		goto J
	}
	goto b
l:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn724(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(al+-1) {
		goto L
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) != 1 {
		goto h
	}
	goto c
x:
	ch = Fn1985(m, aE, aC)
	a = m.M
	r = ch
	goto y
z:
	aH = aF
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aI)
	goto C
g:
	Fn1983(m, 42, 48528)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ai == 0 {
		goto g
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	if o != 1 {
		goto M
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)))
	br = float64(0)
	s = base.F64_gt(bq, br) | base.F64_lt(bq, br)
i:
	if s != 0 {
		goto c
	}
	goto g
M:
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	if o&-129 == 67 {
		cm = 0
		cn = *(*int32)(unsafe.Add(a, _consts[0]))
		co = *(*int32)(unsafe.Add(a, uint32(cn+base.I32_trunc_sat_f64_u(Y))))
		s = base.B2i32(co != cm)
		goto i
	}
	if o == 4 {
		s = base.F64_ne(Y, float64(0))
		goto i
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto i
h:
	Fn1983(m, 42, 61704)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if al == 0 {
		goto h
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	G = b + 96
	C = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if C != 1 {
		goto N
	}
	bu = *(*float64)(unsafe.Add(a, uint32(G)))
	bv = float64(0)
	t = base.F64_gt(bu, bv) | base.F64_lt(bu, bv)
j:
	if t != 0 {
		goto c
	}
	goto h
N:
	Z = *(*float64)(unsafe.Add(a, uint32(G)))
	if C&-129 == 67 {
		cr = 0
		cs = *(*int32)(unsafe.Add(a, _consts[0]))
		ct = *(*int32)(unsafe.Add(a, uint32(cs+base.I32_trunc_sat_f64_u(Z))))
		t = base.B2i32(ct != cr)
		goto j
	}
	if C == 4 {
		t = base.F64_ne(Z, float64(0))
		goto j
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto j
k:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	ax = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	Fn650(m, b+672, b+304, b+288, b+272)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto c
m:
	if bn == 0 {
		goto b
	}
	goto k
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto O
	}
	bl = 2147483647
P:
	if base.F64_ne(e, e) != 0 {
		goto Q
	}
	bm = bl
R:
	bn = bm
	goto m
H:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aS&8 != 0 {
		goto S
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = cy * 20
	if aT < 1 {
		goto b
	}
	h = v
T:
	N = c + h
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if cz != f {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if aU == 48360 {
		k = h
		goto d
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(N+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aU)
	an = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	bS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	cA = Fn2075(m, b+368, b+352)
	a = m.M
	if cA != 0 {
		k = h
		goto d
	}
U:
	aV = h + 20
	if aV < aT+v {
		h = aV
		goto T
	}
	goto b
d:
	if k == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cN), float64(20)), float64(1))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bn = base.I32_trunc_sat_f64_s(e)
	goto m
S:
	if aS&32 == 0 {
		goto V
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	aW = b + 672
	cB = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*float64)(unsafe.Add(a, uint32(b+416)))
	w = aX + base.I32_trunc_sat_f64_u(c6)
	cC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = aX + cC
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+19)))
	x = P & 31
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = int32(1) << (uint(P) % 32)
	if aZ < 16 {
		y = cB
		goto o
	}
	if 15 < uint32(x) {
		goto W
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(x) % 32))
X:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(l)
o:
	Q = int32(int64(O) + int64(int32(20)<<(uint(P)%32)))
	if y == 0 {
		goto Y
	}
	base.MemoryFill(m, Q, int32(0), y)
Y:
	if aY < 1 {
		goto Z
	}
	z = 0
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(O+z*20)))
	a0 = cE
ab:
	i = a0 & int32(int64(int32(2)<<(uint(x)%32))+int64(int32(-1)))
	if aZ < 32769 {
		goto ac
	}
	a1 = 2
	a2 = Q + int32(uint32(i)>>(uint(a1)%32))*20 + i<<(uint(a1)%32)&12
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cF != 0 {
		goto q
	}
	a3 = z + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	R = a3
ad:
	if R != aY {
		z = R
		goto aa
	}
Z:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = ap
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = ap
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	cI = cH & 223
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(cI)
V:
	a6 = c + v
	S = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	a7 = int32(int64(a6) + int64(int32(20)<<(uint(S)%32)))
	a8 = f
ae:
	j = a8 & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if int32(1)<<(uint(S)%32) < 32769 {
		goto af
	}
	a9 = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(a7+int32(uint32(j)>>(uint(a9)%32))*20+j<<(uint(a9)%32)&12)))
	T = cJ
ag:
	if T == 0 {
		goto b
	}
	U = v + -20 + T*20
	V = c + U
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if cL != f {
		goto ah
	}
	ba = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ba == 48360 {
		k = U
		goto d
	}
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(ba)
	ar = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	cM = Fn2075(m, b+400, b+384)
	a = m.M
	if cM != 0 {
		k = U
		goto d
	}
ah:
	a8 = j + 1
	goto ae
p:
	cD = Fn1972(m, l)
	a = m.M
	y = cD
	goto o
W:
	l = base.F64_convert_i32_s(int32(10) << (uint(x) % 32))
	goto X
ai:
	a5 = z + 1
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(a5)
	R = a5
	goto ad
q:
	a0 = i + 1
	goto ab
ac:
	a4 = Q + i>>3*20 + i<<1&14
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if cG == 0 {
		goto ai
	}
	goto q
af:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(a7+j>>3*20+j<<1&14))))
	T = cK
	goto ag
r:
	cR = *(*int32)(unsafe.Add(a, uint32(c+bi+bc)+8))
	bj = c + cR + bh*12
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == 48360 {
		goto k
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(bj+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(bk)
	au = 4676879361373110272
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	bW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	cS = Fn2075(m, b+336, b+320)
	a = m.M
	if cS == 0 {
		goto b
	}
	goto k
K:
	bh = W + 1
	bi = bb
	goto r
I:
	bg = Fn1179(m, bd, A, f)
	a = m.M
	if bg == 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[105]))
	bh = bg
	bi = cQ
	goto r
O:
	bl = -2147483648
	goto P
Q:
	bm = 0
	goto R
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, aR, n, s, O, f, P, aS, aT, Q, R, aU, aV, t, S int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, u int64
	var bb, bc, v, bd, be, bf, bg, T, U, bh, bi, V, W, w, bj, bk int64
	var bl, bm, x, bn, bo, X, Y, bp, bq, br, Z, aa, bs, bt, ab, ac int64
	var bu, bv, bw, ad, ae, bx, by, af, ag, bz, bA, ah, ai, bB, bC, aj int64
	var ak, bD, bE, al, bF, bG, y int64
	var bH, b, z, h, bI, bJ, bK, am, bL, bM, bN, an, bO, bP, bQ, A int32
	var bR, bS, bT, o, bU, bV, bW, bX, bY, ao, ap, aq, B, bZ, b0, b1 int32
	var p, b2, b3, b4, b5, ar, as, at, b6, b7, b8, b9, au, av, aw, ca int32
	var ax, ay, az, cb, C, aA, aB, aC, aD, cc, aE, aF, aG, D, cd, ce int32
	var cf, q, E, cg, ch, ci int32
	var cj, ck, r, F, aH, G, H, aI, aJ, I, J, i, K, aK, aL, L float64
	var c, cl, cm, cn, co, j, k, cp, l, aM, aN, aO, aP, N, aQ, g float64
	d = 0
	bH = m.G0
	b = bH - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = z + base.I32_trunc_sat_f64_u(cj)
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bI) < 2 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bJ) < 2 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(z+bK)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	F = base.F64_reinterpret_i64(e)
	s = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = F
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if bL == 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bM != 0 {
		goto w
	}
v:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
d:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aT
	Q = 4675757859512778752
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	Fn1182(m, b+800, b+528, b+512)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+800))
	t = *(*int64)(unsafe.Add(a, uint32(b)+808))
	S = t & 4294967295
	if S != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aH) != 0 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn663(m, b+800, b+32, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 816
	return
x:
	Fn1983(m, 42, 53560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1983(m, 42, 53472)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1983(m, 42, 53288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn664(m, b+688, b+400, b+384)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	U = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	Fn662(m, b+800, b+368, b+352, 378559351)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	V = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	w = *(*int64)(unsafe.Add(a, uint32(b)+808))
	J = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn604(m, b+784, b+336, b+320)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aq = base.I32_trunc_sat_f64_s(i)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	if 1 < uint64(w+-1) {
		goto B
	}
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto e
	}
	c = K
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if b2 != 0 {
		goto n
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto n
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn779(m, b+800, b+48)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(cm, float64(0)) != 0 {
		goto z
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto C
	}
	g = float64(1)
	goto b
c:
	Fn1983(m, 42, 7248)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if e&4398046511104 == 0 {
		goto D
	}
	am = b + 800
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+800))
	r = ck
	n = aR
E:
	if n == 0 {
		goto c
	}
	if n != 7 {
		F = r
		s = n
		goto i
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto c
	}
	F = r
	s = n
	goto i
D:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto E
w:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(z+bN)))
	if f == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = P
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		an = b + 800
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
a:
	return
j:
	if S != 6 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	Fn1921(m, b+800, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+800))
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = G
	if 1 < uint64(u+-1) {
		goto G
	}
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		g = H
		goto b
	}
	goto k
F:
	Fn1983(m, 42, 53216)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if u == 0 {
		g = float64(0)
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	A = b + 416
	v = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if v != 1 {
		goto H
	}
	aI = *(*float64)(unsafe.Add(a, uint32(A)))
	aJ = float64(0)
	o = base.F64_gt(aI, aJ) | base.F64_lt(aI, aJ)
f:
	if o != 0 {
		goto k
	}
	g = float64(0)
	goto b
H:
	I = *(*float64)(unsafe.Add(a, uint32(A)))
	if v&-129 == 67 {
		bR = 0
		bS = *(*int32)(unsafe.Add(a, _consts[0]))
		bT = *(*int32)(unsafe.Add(a, uint32(bS+base.I32_trunc_sat_f64_u(I))))
		o = base.B2i32(bT != bR)
		goto f
	}
	if v == 4 {
		o = base.F64_ne(I, float64(0))
		goto f
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto f
l:
	if base.F64_lt(i, float64(0)) != 0 {
		goto I
	}
	ao = 2147483647
J:
	if base.F64_ne(i, i) != 0 {
		goto K
	}
	ap = ao
L:
	aq = ap
	goto A
I:
	ao = -2147483648
	goto J
K:
	ap = 0
	goto L
e:
	c = base.F64_convert_i32_u(aq & 1)
	goto m
B:
	if w == 0 {
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	B = b + 304
	x = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if x != 1 {
		goto M
	}
	aK = *(*float64)(unsafe.Add(a, uint32(B)))
	aL = float64(0)
	p = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
g:
	if p != 0 {
		c = float64(0)
		goto m
	}
	goto e
M:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if x&-129 == 67 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[0]))
		b1 = *(*int32)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(L))))
		p = base.B2i32(b1 != bZ)
		goto g
	}
	if x == 4 {
		p = base.F64_ne(L, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto g
n:
	X = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Fn662(m, b+800, b+288, b+272, 378559351)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	at = base.I32_trunc_sat_f64_s(c)
N:
	if br != 2 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(cn) != 1 {
		goto p
	}
	if at&1 != 0 {
		goto y
	}
p:
	Z = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn662(m, b+800, b+256, b+240, 378559351)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ab = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	co = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn662(m, b+704, b+224, b+208, 1217607948)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn662(m, b+672, b+192, b+176, 1217607948)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	af = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	bz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	Fn604(m, b+800, b+160, b+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aw = base.I32_trunc_sat_f64_s(j)
O:
	ah = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn604(m, b+768, b+128, b+112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto r
	}
	az = base.I32_trunc_sat_f64_s(k)
P:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if cb != 2 {
		aD = 0
		goto Q
	}
	C = 0
	if base.I32_trunc_sat_f64_u(co) != 0 {
		goto R
	}
	aA = (az | aw) & 1
S:
	if bw != 2 {
		goto T
	}
	aB = aA
U:
	cp = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(cp) != 1 {
		goto V
	}
	aC = aB
W:
	aD = aC
Q:
	aj = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn604(m, b+800, b+96, b+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aG = base.I32_trunc_sat_f64_s(l)
X:
	al = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(al+-1) {
		goto Y
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aN = float64(0)
	E = base.F64_gt(aM, aN) | base.F64_lt(aM, aN) ^ 1
t:
	aQ = float64(1)
	if E == 0 {
		g = aQ
		goto b
	}
	if aD&aG != 0 {
		goto x
	}
	g = aQ
	goto b
C:
	Fn1983(m, 42, 53368)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto Z
	}
	ar = 2147483647
aa:
	if base.F64_ne(c, c) != 0 {
		goto ab
	}
	as = ar
ac:
	at = as
	goto N
Z:
	ar = -2147483648
	goto aa
ab:
	as = 0
	goto ac
q:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	au = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	av = au
ag:
	aw = av
	goto O
ad:
	au = -2147483648
	goto ae
af:
	av = 0
	goto ag
r:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ah
	}
	ax = 2147483647
ai:
	if base.F64_ne(k, k) != 0 {
		goto aj
	}
	ay = ax
ak:
	az = ay
	goto P
ah:
	ax = -2147483648
	goto ai
aj:
	ay = 0
	goto ak
R:
	aA = C
	goto S
T:
	aB = C
	goto U
V:
	aC = C
	goto W
s:
	if base.F64_lt(l, float64(0)) != 0 {
		goto al
	}
	aE = 2147483647
am:
	if base.F64_ne(l, l) != 0 {
		goto an
	}
	aF = aE
ao:
	aG = aF
	goto X
al:
	aE = -2147483648
	goto am
an:
	aF = 0
	goto ao
Y:
	if base.B2i32(al == 0) != 0 {
		E = 1
		goto t
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	D = b + 64
	y = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if y != 1 {
		goto ap
	}
	aO = *(*float64)(unsafe.Add(a, uint32(D)))
	aP = float64(0)
	q = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
h:
	E = base.B2i32(q == 0)
	goto t
ap:
	N = *(*float64)(unsafe.Add(a, uint32(D)))
	if y&-129 == 67 {
		cd = 0
		ce = *(*int32)(unsafe.Add(a, _consts[0]))
		cf = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(N))))
		q = base.B2i32(cf != cd)
		goto h
	}
	if y == 4 {
		q = base.F64_ne(N, float64(0))
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto h
}
func Fn825(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b9, b, j, N, ca, ax, cb, ay, az, aA, aB, O, k, cc, cd, ce int32
	var l, d, aC, f, aD, cf, n, aE, cg, o, aF, ch, p, aG, ci, q int32
	var aH, cj, r, aI, ck, s, aJ, cl, P, cm, cn, t, co, aK, aL, aM int32
	var Q, u, cp, cq, cr, v, e, aN, g, aO, cs, w, aP, ct, x, aQ int32
	var cu, y, aR, cv, z, aS, cw, A, aT, cx, B, aU, cy, R, cz, cA int32
	var aV, aW, aX, aY, S, C, cB, cC, cD, i, c, cE, T, cF, cG, cH int32
	var D, U, cI, aZ, a0, cJ, V, cK, cL, cM, E, W, cN, a1, a2, cO int32
	var X, cP, cQ, cR, F, Y, cS, a3, a4, cT, Z, cU, cV, cW, G, aa int32
	var cX, a5, a6, cY, ab, cZ, c0, c1, H, ac, c2, a7, a8, c3, ad, c4 int32
	var c5, c6, I, ae, c7, a9, ba, c8, af, c9, da, db, J, ag, dc, bb int32
	var bc, dd, de, df, dg, K, ah, dh, bd, be, h int32
	var di, dj, bf, bg, bh, bi, ai, bj, bk, bl, bm, aj, bn, bo, bp, bq float64
	var ak, br, bs, bt, bu, al, bv, bw, bx, by, am, bz, bA, bB, bC, an float64
	var bD, bE, bF, bG, ao, bH, bI, bJ, bK, ap float64
	var dk, dl, bL, bM, dm, dn, bN, do, dp, aq, bO, bP, dq, dr, bQ, ds int64
	var dt, ar, bR, bS, du, dv, bT, dw, dx, as, bU, bV, dy, dz, bW, dA int64
	var dB, at, bX, bY, dC, dD, bZ, dE, dF, au, b0, b1, dG, dH, b2, dI int64
	var dJ, av, b3, b4, dK, dL, b5, dM, dN, aw, b6, b7, dO, dP, b8, L int64
	var dQ int64
	b9 = m.G0
	b = b9 - 672
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(di)
	if base.B2i32(j == 7)&base.B2i32(N == 0) != 0 {
		goto c
	}
	if j == 9 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = ca
B:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	aX = 195
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[2]))))
	S = aW * 12
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(cB) <= uint32(C) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = C + aY
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(C)>>4)))) = uint8(aX)
	i = C
D:
	c = aV + i
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = 4676339501163872256
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	Fn570(m, b+640, b+368, b+352)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(bN+-1) {
		goto E
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto s
	}
d:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = 4676341700187127808
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn570(m, b+608, b+320, b+304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(bQ+-1) {
		goto F
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto t
	}
e:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	bS = 4676343899210383360
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bS
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn570(m, b+576, b+272, b+256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(bT+-1) {
		goto G
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto u
	}
f:
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	bV = 4676346098233638912
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	Fn570(m, b+544, b+224, b+208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(bW+-1) {
		goto H
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto v
	}
g:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = 4676348297256894464
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn570(m, b+512, b+176, b+160)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(bZ+-1) {
		goto I
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto w
	}
h:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = 4676350496280150016
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	Fn570(m, b+480, b+128, b+112)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(b2+-1) {
		goto J
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto x
	}
i:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = 4676352695303405568
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	Fn570(m, b+448, b+80, b+64)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(b5+-1) {
		goto K
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto y
	}
j:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = 4676354894326661120
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn570(m, b+416, b+32, b+16)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(b8+-1) {
		goto L
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+416))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto z
	}
	h = i
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 672
	return
c:
	Fn1983(m, 42, 44376)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	Fn572(m, b+656, b+384)
	a = m.M
	dj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ax = base.I32_trunc_sat_f64_u(dj)
	if ax != 0 {
		goto M
	}
	cb = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	aA = 195
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[2]))))
	O = az * 12
	k = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	if uint32(cc) <= uint32(k) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))) = k + aB
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(aA)
	l = k
O:
	d = ay + l
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	f = int32(*(*uint16)(unsafe.Add(a, uint32(ay+N)+4)))
	if f&64 == aC {
		n = cb
		goto P
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	cf = 100
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cf)
	n = aD
P:
	if f&1 != 0 {
		goto Q
	}
	o = n
R:
	if f&2 != 0 {
		goto S
	}
	p = o
T:
	if f&4 != 0 {
		goto U
	}
	q = p
V:
	if f&8 != 0 {
		goto W
	}
	r = q
X:
	if f&16 != 0 {
		goto Y
	}
	s = r
Z:
	if f&128 != 0 {
		goto aa
	}
	P = s
ab:
	if f&32 == 0 {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	cm = 121
	*(*uint8)(unsafe.Add(a, uint32(d+P)+4)) = uint8(cm)
	h = l
	goto b
M:
	cn = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(t+ax))))
	if co != 0 {
		aV = t
		goto B
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	aL = 195
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	Q = aK * 12
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(cp) <= uint32(u) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = u + aM
	cq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(u)>>4)))) = uint8(aL)
	v = u
ad:
	e = t + v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	g = int32(*(*uint16)(unsafe.Add(a, uint32(t+N)+4)))
	if g&64 == aN {
		w = cn
		goto ae
	}
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	cs = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cs)
	w = aO
ae:
	if g&1 != 0 {
		goto af
	}
	x = w
ag:
	if g&2 != 0 {
		goto ah
	}
	y = x
ai:
	if g&4 != 0 {
		goto aj
	}
	z = y
ak:
	if g&8 != 0 {
		goto al
	}
	A = z
am:
	if g&16 != 0 {
		goto an
	}
	B = A
ao:
	if g&128 != 0 {
		goto ap
	}
	R = B
aq:
	if g&32 == 0 {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	cz = 121
	*(*uint8)(unsafe.Add(a, uint32(e+R)+4)) = uint8(cz)
	h = v
	goto b
N:
	ce = Fn1985(m, aB, aA)
	a = m.M
	l = ce
	goto O
Q:
	aE = n + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	cg = 103
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(cg)
	o = aE
	goto R
S:
	aF = o + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	ch = 105
	*(*uint8)(unsafe.Add(a, uint32(d+o)+4)) = uint8(ch)
	p = aF
	goto T
U:
	aG = p + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	ci = 109
	*(*uint8)(unsafe.Add(a, uint32(d+p)+4)) = uint8(ci)
	q = aG
	goto V
W:
	aH = q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	cj = 115
	*(*uint8)(unsafe.Add(a, uint32(d+q)+4)) = uint8(cj)
	r = aH
	goto X
Y:
	aI = r + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	ck = 117
	*(*uint8)(unsafe.Add(a, uint32(d+r)+4)) = uint8(ck)
	s = aI
	goto Z
aa:
	aJ = s + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	cl = 118
	*(*uint8)(unsafe.Add(a, uint32(d+s)+4)) = uint8(cl)
	P = aJ
	goto ab
ac:
	cr = Fn1985(m, aM, aL)
	a = m.M
	v = cr
	goto ad
af:
	aP = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	ct = 103
	*(*uint8)(unsafe.Add(a, uint32(e+w)+4)) = uint8(ct)
	x = aP
	goto ag
ah:
	aQ = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	cu = 105
	*(*uint8)(unsafe.Add(a, uint32(e+x)+4)) = uint8(cu)
	y = aQ
	goto ai
aj:
	aR = y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	cv = 109
	*(*uint8)(unsafe.Add(a, uint32(e+y)+4)) = uint8(cv)
	z = aR
	goto ak
al:
	aS = z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	cw = 115
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(cw)
	A = aS
	goto am
an:
	aT = A + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	cx = 117
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(cx)
	B = aT
	goto ao
ap:
	aU = B + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	cy = 118
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(cy)
	R = aU
	goto aq
a:
	return
C:
	cD = Fn1985(m, aY, aX)
	a = m.M
	i = cD
	goto D
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 100
	*(*uint8)(unsafe.Add(a, uint32(c+U)+4)) = uint8(cI)
	aZ = -1
	if aZ < U {
		goto ar
	}
	a0 = aZ
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
	goto d
E:
	if bN == 0 {
		goto d
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	T = b + 336
	aq = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if aq != 1 {
		goto at
	}
	bh = *(*float64)(unsafe.Add(a, uint32(T)))
	bi = float64(0)
	D = base.F64_gt(bh, bi) | base.F64_lt(bh, bi)
k:
	if D == 0 {
		goto d
	}
	goto s
at:
	ai = *(*float64)(unsafe.Add(a, uint32(T)))
	if aq&-129 == 67 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[0]))
		cH = *(*int32)(unsafe.Add(a, uint32(cG+base.I32_trunc_sat_f64_u(ai))))
		D = base.B2i32(cH != cF)
		goto k
	}
	if aq == 4 {
		D = base.F64_ne(ai, float64(0))
		goto k
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto k
ar:
	a0 = U
	goto as
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = 103
	*(*uint8)(unsafe.Add(a, uint32(c+W)+4)) = uint8(cN)
	a1 = -1
	if a1 < W {
		goto au
	}
	a2 = a1
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
	goto e
F:
	if bQ == 0 {
		goto e
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	V = b + 288
	ar = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ar != 1 {
		goto aw
	}
	bl = *(*float64)(unsafe.Add(a, uint32(V)))
	bm = float64(0)
	E = base.F64_gt(bl, bm) | base.F64_lt(bl, bm)
l:
	if E == 0 {
		goto e
	}
	goto t
aw:
	aj = *(*float64)(unsafe.Add(a, uint32(V)))
	if ar&-129 == 67 {
		cK = 0
		cL = *(*int32)(unsafe.Add(a, _consts[0]))
		cM = *(*int32)(unsafe.Add(a, uint32(cL+base.I32_trunc_sat_f64_u(aj))))
		E = base.B2i32(cM != cK)
		goto l
	}
	if ar == 4 {
		E = base.F64_ne(aj, float64(0))
		goto l
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto l
au:
	a2 = W
	goto av
u:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = 105
	*(*uint8)(unsafe.Add(a, uint32(c+Y)+4)) = uint8(cS)
	a3 = -1
	if a3 < Y {
		goto ax
	}
	a4 = a3
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
	goto f
G:
	if bT == 0 {
		goto f
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	X = b + 240
	as = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if as != 1 {
		goto az
	}
	bp = *(*float64)(unsafe.Add(a, uint32(X)))
	bq = float64(0)
	F = base.F64_gt(bp, bq) | base.F64_lt(bp, bq)
m:
	if F == 0 {
		goto f
	}
	goto u
az:
	ak = *(*float64)(unsafe.Add(a, uint32(X)))
	if as&-129 == 67 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[0]))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(ak))))
		F = base.B2i32(cR != cP)
		goto m
	}
	if as == 4 {
		F = base.F64_ne(ak, float64(0))
		goto m
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto m
ax:
	a4 = Y
	goto ay
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = 109
	*(*uint8)(unsafe.Add(a, uint32(c+aa)+4)) = uint8(cX)
	a5 = -1
	if a5 < aa {
		goto aA
	}
	a6 = a5
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	goto g
H:
	if bW == 0 {
		goto g
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	Z = b + 192
	at = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if at != 1 {
		goto aC
	}
	bt = *(*float64)(unsafe.Add(a, uint32(Z)))
	bu = float64(0)
	G = base.F64_gt(bt, bu) | base.F64_lt(bt, bu)
n:
	if G == 0 {
		goto g
	}
	goto v
aC:
	al = *(*float64)(unsafe.Add(a, uint32(Z)))
	if at&-129 == 67 {
		cU = 0
		cV = *(*int32)(unsafe.Add(a, _consts[0]))
		cW = *(*int32)(unsafe.Add(a, uint32(cV+base.I32_trunc_sat_f64_u(al))))
		G = base.B2i32(cW != cU)
		goto n
	}
	if at == 4 {
		G = base.F64_ne(al, float64(0))
		goto n
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(al) != 0)
	goto n
aA:
	a6 = aa
	goto aB
w:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = 115
	*(*uint8)(unsafe.Add(a, uint32(c+ac)+4)) = uint8(c2)
	a7 = -1
	if a7 < ac {
		goto aD
	}
	a8 = a7
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
	goto h
I:
	if bZ == 0 {
		goto h
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	ab = b + 144
	au = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if au != 1 {
		goto aF
	}
	bx = *(*float64)(unsafe.Add(a, uint32(ab)))
	by = float64(0)
	H = base.F64_gt(bx, by) | base.F64_lt(bx, by)
o:
	if H == 0 {
		goto h
	}
	goto w
aF:
	am = *(*float64)(unsafe.Add(a, uint32(ab)))
	if au&-129 == 67 {
		cZ = 0
		c0 = *(*int32)(unsafe.Add(a, _consts[0]))
		c1 = *(*int32)(unsafe.Add(a, uint32(c0+base.I32_trunc_sat_f64_u(am))))
		H = base.B2i32(c1 != cZ)
		goto o
	}
	if au == 4 {
		H = base.F64_ne(am, float64(0))
		goto o
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(am) != 0)
	goto o
aD:
	a8 = ac
	goto aE
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = 117
	*(*uint8)(unsafe.Add(a, uint32(c+ae)+4)) = uint8(c7)
	a9 = -1
	if a9 < ae {
		goto aG
	}
	ba = a9
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
	goto i
J:
	if b2 == 0 {
		goto i
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	ad = b + 96
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aI
	}
	bB = *(*float64)(unsafe.Add(a, uint32(ad)))
	bC = float64(0)
	I = base.F64_gt(bB, bC) | base.F64_lt(bB, bC)
p:
	if I == 0 {
		goto i
	}
	goto x
aI:
	an = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[0]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(an))))
		I = base.B2i32(c6 != c4)
		goto p
	}
	if av == 4 {
		I = base.F64_ne(an, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(an) != 0)
	goto p
aG:
	ba = ae
	goto aH
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = 118
	*(*uint8)(unsafe.Add(a, uint32(c+ag)+4)) = uint8(dc)
	bb = -1
	if bb < ag {
		goto aJ
	}
	bc = bb
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
	goto j
K:
	if b5 == 0 {
		goto j
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	af = b + 48
	aw = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aw != 1 {
		goto aL
	}
	bF = *(*float64)(unsafe.Add(a, uint32(af)))
	bG = float64(0)
	J = base.F64_gt(bF, bG) | base.F64_lt(bF, bG)
q:
	if J == 0 {
		goto j
	}
	goto y
aL:
	ao = *(*float64)(unsafe.Add(a, uint32(af)))
	if aw&-129 == 67 {
		c9 = 0
		da = *(*int32)(unsafe.Add(a, _consts[0]))
		db = *(*int32)(unsafe.Add(a, uint32(da+base.I32_trunc_sat_f64_u(ao))))
		J = base.B2i32(db != c9)
		goto q
	}
	if aw == 4 {
		J = base.F64_ne(ao, float64(0))
		goto q
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0)
	goto q
aJ:
	bc = ag
	goto aK
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = 121
	*(*uint8)(unsafe.Add(a, uint32(c+ah)+4)) = uint8(dh)
	bd = -1
	if bd < ah {
		goto aM
	}
	be = bd
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
	h = i
	goto b
L:
	if b8 == 0 {
		h = i
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	if L != 1 {
		goto aO
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)))
	bK = float64(0)
	K = base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK)
r:
	if K == 0 {
		h = i
		goto b
	}
	goto z
aO:
	ap = *(*float64)(unsafe.Add(a, uint32(b)))
	if L&-129 == 67 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[0]))
		dg = *(*int32)(unsafe.Add(a, uint32(df+base.I32_trunc_sat_f64_u(ap))))
		K = base.B2i32(dg != de)
		goto r
	}
	if L == 4 {
		K = base.F64_ne(ap, float64(0))
		goto r
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0)
	goto r
aM:
	be = ah
	goto aN
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, bo, b, F, ar, c, v, as, L, at, N, O, au, bp, av, aw int32
	var X, P, bq, br, bs, bt, h, ax, ay, Q, az, bu, G, aA, w, bv int32
	var bw, bx, aB, by, aC, Y, bz, i, aD, j, aE, e, bA, bB, aF, bC int32
	var bD, H, bE, bF, bG, aG, bH, aH, k, bI, bJ, aI, aJ, Z, d, x int32
	var bK, bL, bM, aK, bN, bO, bP, aL, aM, bQ, R, bR, aN, aa, aO, aP int32
	var aQ, bS, aR, I, bT, bU, bV, aS, bW, bX, bY, aT, bZ, b0, aU, b1 int32
	var S, b2, aV, ab, aW, aX, aY, b3, aZ, b4, a0, a1, ac int32
	var T, a2, ad, l, a3, b5, b6, b7, b8, n, b9, ae, o, a4, ca, cb int64
	var cc, cd, p, ce, cf, cg, y, a5, ch, ci, cj, af, q, ck, f, r int64
	var a6, z, a7, cl, a8, ag, s, cm, A, t, a9, cn, co, cp, ba, cq int64
	var cr, cs, ct, bb, cu, cv, U, cw, J, cx, bc, bd, be, cy, cz, bf int64
	var cA, cB, cC, bg int64
	var cD, cE, V, ah, cF, B, bh, ai, aj, cG, C, ak, cH, D, bi, bj float64
	var u, al, cI, g, bk, am, an, ao, cJ, E, bl, cK, W, bm, ap, aq float64
	var bn float64
	_, _, _, _ = bQ, bR, b1, b2
	K = 0
	T = 0
	bo = m.G0
	b = bo - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	cD = *(*float64)(unsafe.Add(a, _consts[117]))
	F = base.I32_trunc_sat_f64_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	cE = *(*float64)(unsafe.Add(a, _consts[118]))
	ar = base.I32_trunc_sat_f64_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ar)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = c + ar
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < as {
		goto C
	}
	L = K
D:
	at = 4
	if at < L {
		goto E
	}
	N = at
F:
	if 16777217 <= L {
		goto G
	}
	O = N << 3
	au = O + 16
	if uint32(au) < 8193 {
		goto H
	}
	bp = Fn1985(m, au, 72)
	a = m.M
	h = bp
m:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = ay + h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	az = h + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	if O == ax {
		goto I
	}
	base.MemoryFill(m, ay+az, int32(0), O)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu == 0 {
		goto J
	}
	G = K
	V = float64(0)
K:
	if -1 < G {
		w = G
		goto L
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto M
	}
	aA = 0
N:
	w = aA
L:
	if 2147483646 < uint32(w) {
		goto n
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto n
	}
	ah = float64(0)
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bw) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bx+w<<3)))
	if l == 0 {
		B = ah
		n = ad
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	B = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	Fn2067(m, b+528, h, b+288)
	a = m.M
	aC = G + 1
	if aC < G {
		goto P
	}
	Y = aC
Q:
	bh = base.F64_convert_i32_s(Y)
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(bh, base.F64_convert_i32_u(bz)) != 0 {
		G = Y
		V = bh
		goto K
	}
J:
	i = c + F
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD == 0 {
		goto o
	}
	j = c + h
	aE = aD
	ai = float64(0)
	e = 0
R:
	if e == 2147483647 {
		goto p
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	aj = float64(0)
	ae = 0
	if uint32(aE) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bA) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bB+e<<3)))
	if o == 0 {
		C = aj
		p = ae
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	C = base.F64_reinterpret_i64(o)
	p = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	bD = Fn2075(m, b+240, b+224)
	a = m.M
	if bD == 0 {
		goto a
	}
	H = e + 2
	if H == 2147483647 {
		goto T
	}
	ak = float64(0)
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		D = ak
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		D = ak
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+bG+H<<3)))
	if y == 0 {
		D = ak
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	D = base.F64_reinterpret_i64(y)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	aH = base.I32_trunc_sat_f64_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aH)
	k = c + aH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = base.F64_convert_i32_u(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = base.F64_convert_i32_u(bJ)
	if base.F64_lt(bi, bj) != 0 {
		goto V
	}
	u = bj
W:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Z = base.I32_trunc_sat_f64_s(u)
X:
	if Z < 2 {
		goto b
	}
	d = 0
	x = c
Y:
	al = float64(0)
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bK) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bL) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int64)(unsafe.Add(a, uint32(x+bM)))
	if q == 0 {
		g = al
		f = af
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto Z
	}
	g = base.F64_reinterpret_i64(q)
	f = 1
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bN) <= uint32(d) {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bO) <= uint32(d) {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(x+bP)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aM = Fn2088(m, b+176, b+160)
	a = m.M
	if aM != 2 {
		aR = aM
		goto r
	}
	bQ = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto ab
	}
	am = bk
ac:
	R = base.I32_wrap_i64(f)
	bR = base.B2i32(R == 2)
	if R == 2 {
		goto ad
	}
	an = g
ae:
	if base.I32_wrap_i64(z) == 2 {
		goto af
	}
	a8 = z
ag:
	aN = base.I32_wrap_i64(a8)
	if R == 2 {
		goto ah
	}
	aa = R
ai:
	if aa&-129 != 67 {
		goto s
	}
	if aN != 1 {
		goto s
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto b
	}
	aO = base.I32_trunc_sat_f64_u(an)
	if aO != 0 {
		aQ = aO
		goto t
	}
u:
	I = d + 1
	if d == 2147483646 {
		goto aj
	}
	ao = float64(0)
	ag = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bT) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bU) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int64)(unsafe.Add(a, uint32(x+bV+8)))
	if s == 0 {
		E = ao
		A = ag
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	E = base.F64_reinterpret_i64(s)
	A = 1
h:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bW) <= uint32(I) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bX) <= uint32(I) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int64)(unsafe.Add(a, uint32(x+bY+8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
l:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	W = E
	U = A
am:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aU = Fn2088(m, b+80, b+64)
	a = m.M
	if aU != 2 {
		aZ = aU
		goto v
	}
	b1 = base.B2i32(base.I32_wrap_i64(J) == 2)
	if base.I32_wrap_i64(J) == 2 {
		goto an
	}
	ap = bm
ao:
	S = base.I32_wrap_i64(U)
	b2 = base.B2i32(S == 2)
	if S == 2 {
		goto ap
	}
	aq = W
aq:
	if base.I32_wrap_i64(J) == 2 {
		goto ar
	}
	bc = J
as:
	aV = base.I32_wrap_i64(bc)
	if S == 2 {
		goto at
	}
	ab = S
au:
	if ab&-129 != 67 {
		goto w
	}
	if aV != 1 {
		goto w
	}
	if base.F64_ne(ap, float64(0)) != 0 {
		goto a
	}
	aW = base.I32_trunc_sat_f64_u(aq)
	if aW != 0 {
		aY = aW
		goto x
	}
y:
	if d+3 < Z {
		d = d + 2
		x = x + 16
		goto Y
	}
b:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = 4673784236140920832
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn893(m, b, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = as
	goto D
E:
	N = L
	goto F
G:
	Fn2052(m, base.I64_extend_i32_u(N))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+23)>>3))+uint32(_consts[77]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	X = av * 12
	P = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if !(uint32(bq) <= uint32(P)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = P + aw
		br = *(*int32)(unsafe.Add(a, _consts[5]))
		bs = 72
		*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(P)>>4)))) = uint8(bs)
		h = P
		goto m
	}
	bt = Fn1985(m, aw, 72)
	a = m.M
	h = bt
	goto m
M:
	aA = -1
	goto N
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cF
	n = b8
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn647(m, b+528, b+320, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto z
O:
	if l&4398046511104 != 0 {
		aB = b + 528
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
c:
	return
P:
	Y = 2147483647
	goto Q
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	ac = b + 528
	Fn2067(m, ac, F, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	cA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	Fn2067(m, ac, F, b+16)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn2067(m, ac, F, b)
	a = m.M
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 544
	return
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cG
	p = cd
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	ca = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	Fn647(m, b+528, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto A
S:
	if o&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	p = int64(uint64(o)>>43) & 255
	goto e
a:
	a0 = e + 3
	bn = base.F64_convert_i32_u(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(bn, base.F64_convert_i32_u(a1)) != 0 {
		aE = a1
		ai = bn
		e = a0
		goto R
	}
	goto o
B:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = cH
	goto f
T:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	ch = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	cj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	Fn647(m, b+528, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	goto B
U:
	if y&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto f
q:
	if base.F64_lt(u, float64(0)) != 0 {
		goto av
	}
	aI = 2147483647
aw:
	if base.F64_ne(u, u) != 0 {
		goto ax
	}
	aJ = aI
ay:
	Z = aJ
	goto X
V:
	u = bi
	goto W
av:
	aI = -2147483648
	goto aw
ax:
	aJ = 0
	goto ay
Z:
	if q&4398046511104 != 0 {
		aK = b + 528
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		ck = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cI = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cI
		f = ck
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	f = int64(uint64(q)>>43) & 255
	goto g
i:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	goto j
aa:
	if r&4398046511104 != 0 {
		aL = b + 528
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
r:
	if aR == 0 {
		goto b
	}
	goto u
ab:
	am = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bk))
	goto ac
ad:
	an = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto ae
af:
	a8 = 1
	goto ag
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	aR = base.B2i32(bS == 0)
	goto r
s:
	if aa != 1 {
		goto b
	}
	if aN&-129 != 67 {
		goto b
	}
	if base.F64_ne(an, float64(0)) != 0 {
		goto b
	}
	aP = base.I32_trunc_sat_f64_u(am)
	if aP == 0 {
		goto u
	}
	aQ = aP
	goto t
ah:
	aa = 1
	goto ai
k:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	goto l
aj:
	bl = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	cn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	cp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn647(m, b+528, b+144, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn647(m, b+432, b+112, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	W = cK
	U = ct
	goto am
ak:
	if s&4398046511104 != 0 {
		aS = b + 528
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		cm = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		E = cJ
		A = cm
		goto h
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	A = int64(uint64(s)>>43) & 255
	goto h
al:
	if t&4398046511104 != 0 {
		aT = b + 528
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	if aZ == 0 {
		goto a
	}
	goto y
an:
	ap = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bm))
	goto ao
ap:
	aq = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto aq
ar:
	bc = 1
	goto as
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	aZ = base.B2i32(b3 == 0)
	goto v
w:
	if ab != 1 {
		goto a
	}
	if aV&-129 != 67 {
		goto a
	}
	if base.F64_ne(aq, float64(0)) != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(ap)
	if aX == 0 {
		goto y
	}
	aY = aX
	goto x
at:
	ab = 1
	goto au
}
func Fn916(m *base.Module) int32 {
	a := m.M
	var fy, fz, b, aC, fA, fB, bx, fC, fD, fE, by, fF, c, j, fG, bz int32
	var g, bA, fH, fI, H, bB, fJ, I, fK, fL, bC, bD, aD, bE, bF, bG int32
	var aE, aF, bH, fM, fN, fO, fP, fQ, bI, bJ, J, fR, fS, bK, bL, fT int32
	var bM, fU, fV, bN, h, n, fW, o, e, p, fX, bO, K, aG, aH, bP int32
	var fY, fZ, aI, aJ, L, N, f0, f1, bQ, bR, f2, bS, bT, bU, bV, f3 int32
	var bW, bX, q, f4, f5, aK, f6, f7, f8, O, P, f9, bY, bZ, b0, b1 int32
	var ga, gb, aL, gc, b2, b3, gd, ge, gf, b4, b5, b6, gg, b7, b8, gh int32
	var aM, r, b9, gi, ca, gj, gk, aN, gl, Q, gm, gn, aO, R, aP, gp int32
	var gq, aQ, cb, k, gr, aR, gs, gt, gu, S, T, gv, cc, cd, ce, cf int32
	var gw, gx, aS, gy, cg, ch, gz, gA, gB, ci, cj, ck, gC, cl, cm, v int32
	var gD, aT, gE, gF, gG, U, V, gH, cn, co, cp, cq, gI, gJ, aU, gK int32
	var cr, cs, gL, gM, gN, ct, cu, cv, gO, cw, cx, gP, gQ, gR, aV, aW int32
	var gS, cy, aX, gT, gU, cz, w, gV, aY, gW, gX, gY, W, X, gZ, cA int32
	var cB, cC, cD, g0, g1, aZ, g2, cE, cF, g3, g4, g5, cG, cH, cI, g6 int32
	var cJ, cK, g7, cL, x, y, g8, a0, g9, ha, hb, Y, Z, hc, cM, cN int32
	var cO, cP, hd, he, a1, hf, cQ, cR, hg, hh, hi, cS, cT, cU, hj, cV int32
	var cW, z, hk, a2, hl, hm, hn, aa, ab, ho, cX, cY, cZ, c0, hp, hq int32
	var a3, hr, c1, c2, hs, ht, hu, c3, c4, c5, hv, c6, c7, A, hw, a4 int32
	var hx, hy, hz, ac, ad, hA, c8, c9, da, db, hB, hC, a5, hD, dc, dd int32
	var hE, hF, hG, de, df, dg, hH, dh, di, B, hI, a6, hJ, hK, hL, ae int32
	var af, hM, dj, dk, dl, dm, hN, hO, a7, hP, dn, do, hQ, hR, hS, dp int32
	var dq, dr, hT, ds, dt, C, hU, a8, hV, hW, hX, ag, ah, hY, du, dv int32
	var dw, dx, hZ, h0, a9, h1, dy, dz, h2, h3, h4, dA, dB, dC, h5, dD int32
	var dE, s, h6, ba, h7, h8, h9, ai, aj, ia, dF, dG, dH, dI, ib, ic int32
	var bb, id, dJ, dK, ie, ig, ih, dL, dM, dN, ii, dO, dP, D, ij, bc int32
	var ik, il, im, ak, al, in, dQ, dR, dS, dT, io, ip, bd, iq, dU, dV int32
	var ir, is, it, dW, dX, dY, iu, dZ, d0, t, iv, be, iw, ix, iy, am int32
	var an, iz, d1, d2, d3, d4, iA, iB, bf, iC, d5, d6, iD, iE, iF, d7 int32
	var d8, d9, iG, ea, eb, E, iH, bg, iI, iJ, iK, ao, ap, iL, ec, ed int32
	var ee, ef, iM, iN, bh, iO, eg, eh, iP, iQ, iR, ei, ej, ek, iS, el int32
	var em, iT, iU, iV, iW, iX, iY, iZ, i0, en, bi, i1, i2, F, i3, bj int32
	var i4, i5, i6, aq, ar, i7, eo, ep, eq, er, i8, i9, bk, ja, es, et int32
	var jb, jc, jd, eu, ev, ew, je, ex, ey, jf, jg, G, jh, bl, ji, jj int32
	var jk, as, at, jl, ez, eA, eB, eC, jm, jn, bm, jo, eD, eE, jp, jq int32
	var jr, eF, eG, eH, js, eI, eJ, eK, eL, eM, jt, u, ju, eN, jv, jw int32
	var jx, jy, jz, jA, l, jB, jC, bn, jD, jE, jF, jG, jH, jI, bo, i int32
	var jJ, jK, jL, jM, bp, jN, jO, jP, au, av, jQ, eO, eP, eQ, eR, jR int32
	var jS, bq, jT, eS, eT, jU, jV, jW, eU, eV, eW, jX, eX, eY, jY, jZ int32
	var j0, j1, j2, j3, j4, br, aw, bs, j5, j6, bt, ax, ay, j7, j8, bu int32
	var eZ, f, j9, bv, ka, kb, kc, az, aA, kd, e0, e1, e2, e3, ke, kf int32
	var bw, kg, e4, e5, kh, ki, kj, e6, e7, e8, kk, e9, fa, d int32
	var fb, fc, fd, fe, ff, fg, fh, kl, km, fi, kn, ko, fj, kp, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, aB, kz, kA, kB, kC, kD, kE float64
	var kF, kG, fw, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT float64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 float64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp float64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF float64
	var lG, lH, fx, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU float64
	var lV, lW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fy, fB, fE, fG, fR, fS, fW, fX, f4, f8, gh, gi, gl, gu, gG, gP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gY, g7, hb, hn, hz, hL, hX, h9, im, iy, iK, iV, iY, i1, i6
	_, _, _, _, _, _, _, _, _, _ = jf, jk, ju, jv, jy, jD, jG, jJ, jP, kc
	fy = 0
	fb = 0
	fz = m.G0
	b = fz - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fb
	aC = *(*int32)(unsafe.Add(a, _consts[119]))
	fA = *(*int32)(unsafe.Add(a, _consts[120]))
	if fA <= aC {
		goto I
	}
	kq = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(kq, float64(0)) != 0 {
		goto J
	}
	fB = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	kr = *(*float64)(unsafe.Add(a, _consts[122]))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(kr)+aC<<1)+4)))
	c = fC
	j = bx
K:
	fG = 0
	bz = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, _consts[124])) = 1
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	bA = Fn1100(m, c)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto b
	}
	if bA < 0 {
		goto L
	}
	fe = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fe
	fI = 0
	H = Fn898(m, g, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[123]))
	if bB&2 == fI {
		I = H
		goto h
	}
	if H < 1 {
		I = H
		goto h
	}
	fJ = Fn897(m, g, H, base.B2i32(bB&144 == 0))
	a = m.M
	I = fJ
h:
	kt = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(kt, float64(0)) != 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = I
	aF = fK
N:
	if aE != 1 {
		goto e
	}
	kv = *(*float64)(unsafe.Add(a, _consts[127]))
	bH = aF + base.I32_trunc_sat_f64_u(kv) + g<<3
	fM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if fM != 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if fN < 1114111 {
		goto e
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = g
	fP = Fn861(m, 3, fO)
	a = m.M
	J = fP
O:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fh
	fR = 0
	kl = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kl
	fS = 8
	km = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	kx = *(*float64)(unsafe.Add(a, _consts[125]))
	fi = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	bK = Fn2088(m, b+16, b)
	a = m.M
	if bK != 2 {
		bM = bK
		goto P
	}
	if fi == 2 {
		goto i
	}
	if fi&4294967167 != 67 {
		goto i
	}
	bL = base.I32_trunc_sat_f64_u(kx)
	if bL == 0 {
		d = J
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j+bL)))
	bM = base.B2i32(fT == 0)
P:
	if bM != 0 {
		d = J
		goto a
	}
i:
	fU = Fn872(m, J)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	d = fU
a:
	m.G0 = b + 368
	return d
J:
	fE = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = *(*float64)(unsafe.Add(a, _consts[122]))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ks)+aC)+4)))
	c = fF
	j = by
	goto K
I:
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fc
	fd = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	Fn893(m, b, b+176)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
L:
	bN = 1
	h = int32(uint32(bz)>>7) & bN
	n = int32(uint32(bz)>>4) & bN
	if 8 < uint32(c+-49) {
		goto Q
	}
	fW = 0
	ky = *(*float64)(unsafe.Add(a, _consts[122]))
	o = j + base.I32_trunc_sat_f64_u(ky)
	aB = *(*float64)(unsafe.Add(a, _consts[121]))
	e = *(*int32)(unsafe.Add(a, _consts[119]))
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	fX = base.B2i32(p <= e)
	if p <= e {
		N = -1
		goto j
	}
	bO = o + 4
	K = 0
	aG = e
	aH = e << 1
	bP = -1
R:
	if base.F64_eq(aB, float64(0)) != 0 {
		goto S
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bO+aH))))
	aI = fY
T:
	if uint32(aI+-58) < 4294967286 {
		N = bP
		goto j
	}
	aJ = aG + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = aJ
	if K < 214748364 {
		goto U
	}
	L = K
V:
	if p != aJ {
		K = L
		aG = aJ
		aH = aH + 2
		bP = L
		goto R
	}
	N = L
j:
	f0 = *(*int32)(unsafe.Add(a, _consts[128]))
	if f0 < N {
		goto W
	}
	f1 = 0
	bQ = Fn861(m, 5, f1)
	a = m.M
	kz = *(*float64)(unsafe.Add(a, _consts[129]))
	bR = j + bQ*24 + base.I32_trunc_sat_f64_u(kz)
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = N
	f2 = *(*int32)(unsafe.Add(a, _consts[123]))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = int32(uint32(f2)>>(uint(bS)%32)) & bS
	d = bQ
	goto a
M:
	fL = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = Fn898(m, g, I)
	a = m.M
	aD = Fn900(m, g, bD, 1114111)
	a = m.M
	bE = aD << 3
	if bE == fL {
		goto X
	}
	ku = *(*float64)(unsafe.Add(a, _consts[127]))
	bF = bC + base.I32_trunc_sat_f64_u(ku)
	bG = 3
	base.MemoryCopy(m, bF+g<<(uint(bG)%32), bF+(bD+g)<<(uint(bG)%32), bE)
X:
	*(*int32)(unsafe.Add(a, _consts[126])) = aD + g
	aE = aD
	aF = bC
	goto N
e:
	fQ = 0
	bI = Fn861(m, 2, fQ)
	a = m.M
	kw = *(*float64)(unsafe.Add(a, _consts[129]))
	bJ = aF + bI*24 + base.I32_trunc_sat_f64_u(kw)
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = g
	J = bI
	goto O
c:
	j9 = m.G0
	bv = j9 - 16
	m.G0 = bv
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ka&2 != 0 {
		goto Y
	}
	kb = *(*int32)(unsafe.Add(a, _consts[0]))
	e8 = kb
Z:
	kk = 0
	e9 = Fn861(m, 1, kk)
	a = m.M
	lW = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(e8+e9*24+base.I32_trunc_sat_f64_u(lW))+4)) = f
	fa = e9
aa:
	m.G0 = bv + 16
	d = fa
	goto a
k:
	if uint32(br+-56) < 4294967288 {
		f = bT
		goto c
	}
	aw = e + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = aw
	bs = br + -48
	if p <= aw {
		f = bs
		goto c
	}
	if base.F64_ne(aB, float64(0)) != 0 {
		goto ab
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aw)+4)))
	bt = j5
ac:
	if uint32(bt+-56) < 4294967288 {
		f = bs
		goto c
	}
	ax = e + 2
	*(*int32)(unsafe.Add(a, _consts[119])) = ax
	ay = bt + bs<<3 + -48
	if p <= ax {
		f = ay
		goto c
	}
	if base.F64_ne(aB, float64(0)) != 0 {
		goto ad
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ax)+4)))
	bu = j7
ae:
	if uint32(bu+-56) < 4294967288 {
		f = ay
		goto c
	}
	eZ = bu + ay<<3 + -48
	if 255 < uint32(eZ) {
		f = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = e + 3
	f = eZ
	goto c
af:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	br = j4
	goto k
ag:
	fu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	fv = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	Fn893(m, b, b+64)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	Fn893(m, b, b+112)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fq
	fr = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fq
	Fn893(m, b, b+96)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fo
	fp = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fo
	Fn893(m, b, b+80)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	fn = 4673628105489776640
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fm
	Fn893(m, b, b+128)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = 4673617110373498880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fk
	Fn893(m, b, b+48)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 107 {
		goto am
	}
	if c != 48 {
		goto an
	}
	gh = 0
	aM = *(*int32)(unsafe.Add(a, _consts[119]))
	r = aM + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = r
	b9 = *(*int32)(unsafe.Add(a, _consts[120]))
	if b9 <= r {
		goto f
	}
	gi = 0
	kE = *(*float64)(unsafe.Add(a, _consts[122]))
	ca = j + base.I32_trunc_sat_f64_u(kE)
	kF = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(kF, float64(0)) != 0 {
		goto ao
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(ca+r<<1)+4)))
	aN = gj
ap:
	if 9 < uint32(aN+-48) {
		goto f
	}
	if n|h != 0 {
		goto ak
	}
	if 55 < uint32(aN) {
		goto f
	}
	gl = 0
	kG = *(*float64)(unsafe.Add(a, _consts[122]))
	Q = j + base.I32_trunc_sat_f64_u(kG)
	fw = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(fw, float64(0)) != 0 {
		goto aq
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1)+4)))
	aO = gm
ar:
	if uint32(aO+-56) < 4294967288 {
		k = 0
		goto g
	}
	R = aM + 2
	*(*int32)(unsafe.Add(a, _consts[119])) = R
	aP = aO + -48
	if b9 <= R {
		k = aP
		goto g
	}
	if base.F64_ne(fw, float64(0)) != 0 {
		goto as
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R)+4)))
	aQ = gp
at:
	if uint32(aQ+-56) < 4294967288 {
		k = aP
		goto g
	}
	cb = 3
	*(*int32)(unsafe.Add(a, _consts[119])) = aM + cb
	k = aQ + aP<<(uint(cb)%32) + -48
g:
	gr = m.G0
	aR = gr - 16
	m.G0 = aR
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if gs&2 != 0 {
		goto au
	}
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = gt
av:
	gC = 0
	cl = Fn861(m, 1, gC)
	a = m.M
	kK = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(ck+cl*24+base.I32_trunc_sat_f64_u(kK))+4)) = k
	cm = cl
aw:
	m.G0 = aR + 16
	d = cm
	goto a
S:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aG))))
	aI = fZ
	goto T
U:
	L = K*10 + aI + -48
	goto V
W:
	if n|h != 0 {
		goto al
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = e
	if p <= e {
		f = bT
		goto c
	}
	if base.F64_eq(aB, float64(0)) != 0 {
		goto ax
	}
	bU = o + e<<1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	if 56 <= uint32(bV) {
		q = bV
		goto l
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	br = f3
	goto k
l:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = e + 1
	f5 = m.G0
	aK = f5 - 16
	m.G0 = aK
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if f6&2 != 0 {
		goto ay
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = f7
az:
	gg = 0
	b7 = Fn861(m, 1, gg)
	a = m.M
	kD = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b6+b7*24+base.I32_trunc_sat_f64_u(kD))+4)) = q
	b8 = b7
aA:
	m.G0 = aK + 16
	d = b8
	goto a
ax:
	bW = o + e
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	if uint32(bX) < 56 {
		goto af
	}
	q = bX
	goto l
ay:
	f8 = 0
	O = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, aK, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = *(*int32)(unsafe.Add(a, _consts[126]))
	kA = *(*float64)(unsafe.Add(a, _consts[127]))
	bY = f9<<3 + base.I32_trunc_sat_f64_u(kA)
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto aB
	}
	b0 = bZ
aC:
	b1 = P + b0
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b1))) = q
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[126]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = gb + aL
	gc = *(*int32)(unsafe.Add(a, _consts[123]))
	b2 = Fn897(m, O, aL, base.B2i32(gc&144 == ga))
	a = m.M
	if aL < b2 {
		goto m
	}
	kB = *(*float64)(unsafe.Add(a, _consts[127]))
	b3 = P + base.I32_trunc_sat_f64_u(kB) + O<<3
	gd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gd != q {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if ge == q {
		goto aD
	}
m:
	gf = 0
	b4 = Fn861(m, 2, gf)
	a = m.M
	kC = *(*float64)(unsafe.Add(a, _consts[129]))
	b5 = P + b4*24 + base.I32_trunc_sat_f64_u(kC)
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = O
	b8 = b4
	goto aA
aB:
	b0 = bY
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[126])) = O
	b6 = P
	goto az
an:
	g7 = 0
	cL = *(*int32)(unsafe.Add(a, _consts[119]))
	x = cL + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = x
	switch c + -99 {
	case 0:
		goto aE
	default:
	case 3:
		goto aF
	case 11:
		goto aG
	case 15:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 21:
		goto aL
	}
	if n|h == 0 {
		u = cL
		goto aM
	}
	if h != 0 {
		goto aN
	}
	fx = base.F64_convert_i32_u(h)
aO:
	eM = b + 352
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(eM))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto n
	}
	lI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(lI, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(fx, float64(0)) != 0 {
		goto ag
	}
n:
	jt = *(*int32)(unsafe.Add(a, _consts[119]))
	u = jt + -1
aM:
	ju = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = u
	eN = *(*int32)(unsafe.Add(a, _consts[120]))
	if eN <= u {
		l = -1
		goto o
	}
	lJ = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(lJ, float64(0)) != 0 {
		goto aP
	}
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = *(*float64)(unsafe.Add(a, _consts[122]))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw+base.I32_trunc_sat_f64_u(lK)+u<<1)+4)))
	l = jx
o:
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
	if l&-1024 != 55296 {
		i = l
		goto d
	}
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[123]))
	if jC&144 == jB {
		i = l
		goto d
	}
	bn = u + 1
	if eN <= bn {
		i = l
		goto d
	}
	lM = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(lM, float64(0)) != 0 {
		goto aQ
	}
	jD = 0
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = *(*float64)(unsafe.Add(a, _consts[122]))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE+base.I32_trunc_sat_f64_u(lN)+bn<<1)+4)))
	bo = jF
aR:
	if bo&64512 != 56320 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 2
	i = l<<10 + bo + -56613888
d:
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[130]))
	jL = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = jK + jL
	jM = m.G0
	bp = jM - 16
	m.G0 = bp
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if jN&2 != 0 {
		goto aS
	}
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = jO
aT:
	jX = 0
	eX = Fn861(m, 1, jX)
	a = m.M
	lS = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(eW+eX*24+base.I32_trunc_sat_f64_u(lS))+4)) = i
	eY = eX
aU:
	m.G0 = bp + 16
	d = eY
	goto a
am:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = gQ + 1
	kP = *(*float64)(unsafe.Add(a, _consts[131]))
	if base.F64_ne(kP, float64(0)) != 0 {
		goto p
	}
	if n != 0 {
		goto p
	}
	if h == 0 {
		goto aV
	}
p:
	Fn917(m, b+320)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	aV = 1
	aW = Fn861(m, 5, aV)
	a = m.M
	gS = 0
	kQ = *(*float64)(unsafe.Add(a, _consts[129]))
	cy = j + aW*24 + base.I32_trunc_sat_f64_u(kQ)
	kR = *(*float64)(unsafe.Add(a, _consts[132]))
	aX = base.I32_trunc_sat_f64_u(kR)
	gT = *(*int32)(unsafe.Add(a, uint32(j+aX)))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = gT
	gU = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = int32(uint32(gU)>>(uint(aV)%32)) & aV
	kn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ko
	cz = b + 352
	Fn2067(m, cz, aX, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(aW)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	kp = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kp
	Fn2067(m, cz, aX, b+144)
	a = m.M
	d = aW
	goto a
f:
	v = 0
	gD = m.G0
	aT = gD - 16
	m.G0 = aT
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if gE&2 != 0 {
		goto aW
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = gF
aX:
	gO = 0
	cw = Fn861(m, 1, gO)
	a = m.M
	kO = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cv+cw*24+base.I32_trunc_sat_f64_u(kO))+4)) = v
	cx = cw
aY:
	m.G0 = aT + 16
	d = cx
	goto a
ao:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ca+r)+4)))
	aN = gk
	goto ap
aq:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(Q+r)+4)))
	aO = gn
	goto ar
as:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(Q+R<<1)+4)))
	aQ = gq
	goto at
au:
	gu = 0
	S = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, aR, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	gv = *(*int32)(unsafe.Add(a, _consts[126]))
	kH = *(*float64)(unsafe.Add(a, _consts[127]))
	cc = gv<<3 + base.I32_trunc_sat_f64_u(kH)
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto aZ
	}
	ce = cd
a0:
	cf = T + ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cf))) = k
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[126]))
	aS = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = gx + aS
	gy = *(*int32)(unsafe.Add(a, _consts[123]))
	cg = Fn897(m, S, aS, base.B2i32(gy&144 == gw))
	a = m.M
	if aS < cg {
		goto q
	}
	kI = *(*float64)(unsafe.Add(a, _consts[127]))
	ch = T + base.I32_trunc_sat_f64_u(kI) + S<<3
	gz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if gz != k {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if gA == k {
		goto a1
	}
q:
	gB = 0
	ci = Fn861(m, 2, gB)
	a = m.M
	kJ = *(*float64)(unsafe.Add(a, _consts[129]))
	cj = T + ci*24 + base.I32_trunc_sat_f64_u(kJ)
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = S
	cm = ci
	goto aw
aZ:
	ce = cc
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[126])) = S
	ck = T
	goto av
aW:
	gG = 0
	U = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, aT, 1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	gH = *(*int32)(unsafe.Add(a, _consts[126]))
	kL = *(*float64)(unsafe.Add(a, _consts[127]))
	cn = gH<<3 + base.I32_trunc_sat_f64_u(kL)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto a2
	}
	cp = co
a3:
	cq = V + cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cq))) = v
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[126]))
	aU = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = gJ + aU
	gK = *(*int32)(unsafe.Add(a, _consts[123]))
	cr = Fn897(m, U, aU, base.B2i32(gK&144 == gI))
	a = m.M
	if aU < cr {
		goto r
	}
	kM = *(*float64)(unsafe.Add(a, _consts[127]))
	cs = V + base.I32_trunc_sat_f64_u(kM) + U<<3
	gL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gL != v {
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if gM == v {
		goto a4
	}
r:
	gN = 0
	ct = Fn861(m, 2, gN)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, _consts[129]))
	cu = V + ct*24 + base.I32_trunc_sat_f64_u(kN)
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = U
	cx = ct
	goto aY
a2:
	cp = cn
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[126])) = U
	cv = V
	goto aX
aV:
	w = 107
	gV = m.G0
	aY = gV - 16
	m.G0 = aY
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if gW&2 != 0 {
		goto a5
	}
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = gX
a6:
	g6 = 0
	cJ = Fn861(m, 1, g6)
	a = m.M
	kV = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ*24+base.I32_trunc_sat_f64_u(kV))+4)) = w
	cK = cJ
a7:
	m.G0 = aY + 16
	d = cK
	goto a
a5:
	gY = 0
	W = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, aY, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = *(*int32)(unsafe.Add(a, _consts[126]))
	kS = *(*float64)(unsafe.Add(a, _consts[127]))
	cA = gZ<<3 + base.I32_trunc_sat_f64_u(kS)
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto a8
	}
	cC = cB
a9:
	cD = X + cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[126]))
	aZ = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = g1 + aZ
	g2 = *(*int32)(unsafe.Add(a, _consts[123]))
	cE = Fn897(m, W, aZ, base.B2i32(g2&144 == g0))
	a = m.M
	if aZ < cE {
		goto s
	}
	kT = *(*float64)(unsafe.Add(a, _consts[127]))
	cF = X + base.I32_trunc_sat_f64_u(kT) + W<<3
	g3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if g3 != w {
		goto s
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if g4 == w {
		goto ba
	}
s:
	g5 = 0
	cG = Fn861(m, 2, g5)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, _consts[129]))
	cH = X + cG*24 + base.I32_trunc_sat_f64_u(kU)
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = W
	cK = cG
	goto a7
a8:
	cC = cA
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[126])) = W
	cI = X
	goto a6
aE:
	iT = *(*int32)(unsafe.Add(a, _consts[120]))
	if iT <= x {
		goto t
	}
	iU = *(*int32)(unsafe.Add(a, _consts[120]))
	if iU <= x {
		en = -1
		goto u
	}
	lw = *(*float64)(unsafe.Add(a, _consts[121]))
	if base.F64_eq(lw, float64(0)) != 0 {
		goto bb
	}
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[0]))
	lx = *(*float64)(unsafe.Add(a, _consts[122]))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(iW+base.I32_trunc_sat_f64_u(lx)+x<<1)+4)))
	bi = iX
bc:
	if uint32(bi&-33+-91) < 4294967270 {
		goto t
	}
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = i2 + 1
	F = bi & 31
	i3 = m.G0
	bj = i3 - 16
	m.G0 = bj
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if i4&2 != 0 {
		goto bd
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = i5
be:
	je = 0
	ex = Fn861(m, 1, je)
	a = m.M
	lC = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(ew+ex*24+base.I32_trunc_sat_f64_u(lC))+4)) = F
	ey = ex
bf:
	m.G0 = bj + 16
	d = ey
	goto a
aJ:
	t = Fn634(m, 117)
	a = m.M
	if t < 0 {
		goto bg
	}
	iv = m.G0
	be = iv - 16
	m.G0 = be
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if iw&2 != 0 {
		goto bh
	}
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = ix
bi:
	iG = 0
	ea = Fn861(m, 1, iG)
	a = m.M
	lr = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(d9+ea*24+base.I32_trunc_sat_f64_u(lr))+4)) = t
	eb = ea
bj:
	m.G0 = be + 16
	d = eb
	goto a
aL:
	s = Fn634(m, 120)
	a = m.M
	if s < 0 {
		goto bk
	}
	h6 = m.G0
	ba = h6 - 16
	m.G0 = ba
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if h7&2 != 0 {
		goto bl
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = h8
bm:
	ii = 0
	dO = Fn861(m, 1, ii)
	a = m.M
	lj = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(dN+dO*24+base.I32_trunc_sat_f64_u(lj))+4)) = s
	dP = dO
bn:
	m.G0 = ba + 16
	d = dP
	goto a
aF:
	C = 12
	hU = m.G0
	a8 = hU - 16
	m.G0 = a8
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if hV&2 != 0 {
		goto bo
	}
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = hW
bp:
	h5 = 0
	dD = Fn861(m, 1, h5)
	a = m.M
	lf = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(dC+dD*24+base.I32_trunc_sat_f64_u(lf))+4)) = C
	dE = dD
bq:
	m.G0 = a8 + 16
	d = dE
	goto a
aK:
	B = 11
	hI = m.G0
	a6 = hI - 16
	m.G0 = a6
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if hJ&2 != 0 {
		goto br
	}
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = hK
bs:
	hT = 0
	ds = Fn861(m, 1, hT)
	a = m.M
	lb = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(dr+ds*24+base.I32_trunc_sat_f64_u(lb))+4)) = B
	dt = ds
bt:
	m.G0 = a6 + 16
	d = dt
	goto a
aI:
	A = 9
	hw = m.G0
	a4 = hw - 16
	m.G0 = a4
	hx = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if hx&2 != 0 {
		goto bu
	}
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = hy
bv:
	hH = 0
	dh = Fn861(m, 1, hH)
	a = m.M
	k7 = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(dg+dh*24+base.I32_trunc_sat_f64_u(k7))+4)) = A
	di = dh
bw:
	m.G0 = a4 + 16
	d = di
	goto a
aH:
	z = 13
	hk = m.G0
	a2 = hk - 16
	m.G0 = a2
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if hl&2 != 0 {
		goto bx
	}
	hm = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = hm
by:
	hv = 0
	c6 = Fn861(m, 1, hv)
	a = m.M
	k3 = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c5+c6*24+base.I32_trunc_sat_f64_u(k3))+4)) = z
	c7 = c6
bz:
	m.G0 = a2 + 16
	d = c7
	goto a
aG:
	y = 10
	g8 = m.G0
	a0 = g8 - 16
	m.G0 = a0
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if g9&2 != 0 {
		goto bA
	}
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = ha
bB:
	hj = 0
	cV = Fn861(m, 1, hj)
	a = m.M
	kZ = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cU+cV*24+base.I32_trunc_sat_f64_u(kZ))+4)) = y
	cW = cV
bC:
	m.G0 = a0 + 16
	d = cW
	goto a
bA:
	hb = 0
	Y = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, a0, 1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*int32)(unsafe.Add(a, _consts[126]))
	kW = *(*float64)(unsafe.Add(a, _consts[127]))
	cM = hc<<3 + base.I32_trunc_sat_f64_u(kW)
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bD
	}
	cO = cN
bE:
	cP = Z + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(cP))) = y
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[126]))
	a1 = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = he + a1
	hf = *(*int32)(unsafe.Add(a, _consts[123]))
	cQ = Fn897(m, Y, a1, base.B2i32(hf&144 == hd))
	a = m.M
	if a1 < cQ {
		goto v
	}
	kX = *(*float64)(unsafe.Add(a, _consts[127]))
	cR = Z + base.I32_trunc_sat_f64_u(kX) + Y<<3
	hg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if hg != y {
		goto v
	}
	hh = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if hh == y {
		goto bF
	}
v:
	hi = 0
	cS = Fn861(m, 2, hi)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, _consts[129]))
	cT = Z + cS*24 + base.I32_trunc_sat_f64_u(kY)
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = Y
	cW = cS
	goto bC
bD:
	cO = cM
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[126])) = Y
	cU = Z
	goto bB
bx:
	hn = 0
	aa = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, a2, 1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ho = *(*int32)(unsafe.Add(a, _consts[126]))
	k0 = *(*float64)(unsafe.Add(a, _consts[127]))
	cX = ho<<3 + base.I32_trunc_sat_f64_u(k0)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto bG
	}
	cZ = cY
bH:
	c0 = ab + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c0))) = z
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[126]))
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = hq + a3
	hr = *(*int32)(unsafe.Add(a, _consts[123]))
	c1 = Fn897(m, aa, a3, base.B2i32(hr&144 == hp))
	a = m.M
	if a3 < c1 {
		goto w
	}
	k1 = *(*float64)(unsafe.Add(a, _consts[127]))
	c2 = ab + base.I32_trunc_sat_f64_u(k1) + aa<<3
	hs = *(*int32)(unsafe.Add(a, uint32(c2)))
	if hs != z {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if ht == z {
		goto bI
	}
w:
	hu = 0
	c3 = Fn861(m, 2, hu)
	a = m.M
	k2 = *(*float64)(unsafe.Add(a, _consts[129]))
	c4 = ab + c3*24 + base.I32_trunc_sat_f64_u(k2)
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = aa
	c7 = c3
	goto bz
bG:
	cZ = cX
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[126])) = aa
	c5 = ab
	goto by
bu:
	hz = 0
	ac = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, a4, 1)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	hA = *(*int32)(unsafe.Add(a, _consts[126]))
	k4 = *(*float64)(unsafe.Add(a, _consts[127]))
	c8 = hA<<3 + base.I32_trunc_sat_f64_u(k4)
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto bJ
	}
	da = c9
bK:
	db = ad + da
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(db))) = A
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[126]))
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = hC + a5
	hD = *(*int32)(unsafe.Add(a, _consts[123]))
	dc = Fn897(m, ac, a5, base.B2i32(hD&144 == hB))
	a = m.M
	if a5 < dc {
		goto x
	}
	k5 = *(*float64)(unsafe.Add(a, _consts[127]))
	dd = ad + base.I32_trunc_sat_f64_u(k5) + ac<<3
	hE = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hE != A {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if hF == A {
		goto bL
	}
x:
	hG = 0
	de = Fn861(m, 2, hG)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, _consts[129]))
	df = ad + de*24 + base.I32_trunc_sat_f64_u(k6)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ac
	di = de
	goto bw
bJ:
	da = c8
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[126])) = ac
	dg = ad
	goto bv
br:
	hL = 0
	ae = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, a6, 1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = *(*int32)(unsafe.Add(a, _consts[126]))
	k8 = *(*float64)(unsafe.Add(a, _consts[127]))
	dj = hM<<3 + base.I32_trunc_sat_f64_u(k8)
	dk = 2147483647
	if uint32(dj) < uint32(dk) {
		goto bM
	}
	dl = dk
bN:
	dm = af + dl
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(dm))) = B
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[126]))
	a7 = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = hO + a7
	hP = *(*int32)(unsafe.Add(a, _consts[123]))
	dn = Fn897(m, ae, a7, base.B2i32(hP&144 == hN))
	a = m.M
	if a7 < dn {
		goto y
	}
	k9 = *(*float64)(unsafe.Add(a, _consts[127]))
	do = af + base.I32_trunc_sat_f64_u(k9) + ae<<3
	hQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if hQ != B {
		goto y
	}
	hR = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if hR == B {
		goto bO
	}
y:
	hS = 0
	dp = Fn861(m, 2, hS)
	a = m.M
	la = *(*float64)(unsafe.Add(a, _consts[129]))
	dq = af + dp*24 + base.I32_trunc_sat_f64_u(la)
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = ae
	dt = dp
	goto bt
bM:
	dl = dj
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[126])) = ae
	dr = af
	goto bs
bo:
	hX = 0
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, a8, 1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	hY = *(*int32)(unsafe.Add(a, _consts[126]))
	lc = *(*float64)(unsafe.Add(a, _consts[127]))
	du = hY<<3 + base.I32_trunc_sat_f64_u(lc)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto bP
	}
	dw = dv
bQ:
	dx = ah + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(dx))) = C
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[126]))
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = h0 + a9
	h1 = *(*int32)(unsafe.Add(a, _consts[123]))
	dy = Fn897(m, ag, a9, base.B2i32(h1&144 == hZ))
	a = m.M
	if a9 < dy {
		goto z
	}
	ld = *(*float64)(unsafe.Add(a, _consts[127]))
	dz = ah + base.I32_trunc_sat_f64_u(ld) + ag<<3
	h2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if h2 != C {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if h3 == C {
		goto bR
	}
z:
	h4 = 0
	dA = Fn861(m, 2, h4)
	a = m.M
	le = *(*float64)(unsafe.Add(a, _consts[129]))
	dB = ah + dA*24 + base.I32_trunc_sat_f64_u(le)
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = ag
	dE = dA
	goto bq
bP:
	dw = du
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[126])) = ag
	dC = ah
	goto bp
bk:
	if n|h != 0 {
		goto aj
	}
	D = 120
	ij = m.G0
	bc = ij - 16
	m.G0 = bc
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ik&2 != 0 {
		goto bS
	}
	il = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = il
bT:
	iu = 0
	dZ = Fn861(m, 1, iu)
	a = m.M
	ln = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(dY+dZ*24+base.I32_trunc_sat_f64_u(ln))+4)) = D
	d0 = dZ
bU:
	m.G0 = bc + 16
	d = d0
	goto a
bl:
	h9 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, ba, 1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ia = *(*int32)(unsafe.Add(a, _consts[126]))
	lg = *(*float64)(unsafe.Add(a, _consts[127]))
	dF = ia<<3 + base.I32_trunc_sat_f64_u(lg)
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto bV
	}
	dH = dG
bW:
	dI = aj + dH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(dI))) = s
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[126]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = ic + bb
	id = *(*int32)(unsafe.Add(a, _consts[123]))
	dJ = Fn897(m, ai, bb, base.B2i32(id&144 == ib))
	a = m.M
	if bb < dJ {
		goto A
	}
	lh = *(*float64)(unsafe.Add(a, _consts[127]))
	dK = aj + base.I32_trunc_sat_f64_u(lh) + ai<<3
	ie = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ie != s {
		goto A
	}
	ig = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ig == s {
		goto bX
	}
A:
	ih = 0
	dL = Fn861(m, 2, ih)
	a = m.M
	li = *(*float64)(unsafe.Add(a, _consts[129]))
	dM = aj + dL*24 + base.I32_trunc_sat_f64_u(li)
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = ai
	dP = dL
	goto bn
bV:
	dH = dF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, _consts[126])) = ai
	dN = aj
	goto bm
bS:
	im = 0
	ak = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bc, 1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	in = *(*int32)(unsafe.Add(a, _consts[126]))
	lk = *(*float64)(unsafe.Add(a, _consts[127]))
	dQ = in<<3 + base.I32_trunc_sat_f64_u(lk)
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto bY
	}
	dS = dR
bZ:
	dT = al + dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[126]))
	bd = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = ip + bd
	iq = *(*int32)(unsafe.Add(a, _consts[123]))
	dU = Fn897(m, ak, bd, base.B2i32(iq&144 == io))
	a = m.M
	if bd < dU {
		goto B
	}
	ll = *(*float64)(unsafe.Add(a, _consts[127]))
	dV = al + base.I32_trunc_sat_f64_u(ll) + ak<<3
	ir = *(*int32)(unsafe.Add(a, uint32(dV)))
	if ir != D {
		goto B
	}
	is = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if is == D {
		goto b0
	}
B:
	it = 0
	dW = Fn861(m, 2, it)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, _consts[129]))
	dX = al + dW*24 + base.I32_trunc_sat_f64_u(lm)
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = ak
	d0 = dW
	goto bU
bY:
	dS = dQ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[126])) = ak
	dY = al
	goto bT
bg:
	if n|h != 0 {
		goto ai
	}
	E = 117
	iH = m.G0
	bg = iH - 16
	m.G0 = bg
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if iI&2 != 0 {
		goto b1
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = iJ
b2:
	iS = 0
	el = Fn861(m, 1, iS)
	a = m.M
	lv = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(ek+el*24+base.I32_trunc_sat_f64_u(lv))+4)) = E
	em = el
b3:
	m.G0 = bg + 16
	d = em
	goto a
bh:
	iy = 0
	am = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, be, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	iz = *(*int32)(unsafe.Add(a, _consts[126]))
	lo = *(*float64)(unsafe.Add(a, _consts[127]))
	d1 = iz<<3 + base.I32_trunc_sat_f64_u(lo)
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto b4
	}
	d3 = d2
b5:
	d4 = an + d3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	iA = 0
	iB = *(*int32)(unsafe.Add(a, _consts[126]))
	bf = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = iB + bf
	iC = *(*int32)(unsafe.Add(a, _consts[123]))
	d5 = Fn897(m, am, bf, base.B2i32(iC&144 == iA))
	a = m.M
	if bf < d5 {
		goto C
	}
	lp = *(*float64)(unsafe.Add(a, _consts[127]))
	d6 = an + base.I32_trunc_sat_f64_u(lp) + am<<3
	iD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iD != t {
		goto C
	}
	iE = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if iE == t {
		goto b6
	}
C:
	iF = 0
	d7 = Fn861(m, 2, iF)
	a = m.M
	lq = *(*float64)(unsafe.Add(a, _consts[129]))
	d8 = an + d7*24 + base.I32_trunc_sat_f64_u(lq)
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = am
	eb = d7
	goto bj
b4:
	d3 = d1
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[126])) = am
	d9 = an
	goto bi
b1:
	iK = 0
	ao = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bg, 1)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	iL = *(*int32)(unsafe.Add(a, _consts[126]))
	ls = *(*float64)(unsafe.Add(a, _consts[127]))
	ec = iL<<3 + base.I32_trunc_sat_f64_u(ls)
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto b7
	}
	ee = ed
b8:
	ef = ap + ee
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ef))) = E
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[126]))
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = iN + bh
	iO = *(*int32)(unsafe.Add(a, _consts[123]))
	eg = Fn897(m, ao, bh, base.B2i32(iO&144 == iM))
	a = m.M
	if bh < eg {
		goto D
	}
	lt = *(*float64)(unsafe.Add(a, _consts[127]))
	eh = ap + base.I32_trunc_sat_f64_u(lt) + ao<<3
	iP = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iP != E {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if iQ == E {
		goto b9
	}
D:
	iR = 0
	ei = Fn861(m, 2, iR)
	a = m.M
	lu = *(*float64)(unsafe.Add(a, _consts[129]))
	ej = ap + ei*24 + base.I32_trunc_sat_f64_u(lu)
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ao
	em = ei
	goto b3
b7:
	ee = ec
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[126])) = ao
	ek = ap
	goto b2
t:
	if n|h != 0 {
		goto ah
	}
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = jg + -1
	G = 92
	jh = m.G0
	bl = jh - 16
	m.G0 = bl
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ji&2 != 0 {
		goto ca
	}
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = jj
cb:
	js = 0
	eI = Fn861(m, 1, js)
	a = m.M
	lG = *(*float64)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(eH+eI*24+base.I32_trunc_sat_f64_u(lG))+4)) = G
	eJ = eI
cc:
	m.G0 = bl + 16
	d = eJ
	goto a
u:
	bi = en
	goto bc
bb:
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ly = *(*float64)(unsafe.Add(a, _consts[122]))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+base.I32_trunc_sat_f64_u(ly)+x)+4)))
	en = i0
	goto u
bd:
	i6 = 0
	aq = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bj, 1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i7 = *(*int32)(unsafe.Add(a, _consts[126]))
	lz = *(*float64)(unsafe.Add(a, _consts[127]))
	eo = i7<<3 + base.I32_trunc_sat_f64_u(lz)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto cd
	}
	eq = ep
ce:
	er = ar + eq
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(er))) = F
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[126]))
	bk = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = i9 + bk
	ja = *(*int32)(unsafe.Add(a, _consts[123]))
	es = Fn897(m, aq, bk, base.B2i32(ja&144 == i8))
	a = m.M
	if bk < es {
		goto E
	}
	lA = *(*float64)(unsafe.Add(a, _consts[127]))
	et = ar + base.I32_trunc_sat_f64_u(lA) + aq<<3
	jb = *(*int32)(unsafe.Add(a, uint32(et)))
	if jb != F {
		goto E
	}
	jc = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jc == F {
		goto cf
	}
E:
	jd = 0
	eu = Fn861(m, 2, jd)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, _consts[129]))
	ev = ar + eu*24 + base.I32_trunc_sat_f64_u(lB)
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = aq
	ey = eu
	goto bf
cd:
	eq = eo
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[126])) = aq
	ew = ar
	goto be
ca:
	jk = 0
	as = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bl, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	jl = *(*int32)(unsafe.Add(a, _consts[126]))
	lD = *(*float64)(unsafe.Add(a, _consts[127]))
	ez = jl<<3 + base.I32_trunc_sat_f64_u(lD)
	eA = 2147483647
	if uint32(ez) < uint32(eA) {
		goto cg
	}
	eB = eA
ch:
	eC = at + eB
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(eC))) = G
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[126]))
	bm = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = jn + bm
	jo = *(*int32)(unsafe.Add(a, _consts[123]))
	eD = Fn897(m, as, bm, base.B2i32(jo&144 == jm))
	a = m.M
	if bm < eD {
		goto F
	}
	lE = *(*float64)(unsafe.Add(a, _consts[127]))
	eE = at + base.I32_trunc_sat_f64_u(lE) + as<<3
	jp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if jp != G {
		goto F
	}
	jq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if jq == G {
		goto ci
	}
F:
	jr = 0
	eF = Fn861(m, 2, jr)
	a = m.M
	lF = *(*float64)(unsafe.Add(a, _consts[129]))
	eG = at + eF*24 + base.I32_trunc_sat_f64_u(lF)
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = as
	eJ = eF
	goto cc
cg:
	eB = ez
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[126])) = as
	eH = at
	goto cb
aN:
	eK = b + 352
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = 2
	eL = 3
	*(*float64)(unsafe.Add(a, uint32(eK))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(eL)) | base.B2i32(uint32(c+-42) < uint32(eL)) | base.B2i32(c&-3 == 33))))))) & 1)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	fx = lH
	goto aO
aP:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	lL = *(*float64)(unsafe.Add(a, _consts[122]))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+base.I32_trunc_sat_f64_u(lL)+u)+4)))
	l = jA
	goto o
aQ:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	lO = *(*float64)(unsafe.Add(a, _consts[122]))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+base.I32_trunc_sat_f64_u(lO)+bn)+4)))
	bo = jI
	goto aR
aS:
	jP = 0
	au = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bp, 1)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	jQ = *(*int32)(unsafe.Add(a, _consts[126]))
	lP = *(*float64)(unsafe.Add(a, _consts[127]))
	eO = jQ<<3 + base.I32_trunc_sat_f64_u(lP)
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto cj
	}
	eQ = eP
ck:
	eR = av + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(eR))) = i
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[126]))
	bq = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = jS + bq
	jT = *(*int32)(unsafe.Add(a, _consts[123]))
	eS = Fn897(m, au, bq, base.B2i32(jT&144 == jR))
	a = m.M
	if bq < eS {
		goto G
	}
	lQ = *(*float64)(unsafe.Add(a, _consts[127]))
	eT = av + base.I32_trunc_sat_f64_u(lQ) + au<<3
	jU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jU != i {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if jV == i {
		goto cl
	}
G:
	jW = 0
	eU = Fn861(m, 2, jW)
	a = m.M
	lR = *(*float64)(unsafe.Add(a, _consts[129]))
	eV = av + eU*24 + base.I32_trunc_sat_f64_u(lR)
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = au
	eY = eU
	goto aU
cj:
	eQ = eO
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[126])) = au
	eW = av
	goto aT
ab:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+aw<<1)+4)))
	bt = j6
	goto ac
ad:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ax<<1)+4)))
	bu = j8
	goto ae
Y:
	kc = 0
	az = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn863(m, bv, 1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	kd = *(*int32)(unsafe.Add(a, _consts[126]))
	lT = *(*float64)(unsafe.Add(a, _consts[127]))
	e0 = kd<<3 + base.I32_trunc_sat_f64_u(lT)
	e1 = 2147483647
	if uint32(e0) < uint32(e1) {
		goto cm
	}
	e2 = e1
cn:
	e3 = aA + e2
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e3))) = f
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[126]))
	bw = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = kf + bw
	kg = *(*int32)(unsafe.Add(a, _consts[123]))
	e4 = Fn897(m, az, bw, base.B2i32(kg&144 == ke))
	a = m.M
	if bw < e4 {
		goto H
	}
	lU = *(*float64)(unsafe.Add(a, _consts[127]))
	e5 = aA + base.I32_trunc_sat_f64_u(lU) + az<<3
	kh = *(*int32)(unsafe.Add(a, uint32(e5)))
	if kh != f {
		goto H
	}
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if ki == f {
		goto co
	}
H:
	kj = 0
	e6 = Fn861(m, 2, kj)
	a = m.M
	lV = *(*float64)(unsafe.Add(a, _consts[129]))
	e7 = aA + e6*24 + base.I32_trunc_sat_f64_u(lV)
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = az
	fa = e6
	goto aa
cm:
	e2 = e0
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[126])) = az
	e8 = aA
	goto Z
}
func Fn979(m *base.Module) int32 {
	b := m.M
	var aH, a, g, aI, h, i, j, e, d, aJ, aK, aL, c, f, k, l int32
	var n, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, o int32
	var p, q, r, s, t, a8, u, v, w, x, a9, ba, y, z, A, B int64
	var bb, bc, C, D, E, F, bd, be, G, H, I, J, bf, bg, K, L int64
	var N, O, bh, bi, P, Q, R, S, bj, bk, T, U, V, W, bl, bm int64
	var X, Y, Z, aa, bn, bo, ab, ac, ad, ae, bp, bq, af, ag, ah, ai int64
	var br, bs, aj, ak, al, am, bt, bu, an, ao, ap, aq, bv, bw, ar, as int64
	var at, au, bx, by, av, aw, ax, ay, bz, bA, az, aA, bB, bC, bD, bE int64
	var aB, aC, aD, aE, bF, bG, aF, aG, bH, bI, bJ, bK int64
	_ = a4
	aH = m.G0
	a = aH - 1456
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[133]))
	if g != 0 {
		o = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[2]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	aJ = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	if uint32(aJ) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3]))) = d + j
	aK = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(aK+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = aI + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474980380672
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[133])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(c)
	p = 4676911247210315776
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = p
	q = 4679425830303039488
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q
	Fn946(m, a+1392, a+848, a+832, a+816, 10)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	u = 4676912346721943552
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = v
	w = 4679426380058853376
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = x
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ba
	Fn946(m, a+1392, a+800, a+784, a+768, 10)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = 4676914545745199104
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = z
	A = 4679429678593736704
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = B
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bc
	Fn946(m, a+1392, a+752, a+736, a+720, 10)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	C = 4676916744768454656
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = D
	E = 4679428579082108928
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = F
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = be
	Fn946(m, a+1392, a+704, a+688, a+672, 10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = 4676829883349860352
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = H
	I = 4679424730791411712
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = J
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bg
	Fn946(m, a+1392, a+656, a+640, a+624, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 4676832082373115904
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = L
	N = 4679425280547225600
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = O
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bi
	Fn946(m, a+1392, a+608, a+592, a+576, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = 4676834281396371456
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = Q
	R = 4679424181035597824
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = S
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bk
	Fn946(m, a+1392, a+560, a+544, a+528, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = 4676918943791710208
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = U
	V = 4679429128837922816
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = W
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bm
	Fn946(m, a+1392, a+512, a+496, a+480, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = 4676653961489416192
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Y
	Z = 4679427479570481152
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aa
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bo
	Fn946(m, a+1392, a+464, a+448, a+432, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = 4676921142814965760
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ac
	ad = 4679430778105364480
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ae
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bq
	Fn946(m, a+1392, a+416, a+400, a+384, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = 4676836480419627008
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ag
	ah = 4679423631279783936
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ai
	br = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bs
	Fn946(m, a+1392, a+368, a+352, a+336, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aj = 4676922242326593536
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ak
	al = 4679426929814667264
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = am
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	Fn946(m, a+1392, a+320, a+304, a+288, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	an = 4676924441349849088
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ao
	ap = 4679428029326295040
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bw
	Fn946(m, a+1392, a+272, a+256, a+240, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ar = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = as
	at = 4679430228349550592
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = au
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = by
	Fn946(m, a+1392, a+224, a+208, a+192, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	av = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aw
	ax = 4679431327861178368
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ay
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	Fn946(m, a+1392, a+176, a+160, a+144, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	az = 4679422531768156160
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bC
	bD = *(*int64)(unsafe.Add(b, _consts[135]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bD
	bE = *(*int64)(unsafe.Add(b, _consts[136]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bE
	Fn946(m, a+1392, a+128, a+112, a+96, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aB = 4676926640373104640
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aB
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aC
	aD = 4679423081523970048
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bG
	Fn946(m, a+1392, a+80, a+64, a+48, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 4625196817309499392
	a3 = *(*int32)(unsafe.Add(b, _consts[137]))
	if a3 != 0 {
		goto g
	}
	a4 = Fn978(m)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
g:
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aF
	aG = 4678812302814740480
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bK
	*(*int64)(unsafe.Add(b, uint32(a))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	Fn946(m, a+1392, a+32, a+16, a, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[133]))
	o = a7
b:
	m.G0 = a + 1456
	return o
c:
	aL = Fn1985(m, j, i)
	b = m.M
	c = aL
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, b, bX, bY, x, P, au, i, y, Q, av, aw, ax, ay, n, R int32
	var az, S, aA, aB, aC, aD, z, T, o, aE, aF, aG, U, V, aH, aI int32
	var aJ, aK, aL, W, aM, A, aN, bZ, aO, X, B, b0, aP, Y, aQ, aR int32
	var p, aS, aT, g, d, c, e, C, b1, Z, q, aU, aV, aW, aX, D int32
	var aY, b2, b3, aZ, a0, r, aa, b4, a1, b5, a2, a3, b6, a4, E, b7 int32
	var ab, ac, F, a5, a6, b8, G, ad, H, b9, a7, s, a8, a9, ca, ba int32
	var bb, cb, bc, ae, cc, cd, bd, af, be, bf, t, bg, ce, cf, ag, ah int32
	var ai, cg, bh, ch, j, ci, bi, cj, ck, cl, I, aj, cm, cn, bj, bk int32
	var bl, bm, bn, J, co, ak, al, cp, bo, bp, cq, K, bq, cr, br, bs int32
	var cs, bt, bu, am, bv, ct, an, cu, cv, cw, L, cx, cy, cz, cA, cB int32
	var cC, cD, N, u, bw, cE, cF, cG, cH, cI, bx, cJ, cK, cL, cM, cN int32
	var v, k, by, bz, cO, bA, bB, bC, cP, bD, bE, cQ, bF, bG, cR, cS int32
	var cT, bH, cU, cV, ao, cW, cX, cY, ap, cZ, c0, bI, c1, c2, c3, c4 int32
	var c5 int32
	var c6, c7, c8, c9, h, bJ, bK, da, db, dc, dd, bL, bM, de, df, bN int64
	var dg, dh, di, bO, dj, dk, bP, dl, dm, aq, dn, do, dp, dq, dr, ds int64
	var dt, du, ar, dv, dw, bQ int64
	var f, as, dx, w, l, bR, bS, bT, bU, at, dy, O, bV float64
	_ = cK
	bW = m.G0
	b = bW - 272
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto u
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	Fn653(m, b+256, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c9
u:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto i
	}
	P = base.I32_trunc_sat_f64_u(f)
	au = 2147483647
	if uint32(P) < uint32(au) {
		goto v
	}
	i = au
w:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(y+P)))
	if x != 67 {
		goto x
	}
	av = 1
	aw = Q << (uint(av) % 32)
	if av <= aw {
		goto y
	}
	p = 374761393
f:
	aS = (int32(uint32(p)>>15) ^ p) * -2048144777
	aT = (int32(uint32(aS)>>13) ^ aS) * -1028477379
	g = int32(uint32(aT)>>16) ^ aT
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(as)
	if d == 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = b1 * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Z + q
	if x != 5 {
		goto A
	}
	if Z < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(f)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto B
	}
	aX = aW
C:
	D = q
D:
	aY = c + D
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if b2 != aX {
		goto E
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if b3&255 == 5 {
		j = D
		goto d
	}
E:
	aZ = D + 20
	if aZ < aU {
		D = aZ
		goto D
	}
a:
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bv = base.I32_wrap_i64(bO)
	if bv == 7 {
		goto j
	}
	if bv != 33 {
		goto F
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	Fn782(m, b+256, b+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bP+-1) {
		goto G
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bS = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bR, bS) | base.F64_lt(bR, bS) ^ 1)
g:
	if base.F64_ne(O, float64(0)) != 0 {
		goto H
	}
I:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = Fn710(m, b+16, b, g, 10)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	v = cB
	k = cC
k:
	by = v + d
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if cO != 0 {
		goto J
	}
	bA = v + bz + k*20
	*(*uint8)(unsafe.Add(a, uint32(bA)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = bV
K:
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cP = 0
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bD == cP {
		goto b
	}
	bE = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bD) {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bF = int32(uint32(d) >> 5)
	bG = cQ + bF&134217472 + bF&224
	dv = *(*int64)(unsafe.Add(a, uint32(bG)))
	dw = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	if dv&(int64(1)<<(uint(base.I64_extend_i32_u(bE))%64))&(dw^-1) == 0 {
		goto M
	}
L:
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(d)>>9)))) = uint8(cS)
M:
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bE))))
	if bH == 7 {
		goto b
	}
	if bH == 246 {
		goto b
	}
	cU = 7
	cV = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = int32(uint32(d) >> 13)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ao))))
	switch cW + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
b:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 272
	return
c:
	return
v:
	i = P
	goto w
x:
	W = Q + i
	if Q < 4 {
		X = 374761393
		B = i
		goto P
	}
	aM = 374761393
	A = i
Q:
	aN = A + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aO = base.I32_rotl(bZ*-1028477379+aM, int32(17)) * 668265263
	if A+8 <= W {
		aM = aO
		A = aN
		goto Q
	}
	X = aO
	B = aN
P:
	if W == B {
		Y = X
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aP = -1
	Y = base.I32_rotl(b0&int32(int64(aP<<(uint((W-B)<<3)%32))^int64(aP))*-1028477379+X, int32(17)) * 668265263
R:
	aQ = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	g = int32(uint32(aR)>>16) ^ aR
	goto i
y:
	ax = aw + i
	ay = 0
	n = i + 2
	R = ay
	az = ay
	S = 374761393
S:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	aB = int32(int64(aA&255<<(uint(R)%32)) | int64(az))
	aC = R + 8
	if aC != 32 {
		z = aC
		T = aB
		o = S
		goto T
	}
	aD = 0
	z = aD
	T = aD
	o = base.I32_rotl(aB*-1028477379+S, int32(17)) * 668265263
T:
	aE = int32(uint32(aA) >> 8)
	if aE == 0 {
		U = z
		V = T
		goto U
	}
	aF = int32(int64(aE<<(uint(z)%32)) | int64(T))
	aG = z + 8
	if aG == 32 {
		goto V
	}
	U = aG
	V = aF
U:
	if ax <= n {
		goto W
	}
	aJ = U
	aK = V
	aL = o
X:
	n = n + 2
	R = aJ
	az = aK
	S = aL
	goto S
W:
	if U == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(V*-1028477379+o, int32(17)) * 668265263
	goto f
V:
	aH = base.I32_rotl(aF*-1028477379+o, int32(17)) * 668265263
	aI = 0
	if n < ax {
		aJ = aI
		aK = aI
		aL = aH
		goto X
	}
	p = aH
	goto f
l:
	Fn1983(m, 42, 7616)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1983(m, 42, 7560)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = N + -1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bw != 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20+16))))
	if cF&2 != 0 {
		goto m
	}
	goto l
Z:
	N = aj + 1
	goto e
n:
	if am != 0 {
		N = am
		goto e
	}
	goto a
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	bt = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	bu = bt
ad:
	am = bu
	goto n
z:
	if x != 5 {
		goto ae
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bi == 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[105]))
	cl = *(*int32)(unsafe.Add(a, uint32(c+ck+C*24)+8))
	I = cl + c + 17
	aj = cj
af:
	cm = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cm != base.I32_trunc_sat_f64_u(f) {
		goto ag
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cn&255 == 5 {
		goto Z
	}
ag:
	bj = aj + 1
	if bi != bj {
		I = I + 12
		aj = bj
		goto af
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-ci), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_s(l)
	goto n
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&8 != 0 {
		goto ah
	}
	if Z < 1 {
		goto a
	}
	r = q
ai:
	aa = c + r
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b4 != g {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a1 == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aa+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	b5 = Fn2075(m, b+112, b+96)
	a = m.M
	if b5 != 0 {
		j = r
		goto d
	}
aj:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto ai
	}
	goto a
B:
	aX = aV
	goto C
ah:
	if a0&32 == 0 {
		goto ak
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	a3 = b + 256
	b6 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a4 + base.I32_trunc_sat_f64_u(dx)
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = a4 + b7
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+19)))
	F = ac & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(1) << (uint(ac) % 32)
	if a6 < 16 {
		G = b6
		goto p
	}
	if 15 < uint32(F) {
		goto al
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
am:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_s(w)
p:
	ad = int32(int64(ab) + int64(int32(20)<<(uint(ac)%32)))
	if G == 0 {
		goto an
	}
	base.MemoryFill(m, ad, int32(0), G)
an:
	if a5 < 1 {
		goto ao
	}
	H = 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+H*20)))
	a7 = b9
aq:
	s = a7 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ar
	}
	a8 = 2
	a9 = ad + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ca != 0 {
		goto r
	}
	ba = H + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ae = ba
as:
	if ae != a5 {
		H = ae
		goto ap
	}
ao:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bL
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	cd = cc & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(cd)
ak:
	bd = c + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(af)%32)))
	bf = g
at:
	t = bf & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if int32(1)<<(uint(af)%32) < 32769 {
		goto au
	}
	bg = 2
	ce = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ag = ce
av:
	if ag == 0 {
		goto a
	}
	ah = q + -20 + ag*20
	ai = c + ah
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cg != g {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bh == base.I32_trunc_sat_f64_u(f) {
		j = ah
		goto d
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	de = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	ch = Fn2075(m, b+144, b+128)
	a = m.M
	if ch != 0 {
		j = ah
		goto d
	}
aw:
	bf = t + 1
	goto at
q:
	b8 = Fn1972(m, w)
	a = m.M
	G = b8
	goto p
al:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto am
ax:
	bc = H + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	ae = bc
	goto as
r:
	a7 = s + 1
	goto aq
ar:
	bb = ad + s>>3*20 + s<<1&14
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cb == 0 {
		goto ax
	}
	goto r
au:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ag = cf
	goto av
ae:
	if C == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[105]))
	bl = C * 24
	bm = bk + bl
	bn = c + bm
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(J) {
		goto ay
	}
	if J == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ak = c + co + 8
	al = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cp == g {
		goto aA
	}
	bo = al + 1
	if J != bo {
		ak = ak + 12
		al = bo
		goto az
	}
	goto a
s:
	cr = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cr + K*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(f) {
		N = K
		goto e
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	cs = Fn2075(m, b+192, b+176)
	a = m.M
	if cs == 0 {
		goto a
	}
	N = K
	goto e
aA:
	K = al + 1
	bq = bk
	goto s
ay:
	bp = Fn1179(m, bm, J, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[105]))
	K = bp
	bq = cq
	goto s
aa:
	bt = -2147483648
	goto ab
ac:
	bu = 0
	goto ad
j:
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(dy))+4)))
	O = base.F64_convert_i32_u(cA & 1)
	goto g
F:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	Fn653(m, b+240, b+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cy != 7 {
		goto I
	}
	goto j
G:
	if base.B2i32(bP == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	an = b + 48
	aq = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aq != 1 {
		goto aB
	}
	bT = *(*float64)(unsafe.Add(a, uint32(an)))
	bU = float64(0)
	L = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
h:
	O = base.F64_convert_i32_u(base.B2i32(L == 0))
	goto g
aB:
	at = *(*float64)(unsafe.Add(a, uint32(an)))
	if aq&-129 == 67 {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[0]))
		cw = *(*int32)(unsafe.Add(a, uint32(cv+base.I32_trunc_sat_f64_u(at))))
		L = base.B2i32(cw != cu)
		goto h
	}
	if aq == 4 {
		L = base.F64_ne(at, float64(0))
		goto h
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto h
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cJ&16 == 0 {
		goto aC
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = cL + 1
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = 10
	*(*uint8)(unsafe.Add(a, uint32(c+cM+u*20)+16)) = uint8(cN)
	v = c
	k = u
	goto k
Y:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[105]))
	cI = *(*int32)(unsafe.Add(a, uint32(c+cH+bw*24)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI+u*12+16))))
	if bx&2 == cG {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	if bx == 10 {
		v = c
		k = u
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	Fn712(m, b+256, b+80)
	a = m.M
	goto m
J:
	bB = v + bz
	bC = k << 3
	*(*float64)(unsafe.Add(a, uint32(bB+bC+k&-8+8))) = bV
	*(*uint8)(unsafe.Add(a, uint32(bB+k+bC&-64))) = uint8(ar)
	goto K
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>4)))) = uint8(cU)
	goto b
O:
	if d&8191 != 0 {
		goto b
	}
	goto t
N:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[139]))
	ap = cY + ao*12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if cZ&8 == cX {
		bI = ao
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bI = c0
aD:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	c2 = base.I32_rem_u_s(d-bI<<13, c1)
	if c2 == 0 {
		goto t
	}
	goto b
	goto b
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bW, b, bX, bY, x, P, au, i, y, Q, av, aw, ax, ay, n, R int32
	var az, S, aA, aB, aC, aD, z, T, o, aE, aF, aG, U, V, aH, aI int32
	var aJ, aK, aL, W, aM, A, aN, bZ, aO, X, B, b0, aP, Y, aQ, aR int32
	var p, aS, aT, g, d, c, e, C, b1, Z, q, aU, aV, aW, aX, D int32
	var aY, b2, b3, aZ, a0, r, aa, b4, a1, b5, a2, a3, b6, a4, E, b7 int32
	var ab, ac, F, a5, a6, b8, G, ad, H, b9, a7, s, a8, a9, ca, ba int32
	var bb, cb, bc, ae, cc, cd, bd, af, be, bf, t, bg, ce, cf, ag, ah int32
	var ai, cg, bh, ch, j, ci, bi, cj, ck, cl, I, aj, cm, cn, bj, bk int32
	var bl, bm, bn, J, co, ak, al, cp, bo, bp, cq, K, bq, cr, br, bs int32
	var cs, bt, bu, am, bv, ct, an, cu, cv, cw, L, cx, cy, cz, cA, cB int32
	var cC, cD, N, u, bw, cE, cF, cG, cH, cI, bx, cJ, cK, cL, cM, cN int32
	var v, k, by, bz, cO, bA, bB, bC, cP, bD, bE, cQ, bF, bG, cR, cS int32
	var cT, bH, cU, cV, ao, cW, cX, cY, ap, cZ, c0, bI, c1, c2, c3, c4 int32
	var c5 int32
	var c6, c7, c8, c9, h, bJ, bK, da, db, dc, dd, bL, bM, de, df, bN int64
	var dg, dh, di, bO, dj, dk, bP, dl, dm, aq, dn, do, dp, dq, dr, ds int64
	var dt, du, ar, dv, dw, bQ int64
	var f, as, dx, w, l, bR, bS, bT, bU, at, dy, O, bV float64
	_ = cK
	bW = m.G0
	b = bW - 272
	m.G0 = b
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto u
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	Fn653(m, b+256, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c9
u:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(h)
	if x == 5 {
		g = 0
		goto i
	}
	P = base.I32_trunc_sat_f64_u(f)
	au = 2147483647
	if uint32(P) < uint32(au) {
		goto v
	}
	i = au
w:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(y+P)))
	if x != 67 {
		goto x
	}
	av = 1
	aw = Q << (uint(av) % 32)
	if av <= aw {
		goto y
	}
	p = 374761393
f:
	aS = (int32(uint32(p)>>15) ^ p) * -2048144777
	aT = (int32(uint32(aS)>>13) ^ aS) * -1028477379
	g = int32(uint32(aT)>>16) ^ aT
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(as)
	if d == 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + d
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if C != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = b1 * 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = Z + q
	if x != 5 {
		goto A
	}
	if Z < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(f)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto B
	}
	aX = aW
C:
	D = q
D:
	aY = c + D
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if b2 != aX {
		goto E
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if b3&255 == 5 {
		j = D
		goto d
	}
E:
	aZ = D + 20
	if aZ < aU {
		D = aZ
		goto D
	}
a:
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	bv = base.I32_wrap_i64(bO)
	if bv == 7 {
		goto j
	}
	if bv != 33 {
		goto F
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	Fn782(m, b+256, b+64)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(bP+-1) {
		goto G
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bS = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bR, bS) | base.F64_lt(bR, bS) ^ 1)
g:
	if base.F64_ne(O, float64(0)) != 0 {
		goto H
	}
I:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = Fn710(m, b+16, b, g, 14)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	v = cB
	k = cC
k:
	by = v + d
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if cO != 0 {
		goto J
	}
	bA = v + bz + k*20
	*(*uint8)(unsafe.Add(a, uint32(bA)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(bA)+8)) = bV
K:
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	cP = 0
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bD == cP {
		goto b
	}
	bE = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bD) {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	bF = int32(uint32(d) >> 5)
	bG = cQ + bF&134217472 + bF&224
	dv = *(*int64)(unsafe.Add(a, uint32(bG)))
	dw = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	if dv&(int64(1)<<(uint(base.I64_extend_i32_u(bE))%64))&(dw^-1) == 0 {
		goto M
	}
L:
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(d)>>9)))) = uint8(cS)
M:
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bE))))
	if bH == 7 {
		goto b
	}
	if bH == 246 {
		goto b
	}
	cU = 7
	cV = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = int32(uint32(d) >> 13)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+ao))))
	switch cW + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
b:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 272
	return
c:
	return
v:
	i = P
	goto w
x:
	W = Q + i
	if Q < 4 {
		X = 374761393
		B = i
		goto P
	}
	aM = 374761393
	A = i
Q:
	aN = A + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	aO = base.I32_rotl(bZ*-1028477379+aM, int32(17)) * 668265263
	if A+8 <= W {
		aM = aO
		A = aN
		goto Q
	}
	X = aO
	B = aN
P:
	if W == B {
		Y = X
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	aP = -1
	Y = base.I32_rotl(b0&int32(int64(aP<<(uint((W-B)<<3)%32))^int64(aP))*-1028477379+X, int32(17)) * 668265263
R:
	aQ = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	g = int32(uint32(aR)>>16) ^ aR
	goto i
y:
	ax = aw + i
	ay = 0
	n = i + 2
	R = ay
	az = ay
	S = 374761393
S:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y+n+2))))
	aB = int32(int64(aA&255<<(uint(R)%32)) | int64(az))
	aC = R + 8
	if aC != 32 {
		z = aC
		T = aB
		o = S
		goto T
	}
	aD = 0
	z = aD
	T = aD
	o = base.I32_rotl(aB*-1028477379+S, int32(17)) * 668265263
T:
	aE = int32(uint32(aA) >> 8)
	if aE == 0 {
		U = z
		V = T
		goto U
	}
	aF = int32(int64(aE<<(uint(z)%32)) | int64(T))
	aG = z + 8
	if aG == 32 {
		goto V
	}
	U = aG
	V = aF
U:
	if ax <= n {
		goto W
	}
	aJ = U
	aK = V
	aL = o
X:
	n = n + 2
	R = aJ
	az = aK
	S = aL
	goto S
W:
	if U == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(V*-1028477379+o, int32(17)) * 668265263
	goto f
V:
	aH = base.I32_rotl(aF*-1028477379+o, int32(17)) * 668265263
	aI = 0
	if n < ax {
		aJ = aI
		aK = aI
		aL = aH
		goto X
	}
	p = aH
	goto f
l:
	Fn1983(m, 42, 41680)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1983(m, 42, 41624)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = N + -1
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bw != 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+cE+u*20+16))))
	if cF&2 != 0 {
		goto m
	}
	goto l
Z:
	N = aj + 1
	goto e
n:
	if am != 0 {
		N = am
		goto e
	}
	goto a
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	bt = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	bu = bt
ad:
	am = bu
	goto n
z:
	if x != 5 {
		goto ae
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bi == 0 {
		goto a
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[105]))
	cl = *(*int32)(unsafe.Add(a, uint32(c+ck+C*24)+8))
	I = cl + c + 17
	aj = cj
af:
	cm = *(*int32)(unsafe.Add(a, uint32(I+-5)))
	if cm != base.I32_trunc_sat_f64_u(f) {
		goto ag
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cn&255 == 5 {
		goto Z
	}
ag:
	bj = aj + 1
	if bi != bj {
		I = I + 12
		aj = bj
		goto af
	}
	goto a
d:
	if j == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-ci), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	am = base.I32_trunc_sat_f64_s(l)
	goto n
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&8 != 0 {
		goto ah
	}
	if Z < 1 {
		goto a
	}
	r = q
ai:
	aa = c + r
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b4 != g {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if a1 == base.I32_trunc_sat_f64_u(f) {
		j = r
		goto d
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aa+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	b5 = Fn2075(m, b+112, b+96)
	a = m.M
	if b5 != 0 {
		j = r
		goto d
	}
aj:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto ai
	}
	goto a
B:
	aX = aV
	goto C
ah:
	if a0&32 == 0 {
		goto ak
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	a3 = b + 256
	b6 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+160)))
	E = a4 + base.I32_trunc_sat_f64_u(dx)
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = a4 + b7
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+19)))
	F = ac & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = int32(1) << (uint(ac) % 32)
	if a6 < 16 {
		G = b6
		goto p
	}
	if 15 < uint32(F) {
		goto al
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(F) % 32))
am:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	G = base.I32_trunc_sat_f64_s(w)
p:
	ad = int32(int64(ab) + int64(int32(20)<<(uint(ac)%32)))
	if G == 0 {
		goto an
	}
	base.MemoryFill(m, ad, int32(0), G)
an:
	if a5 < 1 {
		goto ao
	}
	H = 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+H*20)))
	a7 = b9
aq:
	s = a7 & int32(int64(int32(2)<<(uint(F)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ar
	}
	a8 = 2
	a9 = ad + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ca != 0 {
		goto r
	}
	ba = H + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	ae = ba
as:
	if ae != a5 {
		H = ae
		goto ap
	}
ao:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bL
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = bL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	cd = cc & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(cd)
ak:
	bd = c + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(af)%32)))
	bf = g
at:
	t = bf & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if int32(1)<<(uint(af)%32) < 32769 {
		goto au
	}
	bg = 2
	ce = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ag = ce
av:
	if ag == 0 {
		goto a
	}
	ah = q + -20 + ag*20
	ai = c + ah
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cg != g {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bh == base.I32_trunc_sat_f64_u(f) {
		j = ah
		goto d
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	de = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	ch = Fn2075(m, b+144, b+128)
	a = m.M
	if ch != 0 {
		j = ah
		goto d
	}
aw:
	bf = t + 1
	goto at
q:
	b8 = Fn1972(m, w)
	a = m.M
	G = b8
	goto p
al:
	w = base.F64_convert_i32_s(int32(10) << (uint(F) % 32))
	goto am
ax:
	bc = H + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	ae = bc
	goto as
r:
	a7 = s + 1
	goto aq
ar:
	bb = ad + s>>3*20 + s<<1&14
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if cb == 0 {
		goto ax
	}
	goto r
au:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ag = cf
	goto av
ae:
	if C == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[105]))
	bl = C * 24
	bm = bk + bl
	bn = c + bm
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(J) {
		goto ay
	}
	if J == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ak = c + co + 8
	al = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cp == g {
		goto aA
	}
	bo = al + 1
	if J != bo {
		ak = ak + 12
		al = bo
		goto az
	}
	goto a
s:
	cr = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cr + K*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(f) {
		N = K
		goto e
	}
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	dg = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	cs = Fn2075(m, b+192, b+176)
	a = m.M
	if cs == 0 {
		goto a
	}
	N = K
	goto e
aA:
	K = al + 1
	bq = bk
	goto s
ay:
	bp = Fn1179(m, bm, J, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[105]))
	K = bp
	bq = cq
	goto s
aa:
	bt = -2147483648
	goto ab
ac:
	bu = 0
	goto ad
j:
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+240))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+base.I32_trunc_sat_f64_u(dy))+4)))
	O = base.F64_convert_i32_u(cA & 1)
	goto g
F:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do
	Fn653(m, b+240, b+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cy != 7 {
		goto I
	}
	goto j
G:
	if base.B2i32(bP == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	an = b + 48
	aq = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aq != 1 {
		goto aB
	}
	bT = *(*float64)(unsafe.Add(a, uint32(an)))
	bU = float64(0)
	L = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
h:
	O = base.F64_convert_i32_u(base.B2i32(L == 0))
	goto g
aB:
	at = *(*float64)(unsafe.Add(a, uint32(an)))
	if aq&-129 == 67 {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[0]))
		cw = *(*int32)(unsafe.Add(a, uint32(cv+base.I32_trunc_sat_f64_u(at))))
		L = base.B2i32(cw != cu)
		goto h
	}
	if aq == 4 {
		L = base.F64_ne(at, float64(0))
		goto h
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto h
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cJ&16 == 0 {
		goto aC
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = cL + 1
aC:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = 14
	*(*uint8)(unsafe.Add(a, uint32(c+cM+u*20)+16)) = uint8(cN)
	v = c
	k = u
	goto k
Y:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[105]))
	cI = *(*int32)(unsafe.Add(a, uint32(c+cH+bw*24)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI+u*12+16))))
	if bx&2 == cG {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = as
	if bx == 14 {
		v = c
		k = u
		goto k
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	Fn712(m, b+256, b+80)
	a = m.M
	goto m
J:
	bB = v + bz
	bC = k << 3
	*(*float64)(unsafe.Add(a, uint32(bB+bC+k&-8+8))) = bV
	*(*uint8)(unsafe.Add(a, uint32(bB+k+bC&-64))) = uint8(ar)
	goto K
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>4)))) = uint8(cU)
	goto b
O:
	if d&8191 != 0 {
		goto b
	}
	goto t
N:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[139]))
	ap = cY + ao*12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if cZ&8 == cX {
		bI = ao
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bI = c0
aD:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	c2 = base.I32_rem_u_s(d-bI<<13, c1)
	if c2 == 0 {
		goto t
	}
	goto b
	goto b
}
func Fn1285(m *base.Module) {
	a := m.M
	var e, F, f, l, G, w, H, I, J, d, x, n, o, g, h, p int32
	var y, i, z, K, q, L, A, r, N, O, s, B, j, P, t, C int32
	var Q, b, R, D int64
	var E, S, c, k, u, v float64
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	F = m.G0
	f = F - 16
	m.G0 = f
	l = 1
	if e < l {
		t = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(e) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(G+w&67108608+w&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		t = l
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[140]))
	J = *(*int32)(unsafe.Add(a, _consts[141]))
	if J != 0 {
		goto d
	}
	d = H
e:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	n = x + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= uint32(d) {
		j = d
		goto f
	}
	g = e + d<<4 + x + 16
	h = d
	p = d
g:
	b = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	if 18444492273895866367 < uint64(b) {
		goto h
	}
	E = base.F64_reinterpret_i64(b)
	i = 1
	k = E
	u = E
b:
	z = base.I32_trunc_sat_f64_s(u)
	if z < 1 {
		q = i
		v = k
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(z) < uint32(K) {
		goto i
	}
	q = i
	v = k
c:
	L = Fn2021(m, v, q)
	a = m.M
	if L == 0 {
		s = h
		goto j
	}
i:
	if p == h {
		goto k
	}
	A = 4
	r = n + 8 + h<<(uint(A)%32)
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(r))) = b
	O = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
k:
	s = h + 1
j:
	B = p + 1
	if o != B {
		g = g + 16
		h = s
		p = B
		goto g
	}
	j = s
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	P = *(*int32)(unsafe.Add(a, _consts[141]))
	if P != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = j
l:
	t = base.B2i32(j != o)
a:
	m.G0 = f + 16
	if t == 0 {
		goto m
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = C
	*(*int32)(unsafe.Add(a, _consts[103])) = C
m:
	return
d:
	d = I
	goto e
h:
	if b&4398046511104 == 0 {
		goto n
	}
	Fn1964(m, f, b)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	c = S
	D = R
o:
	y = base.I32_wrap_i64(D)
	if y == 4 {
		goto p
	}
	i = y
	k = c
	u = c
	goto b
n:
	c = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	D = int64(uint64(b)>>43) & 255
	goto o
p:
	if base.F64_lt(c, float64(2.251799813685248e+15)) != 0 {
		q = 4
		v = c
		goto c
	}
	i = 4
	k = c
	u = base.F64_add(c, float64(-2.251799813685248e+15))
	goto b
}

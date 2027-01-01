package p26

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p25"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) {
	a := m.M
	var aQ, b, aR, aS, h, J, K, v, l, aT, aU, aV, aW, d, aX, n int32
	var L, N, aY, O, aZ, P, Q, a0, o, a1, R, a2, S, T, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, U int32
	var V, bk, W, bl, X, bm, Y, Z, bn, aa, ab, w, p, bo, bp, bq int32
	var br, q, bs, bt, r, ac, ad, ae, i, bu, bv, af, bw, bx, f, by int32
	var j, x, ag, y, bz, bA, bB, z, A, B, bC, bD, ah, ai, bE, aj int32
	var bF, ak, al, C, s, bG, bH, bI, bJ, t, bK, bL, u, am, an, ao int32
	var c, bM, bN, ap, bO, bP, g, bQ, k, D, aq, E, bR, bS, bT, F int32
	var G, H, bU, bV, ar, as, bW, bX, at, bY, au, av, bZ, b0, b1, b2 int32
	var b3, b4, b5 int32
	var e, aw, ax, b6, b7, b8, b9, ay, ca, cb, cc, cd, ce, az, cf, cg int64
	var ch, ci, aA, cj, ck, cl, cm, cn, co, cp, aB, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, aC, cB, cC, cD, cE, aD, cF, cG, aE, cH int64
	var cI, cJ, cK, cL, cM, aF, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, aG, aH, cY, aI, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, aJ, aK, de, aL, df, dg, dh, di, I, dj, dk, dl int64
	var dm, dn, do int64
	var dp, dq, dr, aM, ds, dt, aN, du, dv, aO, aP, dw, dx, dy, dz, dA float64
	var dB, dC, dD, dE, dF, dG, dH, dI float64
	aQ = m.G0
	b = aQ - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aR-(b+480)) < 131073 {
		goto d
	}
	Fn474(m, b+480)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	v = J * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(aT) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = l + K
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = 37
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(aV)
	d = l
g:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aX+d))) = l1
	n = d + 32
	L = 0
h:
	N = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aY + n
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = aw
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aZ + n
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = aw
	Q = L + 2
	if 2 != Q {
		n = n + 32
		L = Q
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0+d)+4)) = 2
	o = h + d
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = dp
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto b
	}
	a1 = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R == a1 {
		goto b
	}
	if uint32(d) < uint32(R) {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	S = int32(uint32(d) >> 5)
	T = a2 + S&134217472 + S&224
	b6 = *(*int64)(unsafe.Add(a, uint32(T)))
	b7 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b7^-1) == 0 {
		goto b
	}
i:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(d)>>9)))) = uint8(a4)
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn2110(m, b+2528, b+336, 88832, 1143576)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = dq
	if base.I32_wrap_i64(ay) != 1 {
		goto j
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	dr = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_add(dr, float64(1))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	if base.I32_wrap_i64(az) == 0 {
		goto l
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	Fn727(m, b+432, b+304, 88832, b+288, 1143648, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l6)))
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if aA != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto e
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	Fn2110(m, b+464, b+208, 88016, 1143720)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if a9 != 1 {
		goto m
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cm
n:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(ds, float64(1))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	if base.I32_wrap_i64(aB) == 0 {
		goto o
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	Fn727(m, b+416, b+176, 88016, b+160, 1143792, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
p:
	aN = *(*float64)(unsafe.Add(a, uint32(l15)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l15)+8)))
	if aD != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto r
	}
q:
	cF = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn2110(m, b+2528, b+144, 88688, 1144008)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	if base.I32_wrap_i64(aE) != 1 {
		goto s
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cJ
t:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	du = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(du, float64(1))
	cM = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	aF = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	if base.I32_wrap_i64(aF) == 0 {
		goto u
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	Fn727(m, b+2528, b+112, 88688, b+96, 1144080, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
r:
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = Fn1981(m, bj, 6)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + bk
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = U + 268
	bl = 0
	X = Fn1981(m, bl, 6)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = X + bm
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = U + 269
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 6
	aO = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aO
	Z = b + 2528
	bn = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	w = aa * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(bo) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = p + ab
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(p)>>4)))) = uint8(bq)
	q = p
w:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(q)
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bt + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bn)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ac = q + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto x
	}
	ae = ad
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ae
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	aP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = h + base.I32_trunc_sat_f64_u(aP)
	bu = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bu)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aO
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(V)
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bv)
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if af != 0 {
		goto z
	}
	bw = 0
	bx = m.G0
	f = bx - 32
	m.G0 = f
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[12])))
	x = Fn2071(m, j, j)
	a = m.M
	ag = j << 3
	if ag == bw {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bz, y+105184, ag)
A:
	if j < 1 {
		goto B
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 105184
	A = bA
	B = bB
C:
	aG = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aG&-8796093022208 != -1618481116086272 {
		ah = B
		goto D
	}
	bC = Fn2080(m, base.I32_wrap_i64(aG))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bC)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aH
	cY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	Fn2077(m, x, A, f)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bD
D:
	ai = A + 1
	if j != ai {
		z = z + 8
		A = ai
		B = ah
		goto C
	}
B:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(x)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	Fn1003(m, b+2528, b+80, 1061352, b+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
E:
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*float64)(unsafe.Add(a, uint32(l16)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(l14)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	dz = *(*float64)(unsafe.Add(a, uint32(l13)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dA = *(*float64)(unsafe.Add(a, uint32(l12)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	dB = *(*float64)(unsafe.Add(a, uint32(l11)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(l10)))
	da = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(l9)))
	db = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	dE = *(*float64)(unsafe.Add(a, uint32(l8)))
	dF = *(*float64)(unsafe.Add(a, uint32(l7)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aj = b + 400
	bF = 16
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[2]))))
	C = ak * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bG) <= uint32(s) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = s + al
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(s)>>4)))) = uint8(bI)
	t = s
G:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(t)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bL + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	am = t + 16
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto H
	}
	ao = an
I:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	dG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = h + base.I32_trunc_sat_f64_u(dG)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = dv
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cV)
	dH = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dH
	dd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aP
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dd)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dc)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = dF
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dE
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(db)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = dD
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(da)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = dC
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dB
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = dA
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(c7)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = dz
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(c6)
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = dy
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(c3)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(c2)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = dx
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dw
	bN = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bN)
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if ap != 0 {
		goto J
	}
	bO = 0
	bP = m.G0
	g = bP - 32
	m.G0 = g
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[15])))
	D = Fn2071(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bO {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bR, E+105216, aq)
K:
	if k < 1 {
		goto L
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	F = 105216
	G = bS
	H = bT
M:
	aJ = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aJ&-8796093022208 != -1618481116086272 {
		ar = H
		goto N
	}
	bU = Fn2080(m, base.I32_wrap_i64(aJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bU)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aK
	de = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = de
	Fn2077(m, D, G, g)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bV
N:
	as = G + 1
	if k != as {
		F = F + 8
		G = as
		H = ar
		goto M
	}
L:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(D)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	df = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	Fn1003(m, b+2528, b+48, 1061424, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
O:
	di = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(I)
	dI = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = dI
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	bX = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if at == bX {
		goto c
	}
	if uint32(d) < uint32(at) {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(uint32(d) >> 5)
	av = bY + au&134217472 + au&224
	dj = *(*int64)(unsafe.Add(a, uint32(av)))
	dk = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if dj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dk^-1) == 0 {
		goto c
	}
P:
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>9)))) = uint8(b0)
c:
	dl = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn1320(m, b+2528, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		m.G0 = b + 2544
		return
	}
a:
	return
f:
	aW = Fn2003(m, K, 37)
	a = m.M
	d = aW
	goto g
j:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn749(m, b+384, b+320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto k
u:
	Fn2001(m, 42, 72808)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2001(m, 42, 72808)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2001(m, 42, 72808)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2001(m, 42, 72808)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	Fn2110(m, b+464, b+272, 88688, 1143864)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bd != 1 {
		goto R
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cx
S:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(dt, float64(1))
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cA
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	if base.I32_wrap_i64(aC) == 0 {
		goto Q
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	Fn727(m, b+416, b+240, 88688, b+224, 1143936, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto p
m:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	Fn749(m, b+2528, b+192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto n
R:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	Fn749(m, b+2528, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto S
s:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	Fn749(m, b+2528, b+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto t
v:
	br = Fn2003(m, ab, 7)
	a = m.M
	q = br
	goto w
x:
	ae = ac
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(af)
	goto E
F:
	bJ = Fn2003(m, al, 7)
	a = m.M
	t = bJ
	goto G
H:
	ao = am
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ap)
	goto O
}
func Fn54(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, al, am, an, ao, ap, aq, ar, as, o, at, au, av, aw, ax int32
	var ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, q, aO, aP, aQ, aR, aS, aT, r, aU, aV, aW, s, t, u, k int32
	var g, aX, aY, aZ, f, h, v, a0, w, a1, l, x, y, a2, a3, z int32
	var a4, a5, a6, a7, a8, a9 int32
	var c, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, A, B, C int64
	var D, E, F, bm, bn, G, H, I, J, K, L, bo, bp, bq, N, O int64
	var P, Q, br, bs, bt, bu, bv, bw, bx, by, bz, bA, R, S, bB, bC int64
	var bD, bE, bF, bG, bH, T, bI, bJ, bK, bL, bM, bN, e, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, U, bW, bX, bY, V, W, X, Y, Z, i, aa int64
	var ab, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ac int64
	var cc, cd, ad, ce, ae, cf, af, cg, ch, ci, ag, cj, ah, j, ai, ck float64
	var n, aj, d float64
	ak = m.G0
	b = ak - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(al-(b+800)) < 131073 {
		goto e
	}
	Fn474(m, b+800)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	c = 0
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
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	Fn2110(m, b+784, b+560, 88664, 1105416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if ao != 72 {
		goto h
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(cc))))
	o = ap
	ad = base.F64_convert_i32_u(ar)
i:
	if o != 0 {
		goto b
	}
	if base.F64_ne(ad, float64(0)) != 0 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bg
	Fn2110(m, b+768, b+528, 74728, 1105488)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if au != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(ce))))
	ae = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ae
	p = av
	af = ae
k:
	if p != 0 {
		goto b
	}
	if base.F64_ne(af, float64(1)) != 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	Fn2110(m, b+688, b+496, 74728, 1105560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	Fn1301(m, b+688, b+480, b+464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	Fn2110(m, b+688, b+448, 88528, 1105632)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aC != 7 {
		goto b
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cg) != 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	Fn2110(m, b+688, b+432, 74728, 1105704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	Fn1301(m, b+688, b+416, b+400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	Fn2110(m, b+688, b+384, 88568, 1105776)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bo != 1 {
		goto b
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(ch, float64(-1)) != 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	Fn2110(m, b+688, b+368, 74728, 1105848)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn1301(m, b+736, b+352, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	Fn2110(m, b+688, b+320, 88568, 1105920)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aJ == 0 {
		goto l
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	Fn727(m, b+688, b+304, 88568, b+288, 1105992, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aL == 0 {
		goto m
	}
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn727(m, b+688, b+272, 88544, b+256, 1106064, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	Fn2110(m, b+688, b+240, 73776, 1106136)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	T = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	ci = *(*float64)(unsafe.Add(a, uint32(b)+768))
	q = base.B2i32(T != 1) | base.F64_ne(ci, float64(1))
	ag = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ag
	if q != 1 {
		j = ag
		goto n
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	Fn2110(m, b+688, b+224, 73776, 1106208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ah = base.F64_convert_i32_u(base.B2i32(bK != 1) | base.F64_ne(cj, float64(3)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ah
	j = ah
n:
	ai = float64(0)
	if base.F64_gt(j, ai)|base.F64_lt(j, ai) != 1 {
		n = j
		goto o
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn2110(m, b+688, b+208, 73776, 1106280)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = base.F64_convert_i32_u(base.B2i32(bN != 1) | base.F64_ne(ck, float64(4)))
o:
	aj = float64(0)
	if base.F64_gt(n, aj)|base.F64_lt(n, aj) != 0 {
		goto c
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = Fn1981(m, aQ, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aS + aT
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 308
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	Fn54(m, b+688, b+192, l2, b+176, b+160, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 0 {
		goto p
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
q:
	m.G0 = b + 2848
	return
a:
	return
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	Fn1308(m, b+688, b+544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+688))
	o = base.B2i32(be != 1)
	ad = cd
	goto i
m:
	Fn2001(m, 42, 72808)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2001(m, 42, 72808)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn2110(m, b+688, b+112, 89400, 1106352)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	if base.I32_wrap_i64(U) != 72 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[2]))))
	k = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(aX) <= uint32(g) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = g + u
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(g)>>4)))) = uint8(t)
	f = g
t:
	h = aW + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	v = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(v)))
	V = *(*int64)(unsafe.Add(a, uint32(v)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto d
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto v
	}
	Y = X
w:
	i = Y
f:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = a3 + f
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if i == 0 {
		goto x
	}
	aa = i
y:
	*(*int64)(unsafe.Add(a, uint32(z+a2)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	Fn669(m, b+688, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
j:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	Fn1308(m, b+752, b+512)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = base.B2i32(bj != 1)
	af = cf
	goto k
r:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	Fn2110(m, b+704, b+96, 108584, 1254672)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	Fn1300(m, b+688, b+80, b+64, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
s:
	aZ = Fn2003(m, u, t)
	a = m.M
	f = aZ
	goto t
d:
	i = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
A:
	i = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
v:
	Y = 9221120237041090560
	goto w
g:
	a0 = 0
	w = Fn1981(m, a0, 4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + a1
	Z = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(Z) < 4294967296 {
		goto B
	}
	x = 2
C:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	y = w
	goto A
B:
	x = 1
	goto C
x:
	aa = -2243003720663040
	goto y
p:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto q
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bf, b, bg, bh, x, bi, bj, bk, o, bl, bm, bn, bo, bp, ai, aj int32
	var ak, y, bq, z, A, br, bs, bt, bu, bv, bw, i, al, am, an, B int32
	var bx, C, D, by, bz, h, ao, p, bA, ap, bB, bC, E, bD, bE, F int32
	var aq, ar, as, G, bF, H, I, bG, bH, bI, bJ, bK, bL, j, J, at int32
	var bM, bN, bO, bP, au, bQ, av, aw, K, q, bR, bS, bT, bU, r, bV int32
	var bW, s, ax, ay, az, e, bX, aA, bY, bZ, f, b0, k, L, aB, N int32
	var b1, b2, b3, O, P, Q, b4, b5, aC, aD, b6, b7, aE, aF, aG, R int32
	var b8, S, T, b9, ca, cb, cc, cd, ce, l, U, aH, cf, cg, ch, ci int32
	var aI, cj, aJ, aK, V, t, ck, cl, cm, cn, u, co, cp, v, aL, aM int32
	var aN, d, cq, aO, cr, cs, g, ct, n, W, aP, X, cu, cv, cw, Y int32
	var Z, aa, cx, cy, aQ, aR, cz, cA, cB int32
	var c, cC, aS, cD, cE, ab, cF, cG, cH, cI, cJ, cK, cL, cM, ac, cN int64
	var cO, aT, cP, cQ, aU, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, aV, c5, c6, c7, aW, aX, c8, c9, da, db, dc, dd, de int64
	var df, dg, aY, aZ, a0, dh, a1, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, a2, a3, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, ad, a4, a5, dG, a6, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, a7 int64
	var a8, a9, ba, bb, ae, dU, bc, dV, dW, bd, w, dX, af, dY, ag, dZ float64
	var d0, d1, be, d2, d3, d4, d5, ah, d6 float64
	bf = m.G0
	b = bf - 4832
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bg-(b+720)) < 131073 {
		goto h
	}
	Fn474(m, b+720)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cC&4294967167 != 67 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aS+-1) {
		goto l
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto i
	}
b:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto m
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
n:
	m.G0 = b + 4832
	return
a:
	return
i:
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cG
	Fn2110(m, b+2784, b+496, 76824, 1081584)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cH&4294967167 != 67 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cJ
	Fn2110(m, b+2784, b+480, 76824, 1081656)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dU
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	Fn2110(m, b+2784, b+464, 76752, 1081728)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = bc
	if 33030144 <= uint32(b+2784) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(bo-(b+2784)) < 131073 {
		goto j
	}
	Fn474(m, b+2784)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	ai = b + 448
	aj = 76832
	ak = 4
	aT = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aT&-129 == 67 {
		goto o
	}
	i = 0
c:
	if i == 0 {
		goto p
	}
	p = 195
	w = float64(0)
k:
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	Fn2110(m, b+2784, b+416, 76840, 1081800)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = 0
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if cX&4294967167 != 67 {
		af = float64(0)
		E = ap
		goto q
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cZ
	Fn2110(m, b+688, b+400, 76840, 1081872)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	af = dX
	E = bC
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c1
	Fn2110(m, b+2784, b+384, 76856, 1081944)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if c2&4294967167 != 67 {
		ag = float64(0)
		F = ap
		goto r
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	Fn2110(m, b+2784, b+368, 76856, 1082016)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	dY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ag = dY
	F = base.I32_wrap_i64(aV)
r:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	aq = b + 352
	ar = 76880
	as = 5
	aW = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if aW&-129 == 67 {
		goto s
	}
	j = 0
d:
	if j == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	at = J + l1
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(at)+112)))
	d0 = *(*float64)(unsafe.Add(a, uint32(at)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	Fn2110(m, b+672, b+336, 76336, 1082088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	Fn2110(m, b+640, b+320, 73104, 1082160)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	Fn2110(m, b+608, b+304, 76896, 1082232)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if dd&4294967167 == 67 {
		goto u
	}
	aY = 0
	be = float64(0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	au = b + 576
	bQ = 3
	av = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	K = av * 12
	q = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(bR) <= uint32(q) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = q + aw
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(q)>>4)))) = uint8(bT)
	r = q
x:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(r)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bW + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ax = r + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto y
	}
	az = ay
z:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = az
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = J + base.I32_trunc_sat_f64_u(d2)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ag
	bX = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bX)
	aA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	if aA != 0 {
		goto A
	}
	bY = 0
	bZ = m.G0
	f = bZ - 32
	m.G0 = f
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[19])))
	L = Fn2071(m, k, k)
	a = m.M
	aB = k << 3
	if aB == bY {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(N+L)+4))
	base.MemoryCopy(m, N+b1, N+76928, aB)
B:
	if k < 1 {
		goto C
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 76928
	P = b2
	Q = b3
D:
	aZ = *(*int64)(unsafe.Add(a, uint32(Q+O)))
	if aZ&-8796093022208 != -1618481116086272 {
		aC = Q
		goto E
	}
	b4 = Fn2080(m, base.I32_wrap_i64(aZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b4)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dh
	Fn2077(m, L, P, f)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = b5
E:
	aD = P + 1
	if k != aD {
		O = O + 8
		P = aD
		Q = aC
		goto D
	}
C:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(L)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	di = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dk
	Fn1003(m, b+2784, b+272, 1054368, b+256)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
F:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dp
	dt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	Fn1939(m, b+2784, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
l:
	if aS == 0 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	x = b + 512
	ab = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if ab != 1 {
		goto G
	}
	ba = *(*float64)(unsafe.Add(a, uint32(x)))
	bb = float64(0)
	o = base.F64_gt(ba, bb) | base.F64_lt(ba, bb)
g:
	if o == 0 {
		goto b
	}
	goto i
G:
	ae = *(*float64)(unsafe.Add(a, uint32(x)))
	if ab&-129 == 67 {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[0]))
		bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(ae))))
		o = base.B2i32(bk != bi)
		goto g
	}
	if ab == 4 {
		o = base.F64_ne(ae, float64(0))
		goto g
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto g
p:
	if ac&4294967167 == 67 {
		goto H
	}
	p = 0
	w = float64(0)
	goto k
o:
	dV = *(*float64)(unsafe.Add(a, uint32(ai)))
	y = base.I32_trunc_sat_f64_u(dV)
	if aj == y {
		i = 1
		goto c
	}
	bq = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if br != ak {
		goto I
	}
	if aT == 195 {
		goto J
	}
	bs = Fn2091(m, aj, y, ak)
	a = m.M
	i = bs
	goto c
I:
	i = bq
	goto c
J:
	bt = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	bv = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	i = base.B2i32(bt == bu) & base.B2i32(bv == bw)
	goto c
H:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cQ
	al = b + 432
	am = 76768
	an = 15
	aU = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if aU&-129 == 67 {
		goto K
	}
	h = 0
e:
	if h != 0 {
		goto L
	}
	ao = -61
M:
	if h != 0 {
		goto N
	}
	bd = float64(0)
O:
	p = ao
	w = bd
	goto k
K:
	dW = *(*float64)(unsafe.Add(a, uint32(al)))
	B = base.I32_trunc_sat_f64_u(dW)
	if am == B {
		h = 1
		goto e
	}
	bx = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + B
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if by != an {
		goto P
	}
	if aU == 195 {
		goto Q
	}
	bz = Fn2091(m, am, B, an)
	a = m.M
	h = bz
	goto e
P:
	h = bx
	goto e
Q:
	cR = *(*int64)(unsafe.Add(a, uint32(D+4)))
	cS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	cT = *(*int64)(unsafe.Add(a, uint32(D+11)))
	cU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	h = base.B2i32(cR == cS) & base.B2i32(cT == cU)
	goto e
L:
	ao = base.I32_wrap_i64(ac)
	goto M
N:
	bd = bc
	goto O
t:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	aE = b + 160
	aF = 76952
	aG = 6
	a2 = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if a2&-129 == 67 {
		goto R
	}
	l = 0
f:
	if l == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = U + l1
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+112)))
	d4 = *(*float64)(unsafe.Add(a, uint32(aH)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	dx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	Fn2110(m, b+656, b+144, 76336, 1082376)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	Fn2110(m, b+624, b+128, 76232, 1082448)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	Fn2110(m, b+2784, b+112, 76968, 1082520)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if dC&4294967167 == 67 {
		goto S
	}
	ad = 0
	ah = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ah
	aI = b + 560
	cj = 4
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	V = aJ * 12
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(ck) <= uint32(t) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = t + aK
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(t)>>4)))) = uint8(cm)
	u = t
V:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(u)
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cp + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cj)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aL = u + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto W
	}
	aN = aM
X:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aN
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = U + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ah
	cq = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cq)
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	if aO != 0 {
		goto Y
	}
	cr = 0
	cs = m.G0
	g = cs - 32
	m.G0 = g
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[25])))
	W = Fn2071(m, n, n)
	a = m.M
	aP = n << 3
	if aP == cr {
		goto Z
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*int32)(unsafe.Add(a, uint32(X+W)+4))
	base.MemoryCopy(m, X+cu, X+77000, aP)
Z:
	if n < 1 {
		goto aa
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = 77000
	Z = cv
	aa = cw
ab:
	a4 = *(*int64)(unsafe.Add(a, uint32(aa+Y)))
	if a4&-8796093022208 != -1618481116086272 {
		aQ = aa
		goto ac
	}
	cx = Fn2080(m, base.I32_wrap_i64(a4))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(cx)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a5
	dG = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dG
	Fn2077(m, W, Z, g)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = cy
ac:
	aR = Z + 1
	if n != aR {
		Y = Y + 8
		Z = aR
		aa = aQ
		goto ab
	}
aa:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(W)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	dH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	Fn1003(m, b+2784, b+80, 1054440, b+64)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ad:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn1307(m, b+2784, b+48, b+32, b+16, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
s:
	dZ = *(*float64)(unsafe.Add(a, uint32(aq)))
	G = base.I32_trunc_sat_f64_u(dZ)
	if ar == G {
		j = 1
		goto d
	}
	bF = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != as {
		goto ae
	}
	if aW == 195 {
		goto af
	}
	bH = Fn2091(m, ar, G, as)
	a = m.M
	j = bH
	goto d
ae:
	j = bF
	goto d
af:
	bI = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	bK = *(*int32)(unsafe.Add(a, uint32(I+5)))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	j = base.B2i32(bI == bJ) & base.B2i32(bK == bL)
	goto d
u:
	de = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	Fn2110(m, b+592, b+288, 76896, 1082304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aY = dg
	be = d1
	goto v
w:
	bU = Fn2003(m, aw, 7)
	a = m.M
	r = bU
	goto x
y:
	az = ax
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aA)
	goto F
R:
	d3 = *(*float64)(unsafe.Add(a, uint32(aE)))
	R = base.I32_trunc_sat_f64_u(d3)
	if aF == R {
		l = 1
		goto f
	}
	b8 = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = S + R
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b9 != aG {
		goto ag
	}
	if a2 == 195 {
		goto ah
	}
	ca = Fn2091(m, aF, R, aG)
	a = m.M
	l = ca
	goto f
ag:
	l = b8
	goto f
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	cd = *(*int32)(unsafe.Add(a, uint32(T+6)))
	ce = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	l = base.B2i32(cb == cc) & base.B2i32(cd == ce)
	goto f
S:
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	Fn2110(m, b+576, b+96, 76968, 1082592)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ad = dF
	ah = d5
	goto T
U:
	cn = Fn2003(m, aK, 7)
	a = m.M
	u = cn
	goto V
W:
	aN = aL
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aO)
	goto ad
m:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto n
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aW, b, aX, aY, q, h, aZ, a0, c, L, r, a1, a2, a3, N, O int32
	var P, Q, s, a4, t, u, a5, a6, a7, a8, a9, ba, j, bb, bc, bd int32
	var be, bf, R, S, T, v, bg, w, x, bh, bi, bj, bk, bl, bm, k int32
	var U, V, W, y, bn, z, A, bo, bp, i, X, B, bq, C, Y, br int32
	var bs, bt, bu, bv, Z, bw, bx, by, aa, bz, ab, bA, bB, ac, bC, bD int32
	var bE, ad, bF, ae, bG, bH, af, bI, bJ, bK, ag, bL, ah, bM, bN, ai int32
	var bO, bP, bQ, aj, ak, bR, al, am, D, n, bS, bT, bU, bV, o, bW int32
	var bX, p, an, ao, ap, d, bY, aq, bZ, b0, f, b1, l, E, ar, F int32
	var b2, b3, b4, G, H, I, b5, b6, as, at, b7, b8, b9 int32
	var e, ca, au, cb, cc, av, g, aw, ax, cd, ce, cf, cg, ch, ay, ci int64
	var cj, ck, cl, cm, cn, co, cp, J, cq, cr, az, cs, ct, aA, cu, cv int64
	var cw, cx, aB, cy, aC, aD, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, aE, aF, dh, aG, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, aH int64
	var dx, dy, dz, aI, dA, dB, aJ, dC, dD, aK, K, dE, dF, aL, aM, dG float64
	var aN, dH, aO, aP, dI, aQ, dJ, aR, aS, dK, aT, dL, aU, dM, aV, dN float64
	aW = m.G0
	b = aW - 4768
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aX-(b+656)) < 131073 {
		goto g
	}
	Fn474(m, b+656)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ca&4294967167 != 67 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	q = base.I32_wrap_i64(au)
	if q != 33 {
		goto k
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	h = b + 544
	aZ = 0
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(b+496)))
	r = L + base.I32_trunc_sat_f64_u(dx)
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a1 == aZ {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a2 != 0 {
		goto m
	}
l:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	cd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cd
	N = base.I32_wrap_i64(ax)
	if N == 33 {
		goto n
	}
	if N != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = c + 48
	cg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	O = b + 480
	P = 7664
	Q = 6
	ay = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ay&-129 == 67 {
		goto p
	}
	j = 0
d:
	aI = base.F64_convert_i32_s(j)
q:
	if base.F64_eq(aI, float64(0)) != 0 {
		goto b
	}
	if au&4294967295 != 7 {
		goto r
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto b
	}
r:
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn2110(m, b+2720, b+464, 76824, 1083816)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if ck&4294967167 != 67 {
		goto b
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	Fn2110(m, b+2720, b+448, 76824, 1083888)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dB
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn2110(m, b+2720, b+432, 76752, 1083960)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = aJ
	if 33030144 <= uint32(b+2720) {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(be-(b+2720)) < 131073 {
		goto i
	}
	Fn474(m, b+2720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
i:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	R = b + 416
	S = 76832
	T = 4
	az = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if az&-129 == 67 {
		goto s
	}
	k = 0
e:
	if k == 0 {
		goto t
	}
	B = 195
	K = float64(0)
j:
	bq = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = C + l1
	dE = *(*float64)(unsafe.Add(a, uint32(Y)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dE
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	cy = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	Fn2110(m, b+608, b+384, 76336, 1084032)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn2110(m, b+592, b+368, 76216, 1084104)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn2110(m, b+528, b+352, 76840, 1084176)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cF&4294967167 != 67 {
		Z = 0
		aL = float64(0)
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	Fn2110(m, b+528, b+336, 76840, 1084248)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Z = bv
	aL = dF
u:
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	Fn2110(m, b+528, b+320, 76968, 1084320)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aM = float64(0)
	cK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cK&4294967167 != 67 {
		aa = bq
		aN = aM
		goto v
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	Fn2110(m, b+528, b+304, 76968, 1084392)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aa = by
	aN = dG
v:
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	Fn2110(m, b+528, b+288, 73696, 1084464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = 0
	cP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cP&4294967167 != 67 {
		aO = aM
		ac = ab
		goto w
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	Fn2110(m, b+528, b+272, 73696, 1084536)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aO = dH
	ac = bB
w:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	Fn2110(m, b+528, b+256, 76856, 1084608)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aP = float64(0)
	cU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cU&4294967167 != 67 {
		ad = ab
		aQ = aP
		goto x
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn2110(m, b+528, b+240, 76856, 1084680)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = bE
	aQ = dI
x:
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	Fn2110(m, b+528, b+224, 77120, 1084752)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ae = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if cZ&4294967167 != 67 {
		aR = aP
		af = ae
		goto y
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	Fn2110(m, b+528, b+208, 77120, 1084824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aR = dJ
	af = bH
y:
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	Fn2110(m, b+528, b+192, 77144, 1084896)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aS = float64(0)
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if c4&4294967167 != 67 {
		ag = ae
		aT = aS
		goto z
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	Fn2110(m, b+528, b+176, 77144, 1084968)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ag = bK
	aT = dK
z:
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn2110(m, b+528, b+160, 77160, 1085040)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ah = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if c9&4294967167 != 67 {
		aU = aS
		ai = ah
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	Fn2110(m, b+528, b+144, 77160, 1085112)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aU = dL
	ai = bN
A:
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	Fn2110(m, b+528, b+128, 77176, 1085184)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if de&4294967167 != 67 {
		aj = ah
		aV = float64(0)
		goto B
	}
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	Fn2110(m, b+528, b+112, 77176, 1085256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aj = bQ
	aV = dM
B:
	ak = b + 560
	bR = 16
	al = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[2]))))
	D = al * 12
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(bS) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = n + am
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(n)>>4)))) = uint8(bU)
	o = n
D:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(o)
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bX + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bR)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	an = o + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto E
	}
	ap = ao
F:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	dN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = C + base.I32_trunc_sat_f64_u(dN)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aL
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aO
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = aT
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = aU
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = aV
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(aj)
	bY = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bY)
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	if aq != 0 {
		goto G
	}
	bZ = 0
	b0 = m.G0
	f = b0 - 32
	m.G0 = f
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	E = Fn2071(m, l, l)
	a = m.M
	ar = l << 3
	if ar == bZ {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+b2, F+77208, ar)
H:
	if l < 1 {
		goto I
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 77208
	H = b3
	I = b4
J:
	aE = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aE&-8796093022208 != -1618481116086272 {
		as = I
		goto K
	}
	b5 = Fn2080(m, base.I32_wrap_i64(aE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(b5)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aF
	dh = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dh
	Fn2077(m, E, H, f)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	as = b6
K:
	at = H + 1
	if l != at {
		G = G + 8
		H = at
		I = as
		goto J
	}
I:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(E)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	di = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	Fn1003(m, b+528, b+96, 1054584, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
L:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = du
	Fn1939(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto M
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
N:
	m.G0 = b + 4768
	return
a:
	return
k:
	aI = base.F64_convert_i32_u(base.B2i32(2 < uint32(q&-5)) & base.B2i32(q&-129 != 67))
	goto q
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(L+a3)))
	if g == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn1982(m, c+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
n:
	ce = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cf
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	dy = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dy))
	goto h
p:
	dz = *(*float64)(unsafe.Add(a, uint32(O)))
	s = base.I32_trunc_sat_f64_u(dz)
	if P == s {
		j = 1
		goto d
	}
	a4 = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + s
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a5 != Q {
		goto O
	}
	if ay == 195 {
		goto P
	}
	a6 = Fn2091(m, P, s, Q)
	a = m.M
	j = a6
	goto d
O:
	j = a4
	goto d
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	a9 = *(*int32)(unsafe.Add(a, uint32(u+6)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	j = base.B2i32(a7 == a8) & base.B2i32(a9 == ba)
	goto d
t:
	if J&4294967167 == 67 {
		goto Q
	}
	B = 0
	K = float64(0)
	goto j
s:
	dC = *(*float64)(unsafe.Add(a, uint32(R)))
	v = base.I32_trunc_sat_f64_u(dC)
	if S == v {
		k = 1
		goto e
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + v
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if bh != T {
		goto R
	}
	if az == 195 {
		goto S
	}
	bi = Fn2091(m, S, v, T)
	a = m.M
	k = bi
	goto e
R:
	k = bg
	goto e
S:
	bj = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	bl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	k = base.B2i32(bj == bk) & base.B2i32(bl == bm)
	goto e
Q:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	U = b + 400
	V = 76768
	W = 15
	aA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aA&-129 == 67 {
		goto T
	}
	i = 0
f:
	if i != 0 {
		goto U
	}
	X = -61
V:
	if i != 0 {
		goto W
	}
	aK = float64(0)
X:
	B = X
	K = aK
	goto j
T:
	dD = *(*float64)(unsafe.Add(a, uint32(U)))
	y = base.I32_trunc_sat_f64_u(dD)
	if V == y {
		i = 1
		goto f
	}
	bn = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + y
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if bo != W {
		goto Y
	}
	if aA == 195 {
		goto Z
	}
	bp = Fn2091(m, V, y, W)
	a = m.M
	i = bp
	goto f
Y:
	i = bn
	goto f
Z:
	cu = *(*int64)(unsafe.Add(a, uint32(A+4)))
	cv = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	cw = *(*int64)(unsafe.Add(a, uint32(A+11)))
	cx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	i = base.B2i32(cu == cv) & base.B2i32(cw == cx)
	goto f
U:
	X = base.I32_wrap_i64(J)
	goto V
W:
	aK = aJ
	goto X
C:
	bV = Fn2003(m, am, 7)
	a = m.M
	o = bV
	goto D
E:
	ap = an
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aq)
	goto L
M:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto N
}
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn474(m, b+640)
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
	Fn2110(m, b+624, b+376, 99976, 1158912)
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
	Fn2110(m, b+608, b+328, 100432, 1158984)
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
	Fn2001(m, 42, 72808)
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
	Fn2110(m, b+592, b+120, 99976, 1159200)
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
	Fn1300(m, b+560, b+104, b+88, b+72)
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
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bH + -1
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
		Fn1982(m, c+32, n)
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
	Fn1045(m, c+32, c)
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
	bj = Fn2091(m, ah, D, ai)
	a = m.M
	v = bj
	goto d
M:
	v = bh
	goto d
N:
	cl = *(*int64)(unsafe.Add(a, uint32(F+4)))
	cm = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	cn = *(*int64)(unsafe.Add(a, uint32(F+4)))
	co = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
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
	Fn749(m, b+496, b+312)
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
	Fn727(m, b+480, b+296, 100432, b+280, 1159056, 1)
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
	Fn2110(m, b+464, b+264, 89896, 1159128)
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
	aj = *(*int32)(unsafe.Add(a, _consts[34]))
	ak = aj + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = ak
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	if aj < bs {
		ao = ak
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = s
	bt = 0
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	H = *(*int32)(unsafe.Add(a, _consts[36]))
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
	*(*int32)(unsafe.Add(a, _consts[36])) = w
	am = w
Q:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	an = Fn470(m, bv, am*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = an
	if an != 0 {
		goto U
	}
	Fn1128(m)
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
	Fn611(m, l2, b+248, b+232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto P
p:
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bJ + -1
	c2 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	X = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	K = base.I32_wrap_i64(X)
	if K != 33 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2692)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2700)) = h
	c3 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	bK = 0
	c4 = *(*int64)(unsafe.Add(a, _consts[38]))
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
	Fn2110(m, b+592, b+184, 31320, 1159344)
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
	Fn1999(m, b+136)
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
	Fn2110(m, b+448, b+40, 85752, 1159272)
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
	Fn1324(m, b+432, b+24, b+8)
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
		Fn1982(m, d+32, o)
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
	Fn1045(m, d+32, d)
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
	bR = Fn2091(m, ax, N, ay)
	a = m.M
	x = bR
	goto g
am:
	x = bP
	goto g
an:
	bS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	bU = *(*int32)(unsafe.Add(a, uint32(P+6)))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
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
		Fn1982(m, e+32, p)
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
	Fn1045(m, e+32, e)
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
	b4 = Fn2091(m, aD, R, aE)
	a = m.M
	y = b4
	goto i
aq:
	y = b2
	goto i
ar:
	dj = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	dl = *(*int64)(unsafe.Add(a, uint32(T+4)))
	dm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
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
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, b, a1, a2, J, c, a3, a4, K, h, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, L, N, bl, bm, O, bn int32
	var P, Q, bo, bp, i, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, j, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, w, bZ, b0, b1, p, b2, e int32
	var R, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, q, k, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, S, T, x, r, cC, cD, cE, cF, n, U int32
	var cG, s, V, cH, W, cI, y, X, Y, cJ, cK, Z, aa, ab, cL, ac int32
	var cM, z, ad, ae, cN, af, cO, cP, A, cQ, cR, cS, ag, cT, ah, ai int32
	var cU, cV, cW, cX, cY, B, C, D, cZ int32
	var d, aj, c0, ak, c1, c2, c3, c4, c5, c6, c7, al, am, c8, c9, an int64
	var ao, da, db, E, dc, dd, ap, de, df, dg, dh, di, dj, o, dk, dl int64
	var F, aq, ar, dm, dn, as, do, dp, at, au, dq, dr, av, ds, aw, ax int64
	var ay, az, aA, t, aB, aC, dt, aD, aE, aF, aG, aH, u, aI, aJ, l int64
	var du, dv, dw, aK, dx, dy, aL, dz, dA, aM, aN, dB, dC, aO, dD, dE int64
	var dF, aP, aQ, aR, aS, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR int64
	var dS, dT, aT, G, aU, dU, aV, aW, v, aX, aY, aZ, H, dV, dW, I float64
	var dX, f, dY, g, dZ, d0, d1, d2, d3 float64
	a0 = m.G0
	b = a0 - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(a1-(b+848)) < 131073 {
		goto k
	}
	Fn474(m, b+848)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	c = J + l1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	Fn2110(m, b+2896, b+512, 99976, 1139472)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dT
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	Fn1300(m, b+2896, b+496, b+480, b+464)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(l4))) = c7
	aT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	G = base.F64_convert_i32_u(l1)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if K&127 != 67 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(aT)
	a5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a5 != h {
		goto w
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = a6
w:
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a7 != h {
		goto x
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = a8
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a9 != h {
		goto y
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = ba
y:
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	if bb != h {
		goto z
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bc
z:
	bd = *(*int32)(unsafe.Add(a, _consts[48]))
	if bd != h {
		goto A
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = be
A:
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	if bf != h {
		goto B
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bg
B:
	bh = *(*int32)(unsafe.Add(a, _consts[52]))
	if bh != h {
		goto C
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bi
C:
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	if bj != h {
		goto l
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bk
l:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4607182418800017408
D:
	dU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dU
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = base.I64_extend_i32_u(N)
	if N&127 != 67 {
		goto E
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	Fn2086(m, b+2896, b+416, b+400)
	a = m.M
F:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aV
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto c
	}
	bm = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if O == bm {
		goto c
	}
	if uint32(l1) < uint32(O) {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	P = int32(uint32(l1) >> 5)
	Q = bn + P&134217472 + P&224
	dc = *(*int64)(unsafe.Add(a, uint32(Q)))
	dd = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if dc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dd^-1) == 0 {
		goto c
	}
G:
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(l1)>>9)))) = uint8(bp)
c:
	if E&-129 != 67 {
		goto m
	}
	i = base.I32_trunc_sat_f64_u(aV)
	bq = *(*int32)(unsafe.Add(a, _consts[40]))
	if bq != i {
		goto H
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = br
H:
	bs = *(*int32)(unsafe.Add(a, _consts[42]))
	if bs != i {
		goto I
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = bt
I:
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	if bu != i {
		goto J
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = bv
J:
	bw = *(*int32)(unsafe.Add(a, _consts[46]))
	if bw != i {
		goto K
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bx
K:
	by = *(*int32)(unsafe.Add(a, _consts[48]))
	if by != i {
		goto L
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bz
L:
	bA = *(*int32)(unsafe.Add(a, _consts[50]))
	if bA != i {
		goto M
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bB
M:
	bC = *(*int32)(unsafe.Add(a, _consts[52]))
	if bC != i {
		goto N
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bD
N:
	bE = *(*int32)(unsafe.Add(a, _consts[54]))
	if bE != i {
		goto m
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bF
m:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = G
	aW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ap&127 != 67 {
		goto n
	}
	j = base.I32_trunc_sat_f64_u(aW)
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
	if bG != j {
		goto O
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = bH
O:
	bI = *(*int32)(unsafe.Add(a, _consts[42]))
	if bI != j {
		goto P
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = bJ
P:
	bK = *(*int32)(unsafe.Add(a, _consts[44]))
	if bK != j {
		goto Q
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = bL
Q:
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	if bM != j {
		goto R
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bN
R:
	bO = *(*int32)(unsafe.Add(a, _consts[48]))
	if bO != j {
		goto S
	}
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bP
S:
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	if bQ != j {
		goto T
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bR
T:
	bS = *(*int32)(unsafe.Add(a, _consts[52]))
	if bS != j {
		goto U
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bT
U:
	bU = *(*int32)(unsafe.Add(a, _consts[54]))
	if bU != j {
		goto n
	}
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bV
n:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aW
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bW == 0 {
		goto V
	}
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	Fn727(m, b+768, b+384, 85776, b+368, 1139544, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
W:
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	Fn2110(m, b+2896, b+352, 85752, 1139616)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = v
	if 1 < uint64(o+-1) {
		goto X
	}
	aX = float64(0)
	if base.F64_gt(v, aX)|base.F64_lt(v, aX) == 1 {
		goto o
	}
d:
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cY == 0 {
		goto Y
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	B = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto p
	}
	if C&2147483519 == 67 {
		goto p
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d3) != 0) != 0 {
		D = B
		goto Z
	}
p:
	D = b
Z:
	dO = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
aa:
	m.G0 = b + 2912
	return
a:
	return
V:
	Fn2001(m, 42, 72808)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	L = base.I32_trunc_sat_f64_u(aT)
	if L != 0 {
		goto ac
	}
	aU = float64(0)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aU
	if L == 0 {
		goto W
	}
	goto D
v:
	if K == 0 {
		goto ab
	}
	goto l
ac:
	aU = float64(1)
	goto ad
E:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	da = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	Fn856(m, b+2896, b+448, b+432)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto F
o:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if b2 != 7 {
		goto b
	}
	dV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.I32_trunc_sat_f64_u(dV) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	dW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = base.I32_trunc_sat_f64_u(dW)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if R&127 != 67 {
		goto ae
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b3 != e {
		goto af
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = b4
af:
	b5 = *(*int32)(unsafe.Add(a, _consts[42]))
	if b5 != e {
		goto ag
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = b6
ag:
	b7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if b7 != e {
		goto ah
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b9 != e {
		goto ai
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ca
ai:
	cb = *(*int32)(unsafe.Add(a, _consts[48]))
	if cb != e {
		goto aj
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cc
aj:
	cd = *(*int32)(unsafe.Add(a, _consts[50]))
	if cd != e {
		goto ak
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ce
ak:
	cf = *(*int32)(unsafe.Add(a, _consts[52]))
	if cf != e {
		goto al
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cg
al:
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	if ch != e {
		goto e
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ci
e:
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aq = base.I64_extend_i32_u(q)
	if aq&127 != 67 {
		goto q
	}
	k = base.I32_trunc_sat_f64_u(I)
	cj = *(*int32)(unsafe.Add(a, _consts[40]))
	if cj != k {
		goto am
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = ck
am:
	cl = *(*int32)(unsafe.Add(a, _consts[42]))
	if cl != k {
		goto an
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = cm
an:
	cn = *(*int32)(unsafe.Add(a, _consts[44]))
	if cn != k {
		goto ao
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = co
ao:
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	if cp != k {
		goto ap
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = cq
ap:
	cr = *(*int32)(unsafe.Add(a, _consts[48]))
	if cr != k {
		goto aq
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cs
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[50]))
	if ct != k {
		goto ar
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = cu
ar:
	cv = *(*int32)(unsafe.Add(a, _consts[52]))
	if cv != k {
		goto as
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cw
as:
	cx = *(*int32)(unsafe.Add(a, _consts[54]))
	if cx != k {
		goto q
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = cy
q:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = I
	if uint32(q) < 6 {
		goto f
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(I) == 0)&base.B2i32(q == 7) != 0 {
		goto f
	}
	if q|128 == 195 {
		goto f
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	dm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	as = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn660(m, b+752, b+160, b+144)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
at:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = 4679982732942508032
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	dq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	Fn897(m, b+800, b+128, b+112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
au:
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = d0
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto b
	}
	cS = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if ag == cS {
		goto b
	}
	if uint32(l1) < uint32(ag) {
		goto av
	}
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = int32(uint32(l1) >> 5)
	ai = cT + ah&134217472 + ah&224
	dD = *(*int64)(unsafe.Add(a, uint32(ai)))
	dE = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if dD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dE^-1) == 0 {
		goto b
	}
av:
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(l1)>>9)))) = uint8(cV)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	dF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	Fn2110(m, b+2896, b+96, 100048, 1139688)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aP
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d1
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d2
	aR = 4681612758930685952
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	dH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn1307(m, b+2896, b+80, b+64, b+48, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto d
X:
	if o == 0 {
		goto d
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	w = b + 336
	F = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if F != 1 {
		goto aw
	}
	aY = *(*float64)(unsafe.Add(a, uint32(w)))
	aZ = float64(0)
	p = base.F64_gt(aY, aZ) | base.F64_lt(aY, aZ)
g:
	if p == 0 {
		goto d
	}
	goto o
aw:
	H = *(*float64)(unsafe.Add(a, uint32(w)))
	if F&-129 == 67 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[0]))
		b1 = *(*int32)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(H))))
		p = base.B2i32(b1 != bZ)
		goto g
	}
	if F == 4 {
		p = base.F64_ne(H, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto g
ax:
	cB = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	x = S * 12
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(cC) <= uint32(r) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = r + T
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = 72
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(r)>>4)))) = uint8(cE)
	n = r
az:
	U = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	s = cG + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	dX = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dX
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	ds = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	V = b + 320
	f = *(*float64)(unsafe.Add(a, uint32(V)))
	aw = *(*int64)(unsafe.Add(a, uint32(V)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto h
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aA
	}
	ay = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ay) {
		goto aB
	}
	az = ay
aC:
	t = az
r:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cK + n
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if t == 0 {
		goto aD
	}
	aB = t
aE:
	*(*int64)(unsafe.Add(a, uint32(Z+cJ)+16)) = aB
	aa = J + n
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = -2190227162529792
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	dY = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dY
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	dt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	ab = b + 304
	g = *(*float64)(unsafe.Add(a, uint32(ab)))
	aD = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto i
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aF
	}
	aF = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aF) {
		goto aG
	}
	aG = aF
aH:
	u = aG
s:
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	af = cN + n
	*(*int32)(unsafe.Add(a, uint32(af))) = 3
	if u == 0 {
		goto aI
	}
	aI = u
aJ:
	*(*int64)(unsafe.Add(a, uint32(af+16)+16)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aJ
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	du = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	Fn846(m, b+736, b+288, b+272, b+256)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	Fn91(m, b+720, b+240, float64(0))
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if A < 6 {
		goto j
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dZ) == 0) != 0 {
		goto j
	}
	if A|128 == 195 {
		goto j
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	dx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	aL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn660(m, b+704, b+224, b+208)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
aK:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = 4681611109663244288
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	dB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dC
	Fn897(m, b+800, b+192, b+176)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto au
ae:
	if R != 0 {
		goto e
	}
	if e == 0 {
		goto ax
	}
	goto e
f:
	do = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dp
	goto at
ay:
	cF = Fn2003(m, T, 72)
	a = m.M
	n = cF
	goto az
h:
	t = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
aA:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aM:
	t = base.I64_extend_i32_u(Y) | -2212217395085312
	goto r
aB:
	az = 9221120237041090560
	goto aC
t:
	cH = 0
	W = Fn1981(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W + cI
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(f, float64(0))
	if uint64(aA) < 4294967296 {
		goto aN
	}
	X = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = X
	Y = W
	goto aM
aN:
	X = 1
	goto aO
aD:
	aB = -2243003720663040
	goto aE
i:
	u = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
aF:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto i
	}
aP:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	ae = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aQ:
	u = base.I64_extend_i32_u(ae) | -2212217395085312
	goto s
aG:
	aG = 9221120237041090560
	goto aH
u:
	cL = 0
	ac = Fn1981(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ac + cM
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(g, float64(0))
	if uint64(aH) < 4294967296 {
		goto aR
	}
	ad = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	ae = ac
	goto aQ
aR:
	ad = 1
	goto aS
aI:
	aI = -2243003720663040
	goto aJ
j:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dA
	goto aK
Y:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dR
	goto aa
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn474(m, b+1120)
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
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	Fn240(m, b+1088, b+128, b+112, b+96, b+80)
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
	Fn751(m, b+752, b+64, b+48, b+32, b+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	Fn1999(m, b)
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
	Fn2001(m, 42, 73624)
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
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	Fn240(m, b+1104, b+624, b+608, b+592, b+576)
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
	Fn751(m, b+928, b+560, b+544, b+528, b+512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn1999(m, b+496)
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
	Fn613(m, b+3200, b+448, b+432)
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
	Fn2110(m, b+1104, b+416, 91480, 1133496)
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
		Fn1982(m, c+32, l)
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
	Fn1045(m, c+32, c)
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
	bB = Fn2091(m, Z, F, aa)
	a = m.M
	o = bB
	goto d
Z:
	o = bz
	goto d
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	bE = *(*int32)(unsafe.Add(a, uint32(H+6)))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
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
	Fn660(m, b+1072, b+384, b+368)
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
	Fn897(m, b+1056, b+352, b+336)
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
	Fn474(m, b+3200)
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
	Fn2110(m, b+3168, b+320, 86240, 1089864)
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
	Fn1300(m, b+1040, b+304, b+288, b+272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) != 72 {
		goto af
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	Fn669(m, b+3200, b+176, b+160)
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
	Fn2110(m, b+1024, b+256, 108584, 1256904)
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
	Fn1300(m, b+3200, b+240, b+224, b+208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
ag:
	bT = Fn2003(m, ah, ag)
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
	aj = Fn1981(m, bU, 4)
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
	b4 = Fn2003(m, ap, an)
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
	ar = Fn1981(m, b5, 4)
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
	cg = Fn2003(m, ax, av)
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
	az = Fn1981(m, ch, 4)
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
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aU, b, aV, aW, g, aa, ab, u, l, aX, aY, aZ, a0, e, a1, n int32
	var ac, ad, a2, ae, a3, af, ag, a4, f, a5, ah, a6, ai, aj, a7, a8 int32
	var ak, i, a9, ba, bb, o, al, v, w, bc, bd, be, p, am, x, an int32
	var bf, bg, ao, y, ap, z, A, bh, bi, bj, q, bk, aq, bl, bm, bn int32
	var ar, bo, as, bp, bq, br, at, bs, au, av, bt, bu, bv, aw, B, C int32
	var bw, bx, by, r, bz, ax, bA, D, bB, bC, bD, s, ay, E, bE, bF int32
	var bG, bH, bI, bJ, bK int32
	var c, az, aA, bL, bM, F, bN, G, bO, d, bP, bQ, bR, bS, H, aB int64
	var bT, bU, I, bV, bW, J, aC, bX, bY, K, aD, h, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, aE, cc, cd, L, ce, cf, N int64
	var aF, cg, ch, j, ci, cj, O, aG, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, aH int64
	var ct, aI, P, cu, Q, R, aJ, aK, S, cv, cw, T, U, V, aL, aM float64
	var W, cx, cy, X, cz, k, aN, aO, aP, Y, cA, cB, t, aQ, aR, aS float64
	var aT, Z, cC float64
	aU = m.G0
	b = aU - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aV-(b+752)) < 131073 {
		goto j
	}
	Fn474(m, b+752)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	u = aa * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aX) <= uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = l + ab
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = 37
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	e = l
t:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a1+e))) = l1
	n = e + 32
	ac = 0
u:
	ad = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = a2 + n
	*(*uint8)(unsafe.Add(a, uint32(ae+-16))) = uint8(ad)
	az = 0
	*(*int64)(unsafe.Add(a, uint32(ae+-24))) = az
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = a3 + n
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(af+-8))) = az
	ag = ac + 2
	if 2 != ag {
		n = n + 32
		ac = ag
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4+e)+4)) = 2
	f = g + e
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ct
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto b
	}
	a5 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah == a5 {
		goto b
	}
	if uint32(e) < uint32(ah) {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = int32(uint32(e) >> 5)
	aj = a6 + ai&134217472 + ai&224
	bL = *(*int64)(unsafe.Add(a, uint32(aj)))
	bM = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if bL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bM^-1) == 0 {
		goto b
	}
v:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(e)>>9)))) = uint8(a8)
b:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	i = g + ak
	aI = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aI
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	P = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = P
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	cu = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cu
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn2110(m, b+624, b+416, 85840, 1243584)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	Fn225(m, b+608, ba, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	al = g + o
	v = int32(*(*uint8)(unsafe.Add(a, uint32(al)+48)))
	Q = *(*float64)(unsafe.Add(a, uint32(al)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto w
	}
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		x = o
		goto k
	}
	I = 0
	y = o
	T = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = T
	ap = g + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+48)))
	U = *(*float64)(unsafe.Add(a, uint32(ap)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto x
	}
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto m
	}
	K = 0
	X = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = Fn1981(m, bm, 6)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	as = ar + bo
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(as))) = bn + 363
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ar)
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	Fn302(m, b+736, bp, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cz
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto c
	}
	br = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if at == br {
		goto c
	}
	if uint32(e) < uint32(at) {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(uint32(e) >> 5)
	av = bs + au&134217472 + au&224
	cc = *(*int64)(unsafe.Add(a, uint32(av)))
	cd = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if cc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(cd^-1) == 0 {
		goto c
	}
y:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(e)>>9)))) = uint8(bu)
c:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = g + bv
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+48)))
	k = *(*float64)(unsafe.Add(a, uint32(aw)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = k
	L = base.I64_extend_i32_u(B) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = L
	if 1 < uint32((B+-1)&255) {
		goto z
	}
	aN = float64(0)
	if base.F64_gt(k, aN)|base.F64_lt(k, aN) == 1 {
		goto o
	}
	j = L
	t = k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	if 1 < uint64(j+-1) {
		goto A
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto p
	}
e:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = *(*int32)(unsafe.Add(a, uint32(g+bH)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	Fn307(m, b+2800, bI, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		goto B
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
C:
	m.G0 = b + 2816
	return
a:
	return
s:
	a0 = Fn2003(m, ab, 37)
	a = m.M
	e = a0
	goto t
q:
	I = 0
	y = ao
	T = float64(0)
	goto l
k:
	an = g + x
	cv = *(*float64)(unsafe.Add(a, uint32(an)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(x)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(an)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	Fn2110(m, b+2800, b+288, 89328, 1243656)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	I = bU
	y = bg
	T = cw
	goto l
w:
	if v&255 == 0 {
		ao = o
		goto q
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	w = b + 304
	H = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if H != 1 {
		goto D
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(w)))
	aK = float64(0)
	p = base.F64_gt(aJ, aK) | base.F64_lt(aJ, aK)
f:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		ao = am
		goto q
	}
	x = am
	goto k
D:
	S = *(*float64)(unsafe.Add(a, uint32(w)))
	if H&-129 == 67 {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[0]))
		be = *(*int32)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(S))))
		p = base.B2i32(be != bc)
		goto f
	}
	if H == 4 {
		p = base.F64_ne(S, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto f
r:
	K = 0
	X = float64(0)
	goto n
m:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = g + bk
	cx = *(*float64)(unsafe.Add(a, uint32(aq)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cx
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	bX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	Fn2110(m, b+2800, b+256, 89304, 1243728)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	K = bY
	X = cy
	goto n
x:
	if z&255 == 0 {
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	A = b + 272
	J = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if J != 1 {
		goto E
	}
	aL = *(*float64)(unsafe.Add(a, uint32(A)))
	aM = float64(0)
	q = base.F64_gt(aL, aM) | base.F64_lt(aL, aM)
g:
	if q == 0 {
		goto r
	}
	goto m
E:
	W = *(*float64)(unsafe.Add(a, uint32(A)))
	if J&-129 == 67 {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[0]))
		bj = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(W))))
		q = base.B2i32(bj != bh)
		goto g
	}
	if J == 4 {
		q = base.F64_ne(W, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(W) != 0)
	goto g
o:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = g + bz
	cA = *(*float64)(unsafe.Add(a, uint32(ax)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cA
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	Fn2110(m, b+688, b+80, 106528, 1244016)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = ch
	t = cB
	goto d
z:
	if B&255 == 0 {
		j = 0
		t = k
		goto d
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	C = b + 96
	N = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if N != 1 {
		goto F
	}
	aO = *(*float64)(unsafe.Add(a, uint32(C)))
	aP = float64(0)
	r = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
h:
	if r == 0 {
		j = L
		t = k
		goto d
	}
	goto o
F:
	Y = *(*float64)(unsafe.Add(a, uint32(C)))
	if N&-129 == 67 {
		bw = 0
		bx = *(*int32)(unsafe.Add(a, _consts[0]))
		by = *(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(Y))))
		r = base.B2i32(by != bw)
		goto h
	}
	if N == 4 {
		r = base.F64_ne(Y, float64(0))
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto h
p:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	E = g + ay
	cC = *(*float64)(unsafe.Add(a, uint32(E)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cC
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(E)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	Fn2110(m, b+656, b+48, 106528, 1244088)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	Fn380(m, b+2800, bF, b+32, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
A:
	if j == 0 {
		goto e
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	D = b + 64
	O = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if O != 1 {
		goto G
	}
	aS = *(*float64)(unsafe.Add(a, uint32(D)))
	aT = float64(0)
	s = base.F64_gt(aS, aT) | base.F64_lt(aS, aT)
i:
	if s == 0 {
		goto e
	}
	goto p
G:
	Z = *(*float64)(unsafe.Add(a, uint32(D)))
	if O&-129 == 67 {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[0]))
		bD = *(*int32)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(Z))))
		s = base.B2i32(bD != bB)
		goto i
	}
	if O == 4 {
		s = base.F64_ne(Z, float64(0))
		goto i
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto i
B:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto C
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn474(m, b+864)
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
	Fn2110(m, b+848, b+576, 90312, 1119312)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+16, b)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+208, b+192)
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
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
	Fn240(m, b+832, b+160, b+144, b+128, b+112)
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
	Fn751(m, b+640, b+96, b+80, b+64, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	Fn1999(m, b+32)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+272, b+256)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+336, b+320)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+400, b+384)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+464, b+448)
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
	Fn474(m, b+2944)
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
	Fn150(m, b+2928, l1, b+528, b+512)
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
		a1 = Fn2093(m, e+16, e)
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
		a3 = Fn2093(m, f+16, f)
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
		a5 = Fn2093(m, g+16, g)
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
		a7 = Fn2093(m, h+16, h)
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
		a9 = Fn2093(m, i+16, i)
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
		bb = Fn2093(m, j+16, j)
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
	bD = Fn2003(m, ao, am)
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
	aq = Fn1981(m, bE, 4)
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
func Fn531(m *base.Module) {
	a := m.M
	var bc, b, X, Y, B, o, bd, be, bf, bg, p, bh, Z, bi, aa, bj int32
	var ab, bk, ac, ad, C, q, bl, bm, bn, bo, r, bp, bq, s, ae, af int32
	var ag, ah, br, ai, aj, D, t, bs, bt, bu, bv, u, bw, bx, v, ak int32
	var al, am, by, E, F, bz, bA, e, bB, l, G, an, H, bC, bD, bE int32
	var I, J, K, bF, bG, ao, ap, bH, bI, bJ, aq, ar, L, w, bK, bL int32
	var bM, bN, i, bO, as, x, at, bP, bQ, N, d, au, O, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, av, cb, aw, ax, P, y, cc, cd, ce, cf, z, cg, ch, A, ay int32
	var az, aA, k, ci, cj, aB, ck, cl, f, cm, n, Q, aC, R, cn, co int32
	var cp, S, T, U, cq, cr, aD, aE, cs, ct int32
	var cu, cv, cw, aF, aG, cx, aH, cy, cz, cA, aI, aJ, aK, aL, cB, cC int64
	var aM, cD, aN, j, aO, aP, cE, aQ, cF, cG, cH, aR, aS, aT, aU, aV int64
	var aW, aX, cI, c, V, cJ, cK, cL, cM, cN, cO, cP, cQ, g, aY, aZ int64
	var cR, cS, a0, a1, a2, a3, a4, a5, cT, cU, cV, cW, cX, cY, W, a6 int64
	var a7, cZ, a8, c0, c1, c2, c3, c4, h, a9, ba, c5, c6 int64
	var c7, c8, bb, c9, da, db float64
	_, _, _, _, _, _ = bX, bY, b0, b1, b6, b7
	bc = m.G0
	b = bc - 640
	m.G0 = b
	X = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[2]))))
	B = X * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(bd) <= uint32(o) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = o + Y
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = 37
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(o)>>4)))) = uint8(bf)
	p = o
d:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bh+p))) = 0
	Z = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = bi + p + Z
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(Z)
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bj+p)+4)) = 1
	ab = b + 624
	bk = 2
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[2]))))
	C = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bl) <= uint32(q) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = q + ad
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(q)>>4)))) = uint8(bn)
	r = q
f:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(r)
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bq + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bk)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ae = r + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto g
	}
	ag = af
h:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	cu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	ah = b + 592
	br = 2
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[2]))))
	D = ai * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if uint32(bs) <= uint32(t) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3]))) = t + aj
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(t)>>4)))) = uint8(bu)
	u = t
j:
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(u)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bx + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ak = u + 16
	al = 2147483647
	if uint32(ak) < uint32(al) {
		goto k
	}
	am = al
l:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	by = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = E + base.I32_trunc_sat_f64_u(c7)
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = c8
	cw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bz)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(cw)
	bA = m.G0
	e = bA - 32
	m.G0 = e
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[57])))
	G = Fn2071(m, l, l)
	a = m.M
	an = l << 3
	if an == by {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bC, H+69040, an)
m:
	if l < 1 {
		goto n
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 69040
	J = bD
	K = bE
o:
	aF = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aF&-8796093022208 != -1618481116086272 {
		ao = K
		goto p
	}
	bF = Fn2080(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bF)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	cx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cx
	Fn2077(m, G, J, e)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bG
p:
	ap = J + 1
	if l != ap {
		I = I + 8
		J = ap
		K = ao
		goto o
	}
n:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	cy = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	Fn1003(m, b+560, b+336, 1049960, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[58])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[59])) = aJ
	aK = 4679478606861172736
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn671(m, b+560, b+304, b+288, -1057653075)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[60])) = cB
	bJ = 0
	cC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[61])) = cC
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[2]))))
	L = aq * 12
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(bK) <= uint32(w) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = w + ar
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = 72
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(w)>>4)))) = uint8(bM)
	i = w
r:
	bO = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	x = as + i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	at = i + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	base.MemoryFill(m, as+at, int32(0), int32(32))
	bP = Fn1009(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bP)
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	cD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	N = 0
	Fn2077(m, i, N, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	bb = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bb
	d = b + 560
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	O = au + i
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bR) <= uint32(N) {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(N) < uint32(bS) {
		goto t
	}
s:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
b:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	cE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	if base.I32_wrap_i64(aP) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bb
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	cF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cF
	Fn1095(m, b+560, b+256, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
u:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, _consts[62])) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, _consts[63])) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	bV = Fn1009(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = 0
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[64])) = aT
	bY = 8
	aU = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[65])) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bV)
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = 4679481355640242176
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	Fn659(m, b+560, b+240, b+224, b+208)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 8
	c = 1
	*(*int64)(unsafe.Add(a, _consts[66])) = c
	b1 = 0
	*(*int64)(unsafe.Add(a, _consts[67])) = 4607182418800017408
	*(*int64)(unsafe.Add(a, _consts[68])) = c
	*(*int64)(unsafe.Add(a, _consts[69])) = 4611686018427387904
	*(*int64)(unsafe.Add(a, _consts[70])) = c
	*(*int64)(unsafe.Add(a, _consts[71])) = 4613937818241073152
	*(*int64)(unsafe.Add(a, _consts[72])) = c
	*(*int64)(unsafe.Add(a, _consts[73])) = 4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[74])) = c
	*(*int64)(unsafe.Add(a, _consts[75])) = 4617315517961601024
	*(*int64)(unsafe.Add(a, _consts[76])) = c
	*(*int64)(unsafe.Add(a, _consts[77])) = 4618441417868443648
	*(*int64)(unsafe.Add(a, _consts[78])) = c
	*(*int64)(unsafe.Add(a, _consts[79])) = 4620693217682128896
	*(*int64)(unsafe.Add(a, _consts[80])) = c
	*(*int64)(unsafe.Add(a, _consts[81])) = 4621256167635550208
	*(*int64)(unsafe.Add(a, _consts[82])) = c
	*(*int64)(unsafe.Add(a, _consts[83])) = 4621819117588971520
	*(*int64)(unsafe.Add(a, _consts[84])) = c
	*(*int64)(unsafe.Add(a, _consts[85])) = 4622382067542392832
	*(*int64)(unsafe.Add(a, _consts[86])) = c
	*(*int64)(unsafe.Add(a, _consts[87])) = 4625196817309499392
	*(*int64)(unsafe.Add(a, _consts[88])) = c
	*(*int64)(unsafe.Add(a, _consts[89])) = 4625759767262920704
	V = 6
	*(*int64)(unsafe.Add(a, _consts[90])) = V
	*(*int64)(unsafe.Add(a, _consts[91])) = 4679446171268153344
	*(*int64)(unsafe.Add(a, _consts[92])) = V
	*(*int64)(unsafe.Add(a, _consts[93])) = 4679445071756525568
	*(*int64)(unsafe.Add(a, _consts[94])) = V
	*(*int64)(unsafe.Add(a, _consts[95])) = 4679445621512339456
	Fn473(m, b+560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[96])) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[97])) = cK
	Fn473(m, b+560)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[98])) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[99])) = cM
	Fn473(m, b+560)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[100])) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[101])) = cO
	Fn473(m, b+560)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 8
	*(*int64)(unsafe.Add(a, _consts[102])) = 1
	b7 = 0
	*(*int64)(unsafe.Add(a, _consts[103])) = 4611686018427387904
	cP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[104])) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[105])) = cQ
	c9 = *(*float64)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[106])) = base.I32_trunc_sat_f64_u(c9)
	da = *(*float64)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[107])) = base.I32_trunc_sat_f64_u(da)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	aY = 4679483554663497728
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn1138(m, b+560, b+192, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[108])) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[109])) = cS
	a0 = 4682478624337559552
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn671(m, b+608, b+144, b+128, 132808088)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	cT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	Fn724(m, b+560, b+112, b+96, b+80, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[110])) = 7
	*(*int64)(unsafe.Add(a, _consts[111])) = 0
	av = b + 560
	cb = 3
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	P = aw * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(cc) <= uint32(y) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = y + ax
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(y)>>4)))) = uint8(ce)
	z = y
w:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(z)
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ch + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ay = z + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto x
	}
	aA = az
y:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aA
	cX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	db = *(*float64)(unsafe.Add(a, uint32(b)+624))
	k = E + base.I32_trunc_sat_f64_u(db)
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = W
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = W
	cj = 514
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(cj)
	aB = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aB)
	ck = 0
	cl = m.G0
	f = cl - 32
	m.G0 = f
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[112])))
	Q = Fn2071(m, n, n)
	a = m.M
	aC = n << (uint(aB) % 32)
	if aC == ck {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+cn, R+69160, aC)
z:
	if n < 1 {
		goto A
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	S = 69160
	T = co
	U = cp
B:
	a6 = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if a6&-8796093022208 != -1618481116086272 {
		aD = U
		goto C
	}
	cq = Fn2080(m, base.I32_wrap_i64(a6))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(cq)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	Fn2077(m, Q, T, f)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = cr
C:
	aE = T + 1
	if n != aE {
		S = S + 8
		T = aE
		U = aD
		goto B
	}
A:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Q)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	Fn1003(m, b+560, b+64, 1049960, b+48)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, _consts[113])) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, _consts[114])) = c4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	a9 = 4679490701489078272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1138(m, b+560, b+32, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, _consts[115])) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, _consts[116])) = c6
	m.G0 = b + 640
	return
c:
	bg = Fn2003(m, Y, 37)
	a = m.M
	p = bg
	goto d
e:
	bo = Fn2003(m, ad, 7)
	a = m.M
	r = bo
	goto f
g:
	ag = ae
	goto h
i:
	bv = Fn2003(m, aj, 7)
	a = m.M
	u = bv
	goto j
k:
	am = ak
	goto l
a:
	return
q:
	bN = Fn2003(m, ar, 72)
	a = m.M
	i = bN
	goto r
t:
	bT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(au+bT+0)))
	if j == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
		*(*int64)(unsafe.Add(a, uint32(d))) = aO
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		goto b
	}
	if j&4398046511104 != 0 {
		Fn1982(m, d, j)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
v:
	cf = Fn2003(m, ax, 7)
	a = m.M
	z = cf
	goto w
x:
	aA = ay
	goto y
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, bE, bF, f, bG, bH, bI, bJ, bK, am, bL, bM, bN, bO, an, ao int64
	var bP, bQ, ap, bR, bS, bT, bU, bV, bW, l, aq, bX, bY, ar, as, bZ int64
	var b0, b1, b2, b3 int64
	var b4, b, b5, b6, v, K, at, i, w, L, au, av, aw, ax, N, ay int32
	var O, n, az, aA, aB, aC, x, P, o, aD, aE, aF, Q, R, aG, aH int32
	var aI, aJ, aK, b7, S, y, aL, aM, b8, aN, z, T, b9, aO, U, aP int32
	var aQ, p, aR, aS, g, aT, c, d, A, ca, V, q, aU, aV, aW, aX int32
	var B, aY, cb, cc, aZ, a0, r, W, cd, a1, ce, a2, a3, cf, a4, C int32
	var cg, X, Y, D, a5, a6, ch, E, Z, F, ci, a7, s, a8, a9, cj int32
	var ba, bb, ck, bc, aa, cl, cm, bd, ab, be, bf, t, bg, cn, co, ac int32
	var ad, ae, cp, bh, cq, j, cr, bi, cs, ct, cu, G, af, cv, cw, bj int32
	var bk, bl, bm, bn, H, cx, ag, ah, cy, bo, bp, cz, I, bq, cA, br int32
	var bs, cB, bt, bu, ai, cC, J, h, bv, bw, bx, aj, cD, cE, cF, cG int32
	var cH, cI, by, bz, ak, cJ, cK, bA, bB int32
	var cL, e, bC, cM, u, k, bD, cN float64
	al = 0
	b4 = m.G0
	b = b4 - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 9 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn581(m, b+288, b+224)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		goto g
	}
	Fn1039(m, b+240, 9)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(f)
	if v == 5 {
		g = 0
		goto h
	}
	K = base.I32_trunc_sat_f64_u(e)
	at = 2147483647
	if uint32(K) < uint32(at) {
		goto p
	}
	i = at
q:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(w+K)))
	if v != 67 {
		goto r
	}
	au = 1
	av = L << (uint(au) % 32)
	if au <= av {
		goto s
	}
	p = 374761393
f:
	aR = (int32(uint32(p)>>15) ^ p) * -2048144777
	aS = (int32(uint32(aR)>>13) ^ aR) * -1028477379
	g = int32(uint32(aS)>>16) ^ aS
h:
	aT = base.I32_trunc_sat_f64_u(bC)
	if aT == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + aT
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 0 {
		goto t
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bC
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ca * 20
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = V + q
	if v != 5 {
		goto u
	}
	if V < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(e)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto v
	}
	aX = aW
w:
	B = q
x:
	aY = c + B
	cb = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cb != aX {
		goto y
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if cc&255 == 5 {
		j = B
		goto c
	}
y:
	aZ = B + 20
	if aZ < aU {
		B = aZ
		goto x
	}
a:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn656(m, l0, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
b:
	m.G0 = b + 304
	return
r:
	S = L + i
	if L < 4 {
		z = i
		T = 374761393
		goto z
	}
	y = i
	aL = 374761393
A:
	aM = y + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4+y)))
	aN = base.I32_rotl(b8*-1028477379+aL, int32(17)) * 668265263
	if y+8 <= S {
		y = aM
		aL = aN
		goto A
	}
	z = aM
	T = aN
z:
	if S == z {
		U = T
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w+z)+4))
	aO = -1
	U = base.I32_rotl(b9&int32(int64(aO<<(uint((S-z)<<3)%32))^int64(aO))*-1028477379+T, int32(17)) * 668265263
B:
	aP = (int32(uint32(U)>>15) ^ U) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	g = int32(uint32(aQ)>>16) ^ aQ
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn656(m, l0, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto b
	}
e:
	return
p:
	i = K
	goto q
s:
	aw = av + i
	ax = 0
	N = ax
	ay = ax
	O = 374761393
	n = i + 2
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w+n+2))))
	aA = int32(int64(az&255<<(uint(N)%32)) | int64(ay))
	aB = N + 8
	if aB != 32 {
		x = aB
		P = aA
		o = O
		goto D
	}
	aC = 0
	x = aC
	P = aC
	o = base.I32_rotl(aA*-1028477379+O, int32(17)) * 668265263
D:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		Q = x
		R = P
		goto E
	}
	aE = int32(int64(aD<<(uint(x)%32)) | int64(P))
	aF = x + 8
	if aF == 32 {
		goto F
	}
	Q = aF
	R = aE
E:
	if aw <= n {
		goto G
	}
	aI = Q
	aJ = R
	aK = o
H:
	N = aI
	ay = aJ
	O = aK
	n = n + 2
	goto C
G:
	if Q == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(R*-1028477379+o, int32(17)) * 668265263
	goto f
F:
	aG = base.I32_rotl(aE*-1028477379+o, int32(17)) * 668265263
	aH = 0
	if n < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto H
	}
	p = aG
	goto f
d:
	h = J + -1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bv != 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = h * 20
	aj = c + bw + bx
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cD&1 != 0 {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if l != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn2090(m, b+288, b+32)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
L:
	J = af + 1
	goto d
i:
	if ai != 0 {
		J = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto M
	}
	bt = 2147483647
N:
	if base.F64_ne(k, k) != 0 {
		goto O
	}
	bu = bt
P:
	ai = bu
	goto i
t:
	if v != 5 {
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[117]))
	cu = *(*int32)(unsafe.Add(a, uint32(c+ct+A*24)+8))
	G = cu + c + 17
	af = cs
R:
	cv = *(*int32)(unsafe.Add(a, uint32(G+-5)))
	if cv != base.I32_trunc_sat_f64_u(e) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cw&255 == 5 {
		goto L
	}
S:
	bj = af + 1
	if bi != bj {
		G = G + 12
		af = bj
		goto R
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cr), float64(20)), float64(1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(k)
	goto i
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&8 != 0 {
		goto T
	}
	if V < 1 {
		goto a
	}
	r = q
U:
	W = c + r
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd != g {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a1 == base.I32_trunc_sat_f64_u(e) {
		j = r
		goto c
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	ce = Fn2093(m, b+96, b+80)
	a = m.M
	if ce != 0 {
		j = r
		goto c
	}
V:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto U
	}
	goto a
v:
	aX = aV
	goto w
T:
	if a0&32 == 0 {
		goto W
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a3 = b + 288
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+144)))
	C = a4 + base.I32_trunc_sat_f64_u(cM)
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = a4 + cg
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	D = Y & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(1) << (uint(Y) % 32)
	if a6 < 16 {
		E = cf
		goto k
	}
	if 15 < uint32(D) {
		goto X
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Y:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if E == 0 {
		goto Z
	}
	base.MemoryFill(m, Z, int32(0), E)
Z:
	if a5 < 1 {
		goto aa
	}
	F = 0
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(X+F*20)))
	a7 = ci
ac:
	s = a7 & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ad
	}
	a8 = 2
	a9 = Z + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto m
	}
	ba = F + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aa = ba
ae:
	if aa != a5 {
		F = aa
		goto ab
	}
aa:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = an
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(cm)
W:
	bd = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ab)%32)))
	bf = g
af:
	t = bf & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto ag
	}
	bg = 2
	cn = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ac = cn
ah:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cp != g {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh == base.I32_trunc_sat_f64_u(e) {
		j = ad
		goto c
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	cq = Fn2093(m, b+128, b+112)
	a = m.M
	if cq != 0 {
		j = ad
		goto c
	}
ai:
	bf = t + 1
	goto af
l:
	ch = Fn1990(m, u)
	a = m.M
	E = ch
	goto k
X:
	u = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Y
aj:
	bc = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	aa = bc
	goto ae
m:
	a7 = s + 1
	goto ac
ad:
	bb = Z + s>>3*20 + s<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if ck == 0 {
		goto aj
	}
	goto m
ag:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ac = co
	goto ah
Q:
	if A == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[117]))
	bl = A * 24
	bm = bk + bl
	bn = c + bm
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(H) {
		goto ak
	}
	if H == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ag = c + cx + 8
	ah = 0
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cy == g {
		goto am
	}
	bo = ah + 1
	if H != bo {
		ag = ag + 12
		ah = bo
		goto al
	}
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cA + I*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(e) {
		J = I
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	cB = Fn2093(m, b+176, b+160)
	a = m.M
	if cB == 0 {
		goto a
	}
	J = I
	goto d
am:
	I = ah + 1
	bq = bk
	goto n
ak:
	bp = Fn1188(m, bm, H, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[117]))
	I = bp
	bq = cz
	goto n
M:
	bt = -2147483648
	goto N
O:
	bu = 0
	goto P
an:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = c + cK
	bB = h << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+h+bB&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(bA+bB+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cN
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c+by+bz)))
	if ak != 0 {
		goto ao
	}
	ar = 0
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ak)
	if ak != 0 {
		goto aq
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
I:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[117]))
	cG = *(*int32)(unsafe.Add(a, uint32(c+cF+bv*24)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+cG+h*12+16))))
	if cH&1 == cE {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = h<<3 + h&-8 + 8
	bz = cI
	goto o
J:
	by = bx + 8
	bz = bw
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
ao:
	ar = 6
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn1311(m, l0, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, H, v, e, ar, as, at, au, I, J, K, L, av, aw, p, ax int64
	var N, ay, g, O, az, aA, aB, P, aC, aD, aE, Q, aF, aG, aH, R int64
	var aI, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR, aS, aT, aU, w, aV int64
	var aW, aX, x, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, T int64
	var ba, bb, bc, U, bd, be, bf, V, W, X, bg, bh, bi, bj, bk, bl int64
	var bm, Y, bn, bo, y, Z, bp, bq, br, bs int64
	var bt, b, bu, z, bv, bw, bx, by, q, A, bz, aa, j, f, bA, bB int32
	var bC, ab, k, bD, bE, bF, ac, bG, bH, bI, bJ, B, bK, bL, bM, r int32
	var ad, s, bN, ae, C, bO, bP, bQ, bR, bS, D, bT, bU, bV, t, bW int32
	var bX, u, E, bY, af, h, d, bZ, ag, ah, ai, aj, F, l, ak, al float64
	var n, i, b0, am, an, ao, ap, G, o, aq float64
	c = 0
	bt = m.G0
	b = bt - 816
	m.G0 = b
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
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto q
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
q:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto j
	}
	if v != 7 {
		goto r
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		goto j
	}
r:
	z = base.I32_wrap_i64(v)
	if uint32(z+-1) < 2 {
		goto k
	}
	if z == 195 {
		goto k
	}
	if z != 67 {
		goto s
	}
k:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	Fn1133(m, b+640, b+544, b+528, b+512)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	Fn704(m, b+800, b+496)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 6 {
		goto u
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+800))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	av = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	Fn804(m, b+800, b+480, b+464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(p) != 72 {
		goto d
	}
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if ax != 72 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	A = base.I32_trunc_sat_f64_u(E)
	bz = *(*int32)(unsafe.Add(a, uint32(q+A)+12))
	if bz != 0 {
		goto d
	}
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	bY = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aa = base.I32_trunc_sat_f64_u(bY)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aa)
	if base.F64_gt(u, float64(0)) == 0 {
		goto v
	}
	j = q + aa
	af = float64(0)
	f = 0
	h = af
	d = af
w:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bA) <= uint32(f) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bB) <= uint32(f) {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int64)(unsafe.Add(a, uint32(q+bC+f<<3)))
	if ay == 0 {
		goto e
	}
	if -1 < f {
		k = f
		goto x
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto y
	}
	ab = 0
z:
	k = ab
x:
	if 2147483646 < uint32(k) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bD) <= uint32(k) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bE) <= uint32(k) {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+bF+k<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
g:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aJ
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
C:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn1939(m, b+800, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	aV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	if 1 < uint64(w+-1) {
		goto D
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto m
	}
	l = d
b:
	ae = f + 1
	if ae < f {
		goto E
	}
	C = ae
F:
	ak = base.F64_convert_i32_s(C)
	if base.F64_gt(u, ak) != 0 {
		f = C
		h = ak
		d = l
		goto w
	}
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
G:
	m.G0 = b + 816
	return
d:
	if base.F64_gt(u, float64(0)) == 0 {
		goto H
	}
	al = float64(0)
	n = al
	i = al
I:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	Fn707(m, b+800, b+448, b+432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(b0, float64(0)) != 0 {
		o = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn657(m, b+800, b+416, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = n
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	Fn1939(m, b+688, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Y+-1) {
		goto J
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+688))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto n
	}
	o = i
c:
	aq = base.F64_add(n, float64(1))
	if base.F64_lt(aq, u) != 0 {
		n = aq
		i = o
		goto I
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	goto G
j:
	Fn2001(m, 42, 5024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	goto t
a:
	return
u:
	Fn2001(m, 42, 5904)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = h
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn707(m, b+800, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bZ, float64(0)) != 0 {
		l = d
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = h
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn656(m, b+720, b+176, b+160)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto C
y:
	ab = -1
	goto z
l:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn656(m, b+704, b+240, b+224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto B
A:
	if g&4398046511104 != 0 {
		ac = b + 800
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	s = base.I32_trunc_sat_f64_u(d)
K:
	if 2147483646 < uint32(s) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto p
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	Fn2077(m, A, s, b)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
L:
	l = base.F64_add(d, float64(1))
	goto b
D:
	if w == 0 {
		l = d
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	B = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if x != 1 {
		goto M
	}
	ai = *(*float64)(unsafe.Add(a, uint32(B)))
	aj = float64(0)
	r = base.F64_gt(ai, aj) | base.F64_lt(ai, aj)
h:
	if r == 0 {
		l = d
		goto b
	}
	goto m
M:
	F = *(*float64)(unsafe.Add(a, uint32(B)))
	if x&-129 == 67 {
		bK = 0
		bL = *(*int32)(unsafe.Add(a, _consts[0]))
		bM = *(*int32)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(F))))
		r = base.B2i32(bM != bK)
		goto h
	}
	if x == 4 {
		r = base.F64_ne(F, float64(0))
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto h
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto N
	}
	ad = 0
O:
	s = ad
	goto K
N:
	ad = -1
	goto O
p:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	Fn659(m, b+672, b+48, b+32, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto L
E:
	C = 2147483647
	goto F
n:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = i
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	Fn658(m, b+800, b+288, b+272, b+256)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	o = base.F64_add(i, float64(1))
	goto c
J:
	if Y == 0 {
		o = i
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	D = b + 304
	y = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if y != 1 {
		goto P
	}
	ao = *(*float64)(unsafe.Add(a, uint32(D)))
	ap = float64(0)
	t = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
i:
	if t == 0 {
		o = i
		goto c
	}
	goto n
P:
	G = *(*float64)(unsafe.Add(a, uint32(D)))
	if y&-129 == 67 {
		bT = 0
		bU = *(*int32)(unsafe.Add(a, _consts[0]))
		bV = *(*int32)(unsafe.Add(a, uint32(bU+base.I32_trunc_sat_f64_u(G))))
		t = base.B2i32(bV != bT)
		goto i
	}
	if y == 4 {
		t = base.F64_ne(G, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(G) != 0)
	goto i
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aF, cf, cg, ch, ci, cj, ck, cl, cm, cn, aG, W, co, cp, aH, aI int64
	var X, aJ, Y, aK, aL, C, aM, aN, aO, cq, cr, cs, aP, Z, ct, cu int64
	var aQ, aR, aa, aS, ab, aT, aU, D, aV, aW, aX, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, aY, ac, cF, cG, aZ, a0, ad, a1, ae, a2, a3 int64
	var E, a4, a5, a6, cH, cI, cJ, a7, af, cK, cL, a8, a9, ag, ba, ah int64
	var bb, bc, F, bd, be, bf, cM, bg, cN, cO, cP, bh, q, cQ, bi, cR int64
	var cS, cT, cU, cV, cW, cX, cY, bj, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, bk, dc, dd, de, df, dg, dh, di int64
	var dj, b, bl, dk, dl, dm, dn, e, ai, f, bm, bn, bo, do, g, r int32
	var dp, dq, dr, aj, ds, bp, ak, G, dt, du, bq, dv, dw, dx, dy, br int32
	var bs, al, H, dz, dA, dB, bt, dC, h, s, dD, dE, dF, am, dG, bu int32
	var an, I, dH, dI, bv, dJ, dK, dL, dM, i, bw, bx, ao, ap, J, K int32
	var L, dN, by, dO, bz, dP, dQ, aq, ar, bA, as, at, bB, dR, bC, dS int32
	var d, j, bD, dT, N, O, t, bE, bF, u, au, bG, bH, av, bI, bJ int32
	var bK, v, bL, bM, bN, bO, dU, k, w, dV, dW, dX, aw, dY, bP, ax int32
	var P, dZ, d0, bQ, d1, d2, d3, d4, bR, bS, ay, Q, d5, d6, d7, bT int32
	var d8, l, x, d9, ea, eb, az, ec, bU, aA, R, ed, ee, bV, ef, eg int32
	var eh, ei, y, S, bW, T, ej, ek, el, bX, bY, aB, z, bZ, b0, A int32
	var b1, b2, aC, n, U, b3, em, b4, b5, en, b6, aD, b7, b8, b9, eo int32
	var ca, cb, cc, cd, ce, ep, eq, er, es, et int32
	var eu, ev, ew, V, o, c, aE, ex, p, B, ey, ez float64
	_, _, _, _, _, _, _, _, _, _, _, _ = dq, dv, dy, dE, dJ, dM, dW, d1, d4, ea, ef, ei
	aF = 0
	dj = m.G0
	b = dj - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bl {
	case 0:
		goto v
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto w
	default:
	}
	if bl == 67 {
		goto c
	}
h:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf&4294967167 != 67 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
y:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cl
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dn != 195 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_trunc_sat_f64_u(ev)
	f = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	bm = f << 1
	bn = bm + 6
	if uint32(bn) < 8193 {
		goto z
	}
	bo = 67
	do = m.G0
	g = do - 32
	m.G0 = g
	r = bn
i:
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	if dp != 0 {
		goto A
	}
	Fn2005(m)
	a = m.M
	goto i
c:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw&4294967167 != 67 {
		goto B
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
C:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cC
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = d + base.I32_trunc_sat_f64_u(ew)
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD != -1 {
		v = bD
		goto j
	}
	V = float64(0)
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d+(dT-N)+-4)))
	if O < 0 {
		c = V
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= t {
		goto D
	}
	u = 1
d:
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < au {
		goto E
	}
	if O < N {
		c = V
		goto b
	}
	o = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(u)))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	av = base.I32_trunc_sat_f64_s(o)
F:
	if av < 0 {
		c = V
		goto b
	}
	bI = av
G:
	c = base.F64_convert_i32_u(bI)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	v = base.I32_trunc_sat_f64_s(c)
j:
	bL = 6
	bM = v * bL
	bN = bM + bL
	if uint32(bN) < 8193 {
		goto H
	}
	bO = 195
	dU = m.G0
	k = dU - 32
	m.G0 = k
	w = bN
m:
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	if dV != 0 {
		goto I
	}
	Fn2005(m)
	a = m.M
	goto m
w:
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto h
	}
	Fn2001(m, 42, 42520)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2001(m, 42, 42520)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	Fn575(m, b+320, b+240)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(e+i))) = f
	if f == 0 {
		goto n
	}
	bw = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto J
	}
	bx = 0
	ao = i
	ap = ai
K:
	J = e + ao
	K = 4
	L = e + ap
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	*(*uint16)(unsafe.Add(a, uint32(J+K))) = uint16(dN)
	by = 6
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+by))) = uint16(dO)
	bz = 8
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(L+by))))
	*(*uint16)(unsafe.Add(a, uint32(J+bz))) = uint16(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(dQ)
	aq = bx + K
	if f&-4 != aq {
		bx = aq
		ao = ao + bz
		ap = ap + K
		goto K
	}
	if bw == 0 {
		goto n
	}
	ar = aq
J:
	bA = 4
	as = ar + ai + e + bA
	at = i + ar<<1 + e + bA
	bB = bw
L:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(dR)
	bC = bB + -1
	if bC != 0 {
		as = as + 1
		at = at + 2
		bB = bC
		goto L
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(i)
	goto c
z:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm+13)>>3))+uint32(_consts[118]))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[2]))))
	al = br * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[4])))
	if uint32(dz) <= uint32(H) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3]))) = H + bs
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	dB = 67
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(H)>>4)))) = uint8(dB)
	i = H
	goto e
N:
	i = bq
	goto e
O:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = dw
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	cq = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cq) >> 20)
	dx = *(*int32)(unsafe.Add(a, _consts[121]))
	dy = Fn1975(m, dx, 33561946, g)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3]))) = G + bp
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(G)>>4)))) = uint8(bo)
	bq = G
	goto o
A:
	dq = 0
	cm = *(*int64)(unsafe.Add(a, _consts[122]))
	cn = *(*int64)(unsafe.Add(a, _consts[123]))
	aG = cm + cn
	W = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	co = *(*int64)(unsafe.Add(a, _consts[125]))
	if co < 51 {
		Y = W
		goto Q
	}
	cp = *(*int64)(unsafe.Add(a, _consts[126]))
	aH = cp << 1
	aI = 134217728
	if aH < aI {
		goto R
	}
	X = aI
S:
	if W < X {
		goto T
	}
	aJ = W
U:
	Y = aJ
Q:
	aK = 134217728
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(aL) < uint64(aK) {
		goto V
	}
	C = 0
W:
	aM = 1048576
	if uint64(aM) < uint64(C) {
		goto X
	}
	aN = aM
Y:
	if uint64(C) < uint64(Y) {
		goto Z
	}
	aO = Y
aa:
	if aG < aO {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, aG)
	a = m.M
ab:
	if uint32(r) < 8193 {
		goto ac
	}
	dr = Fn2025(m, r, bo)
	a = m.M
	bq = dr
	goto o
R:
	X = aH
	goto S
T:
	aJ = X
	goto U
V:
	C = int64(uint64(aK-aL) >> 2)
	goto W
X:
	aN = C
	goto Y
Z:
	aO = aN
	goto aa
ac:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[118]))))
	ds = Fn2023(m, aj)
	a = m.M
	if ds == 0 {
		goto O
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	ak = aj * 12
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	if uint32(dt) <= uint32(G) {
		r = bp
		goto i
	}
	goto P
M:
	bt = 67
	dC = m.G0
	h = dC - 32
	m.G0 = h
	s = bs
p:
	dD = *(*int32)(unsafe.Add(a, _consts[6]))
	if dD != 0 {
		goto ad
	}
	Fn2005(m)
	a = m.M
	goto p
ae:
	i = bv
	goto e
af:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = dK
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cv = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cv) >> 20)
	dL = *(*int32)(unsafe.Add(a, _consts[121]))
	dM = Fn1975(m, dL, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = I + bu
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(I)>>4)))) = uint8(bt)
	bv = I
	goto q
ad:
	dE = 0
	cr = *(*int64)(unsafe.Add(a, _consts[122]))
	cs = *(*int64)(unsafe.Add(a, _consts[123]))
	aP = cr + cs
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	ct = *(*int64)(unsafe.Add(a, _consts[125]))
	if ct < 51 {
		ab = Z
		goto ah
	}
	cu = *(*int64)(unsafe.Add(a, _consts[126]))
	aQ = cu << 1
	aR = 134217728
	if aQ < aR {
		goto ai
	}
	aa = aR
aj:
	if Z < aa {
		goto ak
	}
	aS = Z
al:
	ab = aS
ah:
	aT = 134217728
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(aU) < uint64(aT) {
		goto am
	}
	D = 0
an:
	aV = 1048576
	if uint64(aV) < uint64(D) {
		goto ao
	}
	aW = aV
ap:
	if uint64(D) < uint64(ab) {
		goto aq
	}
	aX = ab
ar:
	if aP < aX {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, aP)
	a = m.M
as:
	if uint32(s) < 8193 {
		goto at
	}
	dF = Fn2025(m, s, bt)
	a = m.M
	bv = dF
	goto q
ai:
	aa = aQ
	goto aj
ak:
	aS = aa
	goto al
am:
	D = int64(uint64(aT-aU) >> 2)
	goto an
ao:
	aW = D
	goto ap
aq:
	aX = aW
	goto ar
at:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[118]))))
	dG = Fn2023(m, am)
	a = m.M
	if dG == 0 {
		goto af
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[2]))))
	an = am * 12
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(dH) <= uint32(I) {
		s = bu
		goto p
	}
	goto ag
B:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn575(m, b+320, b+224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto C
D:
	if !(85 <= uint32(t)) {
		u = 2
		goto d
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto d
	}
	if t == 90 {
		goto au
	}
	bE = 8
av:
	if t == 89 {
		goto aw
	}
	bF = bE
ax:
	u = bF
	goto d
au:
	bE = 4
	goto av
aw:
	bF = 2
	goto ax
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ay
	}
	bG = 2147483647
az:
	if base.F64_ne(o, o) != 0 {
		goto aA
	}
	bH = bG
aB:
	av = bH
	goto F
E:
	if au*u+N <= O {
		bI = au
		goto G
	}
	c = V
	goto b
ay:
	bG = -2147483648
	goto az
aA:
	bH = 0
	goto aB
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aC
	}
	bJ = 2147483647
aD:
	if base.F64_ne(c, c) != 0 {
		goto aE
	}
	bK = bJ
aF:
	v = bK
	goto j
aC:
	bJ = -2147483648
	goto aD
aE:
	bK = 0
	goto aF
f:
	S = d + y
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if v < 1 {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW|128 != 195 {
		goto aH
	}
	T = 0
	aE = float64(0)
aI:
	if bW != 195 {
		goto aJ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if ej <= T {
		B = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j+T)+4)))
	p = base.F64_convert_i32_u(ek)
aK:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		B = p
		goto g
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		B = p
		goto g
	}
	aB = base.I32_trunc_sat_f64_s(p)
aL:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB == 34 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(S+z)+4)) = uint8(aB)
	bZ = -1
	if bZ < z {
		goto aN
	}
	b0 = bZ
aO:
	cd = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	ce = T + 1
	if ce != v {
		T = ce
		aE = base.F64_add(aE, float64(1))
		goto aI
	}
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(y)
	bh = 4676097608605761536
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	Fn896(m, b+288, b+176, b+160)
	a = m.M
	ey = *(*float64)(unsafe.Add(a, uint32(b)+288))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4676099807629017088
	if bi&4294967167 == 67 {
		goto aQ
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	Fn575(m, b+320, b+144)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
aQ:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	Fn896(m, b+320, b+128, b+112)
	a = m.M
	ez = *(*float64)(unsafe.Add(a, uint32(b)+320))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ez
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	if bj&4294967167 == 67 {
		goto aR
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn575(m, b+320, b+96)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
aR:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if c5&4294967167 == 67 {
		goto aS
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	Fn575(m, b+304, b+80)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
aS:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	Fn896(m, b+272, b+64, b+48)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	dc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4676100907140644864
	if bk&4294967167 == 67 {
		goto aT
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	Fn575(m, b+304, b+32)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
aT:
	df = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	Fn896(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 336
	return
H:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bM+13)>>3))+uint32(_consts[118]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[2]))))
	ay = bR * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	if uint32(d5) <= uint32(Q) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3]))) = Q + bS
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	d7 = 195
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(Q)>>4)))) = uint8(d7)
	y = Q
	goto f
aV:
	y = bQ
	goto f
aW:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = d2
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	cH = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cH) >> 20)
	d3 = *(*int32)(unsafe.Add(a, _consts[121]))
	d4 = Fn1975(m, d3, 33561946, k)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3]))) = P + bP
	d0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(P)>>4)))) = uint8(bO)
	bQ = P
	goto r
I:
	dW = 0
	cD = *(*int64)(unsafe.Add(a, _consts[122]))
	cE = *(*int64)(unsafe.Add(a, _consts[123]))
	aY = cD + cE
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	cF = *(*int64)(unsafe.Add(a, _consts[125]))
	if cF < 51 {
		ae = ac
		goto aY
	}
	cG = *(*int64)(unsafe.Add(a, _consts[126]))
	aZ = cG << 1
	a0 = 134217728
	if aZ < a0 {
		goto aZ
	}
	ad = a0
a0:
	if ac < ad {
		goto a1
	}
	a1 = ac
a2:
	ae = a1
aY:
	a2 = 134217728
	a3 = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(a3) < uint64(a2) {
		goto a3
	}
	E = 0
a4:
	a4 = 1048576
	if uint64(a4) < uint64(E) {
		goto a5
	}
	a5 = a4
a6:
	if uint64(E) < uint64(ae) {
		goto a7
	}
	a6 = ae
a8:
	if aY < a6 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, aY)
	a = m.M
a9:
	if uint32(w) < 8193 {
		goto ba
	}
	dX = Fn2025(m, w, bO)
	a = m.M
	bQ = dX
	goto r
aZ:
	ad = aZ
	goto a0
a1:
	a1 = ad
	goto a2
a3:
	E = int64(uint64(a2-a3) >> 2)
	goto a4
a5:
	a5 = E
	goto a6
a7:
	a6 = a5
	goto a8
ba:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[118]))))
	dY = Fn2023(m, aw)
	a = m.M
	if dY == 0 {
		goto aW
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[2]))))
	ax = aw * 12
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	if uint32(dZ) <= uint32(P) {
		w = bP
		goto m
	}
	goto aX
aU:
	bT = 195
	d8 = m.G0
	l = d8 - 32
	m.G0 = l
	x = bS
s:
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d9 != 0 {
		goto bb
	}
	Fn2005(m)
	a = m.M
	goto s
bc:
	y = bV
	goto f
bd:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = eg
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	cM = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cM) >> 20)
	eh = *(*int32)(unsafe.Add(a, _consts[121]))
	ei = Fn1975(m, eh, 33561946, l)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3]))) = R + bU
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(R)>>4)))) = uint8(bT)
	bV = R
	goto t
bb:
	ea = 0
	cI = *(*int64)(unsafe.Add(a, _consts[122]))
	cJ = *(*int64)(unsafe.Add(a, _consts[123]))
	a7 = cI + cJ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	cK = *(*int64)(unsafe.Add(a, _consts[125]))
	if cK < 51 {
		ah = af
		goto bf
	}
	cL = *(*int64)(unsafe.Add(a, _consts[126]))
	a8 = cL << 1
	a9 = 134217728
	if a8 < a9 {
		goto bg
	}
	ag = a9
bh:
	if af < ag {
		goto bi
	}
	ba = af
bj:
	ah = ba
bf:
	bb = 134217728
	bc = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(bc) < uint64(bb) {
		goto bk
	}
	F = 0
bl:
	bd = 1048576
	if uint64(bd) < uint64(F) {
		goto bm
	}
	be = bd
bn:
	if uint64(F) < uint64(ah) {
		goto bo
	}
	bf = ah
bp:
	if a7 < bf {
		goto bq
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, a7)
	a = m.M
bq:
	if uint32(x) < 8193 {
		goto br
	}
	eb = Fn2025(m, x, bT)
	a = m.M
	bV = eb
	goto t
bg:
	ag = a8
	goto bh
bi:
	ba = ag
	goto bj
bk:
	F = int64(uint64(bb-bc) >> 2)
	goto bl
bm:
	be = F
	goto bn
bo:
	bf = be
	goto bp
br:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[118]))))
	ec = Fn2023(m, az)
	a = m.M
	if ec == 0 {
		goto bd
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[2]))))
	aA = az * 12
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	if uint32(ed) <= uint32(R) {
		x = bU
		goto s
	}
	goto be
aH:
	Fn2001(m, 42, 42584)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bs
	}
	bX = 2147483647
bt:
	if base.F64_ne(B, B) != 0 {
		goto bu
	}
	bY = bX
bv:
	aB = bY
	goto aL
aJ:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn576(m, b+320, b+208, b+192)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+320))
	p = ex
	goto aK
bs:
	bX = -2147483648
	goto bt
bu:
	bY = 0
	goto bv
aM:
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	if A < 1 {
		goto u
	}
	b1 = z + y
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto bw
	}
	aC = b2
bx:
	if A == 1 {
		b8 = aC
		b9 = 42656
		goto by
	}
	n = aC
	U = 0
bz:
	b3 = d + U
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(em)
	b4 = n + 1
	if b4 < n {
		goto bA
	}
	b5 = b4
bB:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+b5)+4)) = uint8(en)
	b6 = n + 2
	if b6 < n {
		goto bC
	}
	aD = b6
bD:
	b7 = U + 2
	if A&2147483646 != b7 {
		n = aD
		U = b7
		goto bz
	}
	if A&1 == 0 {
		goto u
	}
	b8 = aD
	b9 = U + 42658
by:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d+b9)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d+b8)+4)) = uint8(eo)
u:
	ca = A + z
	cb = 0
	if cb < ca {
		goto bE
	}
	cc = cb
bF:
	cd = cc
	goto aP
aN:
	b0 = z
	goto aO
bw:
	aC = b1
	goto bx
bA:
	b5 = 2147483647
	goto bB
bC:
	aD = 2147483647
	goto bD
bE:
	cc = ca
	goto bF
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, a9, ba, bb, bc, S, T, bd, be, U, V, bf, bg, W, bh, bi int64
	var B, X, Y, bj, bk, bl, bm, Z, aa, bn, bo, ab, bp, bq, C, ac int64
	var ad, br, bs, ae, af, bt, bu, ag, ah, bv, bw, bx, by, ai, aj, bz int64
	var bA, ak, bB, bC, D, al, am, bD, bE, an, ao, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4 int64
	var b5, b, b6, b7, b8, ap, aq, ar, E, b9, ca, cb, r, F, cc, cd int32
	var as, at, au, G, ce, cf, cg, s, H, ch, av, aw, ax, ci, ay, az int32
	var aA, cj, ck, aB, aC, aD, I, cl, cm, cn, t, J, co, cp, aE, aF int32
	var u, cq, cr, cs, aG, v, aH, aI, aJ, aK, ct, aL, w, cu, x, aM int32
	var cv, y, aN, o, aO, aP, p, K, cw, L, N, cx, aQ, aR, aS, cy int32
	var aT, aU, cz, cA int32
	var h, cB, i, aV, aW, aX, aY, O, j, aZ, a0, a1, a2, P, k, l float64
	var n, a3, a4, a5, a6, Q, f, cC, d, cD, cE, cF, g, cG, cH, z float64
	var A, e, a7, R, a8, c float64
	q = 0
	b5 = m.G0
	b = b5 - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	Fn616(m, b+720, b+528, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	h = float64(0)
	cB = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(cB, h) != 0 {
		c = h
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	T = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	Fn671(m, b+752, b+496, b+480, 378559351)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	Fn613(m, b+720, b+464, b+448)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ar = base.I32_trunc_sat_f64_s(i)
w:
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(W+-1) {
		goto x
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aW = float64(0)
	F = base.F64_gt(aV, aW) | base.F64_lt(aV, aW) ^ 1
i:
	if F == 0 {
		goto y
	}
	if ar&1 != 0 {
		c = h
		goto b
	}
y:
	X = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn671(m, b+720, b+416, b+400, -2091850227)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bm
	Z = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	Fn613(m, b+720, b+384, b+368)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto j
	}
	au = base.I32_trunc_sat_f64_s(j)
z:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ab+-1) {
		goto A
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a0 = float64(0)
	H = base.F64_gt(aZ, a0) | base.F64_lt(aZ, a0) ^ 1
k:
	if H == 0 {
		goto B
	}
	if au&1 != 0 {
		c = h
		goto b
	}
B:
	ac = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn613(m, b+720, b+336, b+320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ax = base.I32_trunc_sat_f64_s(k)
C:
	ae = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn613(m, b+624, b+304, b+288)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aA = base.I32_trunc_sat_f64_s(l)
D:
	if aA|ax != 0 {
		c = h
		goto b
	}
	ag = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn671(m, b+720, b+272, b+256, 1217607948)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	ai = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn613(m, b+720, b+240, b+224)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aD = base.I32_trunc_sat_f64_s(n)
E:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ak+-1) {
		goto F
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a4 = float64(0)
	J = base.F64_gt(a3, a4) | base.F64_lt(a3, a4) ^ 1
o:
	if J == 0 {
		goto G
	}
	if aD&1 != 0 {
		c = h
		goto b
	}
G:
	al = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn613(m, b+720, b+192, b+176)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	f = float64(1)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(cC, float64(0)) != 0 {
		c = f
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	ao = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn671(m, b+736, b+160, b+144, 344506837)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+760))
	switch aE + -72 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto I
	case 9:
		goto J
	default:
	}
	if aE == 0 {
		goto K
	}
I:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	Fn659(m, b+720, b+32, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 768
	return
a:
	return
K:
	Fn2001(m, 42, 46088)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(i, float64(0)) != 0 {
		goto L
	}
	ap = 2147483647
M:
	if base.F64_ne(i, i) != 0 {
		goto N
	}
	aq = ap
O:
	ar = aq
	goto w
L:
	ap = -2147483648
	goto M
N:
	aq = 0
	goto O
x:
	if base.B2i32(W == 0) != 0 {
		F = 1
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	E = b + 432
	B = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if B != 1 {
		goto P
	}
	aX = *(*float64)(unsafe.Add(a, uint32(E)))
	aY = float64(0)
	r = base.F64_gt(aX, aY) | base.F64_lt(aX, aY)
d:
	F = base.B2i32(r == 0)
	goto i
P:
	O = *(*float64)(unsafe.Add(a, uint32(E)))
	if B&-129 == 67 {
		b9 = 0
		ca = *(*int32)(unsafe.Add(a, _consts[0]))
		cb = *(*int32)(unsafe.Add(a, uint32(ca+base.I32_trunc_sat_f64_u(O))))
		r = base.B2i32(cb != b9)
		goto d
	}
	if B == 4 {
		r = base.F64_ne(O, float64(0))
		goto d
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto d
j:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Q
	}
	as = 2147483647
R:
	if base.F64_ne(j, j) != 0 {
		goto S
	}
	at = as
T:
	au = at
	goto z
Q:
	as = -2147483648
	goto R
S:
	at = 0
	goto T
A:
	if base.B2i32(ab == 0) != 0 {
		H = 1
		goto k
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	G = b + 352
	C = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if C != 1 {
		goto U
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(G)))
	a2 = float64(0)
	s = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
e:
	H = base.B2i32(s == 0)
	goto k
U:
	P = *(*float64)(unsafe.Add(a, uint32(G)))
	if C&-129 == 67 {
		ce = 0
		cf = *(*int32)(unsafe.Add(a, _consts[0]))
		cg = *(*int32)(unsafe.Add(a, uint32(cf+base.I32_trunc_sat_f64_u(P))))
		s = base.B2i32(cg != ce)
		goto e
	}
	if C == 4 {
		s = base.F64_ne(P, float64(0))
		goto e
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto e
l:
	if base.F64_lt(k, float64(0)) != 0 {
		goto V
	}
	av = 2147483647
W:
	if base.F64_ne(k, k) != 0 {
		goto X
	}
	aw = av
Y:
	ax = aw
	goto C
V:
	av = -2147483648
	goto W
X:
	aw = 0
	goto Y
m:
	if base.F64_lt(l, float64(0)) != 0 {
		goto Z
	}
	ay = 2147483647
aa:
	if base.F64_ne(l, l) != 0 {
		goto ab
	}
	az = ay
ac:
	aA = az
	goto D
Z:
	ay = -2147483648
	goto aa
ab:
	az = 0
	goto ac
n:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	aB = 2147483647
ae:
	if base.F64_ne(n, n) != 0 {
		goto af
	}
	aC = aB
ag:
	aD = aC
	goto E
ad:
	aB = -2147483648
	goto ae
af:
	aC = 0
	goto ag
F:
	if base.B2i32(ak == 0) != 0 {
		J = 1
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	I = b + 208
	D = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if D != 1 {
		goto ah
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(I)))
	a6 = float64(0)
	t = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
f:
	J = base.B2i32(t == 0)
	goto o
ah:
	Q = *(*float64)(unsafe.Add(a, uint32(I)))
	if D&-129 == 67 {
		cl = 0
		cm = *(*int32)(unsafe.Add(a, _consts[0]))
		cn = *(*int32)(unsafe.Add(a, uint32(cm+base.I32_trunc_sat_f64_u(Q))))
		t = base.B2i32(cn != cl)
		goto f
	}
	if D == 4 {
		t = base.F64_ne(Q, float64(0))
		goto f
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto f
J:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bR != 1 {
		goto ai
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+736))
	g = cE
aj:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	v = base.I32_trunc_sat_f64_u(d)
ak:
	if base.F64_ne(d, base.F64_convert_i32_u(v)) != 0 {
		c = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aI = aH + base.I32_trunc_sat_f64_u(cG)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		aS = aJ
		goto al
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	aK = b + 112
	ct = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(aK)))
	w = aL + base.I32_trunc_sat_f64_u(cH)
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aM = cu - x + aL
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cv&2147483647 == 2147483646 {
		aQ = ct
		goto q
	}
	z = float64(0)
	y = *(*int32)(unsafe.Add(a, uint32(aM+-4)))
	if y < 0 {
		e = z
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if -1 < aN {
		N = aN
		goto r
	}
	bY = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	o = base.I32_wrap_i64(bY)
	if 83 <= o {
		goto am
	}
	p = 1
g:
	K = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < K {
		goto an
	}
	if y < x {
		e = z
		goto c
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(p)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(A)
ao:
	if L < 0 {
		e = z
		goto c
	}
	N = L
r:
	e = base.F64_convert_i32_u(N)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aR = base.I32_trunc_sat_f64_s(e)
ap:
	aS = aR
al:
	if uint32(aS) <= uint32(v) {
		c = f
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ar:
	*(*uint8)(unsafe.Add(a, uint32(aH+cy+v)+4)) = uint8(aU)
	c = f
	goto b
H:
	cD = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	u = base.I32_trunc_sat_f64_u(d)
as:
	if 2147483646 < uint32(u) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(u)) != 0 {
		goto v
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn2077(m, base.I32_trunc_sat_f64_u(cD), u, b+48)
	a = m.M
	c = f
	goto b
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto at
	}
	aF = 0
au:
	u = aF
	goto as
at:
	aF = -1
	goto au
v:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	Fn659(m, b+720, b+96, b+80, b+64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = f
	goto b
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if cr != 1 {
		goto av
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
aw:
	cF = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = cF
	goto aj
av:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	Fn749(m, b+720, b+128)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aw
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ax
	}
	aG = 0
ay:
	v = aG
	goto ak
ax:
	aG = -1
	goto ay
q:
	aR = aQ
	goto ap
am:
	if !(85 <= uint32(o)) {
		p = 2
		goto g
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto g
	}
	if o == 90 {
		goto az
	}
	aO = 8
aA:
	if o == 89 {
		goto aB
	}
	aP = aO
aC:
	p = aP
	goto g
az:
	aO = 4
	goto aA
aB:
	aP = 2
	goto aC
s:
	cw = Fn1990(m, A)
	a = m.M
	L = cw
	goto ao
an:
	if K*p+x <= y {
		N = K
		goto r
	}
	e = z
	goto c
t:
	cx = Fn1990(m, e)
	a = m.M
	aQ = cx
	goto q
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aT = 0
		goto aD
	}
	a7 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), a7)), g)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aE
	}
	a8 = R
aF:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
aD:
	aU = aT
	goto ar
aE:
	a8 = base.F64_add(R, a7)
	goto aF
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, aW, aX, aY, aZ, a0, Q, R, S, T, U, p, V, W, a1, a2 int64
	var a3, a4, X, Y, a5, a6, Z, aa, a7, a8, a9, ba, ab, bb, ac, ad int64
	var ae, bc, bd, af, ag, be, bf, ah, bg, bh, bi, h, bj, bk, i, ai int64
	var aj, bl, bm, w, bn, ak, j, al, bo, bp, bq, br, bs, bt, bu, bv int64
	var am, an, bw, bx, by, bz, ao, bA, bB, x, ap, aq, bC, bD, bE, bF int64
	var bG, bH, ar, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, b, bV, as, at, au, y, q, bW, bX, bY, z, bZ, b0, b1, av int32
	var b2, A, aw, ax, b3, l, B, ay, b4, b5, b6, b7, az, aA, C, r int32
	var b8, b9, ca, cb, n, cc, aB, s, aC, cd, D, ce, cf, aD, d, aE int32
	var cg, ch, E, F, G, aF, k, f, aG, ci, cj, aH, ck, cl, cm, cn int32
	var aI, H, co, cp, cq, t, cr, cs, c, aJ, I, ct, cu, cv, cw, cx int32
	var cy, cz, J, cA, cB, cC, u, cD, K, aK, cE, o, aL, aM, v, L int32
	var cF int32
	var aN, cG, g, cH, cI, cJ, cK, cL, aO, aP, aQ, aR, N, cM, aS, aT float64
	var aU, aV, O, cN, cO, P float64
	_, _, _ = ce, cr, cw
	e = 0
	bU = m.G0
	b = bU - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	bV = 1
	as = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	at = 41
	au = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(bV)%32))+uint32(_consts[2]))))
	y = as * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(bW) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = q + au
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(q)>>4)))) = uint8(at)
	z = q
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 41
	aN = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aN
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bZ != 0 {
		goto o
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cG) != 0 {
		goto o
	}
	p = -2251799813685248
e:
	b3 = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(l+z))) = p
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if B&-129 == 67 {
		goto c
	}
	if B < 6 {
		goto c
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l5)))
	ay = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cH) != ay) == ay {
		goto c
	}
	V = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	Fn613(m, b+640, b+400, b+384)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(cI, float64(0)) != 0 {
		goto c
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	Fn662(m, l0, b+368)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Fn671(m, b+576, b+352, b+336, 1689480292)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	aa = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	Fn955(m, b+640, b+320, b+304, b+288, 10)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[2]))))
	C = az * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(b8) <= uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = r + aA
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ca = 72
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(r)>>4)))) = uint8(ca)
	n = r
w:
	cc = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	s = aB + n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	aC = n + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(n)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = ab & 4294967295
	if ae == ad {
		E = b3
		goto x
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	Fn703(m, b+640, b+272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	D = b + 256
	ce = 0
	cf = m.G0
	aD = 48
	d = cf - aD
	m.G0 = d
	cJ = *(*float64)(unsafe.Add(a, uint32(D)))
	be = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bf
	aE = base.I32_trunc_sat_f64_u(cJ)
	Fn2077(m, aE, 4, d+16)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, _consts[34]))
	ch = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(cg - ch)
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn2077(m, aE, 5, d)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[131])) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[132])) = bi
	m.G0 = d + aD
	cK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	E = base.I32_trunc_sat_f64_u(cK)
x:
	F = l + E
	cL = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = l + base.I32_trunc_sat_f64_u(cL)
	aF = 0
	k = aF
	f = aF
p:
	if ae != 72 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if aG <= f {
		goto f
	}
	if uint32(aG) <= uint32(f) {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ci) <= uint32(f) {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+cj+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
h:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	o = f + 1
i:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	P = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	aL = k + 1
	if -1 < k {
		v = k
		goto A
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto B
	}
	aM = 0
C:
	v = aM
A:
	if aL < k {
		goto D
	}
	L = aL
E:
	if 2147483646 < uint32(v) {
		goto q
	}
	if base.F64_ne(P, base.F64_convert_i32_u(v)) != 0 {
		goto q
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn2077(m, n, v, b)
	a = m.M
	k = L
	f = o
	goto p
t:
	bY = Fn2003(m, au, at)
	a = m.M
	z = bY
	goto u
o:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aW&4294967167 != 67 {
		goto F
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
G:
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	R = Q + -1
	if 3 < uint64(R) {
		goto j
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto H
	}
	S = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(S) {
		goto I
	}
	T = S
J:
	p = T
	goto e
F:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	Fn575(m, b+512, b+416)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		goto G
	}
a:
	return
j:
	p = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto e
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
K:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
L:
	p = base.I64_extend_i32_u(ax) | -2212217395085312
	goto e
I:
	T = 9221120237041090560
	goto J
r:
	b1 = 0
	av = Fn1981(m, b1, 4)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = av + b2
	U = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(U) < 4294967296 {
		goto M
	}
	aw = 2
N:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aw
	ax = av
	goto L
M:
	aw = 1
	goto N
v:
	cb = Fn2003(m, aA, 72)
	a = m.M
	n = cb
	goto w
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	goto h
f:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bn != 0 {
		goto O
	}
	if E == 0 {
		goto P
	}
O:
	cr = 0
	cs = m.G0
	c = cs - 16
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, _consts[132]))
	I = aJ + base.I32_trunc_sat_f64_u(cM)
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(ct) < 5 {
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 4 < uint32(cu) {
		goto R
	}
Q:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
d:
	cw = 0
	bo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[131])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[132])) = bp
	m.G0 = c + 16
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	Fn850(m, b+640, b+208)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
P:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	Fn662(m, b+640, b+192)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	am = 4674186657396686848
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn955(m, b+640, b+176, b+160, b+144, 10)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = aN
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ao+-1) {
		goto S
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto s
	}
b:
	m.G0 = b + 656
	return
y:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	Fn1135(m, b+528, b+240)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cl) < 3 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cm) <= 2 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+cn)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(aj+-1) {
		goto U
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		o = f
		goto i
	}
	goto f
z:
	if h&4398046511104 != 0 {
		aH = b + 640
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	goto l
T:
	if i&4398046511104 != 0 {
		aI = b + 448
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
U:
	if aj == 0 {
		o = f
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	H = b + 224
	w = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if w != 1 {
		goto V
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(H)))
	aR = float64(0)
	t = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR)
m:
	if t == 0 {
		o = f
		goto i
	}
	goto f
V:
	N = *(*float64)(unsafe.Add(a, uint32(H)))
	if w&-129 == 67 {
		co = 0
		cp = *(*int32)(unsafe.Add(a, _consts[0]))
		cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(cq != co)
		goto m
	}
	if w == 4 {
		t = base.F64_ne(N, float64(0))
		goto m
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto m
R:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aJ+cv)+32))
	if j == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
		*(*int64)(unsafe.Add(a, uint32(c))) = al
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn1982(m, c, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
s:
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cN) == 62288 {
		goto b
	}
	ap = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn671(m, b+640, b+112, b+96, 132808088)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if K&-129 == 67 {
		goto b
	}
	if K < 6 {
		goto b
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aK = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cO) != aK) == aK {
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn681(m, b+608, b+80, b+64)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
S:
	if ao == 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	J = b + 128
	x = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if x != 1 {
		goto W
	}
	aU = *(*float64)(unsafe.Add(a, uint32(J)))
	aV = float64(0)
	u = base.F64_gt(aU, aV) | base.F64_lt(aU, aV)
n:
	if u == 0 {
		goto b
	}
	goto s
W:
	O = *(*float64)(unsafe.Add(a, uint32(J)))
	if x&-129 == 67 {
		cA = 0
		cB = *(*int32)(unsafe.Add(a, _consts[0]))
		cC = *(*int32)(unsafe.Add(a, uint32(cB+base.I32_trunc_sat_f64_u(O))))
		u = base.B2i32(cC != cA)
		goto n
	}
	if x == 4 {
		u = base.F64_ne(O, float64(0))
		goto n
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto n
B:
	aM = -1
	goto C
D:
	L = 2147483647
	goto E
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn659(m, b+640, b+48, b+32, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	k = L
	f = o
	goto p
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b8, b9, b, q, ca, cb, aG, O, cc, cd, ce, r, cf, P, aH, cg int32
	var ch, aI, aJ, aK, aL, ci, aM, s, cj, t, u, aN, l, aO, aP, n int32
	var Q, ck, R, S, cl, aQ, aR, T, cm, cn, co, v, cp, U, aS, cq int32
	var w, aT, d, e, aU, aV, cr, aW, aX, V, x, cs, ct, cu, cv, f int32
	var aY, aZ, W, X, y, z, A, cw, a0, cx, a1, cy, cz, Y, Z, a2 int32
	var aa, ab, a3, cA, a4, ac, cB, cC, cD, B, cE, ad, a5, cF, a6, a7 int32
	var g, a8, cG, h, o, cH, cI, cJ, ae, cK, a9, af, C, cL, cM, ba int32
	var cN, cO, cP, cQ, bb, bc, ag, D, cR, cS, cT, bd, cU, i, p, cV int32
	var cW, cX, ah, cY, be, ai, E, cZ, c0, bf, c1, c2, c3, c4, F, aj int32
	var c5, c6, c7, G, c8, ak, bg, c9 int32
	var al, H, da, am, an, bh, j, bi, db, I, bj, dc, dd, bk, de, df int64
	var dg, ao, bl, dh, di, ap, bm, bn, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, aq, dv, dw, dx, bo, dy, dz, ar, bp, bq, dA, dB int64
	var dC, dD, dE, dF, dG, dH, br, dI, dJ, as, bs, bt, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, bu, at, dS, dT, bv, bw, au, bx, av, by, bz, J int64
	var bA, bB, bC, dU, dV, dW, bD, aw, dX, dY, bE, bF, ax, bG, ay, bH int64
	var bI, K, bJ, bK, bL, dZ, bM, d0, d1, az, bN, bO, d2, d3, d4, d5 int64
	var d6, d7 int64
	var d8, d9, ea, eb, aA, bP, bQ, bR, bS, aB, ec, ed, ee, ef, aC, L float64
	var eg, N, c, bT, k, bU, bV, bW, bX, aD, eh, ei, ej, bY, bZ, b0 float64
	var b1, b2, aE, ek, el, b3, b4, b5, b6, b7, aF, em, en float64
	_, _, _, _, _, _ = cI, cN, cQ, cW, c1, c4
	b8 = 0
	al = 0
	b9 = m.G0
	b = b9 - 576
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ca = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(d8))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(ca)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	da = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	cb = Fn2104(m, b+432, b+416)
	a = m.M
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if cb != 1 {
		goto H
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am != 0 {
		goto n
	}
	if an&4294967295 != 5 {
		goto n
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bh
	j = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(d9))))
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
o:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	db = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	if base.I32_wrap_i64(bi) != 0 {
		goto p
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(ea) != 0 {
		goto p
	}
	ao = 195
	aA = float64(5208)
J:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bl+-1) {
		goto K
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
g:
	m.G0 = b + 576
	return
r:
	if uint32(g) < 8193 {
		goto L
	}
	a8 = 67
	cG = m.G0
	h = cG - 32
	m.G0 = h
	o = g
s:
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if cH != 0 {
		goto M
	}
	Fn2005(m)
	a = m.M
	goto s
t:
	if base.F64_lt(k, float64(0)) != 0 {
		goto N
	}
	a6 = 2147483647
O:
	if base.F64_ne(k, k) != 0 {
		goto P
	}
	a7 = a6
Q:
	g = a7
	goto r
u:
	aT = b + 560
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+w)))
	aU = e << 1
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto R
	}
	cr = Fn2003(m, aV, 67)
	a = m.M
	f = cr
v:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto w
	}
	aY = e & 3
	if uint32(e) < 4 {
		Z = 0
		goto S
	}
	aZ = 0
	W = f
	X = w
T:
	y = d + W
	z = 4
	A = d + X
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cw)
	a0 = 6
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+a0))) = uint16(cx)
	a1 = 8
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(A+a0))))
	*(*uint16)(unsafe.Add(a, uint32(y+a1))) = uint16(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cz)
	Y = aZ + z
	if e&-4 != Y {
		aZ = Y
		W = W + a1
		X = X + z
		goto T
	}
	if aY == 0 {
		goto w
	}
	Z = Y
S:
	a2 = 4
	aa = Z + w + d + a2
	ab = f + Z<<1 + d + a2
	a3 = aY
U:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cA)
	a4 = a3 + -1
	if a4 != 0 {
		aa = aa + 1
		ab = ab + 2
		a3 = a4
		goto U
	}
w:
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_convert_i32_u(f)
	ej = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bY = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ej))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(br+-1) {
		goto V
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto x
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	goto g
y:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bo+-1) {
		goto W
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto z
	}
d:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	goto g
H:
	if am != 0 {
		w = b8
		goto u
	}
	goto y
n:
	if an&4294967167 != 67 {
		goto X
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = an
	aC = ee
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aC
	if am == 0 {
		goto y
	}
	aI = base.I32_trunc_sat_f64_u(aC)
	if base.I32_wrap_i64(aq) == 195 {
		w = aI
		goto u
	}
	aJ = q + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != -1 {
		aR = aK
		goto Z
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	aL = b + 384
	L = float64(0)
	ci = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(aL)))
	s = aM + base.I32_trunc_sat_f64_u(eg)
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(aM+(cj-t)+-4)))
	if u < ci {
		c = L
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < aN {
		S = aN
		goto A
	}
	dx = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	l = base.I32_wrap_i64(dx)
	if 83 <= l {
		goto aa
	}
	n = 1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < Q {
		goto ab
	}
	if u < t {
		c = L
		goto f
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(n)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto B
	}
	R = base.I32_trunc_sat_f64_s(N)
ac:
	if R < 0 {
		c = L
		goto f
	}
	S = R
A:
	c = base.F64_convert_i32_u(S)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aQ = base.I32_trunc_sat_f64_s(c)
ad:
	aR = aQ
Z:
	bT = base.F64_convert_i32_s(aR)
	k = base.F64_add(base.F64_add(bT, bT), float64(4))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(k)
	goto r
I:
	if j&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
p:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	bj = 4662465863444594688
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	dc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	Fn896(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bk = 4662483455630639104
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	de = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	Fn896(m, b+448, b+96, b+80)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+456))
	eb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ao = dg
	aA = eb
	goto J
q:
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ec) == 62424 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aA
	bm = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn671(m, b+560, b+48, b+32, 132808088)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if P&-129 == 67 {
		goto b
	}
	if P < 6 {
		goto b
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aH = 0
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ed) != aH) == aH {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn681(m, b+528, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
K:
	if bl == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	O = b + 64
	ap = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ap != 1 {
		goto ae
	}
	bR = *(*float64)(unsafe.Add(a, uint32(O)))
	bS = float64(0)
	r = base.F64_gt(bR, bS) | base.F64_lt(bR, bS)
i:
	if r == 0 {
		goto b
	}
	goto q
ae:
	aB = *(*float64)(unsafe.Add(a, uint32(O)))
	if ap&-129 == 67 {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[0]))
		ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(aB))))
		r = base.B2i32(ce != cc)
		goto i
	}
	if ap == 4 {
		r = base.F64_ne(aB, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto i
a:
	return
X:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp&4294967167 != 67 {
		goto af
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dr
ag:
	du = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aq = du
	aC = ef
	goto Y
af:
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	Fn575(m, b+560, b+400)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ag
aa:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto ah
	}
	aO = 8
ai:
	if l == 89 {
		goto aj
	}
	aP = aO
ak:
	n = aP
	goto h
ah:
	aO = 4
	goto ai
aj:
	aP = 2
	goto ak
B:
	ck = Fn1990(m, N)
	a = m.M
	R = ck
	goto ac
ab:
	if Q*n+t <= u {
		S = Q
		goto A
	}
	c = L
	goto f
C:
	cl = Fn1990(m, c)
	a = m.M
	aQ = cl
	goto ad
z:
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eh) == 62424 {
		goto d
	}
	bp = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn671(m, b+560, b+192, b+176, 132808088)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if U&-129 == 67 {
		goto d
	}
	if U < 6 {
		goto d
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aS = 0
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ei) != aS) == aS {
		goto d
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dF
	Fn681(m, b+528, b+160, b+144)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto d
W:
	if bo == 0 {
		goto d
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	T = b + 208
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ar != 1 {
		goto al
	}
	bW = *(*float64)(unsafe.Add(a, uint32(T)))
	bX = float64(0)
	v = base.F64_gt(bW, bX) | base.F64_lt(bW, bX)
j:
	if v == 0 {
		goto d
	}
	goto z
al:
	aD = *(*float64)(unsafe.Add(a, uint32(T)))
	if ar&-129 == 67 {
		cm = 0
		cn = *(*int32)(unsafe.Add(a, _consts[0]))
		co = *(*int32)(unsafe.Add(a, uint32(cn+base.I32_trunc_sat_f64_u(aD))))
		v = base.B2i32(co != cm)
		goto j
	}
	if ar == 4 {
		v = base.F64_ne(aD, float64(0))
		goto j
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto j
R:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[118]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[2]))))
	V = aW * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if !(uint32(cs) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = x + aX
		ct = *(*int32)(unsafe.Add(a, _consts[5]))
		cu = 67
		*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(x)>>4)))) = uint8(cu)
		f = x
		goto v
	}
	cv = Fn2003(m, aX, 67)
	a = m.M
	f = cv
	goto v
x:
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ek) == 62424 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bY
	bs = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	Fn671(m, b+560, b+272, b+256, 132808088)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ad&-129 == 67 {
		goto c
	}
	if ad < 6 {
		goto c
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a5 = 0
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(el) != a5) == a5 {
		goto c
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	Fn681(m, b+528, b+240, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
V:
	if br == 0 {
		goto c
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	ac = b + 288
	as = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if as != 1 {
		goto am
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(ac)))
	b2 = float64(0)
	B = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
k:
	if B == 0 {
		goto c
	}
	goto x
am:
	aE = *(*float64)(unsafe.Add(a, uint32(ac)))
	if as&-129 == 67 {
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[0]))
		cD = *(*int32)(unsafe.Add(a, uint32(cC+base.I32_trunc_sat_f64_u(aE))))
		B = base.B2i32(cD != cB)
		goto k
	}
	if as == 4 {
		B = base.F64_ne(aE, float64(0))
		goto k
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto k
N:
	a6 = -2147483648
	goto O
P:
	a7 = 0
	goto Q
l:
	if g == 0 {
		goto an
	}
	base.MemoryCopy(m, q+F, aJ, g)
an:
	b3 = base.F64_convert_i32_u(F)
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bM+-1) {
		goto ao
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto D
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = b3
	goto g
L:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[118]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[2]))))
	ag = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(cR) <= uint32(D) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = D + bc
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	cT = 67
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(D)>>4)))) = uint8(cT)
	F = D
	goto l
aq:
	F = ba
	goto l
ar:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cO
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	dU = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(dU) >> 20)
	cP = *(*int32)(unsafe.Add(a, _consts[121]))
	cQ = Fn1975(m, cP, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = C + a9
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(C)>>4)))) = uint8(a8)
	ba = C
	goto E
M:
	cI = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[122]))
	dR = *(*int64)(unsafe.Add(a, _consts[123]))
	bu = dQ + dR
	at = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	dS = *(*int64)(unsafe.Add(a, _consts[125]))
	if dS < 51 {
		av = at
		goto at
	}
	dT = *(*int64)(unsafe.Add(a, _consts[126]))
	bv = dT << 1
	bw = 134217728
	if bv < bw {
		goto au
	}
	au = bw
av:
	if at < au {
		goto aw
	}
	bx = at
ax:
	av = bx
at:
	by = 134217728
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(bz) < uint64(by) {
		goto ay
	}
	J = 0
az:
	bA = 1048576
	if uint64(bA) < uint64(J) {
		goto aA
	}
	bB = bA
aB:
	if uint64(J) < uint64(av) {
		goto aC
	}
	bC = av
aD:
	if bu < bC {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, bu)
	a = m.M
aE:
	if uint32(o) < 8193 {
		goto aF
	}
	cJ = Fn2025(m, o, a8)
	a = m.M
	ba = cJ
	goto E
au:
	au = bv
	goto av
aw:
	bx = au
	goto ax
ay:
	J = int64(uint64(by-bz) >> 2)
	goto az
aA:
	bB = J
	goto aB
aC:
	bC = bB
	goto aD
aF:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[118]))))
	cK = Fn2023(m, ae)
	a = m.M
	if cK == 0 {
		goto ar
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[2]))))
	af = ae * 12
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cL) <= uint32(C) {
		o = a9
		goto s
	}
	goto as
ap:
	bd = 67
	cU = m.G0
	i = cU - 32
	m.G0 = i
	p = bc
F:
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	if cV != 0 {
		goto aG
	}
	Fn2005(m)
	a = m.M
	goto F
aH:
	F = bf
	goto l
aI:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dZ = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dZ) >> 20)
	c3 = *(*int32)(unsafe.Add(a, _consts[121]))
	c4 = Fn1975(m, c3, 33561946, i)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = i + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3]))) = E + be
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(E)>>4)))) = uint8(bd)
	bf = E
	goto G
aG:
	cW = 0
	dV = *(*int64)(unsafe.Add(a, _consts[122]))
	dW = *(*int64)(unsafe.Add(a, _consts[123]))
	bD = dV + dW
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	dX = *(*int64)(unsafe.Add(a, _consts[125]))
	if dX < 51 {
		ay = aw
		goto aK
	}
	dY = *(*int64)(unsafe.Add(a, _consts[126]))
	bE = dY << 1
	bF = 134217728
	if bE < bF {
		goto aL
	}
	ax = bF
aM:
	if aw < ax {
		goto aN
	}
	bG = aw
aO:
	ay = bG
aK:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(bI) < uint64(bH) {
		goto aP
	}
	K = 0
aQ:
	bJ = 1048576
	if uint64(bJ) < uint64(K) {
		goto aR
	}
	bK = bJ
aS:
	if uint64(K) < uint64(ay) {
		goto aT
	}
	bL = ay
aU:
	if bD < bL {
		goto aV
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, bD)
	a = m.M
aV:
	if uint32(p) < 8193 {
		goto aW
	}
	cX = Fn2025(m, p, bd)
	a = m.M
	bf = cX
	goto G
aL:
	ax = bE
	goto aM
aN:
	bG = ax
	goto aO
aP:
	K = int64(uint64(bH-bI) >> 2)
	goto aQ
aR:
	bK = K
	goto aS
aT:
	bL = bK
	goto aU
aW:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[118]))))
	cY = Fn2023(m, ah)
	a = m.M
	if cY == 0 {
		goto aI
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[2]))))
	ai = ah * 12
	E = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if uint32(cZ) <= uint32(E) {
		p = be
		goto F
	}
	goto aJ
D:
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(em) == 62424 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b3
	bN = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	Fn671(m, b+560, b+352, b+336, 132808088)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ak&-129 == 67 {
		goto e
	}
	if ak < 6 {
		goto e
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bg = 0
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(en) != bg) == bg {
		goto e
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d7
	Fn681(m, b+528, b+320, b+304)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto e
ao:
	if bM == 0 {
		goto e
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d1
	aj = b + 368
	az = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if az != 1 {
		goto aX
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(aj)))
	b7 = float64(0)
	G = base.F64_gt(b6, b7) | base.F64_lt(b6, b7)
m:
	if G == 0 {
		goto e
	}
	goto D
aX:
	aF = *(*float64)(unsafe.Add(a, uint32(aj)))
	if az&-129 == 67 {
		c5 = 0
		c6 = *(*int32)(unsafe.Add(a, _consts[0]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6+base.I32_trunc_sat_f64_u(aF))))
		G = base.B2i32(c7 != c5)
		goto m
	}
	if az == 4 {
		G = base.F64_ne(aF, float64(0))
		goto m
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto m
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a9, b, ba, X, bb, bc, bd, be, Y, bf, bg, i, Z, aa, bh, c int32
	var ab, ac, ad, bi, bj, s, d, n, E, F, j, ae, t, af, bk, bl int32
	var ag, ah, o, G, bm, ai, bn, aj, H, I, u, ak, al, am, v, J int32
	var w, bo, an, p, ao, ap, bp, aq, ar, bq, as, K, br, bs, at, L int32
	var au, av, q, aw, bt, bu, N, O, P, bv, ax, bw, k, bx, ay, by int32
	var bz, bA, x, Q, bB, bC, az, aA, aB, aC, aD, y, bD, R, S, bE int32
	var aE, aF, bF, z, aG, bG, aH, aI, bH, aJ, aK, T, U, bI, r, aL int32
	var aM, aN, aO, aP, bJ, bK, aQ, aR, bL, aS, aT, aU, bM, bN, aV, bO int32
	var bP, bQ, bR, bS, aW, aX int32
	var bT, bU, aY, bV, bW, bX, bY, bZ, b0, b1, V, aZ, b2, f, a0, A int64
	var b3, b4, b5, b6, a1, b7, b8, a2, b9, ca, a3, cb, cc, a4, cd, ce int64
	var cf, cg, ch, a5, a6, B int64
	var ci, cj, a7, C, ck, a8, g, cl, h, l, cm, W, D, e float64
	a9 = m.G0
	b = a9 - 256
	m.G0 = b
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	X = base.I32_wrap_i64(aY)
	if X == 7 {
		goto f
	}
	if X != 33 {
		goto q
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	Fn664(m, b+224, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = bY
	a7 = ci
r:
	if base.I32_wrap_i64(V) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(C)
	Z = 2147483647
	if uint32(i) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	bh = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = f & 4294967295
	ck = *(*float64)(unsafe.Add(a, uint32(b)+208))
	A = aZ
	a8 = ck
	ab = bh
v:
	g = float64(0)
	if A == 0 {
		e = g
		goto c
	}
	ac = base.I32_trunc_sat_f64_u(a8)
	if A != 7 {
		goto w
	}
	if ac == 0 {
		e = g
		goto c
	}
w:
	ad = base.I32_wrap_i64(A)
	if ad == 7 {
		goto x
	}
	if ad == 33 {
		e = g
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	Fn662(m, b+192, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
y:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bj != 7 {
		e = g
		goto c
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(cl)
	if s == 0 {
		goto a
	}
	d = c + s
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if n != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E * 20
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = F + j
	if a0 != 5 {
		goto A
	}
	if F < 1 {
		goto a
	}
	t = j
B:
	af = c + t
	bk = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if bk != aa {
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+18))))
	if bl&255 == 5 {
		k = t
		goto d
	}
C:
	ag = t + 20
	if ag < ae {
		t = ag
		goto B
	}
a:
	aV = c + s
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if a5 == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	B = a5
	D = base.F64_convert_i32_s(bO)
E:
	aW = base.I32_trunc_sat_f64_u(D)
	if base.B2i32(B != 7)|base.B2i32(aW != 0) != 1 {
		goto F
	}
	if aW == ac {
		e = g
		goto c
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	aX = ab + 1
	if aX != 10000 {
		A = B
		a8 = D
		ab = aX
		goto v
	}
	e = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 256
	return
g:
	Fn1039(m, b+240, ba)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto s
f:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = be + base.I32_trunc_sat_f64_u(cj)
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	V = b1
	a7 = base.F64_convert_i32_s(bf)
	goto r
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	Fn662(m, b+240, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bd != 7 {
		goto g
	}
	goto f
b:
	return
t:
	aa = i
	goto u
x:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	goto y
h:
	aM = aL & 65535
	if aM != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = r * 20
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN+aO+16))))
	if aP&1 == 0 {
		aR = aP
		goto i
	}
	aS = aO + 8
	aT = aN
H:
	aU = *(*int32)(unsafe.Add(a, uint32(c+aS+aT)+4))
	if aU == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aU)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	cd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn1300(m, b+240, b+32, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	e = float64(1)
	goto c
e:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	r = U + -1
	aL = bI
	goto h
k:
	if T == 0 {
		goto a
	}
	U = T
	goto e
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	aJ = 2147483647
J:
	if base.F64_ne(l, l) != 0 {
		goto K
	}
	aK = aJ
L:
	T = aK
	goto k
z:
	if a0 != 5 {
		goto M
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ay == 0 {
		goto a
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[117]))
	bA = *(*int32)(unsafe.Add(a, uint32(c+bz+n*24)+8))
	x = c + 17 + bA
	Q = by
N:
	bB = *(*int32)(unsafe.Add(a, uint32(x+-5)))
	if bB != i {
		goto O
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bC&255 == 5 {
		r = Q
		aL = n
		goto h
	}
O:
	az = Q + 1
	if ay != az {
		x = x + 12
		Q = az
		goto N
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-bx), float64(20)), float64(1))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	T = base.I32_trunc_sat_f64_s(l)
	goto k
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&8 != 0 {
		goto P
	}
	if F < 1 {
		goto a
	}
	o = j
Q:
	G = c + o
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if bm != l3 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ai == i {
		k = o
		goto d
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(G+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	bn = Fn2093(m, b+64, b+48)
	a = m.M
	if bn != 0 {
		k = o
		goto d
	}
R:
	aj = o + 20
	if aj < ae {
		o = aj
		goto Q
	}
	goto a
P:
	if ah&32 == 0 {
		goto S
	}
	H = c + j
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	u = I & 31
	ak = int32(1) << (uint(I) % 32)
	if ak < 16 {
		v = 0
		goto m
	}
	if 15 < uint32(u) {
		goto T
	}
	h = base.F64_convert_i32_u(int32(5) << (uint(u) % 32))
U:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(h)
m:
	J = int32(int64(H) + int64(int32(20)<<(uint(I)%32)))
	if v == 0 {
		goto V
	}
	base.MemoryFill(m, J, int32(0), v)
V:
	if E < 1 {
		goto W
	}
	w = 0
X:
	bo = *(*int32)(unsafe.Add(a, uint32(H+w*20)))
	an = bo
Y:
	p = an & int32(int64(int32(2)<<(uint(u)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto Z
	}
	ao = 2
	ap = J + int32(uint32(p)>>(uint(ao)%32))*20 + p<<(uint(ao)%32)&12
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bp != 0 {
		goto o
	}
	aq = w + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	K = aq
aa:
	if K != E {
		w = K
		goto X
	}
W:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bs = br & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bs)
S:
	at = c + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	au = int32(int64(at) + int64(int32(20)<<(uint(L)%32)))
	av = l3
ab:
	q = av & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if int32(1)<<(uint(L)%32) < 32769 {
		goto ac
	}
	aw = 2
	bt = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(q)>>(uint(aw)%32))*20+q<<(uint(aw)%32)&12)))
	N = bt
ad:
	if N == 0 {
		goto a
	}
	O = j + -20 + N*20
	P = c + O
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv != l3 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ax == i {
		k = O
		goto d
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	bw = Fn2093(m, b+96, b+80)
	a = m.M
	if bw != 0 {
		k = O
		goto d
	}
ae:
	av = q + 1
	goto ab
n:
	if base.F64_lt(h, float64(0)) != 0 {
		goto af
	}
	al = 2147483647
ag:
	if base.F64_ne(h, h) != 0 {
		goto ah
	}
	am = al
ai:
	v = am
	goto m
T:
	h = base.F64_convert_i32_s(int32(10) << (uint(u) % 32))
	goto U
af:
	al = -2147483648
	goto ag
ah:
	am = 0
	goto ai
aj:
	as = w + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(as)
	K = as
	goto aa
o:
	an = p + 1
	goto Y
Z:
	ar = J + p>>3*20 + p<<1&14
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bq == 0 {
		goto aj
	}
	goto o
ac:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(au+q>>3*20+q<<1&14))))
	N = bu
	goto ad
M:
	if n == 1 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[117]))
	aB = n * 24
	aC = aA + aB
	aD = c + aC
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+6)))
	if 11 < uint32(y) {
		goto ak
	}
	if y == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	R = c + bD + 8
	S = 0
al:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == l3 {
		goto am
	}
	aE = S + 1
	if y != aE {
		R = R + 12
		S = aE
		goto al
	}
	goto a
p:
	bG = *(*int32)(unsafe.Add(a, uint32(c+aG+aB)+8))
	aH = c + bG + z*12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == i {
		U = z
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	cb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	bH = Fn2093(m, b+128, b+112)
	a = m.M
	if bH == 0 {
		goto a
	}
	U = z
	goto e
am:
	z = S + 1
	aG = aA
	goto p
ak:
	aF = Fn1188(m, aC, y, l3)
	a = m.M
	if aF == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[117]))
	z = aF
	aG = bF
	goto p
I:
	aJ = -2147483648
	goto J
K:
	aK = 0
	goto L
j:
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(cm, float64(0)) != 0 {
		e = float64(1)
		goto c
	}
	Fn2001(m, 42, 3320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = r<<3 + r&-8 + 8
	aT = bL
	goto H
i:
	if aR&8 != 0 {
		e = g
		goto c
	}
	goto j
G:
	bJ = *(*int32)(unsafe.Add(a, _consts[117]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ+aM*24)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bK+r*12+16))))
	if aQ&1 != 0 {
		goto an
	}
	aR = aQ
	goto i
D:
	bP = Fn975(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == s {
		W = float64(0)
		goto ao
	}
	bR = Fn975(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	W = base.F64_convert_i32_u(bR)
ao:
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	B = a6
	D = W
	goto E
}
func Fn910(m *base.Module, l0 int32) int32 {
	a := m.M
	var jF, b, c, c2, c3, jG, jH, c4, bp, jI, c5, h, jJ, c6, aK, bq int32
	var C, jK, jL, jM, jN, jO, jP, jQ, Z, c7, br, jR, jS, c8, c9, jT int32
	var jU, aL, jV, bs, da, db, dc, jW, jX, bt, dd, de, df, dg, aM, bu int32
	var jY, aN, jZ, dh, aO, bv, bw, di, dj, dk, j0, j1, dl, dm, dn, do int32
	var dp, j2, j3, dq, bx, dr, ds, by, j4, j5, j6, dt, du, dv, dw, j7 int32
	var j8, dx, dy, bz, dz, dA, dB, j9, ka, dC, bA, kb, dD, i, kc, dE int32
	var aP, bB, D, kd, ke, kf, kg, kh, ki, kj, aa, dF, bC, kk, kl, dG int32
	var dH, km, kn, j, ko, dI, dJ, dK, kp, dL, dM, dN, bD, kq, dO, k int32
	var kr, dP, aQ, bE, E, ks, kt, ku, kv, kw, kx, ky, ab, dQ, bF, kz int32
	var kA, dR, dS, kB, kC, kD, dT, dU, dV, kE, dW, dX, dY, bG, kF, dZ int32
	var l, kG, d0, aR, bH, F, kH, kI, kJ, kK, kL, kM, kN, ac, d1, bI int32
	var kO, kP, d2, d3, kQ, kR, kS, d4, d5, d6, kT, d7, d8, d9, bJ, kU int32
	var ea, n, kV, eb, aS, bK, G, kW, kX, kY, kZ, k0, k1, k2, ad, ec int32
	var bL, k3, k4, ed, ee, k5, k6, k7, ef, eg, eh, k8, k9, ei, ej, ek int32
	var la, lb, el, bM, lc, em, o, ld, en, aT, bN, H, le, lf, lg, lh int32
	var li, lj, lk, ae, eo, bO, ll, lm, ep, eq, ln, lo, lp, er, es, et int32
	var lq, eu, ev, ew, bP, lr, ex, p, ls, ey, aU, bQ, I, lt, lu, lv int32
	var lw, lx, ly, lz, af, ez, bR, lA, lB, eA, eB, lC, lD, lE, eC, eD int32
	var eE, lF, lG, J, eF, lH, bS, bT, eG, K, bU, eH, lI, eI, ag, eJ int32
	var eK, eL, eM, eN, eO, eP, lJ, eQ, eR, bV, eS, eT, eU, eV, eW, bW int32
	var lK, aV, aW, eX, aX, L, eY, bX, bY, eZ, e0, e1, lL, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, aY, fa, bZ, b0, b1, lM, lN, aZ, b2, lO, fb int32
	var a0, b3, b4, fc, fd, fe, lP, lQ, ff, fg, fh, fi, fj, lR, lS, fk int32
	var a1, fl, fm, b5, a2, b6, lT, lU, lV, fn, fo, fp, fq, lW, lX, fr int32
	var fs, b7, ft, fu, fv, fw, lY, lZ, fx, b8, l1, fy, q, l2, fz, a3 int32
	var b9, N, l3, l4, l5, l6, l7, l8, l9, ah, fA, ca, ma, mb, fB, fC int32
	var mc, md, d, me, fD, fE, fF, mf, fG, fH, fI, cb, mg, fJ, r, mh int32
	var fK, a4, cc, O, mi, mj, mk, ml, mm, mn, mo, ai, fL, cd, mp, mq int32
	var fM, fN, mr, ms, mt, fO, fP, fQ, mu, fR, fS, fT, ce, mv, fU, s int32
	var mw, fV, a5, cf, P, mx, my, mz, mA, mB, mC, mD, aj, fW, cg, mE int32
	var mF, fX, fY, mG, mH, mI, fZ, f0, f1, mJ, f2, f3, f4, ch, mK, f5 int32
	var t, mL, f6, a6, ci, Q, mM, mN, mO, mP, mQ, mR, mS, ak, f7, cj int32
	var mT, mU, f8, f9, mV, mW, mX, ga, gb, gc, mY, gd, ge, gf, ck, mZ int32
	var gg, u, m0, gh, a7, cl, R, m1, m2, m3, m4, m5, m6, m7, al, gi int32
	var cm, m8, m9, gj, gk, na, nb, nc, gl, gm, gn, nd, gp, gq, gr, cn int32
	var ne, gs, v, nf, gt, a8, co, S, ng, nh, ni, nj, nk, nl, nm, am int32
	var gu, cp, nn, no, gv, gw, np, nq, nr, gx, gy, gz, ns, gA, gB, gC int32
	var cq, nt, gD, w, nu, gE, a9, cr, T, nv, nw, nx, ny, nz, nA, nB int32
	var an, gF, cs, nC, nD, gG, gH, nE, nF, nG, gI, gJ, gK, nH, gL, gM int32
	var gN, ct, nI, gO, x, nJ, gP, ba, cu, U, nK, nL, nM, nN, nO, nP int32
	var nQ, ao, gQ, cv, nR, nS, gR, gS, nT, nU, nV, gT, gU, gV, nW, gW int32
	var gX, gY, cw, nX, gZ, y, nY, g0, bb, cx, V, nZ, n0, n1, n2, n3 int32
	var n4, n5, ap, g1, cy, n6, n7, g2, g3, n8, n9, oa, g4, g5, g6, ob int32
	var g7, g8, g9, cz, oc, ha, z, od, hb, bc, cA, W, oe, of, og, oh int32
	var oi, oj, ok, aq, hc, cB, ol, om, hd, he, on, oo, op, hf, hg, hh int32
	var oq, or, hi, os, cC, cD, hj, X, cE, hk, ot, hl, ar, hm, hn, ho int32
	var hp, hq, hr, hs, ou, ht, hu, cF, hv, hw, hx, hy, hz, cG, ov, bd int32
	var be, hA, bf, Y, hB, cH, cI, hC, hD, hE, ow, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, as, hN, cJ, cK, ox, oy, bg, cL, oz, hO, bh, cM, cN int32
	var hP, hQ, hR, oA, oB, hS, hT, hU, hV, hW, oC, oD, hX, bi, hY, hZ int32
	var cO, bj, cP, oE, oF, oG, h0, h1, h2, h3, oH, oI, h4, h5, cQ, h6 int32
	var h7, h8, h9, oJ, oK, oL, bk, oM, oN, oO, oP, oQ, oR, oS, oT, ia int32
	var ib, oU, oV, ic, oW, oX, bl, oY, oZ, o0, o1, o2, o3, o4, o5, id int32
	var ie, o6, o7, ig, A, ih, B, o8, f, ii, ij, ik, il, cR, im, in int32
	var o9, pa, pb, g, pc, pd, bm, io, ip, bn, iq, pe, bo, cS, cT, ir int32
	var is, it, pf, pg, iu, iv, iw, ix, iy, ph, pi, iz, cU, iA, cV, iB int32
	var iC, pj, pk, iD, iE, iF, iG, iH, pl, pm, iI, iJ, iK, cW, iL, iM int32
	var iN, e, pn, po, pp int32
	var at, iO, pq, pr, cX, iP, iQ, ps, pt, au, iR, pu, av, iS, pv, aw float64
	var iT, pw, ax, iU, px, ay, iV, py, az, iW, pz, pA, pB, pC, cY, iX float64
	var iY, pD, pE, aA, iZ, pF, aB, i0, pG, aC, i1, pH, aD, i2, pI, aE float64
	var i3, pJ, aF, i4, pK, aG, i5, pL, aH, i6, pM, aI, i7, pN, aJ, i8 float64
	var pO, pP, pQ, pR, cZ, i9, ja, pS, pT, pU, pV, pW, pX, pY, pZ, p0 float64
	var p1, p2, p3, p4, p5, p6, c0, jb, c1, p7 float64
	var jc, p8, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, p9, qa, qb, qc, qd, qe, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jG, jT, jU, jW, j0, j2, j4, j7, j9, km, kn, kp, kB, kC, kE, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, kT, k5, k6, la, ln, lo, lq, lC, lD, lF, lH, lK, lP, lR, lT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, lY, mc, md, mf, mr, ms, mu, mG, mH, mJ, mV, mW, mY, na, nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nd, np, nq, ns, nE, nF, nH, nT, nU, nW, n8, n9, ob, on, oo, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ov, oA, oC, oE, oH, oL, oO, oR, oU, oX, o0, o3, o6, pf, ph
	_, _ = pj, pl
	jF = m.G0
	b = jF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[134]))
	if l0|32 != 100 {
		goto as
	}
	c2 = 1
	c3 = b + 144
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[134]))
	c4 = (jH + c2) << 3
	bp = *(*int32)(unsafe.Add(a, _consts[135]))
	if c4 <= bp {
		goto at
	}
	if bp != 0 {
		goto au
	}
	at = float64(4096)
av:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto u
	}
	c5 = base.I32_trunc_sat_f64_s(at)
aw:
	h = c5
ax:
	if h < c4 {
		h = h << 1
		goto ax
	}
	if uint32(h) < 8193 {
		goto ay
	}
	jJ = Fn2003(m, h, 0)
	a = m.M
	Z = jJ
d:
	c7 = 2147483647
	if uint32(Z) < uint32(c7) {
		goto az
	}
	br = c7
aA:
	iO = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto v
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[134]))
	c8 = jS << 3
	if c8 == jR {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c9+br, c9+base.I32_trunc_sat_f64_u(iO), c8)
v:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	jT = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, _consts[135])) = h
at:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(c3))) = jc
	jU = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*int32)(unsafe.Add(a, _consts[134]))
	pq = *(*float64)(unsafe.Add(a, _consts[136]))
	bs = base.I32_trunc_sat_f64_u(pq)
	da = jV<<3 + bs
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aB
	}
	dc = db
aC:
	*(*int64)(unsafe.Add(a, uint32(aL+dc))) = 244813135920
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = jX + 1
	if l0 != 68 {
		e = c2
		goto a
	}
	bt = c << 3
	dd = bt + bs
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aD
	}
	df = de
aE:
	p8 = *(*int64)(unsafe.Add(a, uint32(aL+bs+bt)))
	*(*int64)(unsafe.Add(a, uint32(aL+df))) = p8
	dg = 1
	aM = c + dg
	*(*int32)(unsafe.Add(a, _consts[134])) = aM
	bu = 1114111
	jY = m.G0
	aN = jY - 16
	m.G0 = aN
	jZ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	pr = *(*float64)(unsafe.Add(a, _consts[136]))
	aO = dh + c<<3
	bv = c + 1
	bw = jZ
	di = aM
	cX = pr
aF:
	dj = base.I32_trunc_sat_f64_u(cX)
	dk = *(*int32)(unsafe.Add(a, uint32(aO+dj)))
	if dk <= bw {
		bx = di
		iQ = cX
		dr = dj
		goto aG
	}
	Fn872(m, aN, 1)
	a = m.M
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[134]))
	iP = *(*float64)(unsafe.Add(a, _consts[136]))
	dl = base.I32_trunc_sat_f64_u(iP)
	dm = j1<<3 + dl
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto aH
	}
	do = dn
aI:
	dp = dh + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bw
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[134]))
	dq = j3 + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = dq
	bx = dq
	iQ = iP
	dr = dl
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(aO+dr+4)))
	by = ds + 1
	if bu <= ds {
		goto aJ
	}
	if bv < dg+c {
		aO = aO + 8
		bv = bv + 1
		bw = by
		di = bx
		cX = iQ
		goto aF
	}
aJ:
	if bu < by {
		dy = bx
		goto aK
	}
	Fn872(m, aN, 1)
	a = m.M
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*int32)(unsafe.Add(a, _consts[134]))
	ps = *(*float64)(unsafe.Add(a, _consts[136]))
	dt = j6<<3 + base.I32_trunc_sat_f64_u(ps)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto aL
	}
	dv = du
aM:
	dw = j5 + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[134]))
	dx = j8 + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = dx
	dy = dx
aK:
	m.G0 = aN + 16
	bz = dy - aM
	dz = bz << 3
	if dz == 0 {
		goto aN
	}
	pt = *(*float64)(unsafe.Add(a, _consts[136]))
	dA = aL + base.I32_trunc_sat_f64_u(pt)
	base.MemoryCopy(m, dA+bt, dA+aM<<3, dz)
aN:
	*(*int32)(unsafe.Add(a, _consts[134])) = bz + c
	e = bz
a:
	m.G0 = b + 160
	return e
aO:
	jD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	jE = 4672757292280578048
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	*(*int64)(unsafe.Add(a, uint32(b))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jD
	Fn902(m, b, b)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = 4672746297164300288
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	Fn902(m, b, b+48)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = 4665553292095389696
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	Fn902(m, b, b+64)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto aP
	case 1, 9:
		goto aQ
	default:
	}
	h9 = -1
	if l0|32 != 112 {
		e = h9
		goto a
	}
	oJ = 0
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if oK&144 == oJ {
		e = h9
		goto a
	}
	oL = 0
	bk = *(*int32)(unsafe.Add(a, _consts[139]))
	oM = *(*int32)(unsafe.Add(a, _consts[140]))
	if oM <= bk {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, _consts[140]))
	if oN <= bk {
		ia = -1
		goto y
	}
	pU = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(pU, float64(0)) != 0 {
		goto aR
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, _consts[142]))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP+base.I32_trunc_sat_f64_u(pV)+bk<<1)+4)))
	ib = oQ
aS:
	if ib != 123 {
		goto x
	}
	oU = 0
	oV = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = oV + 1
	ic = Fn911(m)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto c
	}
	oX = 0
	bl = *(*int32)(unsafe.Add(a, _consts[139]))
	oY = *(*int32)(unsafe.Add(a, _consts[140]))
	if oY <= bl {
		goto w
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[140]))
	if oZ <= bl {
		id = -1
		goto z
	}
	pX = *(*float64)(unsafe.Add(a, _consts[141]))
	if base.F64_eq(pX, float64(0)) != 0 {
		goto aT
	}
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, _consts[0]))
	pY = *(*float64)(unsafe.Add(a, _consts[142]))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1+base.I32_trunc_sat_f64_u(pY)+bl<<1)+4)))
	ie = o2
aU:
	if ie != 125 {
		goto w
	}
	o6 = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = o7 + 1
	if l0 != 80 {
		e = ic
		goto a
	}
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	p9 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p9
	qa = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qa
	ig = 32
	A = b + ig
	ih = 16
	B = b + ih
	o8 = m.G0
	f = o8 - ig
	m.G0 = f
	qb = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qe
	ii = Fn2106(m, f+ih, f)
	a = m.M
	if ii != 2 {
		g = ii
		goto b
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	if jv != 2 {
		jw = jv
		goto aV
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(p0))
	jw = 1
aV:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	if jx != 2 {
		jy = jx
		goto aW
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(p1))
	jy = 1
aW:
	ij = base.I32_wrap_i64(jy)
	ik = base.I32_wrap_i64(jw)
	if ik&-129 != 67 {
		goto A
	}
	if ij != 1 {
		goto A
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_eq(p2, float64(0)) != 0 {
		goto aX
	}
	g = 0
b:
	m.G0 = f + 32
	if g == 0 {
		goto aO
	}
	pc = 0
	pd = m.G0
	bm = pd - 16
	m.G0 = bm
	io = Fn907(m, c, ic)
	a = m.M
	ip = io + c
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = *(*int32)(unsafe.Add(a, _consts[134]))
	if io < 1 {
		iC = pc
		goto B
	}
	pe = 0
	p6 = *(*float64)(unsafe.Add(a, _consts[136]))
	bo = bn + c<<3
	cS = pe
	cT = c + 1
	c0 = p6
	ir = iq
aY:
	is = base.I32_trunc_sat_f64_u(c0)
	it = *(*int32)(unsafe.Add(a, uint32(bo+is)))
	if it <= cS {
		c1 = c0
		cU = ir
		iA = is
		goto aZ
	}
	Fn872(m, bm, 1)
	a = m.M
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[134]))
	jb = *(*float64)(unsafe.Add(a, _consts[136]))
	iu = base.I32_trunc_sat_f64_u(jb)
	iv = pg<<3 + iu
	iw = 2147483647
	if uint32(iv) < uint32(iw) {
		goto a0
	}
	ix = iw
a1:
	iy = bn + ix
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = it + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = cS
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[134]))
	iz = pi + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = iz
	c1 = jb
	cU = iz
	iA = iu
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(bo+iA+4)))
	iB = cV + 1
	if 1114110 < cV {
		goto a2
	}
	if cT < ip {
		bo = bo + 8
		cS = iB
		cT = cT + 1
		c0 = c1
		ir = cU
		goto aY
	}
a2:
	if cV < 1114111 {
		iC = iB
		goto B
	}
	iJ = base.I32_trunc_sat_f64_u(c1)
	iK = cU
a3:
	cW = iK - iq
	iL = cW << 3
	if iL == 0 {
		goto a4
	}
	iM = bn + iJ
	iN = 3
	base.MemoryCopy(m, iM+c<<(uint(iN)%32), iM+ip<<(uint(iN)%32), iL)
a4:
	*(*int32)(unsafe.Add(a, _consts[134])) = cW + c
	m.G0 = bm + 16
	e = cW
	goto a
u:
	jI = Fn1990(m, at)
	a = m.M
	c5 = jI
	goto aw
au:
	at = base.F64_convert_i32_s(bp)
	goto av
ay:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[118]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[2]))))
	bq = c6 * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	jK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if uint32(jK) <= uint32(C) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3]))) = C + aK
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[5]))
	jN = 254
	*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(C)>>4)))) = uint8(jN)
	if aK == jL {
		Z = C
		goto d
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jP+C, jO, aK)
	Z = C
	goto d
a5:
	jQ = Fn2003(m, aK, 0)
	a = m.M
	Z = jQ
	goto d
az:
	br = Z
	goto aA
aB:
	dc = da
	goto aC
aD:
	df = dd
	goto aE
aH:
	do = dm
	goto aI
aL:
	dv = dt
	goto aM
aP:
	fw = b + 144
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[134]))
	fx = (lZ + 1) << 3
	b8 = *(*int32)(unsafe.Add(a, _consts[135]))
	if fx <= b8 {
		goto a6
	}
	if b8 != 0 {
		goto a7
	}
	aA = float64(4096)
a8:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(aA)
a9:
	q = fy
ba:
	if q < fx {
		q = q << 1
		goto ba
	}
	if uint32(q) < 8193 {
		goto bb
	}
	l2 = Fn2003(m, q, 0)
	a = m.M
	ah = l2
e:
	fA = 2147483647
	if uint32(ah) < uint32(fA) {
		goto bc
	}
	ca = fA
bd:
	iZ = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto D
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[134]))
	fB = mb << 3
	if fB == ma {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fC+ca, fC+base.I32_trunc_sat_f64_u(iZ), fB)
D:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	mc = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(ca)
	*(*int32)(unsafe.Add(a, _consts[135])) = q
a6:
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = jj
	*(*int64)(unsafe.Add(a, uint32(fw))) = jj
	md = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	me = *(*int32)(unsafe.Add(a, _consts[134]))
	pF = *(*float64)(unsafe.Add(a, _consts[136]))
	fD = me<<3 + base.I32_trunc_sat_f64_u(pF)
	fE = 2147483647
	if uint32(fD) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	*(*int64)(unsafe.Add(a, uint32(d+fF))) = 55834574857
	mf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = fG + 1
	fH = b + 144
	fI = (fG + 2) << 3
	cb = *(*int32)(unsafe.Add(a, _consts[135]))
	if fI <= cb {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	aB = float64(4096)
bi:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fJ = base.I32_trunc_sat_f64_s(aB)
bj:
	r = fJ
bk:
	if r < fI {
		r = r << 1
		goto bk
	}
	if uint32(r) < 8193 {
		goto bl
	}
	mh = Fn2003(m, r, 0)
	a = m.M
	ai = mh
f:
	fL = 2147483647
	if uint32(ai) < uint32(fL) {
		goto bm
	}
	cd = fL
bn:
	i0 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto F
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[134]))
	fM = mq << 3
	if fM == mp {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fN+cd, fN+base.I32_trunc_sat_f64_u(i0), fM)
F:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	mr = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cd)
	*(*int32)(unsafe.Add(a, _consts[135])) = r
bg:
	jk = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = jk
	*(*int64)(unsafe.Add(a, uint32(fH))) = jk
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[134]))
	pG = *(*float64)(unsafe.Add(a, _consts[136]))
	fO = mt<<3 + base.I32_trunc_sat_f64_u(pG)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto bo
	}
	fQ = fP
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fQ))) = 137438953504
	mu = 0
	fR = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = fR + 1
	fS = b + 144
	fT = (fR + 2) << 3
	ce = *(*int32)(unsafe.Add(a, _consts[135]))
	if fT <= ce {
		goto bq
	}
	if ce != 0 {
		goto br
	}
	aC = float64(4096)
bs:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fU = base.I32_trunc_sat_f64_s(aC)
bt:
	s = fU
bu:
	if s < fT {
		s = s << 1
		goto bu
	}
	if uint32(s) < 8193 {
		goto bv
	}
	mw = Fn2003(m, s, 0)
	a = m.M
	aj = mw
g:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto bw
	}
	cg = fW
bx:
	i1 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto H
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[134]))
	fX = mF << 3
	if fX == mE {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fY+cg, fY+base.I32_trunc_sat_f64_u(i1), fX)
H:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	mG = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, _consts[135])) = s
bq:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = jl
	*(*int64)(unsafe.Add(a, uint32(fS))) = jl
	mH = 0
	mI = *(*int32)(unsafe.Add(a, _consts[134]))
	pH = *(*float64)(unsafe.Add(a, _consts[136]))
	fZ = mI<<3 + base.I32_trunc_sat_f64_u(pH)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto by
	}
	f1 = f0
bz:
	*(*int64)(unsafe.Add(a, uint32(d+f1))) = 687194767520
	mJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = f2 + 1
	f3 = b + 144
	f4 = (f2 + 2) << 3
	ch = *(*int32)(unsafe.Add(a, _consts[135]))
	if f4 <= ch {
		goto bA
	}
	if ch != 0 {
		goto bB
	}
	aD = float64(4096)
bC:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto I
	}
	f5 = base.I32_trunc_sat_f64_s(aD)
bD:
	t = f5
bE:
	if t < f4 {
		t = t << 1
		goto bE
	}
	if uint32(t) < 8193 {
		goto bF
	}
	mL = Fn2003(m, t, 0)
	a = m.M
	ak = mL
h:
	f7 = 2147483647
	if uint32(ak) < uint32(f7) {
		goto bG
	}
	cj = f7
bH:
	i2 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto J
	}
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[134]))
	f8 = mU << 3
	if f8 == mT {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f9+cj, f9+base.I32_trunc_sat_f64_u(i2), f8)
J:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	mV = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, _consts[135])) = t
bA:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = jm
	*(*int64)(unsafe.Add(a, uint32(f3))) = jm
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[134]))
	pI = *(*float64)(unsafe.Add(a, _consts[136]))
	ga = mX<<3 + base.I32_trunc_sat_f64_u(pI)
	gb = 2147483647
	if uint32(ga) < uint32(gb) {
		goto bI
	}
	gc = gb
bJ:
	*(*int64)(unsafe.Add(a, uint32(d+gc))) = 24739011630720
	mY = 0
	gd = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = gd + 1
	ge = b + 144
	gf = (gd + 2) << 3
	ck = *(*int32)(unsafe.Add(a, _consts[135]))
	if gf <= ck {
		goto bK
	}
	if ck != 0 {
		goto bL
	}
	aE = float64(4096)
bM:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto K
	}
	gg = base.I32_trunc_sat_f64_s(aE)
bN:
	u = gg
bO:
	if u < gf {
		u = u << 1
		goto bO
	}
	if uint32(u) < 8193 {
		goto bP
	}
	m0 = Fn2003(m, u, 0)
	a = m.M
	al = m0
i:
	gi = 2147483647
	if uint32(al) < uint32(gi) {
		goto bQ
	}
	cm = gi
bR:
	i3 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto L
	}
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[134]))
	gj = m9 << 3
	if gj == m8 {
		goto L
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gk+cm, gk+base.I32_trunc_sat_f64_u(i3), gj)
L:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	na = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, _consts[135])) = u
bK:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = jn
	*(*int64)(unsafe.Add(a, uint32(ge))) = jn
	nb = 0
	nc = *(*int32)(unsafe.Add(a, _consts[134]))
	pJ = *(*float64)(unsafe.Add(a, _consts[136]))
	gl = nc<<3 + base.I32_trunc_sat_f64_u(pJ)
	gm = 2147483647
	if uint32(gl) < uint32(gm) {
		goto bS
	}
	gn = gm
bT:
	*(*int64)(unsafe.Add(a, uint32(d+gn))) = 35227321769984
	nd = 0
	gp = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = gp + 1
	gq = b + 144
	gr = (gp + 2) << 3
	cn = *(*int32)(unsafe.Add(a, _consts[135]))
	if gr <= cn {
		goto bU
	}
	if cn != 0 {
		goto bV
	}
	aF = float64(4096)
bW:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto M
	}
	gs = base.I32_trunc_sat_f64_s(aF)
bX:
	v = gs
bY:
	if v < gr {
		v = v << 1
		goto bY
	}
	if uint32(v) < 8193 {
		goto bZ
	}
	nf = Fn2003(m, v, 0)
	a = m.M
	am = nf
j:
	gu = 2147483647
	if uint32(am) < uint32(gu) {
		goto b0
	}
	cp = gu
b1:
	i4 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto N
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[134]))
	gv = no << 3
	if gv == nn {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gw+cp, gw+base.I32_trunc_sat_f64_u(i4), gv)
N:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	np = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cp)
	*(*int32)(unsafe.Add(a, _consts[135])) = v
bU:
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = jo
	*(*int64)(unsafe.Add(a, uint32(gq))) = jo
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[134]))
	pK = *(*float64)(unsafe.Add(a, _consts[136]))
	gx = nr<<3 + base.I32_trunc_sat_f64_u(pK)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto b2
	}
	gz = gy
b3:
	*(*int64)(unsafe.Add(a, uint32(d+gz))) = 35360465756200
	ns = 0
	gA = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = gA + 1
	gB = b + 144
	gC = (gA + 2) << 3
	cq = *(*int32)(unsafe.Add(a, _consts[135]))
	if gC <= cq {
		goto b4
	}
	if cq != 0 {
		goto b5
	}
	aG = float64(4096)
b6:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto O
	}
	gD = base.I32_trunc_sat_f64_s(aG)
b7:
	w = gD
b8:
	if w < gC {
		w = w << 1
		goto b8
	}
	if uint32(w) < 8193 {
		goto b9
	}
	nu = Fn2003(m, w, 0)
	a = m.M
	an = nu
k:
	gF = 2147483647
	if uint32(an) < uint32(gF) {
		goto ca
	}
	cs = gF
cb:
	i5 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto P
	}
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[134]))
	gG = nD << 3
	if gG == nC {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gH+cs, gH+base.I32_trunc_sat_f64_u(i5), gG)
P:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	nE = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, _consts[135])) = w
b4:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(gB))) = jp
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[134]))
	pL = *(*float64)(unsafe.Add(a, _consts[136]))
	gI = nG<<3 + base.I32_trunc_sat_f64_u(pL)
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto cc
	}
	gK = gJ
cd:
	*(*int64)(unsafe.Add(a, uint32(d+gK))) = 35386235559983
	nH = 0
	gL = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = gL + 1
	gM = b + 144
	gN = (gL + 2) << 3
	ct = *(*int32)(unsafe.Add(a, _consts[135]))
	if gN <= ct {
		goto ce
	}
	if ct != 0 {
		goto cf
	}
	aH = float64(4096)
cg:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	gO = base.I32_trunc_sat_f64_s(aH)
ch:
	x = gO
ci:
	if x < gN {
		x = x << 1
		goto ci
	}
	if uint32(x) < 8193 {
		goto cj
	}
	nJ = Fn2003(m, x, 0)
	a = m.M
	ao = nJ
l:
	gQ = 2147483647
	if uint32(ao) < uint32(gQ) {
		goto ck
	}
	cv = gQ
cl:
	i6 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i6, float64(0)) != 0 {
		goto R
	}
	nR = 0
	nS = *(*int32)(unsafe.Add(a, _consts[134]))
	gR = nS << 3
	if gR == nR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gS+cv, gS+base.I32_trunc_sat_f64_u(i6), gR)
R:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	nT = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, _consts[135])) = x
ce:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(gM))) = jq
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[134]))
	pM = *(*float64)(unsafe.Add(a, _consts[136]))
	gT = nV<<3 + base.I32_trunc_sat_f64_u(pM)
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto cm
	}
	gV = gU
cn:
	*(*int64)(unsafe.Add(a, uint32(d+gV))) = 35592393990239
	nW = 0
	gW = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = gW + 1
	gX = b + 144
	gY = (gW + 2) << 3
	cw = *(*int32)(unsafe.Add(a, _consts[135]))
	if gY <= cw {
		goto co
	}
	if cw != 0 {
		goto cp
	}
	aI = float64(4096)
cq:
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto S
	}
	gZ = base.I32_trunc_sat_f64_s(aI)
cr:
	y = gZ
cs:
	if y < gY {
		y = y << 1
		goto cs
	}
	if uint32(y) < 8193 {
		goto ct
	}
	nY = Fn2003(m, y, 0)
	a = m.M
	ap = nY
m:
	g1 = 2147483647
	if uint32(ap) < uint32(g1) {
		goto cu
	}
	cy = g1
cv:
	i7 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i7, float64(0)) != 0 {
		goto T
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[134]))
	g2 = n7 << 3
	if g2 == n6 {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g3+cy, g3+base.I32_trunc_sat_f64_u(i7), g2)
T:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	n8 = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, _consts[135])) = y
co:
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(gX))) = jr
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[134]))
	pN = *(*float64)(unsafe.Add(a, _consts[136]))
	g4 = oa<<3 + base.I32_trunc_sat_f64_u(pN)
	g5 = 2147483647
	if uint32(g4) < uint32(g5) {
		goto cw
	}
	g6 = g5
cx:
	*(*int64)(unsafe.Add(a, uint32(d+g6))) = 52776558145536
	ob = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = g7 + 1
	g8 = b + 144
	g9 = (g7 + 2) << 3
	cz = *(*int32)(unsafe.Add(a, _consts[135]))
	if g9 <= cz {
		goto cy
	}
	if cz != 0 {
		goto cz
	}
	aJ = float64(4096)
cA:
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ha = base.I32_trunc_sat_f64_s(aJ)
cB:
	z = ha
cC:
	if z < g9 {
		z = z << 1
		goto cC
	}
	if uint32(z) < 8193 {
		goto cD
	}
	od = Fn2003(m, z, 0)
	a = m.M
	aq = od
n:
	hc = 2147483647
	if uint32(aq) < uint32(hc) {
		goto cE
	}
	cB = hc
cF:
	i8 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(i8, float64(0)) != 0 {
		goto V
	}
	ol = 0
	om = *(*int32)(unsafe.Add(a, _consts[134]))
	hd = om << 3
	if hd == ol {
		goto V
	}
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, he+cB, he+base.I32_trunc_sat_f64_u(i8), hd)
V:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	on = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, _consts[135])) = z
cy:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(g8))) = js
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[134]))
	pO = *(*float64)(unsafe.Add(a, _consts[136]))
	hf = op<<3 + base.I32_trunc_sat_f64_u(pO)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto cG
	}
	hh = hg
cH:
	*(*int64)(unsafe.Add(a, uint32(d+hh))) = 280371170180863
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = or + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	hi = 10 + c
	os = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	pP = *(*float64)(unsafe.Add(a, _consts[136]))
	cD = base.I32_trunc_sat_f64_u(pP)
	hj = cC + cD
	X = c + 1
cI:
	cE = X << 3
	hk = hj + cE
	ot = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if X <= c {
		cF = cE
		goto W
	}
	ar = cE
	hm = X + -1
cJ:
	hn = hj + ar
	ho = *(*int32)(unsafe.Add(a, uint32(hn+-8)))
	if ho <= hl {
		cF = ar
		goto W
	}
	hp = cD + ar
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cK
	}
	hr = hq
cL:
	hs = cC + hr
	ou = *(*int32)(unsafe.Add(a, uint32(hn+-4)))
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ou
	*(*int32)(unsafe.Add(a, uint32(hs))) = ho
	ht = ar + -8
	hu = hm + -1
	if c <= hu {
		ar = ht
		hm = hu
		goto cJ
	}
	cF = ht
W:
	hv = cF + cD
	hw = 2147483647
	if uint32(hv) < uint32(hw) {
		goto cM
	}
	hx = hw
cN:
	hy = cC + hx
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hy))) = hl
	hz = X + 1
	if hz < X {
		goto cO
	}
	cG = hz
cP:
	if cG < hi {
		X = cG
		goto cI
	}
	ov = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	pQ = *(*float64)(unsafe.Add(a, _consts[136]))
	be = base.I32_trunc_sat_f64_u(pQ)
	hA = bd + be
	bf = bd + (be + c<<3)
	Y = c
	hB = c
cQ:
	cH = Y << 3
	cI = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if Y <= c {
		goto X
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hA+cH+-4)))
	if hD+1 < hC {
		goto X
	}
	if cI <= hD {
		as = Y
		goto Y
	}
	hE = cH + -8
	ow = *(*int32)(unsafe.Add(a, uint32(hA+hE)))
	hF = hE + be
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto cR
	}
	hH = hG
cS:
	hI = bd + hH
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hI))) = ow
	as = Y
Y:
	hN = hB + 1
	if hN < hi {
		bf = bf + 8
		Y = as
		hB = hN
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = as
	cJ = as - c
	cK = 1114111
	ox = 0
	oy = m.G0
	bg = oy - 16
	m.G0 = bg
	cL = *(*int32)(unsafe.Add(a, _consts[134]))
	if cJ < 1 {
		bj = ox
		cP = cL
		goto Z
	}
	oz = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pR = *(*float64)(unsafe.Add(a, _consts[136]))
	bh = hO + c<<3
	cM = c + 1
	cN = oz
	hP = cL
	cZ = pR
cT:
	hQ = base.I32_trunc_sat_f64_u(cZ)
	hR = *(*int32)(unsafe.Add(a, uint32(bh+hQ)))
	if hR <= cN {
		bi = hP
		ja = cZ
		hY = hQ
		goto cU
	}
	Fn872(m, bg, 1)
	a = m.M
	oA = 0
	oB = *(*int32)(unsafe.Add(a, _consts[134]))
	i9 = *(*float64)(unsafe.Add(a, _consts[136]))
	hS = base.I32_trunc_sat_f64_u(i9)
	hT = oB<<3 + hS
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cV
	}
	hV = hU
cW:
	hW = hO + hV
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = cN
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[134]))
	hX = oD + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = hX
	bi = hX
	ja = i9
	hY = hS
cU:
	hZ = *(*int32)(unsafe.Add(a, uint32(bh+hY+4)))
	cO = hZ + 1
	if cK <= hZ {
		bj = cO
		cP = bi
		goto Z
	}
	if cM < cJ+c {
		bh = bh + 8
		cM = cM + 1
		cN = cO
		hP = bi
		cZ = ja
		goto cT
	}
	bj = cO
	cP = bi
Z:
	if cK < bj {
		h5 = cP
		goto cX
	}
	Fn872(m, bg, 1)
	a = m.M
	oE = 0
	oF = *(*int32)(unsafe.Add(a, _consts[0]))
	oG = *(*int32)(unsafe.Add(a, _consts[134]))
	pS = *(*float64)(unsafe.Add(a, _consts[136]))
	h0 = oG<<3 + base.I32_trunc_sat_f64_u(pS)
	h1 = 2147483647
	if uint32(h0) < uint32(h1) {
		goto cY
	}
	h2 = h1
cZ:
	h3 = oF + h2
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(h3))) = bj
	oH = 0
	oI = *(*int32)(unsafe.Add(a, _consts[134]))
	h4 = oI + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = h4
	h5 = h4
cX:
	m.G0 = bg + 16
	cQ = h5 - cL
	h6 = cQ << 3
	if h6 == 0 {
		goto c0
	}
	pT = *(*float64)(unsafe.Add(a, _consts[136]))
	h7 = d + base.I32_trunc_sat_f64_u(pT)
	h8 = 3
	base.MemoryCopy(m, h7+c<<(uint(h8)%32), h7+(cJ+c)<<(uint(h8)%32), h6)
c0:
	*(*int32)(unsafe.Add(a, _consts[134])) = cQ + c
	e = cQ
	goto a
aQ:
	dB = b + 144
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[134]))
	dC = (ka + 1) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[135]))
	if dC <= bA {
		goto c1
	}
	if bA != 0 {
		goto c2
	}
	au = float64(4096)
c3:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dD = base.I32_trunc_sat_f64_s(au)
c4:
	i = dD
c5:
	if i < dC {
		i = i << 1
		goto c5
	}
	if uint32(i) < 8193 {
		goto c6
	}
	kc = Fn2003(m, i, 0)
	a = m.M
	aa = kc
o:
	dF = 2147483647
	if uint32(aa) < uint32(dF) {
		goto c7
	}
	bC = dF
c8:
	iR = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[134]))
	dG = kl << 3
	if dG == kk {
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dH+bC, dH+base.I32_trunc_sat_f64_u(iR), dG)
ab:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	km = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, _consts[135])) = i
c1:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(dB))) = jd
	kn = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*int32)(unsafe.Add(a, _consts[134]))
	pu = *(*float64)(unsafe.Add(a, _consts[136]))
	dI = ko<<3 + base.I32_trunc_sat_f64_u(pu)
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto c9
	}
	dK = dJ
da:
	*(*int64)(unsafe.Add(a, uint32(j+dK))) = 244813135920
	kp = 0
	dL = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = dL + 1
	dM = b + 144
	dN = (dL + 2) << 3
	bD = *(*int32)(unsafe.Add(a, _consts[135]))
	if dN <= bD {
		goto db
	}
	if bD != 0 {
		goto dc
	}
	av = float64(4096)
dd:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dO = base.I32_trunc_sat_f64_s(av)
de:
	k = dO
df:
	if k < dN {
		k = k << 1
		goto df
	}
	if uint32(k) < 8193 {
		goto dg
	}
	kr = Fn2003(m, k, 0)
	a = m.M
	ab = kr
p:
	dQ = 2147483647
	if uint32(ab) < uint32(dQ) {
		goto dh
	}
	bF = dQ
di:
	iS = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iS, float64(0)) != 0 {
		goto ad
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[134]))
	dR = kA << 3
	if dR == kz {
		goto ad
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dS+bF, dS+base.I32_trunc_sat_f64_u(iS), dR)
ad:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	kB = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, _consts[135])) = k
db:
	je = 0
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(dM))) = je
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[134]))
	pv = *(*float64)(unsafe.Add(a, _consts[136]))
	dT = kD<<3 + base.I32_trunc_sat_f64_u(pv)
	dU = 2147483647
	if uint32(dT) < uint32(dU) {
		goto dj
	}
	dV = dU
dk:
	*(*int64)(unsafe.Add(a, uint32(j+dV))) = 386547056705
	kE = 0
	dW = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = dW + 1
	dX = b + 144
	dY = (dW + 2) << 3
	bG = *(*int32)(unsafe.Add(a, _consts[135]))
	if dY <= bG {
		goto dl
	}
	if bG != 0 {
		goto dm
	}
	aw = float64(4096)
dn:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	dZ = base.I32_trunc_sat_f64_s(aw)
do:
	l = dZ
dp:
	if l < dY {
		l = l << 1
		goto dp
	}
	if uint32(l) < 8193 {
		goto dq
	}
	kG = Fn2003(m, l, 0)
	a = m.M
	ac = kG
q:
	d1 = 2147483647
	if uint32(ac) < uint32(d1) {
		goto dr
	}
	bI = d1
ds:
	iT = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iT, float64(0)) != 0 {
		goto af
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[134]))
	d2 = kP << 3
	if d2 == kO {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, d3+bI, d3+base.I32_trunc_sat_f64_u(iT), d2)
af:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	kQ = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, _consts[135])) = l
dl:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(dX))) = jf
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[134]))
	pw = *(*float64)(unsafe.Add(a, _consts[136]))
	d4 = kS<<3 + base.I32_trunc_sat_f64_u(pw)
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto dt
	}
	d6 = d5
du:
	*(*int64)(unsafe.Add(a, uint32(j+d6))) = 408021893215
	kT = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = d7 + 1
	d8 = b + 144
	d9 = (d7 + 2) << 3
	bJ = *(*int32)(unsafe.Add(a, _consts[135]))
	if d9 <= bJ {
		goto dv
	}
	if bJ != 0 {
		goto dw
	}
	ax = float64(4096)
dx:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	ea = base.I32_trunc_sat_f64_s(ax)
dy:
	n = ea
dz:
	if n < d9 {
		n = n << 1
		goto dz
	}
	if uint32(n) < 8193 {
		goto dA
	}
	kV = Fn2003(m, n, 0)
	a = m.M
	ad = kV
r:
	ec = 2147483647
	if uint32(ad) < uint32(ec) {
		goto dB
	}
	bL = ec
dC:
	iU = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iU, float64(0)) != 0 {
		goto ah
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[134]))
	ed = k4 << 3
	if ed == k3 {
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ee+bL, ee+base.I32_trunc_sat_f64_u(iU), ed)
ah:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	k5 = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bL)
	*(*int32)(unsafe.Add(a, _consts[135])) = n
dv:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(d8))) = jg
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[134]))
	px = *(*float64)(unsafe.Add(a, _consts[136]))
	ef = k7<<3 + base.I32_trunc_sat_f64_u(px)
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dD
	}
	eh = eg
dE:
	*(*int64)(unsafe.Add(a, uint32(j+eh))) = 523986010209
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = k9 + 1
	ei = 4
	ej = *(*int32)(unsafe.Add(a, _consts[138]))
	if ej&144 == k8 {
		J = ei
		goto ai
	}
	if ej&2 == 0 {
		J = ei
		goto ai
	}
	ek = b + 144
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[134]))
	el = (lb + 1) << 3
	bM = *(*int32)(unsafe.Add(a, _consts[135]))
	if el <= bM {
		goto dF
	}
	if bM != 0 {
		goto dG
	}
	ay = float64(4096)
dH:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	em = base.I32_trunc_sat_f64_s(ay)
dI:
	o = em
dJ:
	if o < el {
		o = o << 1
		goto dJ
	}
	if uint32(o) < 8193 {
		goto dK
	}
	ld = Fn2003(m, o, 0)
	a = m.M
	ae = ld
s:
	eo = 2147483647
	if uint32(ae) < uint32(eo) {
		goto dL
	}
	bO = eo
dM:
	iV = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto ak
	}
	ll = 0
	lm = *(*int32)(unsafe.Add(a, _consts[134]))
	ep = lm << 3
	if ep == ll {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eq+bO, eq+base.I32_trunc_sat_f64_u(iV), ep)
ak:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	ln = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bO)
	*(*int32)(unsafe.Add(a, _consts[135])) = o
dF:
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = jh
	*(*int64)(unsafe.Add(a, uint32(ek))) = jh
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[134]))
	py = *(*float64)(unsafe.Add(a, _consts[136]))
	er = lp<<3 + base.I32_trunc_sat_f64_u(py)
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto dN
	}
	et = es
dO:
	*(*int64)(unsafe.Add(a, uint32(j+et))) = 1644972474751
	lq = 0
	eu = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = eu + 1
	ev = b + 144
	ew = (eu + 2) << 3
	bP = *(*int32)(unsafe.Add(a, _consts[135]))
	if ew <= bP {
		goto dP
	}
	if bP != 0 {
		goto dQ
	}
	az = float64(4096)
dR:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ex = base.I32_trunc_sat_f64_s(az)
dS:
	p = ex
dT:
	if p < ew {
		p = p << 1
		goto dT
	}
	if uint32(p) < 8193 {
		goto dU
	}
	ls = Fn2003(m, p, 0)
	a = m.M
	af = ls
t:
	ez = 2147483647
	if uint32(af) < uint32(ez) {
		goto dV
	}
	bR = ez
dW:
	iW = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_eq(iW, float64(0)) != 0 {
		goto am
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[134]))
	eA = lB << 3
	if eA == lA {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eB+bR, eB+base.I32_trunc_sat_f64_u(iW), eA)
am:
	*(*int64)(unsafe.Add(a, _consts[137])) = 195
	lC = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, _consts[135])) = p
dP:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ji
	*(*int64)(unsafe.Add(a, uint32(ev))) = ji
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[134]))
	pz = *(*float64)(unsafe.Add(a, _consts[136]))
	eC = lE<<3 + base.I32_trunc_sat_f64_u(pz)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto dX
	}
	eE = eD
dY:
	*(*int64)(unsafe.Add(a, uint32(j+eE))) = 36464272351530
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = lG + 1
	J = 6
ai:
	if l0 != 87 {
		e = J
		goto a
	}
	eF = J + c
	if J < 2 {
		goto dZ
	}
	lH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	pA = *(*float64)(unsafe.Add(a, _consts[136]))
	bT = base.I32_trunc_sat_f64_u(pA)
	eG = bS + bT
	K = c + 1
d0:
	bU = K << 3
	eH = eG + bU
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if K <= c {
		bV = bU
		goto an
	}
	ag = bU
	eJ = K + -1
d1:
	eK = eG + ag
	eL = *(*int32)(unsafe.Add(a, uint32(eK+-8)))
	if eL <= eI {
		bV = ag
		goto an
	}
	eM = bT + ag
	eN = 2147483647
	if uint32(eM) < uint32(eN) {
		goto d2
	}
	eO = eN
d3:
	eP = bS + eO
	lJ = *(*int32)(unsafe.Add(a, uint32(eK+-4)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(eP))) = eL
	eQ = ag + -8
	eR = eJ + -1
	if c <= eR {
		ag = eQ
		eJ = eR
		goto d1
	}
	bV = eQ
an:
	eS = bV + bT
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto d4
	}
	eU = eT
d5:
	eV = bS + eU
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(eV))) = eI
	eW = K + 1
	if eW < K {
		goto d6
	}
	bW = eW
d7:
	if bW < eF {
		K = bW
		goto d0
	}
dZ:
	if J < 1 {
		bZ = c
		goto d8
	}
	lK = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	pB = *(*float64)(unsafe.Add(a, _consts[136]))
	aW = base.I32_trunc_sat_f64_u(pB)
	eX = aV + aW
	aX = aV + (aW + c<<3)
	L = c
	eY = c
d9:
	bX = L << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if L <= c {
		goto ao
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eX+bX+-4)))
	if e0+1 < eZ {
		goto ao
	}
	if bY <= e0 {
		aY = L
		goto ap
	}
	e1 = bX + -8
	lL = *(*int32)(unsafe.Add(a, uint32(eX+e1)))
	e2 = e1 + aW
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto ea
	}
	e4 = e3
eb:
	e5 = aV + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e5))) = lL
	aY = L
ap:
	fa = eY + 1
	if fa < eF {
		aX = aX + 8
		L = aY
		eY = fa
		goto d9
	}
	bZ = aY
d8:
	*(*int32)(unsafe.Add(a, _consts[134])) = bZ
	b0 = bZ - c
	b1 = 1114111
	lM = 0
	lN = m.G0
	aZ = lN - 16
	m.G0 = aZ
	b2 = *(*int32)(unsafe.Add(a, _consts[134]))
	if b0 < 1 {
		a2 = lM
		b6 = b2
		goto aq
	}
	lO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	pC = *(*float64)(unsafe.Add(a, _consts[136]))
	a0 = fb + c<<3
	b3 = c + 1
	b4 = lO
	fc = b2
	cY = pC
ec:
	fd = base.I32_trunc_sat_f64_u(cY)
	fe = *(*int32)(unsafe.Add(a, uint32(a0+fd)))
	if fe <= b4 {
		a1 = fc
		iY = cY
		fl = fd
		goto ed
	}
	Fn872(m, aZ, 1)
	a = m.M
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[134]))
	iX = *(*float64)(unsafe.Add(a, _consts[136]))
	ff = base.I32_trunc_sat_f64_u(iX)
	fg = lQ<<3 + ff
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto ee
	}
	fi = fh
ef:
	fj = fb + fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fe + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = b4
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[134]))
	fk = lS + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = fk
	a1 = fk
	iY = iX
	fl = ff
ed:
	fm = *(*int32)(unsafe.Add(a, uint32(a0+fl+4)))
	b5 = fm + 1
	if b1 <= fm {
		a2 = b5
		b6 = a1
		goto aq
	}
	if b3 < b0+c {
		a0 = a0 + 8
		b3 = b3 + 1
		b4 = b5
		fc = a1
		cY = iY
		goto ec
	}
	a2 = b5
	b6 = a1
aq:
	if b1 < a2 {
		fs = b6
		goto eg
	}
	Fn872(m, aZ, 1)
	a = m.M
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[0]))
	lV = *(*int32)(unsafe.Add(a, _consts[134]))
	pD = *(*float64)(unsafe.Add(a, _consts[136]))
	fn = lV<<3 + base.I32_trunc_sat_f64_u(pD)
	fo = 2147483647
	if uint32(fn) < uint32(fo) {
		goto eh
	}
	fp = fo
ei:
	fq = lU + fp
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fq))) = a2
	lW = 0
	lX = *(*int32)(unsafe.Add(a, _consts[134]))
	fr = lX + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = fr
	fs = fr
eg:
	m.G0 = aZ + 16
	b7 = fs - b2
	ft = b7 << 3
	if ft == 0 {
		goto ej
	}
	pE = *(*float64)(unsafe.Add(a, _consts[136]))
	fu = j + base.I32_trunc_sat_f64_u(pE)
	fv = 3
	base.MemoryCopy(m, fu+c<<(uint(fv)%32), fu+(b0+c)<<(uint(fv)%32), ft)
ej:
	*(*int32)(unsafe.Add(a, _consts[134])) = b7 + c
	e = b7
	goto a
aa:
	kb = Fn1990(m, au)
	a = m.M
	dD = kb
	goto c4
c2:
	au = base.F64_convert_i32_s(bA)
	goto c3
c6:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[118]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[2]))))
	bB = dE * 12
	D = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(kd) <= uint32(D) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = D + aP
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[5]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(D)>>4)))) = uint8(kg)
	if aP == ke {
		aa = D
		goto o
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ki+D, kh, aP)
	aa = D
	goto o
ek:
	kj = Fn2003(m, aP, 0)
	a = m.M
	aa = kj
	goto o
c7:
	bC = aa
	goto c8
c9:
	dK = dI
	goto da
ac:
	kq = Fn1990(m, av)
	a = m.M
	dO = kq
	goto de
dc:
	av = base.F64_convert_i32_s(bD)
	goto dd
dg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[118]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[2]))))
	bE = dP * 12
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	ks = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	if uint32(ks) <= uint32(E) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3]))) = E + aQ
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[5]))
	kv = 254
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(E)>>4)))) = uint8(kv)
	if aQ == kt {
		ab = E
		goto p
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kx+E, kw, aQ)
	ab = E
	goto p
el:
	ky = Fn2003(m, aQ, 0)
	a = m.M
	ab = ky
	goto p
dh:
	bF = ab
	goto di
dj:
	dV = dT
	goto dk
ae:
	kF = Fn1990(m, aw)
	a = m.M
	dZ = kF
	goto do
dm:
	aw = base.F64_convert_i32_s(bG)
	goto dn
dq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[118]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[2]))))
	bH = d0 * 12
	F = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	kH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	if uint32(kH) <= uint32(F) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3]))) = F + aR
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[5]))
	kK = 254
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(F)>>4)))) = uint8(kK)
	if aR == kI {
		ac = F
		goto q
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kM+F, kL, aR)
	ac = F
	goto q
em:
	kN = Fn2003(m, aR, 0)
	a = m.M
	ac = kN
	goto q
dr:
	bI = ac
	goto ds
dt:
	d6 = d4
	goto du
ag:
	kU = Fn1990(m, ax)
	a = m.M
	ea = kU
	goto dy
dw:
	ax = base.F64_convert_i32_s(bJ)
	goto dx
dA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[118]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[2]))))
	bK = eb * 12
	G = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	kW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	if uint32(kW) <= uint32(G) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3]))) = G + aS
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[5]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(G)>>4)))) = uint8(kZ)
	if aS == kX {
		ad = G
		goto r
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, k1+G, k0, aS)
	ad = G
	goto r
en:
	k2 = Fn2003(m, aS, 0)
	a = m.M
	ad = k2
	goto r
dB:
	bL = ad
	goto dC
dD:
	eh = ef
	goto dE
aj:
	lc = Fn1990(m, ay)
	a = m.M
	em = lc
	goto dI
dG:
	ay = base.F64_convert_i32_s(bM)
	goto dH
dK:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[118]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[2]))))
	bN = en * 12
	H = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	le = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	if uint32(le) <= uint32(H) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3]))) = H + aT
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[5]))
	lh = 254
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(H)>>4)))) = uint8(lh)
	if aT == lf {
		ae = H
		goto s
	}
	li = 0
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, lj+H, li, aT)
	ae = H
	goto s
eo:
	lk = Fn2003(m, aT, 0)
	a = m.M
	ae = lk
	goto s
dL:
	bO = ae
	goto dM
dN:
	et = er
	goto dO
al:
	lr = Fn1990(m, az)
	a = m.M
	ex = lr
	goto dS
dQ:
	az = base.F64_convert_i32_s(bP)
	goto dR
dU:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[118]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[2]))))
	bQ = ey * 12
	I = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	if uint32(lt) <= uint32(I) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3]))) = I + aU
	lu = 0
	lv = *(*int32)(unsafe.Add(a, _consts[5]))
	lw = 254
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(I)>>4)))) = uint8(lw)
	if aU == lu {
		af = I
		goto t
	}
	lx = 0
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ly+I, lx, aU)
	af = I
	goto t
ep:
	lz = Fn2003(m, aU, 0)
	a = m.M
	af = lz
	goto t
dV:
	bR = af
	goto dW
dX:
	eE = eC
	goto dY
d2:
	eO = eM
	goto d3
d4:
	eU = eS
	goto d5
d6:
	bW = 2147483647
	goto d7
ao:
	e6 = bX + aW
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto eq
	}
	e8 = e7
er:
	e9 = aV + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e9))) = eZ
	aY = L + 1
	goto ap
ea:
	e4 = e2
	goto eb
eq:
	e8 = e6
	goto er
ee:
	fi = fg
	goto ef
eh:
	fp = fn
	goto ei
C:
	l1 = Fn1990(m, aA)
	a = m.M
	fy = l1
	goto a9
a7:
	aA = base.F64_convert_i32_s(b8)
	goto a8
bb:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[118]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[2]))))
	b9 = fz * 12
	N = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3])))
	l3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4])))
	if uint32(l3) <= uint32(N) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3]))) = N + a3
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[5]))
	l6 = 254
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(N)>>4)))) = uint8(l6)
	if a3 == l4 {
		ah = N
		goto e
	}
	l7 = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, l8+N, l7, a3)
	ah = N
	goto e
es:
	l9 = Fn2003(m, a3, 0)
	a = m.M
	ah = l9
	goto e
bc:
	ca = ah
	goto bd
be:
	fF = fD
	goto bf
E:
	mg = Fn1990(m, aB)
	a = m.M
	fJ = mg
	goto bj
bh:
	aB = base.F64_convert_i32_s(cb)
	goto bi
bl:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[118]))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[2]))))
	cc = fK * 12
	O = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	if uint32(mi) <= uint32(O) {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3]))) = O + a4
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[5]))
	ml = 254
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(O)>>4)))) = uint8(ml)
	if a4 == mj {
		ai = O
		goto f
	}
	mm = 0
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mn+O, mm, a4)
	ai = O
	goto f
et:
	mo = Fn2003(m, a4, 0)
	a = m.M
	ai = mo
	goto f
bm:
	cd = ai
	goto bn
bo:
	fQ = fO
	goto bp
G:
	mv = Fn1990(m, aC)
	a = m.M
	fU = mv
	goto bt
br:
	aC = base.F64_convert_i32_s(ce)
	goto bs
bv:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[118]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[2]))))
	cf = fV * 12
	P = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[4])))
	if uint32(mx) <= uint32(P) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3]))) = P + a5
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[5]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(P)>>4)))) = uint8(mA)
	if a5 == my {
		aj = P
		goto g
	}
	mB = 0
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mC+P, mB, a5)
	aj = P
	goto g
eu:
	mD = Fn2003(m, a5, 0)
	a = m.M
	aj = mD
	goto g
bw:
	cg = aj
	goto bx
by:
	f1 = fZ
	goto bz
I:
	mK = Fn1990(m, aD)
	a = m.M
	f5 = mK
	goto bD
bB:
	aD = base.F64_convert_i32_s(ch)
	goto bC
bF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[118]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[2]))))
	ci = f6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	mM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4])))
	if uint32(mM) <= uint32(Q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))) = Q + a6
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[5]))
	mP = 254
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(Q)>>4)))) = uint8(mP)
	if a6 == mN {
		ak = Q
		goto h
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mR+Q, mQ, a6)
	ak = Q
	goto h
ev:
	mS = Fn2003(m, a6, 0)
	a = m.M
	ak = mS
	goto h
bG:
	cj = ak
	goto bH
bI:
	gc = ga
	goto bJ
K:
	mZ = Fn1990(m, aE)
	a = m.M
	gg = mZ
	goto bN
bL:
	aE = base.F64_convert_i32_s(ck)
	goto bM
bP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[118]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<1)+uint32(_consts[2]))))
	cl = gh * 12
	R = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[4])))
	if uint32(m1) <= uint32(R) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3]))) = R + a7
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, _consts[5]))
	m4 = 254
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(R)>>4)))) = uint8(m4)
	if a7 == m2 {
		al = R
		goto i
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, m6+R, m5, a7)
	al = R
	goto i
ew:
	m7 = Fn2003(m, a7, 0)
	a = m.M
	al = m7
	goto i
bQ:
	cm = al
	goto bR
bS:
	gn = gl
	goto bT
M:
	ne = Fn1990(m, aF)
	a = m.M
	gs = ne
	goto bX
bV:
	aF = base.F64_convert_i32_s(cn)
	goto bW
bZ:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[118]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[2]))))
	co = gt * 12
	S = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	if uint32(ng) <= uint32(S) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))) = S + a8
	nh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[5]))
	nj = 254
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(S)>>4)))) = uint8(nj)
	if a8 == nh {
		am = S
		goto j
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nl+S, nk, a8)
	am = S
	goto j
ex:
	nm = Fn2003(m, a8, 0)
	a = m.M
	am = nm
	goto j
b0:
	cp = am
	goto b1
b2:
	gz = gx
	goto b3
O:
	nt = Fn1990(m, aG)
	a = m.M
	gD = nt
	goto b7
b5:
	aG = base.F64_convert_i32_s(cq)
	goto b6
b9:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[118]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[2]))))
	cr = gE * 12
	T = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	nv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	if uint32(nv) <= uint32(T) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3]))) = T + a9
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[5]))
	ny = 254
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(T)>>4)))) = uint8(ny)
	if a9 == nw {
		an = T
		goto k
	}
	nz = 0
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nA+T, nz, a9)
	an = T
	goto k
ey:
	nB = Fn2003(m, a9, 0)
	a = m.M
	an = nB
	goto k
ca:
	cs = an
	goto cb
cc:
	gK = gI
	goto cd
Q:
	nI = Fn1990(m, aH)
	a = m.M
	gO = nI
	goto ch
cf:
	aH = base.F64_convert_i32_s(ct)
	goto cg
cj:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[118]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[2]))))
	cu = gP * 12
	U = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	nK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[4])))
	if uint32(nK) <= uint32(U) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3]))) = U + ba
	nL = 0
	nM = *(*int32)(unsafe.Add(a, _consts[5]))
	nN = 254
	*(*uint8)(unsafe.Add(a, uint32(nM+int32(uint32(U)>>4)))) = uint8(nN)
	if ba == nL {
		ao = U
		goto l
	}
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nP+U, nO, ba)
	ao = U
	goto l
ez:
	nQ = Fn2003(m, ba, 0)
	a = m.M
	ao = nQ
	goto l
ck:
	cv = ao
	goto cl
cm:
	gV = gT
	goto cn
S:
	nX = Fn1990(m, aI)
	a = m.M
	gZ = nX
	goto cr
cp:
	aI = base.F64_convert_i32_s(cw)
	goto cq
ct:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[118]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[2]))))
	cx = g0 * 12
	V = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	nZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	if uint32(nZ) <= uint32(V) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3]))) = V + bb
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[5]))
	n2 = 254
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(V)>>4)))) = uint8(n2)
	if bb == n0 {
		ap = V
		goto m
	}
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, n4+V, n3, bb)
	ap = V
	goto m
eA:
	n5 = Fn2003(m, bb, 0)
	a = m.M
	ap = n5
	goto m
cu:
	cy = ap
	goto cv
cw:
	g6 = g4
	goto cx
U:
	oc = Fn1990(m, aJ)
	a = m.M
	ha = oc
	goto cB
cz:
	aJ = base.F64_convert_i32_s(cz)
	goto cA
cD:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[118]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[2]))))
	cA = hb * 12
	W = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	oe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	if uint32(oe) <= uint32(W) {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3]))) = W + bc
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[5]))
	oh = 254
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(W)>>4)))) = uint8(oh)
	if bc == of {
		aq = W
		goto n
	}
	oi = 0
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oj+W, oi, bc)
	aq = W
	goto n
eB:
	ok = Fn2003(m, bc, 0)
	a = m.M
	aq = ok
	goto n
cE:
	cB = aq
	goto cF
cG:
	hh = hf
	goto cH
cK:
	hr = hp
	goto cL
cM:
	hx = hv
	goto cN
cO:
	cG = 2147483647
	goto cP
X:
	hJ = cH + be
	hK = 2147483647
	if uint32(hJ) < uint32(hK) {
		goto eC
	}
	hL = hK
eD:
	hM = bd + hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hM))) = hC
	as = Y + 1
	goto Y
cR:
	hH = hF
	goto cS
eC:
	hL = hJ
	goto eD
cV:
	hV = hT
	goto cW
cY:
	h2 = h0
	goto cZ
y:
	ib = ia
	goto aS
aR:
	oR = 0
	oS = *(*int32)(unsafe.Add(a, _consts[0]))
	pW = *(*float64)(unsafe.Add(a, _consts[142]))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS+base.I32_trunc_sat_f64_u(pW)+bk)+4)))
	ia = oT
	goto y
c:
	return 0
z:
	ie = id
	goto aU
aT:
	o3 = 0
	o4 = *(*int32)(unsafe.Add(a, _consts[0]))
	pZ = *(*float64)(unsafe.Add(a, _consts[142]))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o4+base.I32_trunc_sat_f64_u(pZ)+bl)+4)))
	id = o5
	goto z
ar:
	o9 = 0
	pa = *(*int32)(unsafe.Add(a, _consts[0]))
	pb = *(*int32)(unsafe.Add(a, uint32(pa+in)))
	g = base.B2i32(pb == o9)
	goto b
A:
	cR = 0
	if ik != 1 {
		g = cR
		goto b
	}
	if ij&-129 != 67 {
		g = cR
		goto b
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(p4, float64(0)) != 0 {
		g = cR
		goto b
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(B)))
	im = base.I32_trunc_sat_f64_u(p5)
	if im != 0 {
		in = im
		goto ar
	}
	g = 1
	goto b
aX:
	p3 = *(*float64)(unsafe.Add(a, uint32(A)))
	il = base.I32_trunc_sat_f64_u(p3)
	if il != 0 {
		in = il
		goto ar
	}
	g = 1
	goto b
B:
	Fn872(m, bm, 1)
	a = m.M
	pj = 0
	pk = *(*int32)(unsafe.Add(a, _consts[134]))
	p7 = *(*float64)(unsafe.Add(a, _consts[136]))
	iD = base.I32_trunc_sat_f64_u(p7)
	iE = pk<<3 + iD
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto eE
	}
	iG = iF
eF:
	iH = bn + iG
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(iH))) = iC
	pl = 0
	pm = *(*int32)(unsafe.Add(a, _consts[134]))
	iI = pm + 1
	*(*int32)(unsafe.Add(a, _consts[134])) = iI
	iJ = iD
	iK = iI
	goto a3
a0:
	ix = iv
	goto a1
eE:
	iG = iE
	goto eF
}
func Fn923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ah, bn, bo, f, bp, bq, S, T, br, q, U, bs, c, V, W float64
	var bt, r, ai, bu, X, bv, d, bw, bx, by, aj float64
	var w, ak, x, al, am, bz, bA, an, Y, i, ao, bB, bC, bD, bE, j int64
	var s, ap, bF, bG, bH, Z, k, aq, bI, bJ, bK, bL, l, bM, bN, n int64
	var ar, bO, bP, bQ, as, bR, bS, bT, bU, at, au, t, av, bV, aw, ax int64
	var bW, b, y, bX, ay, az, aA, aB, bY, bZ, b0, aC, b1, b2, aD, aE int32
	var aF, u, aG, aH, aa, z, b3, b4, b5, b6, A, b7, aI, B, aJ, b8 int32
	var b9, aK, aL, ab, C, ca, cb, cc, cd, D, ce, aM, E, aN, cf, aO int32
	var aP, ac, F, cg, ch, ci, cj, G, ck, aQ, H, aR, cl, aS, aT, ad int32
	var I, cm, cn, co, cp, J, cq, aU, K, aV, cr, cs, ct, cu, cv, cw int32
	var cx, aW, aX, e, o, aY, p, aZ, g, cy, cz, a0, cA, L, cB, cC int32
	var cD, a1, cE, a2, a3, ae, a4, a5, af, N, cF, cG, cH, cI, v, cJ int32
	var a6, O, a7, a8, h, P, a9, cK, cL, ba, cM, cN, ag, cO, cP, cQ int32
	var bb, cR, bc, bd, Q, cS, cT, be, bf, cU, cV, cW, bg, bh, bi, bj int32
	var cX, bk, cY, bl, bm, cZ int32
	_, _, _ = bX, cu, cX
	R = float64(0)
	w = 0
	bW = m.G0
	b = bW - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[145])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	ah = R
r:
	*(*float64)(unsafe.Add(a, _consts[141])) = ah
	if y == 67 {
		goto s
	}
	ay = 195
t:
	*(*int32)(unsafe.Add(a, _consts[146])) = ay
	if y == 67 {
		goto u
	}
	ak = 195
v:
	*(*int64)(unsafe.Add(a, _consts[147])) = ak
	bn = *(*float64)(unsafe.Add(a, uint32(l0)))
	az = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, _consts[142])) = base.F64_convert_i32_u(az)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aA = Fn2106(m, b+240, b+224)
	a = m.M
	if aA != 2 {
		aC = aA
		goto w
	}
	if am == 2 {
		goto h
	}
	if am&4294967167 != 67 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(bo)
	if aB == 0 {
		f = R
		goto i
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aB)))
	aC = base.B2i32(b0 == bY)
w:
	if aC != 0 {
		f = R
		goto i
	}
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	f = base.F64_convert_i32_s(b2)
i:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aF = base.I32_trunc_sat_f64_s(f)
x:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = aF
	*(*int32)(unsafe.Add(a, _consts[138])) = l1
	*(*int32)(unsafe.Add(a, _consts[139])) = u
	*(*int32)(unsafe.Add(a, _consts[148])) = u
	*(*int32)(unsafe.Add(a, _consts[149])) = u
	*(*int32)(unsafe.Add(a, _consts[150])) = u
	*(*int32)(unsafe.Add(a, _consts[134])) = u
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	aa = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(b3) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = z + aH
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(b5)
	A = z
z:
	b7 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aI + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 8
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	base.MemoryFill(m, aI+aJ, int32(0), int32(64))
	b8 = 8
	*(*int64)(unsafe.Add(a, _consts[152])) = 72
	b9 = 0
	*(*float64)(unsafe.Add(a, _consts[153])) = base.F64_convert_i32_u(A)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	if uint32(ca) <= uint32(C) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3]))) = C + aL
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(C)>>4)))) = uint8(cc)
	D = C
B:
	ce = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aM + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b8
	aN = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	base.MemoryFill(m, aM+aN, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, _consts[154])) = 72
	cf = 0
	*(*float64)(unsafe.Add(a, _consts[155])) = base.F64_convert_i32_u(D)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	ac = aO * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(cg) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = F + aP
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(F)>>4)))) = uint8(ci)
	G = F
D:
	ck = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aQ + G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aR = G + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[156])) = 72
	cl = 0
	*(*float64)(unsafe.Add(a, _consts[157])) = base.F64_convert_i32_u(G)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[2]))))
	ad = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(cm) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = I + aT
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(I)>>4)))) = uint8(co)
	J = I
F:
	cq = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aU + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	aV = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[158])) = 72
	*(*float64)(unsafe.Add(a, _consts[159])) = base.F64_convert_i32_u(J)
	Fn924(m, b+416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn871(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[139]))
	cw = *(*int32)(unsafe.Add(a, _consts[140]))
	if cv < cw {
		goto G
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	cx = 0
	bp = *(*float64)(unsafe.Add(a, _consts[157]))
	aW = base.I32_trunc_sat_f64_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aW)
	bq = *(*float64)(unsafe.Add(a, _consts[153]))
	aX = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = e + aW
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY == cx {
		goto H
	}
	p = e + aX
	aZ = aY
	S = float64(0)
	g = 0
I:
	if base.F64_ne(S, base.F64_convert_i32_u(g)) != 0 {
		goto J
	}
	T = float64(0)
	Y = 0
	if uint32(aZ) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+cz+g<<3)))
	if i == 0 {
		q = T
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	q = base.F64_reinterpret_i64(i)
	j = 1
b:
	L = g | 1
	if g == 2147483646 {
		goto L
	}
	U = float64(0)
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cB) <= uint32(L) {
		c = U
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cC) <= uint32(L) {
		c = U
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cD+L<<3)))
	if s == 0 {
		c = U
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto M
	}
	c = base.F64_reinterpret_i64(s)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(c)
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	af = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cF) <= uint32(N) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = N + a5
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	v = N
P:
	cJ = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a6 + v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a7 = v + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a8 == 0 {
		goto Q
	}
	h = 0
	V = float64(0)
	P = e
	a9 = a8
R:
	if h == 2147483647 {
		goto l
	}
	if base.F64_ne(V, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	W = float64(0)
	Z = 0
	if uint32(a9) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cK) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(P+cL)))
	if k == 0 {
		r = W
		l = Z
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	r = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	cN = Fn2093(m, b+112, b+96)
	a = m.M
	if cN == 0 {
		goto T
	}
	ag = h + 1
	if h == 2147483646 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cO) <= uint32(ag) {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cP) <= uint32(ag) {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(P+cQ+8)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
W:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn2085(m, b+416, v, b+48)
	a = m.M
T:
	bc = h + 3
	ai = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(ai, base.F64_convert_i32_u(bd)) != 0 {
		h = bc
		V = ai
		P = P + 24
		a9 = bd
		goto R
	}
Q:
	Q = e + v
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	cX = 0
	bx = *(*float64)(unsafe.Add(a, _consts[160]))
	by = *(*float64)(unsafe.Add(a, _consts[159]))
	bk = base.I32_trunc_sat_f64_u(by)
	cY = *(*int32)(unsafe.Add(a, uint32(e+bk)))
	*(*int32)(unsafe.Add(a, uint32(e+ae*24+base.I32_trunc_sat_f64_u(bx))+4)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn2085(m, b+416, bk, b+16)
	a = m.M
Z:
	bl = g + 2
	aj = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(aj, base.F64_convert_i32_u(bm)) != 0 {
		aZ = bm
		S = aj
		g = bl
		goto I
	}
H:
	m.G0 = b + 432
	return cs
q:
	ah = float64(1)
	goto r
s:
	ay = 67
	goto t
u:
	ak = 67
	goto v
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	aD = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	aE = aD
ad:
	aF = aE
	goto x
aa:
	aD = -2147483648
	goto ab
ac:
	aE = 0
	goto ad
y:
	b6 = Fn2003(m, aH, 72)
	a = m.M
	A = b6
	goto z
A:
	cd = Fn2003(m, aL, 72)
	a = m.M
	D = cd
	goto B
C:
	cj = Fn2003(m, aP, 72)
	a = m.M
	G = cj
	goto D
E:
	cp = Fn2003(m, aT, 72)
	a = m.M
	J = cp
	goto F
a:
	return 0
G:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = 4673898585350209536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn902(m, b, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = br
	j = bE
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn656(m, b+416, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
K:
	if i&4398046511104 != 0 {
		a0 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	q = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	j = int64(uint64(i)>>43) & 255
	goto b
n:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = bs
	goto c
L:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn656(m, b+416, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto n
M:
	if s&4398046511104 != 0 {
		a1 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ae
	}
	a2 = 2147483647
af:
	if base.F64_ne(c, c) != 0 {
		goto ag
	}
	a3 = a2
ah:
	ae = a3
	goto N
ae:
	a2 = -2147483648
	goto af
ag:
	a3 = 0
	goto ah
O:
	cI = Fn2003(m, a5, 72)
	a = m.M
	v = cI
	goto P
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = bt
	l = bL
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn656(m, b+416, b+144, b+128)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
S:
	if k&4398046511104 != 0 {
		ba = b + 416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto g
U:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn656(m, b+352, b+80, b+64)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		bb = b + 416
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	be = e + ae*24
	bf = 0
	bu = *(*float64)(unsafe.Add(a, _consts[160]))
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bu))+1)) = uint8(bf)
	X = float64(0)
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cU == bf {
		d = X
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cV == 0 {
		d = X
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cW)))
	if t == 0 {
		d = X
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	d = base.F64_reinterpret_i64(t)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bj = base.I32_trunc_sat_f64_s(d)
aj:
	bw = *(*float64)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bw))+4)) = bj + 1
	goto Z
X:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = 4673907381443231744
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn902(m, b, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if t&4398046511104 != 0 {
		bg = b + 416
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = bv
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	bh = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	bi = bh
an:
	bj = bi
	goto aj
ak:
	bh = -2147483648
	goto al
am:
	bi = 0
	goto an
}
func Fn961(m *base.Module, l0 int32) {
	a := m.M
	var z, b, d, l, n, o, j, g, A, B, C, h, c, D, p, E int32
	var F, q, r, s, G, t, H, u, I, J int32
	var v, e, f, w, x, K, L, i, y, N int64
	var k float64
	z = m.G0
	b = z - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	n = 7
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[2]))))
	j = l * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(A) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = g + o
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(g)>>4)))) = uint8(n)
	h = g
c:
	c = d + h
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+2)) = p
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 33686018
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	F = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	q = h + p
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto d
	}
	s = r
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 7
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(G)
	t = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+90)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(c)+94)) = uint16(t)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = f
	H = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(H)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))) = -536561674306560
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = -536561674306368
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))) = -536561674306384
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))) = -536561674306400
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))) = -536561674306408
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))) = -536561674306656
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))) = -536561674306424
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = -536561674306432
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[170]))) = -536561674306456
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))) = -536561674306472
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[172]))) = -536561674306488
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[173]))) = -536561674306496
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = -536561674306504
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = -536561674306520
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[176]))) = -536561674306536
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))) = -536561674306544
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = 4508478710218768
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = 4697259221710798848
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1003(m, b+80, b+48, 1049624, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn681(m, b+80, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 144
	return
b:
	C = Fn2003(m, o, n)
	a = m.M
	h = C
	goto c
d:
	s = q
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto g
a:
	return
}
func Fn974(m *base.Module) int32 {
	b := m.M
	var am, a, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var c, d, e, f, g, h, i, aG, aH, j, k, l, n, aI, aJ, o int64
	var p, q, r, aK, aL, s, t, u, v, aM, aN, w, x, y, z, aO int64
	var aP, A, B, C, D, aQ, aR, E, F, G, H, aS, aT, I, J, K int64
	var L, aU, aV, N, O, P, Q, aW, aX, R, S, T, U, aY, aZ, V int64
	var W, X, Y, a0, a1, Z, aa, ab, ac, a2, a3, ad, ae, af, ag, a4 int64
	var a5, ah, ai, aj, ak, a6, a7, al, a8, a9, ba, bb, bc int64
	am = m.G0
	a = am - 1264
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	an = *(*int32)(unsafe.Add(b, _consts[180]))
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[180])) = 1
	d = 4678804606233346048
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e
	Fn662(m, a+1248, a+720)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f
	g = 4676868366256832512
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g
	h = 4678982727117045760
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aH
	Fn724(m, a+1184, a+704, a+688, a+672, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = 4676847475535904768
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = k
	l = 4678999219791462400
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aJ
	Fn724(m, a+1184, a+656, a+640, a+624, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = 4676970620838215680
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = p
	q = 4678979428582162432
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = r
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aL
	Fn724(m, a+1184, a+608, a+592, a+576, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = 4676972819861471232
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = t
	u = 4678971732000768000
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aN
	Fn724(m, a+1184, a+560, a+544, a+528, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 4676975018884726784
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	y = 4678980528093790208
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aP
	Fn724(m, a+1184, a+512, a+496, a+480, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 4675784247791845376
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = B
	C = 4678983826628673536
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aR
	Fn724(m, a+1184, a+464, a+448, a+432, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = 4675777650722078720
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = F
	G = 4678981627605417984
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = H
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aT
	Fn724(m, a+1184, a+416, a+400, a+384, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 4675768854629056512
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = J
	K = 4678976130047279104
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aV
	Fn724(m, a+1184, a+368, a+352, a+336, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 4676976118396354560
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = O
	P = 4678977229558906880
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Q
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aX
	Fn724(m, a+1184, a+320, a+304, a+288, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = 4675757859512778752
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = S
	T = 4678975030535651328
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = U
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	Fn724(m, a+1184, a+272, a+256, a+240, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = 4676979416931237888
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = W
	X = 4678973931024023552
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	Fn724(m, a+1184, a+224, a+208, a+192, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = 4676982715466121216
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aa
	ab = 4678972831512395776
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a3
	Fn724(m, a+1184, a+176, a+160, a+144, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ad = 4675791944373239808
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ae
	af = 4678978329070534656
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a5
	Fn724(m, a+1184, a+128, a+112, a+96, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ah = 4675806238024400896
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	aj = 4678998120279834624
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	Fn724(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = 4644477853214179328
	aD = Fn975(m)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(aD)
	al = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bc
	Fn724(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = a + 1264
	return 62368
a:
	return 0
}
func Fn989(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[181]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[181])) = 1
	d = 4678813402326368256
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn662(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4677069576884715520
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[182]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[183]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn724(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4677072875419598848
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[184]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[185]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn724(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4677075074442854400
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[186]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[187]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn724(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[188]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[189]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn724(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4676912346721943552
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[190]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[191]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn724(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4677083870535876608
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[192]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[193]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn724(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4676922242326593536
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[194]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[195]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn724(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4677089368094015488
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[196]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[197]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn724(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4677091567117271040
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[198]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[199]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn724(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4676924441349849088
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[200]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[201]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn724(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4677093766140526592
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[202]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[203]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn724(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4677095965163782144
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[204]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[205]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn724(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4677098164187037696
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[206]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[207]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn724(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4677103661745176576
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[208]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[209]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn724(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4677109159303315456
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[210]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[211]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn724(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4677114656861454336
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[212]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[213]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn724(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4677116855884709888
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4679431877616992256
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn724(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4644477853214179328
	aC = Fn990(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn724(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 62432
a:
	return 0
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b3, b4, b5, b6, ak, al, am, an, ao, t, ap, aq, b7, b8, b9 int64
	var ca, cb, ar, as, at, au, av, u, aw, ax, cc, cd, ce, ay, cf, cg int64
	var ch, ci, cj, ck, cl, az, cm, cn, co, cp, cq, cr, cs, aA, ct, cu int64
	var aB, cv, cw, cx, cy, cz, cA, aC, aD, aE, aF, aG, v, aH, aI, cB int64
	var cC, cD, cE, cF, aJ, aK, aL, aM, aN, w, aO, aP, cG, cH, cI, cJ int64
	var cK, aQ, aR, aS, aT, aU, x, aV, aW, cL, cM, cN, aX, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, aY, aZ, a0, a1, a2, y, a3, a4, cX, cY int64
	var cZ, z, a5, a6, c0, c1, c2, c3 int64
	var c4, b, c5, A, k, S, a7, a8, a9, T, B, c6, c7, c8, l, C int32
	var ba, c9, bb, da, U, bc, bd, db, dc, be, dd, de, bf, bg, bh, V int32
	var D, df, dg, dh, n, E, bi, di, bj, dj, W, bk, bl, dk, dl, bm int32
	var dm, o, d, F, bn, dn, bo, bp, bq, X, G, do, dp, dq, H, Y int32
	var br, bs, bt, I, bu, dr, ds, dt, Z, bv, bw, bx, aa, J, du, dv int32
	var dw, p, K, by, dx, bz, dy, ab, bA, bB, dz, dA, bC, dB, dC, bD int32
	var bE, bF, ac, L, dD, dE, dF, q, N, bG, dG, bH, dH, ad, bI, bJ int32
	var dI, dJ, bK, dK, bL, bM, bN, ae, O, dL, dM, dN, r, P, bO, dO int32
	var bP, dP, af, bQ, bR, dQ, dR, bS, dS, dT, bT, bU, bV, ag, Q, dU int32
	var dV, dW, s, R, bW, dX, bX, dY, ah, bY, bZ, dZ, d0, b0, d1, d2 int32
	var d3, d4, e, f, ai, b1, d5, aj, b2, d6, d7, g, h, i, d8, j float64
	var d9, ea float64
	c = 0
	c4 = m.G0
	b = c4 - 848
	m.G0 = b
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
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c5 != 0 {
		goto l
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(d3) != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	k = A + l1
	d4 = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(S)
	switch S + -67 {
	case 0:
		goto B
	case 1, 2, 3, 4:
		goto C
	case 5:
		goto D
	default:
	}
	if S == 195 {
		goto E
	}
C:
	Fn2001(m, 42, 33472)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 848
	return
d:
	d9 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d9
	ea = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ea
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn1946(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto m
E:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[2]))))
	ag = bT * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(dU) <= uint32(Q) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = Q + bV
	dV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(Q)>>4)))) = uint8(bU)
	s = Q
G:
	R = A + s
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	bW = b + 192
	j = *(*float64)(unsafe.Add(a, uint32(bW)))
	aY = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto e
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	a0 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a0) {
		goto I
	}
	a1 = a0
J:
	y = a1
n:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = d0 + s
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if y == 0 {
		goto K
	}
	a3 = y
L:
	*(*int64)(unsafe.Add(a, uint32(b0+dZ)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(s)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	cX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	Fn895(m, b+768, b+176, b+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto d
l:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ai
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay != 1 {
		goto M
	}
	if F != 1 {
		goto b
	}
	if base.F64_ne(b1, ai) != 0 {
		goto b
	}
o:
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	d5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d5
N:
	bo = 7
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[2]))))
	X = bp * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(do) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = G + bq
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(G)>>4)))) = uint8(bo)
	H = G
P:
	Y = o + H
	*(*int64)(unsafe.Add(a, uint32(Y))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	br = H + 16
	bs = 2147483647
	if uint32(br) < uint32(bs) {
		goto Q
	}
	bt = bs
R:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(H)
	aj = *(*float64)(unsafe.Add(a, uint32(d)+56))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aj
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az != 1 {
		goto S
	}
	if I != 1 {
		goto c
	}
	if base.F64_ne(b2, aj) != 0 {
		goto c
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d6
T:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	aB = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	Fn671(m, b+752, b+464, b+448, 132808088)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	Fn681(m, b+832, b+432, b+416)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d7
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(Z)
	switch Z + -67 {
	case 0:
		goto U
	case 1, 2, 3, 4:
		goto V
	case 5:
		goto W
	default:
	}
	if Z == 195 {
		goto X
	}
V:
	Fn2001(m, 42, 33472)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bg = 72
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	V = bf * 12
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	df = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(df) <= uint32(D) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = D + bh
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(D)>>4)))) = uint8(bg)
	n = D
Z:
	E = A + n
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	bi = b + 96
	f = *(*float64)(unsafe.Add(a, uint32(bi)))
	ar = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto f
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aa
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto ab
	}
	au = at
ac:
	u = au
q:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = dl + n
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if u == 0 {
		goto ad
	}
	aw = u
ae:
	*(*int64)(unsafe.Add(a, uint32(bm+dk)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(n)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	Fn940(m, b+768, b+80, b+64)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto d
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[2]))))
	T = a7 * 12
	B = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	c6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(c6) <= uint32(B) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = B + a9
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(B)>>4)))) = uint8(a8)
	l = B
ag:
	C = A + l
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	ba = b + 144
	e = *(*float64)(unsafe.Add(a, uint32(ba)))
	ak = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ah
	}
	am = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(am) {
		goto ai
	}
	an = am
aj:
	t = an
r:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	be = dc + l
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if t == 0 {
		goto ak
	}
	ap = t
al:
	*(*int64)(unsafe.Add(a, uint32(be+db)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	Fn655(m, b+768, b+128, b+112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
af:
	c8 = Fn2003(m, a9, a8)
	a = m.M
	l = c8
	goto ag
g:
	t = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto r
ah:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
am:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
an:
	t = base.I64_extend_i32_u(bd) | -2212217395085312
	goto r
ai:
	an = 9221120237041090560
	goto aj
s:
	c9 = 0
	bb = Fn1981(m, c9, 4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bb + da
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(e, float64(0))
	if uint64(ao) < 4294967296 {
		goto ao
	}
	bc = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bc
	bd = bb
	goto an
ao:
	bc = 1
	goto ap
ak:
	ap = -2243003720663040
	goto al
a:
	return
Y:
	dh = Fn2003(m, bh, bg)
	a = m.M
	n = dh
	goto Z
f:
	u = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ar:
	u = base.I64_extend_i32_u(bl) | -2212217395085312
	goto q
ab:
	au = 9221120237041090560
	goto ac
t:
	di = 0
	bj = Fn1981(m, di, 4)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bj + dj
	av = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(f, float64(0))
	if uint64(av) < 4294967296 {
		goto as
	}
	bk = 2
at:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bk
	bl = bj
	goto ar
as:
	bk = 1
	goto at
ad:
	aw = -2243003720663040
	goto ae
b:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	goto N
M:
	bn = base.I32_wrap_i64(ay)
	if bn&-129 != 67 {
		goto au
	}
	if F&127 == 67 {
		goto av
	}
au:
	if bn != F {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(ai) {
		goto o
	}
	goto b
av:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	dn = Fn2093(m, b+528, b+512)
	a = m.M
	if dn == 0 {
		goto b
	}
	goto o
O:
	dq = Fn2003(m, bq, bo)
	a = m.M
	H = dq
	goto P
Q:
	bt = br
	goto R
c:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	goto T
S:
	bu = base.I32_wrap_i64(az)
	if bu&-129 != 67 {
		goto aw
	}
	if I&127 == 67 {
		goto ax
	}
aw:
	if bu != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(aj) {
		goto p
	}
	goto c
ax:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cp
	dr = Fn2093(m, b+496, b+480)
	a = m.M
	if dr == 0 {
		goto c
	}
	goto p
h:
	d8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d8
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	cO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn1946(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto m
X:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[2]))))
	ae = bL * 12
	O = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(dL) <= uint32(O) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = O + bN
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(O)>>4)))) = uint8(bM)
	r = O
az:
	P = o + r
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cK
	bO = b + 400
	i = *(*float64)(unsafe.Add(a, uint32(bO)))
	aQ = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto i
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aA
	}
	aS = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aS) {
		goto aB
	}
	aT = aS
aC:
	x = aT
u:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = dR + r
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if x == 0 {
		goto aD
	}
	aV = x
aE:
	*(*int64)(unsafe.Add(a, uint32(bS+dQ)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(r)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	cL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	Fn895(m, b+720, b+384, b+368)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto h
U:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[2]))))
	ac = bD * 12
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(dD) <= uint32(L) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = L + bF
	dE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(L)>>4)))) = uint8(bE)
	q = L
aG:
	N = o + q
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	bG = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(bG)))
	aJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto j
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aH
	}
	aL = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aL) {
		goto aI
	}
	aM = aL
aJ:
	w = aM
v:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = dJ + q
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	if w == 0 {
		goto aK
	}
	aO = w
aL:
	*(*int64)(unsafe.Add(a, uint32(bK+dI)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(q)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	cG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn940(m, b+720, b+288, b+272)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto h
W:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[2]))))
	aa = bv * 12
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(du) <= uint32(J) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = J + bx
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(J)>>4)))) = uint8(bw)
	p = J
aN:
	K = o + p
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	cz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	by = b + 352
	g = *(*float64)(unsafe.Add(a, uint32(by)))
	aC = *(*int64)(unsafe.Add(a, uint32(by)+8))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto k
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aO
	}
	aE = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aE) {
		goto aP
	}
	aF = aE
aQ:
	v = aF
w:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = dA + p
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	if v == 0 {
		goto aR
	}
	aH = v
aS:
	*(*int64)(unsafe.Add(a, uint32(bC+dz)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(p)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	cB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	Fn655(m, b+720, b+336, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto h
aM:
	dw = Fn2003(m, bx, bw)
	a = m.M
	p = dw
	goto aN
k:
	v = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
aO:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aT:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aU:
	v = base.I64_extend_i32_u(bB) | -2212217395085312
	goto w
aP:
	aF = 9221120237041090560
	goto aQ
x:
	dx = 0
	bz = Fn1981(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bz + dy
	aG = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(g, float64(0))
	if uint64(aG) < 4294967296 {
		goto aV
	}
	bA = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bA
	bB = bz
	goto aU
aV:
	bA = 1
	goto aW
aR:
	aH = -2243003720663040
	goto aS
aF:
	dF = Fn2003(m, bF, bE)
	a = m.M
	q = dF
	goto aG
j:
	w = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
aH:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
aX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aY:
	w = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto v
aI:
	aM = 9221120237041090560
	goto aJ
y:
	dG = 0
	bH = Fn1981(m, dG, 4)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bH + dH
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(h, float64(0))
	if uint64(aN) < 4294967296 {
		goto aZ
	}
	bI = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bI
	bJ = bH
	goto aY
aZ:
	bI = 1
	goto a0
aK:
	aO = -2243003720663040
	goto aL
ay:
	dN = Fn2003(m, bN, bM)
	a = m.M
	r = dN
	goto az
i:
	x = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto u
aA:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
a1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a2:
	x = base.I64_extend_i32_u(bR) | -2212217395085312
	goto u
aB:
	aT = 9221120237041090560
	goto aC
z:
	dO = 0
	bP = Fn1981(m, dO, 4)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bP + dP
	aU = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(i, float64(0))
	if uint64(aU) < 4294967296 {
		goto a3
	}
	bQ = 2
a4:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bQ
	bR = bP
	goto a2
a3:
	bQ = 1
	goto a4
aD:
	aV = -2243003720663040
	goto aE
F:
	dW = Fn2003(m, bV, bU)
	a = m.M
	s = dW
	goto G
e:
	y = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
a5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a6:
	y = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto n
I:
	a1 = 9221120237041090560
	goto J
A:
	dX = 0
	bX = Fn1981(m, dX, 4)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bX + dY
	a2 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.F64_lt(j, float64(0))
	if uint64(a2) < 4294967296 {
		goto a7
	}
	bY = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bY
	bZ = bX
	goto a6
a7:
	bY = 1
	goto a8
K:
	a3 = -2243003720663040
	goto L
}
func Fn2101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fg, b, W, fh, fi, b6, b7, b8, b9, X, fj, fk, fl, aL, fm, fn int32
	var p, fo, ca, cb, Y, fp, fq, fr, h, fs, ft, cc, fu, Z, cd, i int32
	var D, E, ce, cf, fv, q, F, fw, fx, fy, aM, fz, cg, aN, aa, fA int32
	var fB, ch, fC, fD, fE, fF, ci, cj, aO, ab, fG, fH, fI, ck, fJ, r int32
	var G, fK, fL, fM, aP, fN, cl, aQ, ac, fO, fP, cm, fQ, fR, fS, fT int32
	var H, fU, cn, co, cp, cq, cr, cs, ct, cu, fV, s, I, fW, fX, fY int32
	var aR, fZ, cv, aS, ad, f0, f1, cw, f2, f3, f4, f5, cx, cy, aT, ae int32
	var f6, f7, f8, cz, f9, t, J, ga, gb, gc, aU, gd, cA, aV, af, ge int32
	var gf, cB, gg, gh, gi, gj, f, gk, ag, cC, ah, cD, cE, gl, cF, aW int32
	var aX, ai, aY, aj, gm, cG, gn, cH, gp, gq, aZ, a0, cI, a1, a2, cJ int32
	var gr, cK, ak, cL, a3, gs, gt, gu, cM, u, v, cN, g, d, K, gv int32
	var cO, cP, gw, w, L, gx, gy, gz, a4, gA, cQ, a5, al, gB, gC, cR int32
	var gD, gE, gF, gG, cS, cT, a6, am, gH, gI, gJ, cU, gK, x, N, gL int32
	var gM, gN, a7, gO, cV, a8, an, gP, gQ, cW, gR, gS, gT, gU, O, gV int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, gW, y, P, gX, gY, gZ, a9, g0 int32
	var c5, ba, ao, g1, g2, c6, g3, g4, g5, g6, c7, c8, bb, ap, g7, g8 int32
	var g9, c9, ha, z, Q, hb, hc, hd, bc, he, da, bd, aq, hf, hg, db int32
	var hh, hi, hj, hk, c, j, dc, dd, de, be, bf, df, ar, as, at, hl int32
	var dg, hm, dh, hn, ho, bg, bh, di, bi, bj, dj, hp, dk, dl, bk, dm int32
	var hq, dn, bl, bm, au, bn, av, hr, do, hs, dp, ht, hu, bo, bp, dq int32
	var bq, br, dr, hv, ds, dt, hw, R, du, dv, dw, S, A, hx, bs, dx int32
	var dy, hy, B, T, hz, hA, hB, bt, hC, dz, bu, aw, hD, hE, dA, hF int32
	var hG, hH, hI, dB, dC, bv, ax, hJ, hK, hL, dD, hM, C, U, hN, hO int32
	var hP, bw, hQ, dE, bx, ay, hR, hS, dF, hT, hU, hV, hW, az, hX, hY int32
	var dG int32
	var dH, hZ, h0, by, h1, h2, dI, bz, h3, h4, dJ, dK, bA, dL, bB, dM int64
	var dN, aA, dO, dP, dQ, h5, h6, h7, dR, bC, h8, h9, dS, dT, bD, dU int64
	var bE, dV, dW, aB, dX, dY, dZ, ia, ib, ic, d0, bF, id, ie, d1, d2 int64
	var bG, d3, bH, d4, d5, aC, d6, d7, d8, ig, ih, ii, d9, bI, ij, ik int64
	var ea, eb, bJ, ec, bK, ed, ee, aD, ef, eg, eh, il, bL, aE, e, k int64
	var im, ei, ej, in, io, ek, ip, iq, el, bM, ir, is, em, en, bN, eo int64
	var bO, ep, eq, aF, er, es, et, it, iu, iv, eu, bP, iw, ix, ev, ew int64
	var bQ, ex, bR, ey, ez, aG, eA, eB, eC, iy, iz, iA, eD, bS, iB, iC int64
	var eE, eF, bT, eG, bU, eH, eI, aH, eJ, eK, eL, iD, iE, iF, eM, bV int64
	var iG, iH, eN, eO, bW, eP, bX, eQ, eR, aI, eS, eT, eU, iI, bY, V int64
	var l, eV, iJ, iK, eW, bZ, iL, iM, eX, eY, b0, eZ, b1, e0, e1, aJ int64
	var e2, e3, e4, iN, iO, iP, e5, b2, iQ, iR, e6, e7, b3, e8, b4, e9 int64
	var fa, aK, fb, fc, fd, iS int64
	var iT, iU, fe, b5, n, iV, iW, o, ff, iX, iY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fo, fs, fx, fC, fF, fL, fQ, fT, fX, f2, f5, gb, gg, gj, gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gD, gG, gM, gR, gU, gY, g3, g6, hc, hh, hk, hA, hF, hI, hO
	_, _ = hT, hW
	fg = m.G0
	b = fg - 64
	m.G0 = b
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dH != 1 {
		goto K
	}
	iT = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn2098(m, l0, iT)
	a = m.M
f:
	m.G0 = b + 64
	return
K:
	W = base.I32_wrap_i64(dH)
	if W&-129 == 67 {
		hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h0
		goto f
	}
	switch W {
	case 0:
		S = 33561688
		goto c
	case 1, 3, 4, 5, 6:
		goto g
	case 2:
		goto L
	case 7:
		goto M
	default:
	}
	if W != 72 {
		goto g
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	iU = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = base.I32_trunc_sat_f64_u(iU)
	b7 = *(*int32)(unsafe.Add(a, uint32(fi+b6)))
	b8 = 195
	b9 = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(fj) <= uint32(X) {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = X + b9
	fk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(X)>>4)))) = uint8(b8)
	aL = X
O:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+fn))) = fm
	fe = base.F64_convert_i32_u(aL)
	if 1 <= b7 {
		goto P
	}
	eV = 195
	ff = fe
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*float64)(unsafe.Add(a, uint32(l0))) = ff
	goto f
c:
	A = 0
R:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if hx != 0 {
		A = A + 1
		goto R
	}
	bs = A + 0
	dx = A + 4
	if uint32(dx) < 8193 {
		goto S
	}
	dy = 195
	hy = m.G0
	B = hy - 32
	m.G0 = B
	T = dx
m:
	hz = *(*int32)(unsafe.Add(a, _consts[6]))
	if hz != 0 {
		goto T
	}
	Fn2005(m)
	a = m.M
	goto m
g:
	if W == 6 {
		goto U
	}
	dw = 33561710
V:
	S = dw
	goto c
M:
	iY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iY) != 0 {
		goto g
	}
	S = 33561572
	goto c
L:
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iX) != 0 {
		goto W
	}
	dv = 33561586
X:
	S = dv
	goto c
N:
	fl = Fn2003(m, b9, b8)
	a = m.M
	aL = fl
	goto O
P:
	by = 195
	b5 = fe
	p = 0
Y:
	if p == 0 {
		e = by
		n = b5
		goto n
	}
	fo = 0
	ca = 195
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	fp = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(fp) <= uint32(Y) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = Y + cb
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(Y)>>4)))) = uint8(ca)
	h = Y
aa:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = h + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = 1
	fu = 44
	*(*uint8)(unsafe.Add(a, uint32(cc+4))) = uint8(fu)
	Z = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(cd+h)))
	D = *(*int32)(unsafe.Add(a, uint32(cd+Z)))
	E = i + D
	if by != 195 {
		goto ab
	}
	ce = E + 4
	if uint32(ce) < 8193 {
		goto ac
	}
	cf = 195
	fv = m.G0
	q = fv - 32
	m.G0 = q
	F = ce
o:
	fw = *(*int32)(unsafe.Add(a, _consts[6]))
	if fw != 0 {
		goto ad
	}
	Fn2005(m)
	a = m.M
	goto o
ae:
	eV = l
	ff = o
	goto Q
n:
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cL + b6
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(gs) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(gt) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cL+gu+p<<3)))
	if k == 0 {
		l = e
		o = n
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
p:
	in = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	Fn2101(m, b+24, b+8)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+24))
	u = base.I32_trunc_sat_f64_u(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(cN+v)))
	d = *(*int32)(unsafe.Add(a, uint32(cN+u)))
	K = g + d
	gv = base.B2i32(e != 195)
	if e != 195 {
		goto q
	}
	if ek != 195 {
		goto q
	}
	cO = K + 4
	if uint32(cO) < 8193 {
		goto ag
	}
	cP = 195
	gw = m.G0
	w = gw - 32
	m.G0 = w
	L = cO
r:
	gx = *(*int32)(unsafe.Add(a, _consts[6]))
	if gx != 0 {
		goto ah
	}
	Fn2005(m)
	a = m.M
	goto r
Z:
	fr = Fn2003(m, cb, ca)
	a = m.M
	h = fr
	goto aa
d:
	e = aE
	n = base.F64_convert_i32_u(ak)
	goto n
ab:
	cs = E << 1
	ct = cs + 4
	if uint32(ct) < 8193 {
		goto ai
	}
	cu = 67
	fV = m.G0
	s = fV - 32
	m.G0 = s
	I = ct
s:
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	if fW != 0 {
		goto aj
	}
	Fn2005(m)
	a = m.M
	goto s
h:
	fU = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	co = cn + H
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	if D == fU {
		goto ak
	}
	cp = 4
	base.MemoryCopy(m, co+cp, cn+Z+cp, D)
ak:
	if i == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = 4
	base.MemoryCopy(m, cq+H+D+cr, cq+h+cr, i)
al:
	aE = 195
	ak = H
	goto d
ac:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+11)>>3))+uint32(_consts[118]))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[2]))))
	aO = ci * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	fG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(fG) <= uint32(ab) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = ab + cj
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	fI = 195
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(ab)>>4)))) = uint8(fI)
	H = ab
	goto h
an:
	H = ch
	goto h
ao:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fD
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	h5 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(h5) >> 20)
	fE = *(*int32)(unsafe.Add(a, _consts[121]))
	fF = Fn1975(m, fE, 33561946, q)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = q + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = aa + cg
	fB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(aa)>>4)))) = uint8(cf)
	ch = aa
	goto t
ad:
	fx = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[122]))
	h2 = *(*int64)(unsafe.Add(a, _consts[123]))
	dI = h1 + h2
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	h3 = *(*int64)(unsafe.Add(a, _consts[125]))
	if h3 < 51 {
		bB = bz
		goto aq
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[126]))
	dJ = h4 << 1
	dK = 134217728
	if dJ < dK {
		goto ar
	}
	bA = dK
as:
	if bz < bA {
		goto at
	}
	dL = bz
au:
	bB = dL
aq:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(dN) < uint64(dM) {
		goto av
	}
	aA = 0
aw:
	dO = 1048576
	if uint64(dO) < uint64(aA) {
		goto ax
	}
	dP = dO
ay:
	if uint64(aA) < uint64(bB) {
		goto az
	}
	dQ = bB
aA:
	if dI < dQ {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, dI)
	a = m.M
aB:
	if uint32(F) < 8193 {
		goto aC
	}
	fy = Fn2025(m, F, cf)
	a = m.M
	ch = fy
	goto t
ar:
	bA = dJ
	goto as
at:
	dL = bA
	goto au
av:
	aA = int64(uint64(dM-dN) >> 2)
	goto aw
ax:
	dP = aA
	goto ay
az:
	dQ = dP
	goto aA
aC:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[118]))))
	fz = Fn2023(m, aM)
	a = m.M
	if fz == 0 {
		goto ao
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[2]))))
	aN = aM * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(fA) <= uint32(aa) {
		F = cg
		goto o
	}
	goto ap
am:
	ck = 195
	fJ = m.G0
	r = fJ - 32
	m.G0 = r
	G = cj
u:
	fK = *(*int32)(unsafe.Add(a, _consts[6]))
	if fK != 0 {
		goto aD
	}
	Fn2005(m)
	a = m.M
	goto u
aE:
	H = cm
	goto h
aF:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fR
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	ia = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ia) >> 20)
	fS = *(*int32)(unsafe.Add(a, _consts[121]))
	fT = Fn1975(m, fS, 33561946, r)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = r + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3]))) = ac + cl
	fP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(ac)>>4)))) = uint8(ck)
	cm = ac
	goto v
aD:
	fL = 0
	h6 = *(*int64)(unsafe.Add(a, _consts[122]))
	h7 = *(*int64)(unsafe.Add(a, _consts[123]))
	dR = h6 + h7
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	h8 = *(*int64)(unsafe.Add(a, _consts[125]))
	if h8 < 51 {
		bE = bC
		goto aH
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[126]))
	dS = h9 << 1
	dT = 134217728
	if dS < dT {
		goto aI
	}
	bD = dT
aJ:
	if bC < bD {
		goto aK
	}
	dU = bC
aL:
	bE = dU
aH:
	dV = 134217728
	dW = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(dW) < uint64(dV) {
		goto aM
	}
	aB = 0
aN:
	dX = 1048576
	if uint64(dX) < uint64(aB) {
		goto aO
	}
	dY = dX
aP:
	if uint64(aB) < uint64(bE) {
		goto aQ
	}
	dZ = bE
aR:
	if dR < dZ {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, dR)
	a = m.M
aS:
	if uint32(G) < 8193 {
		goto aT
	}
	fM = Fn2025(m, G, ck)
	a = m.M
	cm = fM
	goto v
aI:
	bD = dS
	goto aJ
aK:
	dU = bD
	goto aL
aM:
	aB = int64(uint64(dV-dW) >> 2)
	goto aN
aO:
	dY = aB
	goto aP
aQ:
	dZ = dY
	goto aR
aT:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[118]))))
	fN = Fn2023(m, aP)
	a = m.M
	if fN == 0 {
		goto aF
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	aQ = aP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if uint32(fO) <= uint32(ac) {
		G = cl
		goto u
	}
	goto aG
i:
	gk = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = ag + f
	*(*int32)(unsafe.Add(a, uint32(cC))) = E
	ah = D << 1
	if ah == gk {
		goto aU
	}
	cD = 4
	base.MemoryCopy(m, cC+cD, ag+Z+cD, ah)
aU:
	bL = 67
	if i == 0 {
		aE = bL
		ak = f
		goto d
	}
	cE = i & 3
	gl = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i) < 4 {
		a0 = gl
		goto aV
	}
	aW = 0
	aX = ag + ah
aW:
	ai = aX + f
	aY = 4
	aj = cF + h + aW
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aY))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aY))) = uint16(gm)
	cG = 6
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cG))) = uint16(gn)
	cH = 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cG))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cH))) = uint16(gp)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+7))))
	*(*uint16)(unsafe.Add(a, uint32(ai+10))) = uint16(gq)
	aZ = aW + aY
	if i&-4 != aZ {
		aW = aZ
		aX = aX + cH
		goto aW
	}
	if cE == 0 {
		aE = bL
		ak = f
		goto d
	}
	a0 = aZ
aV:
	cI = 4
	a1 = ag + (f + a0<<1 + ah) + cI
	a2 = cF + (a0 + h) + cI
	cJ = cE
aX:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(gr)
	cK = cJ + -1
	if cK != 0 {
		a1 = a1 + 2
		a2 = a2 + 1
		cJ = cK
		goto aX
	}
	aE = bL
	ak = f
	goto d
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs+11)>>3))+uint32(_consts[118]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[2]))))
	aT = cx * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if uint32(f6) <= uint32(ae) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3]))) = ae + cy
	f7 = *(*int32)(unsafe.Add(a, _consts[5]))
	f8 = 67
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(ae)>>4)))) = uint8(f8)
	f = ae
	goto i
aZ:
	f = cw
	goto i
a0:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	ig = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(ig) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[121]))
	f5 = Fn1975(m, f4, 33561946, s)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = s + 32
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3]))) = ad + cv
	f1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(ad)>>4)))) = uint8(cu)
	cw = ad
	goto w
aj:
	fX = 0
	ib = *(*int64)(unsafe.Add(a, _consts[122]))
	ic = *(*int64)(unsafe.Add(a, _consts[123]))
	d0 = ib + ic
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	id = *(*int64)(unsafe.Add(a, _consts[125]))
	if id < 51 {
		bH = bF
		goto a2
	}
	ie = *(*int64)(unsafe.Add(a, _consts[126]))
	d1 = ie << 1
	d2 = 134217728
	if d1 < d2 {
		goto a3
	}
	bG = d2
a4:
	if bF < bG {
		goto a5
	}
	d3 = bF
a6:
	bH = d3
a2:
	d4 = 134217728
	d5 = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(d5) < uint64(d4) {
		goto a7
	}
	aC = 0
a8:
	d6 = 1048576
	if uint64(d6) < uint64(aC) {
		goto a9
	}
	d7 = d6
ba:
	if uint64(aC) < uint64(bH) {
		goto bb
	}
	d8 = bH
bc:
	if d0 < d8 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, d0)
	a = m.M
bd:
	if uint32(I) < 8193 {
		goto be
	}
	fY = Fn2025(m, I, cu)
	a = m.M
	cw = fY
	goto w
a3:
	bG = d1
	goto a4
a5:
	d3 = bG
	goto a6
a7:
	aC = int64(uint64(d4-d5) >> 2)
	goto a8
a9:
	d7 = aC
	goto ba
bb:
	d8 = d7
	goto bc
be:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[118]))))
	fZ = Fn2023(m, aR)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[2]))))
	aS = aR * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if uint32(f0) <= uint32(ad) {
		I = cv
		goto s
	}
	goto a1
aY:
	cz = 67
	f9 = m.G0
	t = f9 - 32
	m.G0 = t
	J = cy
x:
	ga = *(*int32)(unsafe.Add(a, _consts[6]))
	if ga != 0 {
		goto bf
	}
	Fn2005(m)
	a = m.M
	goto x
bg:
	f = cB
	goto i
bh:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	il = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(il) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[121]))
	gj = Fn1975(m, gi, 33561946, t)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = t + 32
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = af + cA
	gf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(af)>>4)))) = uint8(cz)
	cB = af
	goto y
bf:
	gb = 0
	ih = *(*int64)(unsafe.Add(a, _consts[122]))
	ii = *(*int64)(unsafe.Add(a, _consts[123]))
	d9 = ih + ii
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	ij = *(*int64)(unsafe.Add(a, _consts[125]))
	if ij < 51 {
		bK = bI
		goto bj
	}
	ik = *(*int64)(unsafe.Add(a, _consts[126]))
	ea = ik << 1
	eb = 134217728
	if ea < eb {
		goto bk
	}
	bJ = eb
bl:
	if bI < bJ {
		goto bm
	}
	ec = bI
bn:
	bK = ec
bj:
	ed = 134217728
	ee = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(ee) < uint64(ed) {
		goto bo
	}
	aD = 0
bp:
	ef = 1048576
	if uint64(ef) < uint64(aD) {
		goto bq
	}
	eg = ef
br:
	if uint64(aD) < uint64(bK) {
		goto bs
	}
	eh = bK
bt:
	if d9 < eh {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, d9)
	a = m.M
bu:
	if uint32(J) < 8193 {
		goto bv
	}
	gc = Fn2025(m, J, cz)
	a = m.M
	cB = gc
	goto y
bk:
	bJ = ea
	goto bl
bm:
	ec = bJ
	goto bn
bo:
	aD = int64(uint64(ed-ee) >> 2)
	goto bp
bq:
	eg = aD
	goto br
bs:
	eh = eg
	goto bt
bv:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[118]))))
	gd = Fn2023(m, aU)
	a = m.M
	if gd == 0 {
		goto bh
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	aV = aU * 12
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	ge = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(ge) <= uint32(af) {
		J = cA
		goto x
	}
	goto bi
a:
	du = p + 1
	if du != b7 {
		by = l
		b5 = o
		p = du
		goto Y
	}
	goto ae
af:
	if k&4398046511104 == 0 {
		goto bw
	}
	cM = b + 40
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	im = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ej = im
bx:
	switch base.I32_wrap_i64(ej) {
	case 0:
		l = e
		o = n
		goto a
	default:
		goto p
	case 7:
		goto by
	}
bw:
	ei = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	ej = ei
	goto bx
by:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		l = e
		o = n
		goto a
	}
	goto p
b:
	l = V
	o = base.F64_convert_i32_u(R)
	goto a
q:
	c2 = K << 1
	c3 = c2 + 4
	if uint32(c3) < 8193 {
		goto bz
	}
	c4 = 67
	gW = m.G0
	y = gW - 32
	m.G0 = y
	P = c3
z:
	gX = *(*int32)(unsafe.Add(a, _consts[6]))
	if gX != 0 {
		goto bA
	}
	Fn2005(m)
	a = m.M
	goto z
j:
	gV = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = cX + O
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	if d == gV {
		goto bB
	}
	cZ = 4
	base.MemoryCopy(m, cY+cZ, cX+u+cZ, d)
bB:
	if g == 0 {
		goto bC
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = 4
	base.MemoryCopy(m, c0+O+d+c1, c0+v+c1, g)
bC:
	V = 195
	R = O
	goto b
ag:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+11)>>3))+uint32(_consts[118]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	a6 = cS * 12
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(gH) <= uint32(am) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = am + cT
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	gJ = 195
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(am)>>4)))) = uint8(gJ)
	O = am
	goto j
bE:
	O = cR
	goto j
bF:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gE
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	it = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(it) >> 20)
	gF = *(*int32)(unsafe.Add(a, _consts[121]))
	gG = Fn1975(m, gF, 33561946, w)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = w + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))) = al + cQ
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(al)>>4)))) = uint8(cP)
	cR = al
	goto A
ah:
	gy = 0
	ip = *(*int64)(unsafe.Add(a, _consts[122]))
	iq = *(*int64)(unsafe.Add(a, _consts[123]))
	el = ip + iq
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	ir = *(*int64)(unsafe.Add(a, _consts[125]))
	if ir < 51 {
		bO = bM
		goto bH
	}
	is = *(*int64)(unsafe.Add(a, _consts[126]))
	em = is << 1
	en = 134217728
	if em < en {
		goto bI
	}
	bN = en
bJ:
	if bM < bN {
		goto bK
	}
	eo = bM
bL:
	bO = eo
bH:
	ep = 134217728
	eq = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(eq) < uint64(ep) {
		goto bM
	}
	aF = 0
bN:
	er = 1048576
	if uint64(er) < uint64(aF) {
		goto bO
	}
	es = er
bP:
	if uint64(aF) < uint64(bO) {
		goto bQ
	}
	et = bO
bR:
	if el < et {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, el)
	a = m.M
bS:
	if uint32(L) < 8193 {
		goto bT
	}
	gz = Fn2025(m, L, cP)
	a = m.M
	cR = gz
	goto A
bI:
	bN = em
	goto bJ
bK:
	eo = bN
	goto bL
bM:
	aF = int64(uint64(ep-eq) >> 2)
	goto bN
bO:
	es = aF
	goto bP
bQ:
	et = es
	goto bR
bT:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[118]))))
	gA = Fn2023(m, a4)
	a = m.M
	if gA == 0 {
		goto bF
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	a5 = a4 * 12
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	if uint32(gB) <= uint32(al) {
		L = cQ
		goto r
	}
	goto bG
bD:
	cU = 195
	gK = m.G0
	x = gK - 32
	m.G0 = x
	N = cT
B:
	gL = *(*int32)(unsafe.Add(a, _consts[6]))
	if gL != 0 {
		goto bU
	}
	Fn2005(m)
	a = m.M
	goto B
bV:
	O = cW
	goto j
bW:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gS
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	iy = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(iy) >> 20)
	gT = *(*int32)(unsafe.Add(a, _consts[121]))
	gU = Fn1975(m, gT, 33561946, x)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = x + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3]))) = an + cV
	gQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(an)>>4)))) = uint8(cU)
	cW = an
	goto C
bU:
	gM = 0
	iu = *(*int64)(unsafe.Add(a, _consts[122]))
	iv = *(*int64)(unsafe.Add(a, _consts[123]))
	eu = iu + iv
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	iw = *(*int64)(unsafe.Add(a, _consts[125]))
	if iw < 51 {
		bR = bP
		goto bY
	}
	ix = *(*int64)(unsafe.Add(a, _consts[126]))
	ev = ix << 1
	ew = 134217728
	if ev < ew {
		goto bZ
	}
	bQ = ew
b0:
	if bP < bQ {
		goto b1
	}
	ex = bP
b2:
	bR = ex
bY:
	ey = 134217728
	ez = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(ez) < uint64(ey) {
		goto b3
	}
	aG = 0
b4:
	eA = 1048576
	if uint64(eA) < uint64(aG) {
		goto b5
	}
	eB = eA
b6:
	if uint64(aG) < uint64(bR) {
		goto b7
	}
	eC = bR
b8:
	if eu < eC {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, eu)
	a = m.M
b9:
	if uint32(N) < 8193 {
		goto ca
	}
	gN = Fn2025(m, N, cU)
	a = m.M
	cW = gN
	goto C
bZ:
	bQ = ev
	goto b0
b1:
	ex = bQ
	goto b2
b3:
	aG = int64(uint64(ey-ez) >> 2)
	goto b4
b5:
	eB = aG
	goto b6
b7:
	eC = eB
	goto b8
ca:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[118]))))
	gO = Fn2023(m, a7)
	a = m.M
	if gO == 0 {
		goto bW
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[2]))))
	a8 = a7 * 12
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	gP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	if uint32(gP) <= uint32(an) {
		N = cV
		goto B
	}
	goto bX
k:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = j + c
	*(*int32)(unsafe.Add(a, uint32(dc))) = K
	dd = dc + 4
	if e != 195 {
		goto cb
	}
	if d == 0 {
		goto e
	}
	de = d & 3
	if uint32(d) < 4 {
		bh = 0
		goto cc
	}
	be = c
	bf = u
	df = 0
cd:
	ar = j + be
	as = 4
	at = j + bf
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	*(*uint16)(unsafe.Add(a, uint32(ar+as))) = uint16(hl)
	dg = 6
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dg))) = uint16(hm)
	dh = 8
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(at+dg))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dh))) = uint16(hn)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(at+7))))
	*(*uint16)(unsafe.Add(a, uint32(ar+10))) = uint16(ho)
	bg = df + as
	if d&-4 != bg {
		be = be + dh
		bf = bf + as
		df = bg
		goto cd
	}
	if de == 0 {
		goto e
	}
	bh = bg
cc:
	di = j + 4
	bi = di + (bh + u)
	bj = di + (c + bh<<1)
	dj = de
ce:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hp)
	dk = dj + -1
	if dk != 0 {
		bi = bi + 1
		bj = bj + 2
		dj = dk
		goto ce
	}
e:
	bk = d << 1
	if ek != 195 {
		goto cf
	}
	bY = 67
	if g == 0 {
		V = bY
		R = c
		goto b
	}
	dm = g & 3
	hq = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g) < 4 {
		bp = hq
		goto cg
	}
	bl = 0
	bm = j + bk
ch:
	au = bm + c
	bn = 4
	av = dn + v + bl
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(av+bn))))
	*(*uint16)(unsafe.Add(a, uint32(au+bn))) = uint16(hr)
	do = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	*(*uint16)(unsafe.Add(a, uint32(au+do))) = uint16(hs)
	dp = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av+do))))
	*(*uint16)(unsafe.Add(a, uint32(au+dp))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(av+7))))
	*(*uint16)(unsafe.Add(a, uint32(au+10))) = uint16(hu)
	bo = bl + bn
	if g&-4 != bo {
		bl = bo
		bm = bm + dp
		goto ch
	}
	if dm == 0 {
		V = bY
		R = c
		goto b
	}
	bp = bo
cg:
	dq = 4
	bq = j + (c + bp<<1 + bk) + dq
	br = dn + (bp + v) + dq
	dr = dm
ci:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(hv)
	ds = dr + -1
	if ds != 0 {
		bq = bq + 2
		br = br + 1
		dr = ds
		goto ci
	}
	V = bY
	R = c
	goto b
bz:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2+11)>>3))+uint32(_consts[118]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[2]))))
	bb = c7 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(g7) <= uint32(ap) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = ap + c8
	g8 = *(*int32)(unsafe.Add(a, _consts[5]))
	g9 = 67
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(ap)>>4)))) = uint8(g9)
	c = ap
	goto k
ck:
	c = c6
	goto k
cl:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = g4
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	iD = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(iD) >> 20)
	g5 = *(*int32)(unsafe.Add(a, _consts[121]))
	g6 = Fn1975(m, g5, 33561946, y)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = y + 32
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3]))) = ao + c5
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(ao)>>4)))) = uint8(c4)
	c6 = ao
	goto D
bA:
	gY = 0
	iz = *(*int64)(unsafe.Add(a, _consts[122]))
	iA = *(*int64)(unsafe.Add(a, _consts[123]))
	eD = iz + iA
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	iB = *(*int64)(unsafe.Add(a, _consts[125]))
	if iB < 51 {
		bU = bS
		goto cn
	}
	iC = *(*int64)(unsafe.Add(a, _consts[126]))
	eE = iC << 1
	eF = 134217728
	if eE < eF {
		goto co
	}
	bT = eF
cp:
	if bS < bT {
		goto cq
	}
	eG = bS
cr:
	bU = eG
cn:
	eH = 134217728
	eI = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(eI) < uint64(eH) {
		goto cs
	}
	aH = 0
ct:
	eJ = 1048576
	if uint64(eJ) < uint64(aH) {
		goto cu
	}
	eK = eJ
cv:
	if uint64(aH) < uint64(bU) {
		goto cw
	}
	eL = bU
cx:
	if eD < eL {
		goto cy
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, eD)
	a = m.M
cy:
	if uint32(P) < 8193 {
		goto cz
	}
	gZ = Fn2025(m, P, c4)
	a = m.M
	c6 = gZ
	goto D
co:
	bT = eE
	goto cp
cq:
	eG = bT
	goto cr
cs:
	aH = int64(uint64(eH-eI) >> 2)
	goto ct
cu:
	eK = aH
	goto cv
cw:
	eL = eK
	goto cx
cz:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[118]))))
	g0 = Fn2023(m, a9)
	a = m.M
	if g0 == 0 {
		goto cl
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[2]))))
	ba = a9 * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if uint32(g1) <= uint32(ao) {
		P = c5
		goto z
	}
	goto cm
cj:
	c9 = 67
	ha = m.G0
	z = ha - 32
	m.G0 = z
	Q = c8
E:
	hb = *(*int32)(unsafe.Add(a, _consts[6]))
	if hb != 0 {
		goto cA
	}
	Fn2005(m)
	a = m.M
	goto E
cB:
	c = db
	goto k
cC:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	iI = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(iI) >> 20)
	hj = *(*int32)(unsafe.Add(a, _consts[121]))
	hk = Fn1975(m, hj, 33561946, z)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = z + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3]))) = aq + da
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hg+int32(uint32(aq)>>4)))) = uint8(c9)
	db = aq
	goto F
cA:
	hc = 0
	iE = *(*int64)(unsafe.Add(a, _consts[122]))
	iF = *(*int64)(unsafe.Add(a, _consts[123]))
	eM = iE + iF
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	iG = *(*int64)(unsafe.Add(a, _consts[125]))
	if iG < 51 {
		bX = bV
		goto cE
	}
	iH = *(*int64)(unsafe.Add(a, _consts[126]))
	eN = iH << 1
	eO = 134217728
	if eN < eO {
		goto cF
	}
	bW = eO
cG:
	if bV < bW {
		goto cH
	}
	eP = bV
cI:
	bX = eP
cE:
	eQ = 134217728
	eR = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(eR) < uint64(eQ) {
		goto cJ
	}
	aI = 0
cK:
	eS = 1048576
	if uint64(eS) < uint64(aI) {
		goto cL
	}
	eT = eS
cM:
	if uint64(aI) < uint64(bX) {
		goto cN
	}
	eU = bX
cO:
	if eM < eU {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, eM)
	a = m.M
cP:
	if uint32(Q) < 8193 {
		goto cQ
	}
	hd = Fn2025(m, Q, c9)
	a = m.M
	db = hd
	goto F
cF:
	bW = eN
	goto cG
cH:
	eP = bW
	goto cI
cJ:
	aI = int64(uint64(eQ-eR) >> 2)
	goto cK
cL:
	eT = aI
	goto cM
cN:
	eU = eT
	goto cO
cQ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[118]))))
	he = Fn2023(m, bc)
	a = m.M
	if he == 0 {
		goto cC
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	bd = bc * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if uint32(hf) <= uint32(aq) {
		Q = da
		goto E
	}
	goto cD
cb:
	dl = d << 1
	if dl == 0 {
		goto e
	}
	base.MemoryCopy(m, dd, j+u+4, dl)
	goto e
cf:
	dt = g << 1
	if dt == 0 {
		goto cR
	}
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dd+bk, hw+v+4, dt)
cR:
	V = 67
	R = c
	goto b
W:
	dv = 33561581
	goto X
U:
	dw = 33561532
	goto V
l:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = hY + az
	*(*int32)(unsafe.Add(a, uint32(dG))) = bs
	if bs == hX {
		goto cS
	}
	base.MemoryCopy(m, dG+4, S, bs)
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	goto f
S:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+11)>>3))+uint32(_consts[118]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[2]))))
	bv = dB * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if uint32(hJ) <= uint32(ax) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3]))) = ax + dC
	hK = *(*int32)(unsafe.Add(a, _consts[5]))
	hL = 195
	*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(ax)>>4)))) = uint8(hL)
	az = ax
	goto l
cU:
	az = dA
	goto l
cV:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	iN = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(iN) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[121]))
	hI = Fn1975(m, hH, 33561946, B)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = B + 32
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = aw + dz
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aw)>>4)))) = uint8(dy)
	dA = aw
	goto G
T:
	hA = 0
	iJ = *(*int64)(unsafe.Add(a, _consts[122]))
	iK = *(*int64)(unsafe.Add(a, _consts[123]))
	eW = iJ + iK
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	iL = *(*int64)(unsafe.Add(a, _consts[125]))
	if iL < 51 {
		b1 = bZ
		goto cX
	}
	iM = *(*int64)(unsafe.Add(a, _consts[126]))
	eX = iM << 1
	eY = 134217728
	if eX < eY {
		goto cY
	}
	b0 = eY
cZ:
	if bZ < b0 {
		goto c0
	}
	eZ = bZ
c1:
	b1 = eZ
cX:
	e0 = 134217728
	e1 = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(e1) < uint64(e0) {
		goto c2
	}
	aJ = 0
c3:
	e2 = 1048576
	if uint64(e2) < uint64(aJ) {
		goto c4
	}
	e3 = e2
c5:
	if uint64(aJ) < uint64(b1) {
		goto c6
	}
	e4 = b1
c7:
	if eW < e4 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, eW)
	a = m.M
c8:
	if uint32(T) < 8193 {
		goto c9
	}
	hB = Fn2025(m, T, dy)
	a = m.M
	dA = hB
	goto G
cY:
	b0 = eX
	goto cZ
c0:
	eZ = b0
	goto c1
c2:
	aJ = int64(uint64(e0-e1) >> 2)
	goto c3
c4:
	e3 = aJ
	goto c5
c6:
	e4 = e3
	goto c7
c9:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[118]))))
	hC = Fn2023(m, bt)
	a = m.M
	if hC == 0 {
		goto cV
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[2]))))
	bu = bt * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(hD) <= uint32(aw) {
		T = dz
		goto m
	}
	goto cW
cT:
	dD = 195
	hM = m.G0
	C = hM - 32
	m.G0 = C
	U = dC
H:
	hN = *(*int32)(unsafe.Add(a, _consts[6]))
	if hN != 0 {
		goto da
	}
	Fn2005(m)
	a = m.M
	goto H
db:
	az = dF
	goto l
dc:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hU
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	iS = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(iS) >> 20)
	hV = *(*int32)(unsafe.Add(a, _consts[121]))
	hW = Fn1975(m, hV, 33561946, C)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = C + 32
	goto db
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3]))) = ay + dE
	hS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(ay)>>4)))) = uint8(dD)
	dF = ay
	goto I
da:
	hO = 0
	iO = *(*int64)(unsafe.Add(a, _consts[122]))
	iP = *(*int64)(unsafe.Add(a, _consts[123]))
	e5 = iO + iP
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[124])))
	iQ = *(*int64)(unsafe.Add(a, _consts[125]))
	if iQ < 51 {
		b4 = b2
		goto dd
	}
	iR = *(*int64)(unsafe.Add(a, _consts[126]))
	e6 = iR << 1
	e7 = 134217728
	if e6 < e7 {
		goto de
	}
	b3 = e7
df:
	if b2 < b3 {
		goto dg
	}
	e8 = b2
dh:
	b4 = e8
dd:
	e9 = 134217728
	fa = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	if uint64(fa) < uint64(e9) {
		goto di
	}
	aK = 0
dj:
	fb = 1048576
	if uint64(fb) < uint64(aK) {
		goto dk
	}
	fc = fb
dl:
	if uint64(aK) < uint64(b4) {
		goto dm
	}
	fd = b4
dn:
	if e5 < fd {
		goto do
	}
	*(*int64)(unsafe.Add(a, _consts[122])) = 0
	Fn2024(m, e5)
	a = m.M
do:
	if uint32(U) < 8193 {
		goto dp
	}
	hP = Fn2025(m, U, dD)
	a = m.M
	dF = hP
	goto I
de:
	b3 = e6
	goto df
dg:
	e8 = b3
	goto dh
di:
	aK = int64(uint64(e9-fa) >> 2)
	goto dj
dk:
	fc = aK
	goto dl
dm:
	fd = fc
	goto dn
dp:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[118]))))
	hQ = Fn2023(m, bw)
	a = m.M
	if hQ == 0 {
		goto dc
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[2]))))
	bx = bw * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	hR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	if uint32(hR) <= uint32(ay) {
		U = dE
		goto H
	}
	goto J
	goto J
}
func Fn2139(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn2136(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}
func Fn2150(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}

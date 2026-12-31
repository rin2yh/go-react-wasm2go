package p43

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p42"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, b, bX, bY, d, z, T, bZ, b0, b1, ao, b2, ap, b3, aq, ar int32
	var as, U, A, b4, b5, b6, b7, u, b8, at, B, au, av, i, C, b9 int32
	var ca, cb, cc, cd, aw, o, ax, V, ce, cf, cg, ch, ci, cj, ck, ay int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, az, aA, W, D, cw int32
	var cx, cy, cz, r, aB, cA, E, aC, X, cB, cC, cD, aD, aE, Y, F int32
	var cE, cF, cG, v, G, aF, cH, aG, aH, Z, H, cI, cJ, cK, w, I int32
	var aI, cL, cM, cN, cO, aJ, aK, aa, J, cP, cQ, cR, x, K, aL, aM int32
	var cS, cT, cU, aN, cV, cW, cX, aO, cY, aP, cZ, c0, aQ, c1, c2, aR int32
	var c3, aS, c4, aT, f, c5, aU, c6, c7, L, c8, aV, c9, da, aW, j int32
	var aX, db, dc, ab, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, aY, aZ, ac, N, dr, ds, dt, s, O, a0, du, dv, dw, dx int32
	var dy, dz, dA, dB int32
	var c, dC, dD, k, a1, dE, dF, dG, a2, g, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, p, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, a3, a4, d5, a5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ad, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, P, ex, ey, ez, eA, a6, eB, eC, eD, eE, eF, eG, a7 int64
	var eH, eI, eJ, eK, eL, eM, eN, l, a8, eO, eP, eQ, eR, eS, eT, eU int64
	var n, a9, eV, eW, eX, eY, eZ, e0, e1, ba, bb, bc, bd, e2, e3, e4 int64
	var e5, e6, e7, be, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, bf, e, Q, bg, bh, fl, fm, fn, fo, fp, fq, fr, bi, fs, ft int64
	var fu, bj, bk, R, bl, bm, fv, fw, fx, fy, bn, fz, t, fA, fB, fC int64
	var fD, fE, fF, fG, bo, bp, fH, fI, fJ, fK, fL, fM, fN, bq, fO, fP int64
	var fQ, fR, fS, fT, br, fU, fV, fW, fX, fY, fZ, f0, f1, bs, f2, f3 int64
	var f4, f5, f6, bt, bu, f7, f8, f9, ga, gb, gc, bv, bw, gd, ge, gf int64
	var gg, gh, gi, gj, bx, by, gk, gl, bz, bA, bB, gm, gn, gp, bC, gq int64
	var gr, bD, bE, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, bF, bG, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, bH, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, ae, af, ag, ah, hj int64
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ai, aj, ak, al, ht, hu, hv int64
	var hw, bI int64
	var am, bJ, hx, bK, h, q, hy, hz, hA, hB, hC, bL, bM, hD, S, an float64
	var hE, hF, bN, hG, bO, hH, y, bP, bQ, hI, bR, bS, hJ, hK, hL, hM float64
	var hN, hO, hP, hQ, hR, bT, bU, bV float64
	_ = b9
	bW = m.G0
	b = bW - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2512) {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+2512)) < 131073 {
		goto i
	}
	Fn1428(m, b+2512)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
i:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	z = d + l1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3008)))
	am = *(*float64)(unsafe.Add(a, uint32(z)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto t
	}
	bJ = float64(0)
	if base.F64_gt(am, bJ)|base.F64_lt(am, bJ) == 1 {
		goto j
	}
b:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 4576
	return
a:
	return
j:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = Fn3676(m, b0, 6)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + b2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b1 + 211
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(ao)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dG
	Fn66(m, b+2496, b+1760, l1, b+1744, b+1728, b+1712)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aq = base.I32_trunc_sat_f64_u(hx)
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2504)))
	if a2 != 7 {
		goto u
	}
	if aq == 0 {
		goto b
	}
u:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[6]))))
	U = ar * 12
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	if uint32(b4) <= uint32(A) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7]))) = A + as
	b5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = 72
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(A)>>4)))) = uint8(b6)
	u = A
w:
	b8 = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	B = at + u
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	au = u + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, at+au, int32(0), int32(32))
	av = d + u
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(u)
	i = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	b9 = base.B2i32(C != 72)
	bK = float64(0)
	h = bK
	g = 7
	q = bK
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = h
	if C != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	hy = *(*float64)(unsafe.Add(a, uint32(l5)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(hy))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ca)
z:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if dJ != 1 {
		goto k
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if dK != 1 {
		goto k
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	hA = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_lt(hz, hA) != 0 {
		goto l
	}
A:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fg
	Fn3808(m, b+2448, b+1648, 88760, 1340216)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if cU == 7 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4607182418800017408
C:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fi
	Fn3808(m, b+4560, b+1632, 88760, 1340288)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fk
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Fn3676(m, cW, 6)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = aO + cY
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cX + 397
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(aO)
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bf
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Q
	bg = 4680835953965662208
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bg
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bg
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	Fn358(m, b+4560, b+1616, l1, b+1600, b+1584, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
D:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fr
	Fn3808(m, b+4560, b+1488, 158616, 1340360)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bi
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fs
	if base.I32_wrap_i64(bi) == 7 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4607182418800017408
F:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fu
	Fn3808(m, b+4560, b+1472, 158616, 1340432)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bk
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = R
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = R
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bj
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = R
	Fn357(m, b+4560, l1, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
G:
	if g != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4607182418800017408
I:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fy
	Fn3808(m, b+4560, b+1392, 89520, 1340504)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bn
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fz
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	t = bn
	y = hH
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(l1)
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fD
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3120)))
	bP = *(*float64)(unsafe.Add(a, uint32(z)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(aS) & 255
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fF
	Fn3808(m, b+4560, b+1376, 87488, 1340576)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fG
	bQ = float64(176520)
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ne(hI, float64(13)) != 0 {
		goto K
	}
	bR = float64(176496)
L:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if bo != 1 {
		goto M
	}
	bS = bR
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bp
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fJ
	aT = 4
	Fn1512(m, b+4560, aT)
	a = m.M
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fL
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	f = d + base.I32_trunc_sat_f64_u(hJ)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bP
	c5 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c5)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4680564924349415424
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aS)
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = hK
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fM)
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = hL
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fN)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if aU != 0 {
		goto O
	}
	c6 = Fn3776(m, 176560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(c6)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bq
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fQ
	Fn2021(m, b+4560, b+1360, 1068776, b+1344)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
P:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fS
	Fn1512(m, b+2256, 2)
	a = m.M
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	L = d + base.I32_trunc_sat_f64_u(hM)
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = hN
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(fT)
	c8 = 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(c8)
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if aV != 0 {
		goto Q
	}
	c9 = Fn3776(m, 176608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(c9)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = br
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fW
	Fn2021(m, b+4560, b+1328, 1068848, b+1312)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
R:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fY
	aW = 3
	Fn1512(m, b+2224, aW)
	a = m.M
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	j = d + base.I32_trunc_sat_f64_u(hO)
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hP
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fZ)
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = hQ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(f0)
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = hR
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(f1)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if aX != 0 {
		goto S
	}
	db = Fn3776(m, 176632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(db)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bs
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f4
	Fn2021(m, b+4560, b+1296, 1068920, b+1280)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
T:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f6
	ab = base.I32_wrap_i64(a2)
	if ab < 6 {
		goto c
	}
	if base.B2i32(ab == 7)&base.B2i32(aq == 0) != 0 {
		goto c
	}
	if ab|128 == 195 {
		goto c
	}
	bt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bu
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bu
	Fn1766(m, b+4560, b+1264, b+1248)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ga
U:
	bv = 4684793371191934976
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bv
	bw = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bw
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ge
	Fn1711(m, b+4560, b+1232, b+1216)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	if 1 < uint64(t+-1) {
		goto V
	}
	bT = float64(0)
	if base.F64_gt(y, bT)|base.F64_lt(y, bT) == 1 {
		goto m
	}
n:
	hh = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hi
	Fn3808(m, b+4560, b+736, 84248, 1341080)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	Fn3808(m, b+4560, b+720, 139744, 1341152)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ho
	Fn2470(m, b+4560, b+704, b+688, b+672, b+656)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hq
W:
	hr = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hr
	hs = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hs
	Fn3808(m, b+4560, b+640, 84248, 1341224)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	Fn3808(m, b+4560, b+624, 158408, 1341296)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hw
	Fn2465(m, b+4560, b+608, b+592, b+576)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
t:
	if T&255 == 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dD
	bZ = Fn3682(m, b+1776)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto j
v:
	b7 = Fn3698(m, as, 72)
	a = m.M
	u = b7
	goto w
y:
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	Fn2466(m, b+2432, b+1696)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = h
	if C != 72 {
		goto X
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto o
	}
	o = base.I32_trunc_sat_f64_u(h)
Y:
	if 2147483646 < uint32(o) {
		goto p
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto p
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l5)))
	ax = base.I32_trunc_sat_f64_u(hB)
	V = d + ax
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ce) <= uint32(o) {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(cf) <= uint32(o) {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cg+o<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = p
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d5
	if base.I32_wrap_i64(a4) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(ax)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d6
	Fn2158(m, b+2368, b+464, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
aa:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d8
f:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ea
	if g != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4607182418800017408
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if cl != 9 {
		goto ad
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ec
	Fn1999(m, b+4560, b+432)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ee
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 2
	co = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(base.B2i32(co != 7) | base.B2i32(base.I32_trunc_sat_f64_u(hC) != 0))
af:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ad
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ej
	if 1 < uint64(ad+-1) {
		goto ag
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) == 1 {
		goto q
	}
	P = g
	S = q
g:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ey
	Fn3808(m, b+2400, b+352, 3152, 1339928)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eA
	cv = 2
	az = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[6]))))
	W = az * 12
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	if uint32(cw) <= uint32(D) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = D + aA
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = 72
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(D)>>4)))) = uint8(cy)
	r = D
ai:
	aB = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	E = cA + r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	aC = d + r
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = -536561674306696
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	X = base.I32_wrap_i64(a6)
	if X != 33 {
		goto aj
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	Fn1897(m, b+2128, b+336)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eE
	cB = Fn3788(m, b+320, 26712, 6)
	a = m.M
	an = base.F64_convert_i32_s(cB)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = an
	if base.F64_eq(an, float64(0)) != 0 {
		goto h
	}
	if a6&4294967295 != 7 {
		goto al
	}
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.I32_trunc_sat_f64_u(hE) == 0 {
		goto h
	}
al:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eG
	Fn3808(m, b+4560, b+304, 392, 1340000)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a7
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eH
	if a7&4294967167 != 67 {
		goto h
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	Fn3808(m, b+4560, b+288, 392, 1340072)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eL
	aD = 72
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[6]))))
	Y = i * 12
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	if uint32(cE) <= uint32(F) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = F + aE
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(F)>>4)))) = uint8(aD)
	v = F
an:
	G = d + v
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v + 16
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eN
	Fn3770(m, v, aF, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(v)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eQ
	Fn1658(m, b+4560, b+256, b+240, b+224, b+208)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eS
ao:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	Fn3773(m, r, 1, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(r)
	cM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if cM == 0 {
		goto ap
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn3808(m, b+2304, b+96, 84400, 1340144)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	Fn2465(m, b+2336, b+80, b+64, b+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aq:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fe
	h = base.F64_add(h, float64(1))
	g = P
	q = S
	goto x
k:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dO
	cc = Fn3802(m, b+1680, b+1664)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != -1 {
		goto A
	}
	goto l
d:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a3
	goto e
X:
	if C&-129 != 67 {
		goto ar
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dW
	Fn1680(m, b+4560, b+528, b+512)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dY
	goto f
o:
	if base.F64_gt(h, float64(0)) != 0 {
		goto as
	}
	aw = 0
at:
	o = aw
	goto Y
as:
	aw = -1
	goto at
p:
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dS
	Fn2472(m, b+2384, b+496, b+480)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto f
Z:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
ar:
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d2
	Fn2472(m, b+4560, b+560, b+544)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d4
	goto f
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 2
	ay = base.B2i32(g == 7) & base.B2i32(base.I32_trunc_sat_f64_u(q) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ay)
	if ay != 1 {
		goto af
	}
	goto ac
ad:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eg
	Fn3808(m, b+4560, b+448, 48560, 1339712)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ei
	goto ae
q:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if cq != 9 {
		goto au
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = en
	Fn1999(m, b+4560, b+384)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ep
av:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ev
	Fn3808(m, b+2352, b+368, 89520, 1339856)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	hD = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	P = ew
	S = hD
	goto g
ag:
	if ad == 0 {
		P = g
		S = q
		goto g
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	cp = Fn3682(m, b+416)
	a = m.M
	if cp == 0 {
		P = g
		S = q
		goto g
	}
	goto q
au:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = er
	Fn3808(m, b+4560, b+400, 48560, 1339784)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = et
	goto av
ah:
	cz = Fn3698(m, aA, 72)
	a = m.M
	r = cz
	goto ai
aj:
	an = base.F64_convert_i32_u(base.B2i32(2 < uint32(X&-5)) & base.B2i32(X&-129 != 67))
	goto ak
h:
	aG = 72
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[6]))))
	Z = i * 12
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	if uint32(cI) <= uint32(H) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = H + aH
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(H)>>4)))) = uint8(aG)
	w = H
ax:
	I = d + w
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w + 16
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eU
	Fn3770(m, w, aI, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(w)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eX
	Fn1658(m, b+4560, b+176, b+160, b+144, b+128)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eZ
	goto ao
am:
	cG = Fn3698(m, aE, aD)
	a = m.M
	v = cG
	goto an
aw:
	cK = Fn3698(m, aH, aG)
	a = m.M
	w = cK
	goto ax
ap:
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[6]))))
	aa = i * 12
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	if uint32(cP) <= uint32(J) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))) = J + aK
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(J)>>4)))) = uint8(aJ)
	x = J
az:
	K = d + x
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x + aL
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	Fn3770(m, x, aM, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(x)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = fa
	Fn1775(m, b+4560, b+aL, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fc
	goto aq
ay:
	cR = Fn3698(m, aK, aJ)
	a = m.M
	x = cR
	goto az
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aN = base.I32_trunc_sat_f64_u(hF)
	if aN != 0 {
		goto aA
	}
	bN = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = bN
	if aN == 0 {
		goto D
	}
	goto C
aA:
	bN = float64(1)
	goto aB
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	hG = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aQ = base.I32_trunc_sat_f64_u(hG)
	if aQ != 0 {
		goto aC
	}
	bO = float64(0)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = bO
	if aQ == 0 {
		goto G
	}
	goto F
aC:
	bO = float64(1)
	goto aD
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	aR = base.B2i32(g == 7) & base.B2i32(base.I32_trunc_sat_f64_u(q) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(aR)
	if aR != 1 {
		t = g
		y = q
		goto J
	}
	goto I
K:
	bR = bQ
	goto L
M:
	bS = bQ
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aU)
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(aV)
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aX)
	goto T
c:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gc
	goto U
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = t
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gj
	Fn3808(m, b+4560, b+1184, 144600, 1340648)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bx
	gk = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gk
	gl = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gl
	Fn3808(m, b+4560, b+1168, 84248, 1340720)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bz
	Fn3808(m, b+4560, b+1152, 139744, 1340792)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bB
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gm
	if base.I32_wrap_i64(bB) != 6 {
		goto aE
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gp
	Fn1928(m, b+1808, b+1024)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bC+-1) {
		goto aF
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto r
	}
s:
	gU = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gV
	Fn3808(m, b+4560, b+880, 84248, 1341008)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gX
	aY = 72
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[6]))))
	ac = i * 12
	N = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	if uint32(dr) <= uint32(N) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = N + aZ
	ds = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(N)>>4)))) = uint8(aY)
	s = N
aH:
	O = d + s
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = s + 16
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gZ
	Fn3770(m, s, a0, b+864)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g1
	Fn3770(m, s, 1, b+848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(s)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	Fn1777(m, b+2320, b+832, b+816, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aI:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g8
aJ:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = he
	Fn2465(m, b+4560, b+784, b+768, b+752)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hg
	goto W
V:
	if t == 0 {
		goto n
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gi
	df = Fn3682(m, b+1200)
	a = m.M
	if df == 0 {
		goto n
	}
	goto m
aE:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bF
	Fn3808(m, b+2208, b+1136, 87288, 1687040)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gG
	gH = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gH
	Fn3808(m, b+2192, b+1120, 84248, 1687112)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gR
	Fn3635(m, b+4560, b+1104, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gT
	goto aJ
r:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	Fn3808(m, b+2288, b+992, 87288, 1340864)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gt
	gu = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gu
	gv = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gv
	Fn3808(m, b+2240, b+976, 84248, 1340936)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gF
	Fn3635(m, b+2320, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aI
aF:
	if bC == 0 {
		goto s
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gr
	dj = Fn3682(m, b+1008)
	a = m.M
	if dj == 0 {
		goto s
	}
	goto r
aG:
	dt = Fn3698(m, aZ, aY)
	a = m.M
	s = dt
	goto aH
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, cj, b, aR, aS, k, g, z, H, I, J, K, aq, ck, cl, cm int32
	var L, r, ar, N, O, cn, co, cp, aT, aU, cq, cr, aV, as, at, A int32
	var aW, cs, ct, aX, cu, aY, cv, aZ, a0, P, Q, R, S, T, a1, au int32
	var cw, a2, cx, cy, a3, av, aw, B, a4, cz, cA, a5, cB, a6, cC, a7 int32
	var a8, f, h, i, c, d, a9, u, cD, n, cE, cF, cG, cH, ax, v int32
	var s, o, ba, bb, ay, cI, cJ, cK, cL, cM, cN, cO, l, cP, cQ, cR int32
	var cS, cT, az, q, U, cU, V, bc, bd, aA, W, cV, cW, cX, X, aB int32
	var be, bf, aC, Y, cY, cZ, c0, C, D, bg, c1, c2, c3, c4, bh, c5 int32
	var c6, c7, c8, c9, da, Z, bi, bj, aD, aa, db, dc, dd, ab, aE, bk int32
	var bl, aF, ac, de, df, dg, E, F, bm, dh, di, dj, dk, dl, dm, dn int32
	var bn, bo, bp, aG, ad, do, dp, dq, G, ae, bq, dr, ds, dt, du, dv int32
	var br, dw, dx, dy, dz, bs, bt, aH, aI, af, ag, ah, aJ, aK, dA, dB int32
	var dC, dD, bu, bv, aL, bw, bx, dE, aM, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN int32
	var ai, aN, aj, by, ak, e, dO, dP, dQ, dR, w, dS, dT, dU, bz, dV float64
	var bA, dW, aO, bB, x, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 float64
	var al, d8 float64
	var j, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bC, t, bD, bE, bF int64
	var ej, ek, bG, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, bH, bI, bJ, eD, eE, bK, bL, y, bM, bN, bO int64
	var eF, aP, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var bP, bQ, am, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, bR, bS, an, bT, fa, fb, fc, aQ, bU, bV, bW, fd, fe int64
	var ff, fg, bX, bY, ao, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bZ int64
	var b0, ap, b1, fr, fs, ft, b2, fu, b3, fv, b4, b5, b6, b7, fw, fx int64
	var fy, fz, fA, fB, b8, fC, fD, fE, b9, ca, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, cb, cc, cd, ce, cf, fN, cg, ch, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, ci int64
	_, _, _, _, _, _, _, _, _ = cr, cs, cw, cy, cz, cD, c5, c7, c8
	p = 0
	cj = m.G0
	b = cj - 3856
	m.G0 = b
	aR = b + 1720
	aS = -1
	k = p
	g = p
	z = p
	H = p
	I = p
	J = p
	K = p
	ai = float64(0)
	aq = p
B:
	switch aS + -1 {
	case 0:
		P = z
		Q = H
		R = I
		S = J
		T = K
		ak = ai
		a1 = aq
		goto g
	case 1:
		f = z
		h = H
		i = I
		c = J
		d = K
		e = ai
		a9 = aq
		goto h
	default:
	}
	if 33030144 <= uint32(b+1728) {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ck-(b+1728)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = ai
	Fn1428(m, b+1728)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1700)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	r = L + l1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+672)))
	aN = *(*float64)(unsafe.Add(a, uint32(r)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = base.I64_extend_i32_u(ar) & 255
	N = r + 672
	O = r + 664
	aj = base.F64_convert_i32_u(l1)
	if 1 < uint32((ar+-1)&255) {
		goto C
	}
	by = float64(0)
	if base.F64_gt(aN, by)|base.F64_lt(aN, by) != 1 {
		goto d
	}
j:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
D:
	m.G0 = b + 3856
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1700))
	if dN != 2 {
		goto j
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
	goto D
a:
	dD = int32(m.ExcTag)
	fU = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dD == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(af))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = al
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	dA = 2
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+1700))
	if dB != 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = al
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fT
	Fn3694(m, b+8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[16])) = bt + -1
	aH = bs
	aI = g
	af = f
	ag = h
	ah = i
	aJ = c
	aK = d
	al = e
	goto e
l:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fM
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 72 {
		goto H
	}
	if br != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	Fn3696(m, 42, 84208)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	Fn3696(m, 42, 84208)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
J:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = c9 + -1
	fd = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fd
	fe = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fe
	da = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if da != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_add(d3, float64(1))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bi = 72
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[6]))))
	aD = Z * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	db = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[8])))
	if uint32(db) <= uint32(aa) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7]))) = aa + bj
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(aa)>>4)))) = uint8(bi)
	ab = aa
M:
	aE = d + ab
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[6]))))
	aF = Z * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	de = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	if uint32(de) <= uint32(ac) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7]))) = ac + bl
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(ac)>>4)))) = uint8(bk)
	E = ac
O:
	F = d + E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fg
	Fn3770(m, E, bm, b+936)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 2
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bX
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bY
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(E)
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ao
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ao
	Fn1936(m, b+1712, b+920, b+904, b+888, b+872, b+856)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b2
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fu
	Fn3808(m, b+1104, b+840, 87048, 1105064)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b3
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fv
	if base.I32_wrap_i64(b3) != 72 {
		goto Q
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	dl = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d6))+12))
	if dl == 0 {
		goto R
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	Fn3808(m, b+1568, b+760, 84400, 1105136)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fz
	Fn2465(m, b+1600, b+744, b+728, b+712)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
n:
	du = *(*int32)(unsafe.Add(a, _consts[16]))
	bs = k
	bt = du
	goto k
S:
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = au + -1
	bV = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+1700)) = 1
	aH = k
	aI = g
	af = P
	ag = Q
	ah = R
	aJ = S
	aK = T
	al = ak
	goto e
h:
	if a9 != 0 {
		goto J
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cD = base.B2i32(u != 72)
	n = k
T:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dO
	if u != 72 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dP))))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(cE)
V:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if ed != 1 {
		goto o
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if ee != 1 {
		goto o
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.F64_lt(dQ, dR) != 0 {
		goto p
	}
	goto l
g:
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	if a1 != 0 {
		goto S
	}
	cw = 0
	a2 = au + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = a2
	cx = *(*int32)(unsafe.Add(a, _consts[19]))
	if au < cx {
		a6 = a2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = ak
	cy = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	if a3 <= av {
		a4 = av
		goto W
	}
	aw = av
X:
	if aw != 0 {
		goto Y
	}
	B = 8
Z:
	if B < a3 {
		aw = B
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = B
	a4 = B
W:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[20]))
	a5 = Fn1424(m, cA, a4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = a5
	if a5 != 0 {
		goto aa
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aj
	co = 2
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(O))) = 4607182418800017408
	cp = 0
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1700)) = cp
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	if aT < cq {
		aY = aU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = aj
	cr = 0
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	if aV <= as {
		aW = as
		goto ab
	}
	at = as
ac:
	if at != 0 {
		goto ad
	}
	A = 8
ae:
	if A < aV {
		at = A
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = A
	aW = A
ab:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	aX = Fn1424(m, ct, aW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[20])) = aX
	if aX != 0 {
		goto af
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if ar&255 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = aj
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ea
	cn = Fn3682(m, b+1032)
	a = m.M
	if cn != 0 {
		goto j
	}
	goto d
r:
	cv = *(*int32)(unsafe.Add(a, _consts[20]))
	aZ = cv + aY*164 + -164
	a0 = b + 1052
	if a0 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	P = aR
	Q = N
	R = O
	S = r
	T = L
	ak = aj
	a1 = 0
	goto g
af:
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = cu
	goto r
ad:
	A = at << 1
	goto ae
ag:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cC = *(*int32)(unsafe.Add(a, _consts[20]))
	a7 = cC + a6*164 + -164
	a8 = b + 1052
	if a8 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	f = P
	h = Q
	i = R
	c = S
	d = T
	e = ak
	a9 = 0
	goto h
aa:
	cB = *(*int32)(unsafe.Add(a, _consts[16]))
	a6 = cB
	goto q
Y:
	B = aw << 1
	goto Z
ah:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ec
	Fn2466(m, b+1664, b+648)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto V
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	w = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = w
	if u != 72 {
		goto ai
	}
	if base.F64_gt(w, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto s
	}
	v = n
	s = base.I32_trunc_sat_f64_u(w)
aj:
	if 2147483646 < uint32(s) {
		goto t
	}
	if base.F64_ne(w, base.F64_convert_i32_u(s)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	o = b + 1488
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = base.I32_trunc_sat_f64_u(dS)
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bb + ba
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(cI) <= uint32(s) {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(s) < uint32(cJ) {
		goto al
	}
ak:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(o))) = bC
c:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if base.I32_wrap_i64(bE) == 0 {
		goto am
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bz = dT
	bG = bE
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bz
	l = v
f:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eC
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bH
	dV = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = dV
	if bH == 0 {
		goto m
	}
ao:
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	Fn1560(m, b+1408, b+408, 87024, b+392, 1104848, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bL
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	Fn2465(m, b+1376, b+376, b+360, b+344)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if base.I32_wrap_i64(bN) != 7 {
		goto ap
	}
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto aq
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bO
	dW = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eF
	Fn3808(m, b+1328, b+328, 87024, 1104920)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+3800)) = aO
	if 1 < uint64(aP+-1) {
		goto ar
	}
	bB = float64(0)
	if base.F64_gt(aO, bB)|base.F64_lt(aO, bB) == 1 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bU
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = d2
	if bU == 0 {
		goto m
	}
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ei
	cG = Fn3802(m, b+632, b+616)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != -1 {
		goto l
	}
	goto p
ai:
	if u&-129 != 67 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = es
	Fn1680(m, b+1440, b+488, b+472)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eu
	l = n
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	if base.F64_gt(w, float64(0)) != 0 {
		goto at
	}
	ax = 0
au:
	v = ax
	s = ax
	goto aj
at:
	ax = -1
	goto au
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	Fn2472(m, b+1616, b+456, b+440)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	l = v
	goto f
al:
	cK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bb+cK+s<<3)))
	if t == 0 {
		bD = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bD
		*(*int64)(unsafe.Add(a, uint32(o))) = bD
		goto c
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = t
		goto c
	}
	if t&4398046511104 != 0 {
		Fn3677(m, o, t)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto c
am:
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ej
	Fn2158(m, b+1472, b+424, s)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bz = dU
	bG = ek
	goto an
as:
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ey
	Fn2472(m, b+1424, b+520, b+504)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eA
	l = n
	goto f
aq:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1704)) = base.F64_add(d1, float64(1))
	n = l
	goto T
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	x = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = x
	if u == 72 {
		goto av
	}
	if u != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	Fn3696(m, 42, 84208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
ar:
	if aP == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eH
	cS = Fn3682(m, b+312)
	a = m.M
	if cS == 0 {
		goto v
	}
	goto u
w:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = c6 + -2
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1700)) = 2
	aH = l
	aI = bh
	af = f
	ag = h
	ah = i
	aJ = c
	aK = d
	al = e
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	Fn1765(m, b+1584, b+136, b+120, b+104)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e9
	Fn3808(m, b+1536, b+88, 229224, 1670048)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bS
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = an
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fa
	Fn2470(m, b+1600, b+72, b+56, b+40, b+24)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bh = g
	goto w
av:
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto x
	}
	q = g
	U = base.I32_trunc_sat_f64_u(x)
ax:
	if 2147483646 < uint32(U) {
		goto y
	}
	if base.F64_ne(x, base.F64_convert_i32_u(U)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eJ
	Fn3773(m, base.I32_trunc_sat_f64_u(dX), U, b+248)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eL
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	V = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bc = 72
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[6]))))
	aA = V * 12
	W = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	cV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	if uint32(cV) <= uint32(W) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7]))) = W + bd
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(W)>>4)))) = uint8(bc)
	X = W
aA:
	aB = d + X
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	be = 72
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[6]))))
	aC = V * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	cY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	if uint32(cY) <= uint32(Y) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7]))) = Y + bf
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(Y)>>4)))) = uint8(be)
	C = Y
aC:
	D = d + C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	Fn3770(m, C, bg, b+232)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bQ
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(C)
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn1936(m, b+1600, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bh = q
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	if base.F64_gt(x, float64(0)) != 0 {
		goto aD
	}
	az = 0
aE:
	q = az
	U = az
	goto ax
aD:
	az = -1
	goto aE
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eR
	Fn1765(m, b+1568, b+296, b+280, b+264)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ay
az:
	cX = Fn3698(m, bd, bc)
	a = m.M
	X = cX
	goto aA
aB:
	c0 = Fn3698(m, bf, be)
	a = m.M
	C = c0
	goto aC
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fq
	Fn3808(m, b+1536, b+1016, 229224, 1670120)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b0
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ap
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_add(d4, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b0
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fr
	Fn2470(m, b+1712, b+1000, b+984, b+968, b+952)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto P
L:
	dd = Fn3698(m, bj, bi)
	a = m.M
	ab = dd
	goto M
N:
	dg = Fn3698(m, bl, bk)
	a = m.M
	E = dg
	goto O
Q:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ca
	Fn3808(m, b+1520, b+824, 84400, 1670192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fK
	Fn2465(m, b+1072, b+808, b+792, b+776)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bo = 72
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[6]))))
	aG = bn * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	do = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	if uint32(do) <= uint32(ad) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7]))) = ad + bp
	dp = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(ad)>>4)))) = uint8(bo)
	G = ad
aG:
	ae = d + G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = G + 16
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bq
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fB
	Fn3770(m, G, bq, b+696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(G)
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
	Fn1775(m, b+1600, b+680, b+664)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto n
aF:
	dq = Fn3698(m, bp, bo)
	a = m.M
	G = dq
	goto aG
z:
	dz = *(*int32)(unsafe.Add(a, _consts[16]))
	bs = n
	bt = dz + -1
	goto k
I:
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cg
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cg
	Fn1560(m, b+1632, b+552, 352, b+536, 1104992, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fR
	goto z
H:
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ce
	cf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cf
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3836)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3844)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	Fn1678(m, b+1200, b+600, b+584, b+568)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = 0
	goto z
F:
	bu = int32(fU)
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = b + 1052
	bx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bx == 0 {
		goto A
	}
	if bw == 0 {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dE == bw {
		goto aH
	}
	aM = 0
aI:
	if aM != 0 {
		d8 = *(*float64)(unsafe.Add(a, uint32(b)+3848))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+3844))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+3840))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+3836))
		dI = *(*int32)(unsafe.Add(a, uint32(b)+3832))
		dJ = *(*int32)(unsafe.Add(a, uint32(b)+3828))
		dK = *(*int32)(unsafe.Add(a, uint32(b)+3824))
		dL = *(*int32)(unsafe.Add(a, uint32(b)+3820))
		aS = aM
		k = dK
		g = dL
		z = dJ
		H = dI
		I = dH
		J = dG
		K = dF
		ai = d8
		aq = bv
		goto B
	}
	Fn21(m, aL, bv)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aM = bx
	goto aI
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dg, b, dh, di, aR, c, g, dj, t, af, dk, aS, aT, aU, aV, dl int32
	var aW, h, dm, u, ag, dn, aX, aY, aZ, a0, do, a1, a2, i, dp, v int32
	var ah, dq, a3, a4, a5, dr, ds, a6, d, dt, w, ai, du, a7, a8, a9 int32
	var ba, dv, dw, x, aj, dx, bb, bc, bd, be, dy, dz, y, ak, dA, bf int32
	var bg, bh, bi, dB, dC, z, al, dD, bj, bk, bl, bm, dE, dF, A, am int32
	var dG, bn, bo, bp, bq, dH, br, B, dI, C, an, dJ, bs, bt, bu, dK int32
	var dL, bv, j, dM, D, ao, dN, bw, bx, by, dO, dP, dQ, E, ap, dR int32
	var bz, bA, bB, dS, dT, bC, k, dU, F, aq, dV, bD, bE, bF, bG, dW int32
	var bH, l, dX, G, ar, dY, bI, bJ, bK, dZ, d0, d1, H, as, d2, bL int32
	var bM, bN, d3, d4, d5, I, at, d6, bO, bP, bQ, d7, d8, d9, J, au int32
	var ea, bR, bS, bT, bU, eb, bV, n, ec, K, av, ed, bW, bX, bY, bZ int32
	var ee, b0, L, ef, N, aw, eg, b1, b2, b3, eh, ei, ej, O, ax, ek int32
	var b4, b5, b6, el, em, b7, o, en, P, ay, eo, b8, b9, ca, ep, eq int32
	var cb, Q, er, R, az, es, cc, cd, ce, et, eu, ev, S, aA, ew, cf int32
	var cg, ch, ex, ey, ci, p, ez, T, aB, eA, cj, ck, cl, eB, eC, eD int32
	var U, aC, eE, cm, cn, co, eF, eG, eH, V, aD, eI, cp, cq, cr, eJ int32
	var eK, eL, W, aE, eM, cs, ct, cu, eN, eO, eP, X, aF, eQ, cv, cw int32
	var cx, eR, eS, cy, q, eT, Y, aG, eU, cz, cA, cB, eV, eW, eX, Z int32
	var aH, eY, cC, cD, cE, eZ, e0, e1, aa, aI, e2, cF, cG, cH, e3, e4 int32
	var e5, ab, aJ, e6, cI, cJ, cK, e7, e8, cL, ac, e9, ad, aK, fa, cM int32
	var cN, cO, fb, fc, cP, r, fd, ae, aL, fe, cQ, cR, cS, ff, fg, cT int32
	var aM, fh, fi, fj, fk, fl, fm int32
	var cU, e, fn, cV, fo, fp, fq, fr, fs, cW, ft, fu, fv, fw, cX, fx int64
	var fy, fz, fA, fB, aN, fC, fD, fE, fF, fG, cY, fH, fI, fJ, fK, cZ int64
	var fL, fM, fN, fO, c0, fP, fQ, fR, fS, c1, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, c2, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, c3, gc int64
	var gd, ge, gf, c4, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, aO, gu, gv, gw, gx, gy, gz, c5, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, c6, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, c7, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, c8, hm, hn, ho, hp int64
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int64
	var hG, hH, c9, hI, hJ, hK, hL, hM, aP, hN, hO, da, db, hP, hQ, hR int64
	var hS, hT, dc int64
	var hU, hV, hW, hX, f, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 float64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, s, dd, de, aQ, df float64
	dg = m.G0
	b = dg - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dh-(b+1152)) < 131073 {
		goto c
	}
	Fn1428(m, b+1152)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
c:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cU
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto W
	}
	aR = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hU = *(*float64)(unsafe.Add(a, uint32(l3)))
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fn == 7 {
		goto X
	}
	g = aR
Y:
	if g == 0 {
		t = aR
		goto Z
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	t = dj
Z:
	if t == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(af)>>16) != t {
		goto d
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aS = c + dk
	aT = af & 65535
	aU = 3
	aV = aT << (uint(aU) % 32)
	hV = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aS+aV+af&65528)+8)) = hV
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aV&524224))) = uint8(cV)
	if uint32(base.I32_wrap_i64(cV)) < uint32(aU) {
		goto e
	}
	Fn3725(m, g)
	a = m.M
e:
	aW = 0
	hW = *(*float64)(unsafe.Add(a, uint32(l3)))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fs == 7 {
		goto aa
	}
	h = aW
ab:
	if h == 0 {
		u = aW
		goto ac
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	u = dm
ac:
	if u == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[22])))
	if int32(uint32(ag)>>16) != u {
		goto f
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aX = c + dn
	aY = ag & 65535
	aZ = 3
	a0 = aY << (uint(aZ) % 32)
	hX = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(aX+a0+ag&65528)+8)) = hX
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+a0&524224))) = uint8(cW)
	if uint32(base.I32_wrap_i64(cW)) < uint32(aZ) {
		goto g
	}
	Fn3725(m, h)
	a = m.M
g:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	cX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cX
	a1 = 0
	a2 = base.I32_trunc_sat_f64_u(f)
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx == cX {
		goto ad
	}
	i = a1
ae:
	if i == 0 {
		v = a1
		goto af
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	v = dp
af:
	if v == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[23])))
	if int32(uint32(ah)>>16) != v {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	a3 = c + dq
	a4 = ah & 65535
	a5 = a4 << 3
	*(*int64)(unsafe.Add(a, uint32(a3+a5+ah&65528)+8)) = 0
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))) = uint8(dr)
	Fn3725(m, i)
	a = m.M
ag:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	a6 = 0
	if e == 7 {
		goto ah
	}
	d = a6
ai:
	if d == 0 {
		w = a6
		goto aj
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = dt
aj:
	if w == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[24])))
	if int32(uint32(ai)>>16) != w {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a7 = c + du
	a8 = ai & 65535
	a9 = 3
	ba = a8 << (uint(a9) % 32)
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(a7+ba+ai&65528)+8)) = hY
	*(*uint8)(unsafe.Add(a, uint32(a7+a8+ba&524224))) = uint8(aN)
	if uint32(base.I32_wrap_i64(aN)) < uint32(a9) {
		goto j
	}
	Fn3725(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto ak
	}
	x = 0
al:
	if x == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[25])))
	if int32(uint32(aj)>>16) != x {
		goto k
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	dx = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bb = c + dx
	bc = aj & 65535
	bd = 3
	be = bc << (uint(bd) % 32)
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(bb+be+aj&65528)+8)) = hZ
	*(*uint8)(unsafe.Add(a, uint32(bb+bc+be&524224))) = uint8(cY)
	if uint32(base.I32_wrap_i64(cY)) < uint32(bd) {
		goto l
	}
	Fn3725(m, d)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto am
	}
	y = 0
an:
	if y == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[26])))
	if int32(uint32(ak)>>16) != y {
		goto m
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	dA = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bf = c + dA
	bg = ak & 65535
	bh = 3
	bi = bg << (uint(bh) % 32)
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(bf+bi+ak&65528)+8)) = h0
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bi&524224))) = uint8(cZ)
	if uint32(base.I32_wrap_i64(cZ)) < uint32(bh) {
		goto n
	}
	Fn3725(m, d)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto ao
	}
	z = 0
ap:
	if z == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[27])))
	if int32(uint32(al)>>16) != z {
		goto o
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	dD = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bj = c + dD
	bk = al & 65535
	bl = 3
	bm = bk << (uint(bl) % 32)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(bj+bm+al&65528)+8)) = h1
	*(*uint8)(unsafe.Add(a, uint32(bj+bk+bm&524224))) = uint8(c0)
	if uint32(base.I32_wrap_i64(c0)) < uint32(bl) {
		goto p
	}
	Fn3725(m, d)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto aq
	}
	A = 0
ar:
	if A == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[28])))
	if int32(uint32(am)>>16) != A {
		goto q
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	dG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bn = c + dG
	bo = am & 65535
	bp = 3
	bq = bo << (uint(bp) % 32)
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(bn+bq+am&65528)+8)) = h2
	*(*uint8)(unsafe.Add(a, uint32(bn+bo+bq&524224))) = uint8(c1)
	if uint32(base.I32_wrap_i64(c1)) < uint32(bp) {
		goto r
	}
	Fn3725(m, d)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	br = 0
	h3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fX == 7 {
		goto as
	}
	B = br
at:
	if B == 0 {
		C = br
		goto au
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dI
au:
	if C == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[29])))
	if int32(uint32(an)>>16) != C {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bs = c + dJ
	bt = an & 65535
	bu = bt << 3
	*(*int64)(unsafe.Add(a, uint32(bs+bu+an&65528)+8)) = 0
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))) = uint8(dK)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c2
	bv = 0
	h4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f2 == c2 {
		goto aw
	}
	j = bv
ax:
	if j == 0 {
		D = bv
		goto ay
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	D = dM
ay:
	if D == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[30])))
	if int32(uint32(ao)>>16) != D {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bw = c + dN
	bx = ao & 65535
	by = bx << 3
	*(*int64)(unsafe.Add(a, uint32(bw+by+ao&65528)+8)) = 0
	dO = 7
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))) = uint8(dO)
	Fn3725(m, j)
	a = m.M
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto aA
	}
	E = 0
aB:
	if E == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[31])))
	if int32(uint32(ap)>>16) != E {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bz = c + dR
	bA = ap & 65535
	bB = bA << 3
	*(*int64)(unsafe.Add(a, uint32(bz+bB+ap&65528)+8)) = 0
	dS = 7
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))) = uint8(dS)
	Fn3725(m, d)
	a = m.M
aC:
	bC = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gb == 7 {
		goto aD
	}
	k = bC
aE:
	if k == 0 {
		F = bC
		goto aF
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	F = dU
aF:
	if F == 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[32])))
	if int32(uint32(aq)>>16) != F {
		goto v
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bD = c + dV
	bE = aq & 65535
	bF = 3
	bG = bE << (uint(bF) % 32)
	h6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(bD+bG+aq&65528)+8)) = h6
	*(*uint8)(unsafe.Add(a, uint32(bD+bE+bG&524224))) = uint8(c3)
	if uint32(base.I32_wrap_i64(c3)) < uint32(bF) {
		goto w
	}
	Fn3725(m, k)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c4
	bH = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gg == c4 {
		goto aG
	}
	l = bH
aH:
	if l == 0 {
		G = bH
		goto aI
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	G = dX
aI:
	if G == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[33])))
	if int32(uint32(ar)>>16) != G {
		goto x
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bI = c + dY
	bJ = ar & 65535
	bK = bJ << 3
	*(*int64)(unsafe.Add(a, uint32(bI+bK+ar&65528)+8)) = 0
	dZ = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))) = uint8(dZ)
	Fn3725(m, l)
	a = m.M
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto aK
	}
	H = 0
aL:
	if H == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[34])))
	if int32(uint32(as)>>16) != H {
		goto y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bL = c + d2
	bM = as & 65535
	bN = bM << 3
	*(*int64)(unsafe.Add(a, uint32(bL+bN+as&65528)+8)) = 0
	d3 = 7
	*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))) = uint8(d3)
	Fn3725(m, d)
	a = m.M
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto aN
	}
	I = 0
aO:
	if I == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[35])))
	if int32(uint32(at)>>16) != I {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bO = c + d6
	bP = at & 65535
	bQ = bP << 3
	*(*int64)(unsafe.Add(a, uint32(bO+bQ+at&65528)+8)) = 0
	d7 = 7
	*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))) = uint8(d7)
	Fn3725(m, d)
	a = m.M
aP:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aO
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto aQ
	}
	J = 0
aR:
	if J == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[36])))
	if int32(uint32(au)>>16) != J {
		goto A
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bR = c + ea
	bS = au & 65535
	bT = 3
	bU = bS << (uint(bT) % 32)
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(bR+bU+au&65528)+8)) = h8
	*(*uint8)(unsafe.Add(a, uint32(bR+bS+bU&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(bT) {
		goto B
	}
	Fn3725(m, d)
	a = m.M
B:
	bV = 0
	h9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gz == 7 {
		goto aS
	}
	n = bV
aT:
	if n == 0 {
		K = bV
		goto aU
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	K = ec
aU:
	if K == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[37])))
	if int32(uint32(av)>>16) != K {
		goto C
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bW = c + ed
	bX = av & 65535
	bY = 3
	bZ = bX << (uint(bY) % 32)
	ia = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(bW+bZ+av&65528)+8)) = ia
	*(*uint8)(unsafe.Add(a, uint32(bW+bX+bZ&524224))) = uint8(c5)
	if uint32(base.I32_wrap_i64(c5)) < uint32(bY) {
		goto D
	}
	Fn3725(m, n)
	a = m.M
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	b0 = 0
	ib = *(*float64)(unsafe.Add(a, uint32(l3)))
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gE == 7 {
		goto aV
	}
	L = b0
aW:
	if L == 0 {
		N = b0
		goto aX
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = ef
aX:
	if N == 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[38])))
	if int32(uint32(aw)>>16) != N {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	b1 = c + eg
	b2 = aw & 65535
	b3 = b2 << 3
	*(*int64)(unsafe.Add(a, uint32(b1+b3+aw&65528)+8)) = 0
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))) = uint8(eh)
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto aZ
	}
	O = 0
a0:
	if O == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[39])))
	if int32(uint32(ax)>>16) != O {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b4 = c + ek
	b5 = ax & 65535
	b6 = b5 << 3
	*(*int64)(unsafe.Add(a, uint32(b4+b6+ax&65528)+8)) = 0
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))) = uint8(el)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c6
	b7 = 0
	ic = *(*float64)(unsafe.Add(a, uint32(l3)))
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gN == c6 {
		goto a2
	}
	o = b7
a3:
	if o == 0 {
		P = b7
		goto a4
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	P = en
a4:
	if P == 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[40])))
	if int32(uint32(ay)>>16) != P {
		goto G
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	b8 = c + eo
	b9 = ay & 65535
	ca = b9 << 3
	*(*int64)(unsafe.Add(a, uint32(b8+ca+ay&65528)+8)) = 0
	ep = 7
	*(*uint8)(unsafe.Add(a, uint32(b8+b9+ca&524224))) = uint8(ep)
	Fn3725(m, o)
	a = m.M
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	cb = 0
	id = *(*float64)(unsafe.Add(a, uint32(l3)))
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gS == 7 {
		goto a6
	}
	Q = cb
a7:
	if Q == 0 {
		R = cb
		goto a8
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = er
a8:
	if R == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[41])))
	if int32(uint32(az)>>16) != R {
		goto H
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cc = c + es
	cd = az & 65535
	ce = cd << 3
	*(*int64)(unsafe.Add(a, uint32(cc+ce+az&65528)+8)) = 0
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))) = uint8(et)
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto ba
	}
	S = 0
bb:
	if S == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[42])))
	if int32(uint32(aA)>>16) != S {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cf = c + ew
	cg = aA & 65535
	ch = cg << 3
	*(*int64)(unsafe.Add(a, uint32(cf+ch+aA&65528)+8)) = 0
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))) = uint8(ex)
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c7
	ci = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l3)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g1 == c7 {
		goto bd
	}
	p = ci
be:
	if p == 0 {
		T = ci
		goto bf
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	T = ez
bf:
	if T == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[43])))
	if int32(uint32(aB)>>16) != T {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	cj = c + eA
	ck = aB & 65535
	cl = ck << 3
	*(*int64)(unsafe.Add(a, uint32(cj+cl+aB&65528)+8)) = 0
	eB = 7
	*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))) = uint8(eB)
	Fn3725(m, p)
	a = m.M
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = int64(-9223372036854775807 - 1)
	if d != 0 {
		goto bh
	}
	U = 0
bi:
	if U == 0 {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[44])))
	if int32(uint32(aC)>>16) != U {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cm = c + eE
	cn = aC & 65535
	co = cn << 3
	*(*int64)(unsafe.Add(a, uint32(cm+co+aC&65528)+8)) = int64(-9223372036854775807 - 1)
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))) = uint8(eF)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = -4615739258092021350
	if d != 0 {
		goto bk
	}
	V = 0
bl:
	if V == 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[45])))
	if int32(uint32(aD)>>16) != V {
		goto L
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cp = c + eI
	cq = aD & 65535
	cr = cq << 3
	*(*int64)(unsafe.Add(a, uint32(cp+cr+aD&65528)+8)) = -4615739258092021350
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))) = uint8(eJ)
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = int64(-9223372036854775807 - 1)
	if d != 0 {
		goto bn
	}
	W = 0
bo:
	if W == 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[46])))
	if int32(uint32(aE)>>16) != W {
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cs = c + eM
	ct = aE & 65535
	cu = ct << 3
	*(*int64)(unsafe.Add(a, uint32(cs+cu+aE&65528)+8)) = int64(-9223372036854775807 - 1)
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))) = uint8(eN)
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = int64(-9223372036854775807 - 1)
	if d != 0 {
		goto bq
	}
	X = 0
br:
	if X == 0 {
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[47])))
	if int32(uint32(aF)>>16) != X {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cv = c + eQ
	cw = aF & 65535
	cx = cw << 3
	*(*int64)(unsafe.Add(a, uint32(cv+cx+aF&65528)+8)) = int64(-9223372036854775807 - 1)
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(cv+cw+cx&524224))) = uint8(eR)
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c8
	cy = 0
	ig = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == c8 {
		goto bt
	}
	q = cy
bu:
	if q == 0 {
		Y = cy
		goto bv
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	Y = eT
bv:
	if Y == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[48])))
	if int32(uint32(aG)>>16) != Y {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	cz = c + eU
	cA = aG & 65535
	cB = cA << 3
	*(*int64)(unsafe.Add(a, uint32(cz+cB+aG&65528)+8)) = 0
	eV = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+cA+cB&524224))) = uint8(eV)
	Fn3725(m, q)
	a = m.M
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	if d != 0 {
		goto bx
	}
	Z = 0
by:
	if Z == 0 {
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[49])))
	if int32(uint32(aH)>>16) != Z {
		goto P
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cC = c + eY
	cD = aH & 65535
	cE = cD << 3
	*(*int64)(unsafe.Add(a, uint32(cC+cE+aH&65528)+8)) = 0
	eZ = 7
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))) = uint8(eZ)
	Fn3725(m, d)
	a = m.M
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto bA
	}
	aa = 0
bB:
	if aa == 0 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[50])))
	if int32(uint32(aI)>>16) != aa {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cF = c + e2
	cG = aI & 65535
	cH = cG << 3
	*(*int64)(unsafe.Add(a, uint32(cF+cH+aI&65528)+8)) = 0
	e3 = 7
	*(*uint8)(unsafe.Add(a, uint32(cF+cG+cH&524224))) = uint8(e3)
	Fn3725(m, d)
	a = m.M
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	if d != 0 {
		goto bD
	}
	ab = 0
bE:
	if ab == 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[51])))
	if int32(uint32(aJ)>>16) != ab {
		goto R
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cI = c + e6
	cJ = aJ & 65535
	cK = cJ << 3
	*(*int64)(unsafe.Add(a, uint32(cI+cK+aJ&65528)+8)) = 0
	e7 = 7
	*(*uint8)(unsafe.Add(a, uint32(cI+cJ+cK&524224))) = uint8(e7)
	Fn3725(m, d)
	a = m.M
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	cL = 0
	ih = *(*float64)(unsafe.Add(a, uint32(l3)))
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hD == 7 {
		goto bG
	}
	ac = cL
bH:
	if ac == 0 {
		ad = cL
		goto bI
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = e9
bI:
	if ad == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[52])))
	if int32(uint32(aK)>>16) != ad {
		goto S
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cM = c + fa
	cN = aK & 65535
	cO = cN << 3
	*(*int64)(unsafe.Add(a, uint32(cM+cO+aK&65528)+8)) = 0
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(cM+cN+cO&524224))) = uint8(fb)
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	c9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c9
	cP = 0
	ii = *(*float64)(unsafe.Add(a, uint32(l3)))
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hI == c9 {
		goto bK
	}
	r = cP
bL:
	if r == 0 {
		ae = cP
		goto bM
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	ae = fd
bM:
	if ae == 0 {
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[53])))
	if int32(uint32(aL)>>16) != ae {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	cQ = c + fe
	cR = aL & 65535
	cS = cR << 3
	*(*int64)(unsafe.Add(a, uint32(cQ+cS+aL&65528)+8)) = 0
	ff = 7
	*(*uint8)(unsafe.Add(a, uint32(cQ+cR+cS&524224))) = uint8(ff)
	Fn3725(m, r)
	a = m.M
bN:
	cT = c + l1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+3328)))
	s = *(*float64)(unsafe.Add(a, uint32(cT)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = s
	aP = base.I64_extend_i32_u(aM) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aP
	if 1 < uint32((aM+-1)&255) {
		goto bO
	}
	dd = float64(0)
	if base.F64_gt(s, dd)|base.F64_lt(s, dd) != 1 {
		goto b
	}
	aQ = s
bP:
	df = float64(0)
	if base.F64_gt(aQ, df)|base.F64_lt(aQ, df) != 1 {
		goto U
	}
V:
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fl == 0 {
		goto bQ
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hT
bR:
	m.G0 = b + 3264
	return
a:
	return
W:
	Fn3696(m, 42, 84208)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	g = base.I32_trunc_sat_f64_u(hU)
	goto Y
d:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fr
	Fn1560(m, b+3248, b+1104, 87488, b+1088, 1359872, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto e
aa:
	h = base.I32_trunc_sat_f64_u(hW)
	goto ab
f:
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fw
	Fn1560(m, b+3248, b+1072, 88760, b+1056, 1359944, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto g
ad:
	i = a2
	goto ae
h:
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fB
	Fn1560(m, b+3248, b+1040, 156384, b+1024, 1360016, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ag
ah:
	d = a2
	goto ai
i:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fG
	Fn1560(m, b+3248, b+1008, 87728, b+992, 1360088, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto j
ak:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = dw
	goto al
k:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fK
	Fn1560(m, b+3248, b+976, 146200, b+960, 1360160, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto l
am:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = dz
	goto an
m:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fO
	Fn1560(m, b+3248, b+944, 5712, b+928, 1360232, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto n
ao:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = dC
	goto ap
o:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fS
	Fn1560(m, b+3248, b+912, 145080, b+896, 1360304, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto p
aq:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = dF
	goto ar
q:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fW
	Fn1560(m, b+3248, b+880, 148128, b+864, 1360376, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto r
as:
	B = base.I32_trunc_sat_f64_u(h3)
	goto at
s:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f1
	Fn1560(m, b+3248, b+848, 46744, b+832, 1360448, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto av
aw:
	j = base.I32_trunc_sat_f64_u(h4)
	goto ax
t:
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f6
	Fn1560(m, b+3248, b+816, 89024, b+800, 1360520, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto az
aA:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = dQ
	goto aB
u:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ga
	Fn1560(m, b+3248, b+784, 148112, b+768, 1360592, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aC
aD:
	k = base.I32_trunc_sat_f64_u(h5)
	goto aE
v:
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gf
	Fn1560(m, b+3248, b+752, 149184, b+736, 1360664, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto w
aG:
	l = base.I32_trunc_sat_f64_u(h7)
	goto aH
x:
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gk
	Fn1560(m, b+3248, b+720, 158616, b+704, 1360736, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto aJ
aK:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	H = d1
	goto aL
y:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gp
	Fn1560(m, b+3248, b+688, 146216, b+672, 1360808, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aM
aN:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	I = d5
	goto aO
z:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gt
	Fn1560(m, b+3248, b+656, 148144, b+640, 1360880, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aP
aQ:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	J = d9
	goto aR
A:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gy
	Fn1560(m, b+3248, b+624, 158640, b+608, 1360952, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto B
aS:
	n = base.I32_trunc_sat_f64_u(h9)
	goto aT
C:
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gD
	Fn1560(m, b+3248, b+592, 122232, b+576, 1361024, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto D
aV:
	L = base.I32_trunc_sat_f64_u(ib)
	goto aW
E:
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gI
	Fn1560(m, b+3248, b+560, 48576, b+544, 1361096, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aY
aZ:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	O = ej
	goto a0
F:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gM
	Fn1560(m, b+3248, b+528, 147848, b+512, 1361168, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto a1
a2:
	o = base.I32_trunc_sat_f64_u(ic)
	goto a3
G:
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gR
	Fn1560(m, b+3248, b+496, 147904, b+480, 1361240, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto a5
a6:
	Q = base.I32_trunc_sat_f64_u(id)
	goto a7
H:
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gW
	Fn1560(m, b+3248, b+464, 147208, b+448, 1361312, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto a9
ba:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	S = ev
	goto bb
I:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g0
	Fn1560(m, b+3248, b+432, 147224, b+416, 1361384, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bc
bd:
	p = base.I32_trunc_sat_f64_u(ie)
	goto be
J:
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g5
	Fn1560(m, b+3248, b+400, 146928, b+384, 1361456, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bg
bh:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	U = eD
	goto bi
K:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g9
	Fn1560(m, b+3248, b+368, 158568, b+352, 1361528, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bj
bk:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	V = eH
	goto bl
L:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hd
	Fn1560(m, b+3248, b+336, 158592, b+320, 1361600, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bm
bn:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	W = eL
	goto bo
M:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hh
	Fn1560(m, b+3248, b+304, 158736, b+288, 1361672, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bp
bq:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	X = eP
	goto br
N:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hl
	Fn1560(m, b+3248, b+272, 158760, b+256, 1361744, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto bs
bt:
	q = base.I32_trunc_sat_f64_u(ig)
	goto bu
O:
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hq
	Fn1560(m, b+3248, b+240, 89392, b+224, 1361816, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bw
bx:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	Z = eX
	goto by
P:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hu
	Fn1560(m, b+3248, b+208, 144488, b+192, 1361888, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto bz
bA:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	aa = e1
	goto bB
Q:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hy
	Fn1560(m, b+3248, b+176, 89456, b+160, 1361960, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto bC
bD:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ab = e5
	goto bE
R:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hC
	Fn1560(m, b+3248, b+144, 89520, b+128, 1362032, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bF
bG:
	ac = base.I32_trunc_sat_f64_u(ih)
	goto bH
S:
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hH
	Fn1560(m, b+3248, b+112, 158784, b+96, 1362104, 1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto bJ
bK:
	r = base.I32_trunc_sat_f64_u(ii)
	goto bL
T:
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hM
	Fn1560(m, b+3248, b+80, 158544, b+64, 1362176, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto bN
U:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hR
	Fn1871(m, b+3248, b)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto V
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hP
	fj = Fn3682(m, b+32)
	a = m.M
	if fj != 0 {
		goto V
	}
	goto U
b:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = da
	db = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	fi = Fn3788(m, b+16, 26696, 8)
	a = m.M
	if fi != 0 {
		goto bT
	}
	de = float64(1)
bU:
	aQ = de
	goto bP
bO:
	if aM&255 == 0 {
		goto b
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hO
	fh = Fn3682(m, b+48)
	a = m.M
	if fh != 0 {
		goto bS
	}
	goto b
bT:
	de = float64(0)
	goto bU
bQ:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
	goto bR
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cu, b, cv, cw, g, cx, d, cy, cz, cA, V, cB, W, cC, X, cD int32
	var cE, cF, cG, cH, Y, cI, cJ, cK, cL, Z, cM, aa, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, ab, cV, cW, ac, cX, cY, cZ, c0, ad, c1, ae, c2 int32
	var af, c3, c4, ag, c5, ah, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var ai, dg, aj, dh, di, dj, dk, dl, dm, e, ak, c, dn, do, dp, al int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, am, dE int32
	var dF, dG, dH, dI, dJ, dK, an, dL, dM, dN, ao, dO, dP, dQ, ap, dR int32
	var dS, aq, dT, dU, dV, dW, dX, dY, ar, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, as, eh, at int32
	var au, av, aw, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, ax int64
	var ay, eu, ev, az, aA, ew, ex, aB, aC, ey, ez, aD, aE, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, aF int64
	var aG, eS, eT, aH, aI, eU, eV, aJ, aK, aL, eW, eX, aM, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, aN, aO, fC, fD, fE, fF, fG, fH, fI, fJ, aP int64
	var aQ, fK, fL, aR, aS, fM, fN, aT, aU, fO, fP, aV, aW, fQ, fR, aX int64
	var aY, fS, fT, aZ, a0, fU, fV, a1, a2, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, a3, a4, ga, gb, a5, a6, gc, gd, a7 int64
	var ge, gf, gg, gh, gi, gj, gk, a8, a9, gl, gm, ba, bb, gn, gp, bc int64
	var bd, gq, gr, be, bf, gs, gt, bg, bh, gu, gv, bi, bj, gw, gx, bk int64
	var bl, gy, gz, bm, bn, gA, gB, bo, bp, gC, gD, bq, br, gE, gF, bs int64
	var bt, gG, gH, k, bu, bv, gI, gJ, bw, bx, gK, gL, by, l, gM, gN int64
	var R, gO, gP, gQ, gR, h, gS, gT, bz, bA, gU, gV, gW, gX, bB, bC int64
	var gY, gZ, n, g0, g1, g2, g3, S, g4, g5, f, g6, g7, bD, bE, g8 int64
	var g9, ha, hb, bF, bG, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, r, bH, s, bI, t, bJ, bK, u, bL, v, bM, w, bN, x, bO float64
	var y, bP, z, bQ, bR, bS, bT, bU, bV, A, bW, B, bX, bY, C, bZ float64
	var D, b0, E, b1, F, b2, G, b3, H, b4, I, b5, J, b6, K, b7 float64
	var b8, T, b9, hl, ca, o, cb, cc, L, cd, ce, N, cf, cg, O, ch float64
	var ci, cj, hm, i, ck, hn, cl, p, cm, ho, U, P, cn, co, j, cp float64
	var Q, cq, q, cr, cs, ct float64
	cu = m.G0
	b = cu - 4688
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cv-(b+2624)) < 131073 {
		goto o
	}
	Fn1428(m, b+2624)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto p
	}
o:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = au
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g|128 != 195 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	hk = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = cx + base.I32_trunc_sat_f64_u(hk)
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cy + -2 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	hl = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = ak + base.I32_trunc_sat_f64_u(hl)
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dn + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	case 5:
		goto E
	case 6:
		goto F
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 4688
	return
p:
	return
G:
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hh
	as = Fn3788(m, b+1552, 148776, 3)
	a = m.M
	if as != 0 {
		at = as
		goto H
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hj
	eh = Fn3788(m, b+1536, 148760, 8)
	a = m.M
	at = eh
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(at)
	goto c
I:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aP
	aQ = 4684348893616406528
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aQ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aP
	dm = Fn3789(m, b+1584, b+1568)
	a = m.M
	if dm != 0 {
		goto G
	}
	goto b
i:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fJ
	dl = Fn3788(m, b+1952, 148720, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dl)
	goto c
J:
	if aM == 0 {
		goto i
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fH
	dk = Fn3682(m, b+1968)
	a = m.M
	if dk != 0 {
		goto b
	}
	goto i
K:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aN
	aO = 4684349443372220416
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aO
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aN
	di = Fn3789(m, b+1632, b+1616)
	a = m.M
	if di == 0 {
		goto b
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fF
	dj = Fn3788(m, b+1600, 148896, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dj)
	goto c
j:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fv
	ai = Fn3788(m, b+1680, 147920, 4)
	a = m.M
	if ai != 0 {
		aj = ai
		goto L
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fx
	dg = Fn3788(m, b+1664, 148888, 4)
	a = m.M
	aj = dg
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	T = base.F64_convert_i32_s(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = T
	b9 = float64(0)
	if base.F64_gt(T, b9)|base.F64_lt(T, b9) != 0 {
		goto M
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fz
	dh = Fn3788(m, b+1648, 148704, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(dh)
M:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	goto c
N:
	if aJ == 0 {
		goto j
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ft
	df = Fn3682(m, b+1696)
	a = m.M
	if df != 0 {
		goto b
	}
	goto j
O:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	ag = Fn3788(m, b+1904, 148800, 4)
	a = m.M
	if ag != 0 {
		ah = ag
		goto P
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e9
	c5 = Fn3788(m, b+1888, 148808, 8)
	a = m.M
	ah = c5
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	C = base.F64_convert_i32_s(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = C
	bZ = float64(0)
	if base.F64_gt(C, bZ)|base.F64_lt(C, bZ) != 0 {
		D = C
		goto Q
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fb
	c6 = Fn3788(m, b+1872, 148824, 7)
	a = m.M
	D = base.F64_convert_i32_s(c6)
Q:
	b0 = float64(0)
	if base.F64_gt(D, b0)|base.F64_lt(D, b0) != 0 {
		E = D
		goto R
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fd
	c7 = Fn3788(m, b+1856, 148840, 4)
	a = m.M
	E = base.F64_convert_i32_s(c7)
R:
	b1 = float64(0)
	if base.F64_gt(E, b1)|base.F64_lt(E, b1) != 0 {
		F = E
		goto S
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ff
	c8 = Fn3788(m, b+1840, 148848, 4)
	a = m.M
	F = base.F64_convert_i32_s(c8)
S:
	b2 = float64(0)
	if base.F64_gt(F, b2)|base.F64_lt(F, b2) != 0 {
		G = F
		goto T
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fh
	c9 = Fn3788(m, b+1824, 120944, 5)
	a = m.M
	G = base.F64_convert_i32_s(c9)
T:
	b3 = float64(0)
	if base.F64_gt(G, b3)|base.F64_lt(G, b3) != 0 {
		H = G
		goto U
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fj
	da = Fn3788(m, b+1808, 148856, 8)
	a = m.M
	H = base.F64_convert_i32_s(da)
U:
	b4 = float64(0)
	if base.F64_gt(H, b4)|base.F64_lt(H, b4) != 0 {
		I = H
		goto V
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fl
	db = Fn3788(m, b+1792, 148872, 8)
	a = m.M
	I = base.F64_convert_i32_s(db)
V:
	b5 = float64(0)
	if base.F64_gt(I, b5)|base.F64_lt(I, b5) != 0 {
		J = I
		goto W
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fn
	dc = Fn3788(m, b+1776, 98008, 5)
	a = m.M
	J = base.F64_convert_i32_s(dc)
W:
	b6 = float64(0)
	if base.F64_gt(J, b6)|base.F64_lt(J, b6) != 0 {
		K = J
		goto X
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fp
	dd = Fn3788(m, b+1760, 98024, 6)
	a = m.M
	K = base.F64_convert_i32_s(dd)
X:
	b7 = float64(0)
	if base.F64_gt(K, b7)|base.F64_lt(K, b7) != 0 {
		b8 = K
		goto Y
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fr
	de = Fn3788(m, b+1744, 148760, 8)
	a = m.M
	b8 = base.F64_convert_i32_s(de)
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b8
	goto c
k:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eZ
	ae = Fn3788(m, b+1424, 148616, 2)
	a = m.M
	if ae != 0 {
		af = ae
		goto Z
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e1
	c2 = Fn3788(m, b+1408, 98008, 5)
	a = m.M
	af = c2
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	A = base.F64_convert_i32_s(af)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = A
	bW = float64(0)
	if base.F64_gt(A, bW)|base.F64_lt(A, bW) != 0 {
		B = A
		goto aa
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e3
	c3 = Fn3788(m, b+1392, 98024, 6)
	a = m.M
	B = base.F64_convert_i32_s(c3)
aa:
	bX = float64(0)
	if base.F64_gt(B, bX)|base.F64_lt(B, bX) != 0 {
		bY = B
		goto ab
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e5
	c4 = Fn3788(m, b+1376, 148760, 8)
	a = m.M
	bY = base.F64_convert_i32_s(c4)
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	goto c
z:
	if g != 195 {
		goto ac
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ad = cZ
ad:
	if ad != 35 {
		goto b
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aK
	aL = 4684350268005941248
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aL
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	c1 = Fn3789(m, b+2000, b+1984)
	a = m.M
	if c1 == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aM+-1) {
		goto J
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l4)))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto i
	}
	goto b
w:
	if g != 195 {
		goto ae
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ac = cV
af:
	if ac != 104 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aF
	aG = 4684322505337339904
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aG
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aF
	cX = Fn3789(m, b+1936, b+1920)
	a = m.M
	if cX != 0 {
		goto O
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aH
	aI = 4684349993128034304
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aI
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	cY = Fn3789(m, b+1728, b+1712)
	a = m.M
	if cY == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aJ+-1) {
		goto N
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l4)))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto j
	}
	goto b
y:
	if g != 195 {
		goto ag
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ab = cT
ah:
	switch ab&65535 + -99 {
	case 0:
		goto I
	default:
		goto b
	case 3:
		goto K
	}
x:
	if g != 195 {
		goto ai
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Y = cG
aj:
	if Y != 116 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ax
	ay = 4684346694593150976
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ay
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ax
	cI = Fn3789(m, b+1520, b+1504)
	a = m.M
	if cI != 0 {
		goto k
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = az
	aA = 4684347244348964864
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aA
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = az
	cJ = Fn3789(m, b+1488, b+1472)
	a = m.M
	if cJ != 0 {
		goto k
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aB
	aC = 4684347794104778752
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aC
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	cK = Fn3789(m, b+1456, b+1440)
	a = m.M
	if cK != 0 {
		goto k
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aD
	aE = 4684348343860592640
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aE
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aD
	cL = Fn3789(m, b+1360, b+1344)
	a = m.M
	if cL == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eD
	Z = Fn3788(m, b+1328, 148784, 7)
	a = m.M
	if Z != 0 {
		aa = Z
		goto ak
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eF
	cM = Fn3788(m, b+1312, 148688, 8)
	a = m.M
	aa = cM
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	u = base.F64_convert_i32_s(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = u
	bL = float64(0)
	if base.F64_gt(u, bL)|base.F64_lt(u, bL) != 0 {
		v = u
		goto al
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eH
	cN = Fn3788(m, b+1296, 148624, 5)
	a = m.M
	v = base.F64_convert_i32_s(cN)
al:
	bM = float64(0)
	if base.F64_gt(v, bM)|base.F64_lt(v, bM) != 0 {
		w = v
		goto am
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eJ
	cO = Fn3788(m, b+1280, 148656, 5)
	a = m.M
	w = base.F64_convert_i32_s(cO)
am:
	bN = float64(0)
	if base.F64_gt(w, bN)|base.F64_lt(w, bN) != 0 {
		x = w
		goto an
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eL
	cP = Fn3788(m, b+1264, 148640, 5)
	a = m.M
	x = base.F64_convert_i32_s(cP)
an:
	bO = float64(0)
	if base.F64_gt(x, bO)|base.F64_lt(x, bO) != 0 {
		y = x
		goto ao
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eN
	cQ = Fn3788(m, b+1248, 98008, 5)
	a = m.M
	y = base.F64_convert_i32_s(cQ)
ao:
	bP = float64(0)
	if base.F64_gt(y, bP)|base.F64_lt(y, bP) != 0 {
		z = y
		goto ap
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eP
	cR = Fn3788(m, b+1232, 98024, 6)
	a = m.M
	z = base.F64_convert_i32_s(cR)
ap:
	bQ = float64(0)
	if base.F64_gt(z, bQ)|base.F64_lt(z, bQ) != 0 {
		bR = z
		goto aq
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eR
	cS = Fn3788(m, b+1216, 148760, 8)
	a = m.M
	bR = base.F64_convert_i32_s(cS)
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bR
	goto c
v:
	if g != 195 {
		goto ar
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	V = cz
as:
	if V != 116 {
		goto b
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = av
	aw = 4684346419715244032
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aw
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = av
	cB = Fn3789(m, b+1200, b+1184)
	a = m.M
	if cB == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = el
	W = Fn3788(m, b+1168, 148744, 2)
	a = m.M
	if W != 0 {
		X = W
		goto at
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = en
	cC = Fn3788(m, b+1152, 148752, 2)
	a = m.M
	X = cC
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	r = base.F64_convert_i32_s(X)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = r
	bH = float64(0)
	if base.F64_gt(r, bH)|base.F64_lt(r, bH) != 0 {
		s = r
		goto au
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ep
	cD = Fn3788(m, b+1136, 98008, 5)
	a = m.M
	s = base.F64_convert_i32_s(cD)
au:
	bI = float64(0)
	if base.F64_gt(s, bI)|base.F64_lt(s, bI) != 0 {
		t = s
		goto av
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = er
	cE = Fn3788(m, b+1120, 98024, 6)
	a = m.M
	t = base.F64_convert_i32_s(cE)
av:
	bJ = float64(0)
	if base.F64_gt(t, bJ)|base.F64_lt(t, bJ) != 0 {
		bK = t
		goto aw
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = et
	cF = Fn3788(m, b+1104, 148760, 8)
	a = m.M
	bK = base.F64_convert_i32_s(cF)
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bK
	goto c
ar:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	V = cA
	goto as
ai:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Y = cH
	goto aj
ag:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = cU
	goto ah
ae:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ac = cW
	goto af
ac:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = c0
	goto ad
f:
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hf
	eg = Fn3788(m, b+512, 148976, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if eg != 0 {
		goto ax
	}
	ct = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ct
	goto c
az:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	bG = 4684348893616406528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	ef = Fn3789(m, b+608, b+592)
	a = m.M
	if ef != 0 {
		goto f
	}
	goto a
aA:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bB
	bC = 4684355765564080128
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bC
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bB
	d9 = Fn3789(m, b+1088, b+1072)
	a = m.M
	if d9 == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = j
	if 1 < uint64(n+-1) {
		goto aB
	}
	cp = float64(0)
	if base.F64_gt(j, cp)|base.F64_lt(j, cp) == 1 {
		goto q
	}
	q = j
	f = n
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f
	if 1 < uint64(f+-1) {
		goto aC
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto l
	}
r:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hb
	goto c
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	if 1 < uint64(h+-1) {
		goto aD
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto m
	}
s:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto c
t:
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gR
	d6 = Fn3788(m, b+864, 148728, 9)
	a = m.M
	P = base.F64_convert_i32_s(d6)
	h = 2
	goto h
aE:
	if k != 0 {
		goto aF
	}
	P = i
	h = 0
	goto h
aG:
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = p
	if 1 < uint64(l+-1) {
		goto aH
	}
	cm = float64(0)
	if base.F64_gt(p, cm)|base.F64_lt(p, cm) != 1 {
		goto n
	}
	U = p
	R = l
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	goto c
d:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.B2i32(by == 0) == 0 {
		goto aI
	}
	cl = float64(1)
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto c
aK:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bw
	bx = 4684349443372220416
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bx
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	d2 = Fn3789(m, b+640, b+624)
	a = m.M
	if d2 == 0 {
		goto a
	}
	goto d
aL:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bu
	bv = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bv
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	d1 = Fn3789(m, b+672, b+656)
	a = m.M
	if d1 == 0 {
		goto a
	}
	goto f
C:
	if e != 195 {
		goto aM
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ar = dX
aN:
	switch ar&65535 + -98 {
	case 0:
		goto aA
	default:
		goto a
	case 6:
		goto aO
	}
D:
	if e != 195 {
		goto aP
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aq = dR
aQ:
	switch aq&65535 + -102 {
	case 0:
		goto aR
	default:
		goto a
	case 3:
		goto aL
	case 14:
		goto aS
	}
F:
	if e != 195 {
		goto aT
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ap = dP
aU:
	switch ap&65535 + -99 {
	case 0:
		goto az
	default:
		goto a
	case 3:
		goto aK
	}
B:
	if e != 195 {
		goto aV
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ao = dM
aW:
	if ao != 99 {
		goto a
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bg
	bh = 4684351917273382912
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bh
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	dO = Fn3789(m, b+576, b+560)
	a = m.M
	if dO != 0 {
		goto f
	}
	goto a
E:
	if e != 195 {
		goto aX
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	an = dJ
aY:
	if an != 99 {
		goto a
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = be
	bf = 4684352192151289856
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bf
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	dL = Fn3789(m, b+544, b+528)
	a = m.M
	if dL != 0 {
		goto f
	}
	goto a
A:
	if e != 195 {
		goto aZ
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	al = do
a0:
	switch al&65535 + -104 {
	case 0:
		goto a1
	default:
		goto a
	case 10:
		goto a2
	case 12:
		goto a3
	}
aZ:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	al = dp
	goto a0
a3:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a8
	a9 = 4684351092639662080
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a9
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	dG = Fn3789(m, b+496, b+480)
	a = m.M
	if dG != 0 {
		goto d
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ba
	bb = 4684350817761755136
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bb
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	dH = Fn3789(m, b+464, b+448)
	a = m.M
	if dH != 0 {
		goto d
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bc
	bd = 4684346419715244032
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bd
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	dI = Fn3789(m, b+432, b+416)
	a = m.M
	if dI != 0 {
		goto d
	}
	goto a
a2:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a3
	a4 = 4684358239465242624
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a4
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	dC = Fn3789(m, b+400, b+384)
	a = m.M
	if dC != 0 {
		goto a4
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a5
	a6 = 4684358514343149568
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a6
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	dD = Fn3789(m, b+368, b+352)
	a = m.M
	if dD == 0 {
		goto a
	}
a4:
	am = ak + l1
	hm = *(*float64)(unsafe.Add(a, uint32(am)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = -4616189618054758400
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(am)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gg
	Fn2473(m, b+2048, b+336, b+320)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto p
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gk
	dF = Fn3806(m, b+304, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dF)
	goto c
a1:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aR
	aS = 4684356590197800960
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aS
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	dq = Fn3789(m, b+272, b+256)
	a = m.M
	if dq != 0 {
		goto e
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aT
	aU = 4684356865075707904
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aU
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	dr = Fn3789(m, b+240, b+224)
	a = m.M
	if dr != 0 {
		goto e
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aV
	aW = 4684357139953614848
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aW
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	ds = Fn3789(m, b+208, b+192)
	a = m.M
	if ds != 0 {
		goto e
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aX
	aY = 4684357414831521792
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aY
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	dt = Fn3789(m, b+176, b+160)
	a = m.M
	if dt != 0 {
		goto e
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aZ
	a0 = 4684357689709428736
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a0
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	du = Fn3789(m, b+144, b+128)
	a = m.M
	if du != 0 {
		goto e
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a1
	a2 = 4684357964587335680
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a2
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	dv = Fn3789(m, b+112, b+96)
	a = m.M
	if dv == 0 {
		goto a
	}
e:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	dw = Fn3788(m, b+80, 148912, 2)
	a = m.M
	if dw != 0 {
		o = float64(0)
		goto a5
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	dx = Fn3788(m, b+64, 148920, 2)
	a = m.M
	if dx != 0 {
		goto a6
	}
	ca = float64(1)
a7:
	o = ca
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = o
	cb = float64(0)
	if base.F64_gt(o, cb)|base.F64_lt(o, cb) != 1 {
		L = o
		goto a8
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f3
	dy = Fn3788(m, b+48, 148928, 2)
	a = m.M
	if dy != 0 {
		goto a9
	}
	cc = float64(1)
ba:
	L = cc
a8:
	cd = float64(0)
	if base.F64_gt(L, cd)|base.F64_lt(L, cd) != 1 {
		N = L
		goto bb
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f5
	dz = Fn3788(m, b+32, 148936, 2)
	a = m.M
	if dz != 0 {
		goto bc
	}
	ce = float64(1)
bd:
	N = ce
bb:
	cf = float64(0)
	if base.F64_gt(N, cf)|base.F64_lt(N, cf) != 1 {
		O = N
		goto be
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f7
	dA = Fn3788(m, b+16, 148944, 2)
	a = m.M
	if dA != 0 {
		goto bf
	}
	cg = float64(1)
bg:
	O = cg
be:
	ch = float64(0)
	if base.F64_gt(O, ch)|base.F64_lt(O, ch) != 1 {
		cj = O
		goto bh
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f9
	dB = Fn3788(m, b, 148952, 2)
	a = m.M
	if dB != 0 {
		goto bi
	}
	ci = float64(1)
bj:
	cj = ci
bh:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cj
	goto c
a6:
	ca = float64(0)
	goto a7
a9:
	cc = float64(0)
	goto ba
bc:
	ce = float64(0)
	goto bd
bf:
	cg = float64(0)
	goto bg
bi:
	ci = float64(0)
	goto bj
aX:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	an = dK
	goto aY
aV:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ao = dN
	goto aW
aT:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ap = dQ
	goto aU
aP:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aq = dS
	goto aQ
aS:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bk
	bl = 4684346694593150976
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bl
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	dU = Fn3789(m, b+800, b+784)
	a = m.M
	if dU != 0 {
		goto d
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	bn = 4684347794104778752
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	dV = Fn3789(m, b+768, b+752)
	a = m.M
	if dV != 0 {
		goto d
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bo
	bp = 4684347244348964864
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bp
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	dW = Fn3789(m, b+736, b+720)
	a = m.M
	if dW != 0 {
		goto d
	}
	goto a
aR:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	bj = 4684356040441987072
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bj
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	dT = Fn3789(m, b+704, b+688)
	a = m.M
	if dT != 0 {
		goto d
	}
	goto a
aM:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ar = dY
	goto aN
aO:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bq
	br = 4684322505337339904
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = br
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	dZ = Fn3789(m, b+960, b+944)
	a = m.M
	if dZ != 0 {
		goto aG
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bs
	bt = 4684349993128034304
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bt
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	d0 = Fn3789(m, b+912, b+896)
	a = m.M
	if d0 == 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	if 1 < uint64(k+-1) {
		goto aE
	}
	ck = float64(0)
	if base.F64_gt(i, ck)|base.F64_lt(i, ck) == 1 {
		goto t
	}
	P = i
	h = k
	goto h
aI:
	hn = *(*float64)(unsafe.Add(a, uint32(l3)))
	cl = base.F64_convert_i32_u(base.B2i32(by == 7) & base.B2i32(base.I32_trunc_sat_f64_u(hn) == 0))
	goto aJ
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ho = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = base.F64_convert_i32_u(base.B2i32(d4 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ho) == 0))
	R = 2
	goto u
aH:
	if l == 0 {
		goto n
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gN
	d3 = Fn3682(m, b+928)
	a = m.M
	if d3 != 0 {
		U = p
		R = l
		goto u
	}
	goto n
aF:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gP
	d5 = Fn3682(m, b+880)
	a = m.M
	if d5 == 0 {
		P = i
		h = k
		goto h
	}
	goto t
m:
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bz
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gV
	d8 = Fn3806(m, b+832, b+816)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(d8)
	goto s
aD:
	if h == 0 {
		goto m
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gT
	d7 = Fn3682(m, b+848)
	a = m.M
	if d7 != 0 {
		goto s
	}
	goto m
q:
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g3
	S = 2
	eb = Fn3788(m, b+1040, 148728, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = S
	Q = base.F64_convert_i32_s(eb)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = Q
	cq = float64(0)
	if base.F64_gt(Q, cq)|base.F64_lt(Q, cq) != 0 {
		q = Q
		f = S
		goto g
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g5
	ec = Fn3788(m, b+1024, 148720, 4)
	a = m.M
	q = base.F64_convert_i32_s(ec)
	f = S
	goto g
aB:
	if n == 0 {
		q = j
		f = 0
		goto g
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	ea = Fn3682(m, b+1056)
	a = m.M
	if ea == 0 {
		q = j
		f = n
		goto g
	}
	goto q
l:
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g9
	ee = Fn3806(m, b+992, b+976)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(ee)
	goto r
aC:
	if f == 0 {
		goto l
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g7
	ed = Fn3682(m, b+1008)
	a = m.M
	if ed != 0 {
		goto r
	}
	goto l
ax:
	ct = float64(0)
	goto ay
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cP, b, cQ, cR, g, cS, J, K, D, u, cT, cU, cV, cW, d, cX int32
	var v, L, N, cY, O, cZ, P, Q, c0, c1, R, c2, S, e, c, c3 int32
	var c4, c5, c6, T, U, c7, c8, V, c9, da, db, dc, dd, W, X, Y int32
	var de, Z, aa, df, ab, ac, ad, dg, ae, af, k, dh, ag, di, dj, ah int32
	var l, dk, ai, dl, dm, dn, do, dp, dq, dr, ds, dt, aj, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, ak, al, dO, am, an, dP, ao, dQ, ap, dR, aq, ar, dS, as, dT int32
	var at, dU, au, av, dV, aw, dW, ax, dX, ay, az, dY, aA, dZ, aB, d0 int32
	var aC, aD, d1, aE, d2, aF, d3, aG, aH, d4, aI, d5, aJ, d6, aK, aL int32
	var d7, aM, d8, aN, d9, aO, aP, ea, aQ, eb, aR, ec, aS, aT, ed, aU int32
	var ee, aV, ef, aW, aX, eg, aY, eh, aZ, ei, a0, a1, a2, a3, ej, a4 int32
	var ek, a5, a6, el, a7, em, a8, en, a9, ba, eo, bb, ep, bc, eq, bd int32
	var be, er, es, et, eu, bf, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, bg, eK, eL, bh, eM, eN, eO, eP, eQ, eR int32
	var f, bi, bj, eS, eT, eU, eV, eW, bk, bl, eX, eY, eZ, e0, e1, e2 int64
	var bm, bn, bo, bp, h, e3, e4, e5, e6, e7, e8, e9, bq, br, w, fa int64
	var n, bs, fb, fc, fd, fe, bt, bu, ff, fg, fh, fi, E, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, fj, fk, bE, bF, bG, F, fl, fm, fn, q int64
	var fo, fp, bH, bI, bJ, bK, bL, bM, o, fq, fr, G, fs, ft, fu, r int64
	var fv, fw, bN, bO, bP, bQ, bR, bS, p, fx, fy, fz, fA, H, I, bT int64
	var bU, bV, fB, fC, fD, bW, fE, fF, fG, fH, fI, fJ, bX, fK, fL, fM int64
	var fN, bY, fO, fP, fQ, fR, bZ, fS, fT, fU, fV, b0, fW, fX, fY, fZ int64
	var b1, f0, f1, f2, f3, b2, f4, f5, f6, f7, b3, f8, f9, ga, gb, b4 int64
	var gc, gd, ge, gf, b5, gg, gh, gi, gj, b6, gk, gl, gm, gn, b7, gp int64
	var gq, gr, gs, b8, gt, gu, gv, gw, b9, gx, gy, gz, gA, ca, cb, cc int64
	var gB, gC, gD, gE, cd, gF, ce, gG, gH, gI, gJ, gK, gL, gM, cf, cg int64
	var ch, ci, cj, gN, gO, gP, gQ, gR, ck, cl, cm, cn, gS, i, co, cp int64
	var gT, gU, gV, gW, gX, gY, cq int64
	var cr, cs, s, ct, gZ, g0, j, cu, cv, g1, g2, g3, g4, g5, g6, cw float64
	var cx, cy, cz, x, cA, y, cB, cC, z, cD, cE, cF, cG, cH, A, cI float64
	var B, cJ, C, cK, cL, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh float64
	var hi, hj, hk, hl, hm, cM, cN, t, cO, hn float64
	cP = m.G0
	b = cP - 4080
	m.G0 = b
	if 33030144 <= uint32(b+2016) {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cQ-(b+2016)) < 131073 {
		goto j
	}
	Fn1428(m, b+2016)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	cS = 12
	J = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[6]))))
	D = J * cS
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	if uint32(cT) <= uint32(u) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7]))) = u + K
	cU = *(*int32)(unsafe.Add(a, _consts[9]))
	cV = 37
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(u)>>4)))) = uint8(cV)
	d = u
r:
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cX+d))) = l1
	v = d + 32
	L = 0
s:
	N = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	O = cY + v
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = bi
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	P = cZ + v
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = bi
	Q = L + 2
	if 6 != Q {
		v = v + 32
		L = Q
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c0+d)+4)) = 6
	c1 = 0
	R = Fn3676(m, c1, 6)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + c2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(S))) = g + 151
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	c3 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(c3)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(R)
	Fn3725(m, d)
	a = m.M
	c4 = Fn1862(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(c4)
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eS
	Fn3808(m, b+1984, b+1392, 84088, 1057184)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	switch T {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 33:
		goto z
	case 67:
		goto k
	default:
	}
	if T == 195 {
		goto k
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4673071752606121984
b:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eW
	U = Fn3788(m, b+1360, 536, 9)
	a = m.M
	if U == 0 {
		goto A
	}
	if U != 0 {
		goto B
	}
	cr = float64(1)
C:
	s = cr
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = s
	ct = float64(0)
	if base.F64_gt(s, ct)|base.F64_lt(s, ct) != 1 {
		goto D
	}
	bm = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bn
	Fn1979(m, b+4064, b+1280, 1159059753)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bo
	Fn3808(m, b+4064, b+1264, 84160, 1122920)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e3
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	Fn1510(m, b+1904, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e9
	Fn2465(m, b+4064, b+1184, b+1168, b+1152)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
D:
	bq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bq
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(W)
	X = *(*int32)(unsafe.Add(a, uint32(e+W)))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(X)
	Y = e + X
	br = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+160)))
	g0 = *(*float64)(unsafe.Add(a, uint32(Y)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = g0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fa
	Fn2476(m, b+1888, b+1136, b+1120)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Z = 0
	aa = Fn3676(m, Z, 6)
	a = m.M
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aa + df
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab))) = g + 149
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	j = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = j
	ac = 0
	ad = Fn3676(m, ac, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + dg
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae))) = g + 156
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = j
	cu = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cu
	af = 9
	Fn1512(m, b+1856, af)
	a = m.M
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	k = e + base.I32_trunc_sat_f64_u(cv)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 434041037028460038
	dh = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+88)) = uint8(dh)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = cu
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+64)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+72)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+80)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+96)) = j
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if ag != 0 {
		goto E
	}
	di = Fn3776(m, 95408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(di)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bs
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fd
	Fn2021(m, b+4064, b+1104, 1057256, b+1088)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
F:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	ah = 3
	Fn1512(m, b+1840, ah)
	a = m.M
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	l = e + base.I32_trunc_sat_f64_u(g1)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(fe)
	dk = 1793
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(dk)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cv
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = bt
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if ai != 0 {
		goto G
	}
	dl = Fn3776(m, 95528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(dl)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bu
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fh
	Fn2021(m, b+4064, b+1072, 1057328, b+1056)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
H:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fi
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = E
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto I
	}
	Fn3725(m, d)
	a = m.M
I:
	bv = 4680608904814526464
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	Fn2222(m, b+4064, b+1040)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = g3
	if uint32(base.I32_wrap_i64(bx)) < 3 {
		goto J
	}
	Fn3725(m, d)
	a = m.M
J:
	by = 4681303796163280896
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bz
	Fn2222(m, b+4064, b+1024)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = g4
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto K
	}
	Fn3725(m, d)
	a = m.M
K:
	bB = 4681305445430722560
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bC
	Fn2222(m, b+4064, b+1008)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = g5
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto L
	}
	Fn3725(m, d)
	a = m.M
L:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fk
	Fn3808(m, b+2000, b+992, 90248, 1122992)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = g6
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto M
	}
	Fn3725(m, d)
	a = m.M
M:
	dr = *(*int32)(unsafe.Add(a, _consts[59]))
	if dr != 0 {
		cw = float64(73744)
		goto N
	}
	ds = Fn1825(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	cw = base.F64_convert_i32_u(ds)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = cw
	bF = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bG
	aj = Fn3788(m, b+976, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_s(aj)
	if aj == 0 {
		goto O
	}
	du = Fn1826(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	if du != 0 {
		goto P
	}
	cx = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cx
O:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = F
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fl
	if 1 < uint64(F+-1) {
		goto R
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto d
	}
S:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bH
	bI = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bH
	bJ = 2
	dy = Fn3788(m, b+944, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bJ
	cA = base.F64_convert_i32_s(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = cA
	y = cA
	bK = bJ
T:
	cB = float64(0)
	if base.F64_gt(y, cB)|base.F64_lt(y, cB) != 1 {
		z = y
		o = bK
		goto e
	}
U:
	dz = *(*int32)(unsafe.Add(a, _consts[60]))
	if dz != 0 {
		cC = float64(73808)
		goto V
	}
	dA = Fn1839(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cC = base.F64_convert_i32_u(dA)
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cC
	bL = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	dC = Fn3788(m, b+912, 26696, 8)
	a = m.M
	z = base.F64_convert_i32_s(dC)
	o = 2
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = o
	if 1 < uint64(o+-1) {
		goto W
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto m
	}
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = G
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fs
	if 1 < uint64(G+-1) {
		goto X
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) != 1 {
		goto g
	}
Y:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bN
	bO = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	bP = 2
	dI = Fn3788(m, b+864, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bP
	cI = base.F64_convert_i32_s(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = cI
	B = cI
	bQ = bP
Z:
	cJ = float64(0)
	if base.F64_gt(B, cJ)|base.F64_lt(B, cJ) != 1 {
		C = B
		p = bQ
		goto h
	}
aa:
	bR = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4680220777209921536
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bS
	dJ = Fn3788(m, b+832, 26696, 8)
	a = m.M
	C = base.F64_convert_i32_s(dJ)
	p = 2
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = p
	if 1 < uint64(p+-1) {
		goto ab
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) != 1 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(ak)
	al = e + ak
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	g8 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bW
	if bW == 0 {
		goto ac
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fH
	Fn1560(m, b+4064, b+720, 95760, b+704, 1123208, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(am)
	an = e + am
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	g9 = *(*float64)(unsafe.Add(a, uint32(an)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bX
	dP = 0
	ao = Fn3676(m, dP, 6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + dQ
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ap))) = g + 157
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(ao)
	if bX == 0 {
		goto ad
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fN
	Fn1560(m, b+4064, b+688, 95824, b+672, 1123280, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aq)
	ar = e + aq
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	ha = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bY
	dS = 0
	as = Fn3676(m, dS, 6)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	at = as + dT
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(at))) = g + 158
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(as)
	if bY == 0 {
		goto ae
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fR
	Fn1560(m, b+4064, b+656, 95888, b+640, 1123856, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(au)
	av = e + au
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	hb = *(*float64)(unsafe.Add(a, uint32(av)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bZ
	dV = 0
	aw = Fn3676(m, dV, 6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = aw + dW
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 159
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aw)
	if bZ == 0 {
		goto af
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fV
	Fn1560(m, b+4064, b+624, 96072, b+608, 1124648, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(ay)
	az = e + ay
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	hc = *(*float64)(unsafe.Add(a, uint32(az)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b0
	dY = 0
	aA = Fn3676(m, dY, 6)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = aA + dZ
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aB))) = g + 160
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aA)
	if b0 == 0 {
		goto ag
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fZ
	Fn1560(m, b+4064, b+592, 96264, b+576, 1125512, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aC)
	aD = e + aC
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	hd = *(*float64)(unsafe.Add(a, uint32(aD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b1
	d1 = 0
	aE = Fn3676(m, d1, 6)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = aE + d2
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aF))) = g + 161
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aE)
	if b1 == 0 {
		goto ah
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f3
	Fn1560(m, b+4064, b+560, 96920, b+544, 1126160, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aG)
	aH = e + aG
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	he = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b2
	d4 = 0
	aI = Fn3676(m, d4, 6)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + d5
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g + 162
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aI)
	if b2 == 0 {
		goto ai
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	Fn1560(m, b+4064, b+528, 97800, b+512, 1127960, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aK)
	aL = e + aK
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	hf = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b3
	d7 = 0
	aM = Fn3676(m, d7, 6)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aM + d8
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aN))) = g + 163
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aM)
	if b3 == 0 {
		goto aj
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gb
	Fn1560(m, b+4064, b+496, 98568, b+480, 1129616, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aO)
	aP = e + aO
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	hg = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b4
	ea = 0
	aQ = Fn3676(m, ea, 6)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = aQ + eb
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aR))) = g + 164
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aQ)
	if b4 == 0 {
		goto ak
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gf
	Fn1560(m, b+4064, b+464, 99272, b+448, 1131560, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aS)
	aT = e + aS
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	hh = *(*float64)(unsafe.Add(a, uint32(aT)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b5
	ed = 0
	aU = Fn3676(m, ed, 6)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = aU + ee
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aV))) = g + 165
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aU)
	if b5 == 0 {
		goto al
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gj
	Fn1560(m, b+4064, b+432, 99624, b+416, 1133000, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aW)
	aX = e + aW
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	hi = *(*float64)(unsafe.Add(a, uint32(aX)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b6
	eg = 0
	aY = Fn3676(m, eg, 6)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = aY + eh
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g + 166
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(aY)
	if b6 == 0 {
		goto am
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gn
	Fn1560(m, b+4064, b+400, 99904, b+384, 1133216, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(a0)
	a1 = e + a0
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	hj = *(*float64)(unsafe.Add(a, uint32(a1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b7
	a2 = 0
	a3 = Fn3676(m, a2, 6)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = a3 + ej
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4))) = g + 167
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(a3)
	if b7 == 0 {
		goto an
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gs
	Fn1560(m, b+4064, b+368, 99928, b+352, 1133288, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(a5)
	a6 = e + a5
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	hk = *(*float64)(unsafe.Add(a, uint32(a6)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b8
	el = 0
	a7 = Fn3676(m, el, 6)
	a = m.M
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + em
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(a8))) = g + 168
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(a7)
	if b8 == 0 {
		goto ao
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gw
	Fn1560(m, b+4064, b+336, 99960, b+320, 1133648, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(a9)
	ba = e + a9
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	hl = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b9
	eo = 0
	bb = Fn3676(m, eo, 6)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + ep
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(bc))) = g + 169
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(bb)
	if b9 == 0 {
		goto ap
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gA
	Fn1560(m, b+4064, b+304, 99976, b+288, 1133792, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bd)
	be = e + bd
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	hm = *(*float64)(unsafe.Add(a, uint32(be)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ca
	if ca == 0 {
		goto aq
	}
	cb = 4681271910326075392
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cc
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	Fn1560(m, b+4064, b+272, 95088, b+256, 1133864, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gE
	es = Fn1862(m)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(es)
	cd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gF
	Fn3808(m, b+4064, b+240, 84088, 1057904)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ce
	gG = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gG
	bf = base.I32_wrap_i64(ce)
	switch bf {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 33:
		goto ax
	case 67:
		goto o
	default:
	}
	if bf == 195 {
		goto o
	}
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4673071752606121984
c:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gM
	bg = Fn3788(m, b+208, 536, 9)
	a = m.M
	if bg == 0 {
		goto ay
	}
	if bg != 0 {
		goto az
	}
	cM = float64(1)
aA:
	t = cM
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = t
	cO = float64(0)
	if base.F64_gt(t, cO)|base.F64_lt(t, cO) != 1 {
		goto aB
	}
	ck = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	Fn1979(m, b+4064, b+128, 1159059753)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	Fn3808(m, b+4064, b+112, 85248, 1134008)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gS
	hn = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hn
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	Fn1510(m, b+4064, b+96, b+80, b+64, b+48)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cp
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gW
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn2465(m, b+4064, b+32, b+16, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
aB:
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eR == 0 {
		goto aC
	}
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gY
aD:
	m.G0 = b + 4080
	return
a:
	return
q:
	cW = Fn3698(m, K, 37)
	a = m.M
	d = cW
	goto r
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4658498825491578880
	goto b
z:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eU
	Fn1897(m, b+1968, b+1376)
	a = m.M
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4680518744861048832
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4673067354559610880
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4647925921678884864
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4680517645349421056
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4641803840935428096
	goto b
A:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bk
	bl = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bk
	Fn1979(m, b+1952, b+1344, 1159059753)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eY
	Fn3808(m, b+1936, b+1328, 84160, 1122848)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if V != 33 {
		goto aE
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e0
	Fn1897(m, b+1808, b+1312)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e2
	c9 = Fn3788(m, b+1296, 26696, 8)
	a = m.M
	s = base.F64_convert_i32_s(c9)
	goto l
B:
	cr = float64(0)
	goto C
aE:
	if V == 6 {
		goto aF
	}
	cs = float64(0)
aG:
	s = cs
	goto l
aF:
	cs = float64(1)
	goto aG
E:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ag)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ai)
	goto H
P:
	cx = float64(1)
	goto Q
d:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	q = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = x
	if uint64(q+-1) < 2 {
		y = x
		bK = q
		goto T
	}
	if q != 0 {
		goto aH
	}
	z = x
	o = 0
	goto e
R:
	if F == 0 {
		goto d
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fn
	dw = Fn3682(m, b+960)
	a = m.M
	if dw != 0 {
		goto S
	}
	goto d
aH:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fp
	dx = Fn3682(m, b+928)
	a = m.M
	if dx == 0 {
		z = x
		o = q
		goto e
	}
	goto U
m:
	dE = Fn1840(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if dE != 0 {
		goto aI
	}
	cF = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cF
	goto f
W:
	if o == 0 {
		goto f
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fr
	dD = Fn3682(m, b+896)
	a = m.M
	if dD == 0 {
		goto f
	}
	goto m
aI:
	cF = float64(1)
	goto aJ
g:
	A = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	r = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = A
	if uint64(r+-1) < 2 {
		B = A
		bQ = r
		goto Z
	}
	if r != 0 {
		goto aK
	}
	C = A
	p = 0
	goto h
X:
	if G == 0 {
		goto g
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fu
	dG = Fn3682(m, b+880)
	a = m.M
	if dG != 0 {
		goto Y
	}
	goto g
aK:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fw
	dH = Fn3682(m, b+848)
	a = m.M
	if dH == 0 {
		C = A
		p = r
		goto h
	}
	goto aa
i:
	fz = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fA
	Fn3808(m, b+4064, b+800, 84800, 1123064)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	Fn3808(m, b+4064, b+784, 84816, 1123136)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = g7
	bT = 4681307094698164224
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fD
	Fn2465(m, b+4064, b+768, b+752, b+736)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto n
ab:
	if p == 0 {
		goto i
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fy
	dK = Fn3682(m, b+816)
	a = m.M
	if dK != 0 {
		goto n
	}
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4658498825491578880
	goto c
aq:
	Fn3696(m, 42, 84208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3696(m, 42, 84208)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn3696(m, 42, 84208)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn3696(m, 42, 84208)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3696(m, 42, 84208)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3696(m, 42, 84208)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3696(m, 42, 84208)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3696(m, 42, 84208)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn3696(m, 42, 84208)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn3696(m, 42, 84208)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3696(m, 42, 84208)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn3696(m, 42, 84208)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn3696(m, 42, 84208)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn3696(m, 42, 84208)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn3696(m, 42, 84208)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gI
	Fn1897(m, b+4064, b+224)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gK
	goto c
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4680518744861048832
	goto c
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4673067354559610880
	goto c
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4647925921678884864
	goto c
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4680517645349421056
	goto c
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4641803840935428096
	goto c
ay:
	cf = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	Fn1979(m, b+4064, b+192, 1159059753)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	Fn3808(m, b+4064, b+176, 85248, 1133936)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cj
	gN = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gN
	bh = base.I32_wrap_i64(cj)
	if bh != 33 {
		goto aL
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gP
	Fn1897(m, b+1488, b+160)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gR
	eM = Fn3788(m, b+144, 26696, 8)
	a = m.M
	t = base.F64_convert_i32_s(eM)
	goto p
az:
	cM = float64(0)
	goto aA
aL:
	if bh == 6 {
		goto aM
	}
	cN = float64(0)
aN:
	t = cN
	goto p
aM:
	cN = float64(1)
	goto aN
aC:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto aD
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, U, aG, aH, cG, cH, cI, p, cJ, cK, cL, cM, d, cN, V, cO int64
	var aI, W, cP, cQ, cR, cS, cT, cU, cV, cW, aJ, cX, cY, aK, aL, cZ int64
	var c0, aM, aN, c1, c2, aO, c3, c4, aP, aQ, c5, c6, aR, aS, c7, c8 int64
	var c9, da, aT, aU, db, dc, aV, dd, de, aW, df, dg, dh, di, dj, X int64
	var aX, dk, dl, dm, dn, do, dp, Y, dq, B, dr, ds, dt, du, aY, dv int64
	var dw, aZ, dx, dy, dz, a0, a1, a2, a3, a4, a5, a6, C, a7, a8, a9 int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, Z, ba, bb, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ int64
	var dR, b, dS, bc, dT, bd, aa, be, l, D, ab, bf, bg, bh, bi, ac int32
	var ad, q, bj, bk, bl, bm, bn, E, r, ae, bo, bp, bq, af, ag, br int32
	var bs, bt, bu, bv, ah, bw, F, bx, dU, by, ai, G, dV, bz, aj, bA int32
	var bB, s, bC, bD, k, c, H, ak, dW, bE, al, dX, dY, dZ, d0, d1 int32
	var d2, d3, bF, e, t, d4, am, u, bG, bH, bI, bJ, I, bK, d5, d6 int32
	var bL, bM, v, an, d7, bN, d8, bO, bP, d9, bQ, J, ea, ao, ap, K int32
	var bR, bS, eb, L, aq, N, ec, bT, w, bU, bV, ed, bW, bX, ee, bY int32
	var ar, ef, eg, bZ, as, b0, b1, x, b2, eh, ei, at, au, av, ej, b3 int32
	var ek, n, el, b4, em, en, eo, O, aw, ep, eq, b5, b6, b7, b8, b9 int32
	var P, er, ax, ay, es, ca, cb, et, Q, cc, eu, cd, ce, ev, cf, cg int32
	var az, aA, ew, y, ch, ci, cj, ck, cl, ex, ey, cm, cn, ez, co, cp int32
	var cq, eA, cr, eB, eC, eD, cs, eE, eF, aB, ct, aC, eG, eH, eI, eJ int32
	var z, R, eK, cu, cv, eL, cw, eM, aD, cx, cy, cz, eN, eO, cA, i int32
	var f, eP, eQ, cB, eR, eS, eT int32
	var aE, eU, S, eV, eW, cC, cD, cE, eX, aF, j, eY, A, o, eZ, e0 float64
	var cF, e1, T, e2, e3, e4, e5, e6, e7, g, e8, e9 float64
	h = 0
	dR = m.G0
	b = dR - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(U) != 7 {
		S = aE
		p = U
		goto l
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		S = aE
		p = U
		goto l
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aG
	aH = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aH
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	Fn1766(m, b+832, b+656, b+640)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	S = eU
	p = cI
l:
	bc = base.I32_wrap_i64(p)
	if bc != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = S
m:
	d = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cN
	bd = base.I32_wrap_i64(d)
	if bd == 5 {
		k = 0
		goto n
	}
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = base.I32_trunc_sat_f64_u(eV)
	be = 2147483647
	if uint32(aa) < uint32(be) {
		goto B
	}
	l = be
C:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(D+aa)))
	if bd != 67 {
		goto D
	}
	bf = 1
	bg = ab << (uint(bf) % 32)
	if bf <= bg {
		goto E
	}
	s = 374761393
g:
	bC = (int32(uint32(s)>>15) ^ s) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	k = int32(uint32(bD)>>16) ^ bD
n:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cO
	if V == 0 {
		goto e
	}
	aI = d & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cC = eW
	W = V
F:
	H = base.I32_trunc_sat_f64_u(cC)
	if W != 7 {
		goto G
	}
	if H == 0 {
		goto e
	}
G:
	ak = base.I32_wrap_i64(W)
	switch ak + -33 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c6
	Fn1768(m, b+848, b+432)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bF = base.I32_trunc_sat_f64_u(aF)
	if bF == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = c + bF
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if t != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aF
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	am = d4 * 20
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = am + u
	if aI != 5 {
		goto L
	}
	if am < 1 {
		goto b
	}
	bH = base.I32_trunc_sat_f64_u(j)
	bI = 2147483647
	if uint32(bH) < uint32(bI) {
		goto M
	}
	bJ = bI
N:
	I = u
O:
	bK = c + I
	d5 = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if d5 != bJ {
		goto P
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bK+18))))
	if d6&255 == 5 {
		n = I
		goto d
	}
P:
	bL = I + 20
	if bL < bG {
		I = bL
		goto O
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	cr = base.I32_wrap_i64(X)
	if cr == 7 {
		goto o
	}
	if cr != 33 {
		goto Q
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	Fn1770(m, b+832, b+256)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cF = eZ
	Y = dm
R:
	if base.I32_wrap_i64(Y) != 0 {
		T = cF
		B = Y
		goto S
	}
T:
	Fn1881(m, b+848, ak)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	T = e1
	B = dq
S:
	if base.I32_trunc_sat_f64_u(T) == H {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	if B != 0 {
		cC = T
		W = B
		goto F
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aB&-129 == 67 {
		goto p
	}
	if aB < 6 {
		goto p
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = 0
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e2) == ct) == ct {
		goto U
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 864
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = S
	if bc&-129 == 67 {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = cK
		goto m
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cM
	Fn1507(m, b+832, b+624)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto m
B:
	l = aa
	goto C
D:
	ah = l + ab
	if ab < 4 {
		ai = 374761393
		G = l
		goto V
	}
	bw = 374761393
	F = l
W:
	bx = F + 4
	dU = *(*int32)(unsafe.Add(a, uint32(D+4+F)))
	by = base.I32_rotl(dU*-1028477379+bw, int32(17)) * 668265263
	if F+8 <= ah {
		bw = by
		F = bx
		goto W
	}
	ai = by
	G = bx
V:
	if ah == G {
		aj = ai
		goto X
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D+G)+4))
	bz = -1
	aj = base.I32_rotl(dV&int32(int64(bz<<(uint((ah-G)<<3)%32))^int64(bz))*-1028477379+ai, int32(17)) * 668265263
X:
	bA = (int32(uint32(aj)>>15) ^ aj) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	k = int32(uint32(bB)>>16) ^ bB
	goto n
E:
	bh = bg + l
	bi = 0
	ac = bi
	ad = 374761393
	q = l + 2
	bj = bi
Y:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(D+q+2))))
	bl = int32(int64(bk&255<<(uint(ac)%32)) | int64(bj))
	bm = ac + 8
	if bm != 32 {
		E = bm
		r = ad
		ae = bl
		goto Z
	}
	bn = 0
	E = bn
	r = base.I32_rotl(bl*-1028477379+ad, int32(17)) * 668265263
	ae = bn
Z:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		af = E
		ag = ae
		goto aa
	}
	bp = int32(int64(bo<<(uint(E)%32)) | int64(ae))
	bq = E + 8
	if bq == 32 {
		goto ab
	}
	af = bq
	ag = bp
aa:
	if bh <= q {
		goto ac
	}
	bt = af
	bu = r
	bv = ag
ad:
	ac = bt
	ad = bu
	q = q + 2
	bj = bv
	goto Y
ac:
	if af == 0 {
		s = r
		goto g
	}
	s = base.I32_rotl(ag*-1028477379+r, int32(17)) * 668265263
	goto g
ab:
	br = base.I32_rotl(bp*-1028477379+r, int32(17)) * 668265263
	bs = 0
	if q < bh {
		bt = bs
		bu = br
		bv = bs
		goto ad
	}
	s = br
	goto g
h:
	Fn3696(m, 42, 51104)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c+H)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cY
	al = Fn1677(m, b+608)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if al == -1 {
		goto ae
	}
	if bE <= al {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(H)
	cE = base.F64_convert_i32_s(al)
	if ak != 195 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cE
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c0
	Fn1680(m, b+736, b+560, b+544)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
i:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if d2 != 0 {
		goto ag
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto J
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
H:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	Fn1771(m, l0, b+496, b+480, b+464, b+448)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
f:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	goto i
ae:
	if base.I32_wrap_i64(aJ) != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cD
	d0 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cD))))
	if d0 != 6 {
		goto f
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c4
	aP = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	d1 = Fn3789(m, b+528, b+512)
	a = m.M
	if d1 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bE)
	goto i
af:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cE
	aM = 67
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	Fn1680(m, b+736, b+592, b+576)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aF
	ci = ch & 65535
	if ci != 0 {
		goto ah
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = y * 20
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+cj+ck+16))))
	if cl&1 == 0 {
		cn = cl
		goto r
	}
	co = ck + 8
	cp = cj
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(c+co+cp)+4))
	if cq != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
j:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	y = aA + -1
	ch = ew
	goto q
s:
	if az == 0 {
		goto b
	}
	aA = az
	goto j
t:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ak
	}
	cf = 2147483647
al:
	if base.F64_ne(o, o) != 0 {
		goto am
	}
	cg = cf
an:
	az = cg
	goto s
K:
	if aI != 5 {
		goto ao
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if b4 == 0 {
		goto b
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[61]))
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+t*24)+8))
	O = c + 17 + eo
	aw = em
ap:
	ep = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if ep != base.I32_trunc_sat_f64_u(j) {
		goto aq
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if eq&255 == 5 {
		y = aw
		ch = t
		goto q
	}
aq:
	b5 = aw + 1
	if b4 != b5 {
		O = O + 12
		aw = b5
		goto ap
	}
	goto b
d:
	if n == 0 {
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-el), float64(20)), float64(1))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto t
	}
	az = base.I32_trunc_sat_f64_s(o)
	goto s
L:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bM&8 != 0 {
		goto ar
	}
	if am < 1 {
		goto b
	}
	v = u
as:
	an = c + v
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if d7 != k {
		goto at
	}
	bN = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bN == base.I32_trunc_sat_f64_u(j) {
		n = v
		goto d
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(an+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(bN)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c8
	d8 = Fn3789(m, b+336, b+320)
	a = m.M
	if d8 != 0 {
		n = v
		goto d
	}
at:
	bO = v + 20
	if bO < bG {
		v = bO
		goto as
	}
	goto b
M:
	bJ = bH
	goto N
ar:
	if bM&32 == 0 {
		goto au
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	bP = b + 848
	d9 = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	eY = *(*float64)(unsafe.Add(a, uint32(b+384)))
	J = bQ + base.I32_trunc_sat_f64_u(eY)
	ea = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ao = bQ + ea
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	K = ap & 31
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	bS = int32(1) << (uint(ap) % 32)
	if bS < 16 {
		L = d9
		goto u
	}
	if 15 < uint32(K) {
		goto av
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aw:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	L = base.I32_trunc_sat_f64_s(A)
u:
	aq = int32(int64(ao) + int64(int32(20)<<(uint(ap)%32)))
	if L == 0 {
		goto ax
	}
	base.MemoryFill(m, aq, int32(0), L)
ax:
	if bR < 1 {
		goto ay
	}
	N = 0
az:
	ec = *(*int32)(unsafe.Add(a, uint32(ao+N*20)))
	bT = ec
aA:
	w = bT & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bS < 32769 {
		goto aB
	}
	bU = 2
	bV = aq + int32(uint32(w)>>(uint(bU)%32))*20 + w<<(uint(bU)%32)&12
	ed = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ed != 0 {
		goto w
	}
	bW = N + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	ar = bW
aC:
	if ar != bR {
		N = ar
		goto az
	}
ay:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(bP))) = aT
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = aT
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	eg = ef & 223
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(eg)
au:
	bZ = c + u
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+19)))
	b0 = int32(int64(bZ) + int64(int32(20)<<(uint(as)%32)))
	b1 = k
aD:
	x = b1 & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if int32(1)<<(uint(as)%32) < 32769 {
		goto aE
	}
	b2 = 2
	eh = *(*int32)(unsafe.Add(a, uint32(b0+int32(uint32(x)>>(uint(b2)%32))*20+x<<(uint(b2)%32)&12)))
	at = eh
aF:
	if at == 0 {
		goto b
	}
	au = u + -20 + at*20
	av = c + au
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if ej != k {
		goto aG
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if b3 == base.I32_trunc_sat_f64_u(j) {
		n = au
		goto d
	}
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dc
	ek = Fn3789(m, b+368, b+352)
	a = m.M
	if ek != 0 {
		n = au
		goto d
	}
aG:
	b1 = x + 1
	goto aD
v:
	eb = Fn3685(m, A)
	a = m.M
	L = eb
	goto u
av:
	A = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aw
aH:
	bY = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	ar = bY
	goto aC
w:
	bT = w + 1
	goto aA
aB:
	bX = aq + w>>3*20 + w<<1&14
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if ee == 0 {
		goto aH
	}
	goto w
aE:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(b0+x>>3*20+x<<1&14))))
	at = ei
	goto aF
ao:
	if t == 1 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[61]))
	b7 = t * 24
	b8 = b6 + b7
	b9 = c + b8
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b9)+6)))
	if 11 < uint32(P) {
		goto aI
	}
	if P == 0 {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	ax = c + er + 8
	ay = 0
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if es == k {
		goto aK
	}
	ca = ay + 1
	if P != ca {
		ax = ax + 12
		ay = ca
		goto aJ
	}
	goto b
x:
	eu = *(*int32)(unsafe.Add(a, uint32(c+cc+b7)+8))
	cd = c + eu + Q*12
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == base.I32_trunc_sat_f64_u(j) {
		aA = Q
		goto j
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(cd+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(ce)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aV
	dd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = de
	ev = Fn3789(m, b+416, b+400)
	a = m.M
	if ev == 0 {
		goto b
	}
	aA = Q
	goto j
aK:
	Q = ay + 1
	cc = b6
	goto x
aI:
	cb = Fn2051(m, b8, P, k)
	a = m.M
	if cb == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = cb
	cc = et
	goto x
ak:
	cf = -2147483648
	goto al
am:
	cg = 0
	goto an
aL:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = y<<3 + y&-8 + 8
	cp = ez
	goto ai
r:
	if cn&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ah:
	ex = *(*int32)(unsafe.Add(a, _consts[61]))
	ey = *(*int32)(unsafe.Add(a, uint32(c+ex+ci*24)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c+ey+y*12+16))))
	if cm&1 != 0 {
		goto aL
	}
	cn = cm
	goto r
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(cq)
	aW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	df = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	Fn2465(m, b+848, b+304, b+288, b+272)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
o:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cs = c + base.I32_trunc_sat_f64_u(e0)
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(cs)+5)))
	eE = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	cF = base.F64_convert_i32_s(eE)
	Y = dp
	goto R
Q:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	Fn1768(m, b+848, b+240)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if eD != 7 {
		goto T
	}
	goto o
U:
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aC&-129 == 67 {
		goto h
	}
	if aC < 6 {
		goto h
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e3) == 0) != 0 {
		goto h
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = du
	Fn1780(m, b+768, b+224, b+208)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if eH != 0 {
		goto aM
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(e4) == 0 {
		goto aN
	}
aM:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	dv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	aZ = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn1778(m, b+784, b+192, b+176, 1217607948)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if eJ != 2 {
		goto aO
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(e5) == 1 {
		goto aP
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aN:
	e8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cA = 4
	Fn1512(m, b+752, cA)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = i + base.I32_trunc_sat_f64_u(e9)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dI)
	eP = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(eP)
	eQ = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(eQ)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = e8
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = Z
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	if cB != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))) = 4506210967486468
	ba = 4697256953968066560
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	Fn2021(m, b+848, b+64, 1049064, b+48)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
aR:
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dQ
	Fn1529(m, l0, b+32, b+16, b)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto c
aP:
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dy
	e6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn1512(m, b+752, 2)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	R = z + base.I32_trunc_sat_f64_u(e7)
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(dz)
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = e6
	eK = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(eK)
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	if cu != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70]))) = 2
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = 4506073528532992
	a0 = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	cv = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(cv)))
	a2 = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto k
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aT
	}
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto aU
	}
	a5 = a4
aV:
	C = a5
y:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[71]))) = 1
	if C == 0 {
		goto aW
	}
	a7 = C
aX:
	*(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = 1
	a8 = 4697256816529113088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a8
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	dA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn2021(m, b+848, b+144, 1048992, b+128)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aY:
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	Fn1529(m, l0, b+112, b+96, b+80)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto c
aS:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(cu)
	goto aY
k:
	C = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
aT:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	cy = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	C = base.I64_extend_i32_u(cy) | -2212217395085312
	goto y
aU:
	a5 = 9221120237041090560
	goto aV
z:
	eL = 0
	cw = Fn3676(m, eL, 4)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = cw + eM
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(g, float64(0))
	if uint64(a6) < 4294967296 {
		goto a1
	}
	cx = 2
a2:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cx
	cy = cw
	goto a0
a1:
	cx = 1
	goto a2
aW:
	a7 = -2243003720663040
	goto aX
aQ:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cB)
	goto aR
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ay, E, bi, bj, eK, eL, F, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, bk, eX, eY, S, eZ, e0, e1, bl, bm, p, bn, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bo, bp, fe, ff, bq, fg int64
	var fh, az, fi, br, bs, bt, fj, fk, bu, bv, fl, fm, bw, fn, fo, bx int64
	var by, bz, fp, fq, fr, fs, ft, fu, fv, fw, bA, bB, bC, fx, fy, fz int64
	var bD, bE, bF, bG, fA, fB, bH, bI, bJ, fC, fD, fE, bK, bL, bM, bN int64
	var fF, fG, fH, fI, n, fJ, bO, fK, fL, fM, fN, bP, bQ, fO, fP, bR int64
	var fQ, fR, fS, bS, bT, q, bU, fT, fU, bV, fV, fW, fX, bW, bX, fY int64
	var fZ, f0, f1, bY, bZ, b0, b1, f2, f3, b2, b3, b4, b5, f4, f5, b6 int64
	var b7, b8, b9, f6, f7, f8, f9, ca, ga, gb, aA, gc, gd, ge, gf, gg int64
	var aB, gh, gi, gj, G, cb, gk, gl, T, cc, cd, gm, gn, gp, ce, cf int64
	var cg, gq, gr, gs, ch, ci, cj, gt, gu, gv, ck, cl, cm, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, cn, co, gF, gG, gH, gI, cp, cq, cr, cs int64
	var gJ, gK, ct, cu, cv, cw, gL, gM, cx, cy, cz, cA, gN, gO, gP, gQ int64
	var gR, b, r, gS, cB, gT, e, gU, gV, gW, gX, aC, U, gY, V, W int32
	var cC, cD, cE, H, aD, cF, cG, aE, aF, cH, cI, cJ, cK, cL, cM, aG int32
	var X, gZ, g0, g1, Y, aH, cN, cO, cP, cQ, cR, v, k, cS, aI, g2 int32
	var g3, g4, g5, g6, Z, g7, g8, g9, ha, hb, hc, aJ, cT, aK, hd, he int32
	var hf, hg, hh, f, hi, hj, cU, cV, aL, cW, w, aa, aM, cX, cY, cZ int32
	var c0, aN, c1, I, aO, c2, c3, c4, c5, ab, aP, J, c6, c7, c8, aQ int32
	var aR, c9, da, db, dc, dd, de, df, dg, aS, ac, hk, hl, hm, ad, aT int32
	var dh, di, dj, hn, ho, hp, hq, hr, aU, ae, dk, dl, hs, dm, af, aV int32
	var ht, dn, aW, do, dp, K, dq, dr, s, ds, g, x, ag, hu, aX, L int32
	var dt, du, dv, dw, ah, dx, hv, hw, dy, dz, N, aY, hx, dA, hy, dB int32
	var dC, hz, dD, ai, hA, aZ, a0, aj, dE, dF, hB, ak, a1, al, hC, dG int32
	var O, dH, dI, hD, dJ, dK, hE, dL, a2, hF, hG, dM, a3, dN, dO, P int32
	var dP, hH, hI, a4, a5, a6, hJ, dQ, hK, y, hL, dR, dS, dT, hM, hN int32
	var hO, am, a7, hP, hQ, dU, dV, dW, dX, dY, dZ, an, hR, a8, a9, hS int32
	var d0, d1, hT, ao, d2, hU, d3, d4, hV, d5, d, d6, d7, ba, ap, z int32
	var hW, hX, hY, d8, d9, ea, bb, aq, hZ, h0, h1, ar, bc, eb, ec, ed int32
	var ee, A, h2, h3, h4, ef, h5, h6, h7, h8, h9, ia, h, ib, eg, bd int32
	var eh, ic, ei, i, as, ej, ek, el, be, at, id, ie, ig, au, bf, em int32
	var en, eo, ep, ih, ii, eq, er, ij, es, ik, il, et, eu, im, ev, ew int32
	var in, ex, ey, ez, io, ip, iq, eA, ir, is, it, iu, iv, iw int32
	var ix, av, iy, aw, l, iz, t, ax, B, j, C, eB, eC, eD, eE, eF float64
	var iA, Q, iB, eG, eH, o, iC, R, D, u, bg, iD, eI, iE, eJ, iF float64
	var iG, bh float64
	_, _ = hb, ia
	c = 0
	gR = m.G0
	b = gR - 2032
	m.G0 = b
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
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == c {
		goto p
	}
	ix = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(ix)
	if ay != 7 {
		goto M
	}
	if r == 0 {
		goto p
	}
M:
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(E) != 7 {
		aw = av
		F = E
		goto q
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		aw = av
		F = E
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = E
	bi = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bj
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eK
	Fn1766(m, b+1984, b+1408, b+1392)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aw = iy
	F = eL
q:
	cB = base.I32_wrap_i64(F)
	if cB != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aw
r:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eR
	e = base.I32_wrap_i64(ay)
	if e != 33 {
		goto O
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	Fn1565(m, l0, b+16, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
c:
	m.G0 = b + 2032
	return
l:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cn
	co = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = co
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gI
	Fn1781(m, b+2016, b+208, b+192, b+176, 344506837)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	cp = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	Fn1781(m, b+2016, b+160, b+144, b+128, 1217607948)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	ct = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cu
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gM
	Fn1781(m, b+2016, b+112, b+96, b+80, -2091850227)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cx = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cy
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cz
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	Fn1781(m, b+2016, b+64, b+48, b+32, 378559351)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto c
s:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gE
	Fn1680(m, b+1904, b+304, b+288)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto l
t:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ba = base.I32_trunc_sat_f64_s(u)
P:
	if ba != 0 {
		goto Q
	}
	if f == -1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ap + base.I32_trunc_sat_f64_u(Q)
	hW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(hW) <= uint32(f) {
		goto v
	}
	hX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(hX) <= uint32(f) {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = *(*int64)(unsafe.Add(a, uint32(ap+hY+f<<3)))
	if fS != 0 {
		goto S
	}
v:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
m:
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ds = base.I32_trunc_sat_f64_u(eH)
	if ds == 0 {
		d = cU
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = g + ds
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if ag != 0 {
		goto T
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = eH
	hu = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = hu * 20
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = aX + L
	if base.I32_wrap_i64(n) != 5 {
		goto U
	}
	if aX < 1 {
		goto g
	}
	du = base.I32_trunc_sat_f64_u(o)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto V
	}
	dw = dv
W:
	ah = L
X:
	dx = g + ah
	hv = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if hv != dw {
		goto Y
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dx+18))))
	if hw&255 == 5 {
		y = ah
		goto d
	}
Y:
	dy = ah + 20
	if dy < dt {
		ah = dy
		goto X
	}
g:
	d = 0
b:
	u = base.F64_convert_i32_s(d)
	goto t
h:
	dq = (int32(uint32(K)>>15) ^ K) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	s = int32(uint32(dr)>>16) ^ dr
	goto m
Z:
	aU = w + aM
	if aM < 4 {
		af = w
		aV = 374761393
		goto aa
	}
	ae = w
	dk = 374761393
ab:
	dl = ae + 4
	hs = *(*int32)(unsafe.Add(a, uint32(aa+4+ae)))
	dm = base.I32_rotl(hs*-1028477379+dk, int32(17)) * 668265263
	if ae+8 <= aU {
		ae = dl
		dk = dm
		goto ab
	}
	af = dl
	aV = dm
aa:
	if aU == af {
		aW = aV
		goto ac
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aa+af)+4))
	dn = -1
	aW = base.I32_rotl(ht&int32(int64(dn<<(uint((aU-af)<<3)%32))^int64(dn))*-1028477379+aV, int32(17)) * 668265263
ac:
	do = (int32(uint32(aW)>>15) ^ aW) * -2048144777
	dp = (int32(uint32(do)>>13) ^ do) * -1028477379
	s = int32(uint32(dp)>>16) ^ dp
	goto m
p:
	Fn3696(m, 42, 4224)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aw
	if cB&-129 == 67 {
		eM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eN
		goto r
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eP
	Fn1507(m, b+2000, b+1376)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto r
O:
	if 11 < uint32(e+-80) {
		goto ad
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eW&4294967167 == 67 {
		goto ae
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bk
af:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = S
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eZ
	if base.I32_wrap_i64(S) != 1 {
		goto ag
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = S
	if S == 1 {
		t = l
		goto ah
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e1
	Fn1524(m, b+2016, b+320)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	t = iz
ah:
	if base.F64_gt(t, float64(0)) == 0 {
		goto w
	}
	if base.F64_le(t, float64(2.147483647e+09)) == 0 {
		goto w
	}
	if base.F64_eq(t, base.F64_trunc(t)) != 0 {
		goto ai
	}
w:
	if base.F64_ne(base.F64_sub(t, base.F64_trunc(t)), float64(0)) != 0 {
		goto x
	}
ai:
	ax = float64(0)
	gX = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aC + r
	gY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aC+(gY-V)+-4)))
	if W < gX {
		j = ax
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < cC {
		aF = cC
		goto y
	}
	if 83 <= uint32(e) {
		goto aj
	}
	H = 1
n:
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < aD {
		goto ak
	}
	if W < V {
		j = ax
		goto i
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(H)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aE = base.I32_trunc_sat_f64_s(B)
al:
	if aE < 0 {
		j = ax
		goto i
	}
	aF = aE
y:
	j = base.F64_convert_i32_u(aF)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
am:
	if base.F64_ge(l, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(l, base.F64_convert_i32_s(cJ)) != 0 {
		goto an
	}
x:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto c
B:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	df = 7
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[6]))))
	aS = de * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	if uint32(hk) <= uint32(ac) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7]))) = ac + dg
	hl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(ac)>>4)))) = uint8(df)
	ad = ac
ap:
	aT = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = 281474976841728
	dh = ad + 16
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto aq
	}
	dj = di
ar:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ad)
	bA = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bA
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fz
	Fn1781(m, b+2016, b+1168, b+1152, b+1136, 344506837)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	bD = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bG
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fB
	Fn1781(m, b+2016, b+1120, b+1104, b+1088, 1217607948)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if bz != 1 {
		goto as
	}
	eG = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eG
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bH
	bI = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fE
	Fn1781(m, b+2016, b+1072, b+1056, b+1040, -2091850227)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bK = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bM
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bN
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
	Fn1781(m, b+2016, b+1024, b+1008, b+992, 378559351)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto c
e:
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	Fn1768(m, b+2016, b+976)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fs
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hj != 7 {
		u = float64(0)
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fw
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cV == 5 {
		s = cU
		goto m
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aL = base.I32_trunc_sat_f64_u(iB)
	cW = 2147483647
	if uint32(aL) < uint32(cW) {
		goto au
	}
	w = cW
av:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(aa+aL)))
	if cV != 67 {
		goto Z
	}
	cX = 1
	cY = aM << (uint(cX) % 32)
	if cX <= cY {
		goto aw
	}
	K = 374761393
	goto h
C:
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	if e != 67 {
		goto ax
	}
D:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ+r)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	aK = Fn1677(m, b+1280)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if aK == -1 {
		goto ay
	}
	if aK < cT {
		goto az
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = br
j:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if bz != 0 {
		goto B
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(iA) != 0 {
		goto B
	}
ax:
	Q = eD
	f = -1
	goto e
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	eC = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eC
	eD = eC
	goto C
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	C = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = C
	if e != 72 {
		eD = C
		goto C
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fd
	Z = Fn1677(m, b+1360)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if base.I32_wrap_i64(bo) != 195 {
		Q = C
		f = Z
		goto e
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eB
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(eB))))
	if g9 != 6 {
		Q = C
		f = Z
		goto e
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bp
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ff
	bq = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bp
	ha = Fn3789(m, b+1344, b+1328)
	a = m.M
	if ha == 0 {
		Q = C
		f = Z
		goto e
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fh
	hb = Fn1978(m, b+1312)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Q = C
	f = Z
	goto e
ae:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eY
	Fn1993(m, b+2016, b+1296)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto af
an:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	cL = 7
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[6]))))
	aG = cK * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	if uint32(gZ) <= uint32(X) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7]))) = X + cM
	g0 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(g0+int32(uint32(X)>>4)))) = uint8(cL)
	Y = X
aB:
	aH = aC + Y
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 281474976841728
	cN = Y + 16
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto aC
	}
	cP = cO
aD:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(Y)
	cQ = e & 255
	switch cQ + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	if cQ == 195 {
		goto s
	}
aE:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
	Fn1760(m, b+1904, b+240, b+224)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto l
aj:
	if !(85 <= uint32(e)) {
		H = 2
		goto n
	}
	if !(87 <= uint32(e)) {
		H = 4
		goto n
	}
	if e == 90 {
		goto aG
	}
	cD = 8
aH:
	if e == 89 {
		goto aI
	}
	cE = cD
aJ:
	H = cE
	goto n
aG:
	cD = 4
	goto aH
aI:
	cE = 2
	goto aJ
z:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aK
	}
	cF = 2147483647
aL:
	if base.F64_ne(B, B) != 0 {
		goto aM
	}
	cG = cF
aN:
	aE = cG
	goto al
ak:
	if aD*H+V <= W {
		aF = aD
		goto y
	}
	j = ax
	goto i
aK:
	cF = -2147483648
	goto aL
aM:
	cG = 0
	goto aN
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aO
	}
	cH = 2147483647
aP:
	if base.F64_ne(j, j) != 0 {
		goto aQ
	}
	cI = cH
aR:
	cJ = cI
	goto am
aO:
	cH = -2147483648
	goto aP
aQ:
	cI = 0
	goto aR
aA:
	g1 = Fn3698(m, cM, cL)
	a = m.M
	Y = g1
	goto aB
aC:
	cP = cN
	goto aD
aF:
	if base.F64_gt(l, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto E
	}
	v = base.I32_trunc_sat_f64_u(l)
aS:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(l, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	k = b + 1888
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = cS + r
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(g2) <= uint32(v) {
		goto aT
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(v) < uint32(g3) {
		goto aU
	}
aT:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
f:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	goto l
E:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aV
	}
	cR = 0
aW:
	v = cR
	goto aS
aV:
	cR = -1
	goto aW
F:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn1760(m, b+1888, b+272, b+256)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto f
aU:
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	p = *(*int64)(unsafe.Add(a, uint32(cS+g4+v<<3)))
	if p == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bn
		*(*int64)(unsafe.Add(a, uint32(k))) = bn
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn3677(m, k, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
ay:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eE
	hg = *(*int32)(unsafe.Add(a, uint32(aJ+base.I32_trunc_sat_f64_u(eE))))
	if hg != 6 {
		goto o
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bw
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fo
	bx = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bw
	hh = Fn3789(m, b+1200, b+1184)
	a = m.M
	if hh == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_s(cT)
	goto j
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(r)
	eF = base.F64_convert_i32_s(aK)
	if e != 195 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bt
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bt
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fk
	Fn1680(m, b+1856, b+1232, b+1216)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto j
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bv
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bv
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fm
	Fn1680(m, b+1856, b+1264, b+1248)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto j
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = by
	goto j
au:
	w = aL
	goto av
aw:
	cZ = cY + w
	c0 = 0
	aN = c0
	c1 = c0
	I = w + 2
	aO = 374761393
aY:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+I+2))))
	c3 = int32(int64(c2&255<<(uint(aN)%32)) | int64(c1))
	c4 = aN + 8
	if c4 != 32 {
		ab = c4
		aP = c3
		J = aO
		goto aZ
	}
	c5 = 0
	ab = c5
	aP = c5
	J = base.I32_rotl(c3*-1028477379+aO, int32(17)) * 668265263
aZ:
	c6 = int32(uint32(c2) >> 8)
	if c6 == 0 {
		aQ = ab
		aR = aP
		goto a0
	}
	c7 = int32(int64(c6<<(uint(ab)%32)) | int64(aP))
	c8 = ab + 8
	if c8 == 32 {
		goto a1
	}
	aQ = c8
	aR = c7
a0:
	if cZ <= I {
		goto a2
	}
	db = aQ
	dc = aR
	dd = J
a3:
	aN = db
	c1 = dc
	I = I + 2
	aO = dd
	goto aY
a2:
	if aQ == 0 {
		K = J
		goto h
	}
	K = base.I32_rotl(aR*-1028477379+J, int32(17)) * 668265263
	goto h
a1:
	c9 = base.I32_rotl(c7*-1028477379+J, int32(17)) * 668265263
	da = 0
	if I < cZ {
		db = da
		dc = da
		dd = c9
		goto a3
	}
	K = c9
	goto h
ao:
	hm = Fn3698(m, dg, df)
	a = m.M
	ad = hm
	goto ap
aq:
	dj = dh
	goto ar
as:
	eG = float64(1)
	goto at
T:
	if base.I32_wrap_i64(n) != 5 {
		goto a4
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dT != 0 {
		goto a5
	}
	d = 0
	goto b
d:
	if y != 0 {
		goto a6
	}
	d = 0
	goto b
U:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dz&8 != 0 {
		goto a7
	}
	if aX < 1 {
		goto g
	}
	N = L
a8:
	aY = g + N
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hx != s {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if dA == base.I32_trunc_sat_f64_u(o) {
		y = N
		goto d
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	hy = Fn3789(m, b+880, b+864)
	a = m.M
	if hy != 0 {
		y = N
		goto d
	}
a9:
	dB = N + 20
	if dB < dt {
		N = dB
		goto a8
	}
	goto g
V:
	dw = du
	goto W
a7:
	if dz&32 == 0 {
		goto ba
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fN
	dC = b + 2016
	hz = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	iC = *(*float64)(unsafe.Add(a, uint32(b+928)))
	ai = dD + base.I32_trunc_sat_f64_u(iC)
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aZ = dD + hA
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+19)))
	aj = a0 & 31
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = int32(1) << (uint(a0) % 32)
	if dF < 16 {
		ak = hz
		goto G
	}
	if 15 < uint32(aj) {
		goto bb
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(aj) % 32))
bc:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ak = base.I32_trunc_sat_f64_s(R)
G:
	a1 = int32(int64(aZ) + int64(int32(20)<<(uint(a0)%32)))
	if ak == 0 {
		goto bd
	}
	base.MemoryFill(m, a1, int32(0), ak)
bd:
	if dE < 1 {
		goto be
	}
	al = 0
bf:
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+al*20)))
	dG = hC
bg:
	O = dG & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if dF < 32769 {
		goto bh
	}
	dH = 2
	dI = a1 + int32(uint32(O)>>(uint(dH)%32))*20 + O<<(uint(dH)%32)&12
	hD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hD != 0 {
		goto I
	}
	dJ = al + 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	a2 = dJ
bi:
	if a2 != dE {
		al = a2
		goto bf
	}
be:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(dC))) = bP
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = bP
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	hG = hF & 223
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(hG)
ba:
	dM = g + L
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+19)))
	dN = int32(int64(dM) + int64(int32(20)<<(uint(a3)%32)))
	dO = s
bj:
	P = dO & int32(int64(int32(2)<<(uint(a3)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a3)%32) < 32769 {
		goto bk
	}
	dP = 2
	hH = *(*int32)(unsafe.Add(a, uint32(dN+int32(uint32(P)>>(uint(dP)%32))*20+P<<(uint(dP)%32)&12)))
	a4 = hH
bl:
	if a4 == 0 {
		goto g
	}
	a5 = L + -20 + a4*20
	a6 = g + a5
	hJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hJ != s {
		goto bm
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if dQ == base.I32_trunc_sat_f64_u(o) {
		y = a5
		goto d
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	hK = Fn3789(m, b+912, b+896)
	a = m.M
	if hK != 0 {
		y = a5
		goto d
	}
bm:
	dO = P + 1
	goto bj
H:
	hB = Fn3685(m, R)
	a = m.M
	ak = hB
	goto G
bb:
	R = base.F64_convert_i32_s(int32(10) << (uint(aj) % 32))
	goto bc
bn:
	dL = al + 1
	*(*uint16)(unsafe.Add(a, uint32(dK))) = uint16(dL)
	a2 = dL
	goto bi
I:
	dG = O + 1
	goto bg
bh:
	dK = a1 + O>>3*20 + O<<1&14
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if hE == 0 {
		goto bn
	}
	goto I
bk:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(dN+P>>3*20+P<<1&14))))
	a4 = hI
	goto bl
a6:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-hL), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto bo
	}
	if base.F64_lt(D, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(D)
		goto b
	}
bo:
	if base.F64_lt(D, float64(0)) != 0 {
		goto bp
	}
	dR = 2147483647
bq:
	if base.F64_ne(D, D) != 0 {
		goto br
	}
	dS = dR
bs:
	d = dS
	goto b
bp:
	dR = -2147483648
	goto bq
br:
	dS = 0
	goto bs
bt:
	d = a7 + 1
	goto b
a4:
	if ag != 1 {
		goto bu
	}
	d = 0
	goto b
a5:
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[61]))
	hO = *(*int32)(unsafe.Add(a, uint32(g+hN+ag*24)+8))
	am = hO + g + 17
	a7 = hM
bv:
	hP = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	if hP != base.I32_trunc_sat_f64_u(o) {
		goto bw
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if hQ&255 == 5 {
		goto bt
	}
bw:
	dU = a7 + 1
	if dT != dU {
		am = am + 12
		a7 = dU
		goto bv
	}
	d = 0
	goto b
bu:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	dX = ag * 24
	dY = dW + dX
	dZ = g + dY
	an = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(an) {
		goto bx
	}
	if an == 0 {
		d = dV
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	a8 = g + hR + 8
	a9 = 0
by:
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hS == s {
		goto bz
	}
	d0 = a9 + 1
	if an != d0 {
		a8 = a8 + 12
		a9 = d0
		goto by
	}
	d = 0
	goto b
J:
	hU = *(*int32)(unsafe.Add(a, uint32(g+d2+dX)+8))
	d3 = g + hU + ao*12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 != base.I32_trunc_sat_f64_u(o) {
		goto bA
	}
	d = ao
	goto b
bz:
	ao = a9 + 1
	d2 = dW
	goto J
bx:
	d1 = Fn2051(m, dY, an, s)
	a = m.M
	if d1 == 0 {
		d = dV
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = d1
	d2 = hT
	goto J
bA:
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fR
	hV = Fn3789(m, b+960, b+944)
	a = m.M
	if hV != 0 {
		goto bB
	}
	d5 = 0
bC:
	d = d5
	goto b
bB:
	d5 = ao
	goto bC
u:
	if base.F64_lt(u, float64(0)) != 0 {
		goto bD
	}
	d6 = 2147483647
bE:
	if base.F64_ne(u, u) != 0 {
		goto bF
	}
	d7 = d6
bG:
	ba = d7
	goto P
bD:
	d6 = -2147483648
	goto bE
bF:
	d7 = 0
	goto bG
Q:
	ia = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ib = *(*int32)(unsafe.Add(a, _consts[61]))
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	eg = h + base.I32_trunc_sat_f64_u(iD)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+6)))
	if bd != 0 {
		goto bH
	}
	eh = eg + 12
bI:
	ic = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bd != 0 {
		goto bJ
	}
	ei = 20
bK:
	i = ba + -1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+ic+ei*i+16))))
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	ek = 7
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<1)+uint32(_consts[6]))))
	be = ej * 12
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	id = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	if uint32(id) <= uint32(at) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7]))) = at + el
	ie = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(at)>>4)))) = uint8(ek)
	au = at
bM:
	bf = h + au
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 281474976841728
	em = au + 16
	en = 2147483647
	if uint32(em) < uint32(en) {
		goto bN
	}
	eo = en
bO:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eo
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(au)
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gb
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if as&1 == 0 {
		goto bP
	}
	ep = h + base.I32_trunc_sat_f64_u(eI)
	ih = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+6)))
	if ii != 0 {
		goto bQ
	}
	eq = i*20 + 8
bR:
	er = *(*int32)(unsafe.Add(a, uint32(h+eq+ih)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(er)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	if er != 0 {
		goto bS
	}
	aA = 0
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aA
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ge
	Fn1781(m, b+2016, b+848, b+832, b+816, -1892672149)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gg
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	es = h + base.I32_trunc_sat_f64_u(iE)
	ik = *(*int32)(unsafe.Add(a, uint32(es)+12))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(es)+6)))
	if il != 0 {
		goto bU
	}
	et = i*20 + 8
bV:
	eu = *(*int32)(unsafe.Add(a, uint32(h+et+ik)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	if eu != 0 {
		goto bW
	}
	aB = 0
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aB
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gj
	Fn1781(m, b+2016, b+800, b+784, b+768, 1512546099)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>2) & 1)
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ch
	ci = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cj
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gv
	Fn1781(m, b+2016, b+640, b+624, b+608, -2091850227)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eA = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>(uint(eA)%32)) & eA)
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ck
	cl = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	Fn1781(m, b+2016, b+592, b+576, b+560, 378559351)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto c
R:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto c
S:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	d9 = 7
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[6]))))
	bb = d8 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(hZ) <= uint32(aq) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = aq + ea
	h0 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(aq)>>4)))) = uint8(d9)
	ar = aq
b0:
	bc = ap + ar
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = 281474976841728
	eb = ar + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto b1
	}
	ed = ec
b2:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ar)
	bg = base.F64_convert_i32_s(f)
	if -1 < f {
		A = f
		goto b3
	}
	if base.F64_gt(bg, float64(0)) != 0 {
		goto b4
	}
	ee = 0
b5:
	A = ee
b3:
	if 2147483646 < uint32(A) {
		goto K
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(A)) != 0 {
		goto K
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(h2) <= uint32(A) {
		goto b6
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(A) < uint32(h3) {
		goto b7
	}
b6:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bT
k:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fU
b8:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bW
	bX = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f1
	Fn1781(m, b+2016, b+512, b+496, b+480, 344506837)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bY = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f3
	Fn1781(m, b+2016, b+464, b+448, b+432, 1217607948)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	b2 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b3
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b4
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f5
	Fn1781(m, b+2016, b+416, b+400, b+384, -2091850227)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	b6 = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b7
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b8
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f7
	Fn1781(m, b+2016, b+368, b+352, b+336, 378559351)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto c
bZ:
	h1 = Fn3698(m, ea, d9)
	a = m.M
	ar = h1
	goto b0
b1:
	ed = eb
	goto b2
b4:
	ee = -1
	goto b5
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bg
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bV
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fX
	Fn1760(m, b+1920, b+544, b+528)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto b8
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ap+h4+A<<3)))
	if q == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bU
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bU
		goto k
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = q
		goto k
	}
	if q&4398046511104 != 0 {
		ef = b + 2016
		*(*int64)(unsafe.Add(a, uint32(ef)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ef))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
bH:
	eh = h + ib + bd*24 + 8
	goto bI
bJ:
	ei = 12
	goto bK
bL:
	ig = Fn3698(m, el, ek)
	a = m.M
	au = ig
	goto bM
bN:
	eo = em
	goto bO
bP:
	ev = h + base.I32_trunc_sat_f64_u(eI)
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+6)))
	if in != 0 {
		goto b9
	}
	ex = h + ew + i*20
	eJ = *(*float64)(unsafe.Add(a, uint32(ex)+8))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ex)+17)))
	if G != 58 {
		bh = eJ
		T = G
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = G
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	Fn3786(m, b+2016, b+752)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bh = iF
	T = gk
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	cc = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cd
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gp
	Fn1781(m, b+2016, b+736, b+720, b+704, 344506837)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>3) & 1)
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ce
	cf = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gs
	Fn1781(m, b+2016, b+688, b+672, b+656, 1217607948)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto bY
bQ:
	eq = i<<3 + i&-8 + 8
	goto bR
bS:
	aA = 6
	goto bT
bU:
	et = i<<3 + i&-8 + 8
	goto bV
bW:
	aB = 6
	goto bX
b9:
	ey = h + ew
	ez = i << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(ey+i+ez&-64))))
	iG = *(*float64)(unsafe.Add(a, uint32(ey+ez+i&-8+8)))
	bh = iG
	T = gl
	goto L
}
func Fn2026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4677771065303236608
	return
}
func Fn2263(m *base.Module, l0 int32) {
	a := m.M
	var cA, b, cB, cC, cD, c, ag, ah, I, y, cE, cF, cG, cH, u, cI int32
	var ai, z, aj, ak, al, am, J, A, cJ, cK, cL, cM, v, cN, an, B int32
	var ao, ap, aq, ar, K, C, cO, cP, cQ, cR, w, cS, as, D, at, au int32
	var f, cT, av, cU, cV, aw, cW, ax, ay, az, L, E, cX, cY, cZ, x int32
	var F, aA, c0, c1, e, c2, aB, c3, c4, N, c5, aC, O, c6, c7, c8 int32
	var aD, c9, da, aE, aF, P, db, dc, dd, aG, de, df, dg, dh, di, dj int32
	var dk, dl, aH, dm, aI, Q, dn, do, dp, aJ, dq, dr, ds, aK, aL, R int32
	var dt, du, dv, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, aN int32
	var S, dH, dI, dJ, aO, dK, dL, dM, aP, aQ, T, dN, dO, dP, aR, dQ int32
	var dR, dS, U, dT, aS, V, dU, dV, dW, aT, dX, dY, dZ, aU, aV, W int32
	var d0, d1, d2, aW, d3, d4, d5, d6, aX, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, aY, X, eg, eh, ei, aZ, ej, ek, el, a0, a1, Y, em, en int32
	var eo, a2, ep, eq, er, es, et, eu, ev, ew, a3, ex, a4, a5, Z, G int32
	var ey, ez, eA, eB, g, a6, eC, H int32
	var d, a7, a8, eD, eE, eF, eG, eH, eI, eJ, eK, eL, a9, eM, eN, eO int64
	var eP, eQ, eR, eS, aa, eT, ba, bb, eU, eV, eW, eX, h, bc, bd, eY int64
	var eZ, e0, e1, be, bf, e2, bg, e3, e4, e5, i, bh, bi, e6, e7, e8 int64
	var e9, bj, bk, fa, fb, fc, fd, bl, bm, fe, bn, ff, fg, fh, fi, fj int64
	var fk, fl, bo, fm, fn, fo, fp, fq, ab, fr, fs, ft, fu, fv, j, bp int64
	var bq, fw, fx, fy, fz, br, bs, fA, fB, fC, fD, bt, bu, fE, bv, fF int64
	var fG, fH, fI, fJ, k, bw, bx, fK, fL, fM, fN, by, bz, fO, fP, fQ int64
	var fR, bA, bB, fS, bC, fT, fU, fV, fW, fX, fY, fZ, f0, bD, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, bE, bF, gb, gc, l, bG, bH, gd int64
	var ge, gf, gg, bI, bJ, gh, gi, gj, gk, bK, bL, gl, bM, gm, gn, gp int64
	var gq, gr, n, bN, bO, gs, gt, gu, gv, bP, bQ, gw, gx, gy, gz, bR int64
	var bS, gA, bT, gB, gC, gD, gE, gF, gG, gH, bU, o, bV, bW, gI, gJ int64
	var gK, gL, bX, bY, gM, gN, gO, gP, bZ, b0, gQ, b1, gR, gS, gT, gU int64
	var gV, p, b2, b3, gW, gX, gY, gZ, b4, b5, g0, g1, g2, g3, b6, b7 int64
	var g4, b8, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, s, hf, b9, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, ac, hr, hs, q, ca, cb int64
	var ht, hu, hv, hw, cc, cd, hx, hy, hz, hA, ce, cf, hB, cg, hC, hD int64
	var hE, hF, hG, r, ch, ci, hH, hI, hJ, hK, cj, ck, hL, hM, hN, hO int64
	var cl, cm, hP, cn, hQ, hR, hS, hT, hU, hV, hW, hX, co, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, ad, ae, cp, cq, cr, id, cs, ie, ig, ih, ii, ct, cu, cv, ij float64
	var ik, il, af, cw, cx, im, in, io, ip, iq, ir, t, is, cy, cz, it float64
	var iu, iv float64
	_, _ = cW, dG
	cA = m.G0
	b = cA - 6128
	m.G0 = b
	if 33030144 <= uint32(b+2000) {
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cB-(b+2000)) < 131073 {
		goto z
	}
	Fn1428(m, b+2000)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
z:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	cD = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	I = ag * 12
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	if uint32(cE) <= uint32(y) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7]))) = y + ah
	cF = *(*int32)(unsafe.Add(a, _consts[9]))
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(y)>>4)))) = uint8(cG)
	u = y
U:
	cI = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ai + u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	aj = u + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c+u))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(u)
	al = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[6]))))
	J = al * 12
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	if uint32(cJ) <= uint32(A) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7]))) = A + am
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	cL = 72
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(A)>>4)))) = uint8(cL)
	v = A
W:
	cN = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	B = an + v
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	ao = v + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	base.MemoryFill(m, an+ao, int32(0), int32(32))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c+v))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(v)
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[6]))))
	K = aq * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	cO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	if uint32(cO) <= uint32(C) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))) = C + ar
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
	cQ = 72
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(cQ)
	w = C
Y:
	cS = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	D = as + w
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	at = w + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	base.MemoryFill(m, as+at, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(w)
	au = 5
	Fn1512(m, b+1920, au)
	a = m.M
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	f = c + base.I32_trunc_sat_f64_u(ic)
	cT = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 33735619
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4690662426822049792
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4691598660973101056
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = a7
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if av != 0 {
		goto Z
	}
	cU = Fn3776(m, 457288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(cU)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a8
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eF
	Fn2021(m, b+4080, b+1296, 1701440, b+1280)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
aa:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eH
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	cW = base.B2i32(33030144 <= uint32(b+4080))
	ax = 592
	ad = float64(0)
ab:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = ad
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[6]))))
	L = aw * 12
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	cX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	if uint32(cX) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7]))) = E + az
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(E)>>4)))) = uint8(ay)
	x = E
ad:
	F = c + x
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x + 16
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eL
	Fn3770(m, x, aA, b+1264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(x)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a9
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eM
	Fn2215(m, b+1872, b+1248)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eQ
	Fn2261(m, b+1904, b+1232, b+1216)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if e == 72 {
		goto ae
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eS
	Fn2466(m, b+4080, b+1200)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aa
	eT = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eT
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if aa != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	cp = float64(1)
	aB = base.F64_eq(ae, cp)
	if aB != 0 {
		goto ag
	}
	cq = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cq
	if aB != 0 {
		goto A
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ab
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ft
	if 1 < uint64(ab+-1) {
		goto ai
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = -4616189618054758400
aj:
	f0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1992)))
	il = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if 33030144 <= uint32(b+4080) {
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dA-(b+4080)) < 131073 {
		goto D
	}
	Fn1428(m, b+4080)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
D:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bD
	if f0 != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	dC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(il))))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(dC)
al:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f8
	Fn2467(m, b+4048, b+768, b+752, b+736)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ga
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bE+-1) {
		goto am
	}
	af = float64(0)
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(cw, af)|base.F64_lt(cw, af) == 1 {
		goto E
	}
	s = 1
	t = af
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = t
	is = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1928)))
	if 33030144 <= uint32(b+4080) {
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ea-(b+4080)) < 131073 {
		goto F
	}
	Fn1428(m, b+4080)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
F:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = b9
	if hf != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	ec = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(is))))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(ec)
ao:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hn
	Fn2467(m, b+4048, b+320, b+304, b+288)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hq
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ac
	if 1 < uint64(ac+-1) {
		goto ap
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto G
	}
e:
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1928)))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if 33030144 <= uint32(b+4080) {
		goto H
	}
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(es-(b+4080)) < 131073 {
		goto H
	}
	Fn1428(m, b+4080)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
H:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = co
	if hX != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	eu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iv))))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(eu)
ar:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h5
	Fn2467(m, b+4048, b+80, b+64, b+48)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	a3 = ax + -1
	if a3 != 0 {
		ax = a3
		ad = base.F64_add(ad, float64(1))
		goto ab
	}
	ex = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[6]))))
	Z = a4 * 12
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	if uint32(ey) <= uint32(G) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = G + a5
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	eA = 72
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(G)>>4)))) = uint8(eA)
	g = G
at:
	a6 = 0
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	H = eC + g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h7
	Fn3770(m, g, 0, b+32)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h9
	Fn3770(m, g, 1, b+16)
	a = m.M
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b))) = ib
	Fn3770(m, g, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 6128
	return
a:
	return
T:
	cH = Fn3698(m, ah, 72)
	a = m.M
	u = cH
	goto U
V:
	cM = Fn3698(m, am, 72)
	a = m.M
	v = cM
	goto W
X:
	cR = Fn3698(m, ar, 72)
	a = m.M
	w = cR
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(av)
	goto aa
ac:
	cZ = Fn3698(m, az, ay)
	a = m.M
	x = cZ
	goto ad
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = ct
	goto d
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if aE != 72 {
		goto au
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aF = base.I32_trunc_sat_f64_u(ig)
	P = c + aF
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(db) < 2 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dc) <= 1 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+dd)+8))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = i
h:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bm
	fe = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fe
	if base.I32_wrap_i64(bm) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aF)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bn
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ff
	Fn2158(m, b+1824, b+1040, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
aw:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fh
J:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if dh != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	ih = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	di = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ih))))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(di)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = 4611686018427387904
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bo
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if fm != bo {
		goto az
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	aH = base.F64_lt(ii, float64(2))
aA:
	ct = base.F64_convert_i32_u(aH)
	goto I
c:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bf
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e2
	if base.I32_wrap_i64(bf) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(aC)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e3
	Fn2158(m, b+1840, b+1120, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
aB:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e5
	goto f
i:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = be
	goto c
aC:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bc
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bd
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bd
	Fn2472(m, b+4080, b+1184, b+1168)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e1
	goto f
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	id = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	N = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(id))))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(N)
	c5 = base.B2i32(N == 1)
	if N == 1 {
		goto aD
	}
	cs = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cs
	if c5 == 0 {
		goto d
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aC = base.I32_trunc_sat_f64_u(ie)
	O = c + aC
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c6 == 0 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if c7 == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+c8)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = h
	goto c
A:
	if e&-129 != 67 {
		goto aC
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bb
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	Fn1680(m, b+4080, b+1152, b+1136)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eX
	goto f
af:
	if base.I32_wrap_i64(aa) != 1 {
		ct = float64(0)
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	c3 = base.B2i32(base.I32_trunc_sat_f64_u(ae) == 1)
	if base.I32_trunc_sat_f64_u(ae) == 1 {
		goto aG
	}
	cr = float64(0)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cr
	if c3 == 0 {
		goto d
	}
	goto A
ag:
	cq = cp
	goto ah
aG:
	cr = float64(1)
	goto aH
aD:
	cs = float64(1)
	goto aE
aF:
	if h&4398046511104 != 0 {
		aD = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
g:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bl
	goto h
au:
	if aE&-129 != 67 {
		goto aI
	}
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bi
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bi
	Fn1680(m, b+4080, b+1072, b+1056)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e9
	goto J
av:
	if i&4398046511104 != 0 {
		aG = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
aI:
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bk
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	Fn2472(m, b+4080, b+1104, b+1088)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fd
	goto J
ax:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fj
	Fn2466(m, b+4080, b+1024)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fl
	goto ay
az:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fq
	dk = Fn3802(m, b+1008, b+992)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aH = base.B2i32(dk == -1)
	goto aA
B:
	if e != 72 {
		goto aJ
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aI = base.I32_trunc_sat_f64_u(ij)
	Q = c + aI
	dn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dn == 0 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if do == 0 {
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+dp)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = j
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bu
	fE = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fE
	if base.I32_wrap_i64(bu) != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(aI)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fF
	Fn2158(m, b+4080, b+896, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fH
aL:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fJ
K:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if aK != 72 {
		goto aM
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aL = base.I32_trunc_sat_f64_u(ik)
	R = c + aL
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if dt == 0 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if du == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dv)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = k
m:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bB
	fS = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fS
	if base.I32_wrap_i64(bB) != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(aL)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bC
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fT
	Fn2158(m, b+4080, b+816, 0)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fV
aO:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fX
L:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fZ
	Fn2386(m, b+1888, b+800)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto aj
ai:
	if ab == 0 {
		goto C
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fv
	dm = Fn3682(m, b+976)
	a = m.M
	if dm == 0 {
		goto C
	}
	goto B
j:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bt
	goto k
aJ:
	if e&-129 != 67 {
		goto aP
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bq
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bq
	Fn1680(m, b+4080, b+928, b+912)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	goto K
aK:
	if j&4398046511104 != 0 {
		aJ = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
aP:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = br
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bs
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bs
	Fn2472(m, b+4080, b+960, b+944)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fD
	goto K
l:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bA
	goto m
aM:
	if aK&-129 != 67 {
		goto aQ
	}
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bx
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bx
	Fn1680(m, b+4080, b+848, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fN
	goto L
aN:
	if k&4398046511104 != 0 {
		aM = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
aQ:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bz
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	Fn2472(m, b+4080, b+880, b+864)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fR
	goto L
ak:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f2
	Fn2466(m, b+4064, b+784)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto al
E:
	dG = base.B2i32(e != 72)
	if e != 72 {
		goto aR
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aN = base.I32_trunc_sat_f64_u(im)
	S = c + aN
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if dH == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if dI == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+dJ)))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = l
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bL
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gl
	if base.I32_wrap_i64(bL) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(aN)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bM
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gm
	Fn2158(m, b+4080, b+640, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gp
aT:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gr
M:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if aP != 72 {
		goto aU
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aQ = base.I32_trunc_sat_f64_u(in)
	T = c + aQ
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dN) < 2 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dO) <= 1 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+dP)+8))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = n
q:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bS
	gA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gA
	if base.I32_wrap_i64(bS) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aQ)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gB
	Fn2158(m, b+4080, b+560, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gD
aW:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gF
N:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gH
	bU = 1
	U = 0
	dT = Fn3788(m, b+544, U, U)
	a = m.M
	if dT == U {
		goto aX
	}
	s = bU
	t = float64(0)
	goto b
am:
	bF = 1
	cx = float64(0)
	if bE == 0 {
		s = bF
		t = cx
		goto b
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gc
	dF = Fn3682(m, b+720)
	a = m.M
	if dF == 0 {
		s = bF
		t = cx
		goto b
	}
	goto E
n:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bK
	goto o
aR:
	if e&-129 != 67 {
		goto aY
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bH
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	Fn1680(m, b+4080, b+672, b+656)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gg
	goto M
aS:
	if l&4398046511104 != 0 {
		aO = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
aY:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bJ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	Fn2472(m, b+4080, b+704, b+688)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gk
	goto M
p:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bR
	goto q
aU:
	if aP&-129 != 67 {
		goto aZ
	}
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bO
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	Fn1680(m, b+4080, b+592, b+576)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gv
	goto N
aV:
	if n&4398046511104 != 0 {
		aR = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
aZ:
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bQ
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	Fn2472(m, b+4080, b+624, b+608)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gz
	goto N
aX:
	if e != 72 {
		goto a0
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aS = base.I32_trunc_sat_f64_u(io)
	V = c + aS
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if dU == 0 {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dV == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+dW)))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = o
s:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b0
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gQ
	if base.I32_wrap_i64(b0) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aS)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gR
	Fn2158(m, b+4080, b+464, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gT
a2:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gV
O:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if aU != 72 {
		goto a3
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aV = base.I32_trunc_sat_f64_u(ip)
	W = c + aV
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(d0) < 2 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(d1) <= 1 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+d2)+8))
	if p == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(p) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = p
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b7
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g4
	if base.I32_wrap_i64(b7) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aV)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g5
	Fn2158(m, b+4080, b+384, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g7
a5:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g9
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if d6 != 195 {
		goto Q
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aX = c + base.I32_trunc_sat_f64_u(iq)
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if d7 < 1 {
		goto Q
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	s = bU
	t = base.F64_convert_i32_u(d8)
	goto b
r:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bZ
	goto s
a0:
	if e&-129 != 67 {
		goto a6
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bW
	Fn1680(m, b+4080, b+496, b+480)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gL
	goto O
a1:
	if o&4398046511104 != 0 {
		aT = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
a6:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bX
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bY
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	Fn2472(m, b+4080, b+528, b+512)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gP
	goto O
t:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = b6
	goto u
a3:
	if aU&-129 != 67 {
		goto a7
	}
	b2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b3
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	Fn1680(m, b+4080, b+416, b+400)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gZ
	goto P
a4:
	if p&4398046511104 != 0 {
		aW = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto u
a7:
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b4
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b5
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	Fn2472(m, b+4080, b+448, b+432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g3
	goto P
Q:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hd
	Fn2463(m, b+4080, b+368, b+352)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	s = he
	t = ir
	goto b
an:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hh
	Fn2466(m, b+4064, b+336)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto ao
G:
	if e != 72 {
		goto a8
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aY = base.I32_trunc_sat_f64_u(it)
	X = c + aY
	eg = *(*int32)(unsafe.Add(a, uint32(X)))
	if eg == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if eh == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+ei)))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = q
w:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cf
	hB = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hB
	if base.I32_wrap_i64(cf) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aY)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hC
	Fn2158(m, b+4080, b+192, 0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hE
ba:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hG
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if a0 != 72 {
		goto bb
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	a1 = base.I32_trunc_sat_f64_u(iu)
	Y = c + a1
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(em) < 3 {
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(en) <= 2 {
		goto x
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+eo)+16))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = r
y:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cm
	hP = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hP
	if base.I32_wrap_i64(cm) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a1)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hQ
	Fn2158(m, b+4080, b+112, 2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hS
bd:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hU
S:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hW
	goto e
ap:
	if ac == 0 {
		goto e
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hs
	ef = Fn3682(m, b+272)
	a = m.M
	if ef == 0 {
		goto e
	}
	goto G
v:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ce
	goto w
a8:
	if e&-129 != 67 {
		goto be
	}
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cb
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	Fn1680(m, b+4080, b+224, b+208)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hw
	goto R
a9:
	if q&4398046511104 != 0 {
		aZ = b + 4080
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto w
be:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cc
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cd
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	Fn2472(m, b+4080, b+256, b+240)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hA
	goto R
x:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cl
	goto y
bb:
	if a0&-129 != 67 {
		goto bf
	}
	ch = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ci
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	Fn1680(m, b+4080, b+144, b+128)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hK
	goto S
bc:
	if r&4398046511104 != 0 {
		a2 = b + 4080
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
bf:
	cj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cj
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ck
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	Fn2472(m, b+4080, b+176, b+160)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hO
	goto S
aq:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hZ
	Fn2466(m, b+4064, b+96)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ar
as:
	eB = Fn3698(m, a5, 72)
	a = m.M
	g = eB
	goto at
}

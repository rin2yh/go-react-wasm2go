package p43

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p42"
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
	Fn1427(m, b+2512)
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
	ao = Fn3674(m, b0, 6)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + b2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b1 + 233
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
	Fn36(m, b+2496, b+1760, l1, b+1744, b+1728, b+1712)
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
	Fn3806(m, b+2448, b+1648, 87736, 1345832)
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
	Fn3806(m, b+4560, b+1632, 87736, 1345904)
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
	aO = Fn3674(m, cW, 6)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = aO + cY
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cX + 419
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
	bg = 4680765585221484544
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
	Fn3806(m, b+4560, b+1488, 159616, 1345976)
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
	Fn3806(m, b+4560, b+1472, 159616, 1346048)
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
	Fn3806(m, b+4560, b+1392, 88496, 1346120)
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
	Fn3806(m, b+4560, b+1376, 86328, 1346192)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fG
	bQ = float64(177520)
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ne(hI, float64(13)) != 0 {
		goto K
	}
	bR = float64(177496)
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
	Fn1511(m, b+4560, aT)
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
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4680548431674998784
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
	c6 = Fn3774(m, 177560)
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
	Fn2020(m, b+4560, b+1360, 1069928, b+1344)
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
	Fn1511(m, b+2256, 2)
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
	c9 = Fn3774(m, 177608)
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
	Fn2020(m, b+4560, b+1328, 1070000, b+1312)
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
	Fn1511(m, b+2224, aW)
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
	db = Fn3774(m, 177632)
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
	Fn2020(m, b+4560, b+1296, 1070072, b+1280)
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
	Fn1765(m, b+4560, b+1264, b+1248)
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
	bv = 4684827730930302976
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bv
	bw = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bw
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ge
	Fn1710(m, b+4560, b+1232, b+1216)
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
	Fn3806(m, b+4560, b+736, 92344, 1346696)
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
	Fn3806(m, b+4560, b+720, 140752, 1346768)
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
	Fn2469(m, b+4560, b+704, b+688, b+672, b+656)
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
	Fn3806(m, b+4560, b+640, 92344, 1346840)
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
	Fn3806(m, b+4560, b+624, 159408, 1346912)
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
	Fn2464(m, b+4560, b+608, b+592, b+576)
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
	bZ = Fn3680(m, b+1776)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto j
v:
	b7 = Fn3696(m, as, 72)
	a = m.M
	u = b7
	goto w
y:
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	Fn2465(m, b+2432, b+1696)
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
	Fn2157(m, b+2368, b+464, o)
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
	Fn1998(m, b+4560, b+432)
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
	Fn3806(m, b+2400, b+352, 3152, 1345544)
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
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = -536561674306760
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	X = base.I32_wrap_i64(a6)
	if X != 33 {
		goto aj
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	Fn1896(m, b+2128, b+336)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eE
	cB = Fn3786(m, b+320, 26712, 6)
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
	Fn3806(m, b+4560, b+304, 392, 1345616)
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
	Fn3806(m, b+4560, b+288, 392, 1345688)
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
	Fn3768(m, v, aF, b+272)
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
	Fn1657(m, b+4560, b+256, b+240, b+224, b+208)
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
	Fn3771(m, r, 1, b+112)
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
	Fn3806(m, b+2304, b+96, 88560, 1345760)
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
	Fn2464(m, b+2336, b+80, b+64, b+48)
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
	cc = Fn3800(m, b+1680, b+1664)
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
	Fn1679(m, b+4560, b+528, b+512)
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
	Fn2471(m, b+2384, b+496, b+480)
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
	Fn2471(m, b+4560, b+560, b+544)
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
	Fn3806(m, b+4560, b+448, 48496, 1345328)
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
	Fn1998(m, b+4560, b+384)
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
	Fn3806(m, b+2352, b+368, 88496, 1345472)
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
	cp = Fn3680(m, b+416)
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
	Fn3806(m, b+4560, b+400, 48496, 1345400)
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
	cz = Fn3696(m, aA, 72)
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
	Fn3768(m, w, aI, b+192)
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
	Fn1657(m, b+4560, b+176, b+160, b+144, b+128)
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
	cG = Fn3696(m, aE, aD)
	a = m.M
	v = cG
	goto an
aw:
	cK = Fn3696(m, aH, aG)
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
	Fn3768(m, x, aM, b+32)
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
	Fn1774(m, b+4560, b+aL, b)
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
	cR = Fn3696(m, aK, aJ)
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
	Fn3806(m, b+4560, b+1184, 145608, 1346264)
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
	Fn3806(m, b+4560, b+1168, 92344, 1346336)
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
	Fn3806(m, b+4560, b+1152, 140752, 1346408)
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
	Fn1927(m, b+1808, b+1024)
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
	Fn3806(m, b+4560, b+880, 92344, 1346624)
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
	Fn3768(m, s, a0, b+864)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g1
	Fn3768(m, s, 1, b+848)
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
	Fn1776(m, b+2320, b+832, b+816, b+800)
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
	Fn2464(m, b+4560, b+784, b+768, b+752)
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
	df = Fn3680(m, b+1200)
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
	Fn3806(m, b+2208, b+1136, 86128, 1687184)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gG
	gH = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gH
	Fn3806(m, b+2192, b+1120, 92344, 1687256)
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
	Fn3633(m, b+4560, b+1104, b+1088, b+1072, b+1056, b+1040)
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
	Fn3806(m, b+2288, b+992, 86128, 1346480)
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
	Fn3806(m, b+2240, b+976, 92344, 1346552)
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
	Fn3633(m, b+2320, b+960, b+944, b+928, b+912, b+896)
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
	dj = Fn3680(m, b+1008)
	a = m.M
	if dj == 0 {
		goto s
	}
	goto r
aG:
	dt = Fn3696(m, aZ, aY)
	a = m.M
	s = dt
	goto aH
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var be, b, bf, bg, bh, f, d, bi, bj, bk, Y, Z, aa, bl, ab, bm int32
	var ac, bn, bo, bp, ad, q, ae, w, bq, br, bs, bt, bu, bv, x, bw int32
	var bx, by, bz, bA, bB, bC, af, E, y, F, bD, ag, G, ah, g, h int32
	var H, bE, bF, bG, ai, bH, bI, bJ, bK, bL, bM, bN, bO, I, bP, bQ int32
	var bR, bS, n, bT, c, aj, ak, bU, J, bV, al, am, an, i, ao, K int32
	var bW, bX, bY, ap, bZ, b0, b1, b2, b3, aq, z, b4, b5, b6, ar, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, L, cf, cg, ch, N, ci, O, cj, ck int32
	var cl, cm, cn, as, at, au, av, co, cp, cq, cr int32
	var e, cs, ct, P, cu, aw, Q, A, cv, cw, cx, cy, cz, cA, r, ax int64
	var cB, cC, cD, cE, cF, cG, cH, cI, ay, az, aA, aB, cJ, cK, aC, aD int64
	var aE, cL, cM, cN, cO, cP, aF, j, aG, aH, cQ, cR, cS, cT, cU, cV int64
	var aI, cW, cX, cY, B, cZ, c0, c1, s, aJ, c2, c3, c4, k, c5, R int64
	var aK, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, S int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, aL, ec, ed, aM, C, ee, ef, eg, eh, aN int64
	var aO, ei, ej, aP, ek, el, em, aQ, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, aR, aS int64
	var aT, aU, eC, eD, l, D, aV, aW, aX, aY, eE, aZ, t, eF, eG, a0 float64
	var a1, eH, a2, a3, o, u, eI, eJ, a4, eK, eL, eM, a5, eN, T, eO float64
	var eP, U, V, a6, W, v, a7, a8, a9, ba, bb, p, bc, X, bd float64
	_, _, _ = bl, bs, bz
	be = m.G0
	b = be - 5280
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bf-(b+1152)) < 131073 {
		goto n
	}
	Fn1427(m, b+1152)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	Fn3806(m, b+1136, b+960, 86520, 1635776)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cu
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aw
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	aU = *(*float64)(unsafe.Add(a, uint32(d)+120))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if Q != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		r = P
		l = aT
		goto o
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Q
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	Fn2464(m, b+3232, b+944, b+928, b+912)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+3240))
	if bj != 0 {
		goto C
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(eC) == 0 {
		r = P
		l = aT
		goto o
	}
C:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	Fn3806(m, b+3216, b+896, 91560, 1361024)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	r = cA
	l = eD
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	D = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if r != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	Y = base.B2i32(ax != 1) | base.F64_ne(l, D)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(Y)
	if Y != 0 {
		goto d
	}
	t = float64(0)
e:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cI
	Fn3806(m, b+3232, b+848, 88000, 1635848)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	aA = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	Fn1878(m, b+3232, b+832, b+816)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.F64_eq(eF, float64(0)) != 0 {
		goto E
	}
	Fn1511(m, b+3232, 2)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aC
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aE
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cL
	ad = 0
	if base.I32_wrap_i64(aE) != 7 {
		x = ad
		goto i
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	q = base.I32_trunc_sat_f64_u(eG)
	ae = f + q
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+6)))
	if w == 0 {
		x = q
		goto i
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	bq = Fn1796(m, b+800)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		x = q
		goto i
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*int32)(unsafe.Add(a, _consts[16]))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt+bu+w*24)+22)))
	if bv == 0 {
		goto F
	}
	x = q
i:
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	Fn1594(m, b+3232, b+784)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	bx = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(a0))))
	a1 = a0
	af = ad
	E = x
	y = 65536
	F = bx
G:
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	if F == 0 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ag = f + E
	G = f + base.I32_trunc_sat_f64_u(a1)
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ah = base.I32_wrap_i64(aF)
	g = af + f + 9
	h = 0
	H = f
H:
	if y != 65536 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bE) <= uint32(h) {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bF) <= uint32(h) {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = *(*int64)(unsafe.Add(a, uint32(H+bG)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j
k:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cR
K:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+6)))
	if y == bJ {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if bK != 7 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, _consts[17]))
	if bL == bD {
		goto f
	}
L:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	Fn1877(m, b+1024, b+768, b+752)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aI+-1) {
		goto M
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto f
	}
b:
	ar = h + 1
	if F != ar {
		g = g + 12
		h = ar
		H = H + 8
		goto H
	}
p:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dL
	Fn415(m, b+3232, l1, b+416)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dR
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dX
	Fn1333(m, l5, l1, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3232) {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+3232)) < 131073 {
		goto q
	}
	Fn1427(m, b+3232)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
q:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = uint8(cd)
	eO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ce != 7 {
		goto r
	}
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eP) != 0 {
		goto r
	}
	W = base.F64_convert_i32_u(l1)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = W
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3600)))
	v = *(*float64)(unsafe.Add(a, uint32(d)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = v
	aL = base.I64_extend_i32_u(N) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aL
	if 1 < uint32((N+-1)&255) {
		goto N
	}
	a7 = float64(0)
	O = base.F64_gt(v, a7) | base.F64_lt(v, a7) ^ 1
O:
	if O != 0 {
		goto P
	}
	a8 = base.F64_convert_i32_u(base.B2i32(cc != 1) | base.F64_ne(eO, float64(0)))
Q:
	if O != 0 {
		goto R
	}
	aM = 2
S:
	C = aM
	a9 = a8
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	if 1 < uint64(C+-1) {
		goto U
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto t
	}
l:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl == 0 {
		goto V
	}
	aN = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn1777(m, b+3232, b+144, b+128, -1554927784)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aP
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ek
	if aP == 1 {
		as = b + 1056
		goto W
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	Fn1523(m, b+3216, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	as = b + 3216
W:
	p = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
Y:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	av = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(au | av)
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn1559(m, b+3232, b+96, 48512, b+80, 1635920, av)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	Fn434(m, b+3232, l1, b+64, b+48, b+32, b+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	Fn3806(m, b+3232, b, 146088, 1635992)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
Z:
	m.G0 = b + 5280
	return
a:
	return
d:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cG
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 7 {
		goto u
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = base.I32_trunc_sat_f64_u(eE)
	if ac != 0 {
		goto u
	}
	if ac != 0 {
		goto aa
	}
	aZ = float64(0)
ab:
	t = aZ
	goto e
D:
	Z = base.I32_wrap_i64(ax)
	aa = base.I32_wrap_i64(r)
	if aa&-129 != 67 {
		goto ac
	}
	if Z&-129 == 67 {
		goto ad
	}
ac:
	if aa == Z {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
	goto d
ad:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cE
	ab = Fn3787(m, b+880, b+864)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	aX = float64(0)
	if ab != 0 {
		goto af
	}
	aY = float64(1)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aY
	if ab != 0 {
		t = aX
		goto e
	}
	goto d
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	aV = float64(0)
	bl = base.B2i32(base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(D))
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(D) {
		goto ah
	}
	aW = aV
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aW
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(D) {
		goto d
	}
	t = aV
	goto e
ah:
	aW = float64(1)
	goto ai
af:
	aY = aX
	goto ag
u:
	bn = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	t = float64(1)
	goto e
aa:
	aZ = float64(1)
	goto ab
E:
	dI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dJ
	goto p
F:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	bC = *(*int32)(unsafe.Add(a, uint32(bA+bB+w*24)+8))
	a1 = t
	af = bC + 8
	E = q
	y = w
	F = by
	goto G
aj:
	Fn3694(m, 42, 85048)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aH
	goto k
I:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bH&4 == 0 {
		goto b
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aG == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bI)
	goto K
J:
	if j&4398046511104 != 0 {
		ai = b + 3232
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
f:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cY
	B = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	o = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bO = Fn3786(m, b+720, 88000, 3)
	a = m.M
	if bO != 0 {
		goto b
	}
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1112)))
	u = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if I == 72 {
		goto ak
	}
	if I != 7 {
		goto al
	}
	eI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if E != base.I32_trunc_sat_f64_u(eI) {
		goto c
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+6)))
	if y != bP {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bQ != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(B) != bR {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if bS&1 != 0 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c1
	n = b + 1072
	bT = m.G0
	c = bT - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	eJ = *(*float64)(unsafe.Add(a, uint32(b+656)))
	ak = aj + base.I32_trunc_sat_f64_u(eJ)
	bU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = aj + bU
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+6)))
	if bV != 0 {
		goto am
	}
	al = J + h*20
	a4 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if s != 58 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	Fn3784(m, c+32, c)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = c3
v:
	m.G0 = c + 48
ao:
	if cZ != 1 {
		goto ap
	}
	if ah == 72 {
		goto aq
	}
	if ah != 0 {
		goto ar
	}
	Fn3694(m, 42, 85048)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if aI == 0 {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cX
	bN = Fn3680(m, b+736)
	a = m.M
	if bN == 0 {
		goto b
	}
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = T
	goto ao
g:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	S = dj
	T = eN
	goto m
c:
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	Fn2471(m, b+3232, b+640, b+624)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto g
al:
	if I&-129 != 67 {
		goto c
	}
	if B != 1 {
		goto c
	}
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	Fn1679(m, b+3232, b+608, b+592)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto g
ak:
	if B != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(o)
as:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(o, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	eL = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = base.I32_trunc_sat_f64_u(eL)
	K = f + ao
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bW) <= uint32(i) {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bX) <= uint32(i) {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bY+i<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto at
	}
	S = 1
	T = base.F64_reinterpret_i64(k)
	goto m
am:
	am = h << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(J+h+am&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c4
	eK = *(*float64)(unsafe.Add(a, uint32(J+am+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = eK
	goto v
an:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(n))) = a4
	goto v
w:
	if base.F64_gt(o, float64(0)) != 0 {
		goto au
	}
	an = 0
av:
	i = an
	goto as
au:
	an = -1
	goto av
x:
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = da
	Fn2471(m, b+3232, b+704, b+688)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(ao)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c6
	Fn2157(m, b+3232, b+672, i)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto g
at:
	if k&4398046511104 == 0 {
		goto aw
	}
	ap = b + 3232
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	R = c5
	a5 = eM
ax:
	if base.I32_wrap_i64(R) != 0 {
		S = R
		T = a5
		goto m
	}
	goto h
aw:
	R = int64(uint64(k)>>43) & 255
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ax
ap:
	if aF&4294967295 == 0 {
		goto aj
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	Fn1764(m, b+3232, b+576, b+560, b+544)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dH
	goto b
ar:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dz
	Fn1764(m, b+3232, b+464, b+448, b+432)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
aq:
	if base.F64_gt(u, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto y
	}
	z = base.I32_trunc_sat_f64_u(u)
ay:
	if 2147483646 < uint32(z) {
		goto z
	}
	if base.F64_ne(u, base.F64_convert_i32_u(z)) != 0 {
		goto z
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dl
	Fn3771(m, base.I32_trunc_sat_f64_u(eH), z, b+480)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dn
	goto b
y:
	if base.F64_gt(u, float64(0)) != 0 {
		goto az
	}
	aq = 0
aA:
	z = aq
	goto ay
az:
	aq = -1
	goto aA
z:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dt
	Fn1764(m, b+1056, b+528, b+512, b+496)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
V:
	Fn3694(m, 42, 85048)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = U
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	V = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(L) & 255
	if 1 < uint32((L+-1)&255) {
		goto aB
	}
	a6 = float64(0)
	if base.F64_gt(V, a6)|base.F64_lt(V, a6) == 1 {
		W = U
		goto s
	}
A:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	Fn433(m, b+3232, l1, b+288, b+272, b+256)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	Fn1106(m, l0, l1, b+240, b+224, b+208)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto Z
aB:
	if L&255 == 0 {
		goto A
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dZ
	cf = Fn3680(m, b+304)
	a = m.M
	if cf != 0 {
		W = U
		goto s
	}
	goto A
N:
	if N&255 == 0 {
		C = 0
		a9 = v
		goto T
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ed
	ci = Fn3680(m, b+192)
	a = m.M
	O = base.B2i32(ci == 0)
	goto O
P:
	a8 = v
	goto Q
R:
	aM = aL
	goto S
t:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eh
	Fn409(m, b+3232, l1, b+160)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto l
U:
	if C == 0 {
		goto l
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ef
	cj = Fn3680(m, b+176)
	a = m.M
	if cj == 0 {
		goto l
	}
	goto t
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		at = 0
		goto aC
	}
	bc = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bc)), p)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aD
	}
	bd = X
aE:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
aC:
	au = at
	goto Y
aD:
	bd = base.F64_add(X, bc)
	goto aE
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1427(m, b+1728)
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
	Fn3692(m, b+8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[22])) = bt + -1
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
	Fn3694(m, 42, 85048)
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
	Fn3694(m, 42, 85048)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
J:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = c9 + -1
	fd = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fd
	fe = *(*int64)(unsafe.Add(a, _consts[24]))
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
	Fn3768(m, E, bm, b+936)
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
	Fn1935(m, b+1712, b+920, b+904, b+888, b+872, b+856)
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
	Fn3806(m, b+1104, b+840, 85888, 1100096)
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
	Fn3806(m, b+1568, b+760, 88560, 1100168)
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
	Fn2464(m, b+1600, b+744, b+728, b+712)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
n:
	du = *(*int32)(unsafe.Add(a, _consts[22]))
	bs = k
	bt = du
	goto k
S:
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = au + -1
	bV = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[24]))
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
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if a1 != 0 {
		goto S
	}
	cw = 0
	a2 = au + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = a2
	cx = *(*int32)(unsafe.Add(a, _consts[25]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	av = *(*int32)(unsafe.Add(a, _consts[25]))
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
	*(*int32)(unsafe.Add(a, _consts[25])) = B
	a4 = B
W:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[26]))
	a5 = Fn1423(m, cA, a4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = a5
	if a5 != 0 {
		goto aa
	}
	Fn2089(m)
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
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1700)) = cp
	cq = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	as = *(*int32)(unsafe.Add(a, _consts[25]))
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
	*(*int32)(unsafe.Add(a, _consts[25])) = A
	aW = A
ab:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = Fn1423(m, ct, aW*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = aX
	if aX != 0 {
		goto af
	}
	Fn2089(m)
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
	cn = Fn3680(m, b+1032)
	a = m.M
	if cn != 0 {
		goto j
	}
	goto d
r:
	cv = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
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
	cC = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cB = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn2465(m, b+1664, b+648)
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
	Fn1559(m, b+1408, b+408, 85864, b+392, 1099880, 1)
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
	Fn2464(m, b+1376, b+376, b+360, b+344)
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
	Fn3806(m, b+1328, b+328, 85864, 1099952)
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
	cG = Fn3800(m, b+632, b+616)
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
	Fn1679(m, b+1440, b+488, b+472)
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
	Fn2471(m, b+1616, b+456, b+440)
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
		Fn3675(m, o, t)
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
	Fn2157(m, b+1472, b+424, s)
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
	Fn2471(m, b+1424, b+520, b+504)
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
	Fn3694(m, 42, 85048)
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
	cS = Fn3680(m, b+312)
	a = m.M
	if cS == 0 {
		goto v
	}
	goto u
w:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = c6 + -2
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
	Fn1764(m, b+1584, b+136, b+120, b+104)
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
	Fn3806(m, b+1536, b+88, 229192, 1669544)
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
	Fn2469(m, b+1600, b+72, b+56, b+40, b+24)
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
	Fn3771(m, base.I32_trunc_sat_f64_u(dX), U, b+248)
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
	Fn3768(m, C, bg, b+232)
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
	Fn1935(m, b+1600, b+216, b+200, b+184, b+168, b+152)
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
	Fn1764(m, b+1568, b+296, b+280, b+264)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ay
az:
	cX = Fn3696(m, bd, bc)
	a = m.M
	X = cX
	goto aA
aB:
	c0 = Fn3696(m, bf, be)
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
	Fn3806(m, b+1536, b+1016, 229192, 1669616)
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
	Fn2469(m, b+1712, b+1000, b+984, b+968, b+952)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto P
L:
	dd = Fn3696(m, bj, bi)
	a = m.M
	ab = dd
	goto M
N:
	dg = Fn3696(m, bl, bk)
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
	Fn3806(m, b+1520, b+824, 88560, 1669688)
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
	Fn2464(m, b+1072, b+808, b+792, b+776)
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
	Fn3768(m, G, bq, b+696)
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
	Fn1774(m, b+1600, b+680, b+664)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto n
aF:
	dq = Fn3696(m, bp, bo)
	a = m.M
	G = dq
	goto aG
z:
	dz = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn1559(m, b+1632, b+552, 352, b+536, 1100024, 1)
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
	Fn1677(m, b+1200, b+600, b+584, b+568)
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
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1427(m, b+2624)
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
	as = Fn3786(m, b+1552, 149784, 3)
	a = m.M
	if as != 0 {
		at = as
		goto H
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hj
	eh = Fn3786(m, b+1536, 149768, 8)
	a = m.M
	at = eh
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(at)
	goto c
I:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aP
	aQ = 4684383528232681472
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aQ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aP
	dm = Fn3787(m, b+1584, b+1568)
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
	dl = Fn3786(m, b+1952, 149728, 4)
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
	dk = Fn3680(m, b+1968)
	a = m.M
	if dk != 0 {
		goto b
	}
	goto i
K:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aN
	aO = 4684384077988495360
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aO
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aN
	di = Fn3787(m, b+1632, b+1616)
	a = m.M
	if di == 0 {
		goto b
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fF
	dj = Fn3786(m, b+1600, 149904, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dj)
	goto c
j:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fv
	ai = Fn3786(m, b+1680, 148928, 4)
	a = m.M
	if ai != 0 {
		aj = ai
		goto L
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fx
	dg = Fn3786(m, b+1664, 149896, 4)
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
	dh = Fn3786(m, b+1648, 149712, 8)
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
	df = Fn3680(m, b+1696)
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
	ag = Fn3786(m, b+1904, 149808, 4)
	a = m.M
	if ag != 0 {
		ah = ag
		goto P
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e9
	c5 = Fn3786(m, b+1888, 149816, 8)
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
	c6 = Fn3786(m, b+1872, 149832, 7)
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
	c7 = Fn3786(m, b+1856, 149848, 4)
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
	c8 = Fn3786(m, b+1840, 149856, 4)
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
	c9 = Fn3786(m, b+1824, 121968, 5)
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
	da = Fn3786(m, b+1808, 149864, 8)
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
	db = Fn3786(m, b+1792, 149880, 8)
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
	dc = Fn3786(m, b+1776, 99032, 5)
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
	dd = Fn3786(m, b+1760, 99048, 6)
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
	de = Fn3786(m, b+1744, 149768, 8)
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
	ae = Fn3786(m, b+1424, 149624, 2)
	a = m.M
	if ae != 0 {
		af = ae
		goto Z
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e1
	c2 = Fn3786(m, b+1408, 99032, 5)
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
	c3 = Fn3786(m, b+1392, 99048, 6)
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
	c4 = Fn3786(m, b+1376, 149768, 8)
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
	aL = 4684384902622216192
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aL
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aK
	c1 = Fn3787(m, b+2000, b+1984)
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
	aG = 4684357139953614848
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aG
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aF
	cX = Fn3787(m, b+1936, b+1920)
	a = m.M
	if cX != 0 {
		goto O
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aH
	aI = 4684384627744309248
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aI
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	cY = Fn3787(m, b+1728, b+1712)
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
	ay = 4684381329209425920
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ay
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ax
	cI = Fn3787(m, b+1520, b+1504)
	a = m.M
	if cI != 0 {
		goto k
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = az
	aA = 4684381878965239808
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aA
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = az
	cJ = Fn3787(m, b+1488, b+1472)
	a = m.M
	if cJ != 0 {
		goto k
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aB
	aC = 4684382428721053696
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aC
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	cK = Fn3787(m, b+1456, b+1440)
	a = m.M
	if cK != 0 {
		goto k
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aD
	aE = 4684382978476867584
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aE
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aD
	cL = Fn3787(m, b+1360, b+1344)
	a = m.M
	if cL == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eD
	Z = Fn3786(m, b+1328, 149792, 7)
	a = m.M
	if Z != 0 {
		aa = Z
		goto ak
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eF
	cM = Fn3786(m, b+1312, 149696, 8)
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
	cN = Fn3786(m, b+1296, 149632, 5)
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
	cO = Fn3786(m, b+1280, 149664, 5)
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
	cP = Fn3786(m, b+1264, 149648, 5)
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
	cQ = Fn3786(m, b+1248, 99032, 5)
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
	cR = Fn3786(m, b+1232, 99048, 6)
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
	cS = Fn3786(m, b+1216, 149768, 8)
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
	aw = 4684381054331518976
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aw
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = av
	cB = Fn3787(m, b+1200, b+1184)
	a = m.M
	if cB == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = el
	W = Fn3786(m, b+1168, 149752, 2)
	a = m.M
	if W != 0 {
		X = W
		goto at
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = en
	cC = Fn3786(m, b+1152, 149760, 2)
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
	cD = Fn3786(m, b+1136, 99032, 5)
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
	cE = Fn3786(m, b+1120, 99048, 6)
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
	cF = Fn3786(m, b+1104, 149768, 8)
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
	eg = Fn3786(m, b+512, 149984, 6)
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
	bG = 4684383528232681472
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	ef = Fn3787(m, b+608, b+592)
	a = m.M
	if ef != 0 {
		goto f
	}
	goto a
aA:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bB
	bC = 4684390400180355072
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bC
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bB
	d9 = Fn3787(m, b+1088, b+1072)
	a = m.M
	if d9 == 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = j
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
	d6 = Fn3786(m, b+864, 149736, 9)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = p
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
	bx = 4684384077988495360
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bx
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	d2 = Fn3787(m, b+640, b+624)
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
	d1 = Fn3787(m, b+672, b+656)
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
	bh = 4684386551889657856
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bh
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	dO = Fn3787(m, b+576, b+560)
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
	bf = 4684386826767564800
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bf
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	dL = Fn3787(m, b+544, b+528)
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
	a9 = 4684385727255937024
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = a9
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	dG = Fn3787(m, b+496, b+480)
	a = m.M
	if dG != 0 {
		goto d
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ba
	bb = 4684385452378030080
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bb
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	dH = Fn3787(m, b+464, b+448)
	a = m.M
	if dH != 0 {
		goto d
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bc
	bd = 4684381054331518976
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bd
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	dI = Fn3787(m, b+432, b+416)
	a = m.M
	if dI != 0 {
		goto d
	}
	goto a
a2:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a3
	a4 = 4684392874081517568
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a4
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	dC = Fn3787(m, b+400, b+384)
	a = m.M
	if dC != 0 {
		goto a4
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a5
	a6 = 4684393148959424512
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a6
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	dD = Fn3787(m, b+368, b+352)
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
	Fn2472(m, b+2048, b+336, b+320)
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
	dF = Fn3804(m, b+304, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dF)
	goto c
a1:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aR
	aS = 4684391224814075904
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aS
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	dq = Fn3787(m, b+272, b+256)
	a = m.M
	if dq != 0 {
		goto e
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aT
	aU = 4684391499691982848
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aU
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	dr = Fn3787(m, b+240, b+224)
	a = m.M
	if dr != 0 {
		goto e
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aV
	aW = 4684391774569889792
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aW
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	ds = Fn3787(m, b+208, b+192)
	a = m.M
	if ds != 0 {
		goto e
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aX
	aY = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aY
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	dt = Fn3787(m, b+176, b+160)
	a = m.M
	if dt != 0 {
		goto e
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aZ
	a0 = 4684392324325703680
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a0
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	du = Fn3787(m, b+144, b+128)
	a = m.M
	if du != 0 {
		goto e
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a1
	a2 = 4684392599203610624
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a2
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	dv = Fn3787(m, b+112, b+96)
	a = m.M
	if dv == 0 {
		goto a
	}
e:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	dw = Fn3786(m, b+80, 149920, 2)
	a = m.M
	if dw != 0 {
		o = float64(0)
		goto a5
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	dx = Fn3786(m, b+64, 149928, 2)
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
	dy = Fn3786(m, b+48, 149936, 2)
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
	dz = Fn3786(m, b+32, 149944, 2)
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
	dA = Fn3786(m, b+16, 149952, 2)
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
	dB = Fn3786(m, b, 149960, 2)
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
	bl = 4684381329209425920
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bl
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	dU = Fn3787(m, b+800, b+784)
	a = m.M
	if dU != 0 {
		goto d
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	bn = 4684382428721053696
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	dV = Fn3787(m, b+768, b+752)
	a = m.M
	if dV != 0 {
		goto d
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bo
	bp = 4684381878965239808
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bp
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	dW = Fn3787(m, b+736, b+720)
	a = m.M
	if dW != 0 {
		goto d
	}
	goto a
aR:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	bj = 4684390675058262016
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bj
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	dT = Fn3787(m, b+704, b+688)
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
	br = 4684357139953614848
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = br
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	dZ = Fn3787(m, b+960, b+944)
	a = m.M
	if dZ != 0 {
		goto aG
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bs
	bt = 4684384627744309248
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bt
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	d0 = Fn3787(m, b+912, b+896)
	a = m.M
	if d0 == 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = i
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
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gN
	d3 = Fn3680(m, b+928)
	a = m.M
	if d3 != 0 {
		U = p
		R = l
		goto u
	}
	goto n
aF:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gP
	d5 = Fn3680(m, b+880)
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
	d8 = Fn3804(m, b+832, b+816)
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
	d7 = Fn3680(m, b+848)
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
	eb = Fn3786(m, b+1040, 149736, 9)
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
	ec = Fn3786(m, b+1024, 149728, 4)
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
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g1
	ea = Fn3680(m, b+1056)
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
	ee = Fn3804(m, b+992, b+976)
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
	ed = Fn3680(m, b+1008)
	a = m.M
	if ed != 0 {
		goto r
	}
	goto l
ax:
	ct = float64(0)
	goto ay
}
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn1427(m, b+1152)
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
	af = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[29])))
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
	Fn3723(m, g)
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
	ag = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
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
	Fn3723(m, h)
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
	ah = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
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
	Fn3723(m, i)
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
	ai = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[32])))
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
	Fn3723(m, d)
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
	aj = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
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
	Fn3723(m, d)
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
	ak = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[34])))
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
	Fn3723(m, d)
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
	al = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[35])))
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
	Fn3723(m, d)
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
	am = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[36])))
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
	Fn3723(m, d)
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
	an = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[37])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[38])))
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
	Fn3723(m, j)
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
	ap = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[39])))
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
	Fn3723(m, d)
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
	aq = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[40])))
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
	Fn3723(m, k)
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
	ar = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[41])))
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
	Fn3723(m, l)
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
	as = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[42])))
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
	Fn3723(m, d)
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
	at = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[43])))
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
	Fn3723(m, d)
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
	au = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[44])))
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
	Fn3723(m, d)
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
	av = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[45])))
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
	Fn3723(m, n)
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
	aw = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[46])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[47])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[48])))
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
	Fn3723(m, o)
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
	az = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[49])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[50])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[51])))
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
	Fn3723(m, p)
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
	aC = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[52])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[53])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[54])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[55])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[56])))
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
	Fn3723(m, q)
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
	aH = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[57])))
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
	Fn3723(m, d)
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
	aI = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[58])))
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
	Fn3723(m, d)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[59])))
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
	Fn3723(m, d)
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
	aK = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[60])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[61])))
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
	Fn3723(m, r)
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
	Fn3694(m, 42, 85048)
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
	Fn1559(m, b+3248, b+1104, 86328, b+1088, 1365488, 1)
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
	Fn1559(m, b+3248, b+1072, 87736, b+1056, 1365560, 1)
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
	Fn1559(m, b+3248, b+1040, 157384, b+1024, 1365632, 1)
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
	Fn1559(m, b+3248, b+1008, 86568, b+992, 1365704, 1)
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
	Fn1559(m, b+3248, b+976, 147208, b+960, 1365776, 1)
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
	Fn1559(m, b+3248, b+944, 5712, b+928, 1365848, 1)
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
	Fn1559(m, b+3248, b+912, 146088, b+896, 1365920, 1)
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
	Fn1559(m, b+3248, b+880, 149136, b+864, 1365992, 1)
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
	Fn1559(m, b+3248, b+848, 46744, b+832, 1366064, 1)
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
	Fn1559(m, b+3248, b+816, 88000, b+800, 1366136, 1)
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
	Fn1559(m, b+3248, b+784, 149120, b+768, 1366208, 1)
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
	Fn1559(m, b+3248, b+752, 150192, b+736, 1366280, 1)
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
	Fn1559(m, b+3248, b+720, 159616, b+704, 1366352, 1)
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
	Fn1559(m, b+3248, b+688, 147224, b+672, 1366424, 1)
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
	Fn1559(m, b+3248, b+656, 149152, b+640, 1366496, 1)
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
	Fn1559(m, b+3248, b+624, 159640, b+608, 1366568, 1)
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
	Fn1559(m, b+3248, b+592, 123240, b+576, 1366640, 1)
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
	Fn1559(m, b+3248, b+560, 48512, b+544, 1366712, 1)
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
	Fn1559(m, b+3248, b+528, 148856, b+512, 1366784, 1)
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
	Fn1559(m, b+3248, b+496, 148912, b+480, 1366856, 1)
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
	Fn1559(m, b+3248, b+464, 148216, b+448, 1366928, 1)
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
	Fn1559(m, b+3248, b+432, 148232, b+416, 1367000, 1)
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
	Fn1559(m, b+3248, b+400, 147936, b+384, 1367072, 1)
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
	Fn1559(m, b+3248, b+368, 159568, b+352, 1367144, 1)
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
	Fn1559(m, b+3248, b+336, 159592, b+320, 1367216, 1)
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
	Fn1559(m, b+3248, b+304, 159736, b+288, 1367288, 1)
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
	Fn1559(m, b+3248, b+272, 159760, b+256, 1367360, 1)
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
	Fn1559(m, b+3248, b+240, 88368, b+224, 1367432, 1)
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
	Fn1559(m, b+3248, b+208, 145496, b+192, 1367504, 1)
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
	Fn1559(m, b+3248, b+176, 88432, b+160, 1367576, 1)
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
	Fn1559(m, b+3248, b+144, 88496, b+128, 1367648, 1)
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
	Fn1559(m, b+3248, b+112, 159784, b+96, 1367720, 1)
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
	Fn1559(m, b+3248, b+80, 159544, b+64, 1367792, 1)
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
	Fn1870(m, b+3248, b)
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
	fj = Fn3680(m, b+32)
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
	fi = Fn3786(m, b+16, 26696, 8)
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
	fh = Fn3680(m, b+48)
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
func Fn1236(m *base.Module, l0 int32) {
	a := m.M
	var fH, b, fI, fJ, fK, e, aN, aO, ax, B, fL, fM, fN, fO, c, fP int32
	var C, aP, aQ, fQ, aR, fR, aS, ay, fS, fT, aT, fU, d, z, fV, fW int32
	var fX, fY, f, aU, fZ, aV, aW, aX, aY, f0, aZ, D, f1, f2, a0, f3 int32
	var f4, f5, f6, a1, a2, az, E, f7, f8, f9, ga, o, gb, F, a3, a4 int32
	var gc, a5, gd, a6, a7, ge, G, a8, j, a9, gf, ba, bb, gg, bc, gh int32
	var bd, H, gi, gj, be, gk, gl, gm, gn, bf, bg, aA, I, gp, gq, gr int32
	var gs, p, gt, J, bh, bi, gu, bj, gv, bk, bl, gw, K, bm, bn, gx int32
	var bo, bp, gy, bq, gz, br, L, gA, gB, bs, gC, gD, gE, gF, bt, bu int32
	var aB, N, gG, gH, gI, gJ, q, gK, O, bv, bw, gL, bx, gM, by, bz int32
	var gN, P, bA, bB, gO, bC, bD, gP, bE, gQ, bF, Q, gR, gS, bG, gT int32
	var gU, gV, gW, bH, bI, aC, R, gX, gY, gZ, g0, r, g1, S, bJ, bK int32
	var g2, bL, g3, bM, bN, g4, T, bO, bP, g5, bQ, bR, bS, g6, bT, U int32
	var g7, g8, bU, g9, ha, hb, hc, bV, bW, aD, V, hd, he, hf, hg, s int32
	var hh, W, bX, bY, hi, bZ, hj, b0, b1, hk, X, b2, b3, hl, b4, b5 int32
	var hm, b6, hn, b7, Y, ho, hp, b8, hq, hr, hs, ht, b9, ca, aE, Z int32
	var hu, hv, hw, hx, t, hy, aa, cb, cc, hz, cd, hA, ce, cf, hB, ab int32
	var cg, ch, hC, ci, cj, hD, ck, hE, cl, ac, hF, hG, cm, hH, hI, hJ int32
	var hK, cn, co, aF, ad, hL, hM, hN, hO, u, hP, ae, cp, cq, hQ, cr int32
	var hR, cs, ct, hS, af, cu, cv, hT, cw, cx, hU, cy, hV, cz, ag, hW int32
	var hX, cA, hY, hZ, h0, h1, cB, cC, aG, ah, h2, h3, h4, h5, v, h6 int32
	var ai, cD, cE, h7, cF, h8, cG, cH, h9, aj, cI, cJ, ia, cK, cL, ib int32
	var cM, ic, cN, ak, id, ie, cO, ig, ih, ii, ij, cP, cQ, aH, al, ik int32
	var il, im, in, w, io, am, cR, cS, ip, cT, iq, cU, cV, ir, an, cW int32
	var cX, is, cY, cZ, it, c0, iu, c1, ao, iv, iw, c2, ix, iy, iz, iA int32
	var c3, c4, aI, ap, iB, iC, iD, iE, x, iF, aq, c5, c6, iG, c7, iH int32
	var c8, c9, iI, ar, da, db, iJ, dc, iK, iL, iM, iN, iO, iP, dd, de int32
	var iQ, df, iR, iS, iT, iU, A, aJ, iV, i, dg, iW, dh, aK, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, di, dj, i5, i6, i7, i8, dk, dl, i9, dm int32
	var ja, dn, do, jb, dp, jc, dq, jd, dr, je, ds, jf, jg, dt, jh, du int32
	var ji, jj, jk, dv, dw, aL, as, jl, jm, jn, jo, h, dx, jp, at, dy int32
	var dz, jq, dA, dB, dC, jr, dD, js, dE, jt, dF, ju, dG, jv, dH, jw int32
	var jx, jy, jz, jA, jB, jC, dI, jD, dJ, jE, dK, jF, dL, dM, dN, jG int32
	var dO, dP, dQ, jH, dR, dS, dT, jI, dU, jJ, dV, jK, dW, jL, dX, jM int32
	var dY, jN, dZ, jO, d0, jP, jQ, jR, jS, jT, jU int32
	var g, d1, d2, jV, d3, d4, jW, jX, jY, d5, d6, jZ, j0, d7, j1, j2 int64
	var j3, d8, d9, j4, j5, ea, j6, j7, j8, eb, ec, j9, ka, ed, kb, kc int64
	var kd, ee, ef, ke, kf, eg, kg, kh, ki, eh, ei, kj, kk, ej, kl, km int64
	var kn, ek, el, ko, kp, em, kq, kr, ks, en, eo, kt, ku, ep, kv, kw int64
	var kx, eq, er, ky, kz, es, kA, kB, kC, et, eu, kD, kE, ev, kF, kG int64
	var kH, ew, ex, au, kI, kJ, k, kK, kL, ey, av, kM, kN, ez, eA, l int64
	var eB, aw, kO, kP, eC, eD, n, eE, eF, kQ, kR, kS, kT, kU, eG, kV int64
	var eH, kW, kX, eI, eJ, kY, kZ, k0, k1, eK, y, eL, eM, eN, eO, k2 int64
	var k3, k4, k5, k6, k7, eP, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var eQ, eR, li, lj, lk, ll, eS, eT, eU, lm, ln, lo, eV, eW, eX, lp int64
	var lq, lr, aM, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, eY, lD int64
	var eZ, lE, e0, lF, e1, lG, lH, lI, e2, e3, lJ, lK, e4, e5, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l1, e6, l2 int64
	var e7, l3, e8, l4, e9, l5, fa, l6, fb, l7, fc, l8, fd, l9, ma, mb int64
	var mc, md, fe int64
	var me, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft float64
	var fu, fv, fw, fx, fy, fz, mf, mg, mh, fA, fB, fC, mi, mj, fD, fE float64
	var fF, fG, mk float64
	fH = m.G0
	b = fH - 6320
	m.G0 = b
	if 33030144 <= uint32(b+2224) {
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fI-(b+2224)) < 131073 {
		goto e
	}
	Fn1427(m, b+2224)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g
	fK = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[6]))))
	ax = aN * 12
	B = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	fL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	if uint32(fL) <= uint32(B) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7]))) = B + aO
	fM = *(*int32)(unsafe.Add(a, _consts[9]))
	fN = 37
	*(*uint8)(unsafe.Add(a, uint32(fM+int32(uint32(B)>>4)))) = uint8(fN)
	c = B
w:
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(fP+c))) = fK
	C = c + 32
	aP = 0
x:
	aQ = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = fQ + C
	*(*uint8)(unsafe.Add(a, uint32(aR+-16))) = uint8(aQ)
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(aR+-24))) = d1
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = fR + C
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(aS+-8))) = d1
	ay = aP + 2
	if 20 != ay {
		C = C + 32
		aP = ay
		goto x
	}
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = fT + c + ay<<4
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+16)) = uint8(fS)
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(fU+c)+4)) = 21
	d = e + c
	z = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4679893122744844288
	Fn3723(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4679894222256472064
	Fn3723(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4679895871523913728
	Fn3723(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4679896421279727616
	Fn3723(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4679896971035541504
	Fn3723(m, c)
	a = m.M
	fV = Fn1830(m)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(fV)
	d2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d2
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jV
	Fn3806(m, b+4272, b+1376, 84000, 1052216)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	me = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(d3)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = me
	if uint32(base.I32_wrap_i64(d3)) < 3 {
		goto y
	}
	Fn3723(m, c)
	a = m.M
y:
	fY = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = Fn3674(m, fY, 6)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = aU + fZ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aV))) = f + 4
	aW = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(aU)
	Fn3723(m, c)
	a = m.M
	aX = 0
	aY = Fn3674(m, aX, aW)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = aY + f0
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	ff = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ff
	Fn1511(m, b+2192, 2)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	D = e + base.I32_trunc_sat_f64_u(fg)
	f1 = 6
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(f1)
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = ff
	f2 = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(f2)
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if a0 != 0 {
		goto z
	}
	f3 = Fn3774(m, 94208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(f3)
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d4
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jY
	Fn2020(m, b+4272, b+1360, 1056536, b+1344)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
A:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f5-(b+4272)) < 131073 {
		goto f
	}
	Fn1427(m, b+4272)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[6]))))
	az = a1 * 12
	E = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	f7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	if uint32(f7) <= uint32(E) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7]))) = E + a2
	f8 = *(*int32)(unsafe.Add(a, _consts[9]))
	f9 = 37
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(E)>>4)))) = uint8(f9)
	o = E
C:
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gb+o))) = c
	F = o + 32
	a3 = 0
D:
	a4 = 0
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = gc + F
	*(*uint8)(unsafe.Add(a, uint32(a5+-16))) = uint8(a4)
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(a5+-24))) = d6
	gd = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = gd + F
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(a6+-8))) = d6
	a7 = a3 + 2
	if 2 != a7 {
		F = F + 32
		a3 = a7
		goto D
	}
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ge+o)+4)) = 2
	G = e + o
	*(*uint8)(unsafe.Add(a, uint32(G)+32)) = uint8(d5)
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = fg
	if uint32(base.I32_wrap_i64(d5)) < 3 {
		goto E
	}
	Fn3723(m, o)
	a = m.M
E:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	j = f + 3
	a9 = Fn3674(m, a8, 6)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + gf
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ba))) = j
	bb = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(a9)
	Fn3723(m, c)
	a = m.M
	gg = 0
	bc = Fn3674(m, gg, bb)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = bc + gh
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bd))) = f + 119
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fh = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fh
	Fn1511(m, b+4272, 2)
	a = m.M
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j0
	fi = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	H = e + base.I32_trunc_sat_f64_u(fi)
	gi = 6
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(gi)
	*(*float64)(unsafe.Add(a, uint32(H)+24)) = fh
	gj = 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(gj)
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if be != 0 {
		goto F
	}
	gk = Fn3774(m, 94264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(gk)
	d7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d7
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j3
	Fn2020(m, b+4272, b+1328, 1056608, b+1312)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
G:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gm-(b+4272)) < 131073 {
		goto g
	}
	Fn1427(m, b+4272)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
g:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[6]))))
	aA = bf * 12
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	gp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	if uint32(gp) <= uint32(I) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7]))) = I + bg
	gq = *(*int32)(unsafe.Add(a, _consts[9]))
	gr = 37
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(I)>>4)))) = uint8(gr)
	p = I
I:
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gt+p))) = c
	J = p + 32
	bh = 0
J:
	bi = 0
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = gu + J
	*(*uint8)(unsafe.Add(a, uint32(bj+-16))) = uint8(bi)
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(bj+-24))) = d9
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = gv + J
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(bk+-8))) = d9
	bl = bh + 2
	if 2 != bl {
		J = J + 32
		bh = bl
		goto J
	}
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gw+p)+4)) = 2
	K = e + p
	*(*uint8)(unsafe.Add(a, uint32(K)+32)) = uint8(d8)
	*(*float64)(unsafe.Add(a, uint32(K)+24)) = fi
	if uint32(base.I32_wrap_i64(d8)) < 3 {
		goto K
	}
	Fn3723(m, p)
	a = m.M
K:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	bn = Fn3674(m, bm, 6)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = bn + gx
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bo))) = j
	bp = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bp)
	fj = base.F64_convert_i32_u(bn)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fj
	Fn3723(m, c)
	a = m.M
	gy = 0
	bq = Fn3674(m, gy, bp)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	br = bq + gz
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(br))) = f + 120
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fk = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fk
	Fn1511(m, b+4272, 2)
	a = m.M
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j5
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	L = e + base.I32_trunc_sat_f64_u(fl)
	gA = 6
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(gA)
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = fk
	gB = 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(gB)
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if bs != 0 {
		goto L
	}
	gC = Fn3774(m, 95224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(gC)
	ea = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ea
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j8
	Fn2020(m, b+4272, b+1296, 1057688, b+1280)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
M:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gE-(b+4272)) < 131073 {
		goto h
	}
	Fn1427(m, b+4272)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
h:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[6]))))
	aB = bt * 12
	N = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7])))
	gG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[8])))
	if uint32(gG) <= uint32(N) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7]))) = N + bu
	gH = *(*int32)(unsafe.Add(a, _consts[9]))
	gI = 37
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(N)>>4)))) = uint8(gI)
	q = N
O:
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gK+q))) = c
	O = q + 32
	bv = 0
P:
	bw = 0
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = gL + O
	*(*uint8)(unsafe.Add(a, uint32(bx+-16))) = uint8(bw)
	ec = 0
	*(*int64)(unsafe.Add(a, uint32(bx+-24))) = ec
	gM = *(*int32)(unsafe.Add(a, _consts[1]))
	by = gM + O
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(by+-8))) = ec
	bz = bv + 2
	if 2 != bz {
		O = O + 32
		bv = bz
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gN+q)+4)) = 2
	P = e + q
	*(*uint8)(unsafe.Add(a, uint32(P)+32)) = uint8(eb)
	*(*float64)(unsafe.Add(a, uint32(P)+24)) = fl
	if uint32(base.I32_wrap_i64(eb)) < 3 {
		goto Q
	}
	Fn3723(m, q)
	a = m.M
Q:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	bB = Fn3674(m, bA, 6)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = bB + gO
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bC))) = j
	bD = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(bB)
	Fn3723(m, c)
	a = m.M
	gP = 0
	bE = Fn3674(m, gP, bD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = bE + gQ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bF))) = f + 141
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fm = base.F64_convert_i32_u(bE)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fm
	Fn1511(m, b+4272, 2)
	a = m.M
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ka
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	Q = e + base.I32_trunc_sat_f64_u(fn)
	gR = 6
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(gR)
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = fm
	gS = 1
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(gS)
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	if bG != 0 {
		goto R
	}
	gT = Fn3774(m, 95288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(gT)
	ed = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ed
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kd
	Fn2020(m, b+4272, b+1264, 1057760, b+1248)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
S:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gV-(b+4272)) < 131073 {
		goto i
	}
	Fn1427(m, b+4272)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
i:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[6]))))
	aC = bH * 12
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	gX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[8])))
	if uint32(gX) <= uint32(R) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7]))) = R + bI
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	gZ = 37
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(R)>>4)))) = uint8(gZ)
	r = R
U:
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g1+r))) = c
	S = r + 32
	bJ = 0
V:
	bK = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = g2 + S
	*(*uint8)(unsafe.Add(a, uint32(bL+-16))) = uint8(bK)
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(bL+-24))) = ef
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = g3 + S
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(bM+-8))) = ef
	bN = bJ + 2
	if 2 != bN {
		S = S + 32
		bJ = bN
		goto V
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g4+r)+4)) = 2
	T = e + r
	*(*uint8)(unsafe.Add(a, uint32(T)+32)) = uint8(ee)
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = fn
	if uint32(base.I32_wrap_i64(ee)) < 3 {
		goto W
	}
	Fn3723(m, r)
	a = m.M
W:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	bP = Fn3674(m, bO, 6)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = bP + g5
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(bP)
	bR = 0
	bS = Fn3674(m, bR, 6)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + g6
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = f + 142
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fo = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fo
	Fn1511(m, b+4272, 2)
	a = m.M
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kf
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	U = e + base.I32_trunc_sat_f64_u(fp)
	g7 = 6
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(g7)
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = fo
	g8 = 1
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(g8)
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if bU != 0 {
		goto X
	}
	g9 = Fn3774(m, 96184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(g9)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eg
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ki
	Fn2020(m, b+4272, b+1232, 1058192, b+1216)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
Y:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto j
	}
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hb-(b+4272)) < 131073 {
		goto j
	}
	Fn1427(m, b+4272)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
j:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[6]))))
	aD = bV * 12
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	hd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[8])))
	if uint32(hd) <= uint32(V) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7]))) = V + bW
	he = *(*int32)(unsafe.Add(a, _consts[9]))
	hf = 37
	*(*uint8)(unsafe.Add(a, uint32(he+int32(uint32(V)>>4)))) = uint8(hf)
	s = V
aa:
	hh = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hh+s))) = c
	W = s + 32
	bX = 0
ab:
	bY = 0
	hi = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = hi + W
	*(*uint8)(unsafe.Add(a, uint32(bZ+-16))) = uint8(bY)
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(bZ+-24))) = ei
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = hj + W
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b0+-8))) = ei
	b1 = bX + 2
	if 2 != b1 {
		W = W + 32
		bX = b1
		goto ab
	}
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hk+s)+4)) = 2
	X = e + s
	*(*uint8)(unsafe.Add(a, uint32(X)+32)) = uint8(eh)
	*(*float64)(unsafe.Add(a, uint32(X)+24)) = fp
	if uint32(base.I32_wrap_i64(eh)) < 3 {
		goto ac
	}
	Fn3723(m, s)
	a = m.M
ac:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	b3 = Fn3674(m, b2, 6)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = b3 + hl
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b4))) = j
	b5 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(b3)
	Fn3723(m, c)
	a = m.M
	hm = 0
	b6 = Fn3674(m, hm, b5)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = b6 + hn
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b7))) = f + 168
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fq = base.F64_convert_i32_u(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fq
	Fn1511(m, b+4272, 2)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kk
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	Y = e + base.I32_trunc_sat_f64_u(fr)
	ho = 6
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(ho)
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = fq
	hp = 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(hp)
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	if b8 != 0 {
		goto ad
	}
	hq = Fn3774(m, 96248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(hq)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ej
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kn
	Fn2020(m, b+4272, b+1200, 1058264, b+1184)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
ae:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto k
	}
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hs-(b+4272)) < 131073 {
		goto k
	}
	Fn1427(m, b+4272)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
k:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[6]))))
	aE = b9 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	hu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	if uint32(hu) <= uint32(Z) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7]))) = Z + ca
	hv = *(*int32)(unsafe.Add(a, _consts[9]))
	hw = 37
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(Z)>>4)))) = uint8(hw)
	t = Z
ag:
	hy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hy+t))) = c
	aa = t + 32
	cb = 0
ah:
	cc = 0
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = hz + aa
	*(*uint8)(unsafe.Add(a, uint32(cd+-16))) = uint8(cc)
	el = 0
	*(*int64)(unsafe.Add(a, uint32(cd+-24))) = el
	hA = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = hA + aa
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(ce+-8))) = el
	cf = cb + 2
	if 2 != cf {
		aa = aa + 32
		cb = cf
		goto ah
	}
	hB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hB+t)+4)) = 2
	ab = e + t
	*(*uint8)(unsafe.Add(a, uint32(ab)+32)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(ab)+24)) = fr
	if uint32(base.I32_wrap_i64(ek)) < 3 {
		goto ai
	}
	Fn3723(m, t)
	a = m.M
ai:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	ch = Fn3674(m, cg, 6)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = ch + hC
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ci))) = j
	cj = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(cj)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = base.F64_convert_i32_u(ch)
	Fn3723(m, c)
	a = m.M
	hD = 0
	ck = Fn3674(m, hD, cj)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = ck + hE
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cl))) = f + 169
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fs = base.F64_convert_i32_u(ck)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fs
	Fn1511(m, b+4272, 2)
	a = m.M
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kp
	ft = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	ac = e + base.I32_trunc_sat_f64_u(ft)
	hF = 6
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(hF)
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = fs
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(hG)
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if cm != 0 {
		goto aj
	}
	hH = Fn3774(m, 101112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(hH)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = em
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ks
	Fn2020(m, b+4272, b+1168, 1059128, b+1152)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
ak:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hJ-(b+4272)) < 131073 {
		goto l
	}
	Fn1427(m, b+4272)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
l:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[6]))))
	aF = cn * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	hL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	if uint32(hL) <= uint32(ad) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7]))) = ad + co
	hM = *(*int32)(unsafe.Add(a, _consts[9]))
	hN = 37
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(ad)>>4)))) = uint8(hN)
	u = ad
am:
	hP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hP+u))) = c
	ae = u + 32
	cp = 0
an:
	cq = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = hQ + ae
	*(*uint8)(unsafe.Add(a, uint32(cr+-16))) = uint8(cq)
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(cr+-24))) = eo
	hR = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = hR + ae
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cq)
	*(*int64)(unsafe.Add(a, uint32(cs+-8))) = eo
	ct = cp + 2
	if 2 != ct {
		ae = ae + 32
		cp = ct
		goto an
	}
	hS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hS+u)+4)) = 2
	af = e + u
	*(*uint8)(unsafe.Add(a, uint32(af)+32)) = uint8(en)
	*(*float64)(unsafe.Add(a, uint32(af)+24)) = ft
	if uint32(base.I32_wrap_i64(en)) < 3 {
		goto ao
	}
	Fn3723(m, u)
	a = m.M
ao:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	cv = Fn3674(m, cu, 6)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = cv + hT
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(cw))) = j
	cx = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(cx)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(cv)
	Fn3723(m, c)
	a = m.M
	hU = 0
	cy = Fn3674(m, hU, cx)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	cz = cy + hV
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cz))) = f + 192
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fu = base.F64_convert_i32_u(cy)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fu
	Fn1511(m, b+4272, 2)
	a = m.M
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ku
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	ag = e + base.I32_trunc_sat_f64_u(fv)
	hW = 6
	*(*uint8)(unsafe.Add(a, uint32(ag)+16)) = uint8(hW)
	*(*float64)(unsafe.Add(a, uint32(ag)+24)) = fu
	hX = 1
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(hX)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if cA != 0 {
		goto ap
	}
	hY = Fn3774(m, 101176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(hY)
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ep
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kx
	Fn2020(m, b+4272, b+1136, 1059200, b+1120)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
aq:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto m
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h0-(b+4272)) < 131073 {
		goto m
	}
	Fn1427(m, b+4272)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
m:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB<<1)+uint32(_consts[6]))))
	aG = cB * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	if uint32(h2) <= uint32(ah) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7]))) = ah + cC
	h3 = *(*int32)(unsafe.Add(a, _consts[9]))
	h4 = 37
	*(*uint8)(unsafe.Add(a, uint32(h3+int32(uint32(ah)>>4)))) = uint8(h4)
	v = ah
as:
	h6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h6+v))) = c
	ai = v + 32
	cD = 0
at:
	cE = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = h7 + ai
	*(*uint8)(unsafe.Add(a, uint32(cF+-16))) = uint8(cE)
	er = 0
	*(*int64)(unsafe.Add(a, uint32(cF+-24))) = er
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = h8 + ai
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cE)
	*(*int64)(unsafe.Add(a, uint32(cG+-8))) = er
	cH = cD + 2
	if 2 != cH {
		ai = ai + 32
		cD = cH
		goto at
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h9+v)+4)) = 2
	aj = e + v
	*(*uint8)(unsafe.Add(a, uint32(aj)+32)) = uint8(eq)
	*(*float64)(unsafe.Add(a, uint32(aj)+24)) = fv
	if uint32(base.I32_wrap_i64(eq)) < 3 {
		goto au
	}
	Fn3723(m, v)
	a = m.M
au:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	cJ = Fn3674(m, cI, 6)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = cJ + ia
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cK))) = j
	cL = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(cL)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(cJ)
	Fn3723(m, c)
	a = m.M
	ib = 0
	cM = Fn3674(m, ib, cL)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = cM + ic
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cN))) = f + 193
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fw = base.F64_convert_i32_u(cM)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fw
	Fn1511(m, b+4272, 2)
	a = m.M
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kz
	fx = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	ak = e + base.I32_trunc_sat_f64_u(fx)
	id = 6
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(id)
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = fw
	ie = 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(ie)
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	if cO != 0 {
		goto av
	}
	ig = Fn3774(m, 205272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ig)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = es
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kC
	Fn2020(m, b+4272, b+1104, 1079720, b+1088)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
aw:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ii-(b+4272)) < 131073 {
		goto n
	}
	Fn1427(m, b+4272)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
n:
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[6]))))
	aH = cP * 12
	al = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	ik = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	if uint32(ik) <= uint32(al) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7]))) = al + cQ
	il = *(*int32)(unsafe.Add(a, _consts[9]))
	im = 37
	*(*uint8)(unsafe.Add(a, uint32(il+int32(uint32(al)>>4)))) = uint8(im)
	w = al
ay:
	io = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(io+w))) = c
	am = w + 32
	cR = 0
az:
	cS = 0
	ip = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = ip + am
	*(*uint8)(unsafe.Add(a, uint32(cT+-16))) = uint8(cS)
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(cT+-24))) = eu
	iq = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = iq + am
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(cU+-8))) = eu
	cV = cR + 2
	if 2 != cV {
		am = am + 32
		cR = cV
		goto az
	}
	ir = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ir+w)+4)) = 2
	an = e + w
	*(*uint8)(unsafe.Add(a, uint32(an)+32)) = uint8(et)
	*(*float64)(unsafe.Add(a, uint32(an)+24)) = fx
	if uint32(base.I32_wrap_i64(et)) < 3 {
		goto aA
	}
	Fn3723(m, w)
	a = m.M
aA:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	cX = Fn3674(m, cW, 6)
	a = m.M
	is = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = cX + is
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cY))) = j
	cZ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(cZ)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(cX)
	Fn3723(m, c)
	a = m.M
	it = 0
	c0 = Fn3674(m, it, cZ)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = c0 + iu
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c1))) = f + 1389
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	fy = base.F64_convert_i32_u(c0)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = fy
	Fn1511(m, b+4272, 2)
	a = m.M
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kE
	fz = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	ao = e + base.I32_trunc_sat_f64_u(fz)
	iv = 6
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(iv)
	*(*float64)(unsafe.Add(a, uint32(ao)+24)) = fy
	iw = 1
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(iw)
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	if c2 != 0 {
		goto aB
	}
	ix = Fn3774(m, 205336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ix)
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ev
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kH
	Fn2020(m, b+4272, b+1072, 1079792, b+1056)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
aC:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 33030144 <= uint32(b+4272) {
		goto o
	}
	iz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iz-(b+4272)) < 131073 {
		goto o
	}
	Fn1427(m, b+4272)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
o:
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<1)+uint32(_consts[6]))))
	aI = c3 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	iB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	if uint32(iB) <= uint32(ap) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7]))) = ap + c4
	iC = *(*int32)(unsafe.Add(a, _consts[9]))
	iD = 37
	*(*uint8)(unsafe.Add(a, uint32(iC+int32(uint32(ap)>>4)))) = uint8(iD)
	x = ap
aE:
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iF+x))) = c
	aq = x + 32
	c5 = 0
aF:
	c6 = 0
	iG = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = iG + aq
	*(*uint8)(unsafe.Add(a, uint32(c7+-16))) = uint8(c6)
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(c7+-24))) = ex
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = iH + aq
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(c8+-8))) = ex
	c9 = c5 + 2
	if 2 != c9 {
		aq = aq + 32
		c5 = c9
		goto aF
	}
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iI+x)+4)) = 2
	ar = e + x
	*(*uint8)(unsafe.Add(a, uint32(ar)+32)) = uint8(ew)
	*(*float64)(unsafe.Add(a, uint32(ar)+24)) = fz
	if uint32(base.I32_wrap_i64(ew)) < 3 {
		goto aG
	}
	Fn3723(m, x)
	a = m.M
aG:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+16)) = uint8(da)
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	db = Fn3674(m, da, 6)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = db + iJ
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(dc))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 6
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(db)
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kJ
	Fn2475(m, b+2208, b+1040, b+1024)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kL
	Fn1237(m, b+2128, c, b+1008, b+992, b+976)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = mf
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(ey)
	if uint32(base.I32_wrap_i64(ey)) < 3 {
		goto aH
	}
	Fn3723(m, c)
	a = m.M
aH:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = av
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	Fn2475(m, b+4272, b+960, b+944)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eA
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	Fn1237(m, b+4272, c, b+928, b+912, b+896)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(eB)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = mg
	if uint32(base.I32_wrap_i64(eB)) < 3 {
		goto aI
	}
	Fn3723(m, c)
	a = m.M
aI:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aw
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	Fn2475(m, b+4272, b+880, b+864)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eD
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eC
	Fn1237(m, b+4272, c, b+848, b+832, b+816)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	mh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(eE)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = mh
	if uint32(base.I32_wrap_i64(eE)) < 3 {
		goto aJ
	}
	Fn3723(m, c)
	a = m.M
aJ:
	dd = 0
	de = Fn3674(m, dd, 6)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	df = de + iQ
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(df))) = f + 1409
	fA = base.F64_convert_i32_u(de)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fA
	eF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eF
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kQ
	Fn3806(m, b+4272, b+800, 376, 1469960)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kU
	Fn3806(m, b+4272, b+784, 89192, 1470032)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eG
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kV
	if base.I32_wrap_i64(eG) != 7 {
		goto p
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(eH+-1) {
		goto aK
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) != 1 {
		goto c
	}
p:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k1
	A = b + 1680
	aJ = b + 752
	iV = m.G0
	i = iV - 48
	m.G0 = i
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if dg == 6 {
		goto aL
	}
	if dg != 33 {
		goto aM
	}
	iW = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	mi = *(*float64)(unsafe.Add(a, uint32(aJ)))
	aK = dh + base.I32_trunc_sat_f64_u(mi)
	iX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if iX == iW {
		goto aN
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if iY != 0 {
		goto aO
	}
aN:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eK
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eK
b:
	eM = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(i))) = eN
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eM
	Fn1891(m, A, i)
	a = m.M
q:
	m.G0 = i + 48
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(eO+-1) {
		goto aP
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto r
	}
s:
	Fn3694(m, 42, 205456)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
v:
	fO = Fn3696(m, aO, 37)
	a = m.M
	c = fO
	goto w
z:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(a0)
	goto A
B:
	ga = Fn3696(m, a2, 37)
	a = m.M
	o = ga
	goto C
F:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(be)
	goto G
H:
	gs = Fn3696(m, bg, 37)
	a = m.M
	p = gs
	goto I
L:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(bs)
	goto M
N:
	gJ = Fn3696(m, bu, 37)
	a = m.M
	q = gJ
	goto O
R:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(bG)
	goto S
T:
	g0 = Fn3696(m, bI, 37)
	a = m.M
	r = g0
	goto U
X:
	*(*uint16)(unsafe.Add(a, uint32(U)+6)) = uint16(bU)
	goto Y
Z:
	hg = Fn3696(m, bW, 37)
	a = m.M
	s = hg
	goto aa
ad:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(b8)
	goto ae
af:
	hx = Fn3696(m, ca, 37)
	a = m.M
	t = hx
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(ac)+6)) = uint16(cm)
	goto ak
al:
	hO = Fn3696(m, co, 37)
	a = m.M
	u = hO
	goto am
ap:
	*(*uint16)(unsafe.Add(a, uint32(ag)+6)) = uint16(cA)
	goto aq
ar:
	h5 = Fn3696(m, cC, 37)
	a = m.M
	v = h5
	goto as
av:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(cO)
	goto aw
ax:
	in = Fn3696(m, cQ, 37)
	a = m.M
	w = in
	goto ay
aB:
	*(*uint16)(unsafe.Add(a, uint32(ao)+6)) = uint16(c2)
	goto aC
aD:
	iE = Fn3696(m, c4, 37)
	a = m.M
	x = iE
	goto aE
d:
	Fn3694(m, 42, 205512)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eQ
	eR = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eR
	li = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eQ
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ll
	Fn1531(m, b+4272, b+576, b+560, b+544, 0)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	dk = 0
	dl = Fn3674(m, dk, 6)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = dl + i9
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(dm))) = f + 1390
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(dl)
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eS
	eT = 4685348349686054912
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eT
	eU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eU
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lo
	Fn1872(m, b+4272, b+528, b+512, b+496)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dn = 0
	do = Fn3674(m, dn, 6)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = do + jb
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dp))) = f + 1391
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(do)
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eV
	eW = 4680682022337773568
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eW
	eX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eX
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lr
	Fn1872(m, b+4272, b+480, b+464, b+448)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	dq = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(dq)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = fA
	Fn3723(m, c)
	a = m.M
	jd = 0
	dr = Fn3674(m, jd, dq)
	a = m.M
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = dr + je
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ds))) = f + 1392
	jf = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(jf)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(dr)
	Fn3723(m, c)
	a = m.M
	Fn1511(m, b+4272, 2)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aM
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ls
	mk = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = mk
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto aQ
	}
	Fn3723(m, c)
	a = m.M
aQ:
	lt = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lt
	jg = 0
	lu = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lu
	dt = Fn3674(m, jg, 6)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, _consts[1]))
	du = dt + jh
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(du))) = f + 1393
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(dt)
	ji = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if ji == 0 {
		goto aR
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ly
	Fn1559(m, b+4272, b+432, 205776, b+416, 1471040, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lA
	lB = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lB
	lC = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lC
	jk = 18
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[6]))))
	aL = dv * 12
	as = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	jl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[8])))
	if uint32(jl) <= uint32(as) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7]))) = as + dw
	jm = *(*int32)(unsafe.Add(a, _consts[9]))
	jn = 72
	*(*uint8)(unsafe.Add(a, uint32(jm+int32(uint32(as)>>4)))) = uint8(jn)
	h = as
aT:
	dx = 0
	jp = *(*int32)(unsafe.Add(a, _consts[1]))
	at = jp + h
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = jk
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	dy = 0
	dz = Fn3674(m, dy, 6)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = dz + jq
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(dA))) = f + 1394
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(dz)
	eY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lD
	dB = 0
	Fn3771(m, h, dB, b+400)
	a = m.M
	dC = Fn3674(m, dB, 6)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = dC + jr
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dD))) = f + 1395
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(dC)
	eZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lE
	Fn3771(m, h, 1, b+384)
	a = m.M
	js = 0
	dE = Fn3674(m, js, 6)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = dE + jt
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dF))) = f + 1397
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(dE)
	e0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e0
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lF
	Fn3771(m, h, 2, b+368)
	a = m.M
	ju = 0
	dG = Fn3674(m, ju, 6)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = dG + jv
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dH))) = f + 1398
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(dG)
	e1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e1
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lG
	Fn3771(m, h, 3, b+352)
	a = m.M
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lI
	Fn3806(m, b+4272, b+336, 93960, 1471544)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e2
	Fn3771(m, h, 4, b+320)
	a = m.M
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lK
	Fn3806(m, b+4272, b+304, 93504, 1471616)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e4
	Fn3771(m, h, 5, b+288)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lM
	Fn3806(m, b+2080, b+272, 93824, 1471688)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lO
	Fn3771(m, h, 6, b+256)
	a = m.M
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lQ
	Fn3806(m, b+2064, b+240, 93312, 1471760)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lS
	Fn3771(m, h, 7, b+224)
	a = m.M
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lU
	Fn3806(m, b+2048, b+208, 90744, 1471832)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lW
	Fn3771(m, h, 8, b+192)
	a = m.M
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lY
	Fn3806(m, b+2032, b+176, 93648, 1471904)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lZ
	l1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l1
	Fn3771(m, h, 9, b+160)
	a = m.M
	jC = 0
	dI = Fn3674(m, jC, 6)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = dI + jD
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f + 1399
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(dI)
	e6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l2
	Fn3771(m, h, 10, b+144)
	a = m.M
	jE = 0
	dK = Fn3674(m, jE, 6)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = dK + jF
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = f + 1400
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(dK)
	e7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e7
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l3
	Fn3771(m, h, 11, b+128)
	a = m.M
	dM = 0
	dN = Fn3674(m, dM, 6)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = dN + jG
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(dO))) = f + 1401
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(dN)
	e8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e8
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l4
	Fn3771(m, h, 12, b+112)
	a = m.M
	dP = 0
	dQ = Fn3674(m, dP, 6)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = dQ + jH
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dR))) = f + 1403
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(dQ)
	e9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l5
	Fn3771(m, h, 13, b+96)
	a = m.M
	dS = 0
	dT = Fn3674(m, dS, 6)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = dT + jI
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(dU))) = f + 1404
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(dT)
	fa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fa
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l6
	Fn3771(m, h, 14, b+80)
	a = m.M
	jJ = 0
	dV = Fn3674(m, jJ, 6)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = dV + jK
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dW))) = f + 1405
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(dV)
	fb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fb
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l7
	Fn3771(m, h, 15, b+64)
	a = m.M
	jL = 0
	dX = Fn3674(m, jL, 6)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = dX + jM
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dY))) = f + 1406
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(dX)
	fc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fc
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l8
	Fn3771(m, h, 16, b+48)
	a = m.M
	jN = 0
	dZ = Fn3674(m, jN, 6)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = dZ + jO
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d0))) = f + 1407
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(dZ)
	fd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fd
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l9
	Fn3771(m, h, 17, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(h)
	jP = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if jP == 0 {
		goto aU
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = md
	Fn1559(m, b+4272, b+16, 205792, b, 1472552, 1)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(l0))) = fe
	m.G0 = b + 6320
	return
c:
	eI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eI
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eJ
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eI
	Fn1786(m, b+4272, b+608, b+592)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto t
aK:
	if eH == 0 {
		goto c
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kX
	iT = Fn3680(m, b+768)
	a = m.M
	if iT != 0 {
		goto p
	}
	goto c
aL:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	i0 = *(*int32)(unsafe.Add(a, _consts[1]))
	mj = *(*float64)(unsafe.Add(a, uint32(aJ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+base.I32_trunc_sat_f64_u(mj))))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[77]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(i2)>>4) & 1)
	goto q
aM:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto q
aO:
	iZ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	y = *(*int64)(unsafe.Add(a, uint32(dh+iZ)))
	if y == 0 {
		eL = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = eL
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = eL
		goto b
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = y
		goto b
	}
	if y&4398046511104 != 0 {
		Fn3675(m, i+32, y)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto b
r:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k5
	Fn3806(m, b+2096, b+720, 376, 1470104)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k7
	di = b + 1664
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = 2
	dj = *(*int32)(unsafe.Add(a, uint32(b+704)+8))
	*(*float64)(unsafe.Add(a, uint32(di))) = base.F64_convert_i32_u(base.B2i32(5 < dj) & base.B2i32(dj&-129 != 67))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(eP+-1) {
		goto aV
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto u
	}
	goto d
aP:
	if eO == 0 {
		goto s
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k3
	i3 = Fn3680(m, b+736)
	a = m.M
	if i3 == 0 {
		goto s
	}
	goto r
u:
	la = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ld
	Fn1786(m, b+4272, b+672, b+656)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lh
	Fn1786(m, b+4272, b+640, b+624)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto t
aV:
	if eP == 0 {
		goto d
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k9
	i5 = Fn3680(m, b+688)
	a = m.M
	if i5 == 0 {
		goto d
	}
	goto u
aU:
	Fn3694(m, 42, 85048)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn3694(m, 42, 85048)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	jo = Fn3696(m, dw, 72)
	a = m.M
	h = jo
	goto aT
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1765(m, b+1984, b+1408, b+1392)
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
	Fn1564(m, l0, b+16, b)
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
	Fn1780(m, b+2016, b+208, b+192, b+176, 344506837)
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
	Fn1780(m, b+2016, b+160, b+144, b+128, 1217607948)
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
	Fn1780(m, b+2016, b+112, b+96, b+80, -2091850227)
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
	Fn1780(m, b+2016, b+64, b+48, b+32, 378559351)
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
	Fn1679(m, b+1904, b+304, b+288)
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
	Fn3694(m, 42, 4224)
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
	Fn1506(m, b+2000, b+1376)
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
	Fn1523(m, b+2016, b+320)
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
	de = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	Fn1780(m, b+2016, b+1168, b+1152, b+1136, 344506837)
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
	Fn1780(m, b+2016, b+1120, b+1104, b+1088, 1217607948)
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
	Fn1780(m, b+2016, b+1072, b+1056, b+1040, -2091850227)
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
	Fn1780(m, b+2016, b+1024, b+1008, b+992, 378559351)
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
	Fn1767(m, b+2016, b+976)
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
	aK = Fn1676(m, b+1280)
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
	Z = Fn1676(m, b+1360)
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
	ha = Fn3787(m, b+1344, b+1328)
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
	hb = Fn1977(m, b+1312)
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
	Fn1992(m, b+2016, b+1296)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto af
an:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	Fn1759(m, b+1904, b+240, b+224)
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
	g1 = Fn3696(m, cM, cL)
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
	Fn1759(m, b+1888, b+272, b+256)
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
		Fn3675(m, k, p)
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
	hh = Fn3787(m, b+1200, b+1184)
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
	Fn1679(m, b+1856, b+1232, b+1216)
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
	Fn1679(m, b+1856, b+1264, b+1248)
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
	hm = Fn3696(m, dg, df)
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
	hy = Fn3787(m, b+880, b+864)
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
	hK = Fn3787(m, b+912, b+896)
	a = m.M
	if hK != 0 {
		y = a5
		goto d
	}
bm:
	dO = P + 1
	goto bj
H:
	hB = Fn3683(m, R)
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
	hN = *(*int32)(unsafe.Add(a, _consts[16]))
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
	dW = *(*int32)(unsafe.Add(a, _consts[16]))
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
	d1 = Fn2050(m, dY, an, s)
	a = m.M
	if d1 == 0 {
		d = dV
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, _consts[16]))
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
	hV = Fn3787(m, b+960, b+944)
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
	ib = *(*int32)(unsafe.Add(a, _consts[16]))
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
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	Fn1780(m, b+2016, b+848, b+832, b+816, -1892672149)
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
	Fn1780(m, b+2016, b+800, b+784, b+768, 1512546099)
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
	Fn1780(m, b+2016, b+640, b+624, b+608, -2091850227)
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
	Fn1780(m, b+2016, b+592, b+576, b+560, 378559351)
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
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	Fn1780(m, b+2016, b+512, b+496, b+480, 344506837)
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
	Fn1780(m, b+2016, b+464, b+448, b+432, 1217607948)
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
	Fn1780(m, b+2016, b+416, b+400, b+384, -2091850227)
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
	Fn1780(m, b+2016, b+368, b+352, b+336, 378559351)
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
	h1 = Fn3696(m, ea, d9)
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
	Fn1759(m, b+1920, b+544, b+528)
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
	ig = Fn3696(m, el, ek)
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
	Fn3784(m, b+2016, b+752)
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
	Fn1780(m, b+2016, b+736, b+720, b+704, 344506837)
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
	Fn1780(m, b+2016, b+688, b+672, b+656, 1217607948)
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
func Fn2262(m *base.Module, l0 int32) {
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
	Fn1427(m, b+2000)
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
	Fn1511(m, b+1920, au)
	a = m.M
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	f = c + base.I32_trunc_sat_f64_u(ic)
	cT = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 33735619
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4690661877066235904
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4691598111217287168
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = a7
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if av != 0 {
		goto Z
	}
	cU = Fn3774(m, 457256)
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
	Fn2020(m, b+4080, b+1296, 1701152, b+1280)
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
	Fn3768(m, x, aA, b+1264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(x)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a9
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eM
	Fn2214(m, b+1872, b+1248)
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
	Fn2260(m, b+1904, b+1232, b+1216)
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
	Fn2465(m, b+4080, b+1200)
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
	Fn1427(m, b+4080)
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
	Fn2466(m, b+4048, b+768, b+752, b+736)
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
	Fn1427(m, b+4080)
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
	Fn2466(m, b+4048, b+320, b+304, b+288)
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
	Fn1427(m, b+4080)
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
	Fn2466(m, b+4048, b+80, b+64, b+48)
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
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
	Fn3768(m, g, 0, b+32)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h9
	Fn3768(m, g, 1, b+16)
	a = m.M
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b))) = ib
	Fn3768(m, g, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 6128
	return
a:
	return
T:
	cH = Fn3696(m, ah, 72)
	a = m.M
	u = cH
	goto U
V:
	cM = Fn3696(m, am, 72)
	a = m.M
	v = cM
	goto W
X:
	cR = Fn3696(m, ar, 72)
	a = m.M
	w = cR
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(av)
	goto aa
ac:
	cZ = Fn3696(m, az, ay)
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
	Fn2157(m, b+1824, b+1040, 1)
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
	Fn2157(m, b+1840, b+1120, 0)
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
	Fn2471(m, b+4080, b+1184, b+1168)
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
	Fn1679(m, b+4080, b+1152, b+1136)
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
	Fn1679(m, b+4080, b+1072, b+1056)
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
	Fn2471(m, b+4080, b+1104, b+1088)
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
	Fn2465(m, b+4080, b+1024)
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
	dk = Fn3800(m, b+1008, b+992)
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
	Fn2157(m, b+4080, b+896, 0)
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
	Fn2157(m, b+4080, b+816, 0)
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
	Fn2385(m, b+1888, b+800)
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
	dm = Fn3680(m, b+976)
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
	Fn1679(m, b+4080, b+928, b+912)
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
	Fn2471(m, b+4080, b+960, b+944)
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
	Fn1679(m, b+4080, b+848, b+832)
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
	Fn2471(m, b+4080, b+880, b+864)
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
	Fn2465(m, b+4064, b+784)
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
	Fn2157(m, b+4080, b+640, 0)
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
	Fn2157(m, b+4080, b+560, 1)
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
	dT = Fn3786(m, b+544, U, U)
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
	dF = Fn3680(m, b+720)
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
	Fn1679(m, b+4080, b+672, b+656)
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
	Fn2471(m, b+4080, b+704, b+688)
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
	Fn1679(m, b+4080, b+592, b+576)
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
	Fn2471(m, b+4080, b+624, b+608)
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
	Fn2157(m, b+4080, b+464, 0)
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
	Fn2157(m, b+4080, b+384, 1)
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
	Fn1679(m, b+4080, b+496, b+480)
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
	Fn2471(m, b+4080, b+528, b+512)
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
	Fn1679(m, b+4080, b+416, b+400)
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
	Fn2471(m, b+4080, b+448, b+432)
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
	Fn2462(m, b+4080, b+368, b+352)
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
	Fn2465(m, b+4064, b+336)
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
	Fn2157(m, b+4080, b+192, 0)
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
	Fn2157(m, b+4080, b+112, 2)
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
	ef = Fn3680(m, b+272)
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
	Fn1679(m, b+4080, b+224, b+208)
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
	Fn2471(m, b+4080, b+256, b+240)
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
	Fn1679(m, b+4080, b+144, b+128)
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
	Fn2471(m, b+4080, b+176, b+160)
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
	Fn2465(m, b+4064, b+96)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ar
as:
	eB = Fn3696(m, a5, 72)
	a = m.M
	g = eB
	goto at
}

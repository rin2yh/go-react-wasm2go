package p118

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p117"
	"unsafe"
)

func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var db, b, dc, dd, de, df, aA, f, t, dg, u, P, dh, aB, aC, aD int32
	var di, aE, dj, aF, v, dk, w, Q, dl, aG, aH, aI, dm, aJ, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, aK, dx, aL, dy, dz, dA, dB, aM int32
	var x, dC, y, R, dD, aN, aO, aP, dE, aQ, dF, dG, dH, aR, dI, dJ int32
	var dK, dL, dM, dN, dO, d, aS, aT, S, e, aU, dP, dQ, dR, T, dS int32
	var dT, dU, aV, aW, dV, dW, dX, q, g, dY, dZ, d0, d1, d2, aX, z int32
	var d3, A, U, d4, aY, aZ, a0, d5, d6, d7, d8, d9, ea, eb, ec, a1 int32
	var B, ed, C, V, ee, a2, a3, a4, ef, eg, eh, ei, ej, ek, a5, a6 int32
	var i, a7, el, em, en, a8, D, eo, E, W, ep, a9, ba, bb, eq, er int32
	var es, et, eu, bc, F, ev, G, X, ew, bd, be, bf, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bg, H, I, eL, J, Y int32
	var eM, bh, bi, bj, eN, bk, eO, eP, eQ, eR, eS, bl, eT, Z, eU, j int32
	var bm, aa, ab, ac, bn, h, bo, eV, eW, eX, eY, eZ, e0, bp, bq, e1 int32
	var e2, e3, r, K, e4, L, ad, e5, br, bs, bt, e6, e7, e8, e9, fa int32
	var fb int32
	var c, bu, fc, fd, bv, fe, ff, fg, fh, fi, fj, fk, fl, fm, ae, bw int64
	var bx, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, af, by, bz int64
	var fz, fA, fB, bA, fC, fD, fE, fF, bB, bC, bD, bE, fG, fH, fI, fJ int64
	var fK, fL, bF, bG, fM, fN, bH, bI, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var bJ, fW, fX, ag, fY, fZ, f0, bK, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var bL, bM, bN, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, ah, gk int64
	var gl, ai, gm, gn, gp, gq, bO, bP, bQ, gr, gs, gt, gu, k, gv, gw int64
	var l, bR, bS, gx, gy, gz, gA, gB, bT, bU, gC, bV, gD, s, aj, gE int64
	var gF, ak, al, bW, bX, gG, gH, gI, gJ, gK, gL, bY, bZ, gM, gN, gO int64
	var gP, gQ, gR, am, an, gS, gT, gU, gV, gW, gX, b0, gY, gZ, g0, g1 int64
	var ao, g2, g3, g4, b1, g5, g6, ap, aq, b2, b3, g7, g8, g9, ha, hb int64
	var hc, b4, b5, b6, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, ar, as, b7, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, b8, b9, hJ, hK, ca, cb, hL, hM, cc int64
	var cd, N, ce, cf, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var at, au, cg, ch, hZ, h0, h1, h2, h3, h4, av, h5, h6, h7, h8, ci int64
	var cj, ck, cl, h9, ia, cm, cn, co, ib, ic, O, cp, id, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, cq, cr, iC, iD, cs, ct, iE, cu, iF, iG, cv, cw int64
	var iH, n, iI, iJ, iK, iL, o, cx, cy, iM, iN, iO, iP, iQ, cz, cA int64
	var iR, cB, iS, iT, iU, cC, cD, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var cE, cF, i4, i5, i6, i7, cG, p, cH, cI, cJ, cK, i8, i9, cL int64
	var cM, cN, cO, cP, ja, jb, jc, jd, cQ, cR, je, jf, cS, cT, cU, jg float64
	var cV, cW, jh, ji, jj, jk, cX, aw, cY, cZ, jl, c0, c1, jm, jn, jo float64
	var jp, c2, c3, c4, c5, jq, jr, js, jt, ju, jv, ax, ay, jw, jx, jy float64
	var jz, jA, az, c6, jB, c7, c8, jC, jD, jE, jF, jG, c9, da, jH float64
	db = m.G0
	b = db - 4624
	m.G0 = b
	if 33030144 <= uint32(b+2560) {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dc-(b+2560)) < 131073 {
		goto r
	}
	Fn8678(m, b+2560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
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
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bu+-1) {
		goto N
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l4)))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto s
	}
b:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	m.G0 = b + 4624
	return
a:
	return
s:
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bv+-1) {
		goto O
	}
	cO = *(*float64)(unsafe.Add(a, uint32(l5)))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto t
	}
u:
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gj
	Fn10157(m, b+2544, b+1408, 146936, 3460344)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if ah == 0 {
		goto d
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	aR = base.I32_trunc_sat_f64_u(jk)
	if ah != 7 {
		goto P
	}
	if aR == 0 {
		goto d
	}
P:
	if base.I32_wrap_i64(ah) != 72 {
		goto Q
	}
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+aR)))
	aw = base.F64_convert_i32_u(dJ)
R:
	cY = float64(0)
	if base.F64_gt(aw, cY)|base.F64_lt(aw, cY) == 1 {
		goto v
	}
d:
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h4
	Fn10157(m, b+4608, b+528, 146776, 3461856)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = az
	if 1 < uint64(av+-1) {
		goto S
	}
	c6 = float64(0)
	if base.F64_gt(az, c6)|base.F64_lt(az, c6) != 1 {
		goto b
	}
T:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h8
	Fn10157(m, b+2528, b+496, 146776, 3461928)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	Fn10157(m, b+4608, b+480, 97528, 3462000)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	eG = Fn10129(m, b+464, 98528, 19)
	a = m.M
	if eG != 0 {
		goto U
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ia
	Fn10157(m, b+4608, b+448, 97528, 3462072)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	eI = Fn10129(m, b+432, 98992, 16)
	a = m.M
	if eI == 0 {
		goto V
	}
U:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if co == 0 {
		goto w
	}
	if co != 7 {
		goto W
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.I32_trunc_sat_f64_u(jB) == 0 {
		goto w
	}
W:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ic
	Fn10157(m, b+4608, b+416, 111736, 3462144)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = O
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = O
	if 1 < uint64(O+-1) {
		goto X
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto x
	}
y:
	cG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cG
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = p
	cH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cH
	cI = 4688828716304826368
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = p
	cK = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	Fn9118(m, b+2032, b+288, b+272, b+256, b+240)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i9
	Fn10015(m, b+224)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if bu == 0 {
		goto b
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fd
	de = Fn10003(m, b+1920)
	a = m.M
	if de == 0 {
		goto b
	}
	goto s
t:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fh
	aA = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ja = *(*float64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fi == 7 {
		goto Y
	}
	t = aA
Z:
	if t == 0 {
		u = aA
		goto aa
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(f+t)+6)))
	u = dg
aa:
	if u == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+u<<2&28)+uint32(_consts[4])))
	if int32(uint32(P)>>16) != u {
		goto z
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f+t)+12))
	aB = f + dh
	aC = P & 65535
	aD = aC << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	aE = aB + aD + P&65528 + 8
	ae = fj
ab:
	jb = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ae
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ae
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fq
	Fn9876(m, b+4608, b+1872, b+1856, b+1840, b+1824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ft
	aF = 0
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fu == 7 {
		goto ac
	}
	v = aF
ad:
	if v == 0 {
		w = aF
		goto ae
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(f+v)+6)))
	w = dk
ae:
	if w == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+w<<2&28)+uint32(_consts[5])))
	if int32(uint32(Q)>>16) != w {
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+v)+12))
	aG = f + dl
	aH = Q & 65535
	aI = aH << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	aJ = aG + aI + Q&65528 + 8
	af = fv
af:
	jd = *(*float64)(unsafe.Add(a, uint32(aJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = af
	by = 4688823493624594432
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = af
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fA
	Fn9870(m, b+2160, b+1792, b+1776, b+1760)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bA+-1) {
		goto ag
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto b
	}
ah:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fF
	Fn10157(m, b+2496, b+1728, 146776, 3459696)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bB
	Fn10157(m, b+4608, b+1712, 97528, 3459768)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bD
	dr = Fn10129(m, b+1696, 102208, 10)
	a = m.M
	if dr == 0 {
		goto b
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fH
	Fn10157(m, b+2480, b+1680, 368, 3459840)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fJ
	dt = Fn10129(m, b+1664, 248384, 4)
	a = m.M
	if dt == 0 {
		goto b
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fL
	Fn10157(m, b+4608, b+1648, 128040, 3459912)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bF
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fN
	Fn10157(m, b+2448, b+1632, 128016, 3459984)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if base.I32_wrap_i64(bH) == 4 {
		goto B
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if bI&4294967295 == 4 {
		goto B
	}
	if bH == 1 {
		aK = b + 2464
		goto ai
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fP
	Fn9067(m, b+4608, b+1616)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aK = b + 4608
ai:
	je = *(*float64)(unsafe.Add(a, uint32(aK)))
	if bI == 1 {
		aL = b + 2448
		goto aj
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fR
	Fn9067(m, b+2128, b+1600)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aL = b + 2128
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(aL)))
	cS = base.F64_sub(je, jf)
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = cS
	cU = cS
ak:
	if base.F64_ne(cU, float64(4)) != 0 {
		goto b
	}
al:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fX
	Fn10157(m, b+4608, b+1552, 207456, 3460056)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ag
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fY
	if ag == 0 {
		goto e
	}
	if ag != 7 {
		goto am
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.I32_trunc_sat_f64_u(jg) == 0 {
		goto e
	}
am:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f0
	Fn10157(m, b+2464, b+1536, 244688, 3460128)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(bK+-1) {
		goto an
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto b
	}
e:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = f4
	aM = 0
	jh = *(*float64)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f5 == 7 {
		goto ao
	}
	x = aM
ap:
	if x == 0 {
		y = aM
		goto aq
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(f+x)+6)))
	y = dC
aq:
	if y == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+y<<2&28)+uint32(_consts[6])))
	if int32(uint32(R)>>16) != y {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f+x)+12))
	aN = f + dD
	aO = R & 65535
	aP = aO << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f6
	ji = *(*float64)(unsafe.Add(a, uint32(aN+aP+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ji
ar:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(l1)
	aQ = f + l1
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+144)))
	jj = *(*float64)(unsafe.Add(a, uint32(aQ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bN
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f9
	Fn10157(m, b+2400, b+1488, 234912, 3460272)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gh
	Fn9876(m, b+4608, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
O:
	if bv == 0 {
		goto u
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ff
	df = Fn10003(m, b+1904)
	a = m.M
	if df == 0 {
		goto u
	}
	goto t
Y:
	t = base.I32_trunc_sat_f64_u(ja)
	goto Z
z:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fl
	Fn9162(m, b+4608, b+1888, 295920, 3459552)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aE = b + 4608
	ae = fm
	goto ab
ac:
	v = base.I32_trunc_sat_f64_u(jc)
	goto ad
A:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fx
	Fn9162(m, b+4608, b+1808, 245184, 3459624)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aJ = b + 4608
	af = fy
	goto af
ag:
	if bA == 0 {
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fD
	do = Fn10003(m, b+1744)
	a = m.M
	if do == 0 {
		goto b
	}
	goto ah
as:
	if base.I32_wrap_i64(bJ) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cT) != 4 {
		goto b
	}
	goto al
B:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fV
	Fn9070(m, b+2432, 1, b+1584, b+1568)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if bJ != 1 {
		goto as
	}
	cU = cT
	goto ak
an:
	if bK == 0 {
		goto e
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f2
	dB = Fn10003(m, b+1520)
	a = m.M
	if dB != 0 {
		goto b
	}
	goto e
ao:
	x = base.I32_trunc_sat_f64_u(jh)
	goto ap
C:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f8
	Fn9162(m, b+4608, b+1504, 245448, 3460200)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto ar
v:
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gq
	Fn10157(m, b+4608, b+1360, 146936, 3460416)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bP
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = cZ
	bQ = bP & 4294967295
	if bQ == 72 {
		goto at
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gs
	Fn9115(m, b+2496, b+1344)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gu
	Fn10116(m, b+1328)
	a = m.M
at:
	dO = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = d + l1
	aT = base.I32_trunc_sat_f64_u(cZ)
	S = d + aT
	e = dO
c:
	if bQ != 72 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU <= e {
		goto f
	}
	if uint32(aU) <= uint32(e) {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dP) <= uint32(e) {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dQ+e<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
h:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bU
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gC
	if base.I32_wrap_i64(bU) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(aT)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bV
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gD
	Fn9424(m, b+2448, b+1264, e)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aw:
	q = b + 2448
	g = e + 1
i:
	s = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = s
	if s == 0 {
		goto D
	}
	if s != 7 {
		goto ax
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(jn) == 0 {
		goto D
	}
ax:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gF
	Fn10157(m, b+4608, b+1248, 136600, 3460488)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ak
	Fn10157(m, b+4608, b+1232, 97528, 3460560)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bW
	d0 = Fn10129(m, b+1216, 102208, 10)
	a = m.M
	if d0 == 0 {
		goto ay
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gH
	Fn10157(m, b+2416, b+1200, 368, 3460632)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
az:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bY
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gN
	aX = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l2)))
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gO == 7 {
		goto aA
	}
	z = aX
aB:
	if z == 0 {
		A = aX
		goto aC
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = d3
aC:
	if A == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+3460776+A<<2&28)))
	if int32(uint32(U)>>16) != A {
		goto E
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	aY = d + d4
	aZ = U & 65535
	a0 = aZ << 3
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gP
	jp = *(*float64)(unsafe.Add(a, uint32(aY+a0+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jp
aD:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = am
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gX
	Fn9876(m, b+4608, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(b0+-1) {
		goto aE
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(l6)))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		e = g
		goto c
	}
F:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g1
	Fn10157(m, b+4608, b+1072, 147544, 3460848)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ao
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g2
	if 1 < uint64(ao+-1) {
		goto aF
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) != 1 {
		e = g
		goto c
	}
aG:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if b1 == 0 {
		goto G
	}
	if b1 != 7 {
		goto aH
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(jq) == 0 {
		goto G
	}
aH:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g6
	Fn10157(m, b+4608, b+1040, 147544, 3460920)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ap
	Fn10157(m, b+4608, b+1024, 97528, 3460992)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b2
	ec = Fn10129(m, b+1008, 102208, 10)
	a = m.M
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g8
	if ec != 0 {
		goto aI
	}
	a1 = 0
	jr = *(*float64)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g9 == 7 {
		goto aJ
	}
	B = a1
aK:
	if B == 0 {
		C = a1
		goto aL
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = ed
aL:
	if C == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+3461064+C<<2&28)))
	if int32(uint32(V)>>16) != C {
		goto H
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	a2 = d + ee
	a3 = V & 65535
	a4 = a3 << 3
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ha
	js = *(*float64)(unsafe.Add(a, uint32(a2+a4+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = js
aM:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	jt = *(*float64)(unsafe.Add(a, uint32(aS)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jt
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b6
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hd
	Fn10157(m, b+2288, b+736, 234880, 3461136)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hh
	Fn10157(m, b+4608, b+720, 3152, 3461208)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ju = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hk
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	Fn10157(m, b+2256, b+704, 146680, 3461280)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hn
	ej = Fn10129(m, b+688, 97528, 4)
	a = m.M
	if ej == 0 {
		goto aN
	}
	as = 195
	ay = float64(146776)
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ay
	a6 = 3
	Fn9120(m, b+2224, a6)
	a = m.M
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	i = d + base.I32_trunc_sat_f64_u(jw)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(hl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(hi)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ju
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = jv
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ay
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if a7 != 0 {
		goto aP
	}
	el = Fn10115(m, 295952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(el)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hu
	Fn9394(m, b+4608, b+640, 2222016, b+624)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aQ:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hx
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hE
	Fn9933(m, b+4608, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	e = g
	goto c
aR:
	if ai == 0 {
		goto d
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gn
	dL = Fn10003(m, b+1376)
	a = m.M
	if dL == 0 {
		goto d
	}
	goto v
Q:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gl
	Fn9872(m, b+4608, b+1392)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cX
	if 1 < uint64(ai+-1) {
		goto aR
	}
	aw = cX
	goto R
G:
	Fn10017(m, 42, 96968)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96968)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bT
	goto h
f:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if gz != 0 {
		goto aT
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(jm) == 0 {
		goto b
	}
aT:
	Fn10117(m)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gB
	Fn9116(m, b+4608, b+1280)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
au:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gw
	Fn9207(m, b+2320, b+1312)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	T = d + base.I32_trunc_sat_f64_u(jl)
	dS = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dS) < 3 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dT) <= 2 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dU)+16))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = l
k:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(bS+-1) {
		goto aV
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) != 1 {
		q = b + 2320
		g = e
		goto i
	}
	goto f
av:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
j:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bR
	goto k
aU:
	if l&4398046511104 != 0 {
		aV = b + 2096
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
aV:
	aW = b + 2320
	if bS == 0 {
		q = aW
		g = e
		goto i
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gy
	dV = Fn10003(m, b+1296)
	a = m.M
	if dV == 0 {
		q = aW
		g = e
		goto i
	}
	goto f
D:
	goto aS
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gJ
	Fn10157(m, b+4608, b+1184, 3152, 3460704)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gL
	goto az
aA:
	z = base.I32_trunc_sat_f64_u(jo)
	goto aB
E:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gR
	Fn9162(m, b+4608, b+1168, 295920, 3460776)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aD
aE:
	if b0 == 0 {
		goto F
	}
	gY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gZ
	d7 = Fn10003(m, b+1088)
	a = m.M
	if d7 != 0 {
		e = g
		goto c
	}
	goto F
aF:
	if ao == 0 {
		e = g
		goto c
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g4
	d9 = Fn10003(m, b+1056)
	a = m.M
	if d9 == 0 {
		e = g
		goto c
	}
	goto aG
aI:
	a8 = 0
	jx = *(*float64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hF == 7 {
		goto aW
	}
	D = a8
aX:
	if D == 0 {
		E = a8
		goto aY
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d+D)+6)))
	E = eo
aY:
	if E == 0 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+3461424+E<<2&28)))
	if int32(uint32(W)>>16) != E {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d+D)+12))
	a9 = d + ep
	ba = W & 65535
	bb = ba << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hG
	jy = *(*float64)(unsafe.Add(a, uint32(a9+bb+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jy
aZ:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b8
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hK
	Fn10157(m, b+4608, b+976, 368, 3461496)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ca
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hM
	Fn10157(m, b+4608, b+960, 128032, 3461568)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	Fn10157(m, b+2272, b+944, 128016, 3461640)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = N
	ce = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = N
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cf
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hP
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cf
	Fn9924(m, b+4608, b+928, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bc = 0
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hV == 7 {
		goto a0
	}
	F = bc
a1:
	if F == 0 {
		G = bc
		goto a2
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+F)+6)))
	G = ev
a2:
	if G == 0 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+3461712+G<<2&28)))
	if int32(uint32(X)>>16) != G {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d+F)+12))
	bd = d + ew
	be = X & 65535
	bf = be << 3
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hW
	jA = *(*float64)(unsafe.Add(a, uint32(bd+bf+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jA
a3:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	Fn10157(m, b+2400, b+816, 261880, 3461784)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h2
	Fn9870(m, b+4608, b+800, b+784, b+768)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	e = g
	goto c
aJ:
	B = base.I32_trunc_sat_f64_u(jr)
	goto aK
H:
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hc
	Fn9162(m, b+4608, b+752, 245448, 3461064)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aM
aN:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hp
	Fn10157(m, b+2240, b+672, 146680, 3461352)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hr
	a5 = Fn10129(m, b+656, 97528, 4)
	a = m.M
	if a5 != 0 {
		goto a4
	}
	ar = 0
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ar
	if a5 != 0 {
		goto a6
	}
	ax = float64(0)
a7:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ax
	as = ar
	ay = ax
	goto aO
a4:
	ar = 195
	goto a5
a6:
	ax = float64(226008)
	goto a7
aP:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a7)
	goto aQ
aW:
	D = base.I32_trunc_sat_f64_u(jx)
	goto aX
I:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hI
	Fn9162(m, b+4608, b+992, 280808, 3461424)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto aZ
a0:
	F = base.I32_trunc_sat_f64_u(jz)
	goto a1
J:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hY
	Fn9162(m, b+4608, b+832, 268120, 3461712)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto a3
S:
	if av == 0 {
		goto b
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h6
	eD = Fn10003(m, b+512)
	a = m.M
	if eD == 0 {
		goto b
	}
	goto T
w:
	Fn10017(m, 42, 96968)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iB
	Fn10157(m, b+4608, b+208, 97528, 3462360)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	eR = Fn10129(m, b+192, 99680, 19)
	a = m.M
	if eR == 0 {
		goto b
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iD
	Fn10157(m, b+2480, b+176, 143416, 3462432)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ct
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iE
	bl = 0
	cu = ct & 4294967295
	if cu == 72 {
		Z = bl
		goto a8
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iG
	Fn9115(m, b+4608, b+160)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	Fn10116(m, b+144)
	a = m.M
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	Z = base.I32_trunc_sat_f64_u(jE)
a8:
	eU = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bm = base.I32_trunc_sat_f64_u(jF)
	aa = j + bm
	ab = j + Z
	jG = *(*float64)(unsafe.Add(a, uint32(l2)))
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iH == 7 {
		goto a9
	}
	ac = eU
ba:
	bn = j + ac
	h = bl
bb:
	if cu != 72 {
		goto bc
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bo <= h {
		goto l
	}
	if uint32(bo) <= uint32(h) {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(eV) <= uint32(h) {
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = *(*int64)(unsafe.Add(a, uint32(j+eW+h<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n
n:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cA
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iR
	if base.I32_wrap_i64(cA) != 0 {
		goto be
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bm)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	Fn9424(m, b+4608, b+80, h)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iU
be:
	r = b + 2400
	K = h + 1
o:
	cC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cC
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iW
	if ac != 0 {
		goto bf
	}
	L = 0
bg:
	if L == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j+3462504+L<<2&28)))
	if int32(uint32(ad)>>16) != L {
		goto K
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	br = j + e5
	bs = ad & 65535
	bt = bs << 3
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iX
	jH = *(*float64)(unsafe.Add(a, uint32(br+bt+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jH
L:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i3
	Fn10157(m, b+4608, b+48, 111736, 3462576)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cF
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i6
	Fn9870(m, b+4608, b+32, b+16, b)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	h = K
	goto bb
x:
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ih
	bg = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ii == 7 {
		goto bh
	}
	I = bg
bi:
	if I == 0 {
		J = bg
		goto bj
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(H+I)+6)))
	J = eL
bj:
	if J == 0 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+J<<2&28)+uint32(_consts[8])))
	if int32(uint32(Y)>>16) != J {
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(H+I)+12))
	bh = H + eM
	bi = Y & 65535
	bj = bi << 3
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ij
	jD = *(*float64)(unsafe.Add(a, uint32(bh+bj+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jD
bk:
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ir
	bk = 368
	Fn10157(m, b+2432, b+bk, bk, 3462288)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ix
	Fn9876(m, b+4608, b+352, b+336, b+320, b+304)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto b
X:
	if O == 0 {
		goto y
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ie
	eK = Fn10003(m, b+400)
	a = m.M
	if eK == 0 {
		goto y
	}
	goto x
bh:
	I = base.I32_trunc_sat_f64_u(jC)
	goto bi
M:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = il
	Fn9162(m, b+4608, b+384, 295920, 3462216)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto bk
a9:
	ac = base.I32_trunc_sat_f64_u(jG)
	goto ba
m:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cz
	goto n
l:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if iO != 0 {
		goto bl
	}
	if Z == 0 {
		goto b
	}
bl:
	Fn10117(m)
	a = m.M
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	Fn9116(m, b+4608, b+96)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto b
bc:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn9207(m, b+4608, b+128)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iL
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(eY) < 3 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(eZ) <= 2 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o = *(*int64)(unsafe.Add(a, uint32(j+e0)+16))
	if o == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(o) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = o
q:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cy+-1) {
		goto bn
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		r = b + 2224
		K = h
		goto o
	}
	goto l
bd:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
p:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cx
	goto q
bm:
	if o&4398046511104 != 0 {
		bp = b + 1936
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto q
bn:
	bq = b + 2224
	if cy == 0 {
		r = bq
		K = h
		goto o
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iN
	e1 = Fn10003(m, b+112)
	a = m.M
	if e1 == 0 {
		r = bq
		K = h
		goto o
	}
	goto l
bf:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	L = e4
	goto bg
K:
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iZ
	Fn9162(m, b+4608, b+64, 244608, 3462504)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ds, b, dt, du, dv, c, aC, f, e, g, dw, h, S, dx, aD, aE int32
	var aF, dy, dz, dA, dB, dC, aG, aH, dD, dE, dF, dG, dH, dI, dJ, aI int32
	var i, dK, j, T, dL, aJ, aK, aL, dM, dN, dO, dP, aM, k, dQ, l int32
	var U, dR, aN, aO, aP, dS, dT, dU, dV, n, aQ, dW, dX, o, dY, p int32
	var V, dZ, aR, aS, aT, d0, d1, aU, d2, d3, aV, q, d4, r, W, d5 int32
	var aW, aX, aY, d6, d7, d8, d9, ea, aZ, s, eb, t, X, ec, a0, a1 int32
	var a2, ed, ee, ef, eg, eh, a3, u, ei, v, Y, ej, a4, a5, a6, ek int32
	var a7, a8, a9, el, ba, w, em, x, Z, en, bb, bc, bd, eo, ep, eq int32
	var er, es, be, bf, et, eu, ev, ew, ex, bg, bh, ey, ez, eA, eB, y int32
	var z, bi, eC, bj, A, eD, B, aa, eE, bk, bl, bm, eF, bn, bo, bp int32
	var eG, eH, eI, eJ, bq, C, eK, D, ab, eL, br, bs, bt, eM, eN, eO int32
	var bu, E, eP, F, ac, eQ, bv, bw, bx, eR, eS, G, H, by, bz, eT int32
	var eU, eV, eW, bA, I, eX, J, ad, eY, bB, bC, bD, eZ, e0, e1, bE int32
	var K, e2, L, ae, e3, bF, bG, bH, e4, e5, bI, N, e6, O, af, e7 int32
	var bJ, bK, bL, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, ag, fj int32
	var fk, fl, bM, P, fm, Q, ah, fn, bN, bO, bP, fo, fp, fq int32
	var d, bQ, fr, fs, ft, fu, ai, aj, bR, bS, bT, bU, fv, fw, bV, bW int64
	var fx, fy, bX, fz, fA, bY, fB, fC, fD, fE, fF, bZ, b0, fG, fH, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, b1 int64
	var b2, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, b3, b4, ge, gf, gg, gh, gi, gj, gk, gl, ak, al, gm, gn, gp int64
	var gq, b5, b6, gr, gs, gt, gu, gv, gw, am, an, b7, b8, gx, gy, b9 int64
	var ca, gz, gA, cb, gB, gC, gD, gE, gF, gG, cc, cd, gH, gI, ce, cf int64
	var gJ, gK, cg, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, ao, ap, ch int64
	var ci, gV, gW, cj, gX, gY, ck, cl, gZ, g0, cm, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, cn, co, cp, cq, g9, ha, hb, hc, hd, cr, cs, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ct, cu, cv, cw, cx, ho, hp, hq int64
	var cy, cz, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, cA, cB, hB, hC int64
	var hD, hE, cC, hF, cD, cE, cF, cG, hG, hH, hI, hJ, cH, cI, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, cJ, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var cK, cL, cM, cN, h1, cO, cP, cQ, cR, h2, h3, h4, h5, h6, h7, cS int64
	var cT, cU, cV, h8, h9, ia, ib, ic, id, aq, ar, cW, cX, ie, ig, ih int64
	var ii, cY, cZ, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, as int64
	var at, c0, c1, iv, iw, ix, iy, iz, iA, iB, iC, c2, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, c3, c4, c5, c6, iM, iN, iO, iP, iQ, iR, iS int64
	var iT, au, av, c7, c8, iU, iV, iW, iX, iY, iZ, aw, ax, c9, da, i0 int64
	var i1, i2, i3, db, i4, i5, dc, dd, ay, az, i6, i7, i8, i9, ja, jb int64
	var R, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, jv, aA, aB, de, df, jw, jx, jy, jz int64
	var jA, jB, jC, dg, dh, jD, jE, jF, jG, jH, jI, jJ, di, dj, jK, jL float64
	var dk, dl, jM, jN, dm, dn, do, dp, jO, jP, jQ, jR, jS, jT, jU, jV float64
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb float64
	var dq, dr, kc, kd float64
	ds = m.G0
	b = ds - 4864
	m.G0 = b
	if 33030144 <= uint32(b+2816) {
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dt-(b+2816)) < 131073 {
		goto h
	}
	Fn8678(m, b+2816)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	dv = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = 3
	f = Fn10114(m, l1, aC)
	a = m.M
	e = c + f
	jA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = jA
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bQ)
	if uint32(base.I32_wrap_i64(bQ)) < uint32(aC) {
		goto D
	}
	Fn10056(m, f)
	a = m.M
D:
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fr == 7 {
		goto E
	}
	g = 0
F:
	if g == 0 {
		h = dv
		goto G
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dw
G:
	if h == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(S)>>16) != h {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aD = c + dx
	aE = S & 65535
	aF = aE << 3
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fs
	jC = *(*float64)(unsafe.Add(a, uint32(aD+aF+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jC
H:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ai
	Fn10157(m, b+2768, b+2096, 214544, 3126120)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bT
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fw
	Fn9870(m, b+2560, b+2080, b+2064, b+2048)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bV
	bW = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bW
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bW
	Fn9906(m, b+2528, b+2032, b+2016)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(bX+-1) {
		goto I
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto j
	}
k:
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fT
	aI = 0
	jE = *(*float64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fU == 7 {
		goto J
	}
	i = aI
K:
	if i == 0 {
		j = aI
		goto L
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dK
L:
	if j == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(T)>>16) != j {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aJ = c + dL
	aK = T & 65535
	aL = aK << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fV
	jF = *(*float64)(unsafe.Add(a, uint32(aJ+aL+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jF
M:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b1
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fZ
	Fn9881(m, b+2560, b+1824, b+1808)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f1
	dO = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dO == 0 {
		goto N
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f5
	Fn9166(m, b+2560, b+1792, 111736, b+1776, 3126408, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f7
O:
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = f9
	aM = 0
	jG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ga == 7 {
		goto P
	}
	k = aM
Q:
	if k == 0 {
		l = aM
		goto R
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dQ
R:
	if l == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(U)>>16) != l {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aN = c + dR
	aO = U & 65535
	aP = aO << 3
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gb
	jH = *(*float64)(unsafe.Add(a, uint32(aN+aP+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jH
S:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b3
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gf
	Fn9881(m, b+2560, b+1744, b+1728)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gh
	dU = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dU == 0 {
		goto T
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gl
	Fn9166(m, b+2560, b+1712, 127048, b+1696, 3126552, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ak
	n = 0
	aQ = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(aQ)
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dW == n {
		goto U
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gq
	Fn9166(m, b+2560, b+1680, 127048, b+1664, 3126624, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b5
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gs
	jI = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto V
	}
	o = 0
W:
	if o == 0 {
		p = n
		goto X
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dY
X:
	if p == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(V)>>16) != p {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aR = c + dZ
	aS = V & 65535
	aT = aS << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gu
	jJ = *(*float64)(unsafe.Add(a, uint32(aR+aT+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jJ
Y:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = am
	b7 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = an
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b7
	Fn9870(m, b+2560, b+1632, b+1616, b+1600)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
b:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b9
	ca = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ca
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b9
	Fn9906(m, b+2448, b+1584, b+1568)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(cb+-1) {
		goto Z
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) != 1 {
		goto d
	}
aa:
	bA = 0
	j4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iI == 7 {
		goto ab
	}
	I = bA
ac:
	if I == 0 {
		J = bA
		goto ad
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eX
ad:
	if J == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[14])))
	if int32(uint32(ad)>>16) != J {
		goto o
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bB = c + eY
	bC = ad & 65535
	bD = bC << 3
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iJ
	j5 = *(*float64)(unsafe.Add(a, uint32(bB+bD+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j5
ae:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c3
	Fn10157(m, b+2560, b+1520, 214584, 3127848)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c5
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iN
	Fn9881(m, b+2560, b+1504, b+1488)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iP
	bE = 0
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iQ == 7 {
		goto af
	}
	K = bE
ag:
	if K == 0 {
		L = bE
		goto ah
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = e2
ah:
	if L == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[15])))
	if int32(uint32(ae)>>16) != L {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bF = c + e3
	bG = ae & 65535
	bH = bG << 3
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iR
	j7 = *(*float64)(unsafe.Add(a, uint32(bF+bH+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j7
ai:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = au
	c7 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c7
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = av
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c7
	Fn9870(m, b+2560, b+1456, b+1440, b+1424)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bI = 0
	j8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iW == 7 {
		goto aj
	}
	N = bI
ak:
	if N == 0 {
		O = bI
		goto al
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = e6
al:
	if O == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[16])))
	if int32(uint32(af)>>16) != O {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bJ = c + e7
	bK = af & 65535
	bL = bK << 3
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iX
	j9 = *(*float64)(unsafe.Add(a, uint32(bJ+bL+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j9
am:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aw
	c9 = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = da
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i3
	Fn9876(m, b+2560, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(fa)
	db = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = db
	Fn10056(m, f)
	a = m.M
	fb = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(fb)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = db
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i5
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[17]))
	fe = Fn10113(m, fd+1735, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(fe)
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ff = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ka))+12))
	if ff == fc {
		goto an
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dc
	Fn10157(m, b+2560, b+1328, 167048, 3129072)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ay
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i9
	Fn9870(m, b+2560, b+1312, b+1296, b+1280)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jb
ao:
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jj
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	kb = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto ap
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) != 1 {
		goto e
	}
r:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if fk == 0 {
		goto aq
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jp
	Fn9166(m, b+2560, b+1200, 139696, b+1184, 3129144, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jr
	bM = 0
	kc = *(*float64)(unsafe.Add(a, uint32(l2)))
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if js == 7 {
		goto ar
	}
	P = bM
as:
	if P == 0 {
		Q = bM
		goto at
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fm
at:
	if Q == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[18])))
	if int32(uint32(ah)>>16) != Q {
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bN = c + fn
	bO = ah & 65535
	bP = bO << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jt
	kd = *(*float64)(unsafe.Add(a, uint32(bN+bP+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = kd
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aB
	de = 4681621555023708160
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aB
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = df
	Fn9876(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	fp = m.ExcPending
	if fp == 0 {
		m.G0 = b + 4864
		return
	}
a:
	return
E:
	g = base.I32_trunc_sat_f64_u(jB)
	goto F
i:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fu
	Fn9162(m, b+2560, b+2112, 268120, 3126048)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto H
N:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 37
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(aG)
	aH = c + aG
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	jD = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = jD
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bY
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fD
	Fn10157(m, b+2752, b+1984, 376, 3126192)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fF
	Fn8763(m, b+2496, b+1968)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bZ
	b0 = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bZ
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fJ
	Fn9218(m, b+2736, b+1952, b+1936, b+1920)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fN
	Fn9881(m, b+2720, b+1904, b+1888)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dH == 0 {
		goto au
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fR
	Fn9166(m, b+2704, b+1872, 111736, b+1856, 3126264, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
I:
	if bX == 0 {
		goto k
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fA
	dC = Fn10003(m, b+2000)
	a = m.M
	if dC == 0 {
		goto k
	}
	goto j
au:
	Fn10017(m, 42, 96824)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	i = base.I32_trunc_sat_f64_u(jE)
	goto K
l:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fX
	Fn9162(m, b+2560, b+1840, 269720, 3126336)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto M
P:
	k = base.I32_trunc_sat_f64_u(jG)
	goto Q
m:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gd
	Fn9162(m, b+2560, b+1760, 244960, 3126480)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto S
T:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	o = base.I32_trunc_sat_f64_u(jI)
	goto W
n:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gw
	Fn9162(m, b+2560, b+1648, 268080, 3126696)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto Y
d:
	aV = 0
	jK = *(*float64)(unsafe.Add(a, uint32(l2)))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gD == 7 {
		goto av
	}
	q = aV
aw:
	if q == 0 {
		r = aV
		goto ax
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = d4
ax:
	if r == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+3126768+r<<2&28)))
	if int32(uint32(W)>>16) != r {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aW = c + d5
	aX = W & 65535
	aY = aX << 3
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gE
	jL = *(*float64)(unsafe.Add(a, uint32(aW+aY+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jL
ay:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cc
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gI
	Fn9881(m, b+2656, b+1072, b+1056)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ce
	cf = 4635541022703616000
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cf
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ce
	Fn9906(m, b+2416, b+1040, b+1024)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cg+-1) {
		goto az
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto v
	}
w:
	bj = 0
	jW = *(*float64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hX == 7 {
		goto aA
	}
	A = bj
aB:
	if A == 0 {
		B = bj
		goto aC
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eD
aC:
	if B == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+3127416+B<<2&28)))
	if int32(uint32(aa)>>16) != B {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bk = c + eE
	bl = aa & 65535
	bm = bl << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hY
	jX = *(*float64)(unsafe.Add(a, uint32(bk+bm+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jX
aD:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cK
	cM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cM
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(bo)
	bp = c + bo
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+944)))
	jY = *(*float64)(unsafe.Add(a, uint32(bp)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cN
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h1
	Fn10157(m, b+2560, b+336, 276304, 3127488)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cP
	cQ = 4638566878703255552
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cQ
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cR
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	Fn9876(m, b+2560, b+320, b+304, b+288, b+272)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h7
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	eI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jZ))+12))
	if eI == 0 {
		goto aE
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	Fn10157(m, b+2560, b+256, 111680, 3127560)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cU
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h9
	bq = 0
	j0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ia == 7 {
		goto aF
	}
	C = bq
aG:
	if C == 0 {
		D = bq
		goto aH
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eK
aH:
	if D == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3127632+D<<2&28)))
	if int32(uint32(ab)>>16) != D {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	br = c + eL
	bs = ab & 65535
	bt = bs << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ib
	j1 = *(*float64)(unsafe.Add(a, uint32(br+bt+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j1
aI:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aq
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cW
	cX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ii
	Fn9876(m, b+2560, b+224, b+208, b+192, b+176)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cZ
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn9870(m, b+2560, b+160, b+144, b+128)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = io
	goto b
Z:
	if cb == 0 {
		goto d
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gC
	d3 = Fn10003(m, b+1552)
	a = m.M
	if d3 != 0 {
		goto aa
	}
	goto d
av:
	q = base.I32_trunc_sat_f64_u(jK)
	goto aw
u:
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gG
	Fn9162(m, b+2560, b+1088, 244960, 3126768)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto ay
v:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gO
	Fn9907(m, b+2560, b+992)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gQ
	aZ = 0
	jM = *(*float64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gR == 7 {
		goto aJ
	}
	s = aZ
aK:
	if s == 0 {
		t = aZ
		goto aL
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eb
aL:
	if t == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+3126840+t<<2&28)))
	if int32(uint32(X)>>16) != t {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	a0 = c + ec
	a1 = X & 65535
	a2 = a1 << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gS
	jN = *(*float64)(unsafe.Add(a, uint32(a0+a2+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jN
aM:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ao
	ch = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ao
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gV
	Fn9870(m, b+2384, b+960, b+944, b+928)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(cj+-1) {
		goto aN
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto f
	}
c:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hn
	jT = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	er = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jT))+12))
	if er == 0 {
		goto aO
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ct
	Fn10157(m, b+2560, b+720, 111680, 3127200)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(be)
	bf = c + be
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	jU = *(*float64)(unsafe.Add(a, uint32(bf)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cx
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ho
	Fn10157(m, b+2640, b+704, 376, 3127272)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hq
	Fn8763(m, b+2320, b+688)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cy
	cz = 4688513706223468544
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hu
	Fn9218(m, b+2624, b+672, b+656, b+640)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hx
	Fn9870(m, b+2560, b+624, b+608, b+592)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cB
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cA
	Fn9870(m, b+2784, b+576, b+560, b+544)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
az:
	if cg == 0 {
		goto w
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gM
	d9 = Fn10003(m, b+1008)
	a = m.M
	if d9 == 0 {
		goto w
	}
	goto v
aJ:
	s = base.I32_trunc_sat_f64_u(jM)
	goto aK
z:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gU
	Fn9162(m, b+2560, b+976, 267832, 3126840)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aM
f:
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ck
	cl = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cl
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ck
	Fn9906(m, b+2352, b+896, b+880)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(cm+-1) {
		goto aP
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		goto g
	}
	goto c
aN:
	if cj == 0 {
		goto f
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gY
	ef = Fn10003(m, b+912)
	a = m.M
	if ef != 0 {
		goto c
	}
	goto f
g:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g4
	a3 = 0
	jO = *(*float64)(unsafe.Add(a, uint32(l2)))
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g5 == 7 {
		goto aQ
	}
	u = a3
aR:
	if u == 0 {
		v = a3
		goto aS
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ei
aS:
	if v == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+3126912+v<<2&28)))
	if int32(uint32(Y)>>16) != v {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	a4 = c + ej
	a5 = Y & 65535
	a6 = a5 << 3
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g6
	jP = *(*float64)(unsafe.Add(a, uint32(a4+a6+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jP
aT:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cn
	cp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cp
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c+a7)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(a8)
	a9 = c + a8
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+944)))
	jQ = *(*float64)(unsafe.Add(a, uint32(a9)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cq
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g9
	Fn10157(m, b+2608, b+832, 275576, 3126984)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ba = 0
	jR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto aU
	}
	w = ba
aV:
	if w == 0 {
		x = ba
		goto aW
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = em
aW:
	if x == 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+3127056+x<<2&28)))
	if int32(uint32(Z)>>16) != x {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bb = c + en
	bc = Z & 65535
	bd = bc << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hb
	jS = *(*float64)(unsafe.Add(a, uint32(bb+bd+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jS
aX:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	Fn10157(m, b+2576, b+800, 245552, 3127128)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hg
	Fn9876(m, b+2560, b+784, b+768, b+752, b+736)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto c
aP:
	if cm == 0 {
		goto g
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g2
	eh = Fn10003(m, b+864)
	a = m.M
	if eh != 0 {
		goto c
	}
	goto g
aQ:
	u = base.I32_trunc_sat_f64_u(jO)
	goto aR
A:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g8
	Fn9162(m, b+2560, b+848, 245448, 3126912)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto aT
aU:
	w = base.I32_trunc_sat_f64_u(jR)
	goto aV
B:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hd
	Fn9162(m, b+2560, b+816, 245536, 3127056)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aX
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bg)
	bh = c + bg
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	jV = *(*float64)(unsafe.Add(a, uint32(bh)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cC
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hF
	Fn10157(m, b+2560, b+528, 376, 3127344)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	Fn8763(m, b+2288, b+512)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cF
	cG = 4688513706223468544
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hJ
	Fn9218(m, b+2560, b+496, b+480, b+464)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cH
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hK
	Fn9870(m, b+2560, b+448, b+432, b+416)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hP
	y = Fn10049(m, aU, 72)
	a = m.M
	z = c + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hR
	Fn10109(m, y, bi, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(y)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hU
	Fn9301(m, b+2560, b+384, b+368)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hW
	goto b
aA:
	A = base.I32_trunc_sat_f64_u(jW)
	goto aB
x:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h0
	Fn9162(m, b+2560, b+352, 267928, 3127416)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aD
aE:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iq
	bu = 0
	j2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto aY
	}
	E = bu
aZ:
	if E == 0 {
		F = bu
		goto a0
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eP
a0:
	if F == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+3127704+F<<2&28)))
	if int32(uint32(ac)>>16) != F {
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bv = c + eQ
	bw = ac & 65535
	bx = bw << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = is
	j3 = *(*float64)(unsafe.Add(a, uint32(bv+bx+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j3
a1:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = as
	c0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c0
	c1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iy
	Fn9876(m, b+2560, b+96, b+80, b+64, b+48)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iA
	G = Fn10049(m, aU, 72)
	a = m.M
	H = c + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	by = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + by
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iC
	Fn10109(m, G, bz, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(G)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = iF
	Fn9301(m, b+2560, b+by, b)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iH
	goto b
aF:
	C = base.I32_trunc_sat_f64_u(j0)
	goto aG
y:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = id
	Fn9162(m, b+2560, b+240, 277328, 3127632)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aI
aY:
	E = base.I32_trunc_sat_f64_u(j2)
	goto aZ
C:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iu
	Fn9162(m, b+2560, b+112, 277328, 3127704)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto a1
ab:
	I = base.I32_trunc_sat_f64_u(j4)
	goto ac
o:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iL
	Fn9162(m, b+2560, b+1536, 268120, 3127776)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto ae
af:
	K = base.I32_trunc_sat_f64_u(j6)
	goto ag
p:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iT
	Fn9162(m, b+2560, b+1472, 268080, 3127920)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto ai
aj:
	N = base.I32_trunc_sat_f64_u(j8)
	goto ak
q:
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iZ
	Fn9162(m, b+2560, b+1408, 245008, 3127992)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto am
an:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = R
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	Fn9190(m, b+2560, b+1264, b+1248, b+1232)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jh
	goto ao
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4684637515418697728
	goto r
ap:
	if ag&255 == 0 {
		goto e
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jl
	fj = Fn10003(m, b+1216)
	a = m.M
	if fj != 0 {
		goto r
	}
	goto e
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	P = base.I32_trunc_sat_f64_u(kc)
	goto as
s:
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jv
	Fn9162(m, b+2560, b+1168, 245008, 3129216)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var di, b, dj, dk, dl, aQ, c, e, dm, D, ak, dn, aR, aS, aT, do int32
	var dp, dq, E, al, dr, aU, aV, aW, ds, dt, du, F, am, dv, aX, aY int32
	var aZ, dw, dx, a0, G, dy, H, an, dz, a1, a2, a3, dA, dB, a4, I int32
	var dC, J, ao, dD, a5, a6, a7, dE, dF, a8, K, dG, L, ap, dH, a9 int32
	var ba, bb, dI, dJ, bc, u, dK, N, aq, dL, bd, be, bf, dM, dN, i int32
	var dO, dP, bg, O, dQ, bh, dR, dS, v, P, dT, g, bi, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, Q, ar, d2, bj, bk, bl, bm, d3, d4, d5, d6 int32
	var d7, R, as, d8, bn, bo, bp, bq, d9, ea, S, at, eb, br, bs, bt int32
	var ec, ed, ee, ef, eg, eh, w, T, ei, h, bu, ej, ek, el, em, bv int32
	var en, eo, ep, eq, bw, x, er, U, au, es, bx, by, bz, bA, et, bB int32
	var V, eu, W, av, ev, bC, bD, bE, ew, ex, ey, ez, eA, X, eB, eC int32
	var eD, eE, eF, eG, bF, k, bG, aw, eH, eI, eJ, eK, eL, eM, eN, bH int32
	var Y, eO, Z, ax, eP, bI, bJ, bK, eQ, eR, ay, bL, bM, l, az, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, aA, e3, e4, e5, bN, aa int32
	var e6, ab, aB, e7, bO, bP, bQ, e8, e9, fa, bR, ac, bS, aC, y, bT int32
	var fb, fc, fd, fe, ff, fg, bU, n, bV, aD, fh, fi, fj, fk, fl, fm int32
	var fn, bW, bX, fo, fp int32
	var d, bY, fq, fr, j, bZ, fs, ft, fu, fv, ad, fw, fx, fy, fz, ae int64
	var fA, fB, fC, fD, aE, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, b0, fT, fU, fV, fW, fX, b1, fY, fZ, f0, f1, f2 int64
	var f3, b2, f4, f5, f6, f7, f8, f9, ga, gb, gc, b3, gd, ge, gf, gg int64
	var gh, gi, gj, gk, b4, b5, b6, b7, gl, aF, b8, b9, gm, gn, ca, gp int64
	var gq, gr, gs, cb, cc, gt, gu, cd, ce, cf, af, cg, ch, ci, cj, ck int64
	var gv, gw, cl, gx, gy, gz, gA, gB, gC, cm, gD, gE, gF, gG, cn, gH int64
	var gI, aG, gJ, gK, gL, gM, co, gN, gO, gP, gQ, gR, gS, gT, cp, gU int64
	var gV, gW, gX, cq, gY, gZ, g0, g1, g2, g3, cr, cs, g4, g5, ct, cu int64
	var cv, g6, aH, cw, cx, g7, g8, g9, ha, hb, cy, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, cz, cA, aI, cB, cC, hm, hn, ho, hp, cD, hq int64
	var hr, hs, cE, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, cF, hD, hE int64
	var hF, hG, o, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int64
	var hU, hV, hW, hX, hY, cG, cH, hZ, cI, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, cJ, cK, aJ, aK, p, h9, aL, cL, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, t, ag, ip, iq, ir, is, it, iu int64
	var iv, iw, ix, aM, iy, iz, cM, iA, cN, cO, iB, iC, iD, iE, iF, iG int64
	var cP, cQ, ah, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, q, cR, cS int64
	var iR, cT, iS, iT, iU, cU, iV, cV, iW, iX, iY, iZ, cW, ai, cX, cY int64
	var cZ, c0, c1, i0, i1, i2, i3, r, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, c2, c3, jg, c4, jh, ji, jj, aj, jk, jl, jm, jn int64
	var jo, jp, jq, jr, js, jt int64
	var c5, c6, s, ju, jv, jw, jx, aN, jy, jz, z, jA, c7, c8, jB, jC float64
	var jD, aO, c9, jE, A, jF, da, db, jG, jH, jI, jJ, jK, dc, dd, jL float64
	var f, de, jM, jN, jO, jP, jQ, jR, jS, jT, df, jU, jV, dg, jW, B float64
	var aP, dh, jX, jY, jZ, j0, j1, C, j2, j3 float64
	_ = eB
	di = m.G0
	b = di - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2272) {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dj-(b+2272)) < 131073 {
		goto r
	}
	Fn8678(m, b+2272)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bY+-1) {
		goto af
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto s
	}
t:
	Fn10017(m, 42, 441144)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(j) == 0 {
		goto ag
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	aQ = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == 7 {
		goto ah
	}
	e = aQ
ai:
	if e == 0 {
		D = aQ
		goto aj
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	D = dm
aj:
	if D == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[23])))
	if int32(uint32(ak)>>16) != D {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aR = c + dn
	aS = ak & 65535
	aT = aS << 3
	*(*int64)(unsafe.Add(a, uint32(aR+aT+ak&65528)+8)) = 0
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))) = uint8(do)
ak:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ad
	if e != 0 {
		goto al
	}
	E = 0
am:
	if E == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[24])))
	if int32(uint32(al)>>16) != E {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aU = c + dr
	aV = al & 65535
	aW = aV << 3
	*(*int64)(unsafe.Add(a, uint32(aU+aW+al&65528)+8)) = 0
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))) = uint8(ds)
an:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ae
	if e != 0 {
		goto ao
	}
	F = 0
ap:
	if F == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[25])))
	if int32(uint32(am)>>16) != F {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aX = c + dv
	aY = am & 65535
	aZ = aY << 3
	*(*int64)(unsafe.Add(a, uint32(aX+aZ+am&65528)+8)) = 0
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))) = uint8(dw)
aq:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aE
	a0 = 0
	ju = *(*float64)(unsafe.Add(a, uint32(l3)))
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fE == 7 {
		goto ar
	}
	G = a0
as:
	if G == 0 {
		H = a0
		goto at
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dy
at:
	if H == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[26])))
	if int32(uint32(an)>>16) != H {
		goto x
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	a1 = c + dz
	a2 = an & 65535
	a3 = a2 << 3
	*(*int64)(unsafe.Add(a, uint32(a1+a3+an&65528)+8)) = 0
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))) = uint8(dA)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 0
	a4 = 0
	jv = *(*float64)(unsafe.Add(a, uint32(l3)))
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fJ == 7 {
		goto av
	}
	I = a4
aw:
	if I == 0 {
		J = a4
		goto ax
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dC
ax:
	if J == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[27])))
	if int32(uint32(ao)>>16) != J {
		goto y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	a5 = c + dD
	a6 = ao & 65535
	a7 = a6 << 3
	*(*int64)(unsafe.Add(a, uint32(a5+a7+ao&65528)+8)) = 0
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))) = uint8(dE)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 0
	a8 = 0
	jw = *(*float64)(unsafe.Add(a, uint32(l3)))
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fO == 7 {
		goto az
	}
	K = a8
aA:
	if K == 0 {
		L = a8
		goto aB
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dG
aB:
	if L == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[28])))
	if int32(uint32(ap)>>16) != L {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	a9 = c + dH
	ba = ap & 65535
	bb = ba << 3
	*(*int64)(unsafe.Add(a, uint32(a9+bb+ap&65528)+8)) = 0
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))) = uint8(dI)
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 0
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b0
	bc = 0
	jx = *(*float64)(unsafe.Add(a, uint32(l3)))
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fT == b0 {
		goto aD
	}
	u = bc
aE:
	if u == 0 {
		N = bc
		goto aF
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	N = dK
aF:
	if N == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[29])))
	if int32(uint32(aq)>>16) != N {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bd = c + dL
	be = aq & 65535
	bf = be << 3
	*(*int64)(unsafe.Add(a, uint32(bd+bf+aq&65528)+8)) = 0
	dM = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))) = uint8(dM)
	Fn10056(m, u)
	a = m.M
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 37
	aN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aN
	i = c + l1
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	jy = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b1
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fY
	Fn10157(m, b+2208, b+1488, 440192, 3771312)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f2
	Fn10157(m, b+2176, b+1472, 437960, 3771384)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	Fn9120(m, b+2160, 2)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bg = base.I32_trunc_sat_f64_u(z)
	O = c + bg
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(f3)
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = jz
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(dQ)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if bh != 0 {
		goto aH
	}
	dR = Fn10115(m, 440888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(dR)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b2
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f6
	Fn9394(m, b+4352, b+1456, 2260248, b+1440)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
aI:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f8
	v = b + 1984
	P = b + 1424
	dT = m.G0
	g = dT - 48
	m.G0 = g
	bi = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bi == 6 {
		goto aJ
	}
	if bi != 33 {
		goto aK
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ga
	Fn8721(m, g+32, g+16)
	a = m.M
	gb = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = gc
	Fn8779(m, v, g)
	a = m.M
B:
	m.G0 = g + 48
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(b3+-1) {
		goto aL
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto C
	}
D:
	Fn10017(m, 42, 243456)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if bY == 0 {
		goto t
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fr
	dl = Fn10003(m, b+1728)
	a = m.M
	if dl == 0 {
		goto t
	}
	goto s
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aA&-129 != 67 {
		goto aM
	}
	iw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ix
	Fn10157(m, b+4352, b+128, 440944, 3772536)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aP
	if 1 < uint64(aM+-1) {
		goto aN
	}
	dh = float64(0)
	if base.F64_gt(aP, dh)|base.F64_lt(aP, dh) != 1 {
		goto g
	}
c:
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jt
	m.G0 = b + 4368
	return
h:
	Fn10017(m, 42, 243456)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cE
	goto b
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	e = base.I32_trunc_sat_f64_u(s)
	goto ai
u:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fv
	Fn9166(m, b+4352, b+1712, 440760, b+1696, 3770808, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ak
al:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	E = dq
	goto am
v:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fz
	Fn9166(m, b+4352, b+1680, 440768, b+1664, 3770880, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto an
ao:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	F = du
	goto ap
w:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fD
	Fn9166(m, b+4352, b+1648, 440784, b+1632, 3770952, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aq
ar:
	G = base.I32_trunc_sat_f64_u(ju)
	goto as
x:
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fI
	Fn9166(m, b+4352, b+1616, 440808, b+1600, 3771024, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto au
av:
	I = base.I32_trunc_sat_f64_u(jv)
	goto aw
y:
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fN
	Fn9166(m, b+4352, b+1584, 440824, b+1568, 3771096, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto ay
az:
	K = base.I32_trunc_sat_f64_u(jw)
	goto aA
z:
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fS
	Fn9166(m, b+4352, b+1552, 440848, b+1536, 3771168, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto aC
aD:
	u = base.I32_trunc_sat_f64_u(jx)
	goto aE
A:
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fX
	Fn9166(m, b+4352, b+1520, 440872, b+1504, 3771240, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aG
aH:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(bh)
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	jA = *(*float64)(unsafe.Add(a, uint32(P)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+base.I32_trunc_sat_f64_u(jA))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(dW)>>4) & 1)
	goto B
aK:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto B
C:
	Fn9120(m, b+2144, 4)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gg
	Fn10157(m, b+2128, b+1392, 376, 3771456)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gk
	Fn9306(m, b+4352, b+1376, b+1360)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	b5 = b4 + -1
	if 3 < uint64(b5) {
		goto i
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aO
	}
	b6 = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(b6) {
		goto aP
	}
	b7 = b6
aQ:
	aF = b7
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aF
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b9
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	Fn9895(m, b+2112, b+1344, b+1328, b+1312, 1, b+1976)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	if e != 0 {
		goto aR
	}
	Q = 0
aS:
	if Q == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[34])))
	if int32(uint32(ar)>>16) != Q {
		goto G
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	bj = c + d2
	bk = ar & 65535
	bl = 3
	bm = bk << (uint(bl) % 32)
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(bj+bm+ar&65528)+8)) = jB
	*(*uint8)(unsafe.Add(a, uint32(bj+bk+bm&524224))) = uint8(ca)
	if uint32(base.I32_wrap_i64(ca)) < uint32(bl) {
		goto H
	}
	Fn10056(m, e)
	a = m.M
H:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cb
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gu
	Fn10157(m, b+2256, b+1264, 440912, 3771600)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if cd == 0 {
		goto aT
	}
	if cd != 7 {
		goto I
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(jC) != 0 {
		goto I
	}
aT:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ce
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
	if e != 0 {
		goto aV
	}
	R = 0
aW:
	if R == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[35])))
	if int32(uint32(as)>>16) != R {
		goto J
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	d8 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	bn = c + d8
	bo = as & 65535
	bp = 3
	bq = bo << (uint(bp) % 32)
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(bn+bq+as&65528)+8)) = jD
	*(*uint8)(unsafe.Add(a, uint32(bn+bo+bq&524224))) = uint8(cl)
	if uint32(base.I32_wrap_i64(cl)) < uint32(bp) {
		goto K
	}
	Fn10056(m, e)
	a = m.M
K:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = s
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cm
	if e != 0 {
		goto aX
	}
	S = 0
aY:
	if S == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[36])))
	if int32(uint32(at)>>16) != S {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	br = c + eb
	bs = at & 65535
	bt = bs << 3
	*(*int64)(unsafe.Add(a, uint32(br+bt+at&65528)+8)) = 0
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))) = uint8(ec)
aZ:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cn
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gI
	Fn10157(m, b+4352, b+1104, 440944, 3771816)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aO
	if 1 < uint64(aG+-1) {
		goto a0
	}
	c9 = float64(0)
	if base.F64_gt(aO, c9)|base.F64_lt(aO, c9) == 1 {
		goto M
	}
	goto b
aL:
	if b3 == 0 {
		goto D
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ge
	dX = Fn10003(m, b+1408)
	a = m.M
	if dX == 0 {
		goto D
	}
	goto C
i:
	aF = b4<<43 | base.I64_extend_i32_u(bg) | -2251799813685248
	goto F
aO:
	if base.F64_ge(z, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto i
	}
a1:
	gl = Fn9997(m, z)
	a = m.M
	aF = gl
	goto F
aP:
	b7 = 9221120237041090560
	goto aQ
aR:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	Q = d1
	goto aS
G:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gs
	Fn9166(m, b+4352, b+1296, 440760, b+1280, 3771528, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto H
I:
	cf = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cf
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = af
	cg = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = af
	Fn9329(m, b+4352, b+1248, b+1232)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ci
	cj = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ch
	Fn9898(m, b+2224, b+1216, b+1200, b+1184)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aU
aV:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	R = d7
	goto aW
J:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gA
	Fn9166(m, b+4352, b+1168, 440784, b+1152, 3771672, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto K
aX:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	S = ea
	goto aY
L:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gG
	Fn9166(m, b+4352, b+1136, 440768, b+1120, 3771744, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aZ
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = aN
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gM
	co = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	jE = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = co
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gN
	Fn10157(m, b+2192, b+1072, 438432, 3771888)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gR
	Fn10157(m, b+4352, b+1056, 440944, 3771960)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gT
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	A = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	w = b + 1912
	T = b + 1040
	ei = m.G0
	h = ei - 48
	m.G0 = h
	bu = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bu == 6 {
		goto a2
	}
	if bu != 33 {
		goto a3
	}
	gU = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gV
	Fn8721(m, h+32, h+16)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = gX
	Fn8779(m, w, h)
	a = m.M
N:
	m.G0 = h + 48
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	if 1 < uint64(cq+-1) {
		goto a4
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto O
	}
	goto h
a0:
	if aG == 0 {
		goto b
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gK
	ef = Fn10003(m, b+1088)
	a = m.M
	if ef == 0 {
		goto b
	}
	goto M
a2:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	jF = *(*float64)(unsafe.Add(a, uint32(T)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+base.I32_trunc_sat_f64_u(jF))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(el)>>4) & 1)
	goto N
a3:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto N
O:
	bv = b + 4352
	Fn9120(m, bv, 4)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g3
	Fn10157(m, bv, b+1008, 376, 3772032)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cs
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	Fn9306(m, b+4352, b+992, b+976)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ct = cp + -1
	if 3 < uint64(ct) {
		goto j
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto a5
	}
	cu = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(cu) {
		goto a6
	}
	cv = cu
a7:
	aH = cv
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aH
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cx
	Fn9895(m, b+4352, b+960, b+944, b+928, 1, b+1904)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ha
	eq = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if eq == 0 {
		goto a8
	}
	bw = 0
	jG = *(*float64)(unsafe.Add(a, uint32(l3)))
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hb == 7 {
		goto a9
	}
	x = bw
ba:
	if x == 0 {
		U = bw
		goto bb
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	U = er
bb:
	if U == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[37])))
	if int32(uint32(au)>>16) != U {
		goto Q
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	es = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bx = c + es
	by = au & 65535
	bz = 3
	bA = by << (uint(bz) % 32)
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(bx+bA+au&65528)+8)) = jH
	*(*uint8)(unsafe.Add(a, uint32(bx+by+bA&524224))) = uint8(cy)
	if uint32(base.I32_wrap_i64(cy)) < uint32(bz) {
		goto R
	}
	Fn10056(m, x)
	a = m.M
R:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hh
	bB = 0
	jI = *(*float64)(unsafe.Add(a, uint32(l3)))
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hi == 7 {
		goto bc
	}
	V = bB
bd:
	if V == 0 {
		W = bB
		goto be
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = eu
be:
	if W == 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[38])))
	if int32(uint32(av)>>16) != W {
		goto S
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bC = c + ev
	bD = av & 65535
	bE = bD << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = hj
	jJ = *(*float64)(unsafe.Add(a, uint32(bC+bE+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jJ
bf:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cz
	Fn10157(m, b+4352, b+864, 437760, 3772248)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aI
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cB
	cC = aI & 4294967295
	if cC != 72 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ey = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jK))))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(ey)
bh:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cD+-1) {
		goto bi
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) != 1 {
		goto b
	}
bj:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	X = base.I32_wrap_i64(cC)
	eB = base.B2i32(X != 72)
	cE = hs
	f = float64(0)
	de = jL
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = f
	if X != 72 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	eC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jM))))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(eC)
bm:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if hx != 1 {
		goto T
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if hy != 1 {
		goto T
	}
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_lt(jN, jO) != 0 {
		goto U
	}
	goto E
a4:
	if cq == 0 {
		goto h
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gZ
	em = Fn10003(m, b+1024)
	a = m.M
	if em == 0 {
		goto h
	}
	goto O
j:
	aH = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto P
a5:
	if base.F64_ge(A, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto j
	}
bn:
	g6 = Fn9997(m, A)
	a = m.M
	aH = g6
	goto P
a6:
	cv = 9221120237041090560
	goto a7
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	x = base.I32_trunc_sat_f64_u(jG)
	goto ba
Q:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hf
	Fn9166(m, b+4352, b+912, 440872, b+896, 3772104, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto R
bc:
	V = base.I32_trunc_sat_f64_u(jI)
	goto bd
S:
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hl
	Fn9162(m, b+4352, b+880, 440872, 3772176)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto bf
bg:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hn
	Fn9872(m, b+4352, b+848)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hp
	goto bh
bi:
	if cD == 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hr
	eA = Fn10003(m, b+832)
	a = m.M
	if eA == 0 {
		goto b
	}
	goto bj
bl:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hu
	Fn9872(m, b+4352, b+816)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hw
	goto bm
U:
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	jP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hD
	Fn10157(m, b+4352, b+768, 440336, 3772320)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hE
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = jQ
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hG
	if X != 72 {
		goto bo
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto V
	}
	k = base.I32_trunc_sat_f64_u(f)
bp:
	if 2147483646 < uint32(k) {
		goto W
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto W
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bG = base.I32_trunc_sat_f64_u(jR)
	aw = c + bG
	eH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(eH) <= uint32(k) {
		goto k
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(eI) <= uint32(k) {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+eJ+k<<3)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
l:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cH
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hZ
	if base.I32_wrap_i64(cH) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bG)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cI
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h0
	Fn9424(m, b+2096, b+656, k)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
br:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h2
m:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h4
	bH = 0
	jS = *(*float64)(unsafe.Add(a, uint32(l3)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h5 == 7 {
		goto bs
	}
	Y = bH
bt:
	if Y == 0 {
		Z = bH
		goto bu
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = eO
bu:
	if Z == 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3772392+Z<<2&28)))
	if int32(uint32(ax)>>16) != Z {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	bI = c + eP
	bJ = ax & 65535
	bK = bJ << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = h6
	jT = *(*float64)(unsafe.Add(a, uint32(bI+bK+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jT
bv:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	Fn10157(m, b+2048, b+624, 437976, 3772464)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aJ = 0
	df = float64(0)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if aK == aJ {
		t = aJ
		B = df
		goto d
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ay = base.I32_trunc_sat_f64_u(jU)
	if aK != 7 {
		goto bw
	}
	if ay == 0 {
		t = aJ
		B = df
		goto d
	}
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = f
	bL = base.I32_wrap_i64(aK)
	if bL != 72 {
		goto bx
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	l = base.I32_trunc_sat_f64_u(f)
by:
	if 2147483646 < uint32(l) {
		goto Z
	}
	if base.F64_ne(f, base.F64_convert_i32_u(l)) != 0 {
		goto Z
	}
	az = c + ay
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eS) <= uint32(l) {
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(eT) <= uint32(l) {
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+eU+l<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bz
	}
	t = 1
	B = base.F64_reinterpret_i64(p)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = B
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ag
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iv
	Fn9933(m, b+4352, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cE = 37
	f = base.F64_add(f, float64(1))
	de = aN
	goto bk
T:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hC
	eE = Fn10149(m, b+800, b+784)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != -1 {
		goto E
	}
	goto U
k:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cG
	goto l
bo:
	if X&-129 != 67 {
		goto bA
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hQ
	Fn9060(m, b+4352, b+720, b+704)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hS
	goto m
V:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bB
	}
	bF = 0
bC:
	k = bF
	goto bp
bB:
	bF = -1
	goto bC
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hK
	Fn9878(m, b+4352, b+688, b+672)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hM
	goto m
bq:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
bA:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hW
	Fn9878(m, b+4352, b+752, b+736)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hY
	goto m
bs:
	Y = base.I32_trunc_sat_f64_u(jS)
	goto bt
X:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h8
	Fn9162(m, b+4352, b+640, 440872, 3772392)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bv
f:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	t = io
	B = jW
	goto d
bx:
	if bL&-129 != 67 {
		goto bD
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ij
	Fn9060(m, b+4352, b+576, b+560)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto f
Y:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bE
	}
	bM = 0
bF:
	l = bM
	goto by
bE:
	bM = -1
	goto bF
Z:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ie
	Fn9878(m, b+4352, b+544, b+528)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ay)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cL
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ia
	Fn9424(m, b+4352, b+512, l)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto f
bz:
	if p&4398046511104 == 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	jV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aL = h9
	dg = jV
bH:
	if base.I32_wrap_i64(aL) != 0 {
		t = aL
		B = dg
		goto d
	}
	goto e
bG:
	aL = int64(uint64(p)>>43) & 255
	dg = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto bH
bD:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = in
	Fn9878(m, b+4352, b+608, b+592)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto f
aM:
	if uint32(aA&-5) < 3 {
		goto c
	}
	iN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iO
	Fn9551(m, b+4352, b+416)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iQ
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bR = base.I32_trunc_sat_f64_u(j0)
	ac = c + bR
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bS < 1 {
		goto c
	}
	aC = c
	y = 0
	bT = bS
bI:
	if uint32(bT) <= uint32(y) {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(fb) <= uint32(y) {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aC+fc)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = q
o:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cS
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iR
	if base.I32_wrap_i64(cS) != 0 {
		goto bK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(bR)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cT
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iS
	Fn9424(m, b+4352, b+400, y)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iU
bK:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iV
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j1 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iW
	C = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	Fn10157(m, b+4352, b+384, 440336, 3772752)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iX
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = j2
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iZ
	cW = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cW
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ai
	cX = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	Fn9329(m, b+4352, b+368, b+352)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cZ
	c0 = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	Fn9898(m, b+4352, b+336, b+320, b+304)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = i3
	if aA != 72 {
		goto aa
	}
	if cU != 1 {
		goto aa
	}
	if base.F64_gt(C, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(C)
bL:
	if 2147483646 < uint32(n) {
		goto ac
	}
	if base.F64_ne(C, base.F64_convert_i32_u(n)) != 0 {
		goto ac
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	bV = base.I32_trunc_sat_f64_u(j3)
	aD = c + bV
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(fh) <= uint32(n) {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(fi) <= uint32(n) {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+fj+n<<3)))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = r
q:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c3
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jg
	if base.I32_wrap_i64(c3) != 0 {
		goto bN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(bV)
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jh
	Fn9424(m, b+2064, b+224, n)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
bN:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jj
ad:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jr
	Fn9933(m, b+4352, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bW = y + 1
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bW < bX {
		aC = aC + 8
		y = bW
		bT = bX
		goto bI
	}
	goto c
g:
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	jX = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iA
	Fn10157(m, b+4352, b+96, 440336, 3772608)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cN
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iC
	bN = 0
	jY = *(*float64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iD == 7 {
		goto bO
	}
	aa = bN
bP:
	if aa == 0 {
		ab = bN
		goto bQ
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = e6
bQ:
	if ab == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[39])))
	if int32(uint32(aB)>>16) != ab {
		goto ae
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	bO = c + e7
	bP = aB & 65535
	bQ = bP << 3
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = iE
	jZ = *(*float64)(unsafe.Add(a, uint32(bO+bQ+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jZ
bR:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cQ
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ah
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	iL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iM
	Fn9933(m, b+4352, b+64, b+48, b+32, b+16, b)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto c
aN:
	if aM == 0 {
		goto g
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iz
	e4 = Fn10003(m, b+112)
	a = m.M
	if e4 != 0 {
		goto c
	}
	goto g
bO:
	aa = base.I32_trunc_sat_f64_u(jY)
	goto bP
ae:
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iG
	Fn9162(m, b+4352, b+80, 440784, 3772680)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bR
n:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cR
	goto o
bJ:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
p:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c2
	goto q
aa:
	ja = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jd
	Fn9878(m, b+4352, b+288, b+272)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jf
	goto ad
ab:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bS
	}
	bU = 0
bT:
	n = bU
	goto bL
bS:
	bU = -1
	goto bT
ac:
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i7
	Fn9878(m, b+4352, b+256, b+240)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i9
	goto ad
bM:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dp, b, dq, dr, ds, aH, c, f, dt, g, X, du, aI, aJ, aK, dv int32
	var dw, dx, dy, h, aL, dz, dA, i, dB, j, Y, dC, aM, aN, aO, dD int32
	var dE, aP, k, dF, l, Z, dG, aQ, aR, aS, dH, dI, dJ, dK, dL, aT int32
	var dM, aU, dN, n, o, aV, dO, dP, aW, dQ, aX, p, dR, q, aa, dS int32
	var aY, aZ, a0, dT, dU, dV, a1, a2, r, s, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, a3, t, d4, u, ab, d5, a4, a5, a6, d6, d7, d8, d9, a7 int32
	var v, ea, w, ac, eb, a8, a9, ba, ec, ed, ee, bb, x, ef, y, ad int32
	var eg, bc, bd, be, eh, ei, z, A, bf, ej, ae, bg, ek, el, em, en int32
	var bh, B, eo, C, af, ep, bi, bj, bk, eq, er, es, et, eu, ev, bl int32
	var D, ew, E, ag, ex, bm, bn, bo, ey, ez, bp, F, eA, G, ah, eB int32
	var bq, br, bs, eC, eD, eE, eF, eG, bt, H, eH, I, ai, eI, bu, bv int32
	var bw, eJ, eK, eL, eM, eN, bx, eO, J, aj, eP, by, bz, bA, eQ, eR int32
	var eS, eT, eU, K, L, bB, eV, eW, eX, eY, eZ, N, ak, e0, bC, bD int32
	var bE, e1, e2, e3, e4, bF, O, e5, P, al, e6, bG, bH, bI, e7, e8 int32
	var e9, fa, bJ, Q, fb, R, am, fc, bK, bL, bM, fd, fe, ff, bN, S int32
	var fg, T, an, fh, bO, bP, bQ, fi, fj, fk, fl, fm, fn, fo, fp, bR int32
	var U, fq, V, ao, fr, bS, bT, bU, fs, ft int32
	var d, fu, fv, fw, fx, fy, fz, fA, fB, bV, bW, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, fN, bX, bY, fO, fP, fQ, fR, fS, fT, ap int64
	var aq, bZ, b0, fU, fV, fW, fX, fY, fZ, b1, b2, b3, b4, b5, f0, f1 int64
	var f2, f3, f4, f5, f6, f7, f8, f9, b6, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, b7, b8, b9, gj, gk, gl, gm, gn, gp, gq, gr, gs, ar, as int64
	var at, au, ca, cb, gt, gu, av, aw, gv, cc, cd, gw, gx, ce, gy, gz int64
	var cf, cg, gA, gB, ch, gC, gD, ci, cj, gE, gF, ck, gG, gH, cl, cm int64
	var gI, gJ, cn, gK, gL, gM, gN, gO, gP, gQ, gR, ax, ay, co, cp, gS int64
	var gT, gU, gV, gW, gX, cq, cr, cs, ct, gY, gZ, g0, g1, cu, cv, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, cw, cx, hg int64
	var hh, hi, hj, hk, hl, cy, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, cz, hB, hC, hD, hE, hF, hG, hH, hI, cA, cB int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var cC, cD, cE, hZ, h0, h1, h2, h3, h4, h5, cF, cG, h6, h7, h8, h9 int64
	var ia, ib, ic, id, cH, ie, ig, cI, cJ, ih, ii, ij, ik, il, im, az int64
	var aA, cK, cL, in, io, cM, ip, iq, ir, is, e, cN, it, iu, iv, cO int64
	var cP, iw, ix, iy, iz, iA, iB, aB, aC, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, cQ, iK, iL, iM, iN, iO, iP, iQ, cR, cS, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, cT, cU, i0, i1, i2, i3, i4, i5, cV, cW, cX, cY int64
	var i6, i7, cZ, i8, i9, ja, jb, jc, jd, je, jf, aD, aE, c0, c1, jg int64
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, c2, c3, c4, jq, jr, js, c5 int64
	var c6, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, aF, aG, c7, c8, jR, jS, jT int64
	var jU int64
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, W, j7, c9, da float64
	var db, dc, dd, de, df, dg, j8, j9, ka, kb, kc, kd, ke, dh, di, kf float64
	var kg, dj, kh, ki, kj, kk, kl, dk, km, kn, dl, dm, ko, kp, kq, kr float64
	var ks, dn, do, kt, ku, kv, kw, kx, ky, kz float64
	dp = m.G0
	b = dp - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dq-(b+2528)) < 131073 {
		goto i
	}
	Fn8678(m, b+2528)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fv
	Fn9907(m, b+2512, b+2016)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fx
	aH = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jV = *(*float64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fy == 7 {
		goto J
	}
	f = aH
K:
	if f == 0 {
		g = aH
		goto L
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = dt
L:
	if g == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(X)>>16) != g {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aI = c + du
	aJ = X & 65535
	aK = aJ << 3
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fz
	jW = *(*float64)(unsafe.Add(a, uint32(aI+aK+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jW
M:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bV
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fD
	Fn9881(m, b+2480, b+1984, b+1968)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if dx == 0 {
		goto N
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fH
	Fn9166(m, b+2464, b+1952, 142088, b+1936, 3404760, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fJ
	h = 0
	aL = Fn10106(m, h, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aL))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(aL)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if dz == h {
		goto O
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fN
	Fn9166(m, b+2304, b+1920, 142104, b+1904, 3404832, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fP
	jX = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto P
	}
	i = 0
Q:
	if i == 0 {
		j = h
		goto R
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dB
R:
	if j == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(Y)>>16) != j {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aM = c + dC
	aN = Y & 65535
	aO = aN << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fR
	jY = *(*float64)(unsafe.Add(a, uint32(aM+aO+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jY
S:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ap
	bZ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aq
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bZ
	Fn9870(m, b+2304, b+1872, b+1856, b+1840)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aP = 0
	jZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fW == 7 {
		goto T
	}
	k = aP
U:
	if k == 0 {
		l = aP
		goto V
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dF
V:
	if l == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[42])))
	if int32(uint32(Z)>>16) != l {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aQ = c + dG
	aR = Z & 65535
	aS = aR << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fX
	j0 = *(*float64)(unsafe.Add(a, uint32(aQ+aS+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j0
W:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b1
	Fn10157(m, b+2496, b+1808, 263216, 3405048)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if dJ != 72 {
		goto X
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	dK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j1))+12))
	if dK == 0 {
		goto Y
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b3
	Fn10157(m, b+2416, b+1728, 111680, 3405120)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(l1)
	aT = c + l1
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1184)))
	j2 = *(*float64)(unsafe.Add(a, uint32(aT)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b5
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b5
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f4
	Fn9870(m, b+2304, b+1712, b+1696, b+1680)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f6
Z:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gg
aa:
	aX = 0
	j5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gp == 7 {
		goto ab
	}
	p = aX
ac:
	if p == 0 {
		q = aX
		goto ad
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dR
ad:
	if q == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[43])))
	if int32(uint32(aa)>>16) != q {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aY = c + dS
	aZ = aa & 65535
	a0 = aZ << 3
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gq
	j6 = *(*float64)(unsafe.Add(a, uint32(aY+a0+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j6
ae:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ar
	Fn10157(m, b+2304, b+1600, 214544, 3405264)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = au
	ca = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = at
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gu
	Fn9870(m, b+2304, b+1584, b+1568, b+1552)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = av
	a1 = c + l1
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aw = av
	W = float64(0)
af:
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gv == 7 {
		goto ag
	}
	r = 0
ah:
	s = c + r
b:
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cc
	cd = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cd
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cc
	Fn9906(m, b+2240, b+1536, b+1520)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(ce+-1) {
		goto ai
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto c
	}
aj:
	bF = 0
	kr = *(*float64)(unsafe.Add(a, uint32(l2)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i2 == 7 {
		goto ak
	}
	O = bF
al:
	if O == 0 {
		P = bF
		goto am
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = e5
am:
	if P == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[44])))
	if int32(uint32(al)>>16) != P {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bG = c + e6
	bH = al & 65535
	bI = bH << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i3
	ks = *(*float64)(unsafe.Add(a, uint32(bG+bI+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ks
an:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cV
	Fn10157(m, b+2304, b+1472, 214584, 3406632)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cX
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i7
	Fn9881(m, b+2304, b+1456, b+1440)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(cZ+-1) {
		goto ao
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto o
	}
d:
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jl
	Fn9907(m, b+2304, b+1328)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bN = 0
	kv = *(*float64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jm == 7 {
		goto ap
	}
	S = bN
aq:
	if S == 0 {
		T = bN
		goto ar
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = fg
ar:
	if T == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[45])))
	if int32(uint32(an)>>16) != T {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	bO = c + fh
	bP = an & 65535
	bQ = bP << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jn
	kw = *(*float64)(unsafe.Add(a, uint32(bO+bQ+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kw
as:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c2
	Fn10157(m, b+2304, b+1296, 263216, 3406848)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c4
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jq
	if base.I32_wrap_i64(c4) != 72 {
		goto at
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kx))+12))
	if fk == 0 {
		goto au
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = js
	Fn10157(m, b+2304, b+1232, 212544, 3406920)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ju
	Fn9881(m, b+2304, b+1216, b+1200)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jw
av:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jC
aw:
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jM
	bR = 0
	ky = *(*float64)(unsafe.Add(a, uint32(l2)))
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jN == 7 {
		goto ax
	}
	U = bR
ay:
	if U == 0 {
		V = bR
		goto az
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = fq
az:
	if V == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[46])))
	if int32(uint32(ao)>>16) != V {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	bS = c + fr
	bT = ao & 65535
	bU = bT << 3
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jO
	kz = *(*float64)(unsafe.Add(a, uint32(bS+bU+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kz
r:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aG
	c7 = 4681512153616744448
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aG
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c8
	Fn9876(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	ft = m.ExcPending
	if ft == 0 {
		m.G0 = b + 4576
		return
	}
a:
	return
J:
	f = base.I32_trunc_sat_f64_u(jV)
	goto K
j:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fB
	Fn9162(m, b+2304, b+2000, 294576, 3404688)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto M
N:
	Fn10017(m, 42, 96824)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	i = base.I32_trunc_sat_f64_u(jX)
	goto Q
k:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fT
	Fn9162(m, b+2304, b+1888, 268080, 3404904)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto S
T:
	k = base.I32_trunc_sat_f64_u(jZ)
	goto U
l:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fZ
	Fn9162(m, b+2304, b+1824, 245536, 3404976)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto W
X:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gi
	Fn10157(m, b+2400, b+1792, 111680, 6204768)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(l1)
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b8
	aW = c + l1
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+1184)))
	j4 = *(*float64)(unsafe.Add(a, uint32(aW)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b9
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gl
	Fn9870(m, b+2304, b+1776, b+1760, b+1744)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gn
	goto aa
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(l1)
	aU = c + l1
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f7
	j3 = *(*float64)(unsafe.Add(a, uint32(aU)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j3
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	n = Fn10049(m, dN, 72)
	a = m.M
	o = c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f9
	Fn10109(m, n, aV, b+1664)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(n)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b6
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gc
	Fn9301(m, b+2304, b+1648, b+1632)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ge
	goto Z
ab:
	p = base.I32_trunc_sat_f64_u(j5)
	goto ac
m:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gs
	Fn9162(m, b+2304, b+1616, 268120, 3405192)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto ae
ag:
	r = base.I32_trunc_sat_f64_u(j7)
	goto ah
c:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cf
	cg = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cg
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cf
	Fn9906(m, b+2208, b+1088, b+1072)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(ch+-1) {
		goto aA
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto e
	}
f:
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cl
	cm = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cm
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	Fn9906(m, b+2352, b+992, b+976)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(cn+-1) {
		goto aB
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto s
	}
g:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gX
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	d8 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ka))+12))
	if d8 == 0 {
		goto aC
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cq
	Fn10157(m, b+2304, b+864, 111680, 3405408)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cs
	a7 = 0
	kb = *(*float64)(unsafe.Add(a, uint32(l2)))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gY == 7 {
		goto aD
	}
	v = a7
aE:
	if v == 0 {
		w = a7
		goto aF
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ea
aF:
	if w == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+3405480+w<<2&28)))
	if int32(uint32(ac)>>16) != w {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a8 = c + eb
	a9 = ac & 65535
	ba = a9 << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gZ
	kc = *(*float64)(unsafe.Add(a, uint32(a8+ba+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kc
aG:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g3
	Fn9881(m, b+2368, b+832, b+816)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g9
	Fn9870(m, b+2304, b+800, b+784, b+768)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hb
aH:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hs
	ae = 0
	bg = Fn10106(m, ae, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bg))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(bg)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if ek == ae {
		goto aI
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hw
	Fn9166(m, b+2304, b+656, 127032, b+640, 3405624, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hA
	Fn9907(m, b+2304, b+624)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(cz+-1) {
		goto aJ
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto u
	}
v:
	if aw == 0 {
		goto w
	}
	dj = float64(0)
	if base.F64_gt(W, dj)|base.F64_lt(W, dj) != 1 {
		goto w
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hU
	bl = 0
	kh = *(*float64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hV == 7 {
		goto aK
	}
	D = bl
aL:
	if D == 0 {
		E = bl
		goto aM
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = ew
aM:
	if E == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3405840+E<<2&28)))
	if int32(uint32(ag)>>16) != E {
		goto x
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bm = c + ex
	bn = ag & 65535
	bo = bn << 3
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hW
	ki = *(*float64)(unsafe.Add(a, uint32(bm+bo+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ki
aN:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(l1)
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+144)))
	kj = *(*float64)(unsafe.Add(a, uint32(a1)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cE
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hZ
	Fn10157(m, b+2304, b+496, 236504, 3405912)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h1
	bp = 0
	kk = *(*float64)(unsafe.Add(a, uint32(l2)))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h2 == 7 {
		goto aO
	}
	F = bp
aP:
	if F == 0 {
		G = bp
		goto aQ
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eA
aQ:
	if G == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3405984+G<<2&28)))
	if int32(uint32(ah)>>16) != G {
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bq = c + eB
	br = ah & 65535
	bs = br << 3
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h3
	kl = *(*float64)(unsafe.Add(a, uint32(bq+bs+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kl
aR:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	Fn10157(m, b+2384, b+464, 245552, 3406056)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h8
	Fn9876(m, b+2304, b+448, b+432, b+416, b+400)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
w:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if eF == 0 {
		goto aS
	}
	cH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cH
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ig
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	Fn9166(m, b+2512, b+384, 97168, b+368, 3406128, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cJ = 2
	dk = float64(1)
aT:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ii
	bt = 0
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ij == 7 {
		goto aU
	}
	H = bt
aV:
	if H == 0 {
		I = bt
		goto aW
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eH
aW:
	if I == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+3406200+I<<2&28)))
	if int32(uint32(ai)>>16) != I {
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bu = c + eI
	bv = ai & 65535
	bw = bv << 3
	ik = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ik
	kn = *(*float64)(unsafe.Add(a, uint32(bu+bw+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kn
aX:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = az
	cK = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	Fn9870(m, b+2304, b+336, b+320, b+304)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aw = cJ
	W = dk
	goto af
ai:
	if ce == 0 {
		goto c
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gz
	dX = Fn10003(m, b+1504)
	a = m.M
	if dX != 0 {
		goto aj
	}
	goto c
h:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(cM+-1) {
		goto aY
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto A
	}
B:
	if r != 0 {
		goto aZ
	}
	N = 0
a0:
	if N == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+3406488+N<<2&28)))
	if int32(uint32(ak)>>16) != N {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bC = c + e0
	bD = ak & 65535
	bE = bD << 3
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iX
	kq = *(*float64)(unsafe.Add(a, uint32(bC+bE+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kq
a1:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i1
	Fn9881(m, b+2304, b+16, b)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto b
e:
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ci
	cj = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cj
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ci
	Fn9906(m, b+2176, b+1040, b+1024)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(ck+-1) {
		goto a2
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto f
	}
	goto h
aA:
	if ch == 0 {
		goto e
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gD
	dZ = Fn10003(m, b+1056)
	a = m.M
	if dZ != 0 {
		goto f
	}
	goto e
a2:
	if ck == 0 {
		goto h
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gH
	d1 = Fn10003(m, b+1008)
	a = m.M
	if d1 == 0 {
		goto h
	}
	goto f
s:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gN
	a3 = 0
	j8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gO == 7 {
		goto a3
	}
	t = a3
a4:
	if t == 0 {
		u = a3
		goto a5
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = d4
a5:
	if u == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3405336+u<<2&28)))
	if int32(uint32(ab)>>16) != u {
		goto D
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a4 = c + d5
	a5 = ab & 65535
	a6 = a5 << 3
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gP
	j9 = *(*float64)(unsafe.Add(a, uint32(a4+a6+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = j9
a6:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ax
	co = 4682109188430626816
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ay
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gV
	Fn9876(m, b+2304, b+928, b+912, b+896, b+880)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto g
aB:
	if cn == 0 {
		goto g
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gL
	d3 = Fn10003(m, b+960)
	a = m.M
	if d3 == 0 {
		goto g
	}
	goto s
a3:
	t = base.I32_trunc_sat_f64_u(j8)
	goto a4
D:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gR
	Fn9162(m, b+2304, b+944, 245008, 3405336)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto a6
aC:
	bb = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hc == 7 {
		goto a7
	}
	x = bb
a8:
	if x == 0 {
		y = bb
		goto a9
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ef
a9:
	if y == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+3405552+y<<2&28)))
	if int32(uint32(ad)>>16) != y {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bc = c + eg
	bd = ad & 65535
	be = bd << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hd
	ke = *(*float64)(unsafe.Add(a, uint32(bc+be+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ke
ba:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hh
	Fn9881(m, b+2304, b+736, b+720)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hj
	z = Fn10049(m, a2, 72)
	a = m.M
	A = c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hl
	Fn10109(m, z, bf, b+704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(z)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cy
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ho
	Fn9301(m, b+2304, b+688, b+672)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hq
	goto aH
aD:
	v = base.I32_trunc_sat_f64_u(kb)
	goto aE
t:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g1
	Fn9162(m, b+2304, b+848, 244960, 3405480)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aG
a7:
	x = base.I32_trunc_sat_f64_u(kd)
	goto a8
E:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hf
	Fn9162(m, b+2304, b+752, 244960, 3405552)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto ba
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hE
	bh = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hF == 7 {
		goto bc
	}
	B = bh
bd:
	if B == 0 {
		C = bh
		goto be
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eo
be:
	if C == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3405696+C<<2&28)))
	if int32(uint32(af)>>16) != C {
		goto F
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bi = c + ep
	bj = af & 65535
	bk = bj << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hG
	kg = *(*float64)(unsafe.Add(a, uint32(bi+bk+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kg
bf:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hK
	Fn9881(m, b+2304, b+576, b+560)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hM
	es = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if es == 0 {
		goto bb
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hQ
	Fn9166(m, b+2304, b+544, 97168, b+528, 3405768, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hS
	cJ = aw
	dk = W
	goto aT
aJ:
	if cz == 0 {
		goto v
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hC
	en = Fn10003(m, b+608)
	a = m.M
	if en == 0 {
		goto v
	}
	goto u
bc:
	B = base.I32_trunc_sat_f64_u(kf)
	goto bd
F:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hI
	Fn9162(m, b+2304, b+592, 277096, 3405696)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto bf
aK:
	D = base.I32_trunc_sat_f64_u(kh)
	goto aL
x:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hY
	Fn9162(m, b+2304, b+512, 245448, 3405840)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto aN
aO:
	F = base.I32_trunc_sat_f64_u(kk)
	goto aP
y:
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h5
	Fn9162(m, b+2304, b+480, 245536, 3405984)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aR
aU:
	H = base.I32_trunc_sat_f64_u(km)
	goto aV
z:
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = im
	Fn9162(m, b+2304, b+352, 268080, 3406200)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aX
A:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = is
	Fn10157(m, b+2304, b+272, 127032, 3406272)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cN
	if e == 0 {
		goto G
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	bx = base.I32_trunc_sat_f64_u(ko)
	if e != 7 {
		goto bg
	}
	if bx == 0 {
		goto G
	}
bg:
	if r != 0 {
		goto bh
	}
	J = 0
bi:
	if J == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+3406344+J<<2&28)))
	if int32(uint32(aj)>>16) != J {
		goto H
	}
	eP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	by = c + eP
	bz = aj & 65535
	bA = bz << 3
	it = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = it
	kp = *(*float64)(unsafe.Add(a, uint32(by+bA+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kp
bj:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ix
	Fn9881(m, b+2304, b+240, b+224)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iz
	if base.I32_wrap_i64(e) != 72 {
		goto bk
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+bx)+12))
	if eS == 0 {
		goto bl
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	Fn10157(m, b+2304, b+144, 111680, 3406416)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iF
	Fn9870(m, b+2304, b+128, b+112, b+96)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iH
bm:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iQ
	goto b
aY:
	if cM == 0 {
		goto B
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iq
	eM = Fn10003(m, b+288)
	a = m.M
	if eM == 0 {
		goto B
	}
	goto A
G:
	Fn10017(m, 42, 97192)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	J = eO
	goto bi
H:
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iv
	Fn9162(m, b+2304, b+256, 293736, 3406344)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bj
bk:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cR
	Fn10157(m, b+2320, b+208, 111680, 6204840)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iW
	Fn9870(m, b+2432, b+192, b+176, b+160)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
bl:
	K = Fn10049(m, a2, 72)
	a = m.M
	L = c + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iJ
	Fn10109(m, K, bB, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(K)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	Fn9301(m, b+2304, b+64, b+48)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iO
	goto bm
aZ:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	N = eZ
	goto a0
C:
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iZ
	Fn9162(m, b+2304, b+32, 227976, 3406488)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto a1
ak:
	O = base.I32_trunc_sat_f64_u(kr)
	goto al
n:
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i5
	Fn9162(m, b+2304, b+1488, 268120, 3406560)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto an
o:
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jb
	bJ = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l2)))
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jc == 7 {
		goto bn
	}
	Q = bJ
bo:
	if Q == 0 {
		R = bJ
		goto bp
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = fb
bp:
	if R == 0 {
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[47])))
	if int32(uint32(am)>>16) != R {
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bK = c + fc
	bL = am & 65535
	bM = bL << 3
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jd
	ku = *(*float64)(unsafe.Add(a, uint32(bK+bM+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ku
bq:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aD
	c0 = 4682109188430626816
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aE
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c1
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jj
	Fn9876(m, b+2304, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto d
ao:
	if cZ == 0 {
		goto d
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i9
	fa = Fn10003(m, b+1424)
	a = m.M
	if fa == 0 {
		goto d
	}
	goto o
bn:
	Q = base.I32_trunc_sat_f64_u(kt)
	goto bo
I:
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jf
	Fn9162(m, b+2304, b+1408, 245008, 3406704)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto bq
ap:
	S = base.I32_trunc_sat_f64_u(kv)
	goto aq
p:
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jp
	Fn9162(m, b+2304, b+1312, 245536, 3406776)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto as
at:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jE
	Fn10157(m, b+2336, b+1280, 212544, 6204912)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jI
	Fn9881(m, b+2304, b+1264, b+1248)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jK
	goto aw
au:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jy
	Fn8734(m, b+2304, b+1184)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jA
	goto av
ax:
	U = base.I32_trunc_sat_f64_u(ky)
	goto ay
q:
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jQ
	Fn9162(m, b+2304, b+1168, 245008, 3406992)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cd, b, ce, cf, s, c, e, ab, cg, ch, ac, ci, C, cj, ck, ad int32
	var t, cl, ae, cm, cn, co, cp, af, ag, cq, ah, cr, cs, ct, cu, cv int32
	var ai, cw, cx, f, cy, cz, cA, cB, cC, aj, ak, cD, g, cE, cF, cG int32
	var al, h, cH, am, cI, cJ, cK, cL, an, cM, i, cN, cO, cP, ao, j int32
	var cQ, ap, cR, cS, cT, aq, u, cU, ar, cV, cW, cX, D, E, as, cY int32
	var cZ, at, v, c0, au, c1, c2, c3, c4, c5, c6, c7, F, G, av, aw int32
	var c8, c9, da, db, H, I, ax, dc, dd, de, df, ay, dg, dh, az, w int32
	var di, aA, dj, dk, dl, aB, x, dm, aC, dn, do, dp, J, K, aD, dq int32
	var dr, aE, y, ds, aF, dt, du, dv, dw, L, N, aG, dx, dy, dz, dA int32
	var dB, dC, aH, k, dD, aI, dE, dF, dG, dH, aJ, l, dI, aK, dJ, dK int32
	var dL, O, P, aL, dM, dN, dO, aM, n, dP, aN, dQ, dR, dS, dT, dU int32
	var aO, o, dV, aP, dW, dX, dY, Q, R, aQ, dZ, d0, d1, aR, p, d2 int32
	var aS, d3, d4, d5, d6, aT, d7, d8, aU, z, d9, aV, ea, eb, ec, aW int32
	var A, ed, aX, ee, ef, eg, S, T, aY, eh, ei, aZ, B, ej, a0, ek int32
	var el, em, en, eo, a1, q, ep, a2, eq, er, es, U, V, a3, et, eu int32
	var ev, a4, r, ew, a5, ex, ey, ez int32
	var d, a6, a7, eA, eB, a8, eC, eD, eE, eF, eG, a9, eH, eI, eJ, ba int64
	var bb, eK, eL, bc, eM, eN, eO, eP, eQ, eR, eS, eT, bd, be, eU, eV int64
	var eW, eX, bf, bg, eY, eZ, e0, e1, e2, e3, e4, e5, bh, bi, e6, e7 int64
	var bj, e8, e9, fa, fb, fc, bk, fd, fe, ff, bl, bm, fg, fh, bn, fi int64
	var fj, fk, fl, fm, bo, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bp int64
	var fx, fy, fz, fA, fB, bq, fC, fD, fE, fF, fG, fH, fI, fJ, br, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, bs, fT, fU, bt, bu, fV, fW, fX int64
	var fY, fZ, f0, bv, f1, f2, f3, f4, f5, W, X, f6, f7, f8, f9, ga int64
	var gb, bw, gc, gd, ge, gf, gg, bx, by, gh, gi, gj, gk, bz, bA, gl int64
	var gm, bB, gn, gp, gq, gr, gs, bC, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, bD, gD, gE, gF, gG, gH, bE, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, bF, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, bG, g1, g2 int64
	var g3, g4, g5, bH, bI, g6, g7, g8, g9, bJ, ha, hb, hc, hd, he, hf int64
	var hg, bK, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, bL, ht int64
	var hu, hv, hw, hx, bM, hy, hz, hA, hB, hC, bN, bO, hD, bP, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, bQ, hU int64
	var hV, hW, hX, hY, bR, hZ, h0, h1, h2, h3, h4, h5, h6, bS, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, bT, bU, ih, ii, bV, ij, ik, il, im int64
	var in, bW, io, ip, iq, ir, is, it, iu, iv, iw, ix, bX, iy, iz, iA int64
	var iB, iC, bY, iD, iE, iF, iG, iH, iI, iJ, iK, bZ, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, b0, i1, i2, i3 int64
	var i4, i5, b1, i6, i7, i8, i9, ja, jb, jc, jd, b2, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, b3 int64
	var jn, b4, jo, jp, b5, jq, b6, b7, Y, jr, js, jt, b8, Z, ju, jv float64
	var jw, jx, jy, jz, jA, b9, ca, jB, jC, jD, jE, jF, jG, aa, cb, jH float64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, cc, jW float64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 float64
	cd = m.G0
	b = cd - 5120
	m.G0 = b
	if 33030144 <= uint32(b+3072) {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ce-(b+3072)) < 131073 {
		goto e
	}
	Fn8678(m, b+3072)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jn = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = c + base.I32_trunc_sat_f64_u(jn)
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ab + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	if ab != 16 {
		goto b
	}
	if s != 195 {
		goto m
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ai = cu
n:
	if ai != 109 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bd
	be = 4693897052592013312
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = be
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bd
	cw = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cw == 0 {
		goto b
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eX
	Fn5538(m, b+2992, b, b+1440)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	f = c + l1
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if bf == 0 {
		goto c
	}
	if bf != 7 {
		goto o
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if base.I32_trunc_sat_f64_u(jq) == 0 {
		goto c
	}
o:
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bg
	b6 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b6
	if bg != 72 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b6))+12))
	if cy == 0 {
		goto q
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eZ
	Fn10157(m, b+3040, b+1360, 111680, 4908768)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e5
	Fn9870(m, b+2816, b+1344, b+1328, b+1312)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
c:
	aa = base.F64_convert_i32_u(l1)
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bJ
	cb = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cb
	if bJ != 72 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cb))+12))
	if dA == 0 {
		goto s
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hb
	Fn10157(m, b+2816, b+1152, 111680, 4908840)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hd
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = aa
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	jH = *(*float64)(unsafe.Add(a, uint32(f)+56))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	aH = 3
	Fn9120(m, b+2976, aH)
	a = m.M
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	k = c + base.I32_trunc_sat_f64_u(jI)
	dD = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dD)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693608293350768640
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = jJ
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(hg)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(dC)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = jH
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if aI != 0 {
		goto t
	}
	dE = Fn10115(m, 658312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(dE)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bK
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hj
	Fn9394(m, b+2816, b+1136, 2413248, b+1120)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
u:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hp
	Fn9870(m, b+2816, b+1104, b+1088, b+1072)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
b:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	m.G0 = b + 5120
	return
a:
	return
v:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ja
	Fn10157(m, b+3024, b+2352, 111680, 6275832)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = Z
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	j5 = *(*float64)(unsafe.Add(a, uint32(i)+56))
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = 3
	Fn9120(m, b+2960, a4)
	a = m.M
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	r = c + base.I32_trunc_sat_f64_u(j7)
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(jd)
	ew = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(ev)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693608430789722112
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = j6
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = j5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if a5 != 0 {
		goto w
	}
	ex = Fn10115(m, 905736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ex)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b2
	je = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jg
	Fn9394(m, b+2816, b+2336, 4909344, b+2320)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
x:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jm
	Fn9870(m, b+2816, b+2304, b+2288, b+2272)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto b
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	j2 = *(*float64)(unsafe.Add(a, uint32(i)+56))
	j3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = 3
	Fn9120(m, b+3024, a1)
	a = m.M
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	q = c + base.I32_trunc_sat_f64_u(j4)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(i0)
	ep = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4693608430789722112
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = j3
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = j2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if a2 != 0 {
		goto z
	}
	eq = Fn10115(m, 658576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(eq)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i3
	Fn9394(m, b+2816, b+2160, 2413752, b+2144)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
A:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	U = Fn10049(m, es, 72)
	a = m.M
	V = c + U
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = a3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i5
	Fn10109(m, U, a3, b+2128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(U)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b1
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i8
	Fn9301(m, b+2816, b+2112, b+2096)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
f:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iZ
	Fn9870(m, b+2816, b+2208, b+2192, b+2176)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto b
B:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ap)
	goto f
C:
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bT
	bU = 4693897258750443520
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bU
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bT
	d6 = Fn10130(m, b+2080, b+2064)
	a = m.M
	if d6 == 0 {
		goto b
	}
	aT = c + l1
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bV
	cc = *(*float64)(unsafe.Add(a, uint32(aT)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cc
	if bV != 72 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cc))+12))
	if d7 == 0 {
		goto E
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ik
	Fn10157(m, b+3040, b+1952, 111680, 4909128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = im
	aU = 2
	Fn9120(m, b+3008, aU)
	a = m.M
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	z = c + base.I32_trunc_sat_f64_u(jW)
	d9 = 195
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4693608636948152320
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = jX
	in = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(in)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if aV != 0 {
		goto F
	}
	ea = Fn10115(m, 658472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(ea)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bW
	io = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iq
	Fn9394(m, b+2816, b+1936, 2413536, b+1920)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
G:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iw
	Fn9870(m, b+2816, b+1904, b+1888, b+1872)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
H:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h3
	Fn10157(m, b+3024, b+1744, 111680, 6275688)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = Y
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	jT = *(*float64)(unsafe.Add(a, uint32(g)+72))
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = 3
	Fn9120(m, b+2960, aR)
	a = m.M
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	p = c + base.I32_trunc_sat_f64_u(jV)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(h6)
	d2 = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(d1)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693607193839140864
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = jU
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = jT
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if aS != 0 {
		goto I
	}
	d3 = Fn10115(m, 905664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(d3)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bS
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h9
	Fn9394(m, b+2816, b+1728, 4909056, b+1712)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
J:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ig
	Fn9870(m, b+2816, b+1696, b+1680, b+1664)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
K:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	jQ = *(*float64)(unsafe.Add(a, uint32(g)+72))
	jR = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = 3
	Fn9120(m, b+3024, aO)
	a = m.M
	jS = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	o = c + base.I32_trunc_sat_f64_u(jS)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(hT)
	dV = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693607193839140864
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = jR
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = jQ
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if aP != 0 {
		goto L
	}
	dW = Fn10115(m, 658432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(dW)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bQ
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hW
	Fn9394(m, b+2816, b+1552, 2413464, b+1536)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
M:
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	Q = Fn10049(m, dY, 72)
	a = m.M
	R = c + Q
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q + 16
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hY
	Fn10109(m, Q, aQ, b+1520)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(Q)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bR
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h1
	Fn9301(m, b+2816, b+1504, b+1488)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
g:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hS
	Fn9870(m, b+2816, b+1600, b+1584, b+1568)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
N:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(am)
	goto g
p:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g5
	Fn10157(m, b+3024, b+1424, 111680, 6275544)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bH
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g9
	Fn9870(m, b+2816, b+1408, b+1392, b+1376)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
q:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	L = Fn10049(m, dw, 72)
	a = m.M
	N = c + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g0
	Fn10109(m, L, aG, b+1296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(L)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bG
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g3
	Fn9301(m, b+2816, b+1280, b+1264)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto c
O:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bz
	bA = 4693634338032451584
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bA
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bz
	df = Fn10130(m, b+976, b+960)
	a = m.M
	if df == 0 {
		goto b
	}
	ay = c + l1
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bB
	ca = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ca
	if bB != 72 {
		goto P
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ca))+12))
	if dg == 0 {
		goto Q
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gp
	Fn10157(m, b+3040, b+848, 111680, 4908624)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gr
	az = 2
	Fn9120(m, b+3008, az)
	a = m.M
	jB = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	w = c + base.I32_trunc_sat_f64_u(jB)
	di = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4693609255423442944
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = jC
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(gs)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if aA != 0 {
		goto R
	}
	dj = Fn10115(m, 658248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dj)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bC
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gv
	Fn9394(m, b+2816, b+832, 2413104, b+816)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
S:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gB
	Fn9870(m, b+2816, b+800, b+784, b+768)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
T:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gg
	Fn10157(m, b+3024, b+640, 111680, 6275400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gk
	Fn9870(m, b+2816, b+624, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto b
U:
	db = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	H = Fn10049(m, db, 72)
	a = m.M
	I = c + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = ax
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gb
	Fn10109(m, H, ax, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(H)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ge
	Fn9301(m, b+2816, b+496, b+480)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
d:
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bs
	b9 = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b9
	if bs != 72 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b9))+12))
	if c4 == 0 {
		goto W
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	Fn10157(m, b+2816, b+96, 111680, 4908480)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fY
	Fn9870(m, b+2816, b+80, b+64, b+48)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
X:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fG
	Fn10157(m, b+3024, b+432, 111680, 6275256)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fI
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = 2
	Fn9120(m, b+2976, at)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	v = c + base.I32_trunc_sat_f64_u(jA)
	c0 = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(fJ)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = jz
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4693607331278094336
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(at)
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if au != 0 {
		goto Y
	}
	c1 = Fn10115(m, 905560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(c1)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fM
	Fn9394(m, b+2816, b+416, 4908408, b+400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
Z:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fS
	Fn9870(m, b+2816, b+384, b+368, b+352)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
aa:
	jx = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = 2
	Fn9120(m, b+3040, aq)
	a = m.M
	jy = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	u = c + base.I32_trunc_sat_f64_u(jy)
	cU = 195
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(fw)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = jx
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4693607331278094336
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if ar != 0 {
		goto ab
	}
	cV = Fn10115(m, 658216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(cV)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fz
	Fn9394(m, b+2816, b+240, 2413032, b+224)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
ac:
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	D = Fn10049(m, cX, 72)
	a = m.M
	E = c + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = as
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fB
	Fn10109(m, D, as, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(D)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	Fn9301(m, b+2816, b+192, b+176)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto d
h:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fv
	Fn9870(m, b+2816, b+288, b+272, b+256)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto d
ad:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ae)
	goto h
i:
	if s != 195 {
		goto ae
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	an = cK
af:
	if an != 114 {
		goto b
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bl
	bm = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bm
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bl
	cM = Fn10130(m, b+2384, b+2368)
	a = m.M
	if cM == 0 {
		goto b
	}
	i = c + l1
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bn
	b8 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b8
	Z = base.F64_convert_i32_u(l1)
	if bn != 72 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b8))+12))
	if cN == 0 {
		goto y
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fj
	Fn10157(m, b+3040, b+2256, 111680, 4909272)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = Z
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	ju = *(*float64)(unsafe.Add(a, uint32(i)+56))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	ao = 3
	Fn9120(m, b+2976, ao)
	a = m.M
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	j = c + base.I32_trunc_sat_f64_u(jv)
	cQ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693608430789722112
	jw = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = jw
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(fm)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cP)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ju
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if ap != 0 {
		goto B
	}
	cR = Fn10115(m, 658536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(cR)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bo
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fp
	Fn9394(m, b+2816, b+2240, 2413680, b+2224)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto f
k:
	if s != 195 {
		goto ag
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aj = cB
ah:
	ak = aj & 65535
	if ak == 109 {
		goto C
	}
	if ak != 102 {
		goto b
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bh
	bi = 4693863036451028992
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bi
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bh
	cD = Fn10130(m, b+1776, b+1760)
	a = m.M
	if cD == 0 {
		goto b
	}
	g = c + l1
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bj
	b7 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b7
	Y = base.F64_convert_i32_u(l1)
	if bj != 72 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b7))+12))
	if cE == 0 {
		goto K
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e9
	Fn10157(m, b+3040, b+1648, 111680, 4908984)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = Y
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	jr = *(*float64)(unsafe.Add(a, uint32(g)+72))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	al = 3
	Fn9120(m, b+2976, al)
	a = m.M
	js = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	h = c + base.I32_trunc_sat_f64_u(js)
	cH = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693607193839140864
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = jt
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(fc)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = jr
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if am != 0 {
		goto N
	}
	cI = Fn10115(m, 658392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(cI)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bk
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ff
	Fn9394(m, b+2816, b+1632, 2413392, b+1616)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto g
l:
	if s != 195 {
		goto ai
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	af = co
aj:
	ag = af & 65535
	if ag == 109 {
		goto O
	}
	if ag != 99 {
		goto b
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ba
	bb = 4693811153246093312
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bb
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ba
	cq = Fn10130(m, b+672, b+656)
	a = m.M
	if cq == 0 {
		goto b
	}
	ah = c + l1
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bc
	b5 = *(*float64)(unsafe.Add(a, uint32(ah)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b5
	if bc != 72 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b5))+12))
	if cr == 0 {
		goto U
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eN
	Fn10157(m, b+3040, b+576, 111680, 4908552)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eT
	Fn9870(m, b+2816, b+560, b+544, b+528)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
j:
	if s != 195 {
		goto ak
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ac = cg
al:
	if ac != 115 {
		goto b
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a6
	a7 = 4693896915153059840
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a7
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	ci = Fn10130(m, b+464, b+448)
	a = m.M
	if ci == 0 {
		goto b
	}
	C = c + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = b4
	if a8 != 72 {
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))+12))
	if cj == 0 {
		goto aa
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eD
	Fn10157(m, b+3040, b+336, 111680, 4908336)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eF
	ad = 2
	Fn9120(m, b+3008, ad)
	a = m.M
	jo = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	t = c + base.I32_trunc_sat_f64_u(jo)
	cl = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4693607331278094336
	jp = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = jp
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(eG)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if ae != 0 {
		goto ad
	}
	cm = Fn10115(m, 658184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(cm)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eJ
	Fn9394(m, b+2816, b+320, 2412960, b+304)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto h
ak:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ac = ch
	goto al
ai:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	af = cp
	goto aj
m:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ai = cv
	goto n
ag:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aj = cC
	goto ah
ae:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	an = cL
	goto af
ab:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ar)
	goto ac
Y:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(au)
	goto Z
V:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f5
	Fn10157(m, b+2816, b+160, 111680, 6275328)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = W
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9
	Fn9870(m, b+2816, b+144, b+128, b+112)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
W:
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	F = Fn10049(m, c7, 72)
	a = m.M
	G = c + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	av = 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + av
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	Fn10109(m, F, aw, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(F)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b))) = f3
	Fn9301(m, b+2816, b+av, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
P:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gM
	Fn10157(m, b+3024, b+944, 111680, 6275472)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gO
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = 2
	Fn9120(m, b+2976, aE)
	a = m.M
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	y = c + base.I32_trunc_sat_f64_u(jG)
	ds = 195
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(gP)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = jF
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4693609255423442944
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if aF != 0 {
		goto am
	}
	dt = Fn10115(m, 905592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(dt)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bF
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gS
	Fn9394(m, b+2816, b+928, 4908696, b+912)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
an:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gY
	Fn9870(m, b+2816, b+896, b+880, b+864)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
Q:
	jD = *(*float64)(unsafe.Add(a, uint32(l2)))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = 2
	Fn9120(m, b+3040, aB)
	a = m.M
	jE = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	x = c + base.I32_trunc_sat_f64_u(jE)
	dm = 195
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(gC)
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = jD
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4693609255423442944
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if aC != 0 {
		goto ao
	}
	dn = Fn10115(m, 658280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dn)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gF
	Fn9394(m, b+2816, b+752, 2413176, b+736)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
ap:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	J = Fn10049(m, dp, 72)
	a = m.M
	K = c + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gH
	Fn10109(m, J, aD, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(J)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gK
	Fn9301(m, b+2816, b+704, b+688)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
R:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aA)
	goto S
ao:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aC)
	goto ap
am:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aF)
	goto an
r:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hC
	Fn10157(m, b+2816, b+1248, 111680, 6275616)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	jN = *(*float64)(unsafe.Add(a, uint32(f)+56))
	jO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = 3
	Fn9120(m, b+2960, aM)
	a = m.M
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	n = c + base.I32_trunc_sat_f64_u(jP)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(hD)
	dP = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(dO)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4693608293350768640
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = jO
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = jN
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if aN != 0 {
		goto aq
	}
	dQ = Fn10115(m, 905624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(dQ)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hG
	Fn9394(m, b+2816, b+1232, 4908912, b+1216)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
ar:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hM
	Fn9870(m, b+2816, b+1200, b+1184, b+1168)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto b
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	jK = *(*float64)(unsafe.Add(a, uint32(f)+56))
	jL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = 3
	Fn9120(m, b+2816, aJ)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hs
	jM = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	l = c + base.I32_trunc_sat_f64_u(jM)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hq)
	dI = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dI)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693608293350768640
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = jL
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = jK
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if aK != 0 {
		goto as
	}
	dJ = Fn10115(m, 658352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(dJ)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bL
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hv
	Fn9394(m, b+2816, b+1056, 2413320, b+1040)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
at:
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	O = Fn10049(m, dL, 72)
	a = m.M
	P = c + O
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = aL
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hx
	Fn10109(m, O, aL, b+1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(O)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bM
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hA
	Fn9301(m, b+2816, b+1008, b+992)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aI)
	goto u
as:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aK)
	goto at
aq:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aN)
	goto ar
L:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aP)
	goto M
I:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aS)
	goto J
D:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iH
	Fn10157(m, b+3024, b+2048, 111680, 6275760)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iJ
	j0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aZ = 2
	Fn9120(m, b+2976, aZ)
	a = m.M
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	B = c + base.I32_trunc_sat_f64_u(j1)
	ej = 195
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ej)
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(iK)
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = j0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4693608636948152320
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if a0 != 0 {
		goto au
	}
	ek = Fn10115(m, 905704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(ek)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bZ
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iN
	Fn9394(m, b+2816, b+2032, 4909200, b+2016)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
av:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iT
	Fn9870(m, b+2816, b+2000, b+1984, b+1968)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto b
E:
	jY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = 2
	Fn9120(m, b+3040, aW)
	a = m.M
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	A = c + base.I32_trunc_sat_f64_u(jZ)
	ed = 195
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(ed)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(ix)
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = jY
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 4693608636948152320
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if aX != 0 {
		goto aw
	}
	ee = Fn10115(m, 658504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ee)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iA
	Fn9394(m, b+2816, b+1856, 2413608, b+1840)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
ax:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	S = Fn10049(m, eg, 72)
	a = m.M
	T = c + S
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S + 16
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iC
	Fn10109(m, S, aY, b+1824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(S)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bY
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iF
	Fn9301(m, b+2816, b+1808, b+1792)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
F:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aV)
	goto G
aw:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(aX)
	goto ax
au:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(a0)
	goto av
z:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(a2)
	goto A
w:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(a5)
	goto x
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bT, b, bU, bV, bW, e, d, bX, g, c, bY, E, q, bZ, F, b0 int32
	var b1, b2, b3, G, H, b4, I, J, b5, K, L, b6, N, O, b7, P int32
	var Q, b8, R, S, b9, T, U, ca, V, W, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, n, cY, cZ, c0, c1 int32
	var c2, c3, c4, r, c5, c6, X, c7, c8, i, c9, da, db, dc, dd, de int32
	var df, dg, dh, Y, f, di, dj, Z, dk, dl, dm, dn, do, dp, aa, ab int32
	var dq, dr, ds, dt, du, dv, dw, dx, ac, dy, dz, dA, dB, dC, dD, dE int32
	var dF, ad, dG, dH, dI, dJ, dK, dL, dM, dN, ae, dO, dP, dQ, dR, dS int32
	var af, j, dT, dU, ag, dV, dW, dX, ah, k, dY, dZ, ai, d0, d1, aj int32
	var l, ak, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var h, ef, eg, al, eh, ei, ej, am, an, ek, el, em, en, ao, eo, s int64
	var ep, eq, er, es, ap, t, et, aq, ar, u, eu, as, at, v, ev, au int64
	var w, ew, av, aw, x, ex, o, ax, y, ey, ay, az, z, ez, aA, A int64
	var eA, eB, eC, aB, eD, eE, B, eF, eG, eH, aC, eI, eJ, aD, eK, eL int64
	var aE, eM, eN, aF, eO, eP, aG, eQ, eR, aH, eS, eT, aI, eU, eV, aJ int64
	var eW, eX, aK, eY, eZ, aL, e0, e1, aM, e2, e3, aN, e4, e5, aO, e6 int64
	var e7, aP, e8, e9, aQ, fa, fb, aR, fc, fd, aS, fe, ff, aT, fg, fh int64
	var aU, fi, fj, aV, fk, fl, aW, fm, fn, aX, fo, fp, aY, fq, fr, aZ int64
	var fs, ft, a0, fu, fv, a1, fw, fx, a2, fy, fz, a3, fA, fB, a4, fC int64
	var fD, a5, fE, fF, a6, fG, fH, a7, fI, fJ, a8, fK, fL, a9, fM, fN int64
	var ba, fO, fP, bb, fQ, fR, bc, fS, fT, bd, fU, fV, be, fW, fX, bf int64
	var fY, fZ, bg, f0, f1, bh, f2, f3, bi, f4, f5, bj, f6, f7, bk, bl int64
	var bm, bn, p, f8, f9, bo, ga, gb, gc, gd, ge, gf, gg, gh, bp, gi int64
	var gj, gk, bq, gl, gm, gn, gp, gq, gr, br, gs, gt, gu, bs, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, bt, bu, gO, gP, gQ, gR, gS, gT, gU, gV, bv, bw, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, bx, by, g4, g5, g6, g7, g8, g9, ha, hb, bz int64
	var bA, hc, hd, he, hf, hg, hh, hi, hj, bB, bC, hk, hl, hm, hn, ho int64
	var hp, hq, hr, bD, bE, hs, ht, bF, bG, hu, hv, hw, hx, hy, hz, bH int64
	var bI, hA, hB, hC, hD, hE, hF, hG, hH, bJ, hI, hJ, hK, hL, hM, hN int64
	var hO, bK int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, C, hY, hZ, h0, h1, h2, h3 float64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik float64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA float64
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, bL, bM float64
	var bN, bO, bP, iP, bQ, iQ, D, bR, bS, iR, iS, iT float64
	_ = bW
	bT = m.G0
	b = bT - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2256) {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bU-(b+2256)) < 131073 {
		goto b
	}
	Fn8678(m, b+2256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h
	bW = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	d = Fn10114(m, l1, 57)
	a = m.M
	bX = Fn10113(m, e+2652, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + g
	bY = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bX)
	Fn10056(m, d)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eg
	E = 2
	Fn9120(m, b+2224, E)
	a = m.M
	hP = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	q = g + base.I32_trunc_sat_f64_u(hP)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4607182418800017408
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bZ)
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	if F != 0 {
		goto d
	}
	b0 = Fn10115(m, 432976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(b0)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = al
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ej
	Fn9394(m, b+2032, b+1728, 2254272, b+1712)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = am
	an = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = an
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = am
	em = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = en
	Fn9304(m, b+2032, b+1696, b+1680, b+1664)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ao
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eo
	if base.I32_wrap_i64(ao) == 0 {
		goto f
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = s
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	Fn9166(m, b+2032, b+1648, 6328, b+1632, 3701040, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(G)
	H = g + G
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(H)+1840)))
	hQ = *(*float64)(unsafe.Add(a, uint32(H)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ap
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	et = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = t
	Fn9881(m, b+2032, b+1616, b+1600)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = hR
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(I)
	J = g + I
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(J)+1824)))
	hS = *(*float64)(unsafe.Add(a, uint32(J)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ar
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = u
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eu
	Fn9881(m, b+2032, b+1584, b+1568)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	as = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+752)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+744)) = hT
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(K)
	L = g + K
	at = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1856)))
	hU = *(*float64)(unsafe.Add(a, uint32(L)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = at
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = v
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ev
	Fn9881(m, b+2032, b+1552, b+1536)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(N)
	O = g + N
	au = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1872)))
	hV = *(*float64)(unsafe.Add(a, uint32(O)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = au
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = w
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ew
	Fn9881(m, b+2032, b+1520, b+1504)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	av = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(c)+456)) = hW
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(P)
	Q = g + P
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+576)))
	hX = *(*float64)(unsafe.Add(a, uint32(Q)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aw
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = x
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ex
	Fn9881(m, b+2032, b+1488, b+1472)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = C
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(R)
	S = g + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(S)+1888)))
	hY = *(*float64)(unsafe.Add(a, uint32(S)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ax
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = y
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ey
	Fn9881(m, b+2032, b+1456, b+1440)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = hZ
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(T)
	U = g + T
	az = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1904)))
	h0 = *(*float64)(unsafe.Add(a, uint32(U)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = h0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = z
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ez
	Fn9881(m, b+2208, b+1424, b+1408)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(V)
	W = g + V
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1920)))
	h1 = *(*float64)(unsafe.Add(a, uint32(W)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = h1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = A
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eA
	Fn9881(m, b+2192, b+1392, b+1376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o
	if o == 0 {
		goto c
	}
	if o != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
l:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	Fn10157(m, b+2240, b+1360, 178848, 3701112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(c)+832)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+824)) = h2
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eE
	Fn10157(m, b+2032, b+1344, 179528, 3701184)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eF
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*uint8)(unsafe.Add(a, uint32(c)+880)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+872)) = h3
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eH
	Fn10157(m, b+2160, b+1328, 216848, 3701256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = h4
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eJ
	Fn10157(m, b+2144, b+1312, 217448, 3701328)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = h5
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eL
	Fn10157(m, b+2032, b+1296, 183536, 3701400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = h6
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eN
	Fn10157(m, b+2032, b+1280, 97672, 3701472)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+552)) = h7
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eP
	Fn10157(m, b+2128, b+1264, 98080, 3701544)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = h8
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eR
	Fn10157(m, b+2112, b+1248, 98880, 3701616)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+696)) = h9
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eT
	Fn10157(m, b+2096, b+1232, 98952, 3701688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = ia
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eV
	Fn10157(m, b+2032, b+1216, 99048, 3701760)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+520)) = ib
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eX
	Fn10157(m, b+2032, b+1200, 99080, 3701832)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = ic
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eZ
	Fn10157(m, b+2032, b+1184, 101432, 3701904)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	id = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = id
	if uint32(base.I32_wrap_i64(aL)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e1
	Fn10157(m, b+2032, b+1168, 101488, 3701976)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = ie
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e3
	Fn10157(m, b+2032, b+1152, 101584, 3702048)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ig
	if uint32(base.I32_wrap_i64(aN)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e5
	Fn10157(m, b+2032, b+1136, 103928, 3702120)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = ih
	if uint32(base.I32_wrap_i64(aO)) < 3 {
		goto A
	}
	Fn10056(m, d)
	a = m.M
A:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e7
	Fn10157(m, b+2032, b+1120, 104176, 3702192)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = ii
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto B
	}
	Fn10056(m, d)
	a = m.M
B:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e9
	Fn10157(m, b+2032, b+1104, 104480, 3702264)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ij
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto C
	}
	Fn10056(m, d)
	a = m.M
C:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fb
	Fn10157(m, b+2032, b+1088, 105560, 3702336)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ik
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto D
	}
	Fn10056(m, d)
	a = m.M
D:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fd
	Fn10157(m, b+2080, b+1072, 105616, 3702408)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	il = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+680)) = il
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto E
	}
	Fn10056(m, d)
	a = m.M
E:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ff
	Fn10157(m, b+2032, b+1056, 105664, 3702480)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = im
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto F
	}
	Fn10056(m, d)
	a = m.M
F:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fh
	Fn10157(m, b+2032, b+1040, 105824, 3702552)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = in
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto G
	}
	Fn10056(m, d)
	a = m.M
G:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fj
	Fn10157(m, b+2032, b+1024, 105888, 3702624)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = io
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto H
	}
	Fn10056(m, d)
	a = m.M
H:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fl
	Fn10157(m, b+2032, b+1008, 106120, 3702696)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+576)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(c)+568)) = ip
	if uint32(base.I32_wrap_i64(aW)) < 3 {
		goto I
	}
	Fn10056(m, d)
	a = m.M
I:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fn
	Fn10157(m, b+2032, b+992, 106824, 3702768)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+600)) = iq
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto J
	}
	Fn10056(m, d)
	a = m.M
J:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fp
	Fn10157(m, b+2032, b+976, 106840, 3702840)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+720)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(c)+712)) = ir
	if uint32(base.I32_wrap_i64(aY)) < 3 {
		goto K
	}
	Fn10056(m, d)
	a = m.M
K:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fr
	Fn10157(m, b+2032, b+960, 106912, 3702912)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = is
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto L
	}
	Fn10056(m, d)
	a = m.M
L:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ft
	Fn10157(m, b+2032, b+944, 106976, 3702984)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	it = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+784)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(c)+776)) = it
	if uint32(base.I32_wrap_i64(a0)) < 3 {
		goto M
	}
	Fn10056(m, d)
	a = m.M
M:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fv
	Fn10157(m, b+2032, b+928, 107536, 3703056)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = iu
	if uint32(base.I32_wrap_i64(a1)) < 3 {
		goto N
	}
	Fn10056(m, d)
	a = m.M
N:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fx
	Fn10157(m, b+2032, b+912, 110696, 3703128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(c)+648)) = iv
	if uint32(base.I32_wrap_i64(a2)) < 3 {
		goto O
	}
	Fn10056(m, d)
	a = m.M
O:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fz
	Fn10157(m, b+2032, b+896, 110752, 3703200)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = iw
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto P
	}
	Fn10056(m, d)
	a = m.M
P:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fB
	Fn10157(m, b+2032, b+880, 110800, 3703272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = ix
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto Q
	}
	Fn10056(m, d)
	a = m.M
Q:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fD
	Fn10157(m, b+2032, b+864, 111176, 3703344)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+632)) = iy
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto R
	}
	Fn10056(m, d)
	a = m.M
R:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fF
	Fn10157(m, b+2032, b+848, 111328, 3703416)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = iz
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto S
	}
	Fn10056(m, d)
	a = m.M
S:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fH
	Fn10157(m, b+2032, b+832, 182800, 3703488)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+864)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(c)+856)) = iA
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto T
	}
	Fn10056(m, d)
	a = m.M
T:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fJ
	Fn10157(m, b+2032, b+816, 217848, 3703560)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+672)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(c)+664)) = iB
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto U
	}
	Fn10056(m, d)
	a = m.M
U:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fL
	Fn10157(m, b+2032, b+800, 185856, 3703632)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+896)) = uint8(a9)
	*(*float64)(unsafe.Add(a, uint32(c)+888)) = iC
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto V
	}
	Fn10056(m, d)
	a = m.M
V:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fN
	Fn10157(m, b+2032, b+784, 186552, 3703704)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+912)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+904)) = iD
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto W
	}
	Fn10056(m, d)
	a = m.M
W:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fP
	Fn10157(m, b+2032, b+768, 217216, 3703776)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = iE
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto X
	}
	Fn10056(m, d)
	a = m.M
X:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fR
	Fn10157(m, b+2032, b+752, 195976, 3703848)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+800)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(c)+792)) = iF
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto Y
	}
	Fn10056(m, d)
	a = m.M
Y:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fT
	Fn10157(m, b+2032, b+736, 196040, 3703920)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+816)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+808)) = iG
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto Z
	}
	Fn10056(m, d)
	a = m.M
Z:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fV
	Fn10157(m, b+2032, b+720, 106240, 3703992)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	be = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(be)
	*(*float64)(unsafe.Add(a, uint32(c)+616)) = iH
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto aa
	}
	Fn10056(m, d)
	a = m.M
aa:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fX
	Fn10157(m, b+2032, b+704, 110872, 3704064)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(bf)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = iI
	if uint32(base.I32_wrap_i64(bf)) < 3 {
		goto ab
	}
	Fn10056(m, d)
	a = m.M
ab:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fZ
	Fn10157(m, b+2032, b+688, 105640, 3704136)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(c)+472)) = iJ
	if uint32(base.I32_wrap_i64(bg)) < 3 {
		goto ac
	}
	Fn10056(m, d)
	a = m.M
ac:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f1
	Fn10157(m, b+2032, b+672, 106784, 3704208)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+488)) = iK
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto ad
	}
	Fn10056(m, d)
	a = m.M
ad:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	Fn10157(m, b+2032, b+656, 101464, 3704280)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bi)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = iL
	if uint32(base.I32_wrap_i64(bi)) < 3 {
		goto ae
	}
	Fn10056(m, d)
	a = m.M
ae:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f5
	Fn10157(m, b+2032, b+640, 207232, 3704352)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = iM
	if uint32(base.I32_wrap_i64(bj)) < 3 {
		goto af
	}
	Fn10056(m, d)
	a = m.M
af:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f7
	Fn10157(m, b+2032, b+624, 188448, 3704424)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+848)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(c)+840)) = iN
	if uint32(base.I32_wrap_i64(bk)) < 3 {
		goto ag
	}
	Fn10056(m, d)
	a = m.M
ag:
	bl = 4683548449151385600
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	Fn8806(m, b+2032, b+608)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = iO
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto ah
	}
	Fn10056(m, d)
	a = m.M
ah:
	n = 0
	cY = Fn10113(m, e+2655, n)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p
	bL = base.F64_convert_i32_u(cY)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bL
	cZ = Fn10113(m, e+2656, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = p
	bM = base.F64_convert_i32_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bM
	c0 = Fn10113(m, e+2657, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = p
	bN = base.F64_convert_i32_u(c0)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = bN
	c1 = Fn10113(m, e+2658, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = p
	bO = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = bO
	c2 = Fn10113(m, e+2659, d)
	a = m.M
	c3 = Fn10113(m, e+2660, n)
	a = m.M
	c4 = Fn10113(m, e+2661, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	bP = base.F64_convert_i32_u(c4)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = bP
	Fn9120(m, b+2032, 2)
	a = m.M
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f9
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	r = g + base.I32_trunc_sat_f64_u(iP)
	c5 = 6
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = bP
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(c6)
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	if X != 0 {
		goto ai
	}
	c7 = Fn10115(m, 433136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(c7)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gc
	Fn9394(m, b+2032, b+592, 2254344, b+576)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aj:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ge
	i = 0
	c9 = Fn10113(m, e+2662, i)
	a = m.M
	da = Fn10113(m, e+2663, i)
	a = m.M
	db = Fn10113(m, e+2664, i)
	a = m.M
	dc = Fn10113(m, e+2665, i)
	a = m.M
	dd = Fn10113(m, e+2666, i)
	a = m.M
	de = Fn10113(m, e+2667, i)
	a = m.M
	df = Fn10113(m, e+2668, d)
	a = m.M
	dg = Fn10113(m, e+2669, d)
	a = m.M
	dh = Fn10113(m, e+2670, i)
	a = m.M
	Y = 16
	Fn9120(m, b+2032, Y)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gg
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	f = g + base.I32_trunc_sat_f64_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bM
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bL
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bN
	di = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(di)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(c2)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(c3)
	*(*int32)(unsafe.Add(a, uint32(f)+18)) = 101058054
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = iQ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(gh)
	dj = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = base.F64_convert_i32_u(c9)
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(db)
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = base.F64_convert_i32_u(dc)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = base.F64_convert_i32_u(dd)
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = base.F64_convert_i32_u(de)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(f)+144)) = base.F64_convert_i32_u(dg)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = base.F64_convert_i32_u(dh)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	if Z != 0 {
		goto ak
	}
	dk = Fn10115(m, 433176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(dk)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bp
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gk
	Fn9394(m, b+2032, b+560, 2254416, b+544)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
al:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(c)+768)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(c)+760)) = bQ
	if uint32(base.I32_wrap_i64(bq)) < 3 {
		goto am
	}
	Fn10056(m, d)
	a = m.M
am:
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(dm)
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 0
	Fn7917(m, b+2064, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if do == 0 {
		goto an
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gp
	Fn9166(m, b+2032, b+528, 6328, b+512, 3741288, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gr
	aa = 0
	ab = Fn10106(m, aa, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+ab))) = aa
	D = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = D
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	Fn9212(m, b+2032, b+496, b+480)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = D
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gx
	Fn9212(m, b+2032, b+464, b+448)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = D
	ds = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if ds == 0 {
		goto ao
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gB
	Fn9166(m, b+2032, b+432, 318968, b+416, 3741360, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gF
	du = Fn10115(m, 435360)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(du)
	dv = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if dv == 0 {
		goto ap
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gJ
	Fn9166(m, b+2032, b+400, 435064, b+384, 3741432, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gN
	Fn10157(m, b+2032, b+368, 376, 3741504)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bt
	ac = 0
	dy = Fn10113(m, e+2723, ac)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dz == ac {
		goto aq
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gR
	Fn9166(m, b+2032, b+352, 435408, b+336, 3741576, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gV
	Fn10157(m, b+2032, b+320, 376, 3741648)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bv
	dC = Fn10113(m, e+2724, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dD == 0 {
		goto ar
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gZ
	Fn9166(m, b+2032, b+304, 217536, b+288, 3741864, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g3
	Fn10157(m, b+2032, b+272, 376, 3741936)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bx
	ad = 0
	dG = Fn10113(m, e+2725, ad)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dH == ad {
		goto as
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g7
	Fn9166(m, b+2032, b+256, 435432, b+240, 3742008, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hb
	Fn10157(m, b+2032, b+224, 376, 3742080)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bz
	dK = Fn10113(m, e+2726, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dL == 0 {
		goto at
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hf
	Fn9166(m, b+2032, b+208, 348448, b+192, 3743304, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hj
	Fn10157(m, b+2032, b+176, 376, 3743376)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bB
	ae = 0
	dO = Fn10113(m, e+2727, ae)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if dP == ae {
		goto au
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hn
	Fn9166(m, b+2032, b+160, 435544, b+144, 3743736, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hr
	Fn10157(m, b+2032, b+128, 376, 3743808)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bD
	dS = Fn10113(m, e+2728, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	bR = base.F64_convert_i32_u(dS)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = bR
	af = 3
	Fn9120(m, b+2032, af)
	a = m.M
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ht
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	j = g + base.I32_trunc_sat_f64_u(bS)
	dT = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dT)
	dU = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(dU)
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bF
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bR
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	if ag != 0 {
		goto av
	}
	dV = Fn10115(m, 435568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(dV)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hw
	Fn9394(m, b+2032, b+112, 2256144, b+96)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
aw:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	dX = Fn10113(m, e+2729, 0)
	a = m.M
	ah = 3
	Fn9120(m, b+2032, ah)
	a = m.M
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hz
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	k = g + base.I32_trunc_sat_f64_u(iR)
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dY)
	dZ = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(dZ)
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bH
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = base.F64_convert_i32_u(dX)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	if ai != 0 {
		goto ax
	}
	d0 = Fn10115(m, 435608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(d0)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	Fn9394(m, b+2032, b+80, 2256216, b+64)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
ay:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hE
	aj = 2
	Fn9120(m, b+2032, aj)
	a = m.M
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hG
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	l = g + base.I32_trunc_sat_f64_u(iS)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(hx)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bS
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = iT
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hH)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	if ak != 0 {
		goto az
	}
	d2 = Fn10115(m, 435664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(d2)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hK
	Fn9394(m, b+2032, b+48, 2256288, b+32)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
aA:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hO
	Fn9139(m, b+2032, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
		*(*int64)(unsafe.Add(a, uint32(l0))) = bK
		m.G0 = b + 4304
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(F)
	goto e
au:
	Fn10017(m, 42, 96824)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn10017(m, 42, 96824)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(X)
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto al
av:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ag)
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ai)
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ak)
	goto aA
}
func Fn10152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, e, f, g, h, d, i, j, q, r, s, c int32
	var t, u, v, w, k, l, n, o int64
	var x, y, z, A, B, C float64
	p = m.G0
	b = p - 32
	m.G0 = b
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	e = Fn10151(m, b+16, b)
	a = m.M
	if e != 2 {
		c = e
		goto a
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if k != 2 {
		l = k
		goto e
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	l = 1
e:
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n != 2 {
		o = n
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	o = 1
f:
	f = base.I32_wrap_i64(o)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto c
	}
	if f != 1 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(z, float64(0)) != 0 {
		goto g
	}
	c = 0
a:
	m.G0 = b + 32
	return c
b:
	c = 1
	goto a
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	c = base.B2i32(s == q)
	goto a
c:
	d = 0
	if g != 1 {
		c = d
		goto a
	}
	if f&-129 != 67 {
		c = d
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(B, float64(0)) != 0 {
		c = d
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(C)
	if i == 0 {
		goto b
	}
	j = i
	goto d
g:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_trunc_sat_f64_u(A)
	if h != 0 {
		j = h
		goto d
	}
	goto b
	goto b
}

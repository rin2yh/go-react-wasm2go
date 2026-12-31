package p14

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p13"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eG, b, eH, eI, ae, w, eJ, eK, d, a0, af, eL, eM, eN, a1, a2 int32
	var a3, a4, ag, eO, ah, ai, eP, eQ, eR, eS, eT, eU, B, eV, eW, a5 int32
	var a6, aj, F, eX, eY, eZ, e0, x, e1, a7, G, a8, a9, e2, ba, e3 int32
	var ak, bb, bc, e4, e5, bd, s, e6, e7, e8, al, e9, fa, am, fb, fc int32
	var an, fd, fe, be, bf, bg, ao, H, ff, fg, fh, y, t, bh, fi, bi int32
	var fj, ap, bj, bk, fk, fl, bl, bm, fm, bn, fn, aq, bo, bp, fo, bq int32
	var br, bs, bt, ar, I, fp, fq, fr, z, e, bu, fs, bv, ft, as, bw int32
	var bx, fu, by, bz, fv, bA, fw, at, bB, bC, fx, bD, fy, fz, fA, au int32
	var fB, fC, av, fD, fE, aw, fF, fG, fH, bE, fI, ax, bF, bG, fJ, bH int32
	var fK, ay, bI, bJ, fL, az, fM, fN, aA, fO, fP, bK, bL, bM, aB, J int32
	var fQ, fR, fS, C, u, bN, fT, bO, fU, aC, bP, bQ, fV, bR, bS, bT int32
	var bU, aD, K, fW, fX, fY, D, f, bV, fZ, bW, f0, aE, bX, bY, f1 int32
	var bZ, f2, f3, aF, f4, f5, aG, f6, f7, f8, b0, f9, aH, b1, b2, ga int32
	var gb, b3, b4, b5, aI, L, gc, gd, ge, E, N, b6, gf, b7, gg, aJ int32
	var b8, b9, gh, gi, ca, gj, gk, gl, gm, cb, aK, gn, gp, gq, O, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, aL int32
	var aM, aN int32
	var c, cc, gH, gI, cd, v, ce, cf, gJ, gK, gL, gM, gN, cg, gO, gP int64
	var gQ, gR, gS, ch, ci, gT, gU, cj, ck, cl, cm, cn, P, co, A, cp int64
	var cq, gV, cr, cs, gW, gX, aO, gY, ct, cu, gZ, g0, cv, g1, g2, cw int64
	var g3, g4, cx, cy, g5, g6, cz, g7, g8, cA, g9, ha, cB, cC, hb, hc int64
	var cD, hd, he, cE, hf, hg, cF, hh, hi, cG, hj, hk, cH, cI, cJ, cK int64
	var cL, Q, cM, hl, hm, cN, cO, cP, cQ, cR, R, cS, hn, ho, cT, cU int64
	var cV, cW, cX, S, cY, hp, hq, cZ, c0, c1, c2, c3, T, c4, U, V int64
	var c5, c6, hr, hs, ht, hu, hv, hw, hx, hy, c7, c8, hz, hA, hB, hC int64
	var c9, hD, hE, da, hF, hG, db, dc, hH, hI, dd, hJ, hK, de, hL, hM int64
	var df, dg, hN, hO, dh, hP, hQ, di, hR, hS, dj, hT, hU, dk, aP, dl int64
	var dm, dn, do, dp, aQ, dq, dr, ds, dt, du, aR, hV, hW, hX, hY, hZ int64
	var h0, dv, dw, h1, h2, h3, h4, h5, h6, dx, dy, h7, h8, dz, h9, dA int64
	var ia, ib, dB, ic, id, dC, dD, ie, ig, ih, ii, ij, ik, dE, dF, dG int64
	var dH, dI, W, dJ, dK, il, im, dL, dM, dN, dO, dP, X, dQ, Y, Z int64
	var aa, in, io, ip, iq, ir, is, it, iu, dR, dS, dT, dU, iv, iw, ix int64
	var iy, iz, iA, dV, dW, iB, iC, dX, iD, dY, dZ, iE, iF, iG, iH, iI int64
	var iJ, d0, d1, iK, iL, aS, iM, ab, d2, d3, d4, d5, aT, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, d6, d7, d8, d9, ea int64
	var ac, eb, ec, i1, i2, i3, i4, i5, i6, i7, ed, ee, i8, i9, ef, eg int64
	var ja, jb, jc, jd, eh, je, jf, ei, jg, jh, aU, ej, ek, el, em, ji int64
	var jj, en, eo, ep, eq, jk, jl, jm, jn, jo, jp, jq, jr, er, es, et int64
	var eu, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, aV, aW, aX, aY, jI, jJ, jK, jL, jM, jN, ev, ew, ex, ey, jO int64
	var jP, jQ, jR, jS, jT, jU, jV, ad, jW, jX, ez, eA, jY, jZ, j0, j1 int64
	var j2, j3, j4, eB, j5, g, j6, j7, j8, h, i, j, k, j9, ka, kb float64
	var l, n, kc, kd, o, p, ke, kf, q, r, kg, eC, eD, eE, eF, aZ float64
	var kh float64
	eG = m.G0
	b = eG - 4928
	m.G0 = b
	if 33030144 <= uint32(b+2880) {
		goto B
	}
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(eH-(b+2880)) < 131073 {
		goto B
	}
	Fn465(m, b+2880)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
B:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = base.I32_wrap_i64(cc)
	if ae != 33 {
		goto ac
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gI
	w = b + 2624
	eJ = 0
	eK = m.G0
	d = eK - 48
	m.G0 = d
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	j2 = *(*float64)(unsafe.Add(a, uint32(b+1856)))
	af = a0 + base.I32_trunc_sat_f64_u(j2)
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if eL == eJ {
		goto ad
	}
	eM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if eM != 0 {
		goto ae
	}
ad:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cd
b:
	cf = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cf
	gJ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gJ
	a1 = base.I32_wrap_i64(cf)
	if a1 == 33 {
		goto af
	}
	if a1 != 6 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
C:
	m.G0 = d + 48
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gN
	a2 = b + 1840
	a3 = 7664
	a4 = 6
	cg = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if cg&-129 == 67 {
		goto ah
	}
	B = 0
c:
	eB = base.F64_convert_i32_s(B)
ai:
	if base.F64_eq(eB, float64(0)) != 0 {
		goto d
	}
	if cc&4294967295 != 7 {
		goto aj
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(j5) == 0 {
		goto d
	}
aj:
	gO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gP
	Fn2092(m, b+2864, b+1824, 100832, 1141776)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if gQ&4294967167 != 67 {
		goto d
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gS
	Fn2092(m, b+2608, b+1808, 100832, 1141848)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ch
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[3]))))
	aj = a5 * 12
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	eX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if uint32(eX) <= uint32(F) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4]))) = F + a6
	eY = *(*int32)(unsafe.Add(a, _consts[6]))
	eZ = 72
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(F)>>4)))) = uint8(eZ)
	x = F
al:
	e1 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a7 + x
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a8 = x + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gU
	a9 = b + 1792
	g = *(*float64)(unsafe.Add(a, uint32(a9)))
	cj = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	ck = cj + -1
	if 3 < uint64(ck) {
		goto e
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto am
	}
	cl = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cl) {
		goto an
	}
	cm = cl
ao:
	P = cm
D:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = e5 + x
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	if P == 0 {
		goto ap
	}
	co = P
aq:
	*(*int64)(unsafe.Add(a, uint32(bd+e4)+16)) = co
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x+s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(x)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = A
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cq
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = A
	Fn580(m, l4, b+1776, b+1760, b+1744)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cr
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cs
	gW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cr
	Fn1292(m, b+2560, b+1728, b+1712)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if gY&4294967167 != 67 {
		goto ar
	}
	if aO != 72 {
		goto as
	}
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ct
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cu
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ct
	Fn1292(m, b+2816, b+976, b+960)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if al < 6 {
		goto f
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j6) == 0) != 0 {
		goto f
	}
	if al|128 == 195 {
		goto f
	}
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cv
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g2
	cw = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cv
	Fn651(m, b+2800, b+944, b+928)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
at:
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cx
	cy = 4681667184756260864
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cx
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g6
	Fn888(m, b+2784, b+912, b+896)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if am < 6 {
		goto g
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j7) == 0) != 0 {
		goto g
	}
	if am|128 == 195 {
		goto g
	}
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cz
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g8
	cA = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cz
	Fn651(m, b+2768, b+880, b+864)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
au:
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cB
	cC = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cB
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hc
	Fn888(m, b+2752, b+848, b+832)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if an < 6 {
		goto h
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(an == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j8) == 0) != 0 {
		goto h
	}
	if an|128 == 195 {
		goto h
	}
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cD
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = he
	cE = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	Fn651(m, b+2736, b+816, b+800)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
av:
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cF
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hi
	cG = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	Fn888(m, b+2720, b+784, b+768)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[3]))))
	ao = be * 12
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	ff = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[5])))
	if uint32(ff) <= uint32(H) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4]))) = H + bg
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(H)>>4)))) = uint8(bf)
	y = H
ax:
	t = s + y
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hk
	bh = b + 752
	h = *(*float64)(unsafe.Add(a, uint32(bh)))
	cH = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto i
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ay
	}
	cJ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cJ) {
		goto az
	}
	cK = cJ
aA:
	Q = cK
E:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = fl + y
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if Q == 0 {
		goto aB
	}
	cM = Q
aC:
	*(*int64)(unsafe.Add(a, uint32(bl+fk)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = -536561674253816
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hm
	bm = b + 736
	i = *(*float64)(unsafe.Add(a, uint32(bm)))
	cN = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto j
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aD
	}
	cP = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cP) {
		goto aE
	}
	cQ = cP
aF:
	R = cQ
F:
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = fo + y
	*(*int32)(unsafe.Add(a, uint32(bq))) = 3
	if R == 0 {
		goto aG
	}
	cS = R
aH:
	*(*int64)(unsafe.Add(a, uint32(bq+16)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(t))) = 4
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = -536561674354688
	br = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bs = 72
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[3]))))
	ar = br * 12
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if uint32(fp) <= uint32(I) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))) = I + bt
	fq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(I)>>4)))) = uint8(bs)
	z = I
aJ:
	e = s + z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ho
	bu = b + 720
	j = *(*float64)(unsafe.Add(a, uint32(bu)))
	cT = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	cU = cT + -1
	if 3 < uint64(cU) {
		goto k
	}
	switch base.I32_wrap_i64(cU) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aK
	}
	cV = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cV) {
		goto aL
	}
	cW = cV
aM:
	S = cW
G:
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	by = fu + z
	*(*int32)(unsafe.Add(a, uint32(by))) = 3
	if S == 0 {
		goto aN
	}
	cY = S
aO:
	*(*int64)(unsafe.Add(a, uint32(by+16)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = -536561674253816
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hq
	bz = b + 704
	k = *(*float64)(unsafe.Add(a, uint32(bz)))
	cZ = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto l
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aP
	}
	c1 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(c1) {
		goto aQ
	}
	c2 = c1
aR:
	T = c2
H:
	fx = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = fx + z
	*(*int32)(unsafe.Add(a, uint32(bD))) = 5
	if T == 0 {
		goto aS
	}
	c4 = T
aT:
	*(*int64)(unsafe.Add(a, uint32(bD+32)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = -536561674354688
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = V
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c5
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(z)
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c5
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hu
	Fn581(m, b+2832, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
m:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iU
	if aO != 72 {
		goto aU
	}
	iV = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iW
	Fn2092(m, b+2608, b+528, 73456, 1141920)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iY
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	b4 = 72
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[3]))))
	aI = b3 * 12
	L = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	gc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	if uint32(gc) <= uint32(L) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))) = L + b5
	gd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(L)>>4)))) = uint8(b4)
	E = L
aW:
	N = s + E
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i0
	b6 = b + 512
	r = *(*float64)(unsafe.Add(a, uint32(b6)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	d7 = d6 + -1
	if 3 < uint64(d7) {
		goto n
	}
	switch base.I32_wrap_i64(d7) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aX
	}
	d8 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(d8) {
		goto aY
	}
	d9 = d8
aZ:
	ac = d9
I:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = gi + E
	*(*int32)(unsafe.Add(a, uint32(ca))) = 1
	if ac == 0 {
		goto a0
	}
	eb = ac
a1:
	*(*int64)(unsafe.Add(a, uint32(ca+gh)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(E)
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i1
	Fn583(m, b+2608, b+496, b+480)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(l1)
	cb = s + l1
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+2864)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eh
	kg = *(*float64)(unsafe.Add(a, uint32(cb)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = kg
	if eh != 6 {
		goto a3
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jf
	Fn572(m, b+1904, b+352)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(ei+-1) {
		goto a4
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto J
	}
K:
	jM = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jM
	jN = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jN
	Fn2092(m, b+2608, b+208, 73456, 1142208)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ev
	Fn2092(m, b+2608, b+192, 73256, 1142280)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ey
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ex
	jQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	Fn1066(m, b+2608, b+176, b+160, b+144)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jT
a5:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jV
a6:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ad
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1302(m, b+2608, b+128, b+112)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
a7:
	gG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gG == 0 {
		goto a8
	}
	ez = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ez
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jZ
	aL = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM < 6 {
		goto L
	}
	if aM&2147483519 == 67 {
		goto L
	}
	kh = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kh) != 0) != 0 {
		aN = aL
		goto a9
	}
L:
	aN = b
a9:
	j0 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j1
ba:
	m.G0 = b + 4928
	return
a:
	return
ac:
	eB = base.F64_convert_i32_u(base.B2i32(2 < uint32(ae&-5)) & base.B2i32(ae&-129 != 67))
	goto ai
ae:
	eN = *(*int32)(unsafe.Add(a, uint32(af)+4))
	v = *(*int64)(unsafe.Add(a, uint32(a0+eN)))
	if v == 0 {
		ce = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
		goto b
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
		goto b
	}
	if v&4398046511104 != 0 {
		Fn1964(m, d+32, v)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto C
af:
	gK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gL
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	j3 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(j3))
	goto C
ah:
	j4 = *(*float64)(unsafe.Add(a, uint32(a2)))
	ag = base.I32_trunc_sat_f64_u(j4)
	if a3 == ag {
		B = 1
		goto c
	}
	eO = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = ah + ag
	eP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eP != a4 {
		goto bb
	}
	if cg == 195 {
		goto bc
	}
	eQ = Fn2073(m, a3, ag, a4)
	a = m.M
	B = eQ
	goto c
bb:
	B = eO
	goto c
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	eT = *(*int32)(unsafe.Add(a, uint32(ai+6)))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	B = base.B2i32(eR == eS) & base.B2i32(eT == eU)
	goto c
d:
	jG = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	jH = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jH
	Fn2092(m, b+2608, b+96, 73456, 1142352)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn2092(m, b+2608, b+80, 73256, 1142424)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aX
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	jK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jL
	Fn1291(m, b+2608, b+64, b+48, b+32)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto a7
ak:
	e0 = Fn1985(m, a6, 72)
	a = m.M
	x = e0
	goto al
e:
	P = cj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto D
am:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
bd:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bc = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
be:
	P = base.I64_extend_i32_u(bc) | -2212217395085312
	goto D
an:
	cm = 9221120237041090560
	goto ao
M:
	e2 = 0
	ba = Fn1963(m, e2, 4)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = ba + e3
	cn = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(ak))) = base.F64_lt(g, float64(0))
	if uint64(cn) < 4294967296 {
		goto bf
	}
	bb = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bb
	bc = ba
	goto be
bf:
	bb = 1
	goto bg
ap:
	co = -2243003720663040
	goto aq
ar:
	if aO != 72 {
		goto bh
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if az < 6 {
		goto o
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kc) == 0) != 0 {
		goto o
	}
	if az|128 == 195 {
		goto o
	}
	dv = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dw
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dw
	Fn651(m, b+2608, b+1504, b+1488)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h4
bi:
	dx = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dx
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dy
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h8
	Fn888(m, b+2608, b+1472, b+1456)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dz
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h9
	aA = base.I32_wrap_i64(dz)
	if aA < 6 {
		goto p
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.B2i32(aA == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kd) == 0) != 0 {
		goto p
	}
	if aA|128 == 195 {
		goto p
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dA
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ib
	dB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dA
	Fn651(m, b+2784, b+1440, b+1424)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
bj:
	dC = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dC
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dD
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dD
	Fn888(m, b+2608, b+1408, b+1392)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ii
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bL = 72
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[3]))))
	aB = bK * 12
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(fQ) <= uint32(J) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = J + bM
	fR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(J)>>4)))) = uint8(bL)
	C = J
bl:
	u = s + C
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = -536561674253816
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674253656
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ik
	bN = b + 1376
	o = *(*float64)(unsafe.Add(a, uint32(bN)))
	dE = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	dF = dE + -1
	if 3 < uint64(dF) {
		goto q
	}
	switch base.I32_wrap_i64(dF) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bm
	}
	dG = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(dG) {
		goto bn
	}
	dH = dG
bo:
	W = dH
N:
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = fV + C
	*(*int32)(unsafe.Add(a, uint32(bR))) = 3
	if W == 0 {
		goto bp
	}
	dJ = W
bq:
	*(*int64)(unsafe.Add(a, uint32(bR+16)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(u))) = 4
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = -536561674354688
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bT = 72
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[3]))))
	aD = bS * 12
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	if uint32(fW) <= uint32(K) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4]))) = K + bU
	fX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(K)>>4)))) = uint8(bT)
	D = K
bs:
	f = s + D
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = -536561674253816
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = -536561674253656
	dK = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dK
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	il = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = im
	bV = b + 1360
	p = *(*float64)(unsafe.Add(a, uint32(bV)))
	dL = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	dM = dL + -1
	if 3 < uint64(dM) {
		goto r
	}
	switch base.I32_wrap_i64(dM) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bt
	}
	dN = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(dN) {
		goto bu
	}
	dO = dN
bv:
	X = dO
O:
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = f1 + D
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 5
	if X == 0 {
		goto bw
	}
	dQ = X
bx:
	*(*int64)(unsafe.Add(a, uint32(bZ+32)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(f))) = 6
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = -536561674354688
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(D)
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aa
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iq
	Fn581(m, b+2832, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto m
as:
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hy
	Fn2092(m, b+2800, b+1264, 108456, 1256688)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c7
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c8
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hB
	Fn1292(m, b+2768, b+1248, b+1232)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if au < 6 {
		goto s
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.B2i32(au == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j9) == 0) != 0 {
		goto s
	}
	if au|128 == 195 {
		goto s
	}
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c9
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hE
	da = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c9
	Fn651(m, b+2752, b+1216, b+1200)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
by:
	db = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = db
	dc = 4681667184756260864
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = db
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hI
	Fn888(m, b+2736, b+1184, b+1168)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if av < 6 {
		goto t
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(av == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ka) == 0) != 0 {
		goto t
	}
	if av|128 == 195 {
		goto t
	}
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dd
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hK
	de = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dd
	Fn651(m, b+2720, b+1152, b+1136)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
bz:
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = df
	dg = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = df
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hO
	Fn888(m, b+2704, b+1120, b+1104)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if aw < 6 {
		goto u
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kb) == 0) != 0 {
		goto u
	}
	if aw|128 == 195 {
		goto u
	}
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dh
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hQ
	di = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dh
	Fn651(m, b+2688, b+1088, b+1072)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
bA:
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dj
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hU
	dk = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	Fn888(m, b+2672, b+1056, b+1040)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aP
	l = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	dm = dl + -1
	if 3 < uint64(dm) {
		goto v
	}
	switch base.I32_wrap_i64(dm) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bB
	}
	dn = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dn) {
		goto bC
	}
	do = dn
bD:
	aQ = do
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = -536561674253816
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aQ
	n = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto w
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bE
	}
	ds = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ds) {
		goto bF
	}
	dt = ds
bG:
	aR = dt
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = -536561674354688
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aR
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hY = *(*int64)(unsafe.Add(a, uint32(l4)))
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hX
	Fn1327(m, b+2832, b+1024, b+1008, b+992, 6, b+2192)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto m
f:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = g4
	goto at
g:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ha
	goto au
h:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hg
	goto av
aw:
	fh = Fn1985(m, bg, bf)
	a = m.M
	y = fh
	goto ax
i:
	Q = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto E
ay:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
bH:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bI:
	Q = base.I64_extend_i32_u(bk) | -2212217395085312
	goto E
az:
	cK = 9221120237041090560
	goto aA
R:
	fi = 0
	bi = Fn1963(m, fi, 4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = bi + fj
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(h, float64(0))
	if uint64(cL) < 4294967296 {
		goto bJ
	}
	bj = 2
bK:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bj
	bk = bi
	goto bI
bJ:
	bj = 1
	goto bK
aB:
	cM = -2243003720663040
	goto aC
j:
	R = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto F
aD:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
bL:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bM:
	R = base.I64_extend_i32_u(bp) | -2212217395085312
	goto F
aE:
	cQ = 9221120237041090560
	goto aF
S:
	fm = 0
	bn = Fn1963(m, fm, 4)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bn + fn
	cR = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(i, float64(0))
	if uint64(cR) < 4294967296 {
		goto bN
	}
	bo = 2
bO:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bo
	bp = bn
	goto bM
bN:
	bo = 1
	goto bO
aG:
	cS = -2243003720663040
	goto aH
aI:
	fr = Fn1985(m, bt, bs)
	a = m.M
	z = fr
	goto aJ
k:
	S = cT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto G
aK:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto k
	}
bP:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bx = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bQ:
	S = base.I64_extend_i32_u(bx) | -2212217395085312
	goto G
aL:
	cW = 9221120237041090560
	goto aM
T:
	fs = 0
	bv = Fn1963(m, fs, 4)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bv + ft
	cX = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(j, float64(0))
	if uint64(cX) < 4294967296 {
		goto bR
	}
	bw = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bw
	bx = bv
	goto bQ
bR:
	bw = 1
	goto bS
aN:
	cY = -2243003720663040
	goto aO
l:
	T = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto H
aP:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto l
	}
bT:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bC = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bU:
	T = base.I64_extend_i32_u(bC) | -2212217395085312
	goto H
aQ:
	c2 = 9221120237041090560
	goto aR
U:
	fv = 0
	bA = Fn1963(m, fv, 4)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bA + fw
	c3 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(k, float64(0))
	if uint64(c3) < 4294967296 {
		goto bV
	}
	bB = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bB
	bC = bA
	goto bU
bV:
	bB = 1
	goto bW
aS:
	c4 = -2243003720663040
	goto aT
s:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hG
	goto by
t:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hM
	goto bz
u:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hS
	goto bA
v:
	aQ = dl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto P
bB:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto v
	}
bX:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bY:
	aQ = base.I64_extend_i32_u(bG) | -2212217395085312
	goto P
bC:
	do = 9221120237041090560
	goto bD
V:
	fH = 0
	bE = Fn1963(m, fH, 4)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bE + fI
	dp = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(l, float64(0))
	if uint64(dp) < 4294967296 {
		goto bZ
	}
	bF = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bF
	bG = bE
	goto bY
bZ:
	bF = 1
	goto b0
w:
	aR = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto Q
bE:
	if base.F64_ge(n, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto w
	}
b1:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
b2:
	aR = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto Q
bF:
	dt = 9221120237041090560
	goto bG
W:
	fJ = 0
	bH = Fn1963(m, fJ, 4)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = bH + fK
	du = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(n, float64(0))
	if uint64(du) < 4294967296 {
		goto b3
	}
	bI = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bI
	bJ = bH
	goto b2
b3:
	bI = 1
	goto b4
bh:
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iu
	Fn2092(m, b+2608, b+1696, 108456, 1256760)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dR
	aF = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if aF < 6 {
		goto x
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ke) == 0) != 0 {
		goto x
	}
	if aF|128 == 195 {
		goto x
	}
	dT = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dU
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dU
	Fn651(m, b+2608, b+1680, b+1664)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iy
b5:
	dV = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dW
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iC
	Fn888(m, b+2608, b+1648, b+1632)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dX
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iD
	aG = base.I32_wrap_i64(dX)
	if aG < 6 {
		goto y
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kf) == 0) != 0 {
		goto y
	}
	if aG|128 == 195 {
		goto y
	}
	dY = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dY
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dZ
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dZ
	Fn651(m, b+2608, b+1616, b+1600)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iH
b6:
	d0 = 4680180645035507712
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d1
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d1
	Fn888(m, b+2608, b+1584, b+1568)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aS
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iM
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = -536561674253816
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = -536561674253656
	q = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	d2 = aS + -1
	if 3 < uint64(d2) {
		goto z
	}
	switch base.I32_wrap_i64(d2) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto b7
	}
	d3 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(d3) {
		goto b8
	}
	d4 = d3
b9:
	aT = d4
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = -536561674354688
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aT
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iP
	Fn1327(m, b+2832, b+1552, b+1536, b+1520, 6, b+1936)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto m
o:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h6
	goto bi
p:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = id
	goto bj
bk:
	fS = Fn1985(m, bM, bL)
	a = m.M
	C = fS
	goto bl
q:
	W = dE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto N
bm:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto q
	}
ca:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cb:
	W = base.I64_extend_i32_u(bQ) | -2212217395085312
	goto N
bn:
	dH = 9221120237041090560
	goto bo
Y:
	fT = 0
	bO = Fn1963(m, fT, 4)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bO + fU
	dI = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(o, float64(0))
	if uint64(dI) < 4294967296 {
		goto cc
	}
	bP = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bP
	bQ = bO
	goto cb
cc:
	bP = 1
	goto cd
bp:
	dJ = -2243003720663040
	goto bq
br:
	fY = Fn1985(m, bU, bT)
	a = m.M
	D = fY
	goto bs
r:
	X = dL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto O
bt:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto r
	}
ce:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cf:
	X = base.I64_extend_i32_u(bY) | -2212217395085312
	goto O
bu:
	dO = 9221120237041090560
	goto bv
Z:
	fZ = 0
	bW = Fn1963(m, fZ, 4)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = bW + f0
	dP = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(p, float64(0))
	if uint64(dP) < 4294967296 {
		goto cg
	}
	bX = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bX
	bY = bW
	goto cf
cg:
	bX = 1
	goto ch
bw:
	dQ = -2243003720663040
	goto bx
x:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iA
	goto b5
y:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iJ
	goto b6
z:
	aT = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto X
b7:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto z
	}
ci:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cj:
	aT = base.I64_extend_i32_u(b2) | -2212217395085312
	goto X
b8:
	d4 = 9221120237041090560
	goto b9
aa:
	f8 = 0
	b0 = Fn1963(m, f8, 4)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = b0 + f9
	d5 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(q, float64(0))
	if uint64(d5) < 4294967296 {
		goto ck
	}
	b1 = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = b1
	b2 = b0
	goto cj
ck:
	b1 = 1
	goto cl
aU:
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i7
	Fn2092(m, b+2608, b+608, 108472, 1256832)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ed
	i8 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i8
	i9 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i9
	Fn2092(m, b+2608, b+592, 73456, 1256904)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eg
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jc
	Fn1291(m, b+2608, b+576, b+560, b+544)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto a2
aV:
	ge = Fn1985(m, b5, b4)
	a = m.M
	E = ge
	goto aW
n:
	ac = d6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto I
aX:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
cm:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	b9 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cn:
	ac = base.I64_extend_i32_u(b9) | -2212217395085312
	goto I
aY:
	d9 = 9221120237041090560
	goto aZ
ab:
	gf = 0
	b7 = Fn1963(m, gf, 4)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = b7 + gg
	ea = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(r, float64(0))
	if uint64(ea) < 4294967296 {
		goto co
	}
	b8 = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = b8
	b9 = b7
	goto cn
co:
	b8 = 1
	goto cp
a0:
	eb = -2243003720663040
	goto a1
a3:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	Fn2092(m, b+2608, b+464, 7544, 1256976)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = et
	js = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = js
	jt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jt
	Fn2092(m, b+2656, b+448, 73456, 1257048)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jv
	Fn2092(m, b+2640, b+432, 73256, 1257120)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jD
	Fn1298(m, b+2608, b+416, b+400, b+384, b+368)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jF
	goto a6
J:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	Fn2092(m, b+2608, b+320, 7544, 1141992)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = el
	ji = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ji
	jj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jj
	Fn2092(m, b+2608, b+304, 73456, 1142064)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = en
	Fn2092(m, b+2608, b+288, 73256, 1142136)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eq
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jp
	Fn1298(m, b+2608, b+272, b+256, b+240, b+224)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jr
	goto a5
a4:
	if ei == 0 {
		goto K
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jh
	aK = b + 336
	aU = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if aU != 1 {
		goto cq
	}
	eE = *(*float64)(unsafe.Add(a, uint32(aK)))
	eF = float64(0)
	O = base.F64_gt(eE, eF) | base.F64_lt(eE, eF)
A:
	if O == 0 {
		goto K
	}
	goto J
cq:
	aZ = *(*float64)(unsafe.Add(a, uint32(aK)))
	if aU&-129 == 67 {
		gn = 0
		gp = *(*int32)(unsafe.Add(a, _consts[0]))
		gq = *(*int32)(unsafe.Add(a, uint32(gp+base.I32_trunc_sat_f64_u(aZ))))
		O = base.B2i32(gq != gn)
		goto A
	}
	if aU == 4 {
		O = base.F64_ne(aZ, float64(0))
		goto A
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto A
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto ba
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fj, b, cp, cq, fk, fl, fm, aH, aI, aJ, y, fn, z, fo, fp, e int32
	var cr, aK, fq, fr, fs, cs, ct, cu, cv, aL, ft, aM, aN, fu, fv, O int32
	var fw, fx, cw, af, cx, fy, fz, aO, aP, aQ, fA, c, ag, cy, fB, ah int32
	var cz, fC, P, A, fD, h, cA, cB, fE, ai, Q, B, fF, i, cC, cD int32
	var fG, aj, R, C, fH, j, cE, cF, fI, ak, S, D, fJ, k, cG, cH int32
	var fK, al, T, E, fL, l, cI, cJ, fM, am, fN, aR, aS, aT, fO, aU int32
	var aV, aW, fP, aX, aY, aZ, fQ, a0, a1, a2, fR, a3, a4, a5, F, fS int32
	var fT, f, cK, a6, fU, fV, fW, cL, cM, cN, cO, a7, fX, a8, a9, fY int32
	var fZ, f0, f1, f2, f3, U, f4, V, G, f5, n, cP, cQ, f6, an, W int32
	var H, f7, o, cR, cS, f8, ao, X, I, f9, p, cT, cU, ga, ap, Y int32
	var J, gb, q, cV, cW, gc, aq, Z, K, gd, r, cX, cY, ge, ar, aa int32
	var L, gf, s, cZ, c0, gg, as, gh, gi, gj, c1, c2, gk, gl, c3, ba int32
	var bb, ab, c4, gm, gn, c5, gp, c6, gq, c7, c8, c9, gr, gs, gt, gu int32
	var da, gv, db, gw, gx, bc, bd, be, gy, gz, gA, bf, bg, bh, gB, bi int32
	var gC, gD, gE, at, gF, bj, bk, bl, gG, gH, bm, gI, gJ, gK, au, gL int32
	var gM, bn, gN, gO, gP, av, gQ, bo, gR, gS, gT, aw, gU, bp, gV, gW int32
	var gX, ax, dc, ay, bq, gY, gZ, g0, g1, ac, br, g2, g3, bs, g4, g5 int32
	var g6, bt, bu, bv, g7, bw, g8, g9, ha, az, ad, N, hb, t, dd, de int32
	var hc, aA, hd, he, hf, hg, df, hh, dg, hi, bx, hj, hk, hl, aB, ae int32
	var hm, by, bz, bA, hn, ho, hp, hq, hr, bB, bC, bD, bE, hs, ht, hu int32
	var bF, bG, bH, hv, bI, bJ, bK, hw, bL, bM, bN, hx, bO, hy, hz, hA int32
	var aC, hB, bP, hC, hD, hE, aD, hF, bQ, bR, bS, hG, dh, di, bT, dj int32
	var dk, hH, bU, hI int32
	var d, bV, dl, dm, hJ, hK, hL, hM, hN, hO, dn, w, do, dp, hP, hQ int64
	var hR, hS, hT, dq, hU, hV, hW, hX, hY, hZ, bW, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, dr, ic, id, ie, ig, ds, ih, ii, ij int64
	var ik, dt, il, im, in, du, io, ip, iq, ir, is, dv, it, iu, iv, dw int64
	var iw, ix, iy, iz, iA, dx, iB, iC, iD, dy, iE, iF, iG, iH, iI, dz int64
	var iJ, iK, iL, dA, iM, iN, iO, iP, iQ, dB, iR, iS, iT, dC, iU, iV int64
	var iW, iX, iY, dD, dE, iZ, i0, i1, i2, dF, dG, i3, i4, i5, i6, dH int64
	var dI, i7, i8, i9, ja, dJ, dK, jb, jc, jd, je, dL, dM, jf, jg, jh int64
	var ji, jj, jk, dN, x, dO, dP, jl, jm, jn, jo, jp, dQ, jq, jr, dR int64
	var dS, js, jt, dT, ju, jv, jw, jx, jy, dU, jz, jA, jB, dV, jC, jD int64
	var jE, jF, jG, dW, jH, jI, jJ, dX, jK, jL, jM, jN, jO, dY, jP, jQ int64
	var jR, dZ, jS, jT, jU, jV, jW, d0, jX, jY, jZ, d1, j0, j1, j2, j3 int64
	var j4, d2, j5, j6, j7, d3, j8, j9, ka, kb, kc, kd, ke, d4, d5, kf int64
	var kg, d6, d7, aE, kh, ki, kj, kk, kl, km, d8, u, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, d9, ea, kx, ky, kz, kA, kB, kC, bX, kD int64
	var kE, kF, bY, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, bZ int64
	var kS, kT, kU, b0, kV, kW, kX, kY, kZ, k0, aF, eb, k1, k2, b1, k3 int64
	var k4, b2, k5, k6, k7, b3, k8, k9, la, lb, b4, lc, ld, le, b5, lf int64
	var lg, lh, li, ec, ed, ee, lj, lk, ll, lm, ef, eg, ln, lo, eh, ei int64
	var lp, lq, lr, ls, ej, ek, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var lD, lE, lF, lG, aG, el, lH, lI, b6, em, en, lJ, lK, eo, lL, lM int64
	var lN, lO, lP, lQ, lR, ep, v, lS, lT, lU, lV, eq, lW, lX, b7, lY int64
	var lZ, l6, l7, l8, l9, ma, mb, mc, md, me, mf, er, es, mg, mh, mi int64
	var mj, et, eu, mk, ml, mm, mn, ev, ew, mo, mp, mq, mr, ms, mt, mu int64
	var mv, mw, mx, ex, ey, my, mz, mA, mB, ez, eA, mC, mD, mE, mF, mG int64
	var mH, b8, mI, mJ, mK, b9, mL, mM, mN, mO, ca, mP, mQ, mR, cb, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, eB, eC, cc, cd, m8, ce, eD, cf, eE, g, m9 float64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np float64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF float64
	var eF, eG, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT float64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 float64
	var oa, eH, ob, oc, eI, eJ, eK, eL, cg, od, eM, eN, eO, eP, ch, eQ float64
	var eR, eS, eT, ci, eU, eV, eW, eX, cj, eY, eZ, e0, e1, ck, oe, of float64
	var og, oh, e2, e3, e4, e5, cl, oi, oj, ok, ol, e6, e7, e8, e9, fa float64
	var cm, om, on, oo, op, oq, or, fb, fc, fd, fe, cn, ff, fg, fh, fi float64
	var co, os float64
	_, _, _, _, _, _, _ = fn, gj, gl, gm, gy, hn, hp
	fj = m.G0
	b = fj - 4832
	m.G0 = b
	cp = -1
	cq = 0
aE:
	if cp == 1 {
		c9 = cq
		goto U
	}
	if 33030144 <= uint32(b+2720) {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fk-(b+2720)) < 131073 {
		goto V
	}
	Fn465(m, b+2720)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
V:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bV == d {
		goto aF
	}
	if bV != 7 {
		goto W
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(m3) != 0 {
		goto W
	}
aF:
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fm == 0 {
		goto aG
	}
	dl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dl
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dm
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hK
	aH = b + 200
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto X
	}
	if aI&2147483519 == 67 {
		goto X
	}
	m4 = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m4) != 0) != 0 {
		aJ = aH
		goto aH
	}
X:
	aJ = b + 184
aH:
	hL = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
a:
	m.G0 = b + 4832
	return
aI:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m2
	goto a
b:
	hG = int32(m.ExcTag)
	m0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hG == 0 {
		goto aJ
	}
	m.ExcPending = 1
aK:
	return
Y:
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hF == 0 {
		goto aI
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mX
	bQ = b + 232
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if bR < 6 {
		goto Z
	}
	if bR&2147483519 == 67 {
		goto Z
	}
	os = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(bR != 7)|base.B2i32(base.I32_trunc_sat_f64_u(os) != 0) != 0 {
		bS = bQ
		goto aL
	}
Z:
	bS = b + 216
aL:
	mY = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mZ
	goto a
c:
	mG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mH
	Fn2092(m, b+2672, b+296, 101384, 1150272)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b8
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mI
	if 1 < uint64(b8+-1) {
		goto aM
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) != 1 {
		goto l
	}
aa:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ca
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = mP
	if 1 < uint64(ca+-1) {
		goto aN
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) != 1 {
		goto m
	}
ab:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mT
	goto Y
n:
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hw == 0 {
		goto aO
	}
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ez
	eA = 4679842545209966592
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eA
	mC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mD
	bL = b + 1784
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if bM < 6 {
		goto ac
	}
	if bM&2147483519 == 67 {
		goto ac
	}
	or = *(*float64)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(bM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(or) != 0) != 0 {
		bN = bL
		goto aP
	}
ac:
	bN = b + 1768
aP:
	mE = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mF
	goto a
o:
	hv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hv == 0 {
		goto aQ
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ex
	ey = 4679843644721594368
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ey
	my = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mz
	bI = b + 1720
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if bJ < 6 {
		goto ad
	}
	if bJ&2147483519 == 67 {
		goto ad
	}
	oq = *(*float64)(unsafe.Add(a, uint32(bI)))
	if base.B2i32(bJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oq) != 0) != 0 {
		bK = bI
		goto aR
	}
ad:
	bK = b + 1704
aR:
	mA = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mB
	goto a
ae:
	ev = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ev
	ew = 4681707866686488576
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ew
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ev
	Fn888(m, b+2640, b+1048, b+1032)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto b
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hu == 0 {
		goto aS
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mt
	bF = b + 1016
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if bG < 6 {
		goto af
	}
	if bG&2147483519 == 67 {
		goto af
	}
	op = *(*float64)(unsafe.Add(a, uint32(bF)))
	if base.B2i32(bG != 7)|base.B2i32(base.I32_trunc_sat_f64_u(op) != 0) != 0 {
		bH = bF
		goto aT
	}
af:
	bH = b + 1000
aT:
	mu = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto a
d:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mn
	goto ae
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if bE < 6 {
		goto d
	}
	oo = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(bE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oo) == 0) != 0 {
		goto d
	}
	if bE|128 == 195 {
		goto d
	}
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = et
	eu = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eu
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = et
	Fn651(m, b+2656, b+1080, b+1064)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto b
	}
	goto ae
p:
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hr == 0 {
		goto aU
	}
	er = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = er
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	mg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mh
	bB = b + 168
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bC < 6 {
		goto ah
	}
	if bC&2147483519 == 67 {
		goto ah
	}
	on = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(on) != 0) != 0 {
		bD = bB
		goto aV
	}
ah:
	bD = b + 152
aV:
	mi = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mj
	goto a
aW:
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = hq + -1
	goto p
aX:
	me = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mf
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = ho + -1
	goto a
aY:
	lF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lG
	Fn2092(m, b+2032, b+632, 101384, 1150992)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aG
	el = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aG
	if 1 < uint64(aG+-1) {
		goto aZ
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	e3 = float64(0)
	if base.F64_gt(e2, e3)|base.F64_lt(e2, e3) != 1 {
		goto q
	}
ai:
	em = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = em
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = en
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lK
	ad = b + 600
	N = b + 584
	hb = m.G0
	t = hb - 32
	m.G0 = t
	eo = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if eo != 1 {
		goto a0
	}
	lL = *(*int64)(unsafe.Add(a, uint32(N)+8))
	oi = *(*float64)(unsafe.Add(a, uint32(ad)))
	oj = *(*float64)(unsafe.Add(a, uint32(N)))
	aA = base.B2i32(lL == 1) & base.F64_eq(oi, oj)
r:
	m.G0 = t + 32
	if aA != 0 {
		goto a1
	}
	ae = b + 2688
s:
	lY = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lZ
	hm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hm == 0 {
		goto a2
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l9
	by = b + 472
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if bz < 6 {
		goto aj
	}
	if bz&2147483519 == 67 {
		goto aj
	}
	om = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.B2i32(bz != 7)|base.B2i32(base.I32_trunc_sat_f64_u(om) != 0) != 0 {
		bA = by
		goto a3
	}
aj:
	bA = b + 456
a3:
	ma = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mb
	goto a
a4:
	kV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kW
	Fn2092(m, b+2704, b+952, 75088, 1150704)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k0
	Fn2092(m, b+2112, b+936, 101384, 1150776)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aF
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eb
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l5))) = eb
	if 1 < uint64(aF+-1) {
		goto a5
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) != 1 {
		goto t
	}
ak:
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g6 == 0 {
		goto a6
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lA
	bt = b + 696
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if bu < 6 {
		goto al
	}
	if bu&2147483519 == 67 {
		goto al
	}
	oh = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oh) != 0) != 0 {
		bv = bt
		goto a7
	}
al:
	bv = b + 680
a7:
	lB = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lC
	goto a
a8:
	kO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kP
	Fn2092(m, b+2704, b+1128, 74928, 1150560)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kR
	Fn2092(m, b+2688, b+1112, 101384, 1150632)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kS
	if 1 < uint64(bZ+-1) {
		goto a9
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) != 1 {
		goto u
	}
	goto ag
ba:
	kB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kC
	Fn2092(m, b+2704, b+1224, 101384, 1150488)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bX
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kD
	if 1 < uint64(bX+-1) {
		goto bb
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) != 1 {
		goto v
	}
am:
	gF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gF == 0 {
		goto bc
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kJ
	bj = b + 1192
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if bk < 6 {
		goto an
	}
	if bk&2147483519 == 67 {
		goto an
	}
	od = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(bk != 7)|base.B2i32(base.I32_trunc_sat_f64_u(od) != 0) != 0 {
		bl = bj
		goto bd
	}
an:
	bl = b + 1176
bd:
	kK = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto a
be:
	gA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gA == 0 {
		goto bf
	}
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d9
	ea = 4681705667663233024
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ea
	kx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ky
	bf = b + 1288
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bg < 6 {
		goto ao
	}
	if bg&2147483519 == 67 {
		goto ao
	}
	oc = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.B2i32(bg != 7)|base.B2i32(base.I32_trunc_sat_f64_u(oc) != 0) != 0 {
		bh = bf
		goto bg
	}
ao:
	bh = b + 1272
bg:
	kz = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
	goto a
U:
	if c9 != 0 {
		goto aW
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aE
	kh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = km
	Fn1291(m, b+2688, b+136, b+120, b+104)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if gs == 6 {
		goto bh
	}
	gt = 0
	gu = *(*int32)(unsafe.Add(a, _consts[14]))
	da = Fn1963(m, gt, 6)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	db = da + gv
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(db))) = gu + 189
	eH = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = eH
	d8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d8
bh:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = u
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kq
	Fn194(m, b+2672, b+88, l2, b+72, b+56, b+40)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto aX
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ku
	bc = b + 24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if bd < 6 {
		goto ap
	}
	if bd&2147483519 == 67 {
		goto ap
	}
	ob = *(*float64)(unsafe.Add(a, uint32(bc)))
	if base.B2i32(bd != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ob) != 0) != 0 {
		be = bc
		goto bi
	}
ap:
	be = b + 8
bi:
	kv = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kw
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = gz + -1
	goto a
W:
	y = base.I32_wrap_i64(bV)
	fn = base.B2i32(y != 33)
	if y != 33 {
		goto bj
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hO
	z = b + 2512
	fo = 0
	fp = m.G0
	e = fp - 48
	m.G0 = e
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	m5 = *(*float64)(unsafe.Add(a, uint32(b+1848)))
	aK = cr + base.I32_trunc_sat_f64_u(m5)
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fq == fo {
		goto bk
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if fr != 0 {
		goto bl
	}
bk:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dn
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dn
e:
	dp = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dp
	hP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hP
	cs = base.I32_wrap_i64(dp)
	if cs == 33 {
		goto bm
	}
	if cs != 6 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
aq:
	m.G0 = e + 48
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hT
	ct = b + 1832
	cu = 7648
	cv = 8
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	if dq&-129 == 67 {
		goto bo
	}
	O = 0
f:
	eC = base.F64_convert_i32_s(O)
bp:
	if base.F64_eq(eC, float64(0)) != 0 {
		goto bq
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hZ
	Fn2092(m, b+2496, b+344, 73488, 1150200)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	fx = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = fx + l2
	cd = *(*float64)(unsafe.Add(a, uint32(cw)+1912))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+1920)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.I64_extend_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cd
	if bW != 1 {
		goto br
	}
	if af != 1 {
		goto c
	}
	if base.F64_ne(cc, cd) != 0 {
		goto c
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto Y
aG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bj:
	if y == 6 {
		goto bs
	}
	eB = float64(0)
bt:
	eC = eB
	goto bp
bl:
	fs = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	w = *(*int64)(unsafe.Add(a, uint32(cr+fs)))
	if w == 0 {
		do = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = do
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = do
		goto e
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
		goto e
	}
	if w&4398046511104 != 0 {
		Fn1964(m, e+32, w)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto e
bn:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto aq
bm:
	hQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hR
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	m6 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m6))
	goto aq
bo:
	m7 = *(*float64)(unsafe.Add(a, uint32(ct)))
	aL = base.I32_trunc_sat_f64_u(m7)
	if cu == aL {
		O = 1
		goto f
	}
	ft = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = aM + aL
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fu != cv {
		goto bu
	}
	if dq == 195 {
		goto bv
	}
	fv = Fn2073(m, cu, aL, cv)
	a = m.M
	O = fv
	goto f
bu:
	O = ft
	goto f
bv:
	hU = *(*int64)(unsafe.Add(a, uint32(aN+4)))
	hV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	hW = *(*int64)(unsafe.Add(a, uint32(aN+4)))
	hX = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	O = base.B2i32(hU == hV) & base.B2i32(hW == hX)
	goto f
bs:
	eB = float64(1)
	goto bt
bq:
	if y&-129 != 67 {
		goto bw
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fz == 0 {
		goto bx
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h7
	aO = b + 376
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aP < 6 {
		goto as
	}
	if aP&2147483519 == 67 {
		goto as
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(aP != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m8) != 0) != 0 {
		aQ = aO
		goto by
	}
as:
	aQ = b + 360
by:
	h8 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h9
	goto a
br:
	cx = base.I32_wrap_i64(bW)
	if cx&-129 != 67 {
		goto bz
	}
	if af&127 == 67 {
		goto bA
	}
bz:
	if cx != af {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cc) == base.I32_trunc_sat_f64_u(cd) {
		goto ar
	}
	goto c
bA:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h3
	fy = Fn2075(m, b+328, b+312)
	a = m.M
	if fy == 0 {
		goto c
	}
	goto ar
bw:
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	c = fA + l2
	ce = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.I64_extend_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ce
	eD = *(*float64)(unsafe.Add(a, uint32(l5)))
	dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dr != 1 {
		goto bB
	}
	if ag != 1 {
		goto g
	}
	if base.F64_eq(eD, ce) != 0 {
		goto n
	}
g:
	cf = *(*float64)(unsafe.Add(a, uint32(c)+1944))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.I64_extend_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cf
	eE = *(*float64)(unsafe.Add(a, uint32(l5)))
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ds != 1 {
		goto bC
	}
	if ah != 1 {
		goto h
	}
	if base.F64_eq(eE, cf) != 0 {
		goto o
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	g = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1968)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dt
	m9 = *(*float64)(unsafe.Add(a, uint32(c)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = m9
	il = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dt
	P = b + 1688
	A = b + 1672
	fD = m.G0
	h = fD - 32
	m.G0 = h
	du = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if du != 1 {
		goto bD
	}
	io = *(*int64)(unsafe.Add(a, uint32(A)+8))
	na = *(*float64)(unsafe.Add(a, uint32(P)))
	nb = *(*float64)(unsafe.Add(a, uint32(A)))
	ai = base.B2i32(io == 1) & base.F64_eq(na, nb)
w:
	m.G0 = h + 32
	if ai != 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dv
	ne = *(*float64)(unsafe.Add(a, uint32(c)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = ne
	it = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dv
	Q = b + 1624
	B = b + 1608
	fF = m.G0
	i = fF - 32
	m.G0 = i
	dw = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if dw != 1 {
		goto bF
	}
	iw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	nf = *(*float64)(unsafe.Add(a, uint32(Q)))
	ng = *(*float64)(unsafe.Add(a, uint32(B)))
	aj = base.B2i32(iw == 1) & base.F64_eq(nf, ng)
x:
	m.G0 = i + 32
	if aj != 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dx
	nj = *(*float64)(unsafe.Add(a, uint32(c)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = nj
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dx
	R = b + 1560
	C = b + 1544
	fH = m.G0
	j = fH - 32
	m.G0 = j
	dy = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if dy != 1 {
		goto bH
	}
	iE = *(*int64)(unsafe.Add(a, uint32(C)+8))
	nk = *(*float64)(unsafe.Add(a, uint32(R)))
	nl = *(*float64)(unsafe.Add(a, uint32(C)))
	ak = base.B2i32(iE == 1) & base.F64_eq(nk, nl)
y:
	m.G0 = j + 32
	if ak != 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dz
	no = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = no
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dz
	S = b + 1496
	D = b + 1480
	fJ = m.G0
	k = fJ - 32
	m.G0 = k
	dA = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if dA != 1 {
		goto bJ
	}
	iM = *(*int64)(unsafe.Add(a, uint32(D)+8))
	np = *(*float64)(unsafe.Add(a, uint32(S)))
	nq = *(*float64)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(iM == 1) & base.F64_eq(np, nq)
z:
	m.G0 = k + 32
	if al != 0 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dB
	nt = *(*float64)(unsafe.Add(a, uint32(c)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = nt
	iR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dB
	T = b + 1432
	E = b + 1416
	fL = m.G0
	l = fL - 32
	m.G0 = l
	dC = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if dC != 1 {
		goto bL
	}
	iU = *(*int64)(unsafe.Add(a, uint32(E)+8))
	nu = *(*float64)(unsafe.Add(a, uint32(T)))
	nv = *(*float64)(unsafe.Add(a, uint32(E)))
	am = base.B2i32(iU == 1) & base.F64_eq(nu, nv)
A:
	m.G0 = l + 32
	if am == 0 {
		goto bM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fN == 0 {
		goto bN
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dD
	dE = 4679848592523919360
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dE
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i0
	aR = b + 1400
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS < 6 {
		goto at
	}
	if aS&2147483519 == 67 {
		goto at
	}
	ny = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(aS != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ny) != 0) != 0 {
		aT = aR
		goto bO
	}
at:
	aT = b + 1384
bO:
	i1 = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto a
bx:
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ib
	goto a
bB:
	cy = base.I32_wrap_i64(dr)
	if cy&-129 != 67 {
		goto bP
	}
	if ag&127 == 67 {
		goto bQ
	}
bP:
	if cy != ag {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eD) != base.I32_trunc_sat_f64_u(ce) {
		goto g
	}
	goto n
bQ:
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ig
	fB = Fn2075(m, b+1816, b+1800)
	a = m.M
	if fB != 0 {
		goto n
	}
	goto g
bC:
	cz = base.I32_wrap_i64(ds)
	if cz&-129 != 67 {
		goto bR
	}
	if ah&127 == 67 {
		goto bS
	}
bR:
	if cz != ah {
		goto h
	}
	if base.I32_trunc_sat_f64_u(eE) != base.I32_trunc_sat_f64_u(cf) {
		goto h
	}
	goto o
bS:
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ik
	fC = Fn2075(m, b+1752, b+1736)
	a = m.M
	if fC != 0 {
		goto o
	}
	goto h
bD:
	cA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = base.I32_wrap_i64(du)
	if cB&-129 != 67 {
		goto bT
	}
	if cA&-129 == 67 {
		ip = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ip
		iq = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = iq
		ir = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ir
		is = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = is
		fE = Fn2075(m, h+16, h)
		a = m.M
		ai = fE
		goto w
	}
bT:
	if cB != cA {
		ai = 0
		goto w
	}
	nc = *(*float64)(unsafe.Add(a, uint32(P)))
	nd = *(*float64)(unsafe.Add(a, uint32(A)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(nc) == base.I32_trunc_sat_f64_u(nd))
	goto w
bM:
	if y != 33 {
		goto bU
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jk
	F = b + 2288
	fS = 0
	fT = m.G0
	f = fT - 48
	m.G0 = f
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	nD = *(*float64)(unsafe.Add(a, uint32(b+1368)))
	a6 = cK + base.I32_trunc_sat_f64_u(nD)
	fU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fU == fS {
		goto bV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fV != 0 {
		goto bW
	}
bV:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dN
i:
	dP = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dP
	jl = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = jl
	cL = base.I32_wrap_i64(dP)
	if cL == 33 {
		goto bX
	}
	if cL != 6 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665131079630323712
au:
	m.G0 = f + 48
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jp
	cM = b + 1352
	cN = 7664
	cO = 6
	dQ = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	if dQ&-129 == 67 {
		goto bZ
	}
	U = 0
j:
	eG = base.F64_convert_i32_s(U)
b0:
	if base.F64_eq(eG, float64(0)) != 0 {
		goto p
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jr
	Fn2092(m, b+2272, b+1336, 73488, 1150416)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dR
	nG = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = nG
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dS
	nH = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dR
	js = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dS
	V = b + 1320
	G = b + 1304
	f5 = m.G0
	n = f5 - 32
	m.G0 = n
	dT = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if dT != 1 {
		goto b1
	}
	ju = *(*int64)(unsafe.Add(a, uint32(G)+8))
	nI = *(*float64)(unsafe.Add(a, uint32(V)))
	nJ = *(*float64)(unsafe.Add(a, uint32(G)))
	an = base.B2i32(ju == 1) & base.F64_eq(nI, nJ)
B:
	m.G0 = n + 32
	if an != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = g
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dU
	nM = *(*float64)(unsafe.Add(a, uint32(c)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = nM
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dU
	W = b + 1256
	H = b + 1240
	f7 = m.G0
	o = f7 - 32
	m.G0 = o
	dV = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if dV != 1 {
		goto b2
	}
	jC = *(*int64)(unsafe.Add(a, uint32(H)+8))
	nN = *(*float64)(unsafe.Add(a, uint32(W)))
	nO = *(*float64)(unsafe.Add(a, uint32(H)))
	ao = base.B2i32(jC == 1) & base.F64_eq(nN, nO)
C:
	m.G0 = o + 32
	if ao != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dW
	nR = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = nR
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dW
	X = b + 1160
	I = b + 1144
	f9 = m.G0
	p = f9 - 32
	m.G0 = p
	dX = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if dX != 1 {
		goto b3
	}
	jK = *(*int64)(unsafe.Add(a, uint32(I)+8))
	nS = *(*float64)(unsafe.Add(a, uint32(X)))
	nT = *(*float64)(unsafe.Add(a, uint32(I)))
	ap = base.B2i32(jK == 1) & base.F64_eq(nS, nT)
D:
	m.G0 = p + 32
	if ap != 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dY
	nW = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = nW
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dY
	Y = b + 984
	J = b + 968
	gb = m.G0
	q = gb - 32
	m.G0 = q
	dZ = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dZ != 1 {
		goto b4
	}
	jS = *(*int64)(unsafe.Add(a, uint32(J)+8))
	nX = *(*float64)(unsafe.Add(a, uint32(Y)))
	nY = *(*float64)(unsafe.Add(a, uint32(J)))
	aq = base.B2i32(jS == 1) & base.F64_eq(nX, nY)
E:
	m.G0 = q + 32
	if aq != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d0
	n1 = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = n1
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Z = b + 664
	K = b + 648
	gd = m.G0
	r = gd - 32
	m.G0 = r
	d1 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if d1 != 1 {
		goto b5
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	n2 = *(*float64)(unsafe.Add(a, uint32(Z)))
	n3 = *(*float64)(unsafe.Add(a, uint32(K)))
	ar = base.B2i32(j0 == 1) & base.F64_eq(n2, n3)
F:
	m.G0 = r + 32
	if ar != 0 {
		goto aY
	}
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d2
	n6 = *(*float64)(unsafe.Add(a, uint32(c)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = n6
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d2
	aa = b + 440
	L = b + 424
	gf = m.G0
	s = gf - 32
	m.G0 = s
	d3 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if d3 != 1 {
		goto b6
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	n7 = *(*float64)(unsafe.Add(a, uint32(aa)))
	n8 = *(*float64)(unsafe.Add(a, uint32(L)))
	as = base.B2i32(j8 == 1) & base.F64_eq(n7, n8)
G:
	m.G0 = s + 32
	if as == 0 {
		goto p
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ke
	Fn2092(m, b+1968, b+408, 73520, 1151136)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d4
	kf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kg
	Fn2092(m, b+1952, b+392, 73504, 1151208)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(l5))) = d7
	gj = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[13]))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = c2
	gk = *(*int32)(unsafe.Add(a, _consts[24]))
	if c1 < gk {
		c6 = c2
		goto av
	}
	gl = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	if c3 <= ba {
		c4 = ba
		goto b7
	}
	bb = ba
b8:
	if bb != 0 {
		goto b9
	}
	ab = 8
ca:
	if ab < c3 {
		bb = ab
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ab
	c4 = ab
b7:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[25]))
	c5 = Fn461(m, gn, c4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = c5
	if c5 != 0 {
		goto cb
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679848592523919360
	goto a
bK:
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fR == 0 {
		goto cc
	}
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dL
	dM = 4679839246675083264
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dM
	jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jg
	a3 = b + 1464
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if a4 < 6 {
		goto aw
	}
	if a4&2147483519 == 67 {
		goto aw
	}
	nC = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(a4 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nC) != 0) != 0 {
		a5 = a3
		goto cd
	}
aw:
	a5 = b + 1448
cd:
	jh = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ji
	goto a
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fQ == 0 {
		goto ce
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dJ
	dK = 4681704568151605248
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dK
	jb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jc
	a0 = b + 1528
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if a1 < 6 {
		goto ax
	}
	if a1&2147483519 == 67 {
		goto ax
	}
	nB = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.B2i32(a1 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nB) != 0) != 0 {
		a2 = a0
		goto cf
	}
ax:
	a2 = b + 1512
cf:
	jd = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = je
	goto a
bG:
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP == 0 {
		goto cg
	}
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dH
	dI = 4679847493012291584
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dI
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i8
	aX = b + 1592
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY < 6 {
		goto ay
	}
	if aY&2147483519 == 67 {
		goto ay
	}
	nA = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(aY != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nA) != 0) != 0 {
		aZ = aX
		goto ch
	}
ay:
	aZ = b + 1576
ch:
	i9 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ja
	goto a
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fO == 0 {
		goto ci
	}
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dF
	dG = 4679846393500663808
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dG
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i4
	aU = b + 1656
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV < 6 {
		goto az
	}
	if aV&2147483519 == 67 {
		goto az
	}
	nz = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(aV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nz) != 0) != 0 {
		aW = aU
		goto cj
	}
az:
	aW = b + 1640
cj:
	i5 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
	goto a
bF:
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = base.I32_wrap_i64(dw)
	if cD&-129 != 67 {
		goto ck
	}
	if cC&-129 == 67 {
		ix = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = ix
		iy = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(i))) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = iA
		fG = Fn2075(m, i+16, i)
		a = m.M
		aj = fG
		goto x
	}
ck:
	if cD != cC {
		aj = 0
		goto x
	}
	nh = *(*float64)(unsafe.Add(a, uint32(Q)))
	ni = *(*float64)(unsafe.Add(a, uint32(B)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(nh) == base.I32_trunc_sat_f64_u(ni))
	goto x
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cF = base.I32_wrap_i64(dy)
	if cF&-129 != 67 {
		goto cl
	}
	if cE&-129 == 67 {
		iF = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(j))) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = iI
		fI = Fn2075(m, j+16, j)
		a = m.M
		ak = fI
		goto y
	}
cl:
	if cF != cE {
		ak = 0
		goto y
	}
	nm = *(*float64)(unsafe.Add(a, uint32(R)))
	nn = *(*float64)(unsafe.Add(a, uint32(C)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(nm) == base.I32_trunc_sat_f64_u(nn))
	goto y
bJ:
	cG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cH = base.I32_wrap_i64(dA)
	if cH&-129 != 67 {
		goto cm
	}
	if cG&-129 == 67 {
		iN = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(k))) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = iQ
		fK = Fn2075(m, k+16, k)
		a = m.M
		al = fK
		goto z
	}
cm:
	if cH != cG {
		al = 0
		goto z
	}
	nr = *(*float64)(unsafe.Add(a, uint32(S)))
	ns = *(*float64)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(nr) == base.I32_trunc_sat_f64_u(ns))
	goto z
bL:
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = base.I32_wrap_i64(dC)
	if cJ&-129 != 67 {
		goto cn
	}
	if cI&-129 == 67 {
		iV = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = iW
		iX = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(l))) = iX
		iY = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = iY
		fM = Fn2075(m, l+16, l)
		a = m.M
		am = fM
		goto A
	}
cn:
	if cJ != cI {
		am = 0
		goto A
	}
	nw = *(*float64)(unsafe.Add(a, uint32(T)))
	nx = *(*float64)(unsafe.Add(a, uint32(E)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(nw) == base.I32_trunc_sat_f64_u(nx))
	goto A
ci:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679846393500663808
	goto a
cg:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679847493012291584
	goto a
ce:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681704568151605248
	goto a
cc:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679839246675083264
	goto a
bU:
	if 2 < uint32(y&-5) {
		goto co
	}
	eF = float64(0)
cp:
	eG = eF
	goto b0
bW:
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	x = *(*int64)(unsafe.Add(a, uint32(cK+fW)))
	if x == 0 {
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = dO
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = dO
		goto i
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
		goto i
	}
	if x&4398046511104 != 0 {
		Fn1964(m, f+32, x)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto i
bY:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(F))) = 4665148671816368128
	goto au
bX:
	jm = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jn
	Fn1036(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 195
	nE = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(nE))
	goto au
bZ:
	nF = *(*float64)(unsafe.Add(a, uint32(cM)))
	a7 = base.I32_trunc_sat_f64_u(nF)
	if cN == a7 {
		U = 1
		goto j
	}
	fX = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = a8 + a7
	fY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fY != cO {
		goto cq
	}
	if dQ == 195 {
		goto cr
	}
	fZ = Fn2073(m, cN, a7, cO)
	a = m.M
	U = fZ
	goto j
cq:
	U = fX
	goto j
cr:
	f0 = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	f1 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[11])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9+6)))
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	U = base.B2i32(f0 == f1) & base.B2i32(f2 == f3)
	goto j
co:
	eF = float64(1)
	goto cp
b1:
	cP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cQ = base.I32_wrap_i64(dT)
	if cQ&-129 != 67 {
		goto cs
	}
	if cP&-129 == 67 {
		jv = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(n))) = jx
		jy = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = jy
		f6 = Fn2075(m, n+16, n)
		a = m.M
		an = f6
		goto B
	}
cs:
	if cQ != cP {
		an = 0
		goto B
	}
	nK = *(*float64)(unsafe.Add(a, uint32(V)))
	nL = *(*float64)(unsafe.Add(a, uint32(G)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(nK) == base.I32_trunc_sat_f64_u(nL))
	goto B
b2:
	cR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cS = base.I32_wrap_i64(dV)
	if cS&-129 != 67 {
		goto ct
	}
	if cR&-129 == 67 {
		jD = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = jD
		jE = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = jE
		jF = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = jF
		jG = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = jG
		f8 = Fn2075(m, o+16, o)
		a = m.M
		ao = f8
		goto C
	}
ct:
	if cS != cR {
		ao = 0
		goto C
	}
	nP = *(*float64)(unsafe.Add(a, uint32(W)))
	nQ = *(*float64)(unsafe.Add(a, uint32(H)))
	ao = base.B2i32(base.I32_trunc_sat_f64_u(nP) == base.I32_trunc_sat_f64_u(nQ))
	goto C
b3:
	cT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cU = base.I32_wrap_i64(dX)
	if cU&-129 != 67 {
		goto cu
	}
	if cT&-129 == 67 {
		jL = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = jL
		jM = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = jM
		jN = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = jN
		jO = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = jO
		ga = Fn2075(m, p+16, p)
		a = m.M
		ap = ga
		goto D
	}
cu:
	if cU != cT {
		ap = 0
		goto D
	}
	nU = *(*float64)(unsafe.Add(a, uint32(X)))
	nV = *(*float64)(unsafe.Add(a, uint32(I)))
	ap = base.B2i32(base.I32_trunc_sat_f64_u(nU) == base.I32_trunc_sat_f64_u(nV))
	goto D
b4:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cW = base.I32_wrap_i64(dZ)
	if cW&-129 != 67 {
		goto cv
	}
	if cV&-129 == 67 {
		jT = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = jT
		jU = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = jU
		jV = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = jW
		gc = Fn2075(m, q+16, q)
		a = m.M
		aq = gc
		goto E
	}
cv:
	if cW != cV {
		aq = 0
		goto E
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(Y)))
	n0 = *(*float64)(unsafe.Add(a, uint32(J)))
	aq = base.B2i32(base.I32_trunc_sat_f64_u(nZ) == base.I32_trunc_sat_f64_u(n0))
	goto E
b5:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cY = base.I32_wrap_i64(d1)
	if cY&-129 != 67 {
		goto cw
	}
	if cX&-129 == 67 {
		j1 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = j1
		j2 = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = j2
		j3 = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = j3
		j4 = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = j4
		ge = Fn2075(m, r+16, r)
		a = m.M
		ar = ge
		goto F
	}
cw:
	if cY != cX {
		ar = 0
		goto F
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(Z)))
	n5 = *(*float64)(unsafe.Add(a, uint32(K)))
	ar = base.B2i32(base.I32_trunc_sat_f64_u(n4) == base.I32_trunc_sat_f64_u(n5))
	goto F
b6:
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c0 = base.I32_wrap_i64(d3)
	if c0&-129 != 67 {
		goto cx
	}
	if cZ&-129 == 67 {
		j9 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = j9
		ka = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = kb
		kc = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = kc
		gg = Fn2075(m, s+16, s)
		a = m.M
		as = gg
		goto G
	}
cx:
	if c0 != cZ {
		as = 0
		goto G
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(aa)))
	oa = *(*float64)(unsafe.Add(a, uint32(L)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(n9) == base.I32_trunc_sat_f64_u(oa))
	goto G
av:
	gq = *(*int32)(unsafe.Add(a, _consts[25]))
	c7 = gq + c6*164 + -164
	c8 = b + 1868
	if c8 == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = 0
	goto U
cb:
	gp = *(*int32)(unsafe.Add(a, _consts[13]))
	c6 = gp
	goto av
b9:
	ab = bb << 1
	goto ca
cy:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681705667663233024
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4681706767174860800
	goto am
bb:
	if bX == 0 {
		goto v
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kF
	bi = b + 1208
	bY = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if bY != 1 {
		goto cz
	}
	eK = *(*float64)(unsafe.Add(a, uint32(bi)))
	eL = float64(0)
	at = base.F64_gt(eK, eL) | base.F64_lt(eK, eL)
H:
	if at != 0 {
		goto am
	}
	goto v
cz:
	cg = *(*float64)(unsafe.Add(a, uint32(bi)))
	if bY&-129 == 67 {
		gC = 0
		gD = *(*int32)(unsafe.Add(a, _consts[0]))
		gE = *(*int32)(unsafe.Add(a, uint32(gD+base.I32_trunc_sat_f64_u(cg))))
		at = base.B2i32(gE != gC)
		goto H
	}
	if bY == 4 {
		at = base.F64_ne(cg, float64(0))
		goto H
	}
	at = base.B2i32(base.I32_trunc_sat_f64_u(cg) != 0)
	goto H
bc:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kN
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4681706767174860800
	goto d
a9:
	if bZ == 0 {
		goto u
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kU
	bm = b + 1096
	b0 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if b0 != 1 {
		goto cA
	}
	eO = *(*float64)(unsafe.Add(a, uint32(bm)))
	eP = float64(0)
	au = base.F64_gt(eO, eP) | base.F64_lt(eO, eP)
I:
	if au != 0 {
		goto ag
	}
	goto u
cA:
	ch = *(*float64)(unsafe.Add(a, uint32(bm)))
	if b0&-129 == 67 {
		gI = 0
		gJ = *(*int32)(unsafe.Add(a, _consts[0]))
		gK = *(*int32)(unsafe.Add(a, uint32(gJ+base.I32_trunc_sat_f64_u(ch))))
		au = base.B2i32(gK != gI)
		goto I
	}
	if b0 == 4 {
		au = base.F64_ne(ch, float64(0))
		goto I
	}
	au = base.B2i32(base.I32_trunc_sat_f64_u(ch) != 0)
	goto I
t:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k4
	Fn2092(m, b+2688, b+904, 101384, 1150848)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b2
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k5
	if 1 < uint64(b2+-1) {
		goto cB
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) != 1 {
		goto J
	}
aA:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b4
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lc
	if 1 < uint64(b4+-1) {
		goto cC
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		goto K
	}
aB:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l5))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = li
	dc = b + 840
	ay = 0
	ec = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	if ec&-129 == 67 {
		goto cD
	}
	ac = 0
k:
	if ac != 0 {
		goto cE
	}
	br = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if br < 6 {
		goto L
	}
	of = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(br == 7)&base.B2i32(base.I32_trunc_sat_f64_u(of) == 0) != 0 {
		goto L
	}
	if br|128 == 195 {
		goto L
	}
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ed
	ee = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ee
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ed
	Fn651(m, b+2608, b+824, b+808)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto b
	}
cF:
	ef = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ef
	eg = 4681708966198116352
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eg
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lo
	Fn888(m, b+2576, b+792, b+776)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if bs < 6 {
		goto M
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.B2i32(bs == 7)&base.B2i32(base.I32_trunc_sat_f64_u(og) == 0) != 0 {
		goto M
	}
	if bs|128 == 195 {
		goto M
	}
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eh
	ei = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ei
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eh
	Fn651(m, b+2560, b+760, b+744)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto b
	}
cG:
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ej
	ek = 4662483455630639104
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ek
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ej
	Fn888(m, b+2640, b+728, b+712)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto b
	}
cH:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = lw
	goto ak
a5:
	if aF == 0 {
		goto t
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k2
	bn = b + 920
	b1 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if b1 != 1 {
		goto cI
	}
	eS = *(*float64)(unsafe.Add(a, uint32(bn)))
	eT = float64(0)
	av = base.F64_gt(eS, eT) | base.F64_lt(eS, eT)
N:
	if av != 0 {
		goto ak
	}
	goto t
cI:
	ci = *(*float64)(unsafe.Add(a, uint32(bn)))
	if b1&-129 == 67 {
		gN = 0
		gO = *(*int32)(unsafe.Add(a, _consts[0]))
		gP = *(*int32)(unsafe.Add(a, uint32(gO+base.I32_trunc_sat_f64_u(ci))))
		av = base.B2i32(gP != gN)
		goto N
	}
	if b1 == 4 {
		av = base.F64_ne(ci, float64(0))
		goto N
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(ci) != 0)
	goto N
J:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k9
	Fn2092(m, b+2656, b+872, 320, 1150920)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lb
	goto aA
cB:
	if b2 == 0 {
		goto J
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k7
	bo = b + 888
	b3 = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if b3 != 1 {
		goto cJ
	}
	eW = *(*float64)(unsafe.Add(a, uint32(bo)))
	eX = float64(0)
	aw = base.F64_gt(eW, eX) | base.F64_lt(eW, eX)
O:
	if aw != 0 {
		goto aA
	}
	goto J
cJ:
	cj = *(*float64)(unsafe.Add(a, uint32(bo)))
	if b3&-129 == 67 {
		gR = 0
		gS = *(*int32)(unsafe.Add(a, _consts[0]))
		gT = *(*int32)(unsafe.Add(a, uint32(gS+base.I32_trunc_sat_f64_u(cj))))
		aw = base.B2i32(gT != gR)
		goto O
	}
	if b3 == 4 {
		aw = base.F64_ne(cj, float64(0))
		goto O
	}
	aw = base.B2i32(base.I32_trunc_sat_f64_u(cj) != 0)
	goto O
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
	goto aB
cC:
	if b4 == 0 {
		goto K
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = le
	bp = b + 856
	b5 = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if b5 != 1 {
		goto cK
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(bp)))
	e1 = float64(0)
	ax = base.F64_gt(e0, e1) | base.F64_lt(e0, e1)
P:
	if ax != 0 {
		goto aB
	}
	goto K
cK:
	ck = *(*float64)(unsafe.Add(a, uint32(bp)))
	if b5&-129 == 67 {
		gV = 0
		gW = *(*int32)(unsafe.Add(a, _consts[0]))
		gX = *(*int32)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(ck))))
		ax = base.B2i32(gX != gV)
		goto P
	}
	if b5 == 4 {
		ax = base.F64_ne(ck, float64(0))
		goto P
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0)
	goto P
cD:
	oe = *(*float64)(unsafe.Add(a, uint32(dc)))
	bq = base.I32_trunc_sat_f64_u(oe)
	if ay == bq {
		ac = 1
		goto k
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+bq)))
	if g0 != ay {
		goto cL
	}
	if ec == 195 {
		goto cM
	}
	g1 = Fn2073(m, ay, bq, ay)
	a = m.M
	ac = g1
	goto k
cL:
	ac = gY
	goto k
cM:
	ac = 1
	goto k
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4681710065709744128
	goto cH
L:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lm
	goto cF
M:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ls
	goto cG
a6:
	lD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lE
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	goto ai
aZ:
	if aG == 0 {
		goto q
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lI
	bw = b + 616
	b6 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if b6 != 1 {
		goto cN
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(bw)))
	e5 = float64(0)
	az = base.F64_gt(e4, e5) | base.F64_lt(e4, e5)
Q:
	if az != 0 {
		goto ai
	}
	goto q
cN:
	cl = *(*float64)(unsafe.Add(a, uint32(bw)))
	if b6&-129 == 67 {
		g8 = 0
		g9 = *(*int32)(unsafe.Add(a, _consts[0]))
		ha = *(*int32)(unsafe.Add(a, uint32(g9+base.I32_trunc_sat_f64_u(cl))))
		az = base.B2i32(ha != g8)
		goto Q
	}
	if b6 == 4 {
		az = base.F64_ne(cl, float64(0))
		goto Q
	}
	az = base.B2i32(base.I32_trunc_sat_f64_u(cl) != 0)
	goto Q
a0:
	dd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	de = base.I32_wrap_i64(eo)
	if de&-129 != 67 {
		goto cO
	}
	if dd&-129 == 67 {
		lM = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = lM
		lN = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = lN
		lO = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(t))) = lO
		lP = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = lP
		hc = Fn2075(m, t+16, t)
		a = m.M
		aA = hc
		goto r
	}
cO:
	if de != dd {
		aA = 0
		goto r
	}
	ok = *(*float64)(unsafe.Add(a, uint32(ad)))
	ol = *(*float64)(unsafe.Add(a, uint32(N)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(ok) == base.I32_trunc_sat_f64_u(ol))
	goto r
a1:
	lQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lR
	Fn2092(m, b+2656, b+568, 73696, 1151064)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if he == 6 {
		goto cP
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[14]))
	df = Fn1963(m, hf, 6)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = df + hh
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(dg))) = hg + 189
	e6 = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e6
	ep = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ep
cP:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lV
	Fn194(m, b+2640, b+552, l2, b+536, b+520, b+504)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(eq+-1) {
		goto cQ
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) == 1 {
		ae = b + 2640
		goto s
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4681711165221371904
	ae = b + 2640
	goto s
cQ:
	if eq == 0 {
		goto aC
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lX
	bx = b + 488
	b7 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if b7 != 1 {
		goto cR
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(bx)))
	fa = float64(0)
	aB = base.F64_gt(e9, fa) | base.F64_lt(e9, fa)
R:
	if aB == 0 {
		goto aC
	}
	ae = b + 2640
	goto s
cR:
	cm = *(*float64)(unsafe.Add(a, uint32(bx)))
	if b7&-129 == 67 {
		hj = 0
		hk = *(*int32)(unsafe.Add(a, _consts[0]))
		hl = *(*int32)(unsafe.Add(a, uint32(hk+base.I32_trunc_sat_f64_u(cm))))
		aB = base.B2i32(hl != hj)
		goto R
	}
	if b7 == 4 {
		aB = base.F64_ne(cm, float64(0))
		goto R
	}
	aB = base.B2i32(base.I32_trunc_sat_f64_u(cm) != 0)
	goto R
a2:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = md
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aS:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mx
	goto a
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679843644721594368
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679842545209966592
	goto a
l:
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mM
	Fn2092(m, b+2640, b+264, 320, 1150344)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto b
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mO
	goto aa
aM:
	if b8 == 0 {
		goto l
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mK
	bO = b + 280
	b9 = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	if b9 != 1 {
		goto cS
	}
	fd = *(*float64)(unsafe.Add(a, uint32(bO)))
	fe = float64(0)
	aC = base.F64_gt(fd, fe) | base.F64_lt(fd, fe)
S:
	if aC != 0 {
		goto aa
	}
	goto l
cS:
	cn = *(*float64)(unsafe.Add(a, uint32(bO)))
	if b9&-129 == 67 {
		hy = 0
		hz = *(*int32)(unsafe.Add(a, _consts[0]))
		hA = *(*int32)(unsafe.Add(a, uint32(hz+base.I32_trunc_sat_f64_u(cn))))
		aC = base.B2i32(hA != hy)
		goto S
	}
	if b9 == 4 {
		aC = base.F64_ne(cn, float64(0))
		goto S
	}
	aC = base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0)
	goto S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto ab
aN:
	if ca == 0 {
		goto m
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mR
	bP = b + 248
	cb = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	if cb != 1 {
		goto cT
	}
	fh = *(*float64)(unsafe.Add(a, uint32(bP)))
	fi = float64(0)
	aD = base.F64_gt(fh, fi) | base.F64_lt(fh, fi)
T:
	if aD != 0 {
		goto ab
	}
	goto m
cT:
	co = *(*float64)(unsafe.Add(a, uint32(bP)))
	if cb&-129 == 67 {
		hC = 0
		hD = *(*int32)(unsafe.Add(a, _consts[0]))
		hE = *(*int32)(unsafe.Add(a, uint32(hD+base.I32_trunc_sat_f64_u(co))))
		aD = base.B2i32(hE != hC)
		goto T
	}
	if cb == 4 {
		aD = base.F64_ne(co, float64(0))
		goto T
	}
	aD = base.B2i32(base.I32_trunc_sat_f64_u(co) != 0)
	goto T
aJ:
	dh = int32(m0)
	m.G0 = b
	di = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = b + 1868
	dk = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if dk == 0 {
		goto aD
	}
	if dj == 0 {
		goto aD
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if hH == dj {
		goto cU
	}
	bU = 0
cV:
	if bU != 0 {
		goto cW
	}
	Fn23(m, bT, di)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	cp = bU
	cq = di
	goto aE
aD:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	bU = dk
	goto cV
}
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cT, b, cU, cV, cW, cX, f, c, cY, cZ, c0, c1, L, c2, c3, c4 int32
	var c5, c6, c7, c8, an, c9, da, db, dc, ao, ap, dd, de, aq, ar, df int32
	var as, dg, at, au, dh, di, dj, dk, dl, dm, dn, do, dp, N, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, av, dz, dA, dB, dC, O, dD, dE, P int32
	var aw, dF, dG, dH, dI, dJ, dK, ax, dL, dM, dN, dO, ay, u, az, x int32
	var dP, dQ, dR, dS, dT, dU, y, dV, dW, dX, dY, dZ, d0, d1, aA, Q int32
	var z, R, d2, aB, S, l, n, T, d3, d4, d5, d6, d7, d8, d9, ea int32
	var U, eb, ec, ed, A, aC, aD, V, ee, ef, eg, B, eh, ei, ej, ek int32
	var el, W, em, en, eo, C, X, ep, eq, er, es, et, eu, g, aE, aF int32
	var ev, Y, ew, aG, aH, aI, p, aJ, Z, ex, ey, ez, eA, eB, eC, eD int32
	var q, h, eE, eF, eG, aK, eH, eI, eJ, aL, eK, eL, eM, aM, eN, eO int32
	var eP, aN, eQ, eR, eS, aO, eT, eU, eV, aP, eW, eX, eY, aQ, aa, aR int32
	var eZ, aS, aT, ab, e0, aU, e1, aV, aW, e2, e3, e4, e5, e6, e7, aX int32
	var aY, aZ, ac, D, e8, e9, fa, t, E, a0, fb, a1, fc, ad, a2, a3 int32
	var fd, fe, a4, a5, ff, a6, fg, ae, a7, a8, fh, a9, fi, fj, fk int32
	var d, fl, fm, fn, fo, fp, ba, fq, fr, bb, fs, ft, fu, fv, fw, fx int64
	var fy, fz, bc, fA, fB, bd, fC, fD, be, bf, fE, fF, fG, fH, bg, fI int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bh, bi, fT, fU, fV, fW int64
	var bj, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bk, bl, f8, f9 int64
	var bm, bn, bo, ga, gb, bp, gc, gd, bq, br, ge, gf, gg, gh, F, gi int64
	var gj, gk, bs, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, bt, bu int64
	var gx, gy, gz, gA, gB, gC, bv, bw, gD, gE, G, bx, by, gF, gG, H int64
	var gH, gI, gJ, gK, gL, bz, gM, gN, gO, gP, gQ, gR, gS, bA, bB, gT int64
	var gU, bC, gV, bD, gW, gX, gY, gZ, g0, g1, r, bE, bF, g2, g3, g4 int64
	var g5, g6, g7, bG, g8, g9, af, ha, hb, bH, hc, hd, bI, he, hf, ag int64
	var bJ, bK, bL, bM, hg, hh, hi, hj, hk, hl, bN, bO, bP, bQ, hm, hn int64
	var ho, hp, hq, hr, hs, ht, bR, bS, hu, hv, hw, hx, hy, hz, hA, hB int64
	var bT, hC, hD, ah, hE, hF, v, bU, hG, hH, hI, hJ, hK, hL, s, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var bV, bW, h3, bX, h4, h5, h6, h7, h8, h9, ia, ai, ib, bY, ic, id int64
	var bZ, b0, ie, ig, b1, b2, ih, ii, b3, b4, ij, ik, b5, b6, il, im int64
	var b7, b8, in, io, b9, ca, cb, ip, iq, ir, is, it, I, cc, cd, iu int64
	var iv, aj, iw, ix, ce, cf, iy, iz, iA, iB, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, J, cp, cq, cr, cs, ct, cu, cv, cw, K, cx, o, cy int64
	var cz, cA, iC, cB, cC, i, iD, iE int64
	var iF, e, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT float64
	var iU, iV, iW, iX, iY, cD, cE, cF, cG, cH, cI, ak, iZ, cJ, cK, cL float64
	var cM, al, cN, cO, cP, cQ, am, i0, i1, i2, cR, i3, w, i4, i5, i6 float64
	var i7, i8, i9, cS, j, k float64
	_, _ = dR, dY
	cT = m.G0
	b = cT - 6672
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cU-(b+2544)) < 131073 {
		goto v
	}
	Fn465(m, b+2544)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
v:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	fl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fm
	Fn2092(m, b+4624, b+1744, 88336, 1122480)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if fn != 1 {
		goto L
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.F64_eq(iF, float64(2)) != 0 {
		goto e
	}
L:
	fo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fp
	Fn2092(m, b+4624, b+1728, 88336, 1122552)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ba
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fr
	iH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iH
	if fq != 1 {
		goto w
	}
	if base.F64_ne(iG, float64(3)) != 0 {
		goto w
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iI = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bb
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bb
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fu
	Fn143(m, b+4624, cY, b+1712, b+1696)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fv
	iJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iJ
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fx
	Fn2092(m, b+2368, b+1680, 72792, 1122624)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fz
	Fn2092(m, b+2352, b+1664, 86672, 1122696)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if L < 6 {
		goto i
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iK) == 0) != 0 {
		goto i
	}
	if L|128 == 195 {
		goto i
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bc
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fB
	bd = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	Fn651(m, b+2336, b+1648, b+1632)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
M:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = be
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fF
	Fn888(m, b+2320, b+1616, b+1600)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fH
	Fn229(m, b+2304, c4, b+1584)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33030144 <= uint32(b+4624) {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c7-(b+4624)) < 131073 {
		goto x
	}
	Fn465(m, b+4624)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
x:
	an = f + c6
	iL = *(*float64)(unsafe.Add(a, uint32(an)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iL
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(an)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bg
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fI
	Fn2092(m, b+4592, b+1568, 86240, 1089504)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fO
	Fn1291(m, b+2288, b+1552, b+1536, b+1520)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fS
	Fn143(m, b+4624, db, b+1504, b+1488)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = iM
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = f + ao
	iN = *(*float64)(unsafe.Add(a, uint32(ap)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iN
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bh
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+1744)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bh
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fU
	Fn143(m, b+4624, ao, b+1472, b+1456)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = f + de
	iO = *(*float64)(unsafe.Add(a, uint32(aq)+1752))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1760)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = iO
	if uint32(ar) < 3 {
		goto e
	}
	df = 0
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	if as == df {
		goto e
	}
	if uint32(l1) < uint32(as) {
		goto N
	}
	dg = *(*int32)(unsafe.Add(a, _consts[33]))
	at = int32(uint32(l1) >> 5)
	au = dg + at&134217472 + at&224
	fV = *(*int64)(unsafe.Add(a, uint32(au)))
	fW = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if fV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fW^-1) == 0 {
		goto e
	}
N:
	dh = *(*int32)(unsafe.Add(a, _consts[34]))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(l1)>>9)))) = uint8(di)
e:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e6 == 0 {
		goto O
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iB
P:
	m.G0 = b + 6672
	return
a:
	return
y:
	ch = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aC)
	aX = 72
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[3]))))
	ac = aY * 12
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(e8) <= uint32(D) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = D + aZ
	e9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(D)>>4)))) = uint8(aX)
	t = D
R:
	E = f + t
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ci = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	a0 = b + 400
	j = *(*float64)(unsafe.Add(a, uint32(a0)))
	ck = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto j
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto S
	}
	cm = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cm) {
		goto T
	}
	cn = cm
U:
	J = cn
z:
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = fe + t
	*(*int32)(unsafe.Add(a, uint32(a4))) = 1
	if J == 0 {
		goto V
	}
	cp = J
W:
	*(*int64)(unsafe.Add(a, uint32(a4+fd)+16)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cq
	cr = 4680663880395915264
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cq
	a5 = b + 384
	k = *(*float64)(unsafe.Add(a, uint32(a5)))
	cs = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto k
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto X
	}
	cu = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cu) {
		goto Y
	}
	cv = cu
Z:
	K = cv
A:
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = fh + t
	*(*int32)(unsafe.Add(a, uint32(a9))) = 2
	if K == 0 {
		goto aa
	}
	cx = K
ab:
	*(*int64)(unsafe.Add(a, uint32(a9+8)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = o
	cy = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cy
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(t)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	Fn232(m, b+4624, b+368, b+352, b+336, b+320)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cC
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	Fn742(m, b+1824, b+304, b+288, b+272, b+256)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iE
	Fn1981(m, b+240)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1983(m, 42, 72808)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	iP = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bj
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bj
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fZ
	Fn143(m, b+4624, dj, b+1440, b+1424)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f1
	Fn2092(m, b+2528, b+1408, 72792, 1122768)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f3
	Fn2092(m, b+2512, b+1392, 90640, 1122840)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f7
	Fn2092(m, b+4624, b+1376, 72792, 1122912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f9
	Fn2092(m, b+4624, b+1360, 72792, 1122984)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bm
	Fn2092(m, b+2496, b+1344, 86672, 1123056)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if N < 6 {
		goto l
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iQ) == 0) != 0 {
		goto l
	}
	if N|128 == 195 {
		goto l
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bo
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gb
	bp = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	Fn651(m, b+2480, b+1328, b+1312)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
ad:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bq
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bq
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gf
	Fn888(m, b+2464, b+1296, b+1280)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gh
	Fn145(m, b+2208, ds, b+1264)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = F
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	iR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gi
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iR
	Fn229(m, b+2448, du, b+1248)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33030144 <= uint32(b+4624) {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dx-(b+4624)) < 131073 {
		goto B
	}
	Fn465(m, b+4624)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
B:
	av = f + dw
	iS = *(*float64)(unsafe.Add(a, uint32(av)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iS
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(av)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gl
	Fn2092(m, b+4592, b+1232, 86240, 1089504)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gs
	Fn1291(m, b+2432, b+1216, b+1200, b+1184)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gw
	Fn143(m, b+4624, dB, b+1168, b+1152)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if O < 6 {
		goto m
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iT) == 0) != 0 {
		goto m
	}
	if O|128 == 195 {
		goto m
	}
	bt = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bu
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bu
	Fn651(m, b+4624, b+1136, b+1120)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gA
ae:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bv
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gE
	Fn888(m, b+2240, b+1104, b+1088)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	G = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bx
	iU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iU
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = G
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(P)
	aw = f + P
	by = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+1776)))
	iV = *(*float64)(unsafe.Add(a, uint32(aw)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = by
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = by
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gG
	Fn143(m, b+4624, P, b+1072, b+1056)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	H = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gH
	iW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = e
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gJ
	Fn229(m, b+4624, dG, b+1040)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gL
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33030144 <= uint32(b+4624) {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dJ-(b+4624)) < 131073 {
		goto C
	}
	Fn465(m, b+4624)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
C:
	ax = f + dI
	iX = *(*float64)(unsafe.Add(a, uint32(ax)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iX
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bz
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gM
	Fn2092(m, b+4592, b+1024, 86240, 1089504)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gS
	Fn1291(m, b+2080, b+1008, b+992, b+976)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bB
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bA
	Fn143(m, b+4624, dN, b+960, b+944)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bC
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gV
	ay = 0
	bD = bC & 4294967295
	if bD != 7 {
		y = ay
		goto n
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	u = base.I32_trunc_sat_f64_u(iY)
	az = f + u
	x = int32(*(*uint16)(unsafe.Add(a, uint32(az)+6)))
	if x == 0 {
		y = u
		goto n
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gX
	dP = Fn706(m, b+928)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		y = u
		goto n
	}
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*int32)(unsafe.Add(a, _consts[35]))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dS+dT+x*24)+22)))
	if dU == 0 {
		goto af
	}
	y = u
n:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gZ
	Fn848(m, b+4624, b+912)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g1
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cD))))
	cE = cD
	aA = ay
	Q = y
	z = 65536
	R = dW
ag:
	d2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if R == 0 {
		goto ah
	}
	aB = f + Q
	S = f + base.I32_trunc_sat_f64_u(cE)
	l = aA + f + 9
	n = 0
	T = f
ai:
	if z != 65536 {
		goto aj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(d3) <= uint32(n) {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(d4) <= uint32(n) {
		goto o
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = *(*int64)(unsafe.Add(a, uint32(T+d5)))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
p:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g3
al:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+6)))
	if z == d8 {
		goto f
	}
	if bD != 7 {
		goto am
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d9 == d2 {
		goto f
	}
am:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g7
	Fn623(m, b+2064, b+896, b+880)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(bG+-1) {
		goto an
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto f
	}
b:
	aQ = n + 1
	if R != aQ {
		l = l + 12
		n = aQ
		T = T + 8
		goto ai
	}
ah:
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cc
	i8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i8
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aa)
	aR = f + aa
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+1744)))
	i9 = *(*float64)(unsafe.Add(a, uint32(aR)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iv
	Fn143(m, b+4624, aa, b+48, b+32)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aj
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(aS)
	aT = f + aS
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1760)))
	cS = *(*float64)(unsafe.Add(a, uint32(aT)+1752))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cS
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ab)
	if uint32(ab) < 3 {
		goto q
	}
	e0 = 0
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	if aU == e0 {
		goto q
	}
	if uint32(l1) < uint32(aU) {
		goto ao
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[33]))
	aV = int32(uint32(l1) >> 5)
	aW = e1 + aV&134217472 + aV&224
	iw = *(*int64)(unsafe.Add(a, uint32(aW)))
	ix = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	if iw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ix^-1) == 0 {
		goto q
	}
ao:
	e2 = *(*int32)(unsafe.Add(a, _consts[34]))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(l1)>>9)))) = uint8(e3)
q:
	e4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e4 == 0 {
		goto ac
	}
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ce
	cf = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cf
	iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iy
	Fn718(m, b+4624, b+16, 88336, b, 1123200, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto e
i:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fD
	goto M
l:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gd
	goto ad
m:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gC
	goto ae
af:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*int32)(unsafe.Add(a, _consts[35]))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ+d0+x*24)+8))
	cE = e
	aA = d1 + 8
	Q = u
	z = x
	R = dX
	goto ag
o:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bF
	goto p
aj:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if d6&4 == 0 {
		goto b
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bE == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bE
	d7 = *(*int32)(unsafe.Add(a, uint32(l+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(d7)
	goto al
ak:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
f:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hb
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = f + aC
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+176)))
	iZ = *(*float64)(unsafe.Add(a, uint32(aD)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bH
	if bH != 6 {
		goto ap
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hd
	Fn572(m, b+2048, b+768)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(bI+-1) {
		goto aq
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto D
	}
E:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hx
	Fn1291(m, b+4624, b+656, b+640, b+624)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hz
ar:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hB
as:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bT+-1) {
		goto at
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto F
	}
	goto b
an:
	if bG == 0 {
		goto b
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g9
	U = b + 864
	af = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if af != 1 {
		goto au
	}
	cH = *(*float64)(unsafe.Add(a, uint32(U)))
	cI = float64(0)
	A = base.F64_gt(cH, cI) | base.F64_lt(cH, cI)
r:
	if A == 0 {
		goto b
	}
	goto f
au:
	ak = *(*float64)(unsafe.Add(a, uint32(U)))
	if af&-129 == 67 {
		eb = 0
		ec = *(*int32)(unsafe.Add(a, _consts[0]))
		ed = *(*int32)(unsafe.Add(a, uint32(ec+base.I32_trunc_sat_f64_u(ak))))
		A = base.B2i32(ed != eb)
		goto r
	}
	if af == 4 {
		A = base.F64_ne(ak, float64(0))
		goto r
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto r
ap:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	Fn2092(m, b+2320, b+848, 72288, 1254096)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bP
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hr
	Fn1298(m, b+4624, b+832, b+816, b+800, b+784)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ht
	goto as
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	Fn2092(m, b+2384, b+736, 72288, 1123128)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hl
	Fn1298(m, b+2416, b+720, b+704, b+688, b+672)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ar
aq:
	if bI == 0 {
		goto E
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hf
	V = b + 752
	ag = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if ag != 1 {
		goto av
	}
	cL = *(*float64)(unsafe.Add(a, uint32(V)))
	cM = float64(0)
	B = base.F64_gt(cL, cM) | base.F64_lt(cL, cM)
s:
	if B == 0 {
		goto E
	}
	goto D
av:
	al = *(*float64)(unsafe.Add(a, uint32(V)))
	if ag&-129 == 67 {
		ee = 0
		ef = *(*int32)(unsafe.Add(a, _consts[0]))
		eg = *(*int32)(unsafe.Add(a, uint32(ef+base.I32_trunc_sat_f64_u(al))))
		B = base.B2i32(eg != ee)
		goto s
	}
	if ag == 4 {
		B = base.F64_ne(al, float64(0))
		goto s
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(al) != 0)
	goto s
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if X == 72 {
		goto aw
	}
	if X != 7 {
		goto ax
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if Q != base.I32_trunc_sat_f64_u(i0) {
		goto d
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+6)))
	if z != ep {
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l+-5)))
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if eq != base.I32_trunc_sat_f64_u(i1) {
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if er != es {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if et&1 != 0 {
		goto d
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hF
	eu = m.G0
	g = eu - 48
	m.G0 = g
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	i2 = *(*float64)(unsafe.Add(a, uint32(b+544)))
	aF = aE + base.I32_trunc_sat_f64_u(i2)
	ev = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Y = aE + ev
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	if ew != 0 {
		goto ay
	}
	aG = Y + n*20
	cR = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+17)))
	if v != 58 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = v
	bU = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(g))) = bU
	Fn2072(m, g+32, g)
	a = m.M
	hG = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hH
G:
	m.G0 = g + 48
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hK
aA:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ai
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ib
	if ai == 0 {
		goto b
	}
	if ai != 7 {
		goto aB
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(i5) == 0 {
		goto b
	}
aB:
	q = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if q|128 != 195 {
		goto c
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	h = f + base.I32_trunc_sat_f64_u(i6)
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	switch eE + -3 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	case 5:
		goto aE
	case 7:
		goto aF
	case 12:
		goto aG
	case 20:
		goto aH
	}
c:
	ca = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = e
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	i7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cb
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = it
	Fn154(m, b+4624, eX, b+96, b+80, b+64)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto b
at:
	if bT == 0 {
		goto b
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hD
	W = b + 608
	ah = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ah != 1 {
		goto aI
	}
	cP = *(*float64)(unsafe.Add(a, uint32(W)))
	cQ = float64(0)
	C = base.F64_gt(cP, cQ) | base.F64_lt(cP, cQ)
t:
	if C == 0 {
		goto b
	}
	goto F
aI:
	am = *(*float64)(unsafe.Add(a, uint32(W)))
	if ah&-129 == 67 {
		em = 0
		en = *(*int32)(unsafe.Add(a, _consts[0]))
		eo = *(*int32)(unsafe.Add(a, uint32(en+base.I32_trunc_sat_f64_u(am))))
		C = base.B2i32(eo != em)
		goto t
	}
	if ah == 4 {
		C = base.F64_ne(am, float64(0))
		goto t
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(am) != 0)
	goto t
g:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ia
	goto aA
h:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bW
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h3
	if base.I32_wrap_i64(bW) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aJ)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h4
	Fn1086(m, b+4624, b+560, p)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h6
aJ:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h8
	goto g
u:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bV
	goto h
d:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h0
	Fn1292(m, b+4624, b+528, b+512)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h2
	goto g
ax:
	if X&-129 != 67 {
		goto d
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if hQ != 1 {
		goto d
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hU
	Fn688(m, b+4624, b+496, b+480)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hW
	goto g
aw:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if hL != 1 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto H
	}
	p = base.I32_trunc_sat_f64_u(w)
aK:
	if 2147483646 < uint32(p) {
		goto I
	}
	if base.F64_ne(w, base.F64_convert_i32_u(p)) != 0 {
		goto I
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aJ = base.I32_trunc_sat_f64_u(i4)
	Z = f + aJ
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ex) <= uint32(p) {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ey) <= uint32(p) {
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+ez+p<<3)))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = s
	goto h
ay:
	aH = n << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(Y+n+aH&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hI
	i3 = *(*float64)(unsafe.Add(a, uint32(Y+aH+n&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = i3
	goto G
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cR
	goto G
H:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aM
	}
	aI = 0
aN:
	p = aI
	goto aK
aM:
	aI = -1
	goto aN
I:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hP
	Fn1292(m, b+2400, b+592, b+576)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto g
aL:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
aH:
	if q != 195 {
		goto aO
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aP = eU
aP:
	if aP != 100 {
		goto c
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b8
	in = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = io
	b9 = 4680664430151729152
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	eW = Fn2075(m, b+464, b+448)
	a = m.M
	if eW != 0 {
		goto y
	}
	goto c
aE:
	if q != 195 {
		goto aQ
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aO = eR
aR:
	if aO != 99 {
		goto c
	}
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b6
	il = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = im
	b7 = 4679871682268102656
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	eT = Fn2075(m, b+432, b+416)
	a = m.M
	if eT == 0 {
		goto c
	}
	goto y
aG:
	if q != 195 {
		goto aS
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aN = eO
aT:
	if aN != 100 {
		goto c
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b4
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ik
	b5 = 4680965146581925888
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	eQ = Fn2075(m, b+224, b+208)
	a = m.M
	if eQ == 0 {
		goto c
	}
	goto b
aF:
	if q != 195 {
		goto aU
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aM = eL
aV:
	if aM != 112 {
		goto c
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b2
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ii
	b3 = 4680020666093666304
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	eN = Fn2075(m, b+192, b+176)
	a = m.M
	if eN == 0 {
		goto c
	}
	goto b
aC:
	if q != 195 {
		goto aW
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aL = eI
aX:
	if aL != 114 {
		goto c
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b0
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ig
	b1 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	eK = Fn2075(m, b+160, b+144)
	a = m.M
	if eK == 0 {
		goto c
	}
	goto b
aD:
	if q != 195 {
		goto aY
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aK = eF
aZ:
	if aK != 104 {
		goto c
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bY
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = id
	bZ = 4680692467698237440
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	eH = Fn2075(m, b+128, b+112)
	a = m.M
	if eH == 0 {
		goto c
	}
	goto b
aY:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aK = eG
	goto aZ
aW:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aL = eJ
	goto aX
aU:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aM = eM
	goto aV
aS:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aN = eP
	goto aT
aQ:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aO = eS
	goto aR
aO:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aP = eV
	goto aP
O:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto P
Q:
	fa = Fn1985(m, aZ, aX)
	a = m.M
	t = fa
	goto R
j:
	J = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto z
S:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
a0:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a1:
	J = base.I64_extend_i32_u(a3) | -2212217395085312
	goto z
T:
	cn = 9221120237041090560
	goto U
J:
	fb = 0
	a1 = Fn1963(m, fb, 4)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a1 + fc
	co = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(j, float64(0))
	if uint64(co) < 4294967296 {
		goto a2
	}
	a2 = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a2
	a3 = a1
	goto a1
a2:
	a2 = 1
	goto a3
V:
	cp = -2243003720663040
	goto W
k:
	K = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto A
X:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
a4:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
a5:
	K = base.I64_extend_i32_u(a8) | -2212217395085312
	goto A
Y:
	cv = 9221120237041090560
	goto Z
K:
	ff = 0
	a6 = Fn1963(m, ff, 4)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = a6 + fg
	cw = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.F64_lt(k, float64(0))
	if uint64(cw) < 4294967296 {
		goto a6
	}
	a7 = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a7
	a8 = a6
	goto a5
a6:
	a7 = 1
	goto a7
aa:
	cx = -2243003720663040
	goto ab
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c5, b, c6, c7, c8, c9, da, db, aq, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, ar, dn, do, dp, dq, dr, ds, dt, du, as, at, dv int32
	var dw, dx, au, dy, X, dz, dA, dB, v, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, av, dT, Y, dU, dV, dW int32
	var w, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aw int32
	var ax, Z, x, eb, ec, ed, ee, h, ay, ef, y, eg, eh, ei, ej, az int32
	var aA, aa, z, ek, el, em, en, q, eo, aB, A, aC, ep, eq, er, es int32
	var et, eu, aD, ev, ew, ex, ey, aE, ez, aF, aG, ab, B, eA, eB, eC int32
	var eD, C, eE, eF, D, aH, aI, aJ, eG, eH, eI, aK, aL, aM, ac, E int32
	var eJ, eK, eL, r, F, aN, eM, aO, eN, ad, aP, aQ, eO, eP, aR, eQ int32
	var eR, eS, eT, eU, eV, aS, eW, aT, aU, ae, G, eX, eY, eZ, e0, H int32
	var e1, e2, I, aV, aW, aX, e3, aY, aZ, af, J, e4, e5, e6, e7, i int32
	var a0, e8, K, e9, fa, fb, fc, a1, a2, ag, L, fd, fe, ff, fg, s int32
	var fh, a3, N, a4, fi, fj, fk, fl, fm, fn, a5, fo, fp, t, p, fq int32
	var j, a6, a7, fr, O, a8, fs, a9, ba, ah, P, ft, fu, fv, fw, Q int32
	var fx, fy, R, bb, bc, bd, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var be, bf, bg, ai, S, fJ, fK, fL, u, T, bh, fM, bi, fN, aj, bj int32
	var bk, fO, fP, bl, fQ, fR, fS int32
	var c, bm, bn, fT, fU, fV, fW, bo, bp, fX, fY, ak, bq, br, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, bs, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, bt, gt, gu, bu int64
	var gv, gw, bv, gx, gy, gz, gA, gB, gC, gD, gE, gF, bw, gG, gH, gI int64
	var gJ, gK, bx, by, gL, gM, gN, gO, gP, gQ, bz, gR, gS, gT, gU, bA int64
	var gV, gW, gX, gY, bB, gZ, g0, al, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, bC, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, bD, bE, bF, bG, hq, hr, hs, ht, hu, bH, hv, hw, hx, hy int64
	var bI, hz, hA, am, hB, hC, hD, hE, hF, hG, bJ, hH, hI, hJ, hK, hL int64
	var hM, bK, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bL, hZ int64
	var bM, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, bN, bO, ic int64
	var id, bP, bQ, ie, ig, ih, ii, bR, bS, ij, ik, il, im, bT, in, io int64
	var ip, iq, ir, bU, bV, bW, is, it, iu, k, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, iF, iG, bX, bY, bZ, b0, iH, iI, iJ, iK, an, b1 int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, b2, b3, b4, b5, b6, b7 int64
	var b8, U, b9, l, ca, cb, cc, iV, cd, ce, d, iW, iX, iY, iZ, cf int64
	var cg, i0, i1, ch, ci, cj, ck, i2, i3, i4, i5, cl, cm, i6, i7, i8 int64
	var i9, V, ja, jb, jc, jd, je, jf, jg, jh, cn, co, ji, jj, jk, jl int64
	var n, jm, jn, jo, jp, jq, jr, js, jt, cp, ju, jv, cq, cr, cs, jw int64
	var jx, ct, jy, jz, jA, jB, jC, jD, jE, cu, cv, cw, cx, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, cy, cz, jN, jO, cA, cB, jP, jQ, jR, jS, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, W, cK, o, cL, cM, cN, jT, cO, cP int64
	var e, jU, jV int64
	var cQ, cR, jW, cS, jX, jY, cT, cU, jZ, j0, cV, cW, cX, cY, ao, cZ float64
	var j1, c0, c1, c2, c3, ap, c4, j2, j3, j4, j5, j6, f, j7, j8, j9 float64
	var ka, kb, g float64
	c5 = m.G0
	b = c5 - 5136
	m.G0 = b
	if 33030144 <= uint32(b+3088) {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c6-(b+3088)) < 131073 {
		goto l
	}
	Fn465(m, b+3088)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c8 == 0 {
		goto B
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bm
	bn = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bn
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	Fn718(m, b+3072, b+2160, 73776, b+2144, 1206648, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fW
	Fn2092(m, b+2816, b+2128, 101296, 1206720)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bo
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fY
	Fn2092(m, b+2816, b+2112, 89512, 1206792)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ak
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ak
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	br = ak & 4294967295
	if br != 7 {
		goto m
	}
	aq = base.I32_trunc_sat_f64_u(cQ)
	if aq != 0 {
		goto C
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn2092(m, b+3024, b+192, 88576, 1206864)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if dd != 1 {
		goto D
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f4
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(cR, float64(1))
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = f7
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bs
	if base.I32_wrap_i64(bs) == 0 {
		goto F
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gb
	Fn718(m, b+2976, b+160, 88576, b+144, 1206936, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = cR
	dg = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if dg == 0 {
		goto G
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gf
	Fn718(m, b+2992, b+128, 88568, b+112, 1207008, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gj
	Fn2092(m, b+2960, b+96, 88568, 1207080)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if dj == 0 {
		goto H
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	Fn718(m, b+2944, b+80, 89848, b+64, 1207152, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gq
	Fn2092(m, b+2928, b+48, 88040, 1207224)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if dm == 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4607182418800017408
J:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gs
	Fn2092(m, b+2896, b+32, 88040, 1207296)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if do == 0 {
		goto K
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bt
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gu
	bu = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bu
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn718(m, b+2880, b+16, 73776, b, 1207368, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
c:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	m.G0 = b + 5136
	return
a:
	return
L:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	be = 72
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[3]))))
	ai = bf * 12
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	if uint32(fJ) <= uint32(S) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))) = S + bg
	fK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(S)>>4)))) = uint8(be)
	u = S
N:
	T = fI + u
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	cD = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
	bh = b + 944
	g = *(*float64)(unsafe.Add(a, uint32(bh)))
	cF = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cG = cF + -1
	if 3 < uint64(cG) {
		goto e
	}
	switch base.I32_wrap_i64(cG) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	cH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cH) {
		goto P
	}
	cI = cH
Q:
	W = cI
n:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = fP + u
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if W == 0 {
		goto R
	}
	cK = W
S:
	*(*int64)(unsafe.Add(a, uint32(bl+fO)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = o
	cL = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(u)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cN
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jT
	Fn232(m, b+2816, b+928, b+912, b+896, b+880)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cP
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	Fn742(m, b+2224, b+864, b+848, b+832, b+816)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jV
	Fn1981(m, b+800)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1983(m, 42, 72808)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1983(m, 42, 72808)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1983(m, 42, 72808)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1983(m, 42, 72808)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ht
	Fn2092(m, b+2816, b+1712, 88568, 1208304)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hu
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = base.B2i32(bH == 1) & base.F64_eq(j1, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(av)
	if av != 1 {
		goto X
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hy
	Fn2092(m, b+2992, b+1696, 88544, 1208376)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(bI+-1) {
		goto Y
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto o
	}
f:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hG
	Fn2092(m, b+2816, b+1648, 88576, 1208520)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bJ
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hH
	if base.I32_wrap_i64(bJ) != 1 {
		goto Z
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hJ
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(c4, float64(1))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hM
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bK
	if base.I32_wrap_i64(bK) == 0 {
		goto W
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hQ
	Fn718(m, b+2912, b+1616, 88576, b+1600, 1208592, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c4
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if d1 == 0 {
		goto V
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hU
	Fn718(m, b+2816, b+1584, 88568, b+1568, 1208664, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hW
X:
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hY
	Fn2092(m, b+2816, b+1552, 101336, 1208736)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bL
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hZ
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3064)))
	if bL != 1 {
		goto p
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_ne(j2, float64(-1)) != 0 {
		goto p
	}
	if bM != 7 {
		goto q
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(j3) != 0 {
		goto q
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h3
	Fn2092(m, b+2816, b+1152, 88568, 1208808)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h5
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if d5 == 0 {
		goto U
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h9
	Fn718(m, b+2976, b+1136, 89848, b+1120, 1208880, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
ac:
	Fn1983(m, 42, 72808)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1983(m, 42, 72808)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hp
	Fn2092(m, b+2816, b+1776, 88568, 1208232)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bE
	bF = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bG
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bD
	Fn1294(m, b+2816, b+1760, b+1744, b+1728)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto c
s:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if dM == 0 {
		goto ac
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hj
	Fn718(m, b+2816, b+1808, 88568, b+1792, 1208160, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hl
	goto r
g:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g6
	Fn2092(m, b+2944, b+1872, 88576, 1208016)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dJ != 1 {
		goto ae
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g8
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(cZ, float64(1))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hb
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bC
	if base.I32_wrap_i64(bC) == 0 {
		goto ad
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hf
	Fn718(m, b+2896, b+1840, 88576, b+1824, 1208088, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cZ
	goto s
K:
	Fn1983(m, 42, 72808)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1983(m, 42, 72808)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1983(m, 42, 72808)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1983(m, 42, 72808)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1983(m, 42, 72808)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gw
	Fn2092(m, b+2816, b+2096, 73776, 1207440)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bv
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gx
	if bv != 1 {
		goto b
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_ne(jX, float64(0)) != 0 {
		goto b
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gD
	Fn263(m, b+2864, l1, b+2080, b+2064, b+2048)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gF
	Fn2092(m, b+2816, b+2032, 89584, 1207512)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bw
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gG
	if base.I32_wrap_i64(bw) != 7 {
		goto ag
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(jY) == 0 {
		goto b
	}
ag:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gI
	Fn2092(m, b+3024, b+2016, 89584, 1207584)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gK
	Fn2092(m, b+3008, b+2000, 89600, 1207656)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	by = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if by != 1 {
		goto ah
	}
	if bx != 1 {
		goto b
	}
	if base.F64_ne(cT, cU) != 0 {
		goto b
	}
t:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gQ
	Fn2092(m, b+2816, b+1952, 101336, 1207728)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bz
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gR
	if bz != 1 {
		goto b
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.F64_ne(jZ, float64(-1)) != 0 {
		goto b
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gT
	Fn2092(m, b+2816, b+1936, 88568, 1207800)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gU
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	au = base.B2i32(bA == 1) & base.F64_eq(j0, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(au)
	if au != 1 {
		goto r
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gY
	Fn2092(m, b+2976, b+1920, 88544, 1207872)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bB+-1) {
		goto ai
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto u
	}
	goto g
C:
	if aq == 0 {
		goto b
	}
	goto m
D:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f6
	Fn740(m, b+2816, b+176)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto E
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 2
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ar = base.I32_trunc_sat_f64_u(jW)
	if ar != 0 {
		goto aj
	}
	cS = float64(0)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cS
	if ar == 0 {
		goto c
	}
	goto J
aj:
	cS = float64(1)
	goto ak
ah:
	as = base.I32_wrap_i64(bx)
	at = base.I32_wrap_i64(by)
	if at&-129 != 67 {
		goto al
	}
	if as&-129 == 67 {
		goto am
	}
al:
	if at != as {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cT) == base.I32_trunc_sat_f64_u(cU) {
		goto t
	}
	goto b
am:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gO
	dv = Fn2075(m, b+1984, b+1968)
	a = m.M
	if dv == 0 {
		goto b
	}
	goto t
u:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g2
	Fn2092(m, b+2944, b+1888, 89560, 1207944)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g4
	goto s
ai:
	if bB == 0 {
		goto g
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g0
	X = b + 1904
	al = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if al != 1 {
		goto an
	}
	cX = *(*float64)(unsafe.Add(a, uint32(X)))
	cY = float64(0)
	v = base.F64_gt(cX, cY) | base.F64_lt(cX, cY)
h:
	if v == 0 {
		goto g
	}
	goto u
an:
	ao = *(*float64)(unsafe.Add(a, uint32(X)))
	if al&-129 == 67 {
		dz = 0
		dA = *(*int32)(unsafe.Add(a, _consts[0]))
		dB = *(*int32)(unsafe.Add(a, uint32(dA+base.I32_trunc_sat_f64_u(ao))))
		v = base.B2i32(dB != dz)
		goto h
	}
	if al == 4 {
		v = base.F64_ne(ao, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0)
	goto h
ae:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ha
	Fn740(m, b+2816, b+1856)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto af
o:
	if br != 7 {
		goto ao
	}
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto f
	}
ao:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hC
	Fn2092(m, b+2960, b+1664, 89560, 1208448)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hE
	goto ab
Y:
	if bI == 0 {
		goto f
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hA
	Y = b + 1680
	am = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if am != 1 {
		goto ap
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(Y)))
	c3 = float64(0)
	w = base.F64_gt(c2, c3) | base.F64_lt(c2, c3)
i:
	if w == 0 {
		goto f
	}
	goto o
ap:
	ap = *(*float64)(unsafe.Add(a, uint32(Y)))
	if am&-129 == 67 {
		dU = 0
		dV = *(*int32)(unsafe.Add(a, _consts[0]))
		dW = *(*int32)(unsafe.Add(a, uint32(dV+base.I32_trunc_sat_f64_u(ap))))
		w = base.B2i32(dW != dU)
		goto i
	}
	if am == 4 {
		w = base.F64_ne(ap, float64(0))
		goto i
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0)
	goto i
Z:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hL
	Fn740(m, b+2816, b+1632)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aa
p:
	if bM != 7 {
		goto v
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(j5) != 0 {
		goto v
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iK
	Fn2092(m, b+2816, b+480, 89848, 1209168)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = an
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l2))) = b1
	switch base.I32_wrap_i64(an) + -1 {
	case 0:
		goto aq
	default:
	case 6:
		goto ar
	}
d:
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jM
	Fn2092(m, b+2816, b+272, 101336, 1209384)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cy
	jN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jO
	Fn2092(m, b+2816, b+256, 88568, 1209456)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cB
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn1294(m, b+2816, b+240, b+224, b+208)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto c
q:
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ib
	Fn2092(m, b+2816, b+1536, 89640, 1208952)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bN
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = id
	Fn1289(m, l4, b+1520, b+1504)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d9 != 0 {
		goto w
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto w
	}
	ea = 4
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	Z = aw * 12
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(eb) <= uint32(x) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = x + ax
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	ed = 72
	*(*uint8)(unsafe.Add(a, uint32(ec+int32(uint32(x)>>4)))) = uint8(ed)
	h = x
at:
	ay = 0
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ef + h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bP
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bP
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ig
	Fn1292(m, b+2768, b+1424, b+1408)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ii
	Fn2059(m, h, 0, b+1392)
	a = m.M
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bR
	bS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bR
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ik
	Fn1292(m, b+2736, b+1376, b+1360)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = im
	Fn2059(m, h, 1, b+1344)
	a = m.M
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[3]))))
	aa = az * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(ek) <= uint32(z) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = z + aA
	el = *(*int32)(unsafe.Add(a, _consts[6]))
	em = 72
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(z)>>4)))) = uint8(em)
	q = z
av:
	eo = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aB + q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aC = q + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(A))) = ei
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ej+q))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(q)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bT
	in = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = in
	Fn2059(m, h, 2, b+1328)
	a = m.M
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ip
	Fn2092(m, b+2976, b+1312, 88568, 1209024)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ir
	Fn2059(m, h, 3, b+1296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(h)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bU
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bW
	is = *(*int64)(unsafe.Add(a, uint32(l4)))
	it = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = is
	Fn1292(m, b+2944, b+1280, b+1264)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[14]))
	et = Fn1963(m, er, 6)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = et + eu
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aD))) = es + 335
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ix
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iC
	Fn264(m, b+2992, b+1248, l1, b+1232, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto c
w:
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iG
	Fn2092(m, b+2816, b+1488, 88568, 1209096)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bZ
	b0 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b0
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iH
	Fn1294(m, b+2816, b+1472, b+1456, b+1440)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
as:
	ee = Fn1985(m, ax, 72)
	a = m.M
	h = ee
	goto at
au:
	en = Fn1985(m, aA, 72)
	a = m.M
	q = en
	goto av
v:
	iY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iZ
	Fn2092(m, b+2816, b+1104, 89640, 1209312)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cf
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i1
	Fn1289(m, b+2864, b+1088, b+1072)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if eV != 0 {
		goto x
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(j7) != 0 {
		goto x
	}
	aS = b + 2816
	eW = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[3]))))
	ae = aT * 12
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	if uint32(eX) <= uint32(G) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4]))) = G + aU
	eY = *(*int32)(unsafe.Add(a, _consts[6]))
	eZ = 7
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(G)>>4)))) = uint8(eZ)
	H = G
ax:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(H)
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = e2 + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(eW)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	aV = H + 16
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto ay
	}
	aX = aW
az:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aX
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ci
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(l2))) = ci
	e3 = 4
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[3]))))
	af = aY * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if uint32(e4) <= uint32(J) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4]))) = J + aZ
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	e6 = 72
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(J)>>4)))) = uint8(e6)
	i = J
aB:
	a0 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = e8 + i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i3
	Fn1292(m, b+2480, b+784, b+768)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i5
	Fn2059(m, i, 0, b+752)
	a = m.M
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cl
	cm = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cl
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i7
	Fn1292(m, b+2448, b+736, b+720)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i9
	Fn2059(m, i, 1, b+704)
	a = m.M
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[3]))))
	ag = a1 * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	fd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	if uint32(fd) <= uint32(L) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))) = L + a2
	fe = *(*int32)(unsafe.Add(a, _consts[6]))
	ff = 72
	*(*uint8)(unsafe.Add(a, uint32(fe+int32(uint32(L)>>4)))) = uint8(ff)
	s = L
aD:
	fh = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	N = a3 + s
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 4
	a4 = s + 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N))) = fb
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(fc+s))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(s)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ja
	Fn2059(m, i, 2, b+688)
	a = m.M
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jc
	Fn2059(m, i, 3, b+672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jh
	Fn1296(m, b+2816, b+656, b+640, b+624)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jj
	Fn1292(m, b+2816, b+608, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jl
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[14]))
	fm = Fn1963(m, fk, 6)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = fm + fn
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl + 335
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jt
	Fn264(m, b+2816, b+576, l1, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto d
aq:
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = 72
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[3]))))
	ac = aL * 12
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(eJ) <= uint32(E) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = E + aM
	eK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(E)>>4)))) = uint8(aK)
	r = E
aF:
	F = eI + r
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	b2 = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	aN = b + 464
	f = *(*float64)(unsafe.Add(a, uint32(aN)))
	b4 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	b5 = b4 + -1
	if 3 < uint64(b5) {
		goto j
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aG
	}
	b6 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b6) {
		goto aH
	}
	b7 = b6
aI:
	U = b7
y:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = eP + r
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	if U == 0 {
		goto aJ
	}
	b9 = U
aK:
	*(*int64)(unsafe.Add(a, uint32(aR+eO)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = l
	ca = 4647345379539419136
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(r)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iV
	Fn232(m, b+2816, b+448, b+432, b+416, b+400)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ce
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn742(m, b+2544, b+384, b+368, b+352, b+336)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iX
	Fn1981(m, b+320)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(j6) != 0 {
		goto d
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iM
	aE = b + 2816
	ez = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[3]))))
	ab = aF * 12
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(eA) <= uint32(B) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = B + aG
	eB = *(*int32)(unsafe.Add(a, _consts[6]))
	eC = 7
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(B)>>4)))) = uint8(eC)
	C = B
aM:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(C)
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	D = eF + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(ez)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eE)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aH = C + 16
	aI = 2147483647
	if uint32(aH) < uint32(aI) {
		goto aN
	}
	aJ = aI
aO:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iO
	eG = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if eG == 0 {
		goto T
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iS
	Fn718(m, b+2976, b+304, 89848, b+288, 1209240, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iU
	goto d
aL:
	eD = Fn1985(m, aG, 7)
	a = m.M
	C = eD
	goto aM
aN:
	aJ = aH
	goto aO
aE:
	eL = Fn1985(m, aM, aK)
	a = m.M
	r = eL
	goto aF
j:
	U = b4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto y
aG:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
aP:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aQ:
	U = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto y
aH:
	b7 = 9221120237041090560
	goto aI
z:
	eM = 0
	aO = Fn1963(m, eM, 4)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = aO + eN
	b8 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.F64_lt(f, float64(0))
	if uint64(b8) < 4294967296 {
		goto aR
	}
	aP = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aP
	aQ = aO
	goto aQ
aR:
	aP = 1
	goto aS
aJ:
	b9 = -2243003720663040
	goto aK
x:
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cp
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jv
	cq = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	Fn1292(m, l2, b+1056, b+1040)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cr
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cr
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jx
	t = b + 1024
	p = b + 1008
	fq = m.G0
	j = fq - 32
	m.G0 = j
	ct = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if ct != 1 {
		goto aT
	}
	jy = *(*int64)(unsafe.Add(a, uint32(p)+8))
	j8 = *(*float64)(unsafe.Add(a, uint32(t)))
	j9 = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(jy == 1) & base.F64_eq(j8, j9)
k:
	m.G0 = j + 32
	if O == 0 {
		goto aU
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jE
	a8 = b + 2816
	fs = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[3]))))
	ah = a9 * 12
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	if uint32(ft) <= uint32(P) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4]))) = P + ba
	fu = *(*int32)(unsafe.Add(a, _consts[6]))
	fv = 7
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(P)>>4)))) = uint8(fv)
	Q = P
aW:
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_convert_i32_u(Q)
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	R = fy + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(fs)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fx)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	bb = Q + 16
	bc = 2147483647
	if uint32(bb) < uint32(bc) {
		goto aX
	}
	bd = bc
aY:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bd
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cv
	cw = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	Fn1294(m, b+2816, b+992, b+976, b+960)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jI
	goto d
aw:
	e0 = Fn1985(m, aU, 7)
	a = m.M
	H = e0
	goto ax
ay:
	aX = aV
	goto az
aA:
	e7 = Fn1985(m, aZ, 72)
	a = m.M
	i = e7
	goto aB
aC:
	fg = Fn1985(m, a2, 72)
	a = m.M
	s = fg
	goto aD
aU:
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fA == 1 {
		goto L
	}
	goto d
aT:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a7 = base.I32_wrap_i64(ct)
	if a7&-129 != 67 {
		goto aZ
	}
	if a6&-129 == 67 {
		jz = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = jz
		jA = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jA
		jB = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jB
		jC = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jC
		fr = Fn2075(m, j+16, j)
		a = m.M
		O = fr
		goto k
	}
aZ:
	if a7 != a6 {
		O = 0
		goto k
	}
	ka = *(*float64)(unsafe.Add(a, uint32(t)))
	kb = *(*float64)(unsafe.Add(a, uint32(p)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(ka) == base.I32_trunc_sat_f64_u(kb))
	goto k
aV:
	fw = Fn1985(m, ba, 7)
	a = m.M
	Q = fw
	goto aW
aX:
	bd = bb
	goto aY
M:
	fL = Fn1985(m, bg, be)
	a = m.M
	u = fL
	goto N
e:
	W = cF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
a0:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a1:
	W = base.I64_extend_i32_u(bk) | -2212217395085312
	goto n
P:
	cI = 9221120237041090560
	goto Q
A:
	fM = 0
	bi = Fn1963(m, fM, 4)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bi + fN
	cJ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(g, float64(0))
	if uint64(cJ) < 4294967296 {
		goto a2
	}
	bj = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bj
	bk = bi
	goto a1
a2:
	bj = 1
	goto a3
R:
	cK = -2243003720663040
	goto S
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, aD, aE, aF, k, aG, aH, aI, r, aJ, aK, aL, n, l int32
	var c, aM, aN, aO, aP, aQ, aR, F, o, aS, aT, aU, aV, s, G, g int32
	var aW, aX, aY, H, aZ, a0, a1, a2, a3, a4, a5, a6, a7, I, p, q int32
	var a8, a9, ba, bb, bc, J, h, bd, be, bf, K, bg, bh, bi, bj, bk int32
	var bl, bm, bn, L, N, bo, bp, bq, O, br, bs, bt, bu int32
	var d, bv, bw, P, bx, by, Q, bz, bA, t, bB, bC, u, R, bD, bE int64
	var bF, bG, bH, S, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, T, bR, bS int64
	var bT, bU, bV, U, bW, bX, bY, bZ, b0, i, b1, v, V, b2, b3, w int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, W, co, cp, cq, X, cr, cs, ct, cu, cv, cw, cx int64
	var Y, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, j int64
	var cM, x, Z, cN, cO, y, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, z, aa, dg, ab, ac, dh, di, ad, ae, af, ag, ah, ai, aj, dj int64
	var ak, dk, al, am, dl, dm, an, ao, ap, aq, ar, dn, do, dp, as int64
	var at, A, au, B, av, aw, ax, C, dq, dr, ay, ds, e, dt, du, az float64
	var dv, D, dw, dx, f, dy, dz, aA, dA, E, dB, dC, dD float64
	_, _ = aS, a8
	aB = m.G0
	b = aB - 5312
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aC-(b+1200)) < 131073 {
		goto h
	}
	Fn465(m, b+1200)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	Fn2092(m, b+3264, b+896, 88352, 1120032)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = P
	at = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = at
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	Fn2092(m, b+3264, b+880, 88368, 1120104)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	A = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = A
	k = base.I32_wrap_i64(Q)
	if k != 72 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(A))))
	B = base.F64_convert_i32_u(aH)
t:
	av = float64(0)
	if base.F64_gt(B, av)|base.F64_lt(B, av) == 1 {
		goto i
	}
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto u
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
v:
	m.G0 = b + 5312
	return
a:
	return
i:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	dq = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	Fn2092(m, b+1104, b+832, 88384, 1120176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	Fn143(m, b+3264, l1, b+816, b+800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	dr = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dr
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	Fn143(m, b+3264, l1, b+784, b+768)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	Fn2092(m, b+1136, b+752, 76896, 1120248)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	Fn143(m, b+3264, l1, b+736, b+720)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	ay = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ay
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1472)))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+1464))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	Fn143(m, b+3264, l1, b+704, b+688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	F = base.I32_trunc_sat_f64_u(A)
	o = l + F
	aS = base.B2i32(k != 72)
	e = float64(0)
w:
	if k != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aT)
	s = b + 1136
j:
	dt = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(e, base.F64_add(dt, float64(-1))) == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	if k != 72 {
		goto z
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(e)
A:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aW) <= uint32(g) {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aX) <= uint32(g) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+aY+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	w = 1
	D = base.F64_reinterpret_i64(i)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = D
e:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn143(m, b+3264, l1, b+528, b+512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(c)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dw
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	Fn143(m, b+3264, l1, b+496, b+480)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto w
C:
	if t == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	r = b + 848
	u = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if u != 1 {
		goto D
	}
	aw = *(*float64)(unsafe.Add(a, uint32(r)))
	ax = float64(0)
	n = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
f:
	if n == 0 {
		goto b
	}
	goto i
s:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	Fn1299(m, b+3264, b+864)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = au
	if 1 < uint64(t+-1) {
		goto C
	}
	B = au
	goto t
D:
	C = *(*float64)(unsafe.Add(a, uint32(r)))
	if u&-129 == 67 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[0]))
		aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(C))))
		n = base.B2i32(aL != aJ)
		goto f
	}
	if u == 4 {
		n = base.F64_ne(C, float64(0))
		goto f
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto f
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = e
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ct
	Fn1292(m, b+1120, b+464, b+448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	Fn143(m, b+3264, l1, b+432, b+416)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1504)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	dx = *(*float64)(unsafe.Add(a, uint32(c)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Fn143(m, b+3264, l1, b+400, b+384)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	I = base.I32_trunc_sat_f64_u(at)
	p = l + I
	q = base.I32_wrap_i64(P)
	a8 = base.B2i32(q != 72)
	f = float64(0)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = f
	if q != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(a9)
G:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cF != 1 {
		goto H
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_lt(f, dy) != 0 {
		goto n
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ay
	db = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	dB = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dB
	if 33030144 <= uint32(b+3264) {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bl-(b+3264)) < 131073 {
		goto o
	}
	Fn465(m, b+3264)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
o:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	Fn143(m, b+3248, l1, b+320, b+304)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = z
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1552)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+1520)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+1544)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+1512)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dg
	N = base.I32_wrap_i64(aa)
	if N == 72 {
		goto J
	}
	if N == 0 {
		goto K
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	Fn718(m, b+3264, b+240, 304, b+224, 1120320, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
L:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dk
	O = base.I32_wrap_i64(ak)
	if O == 72 {
		goto M
	}
	if O == 0 {
		goto N
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn718(m, b+3264, b+160, 304, b+144, 1120392, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
x:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	Fn1299(m, b+3264, b+672)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bW
	if U == 1 {
		s = b + 1136
		goto j
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	Fn773(m, b+3264, b+656)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = b + 3264
	goto j
z:
	if k&-129 != 67 {
		goto O
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cb
	Fn688(m, b+3264, b+608, b+592)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	goto e
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto P
	}
	G = 0
Q:
	g = G
	goto A
P:
	G = -1
	goto Q
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	Fn1292(m, b+1088, b+576, b+560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(F)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	Fn1086(m, b+3264, b+544, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	w = b3
	D = dv
	goto m
B:
	if i&4398046511104 == 0 {
		goto R
	}
	H = b + 3264
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	du = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	v = b1
	az = du
S:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		D = az
		goto m
	}
	goto c
R:
	v = int64(uint64(i)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto S
O:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ch
	Fn1292(m, b+3264, b+640, b+624)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cj
	goto e
F:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	Fn1299(m, b+3264, b+368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cE
	goto G
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = f
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cL
	if q != 72 {
		goto T
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(f)
U:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bd) <= uint32(h) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(be) <= uint32(h) {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l+bf+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto V
	}
	y = 1
	E = base.F64_reinterpret_i64(j)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = E
g:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn143(m, b+3264, l1, b+16, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto E
H:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	bb = Fn2087(m, b+352, b+336)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != -1 {
		goto I
	}
	goto n
T:
	if q&-129 != 67 {
		goto W
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	Fn688(m, b+3264, b+96, b+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	goto g
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto X
	}
	J = 0
Y:
	h = J
	goto U
X:
	J = -1
	goto Y
q:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	Fn1292(m, b+3264, b+64, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(I)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	Fn1086(m, b+3264, b+32, h)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	y = cO
	E = dA
	goto r
V:
	if j&4398046511104 == 0 {
		goto Z
	}
	K = b + 3264
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	x = cM
	aA = dz
aa:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		E = aA
		goto r
	}
	goto d
Z:
	x = int64(uint64(j)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aa
W:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	Fn1292(m, b+3264, b+128, b+112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	goto g
K:
	Fn1983(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dC))
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	Fn700(m, b+3264, b+288, b+272, b+256)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto L
N:
	Fn1983(m, 42, 72808)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dD))
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	dn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dn
	Fn700(m, b+3264, b+208, b+192, b+176)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
u:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto v
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aF, D, bs, bt, e0, e1, E, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, bu, fd, fe, T, ff, fg, fh, bv, bw, fi, fj, fk, aG int64
	var fl, fm, fn, fo, bx, by, fp, fq, fr, fs, bz, bA, bB, bC, ft, fu int64
	var bD, bE, bF, bG, fv, fw, bH, bI, bJ, bK, fx, fy, fz, fA, fB, fC int64
	var bL, bM, fD, fE, bN, fF, fG, aH, fH, bO, bP, bQ, fI, fJ, bR, bS int64
	var fK, fL, bT, fM, fN, bU, bV, bW, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var bX, bY, bZ, fW, fX, fY, b0, b1, b2, b3, fZ, f0, b4, b5, b6, f1 int64
	var f2, f3, b7, b8, b9, ca, f4, f5, f6, f7, l, f8, cb, f9, ga, gb int64
	var gc, cc, cd, gd, ge, ce, gf, gg, gh, cf, cg, p, ch, gi, gj, ci int64
	var gk, gl, gm, cj, ck, gn, gp, gq, gr, cl, cm, cn, co, gs, gt, cp int64
	var cq, cr, cs, gu, gv, ct, cu, cv, cw, gw, gx, gy, gz, cx, gA, gB int64
	var aI, gC, gD, gE, gF, gG, aJ, gH, gI, gJ, F, cy, gK, gL, U, cz int64
	var cA, gM, gN, gO, cB, cC, cD, gP, gQ, gR, cE, cF, cG, gS, gT, gU int64
	var cH, cI, cJ, gV, gW, gX, gY, gZ int64
	var g0, b, t, g1, cK, g2, e, g3, g4, g5, g6, V, u, g7, W, X int32
	var cL, cM, cN, G, aK, cO, cP, aL, aM, cQ, cR, cS, cT, cU, cV, aN int32
	var Y, g8, g9, ha, Z, aO, cW, cX, cY, cZ, aa, c0, c1, hb, c2, ab int32
	var hc, ac, ad, c3, H, c4, c5, I, aP, hd, aQ, aR, he, c6, c7, hf int32
	var hg, hh, hi, hj, hk, hl, ae, hm, hn, ho, hp, hq, hr, aS, c8, aT int32
	var hs, ht, hu, hv, hw, f, hx, hy, c9, da, aU, db, v, af, aV, dc int32
	var dd, de, df, aW, dg, J, aX, dh, di, dj, dk, ag, aY, K, dl, dm int32
	var dn, aZ, a0, do, dp, dq, dr, ds, dt, du, dv, a1, ah, hz, hA, hB int32
	var ai, a2, dw, dx, dy, hC, hD, hE, hF, hG, a3, aj, dz, dA, hH, dB int32
	var ak, a4, hI, dC, a5, dD, dE, L, dF, dG, q, dH, g, w, al, hJ int32
	var a6, N, dI, dJ, dK, dL, am, dM, hK, hL, dN, dO, O, a7, hM, dP int32
	var hN, dQ, dR, hO, dS, an, hP, a8, a9, ao, dT, dU, hQ, ap, ba, aq int32
	var hR, dV, P, dW, dX, hS, dY, dZ, hT, d0, bb, hU, hV, d1, bc, d2 int32
	var d3, Q, d4, hW, hX, bd, be, bf, hY, d5, hZ, x, h0, d6, d7, d8 int32
	var h1, h2, h3, ar, bg, h4, h5, d9, ea, eb, ec, ed, ee, as, h6, bh int32
	var bi, h7, ef, eg, h8, at, eh, h9, ei, ej, ia, ek, d, el, em, bj int32
	var au, y, ib, ic, id, en, eo, ep, bk, av, ie, ig, ih, aw, bl, eq int32
	var er, es, et, z, ii, ij, ik, eu, il, im, in, io, ip, iq, h, ir int32
	var ev, bm, ew, is, ex, i, ax, ey, ez, eA, bn, ay, it, iu, iv, az int32
	var bo, eB, eC, eD, eE, iw, ix, eF, eG, iy, eH, iz, iA, eI, eJ, iB int32
	var eK, eL, iC, eM, eN, eO, iD, iE, iF, eP, iG int32
	var iH, aA, iI, aB, k, iJ, r, aC, A, j, eQ, aD, iK, aE, n, bp float64
	var B, eR, eS, eT, eU, eV, iL, R, iM, eW, eX, o, iN, S, C, s float64
	var bq, iO, eY, iP, eZ, iQ, iR, br float64
	_, _ = hq, iq
	c = 0
	g0 = m.G0
	b = g0 - 1968
	m.G0 = b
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
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == c {
		goto p
	}
	iH = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(iH)
	if aF != 7 {
		goto O
	}
	if t == 0 {
		goto p
	}
O:
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(D) != 7 {
		aB = aA
		E = D
		goto q
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		aB = aA
		E = D
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = D
	bs = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bt
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e0
	Fn651(m, b+1920, b+1360, b+1344)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	aB = iI
	E = e1
q:
	cK = base.I32_wrap_i64(E)
	if cK != 5 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = aB
r:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	e = base.I32_wrap_i64(aF)
	if e != 33 {
		goto Q
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fb
	Fn809(m, l0, b+16, b)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
c:
	m.G0 = b + 1968
	return
s:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto t
	}
	bj = base.I32_trunc_sat_f64_s(s)
R:
	if bj != 0 {
		goto S
	}
	if f == -1 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	y = au + base.I32_trunc_sat_f64_u(R)
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ib) <= uint32(f) {
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(ic) <= uint32(f) {
		goto u
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gh = *(*int64)(unsafe.Add(a, uint32(au+id+f<<3)))
	if gh != 0 {
		goto U
	}
u:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto c
l:
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	dH = base.I32_trunc_sat_f64_u(eX)
	if dH == 0 {
		d = c9
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	w = g + dH
	al = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	if al != 0 {
		goto V
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f8
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eX
	hJ = *(*int32)(unsafe.Add(a, uint32(w)))
	a6 = hJ * 20
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dI = a6 + N
	if base.I32_wrap_i64(l) != 5 {
		goto W
	}
	if a6 < 1 {
		goto f
	}
	dJ = base.I32_trunc_sat_f64_u(o)
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto X
	}
	dL = dK
Y:
	am = N
Z:
	dM = g + am
	hK = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	if hK != dL {
		goto aa
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dM+18))))
	if hL&255 == 5 {
		x = am
		goto d
	}
aa:
	dN = am + 20
	if dN < dI {
		am = dN
		goto Z
	}
f:
	d = 0
b:
	s = base.F64_convert_i32_s(d)
	goto s
g:
	dF = (int32(uint32(L)>>15) ^ L) * -2048144777
	dG = (int32(uint32(dF)>>13) ^ dF) * -1028477379
	q = int32(uint32(dG)>>16) ^ dG
	goto l
ab:
	a3 = v + aV
	if aV < 4 {
		ak = v
		a4 = 374761393
		goto ac
	}
	aj = v
	dz = 374761393
ad:
	dA = aj + 4
	hH = *(*int32)(unsafe.Add(a, uint32(af+4+aj)))
	dB = base.I32_rotl(hH*-1028477379+dz, int32(17)) * 668265263
	if aj+8 <= a3 {
		aj = dA
		dz = dB
		goto ad
	}
	ak = dA
	a4 = dB
ac:
	if a3 == ak {
		a5 = a4
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(af+ak)+4))
	dC = -1
	a5 = base.I32_rotl(hI&int32(int64(dC<<(uint((a3-ak)<<3)%32))^int64(dC))*-1028477379+a4, int32(17)) * 668265263
ae:
	dD = (int32(uint32(a5)>>15) ^ a5) * -2048144777
	dE = (int32(uint32(dD)>>13) ^ dD) * -1028477379
	q = int32(uint32(dE)>>16) ^ dE
	goto l
p:
	Fn1983(m, 42, 6192)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aB
	if cK&-129 == 67 {
		e2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
		*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
		*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e3
		goto r
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e5
	Fn566(m, b+1936, b+1328)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto r
Q:
	if 11 < uint32(e+-80) {
		goto af
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if fc&4294967167 == 67 {
		goto ag
	}
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bu
ah:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = T
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ff
	if base.I32_wrap_i64(T) != 1 {
		goto ai
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = T
	if T == 1 {
		r = k
		goto aj
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	Fn773(m, b+1952, b+272)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	r = iJ
aj:
	if base.F64_gt(r, float64(0)) == 0 {
		goto v
	}
	if base.F64_le(r, float64(2.147483647e+09)) == 0 {
		goto v
	}
	if base.F64_eq(r, base.F64_trunc(r)) != 0 {
		goto ak
	}
v:
	if base.F64_ne(base.F64_sub(r, base.F64_trunc(r)), float64(0)) != 0 {
		goto w
	}
ak:
	aC = float64(0)
	g6 = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	u = V + t
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	X = *(*int32)(unsafe.Add(a, uint32(V+(g7-W)+-4)))
	if X < g6 {
		j = aC
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if -1 < cL {
		aM = cL
		goto x
	}
	if 83 <= uint32(e) {
		goto al
	}
	G = 1
m:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < aK {
		goto am
	}
	if X < W {
		j = aC
		goto h
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(X-W), base.F64_convert_i32_u(G)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto y
	}
	aL = base.I32_trunc_sat_f64_s(A)
an:
	if aL < 0 {
		j = aC
		goto h
	}
	aM = aL
x:
	j = base.F64_convert_i32_u(aM)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cS = base.I32_trunc_sat_f64_s(j)
ao:
	if base.F64_ge(k, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(k, base.F64_convert_i32_s(cS)) != 0 {
		goto ap
	}
w:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto c
A:
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	du = 7
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(dt<<1)+uint32(_consts[3]))))
	a1 = dt * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	hz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(hz) <= uint32(ah) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = ah + dv
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(ah)>>4)))) = uint8(du)
	ai = ah
ar:
	a2 = aS + ai
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a2))) = 281474976841728
	dw = ai + 16
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto as
	}
	dy = dx
at:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ai)
	bX = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bX
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bX
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fY
	Fn665(m, b+1952, b+1120, b+1104, b+1088, 344506837)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	b0 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b1
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b2
	b3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b3
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f0
	Fn665(m, b+1952, b+1072, b+1056, b+1040, 1217607948)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if bW != 1 {
		goto au
	}
	eW = float64(0)
av:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eW
	b4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b4
	b5 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b4
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f3
	Fn665(m, b+1952, b+1024, b+1008, b+992, -2091850227)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	b7 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b8
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b9
	ca = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ca
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f5
	Fn665(m, b+1952, b+976, b+960, b+944, 378559351)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	goto c
e:
	fO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fP
	Fn653(m, b+1952, b+928)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fR
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hy != 7 {
		s = float64(0)
		goto s
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fV
	c9 = 0
	da = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if da == 5 {
		q = c9
		goto l
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aU = base.I32_trunc_sat_f64_u(iM)
	db = 2147483647
	if uint32(aU) < uint32(db) {
		goto aw
	}
	v = db
ax:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(af+aU)))
	if da != 67 {
		goto ab
	}
	dc = 1
	dd = aV << (uint(dc) % 32)
	if dc <= dd {
		goto ay
	}
	L = 374761393
	goto g
B:
	if e == 36 {
		goto C
	}
	if e == 195 {
		goto C
	}
	if e != 67 {
		goto az
	}
C:
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*int32)(unsafe.Add(a, uint32(aS+t)))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aH
	aT = Fn793(m, b+1232)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if aT == -1 {
		goto aA
	}
	if aT < c8 {
		goto aB
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bO
i:
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1816)))
	if bW != 0 {
		goto A
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(iL) != 0 {
		goto A
	}
az:
	R = eT
	f = -1
	goto e
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 72
	eS = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = eS
	eT = eS
	goto B
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 72
	B = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = B
	if e != 72 {
		eT = B
		goto B
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fC
	ae = Fn793(m, b+1312)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if base.I32_wrap_i64(bL) != 195 {
		R = B
		f = ae
		goto e
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eR
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+base.I32_trunc_sat_f64_u(eR))))
	if ho != 6 {
		R = B
		f = ae
		goto e
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bM
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fE
	bN = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	hp = Fn2075(m, b+1296, b+1280)
	a = m.M
	if hp == 0 {
		R = B
		f = ae
		goto e
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fG
	hq = Fn605(m, b+1264)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	R = B
	f = ae
	goto e
ag:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fe
	Fn606(m, b+1952, b+1248)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto ah
ap:
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	cU = 7
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<1)+uint32(_consts[3]))))
	aN = cT * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[5])))
	if uint32(g8) <= uint32(Y) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))) = Y + cV
	g9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(Y)>>4)))) = uint8(cU)
	Z = Y
aD:
	aO = V + Z
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 281474976841728
	cW = Z + 16
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aE
	}
	cY = cX
aF:
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(Z)
	if e != 81 {
		goto aG
	}
	if base.F64_gt(k, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto D
	}
	aa = base.I32_trunc_sat_f64_u(k)
aH:
	eQ = float64(0)
	bw = 0
	if base.F64_ne(k, base.F64_convert_i32_u(aa)) != 0 {
		bp = eQ
		aG = bw
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c0 != -1 {
		c7 = c0
		goto aI
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fj
	c1 = b + 224
	aD = float64(0)
	hb = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	iK = *(*float64)(unsafe.Add(a, uint32(c1)))
	ab = c2 + base.I32_trunc_sat_f64_u(iK)
	hc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c2+(hc-ac)+-4)))
	if ad < hb {
		n = aD
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if -1 < c3 {
		aR = c3
		goto F
	}
	fk = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	H = base.I32_wrap_i64(fk)
	if 83 <= H {
		goto aJ
	}
	I = 1
n:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if -1 < aP {
		goto aK
	}
	if ad < ac {
		n = aD
		goto j
	}
	aE = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(I)))
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aQ = base.I32_trunc_sat_f64_s(aE)
aL:
	if aQ < 0 {
		n = aD
		goto j
	}
	aR = aQ
F:
	n = base.F64_convert_i32_u(aR)
j:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto H
	}
	c6 = base.I32_trunc_sat_f64_s(n)
aM:
	c7 = c6
aI:
	if uint32(c7) <= uint32(aa) {
		bp = eQ
		aG = bw
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(V+hf+aa)+4)))
	bp = base.F64_convert_i32_u(hg)
	aG = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bp
aN:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bx
	by = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = by
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fs
	Fn665(m, b+1952, b+208, b+192, b+176, 344506837)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	bz = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bA
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bB
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fu
	Fn665(m, b+1952, b+160, b+144, b+128, 1217607948)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bD = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bE
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fw
	Fn665(m, b+1952, b+112, b+96, b+80, -2091850227)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bH = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bI
	bJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bJ
	bK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fy
	Fn665(m, b+1952, b+64, b+48, b+32, 378559351)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	goto c
al:
	if !(85 <= uint32(e)) {
		G = 2
		goto m
	}
	if !(87 <= uint32(e)) {
		G = 4
		goto m
	}
	if e == 90 {
		goto aO
	}
	cM = 8
aP:
	if e == 89 {
		goto aQ
	}
	cN = cM
aR:
	G = cN
	goto m
aO:
	cM = 4
	goto aP
aQ:
	cN = 2
	goto aR
y:
	if base.F64_lt(A, float64(0)) != 0 {
		goto aS
	}
	cO = 2147483647
aT:
	if base.F64_ne(A, A) != 0 {
		goto aU
	}
	cP = cO
aV:
	aL = cP
	goto an
am:
	if aK*G+W <= X {
		aM = aK
		goto x
	}
	j = aC
	goto h
aS:
	cO = -2147483648
	goto aT
aU:
	cP = 0
	goto aV
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aW
	}
	cQ = 2147483647
aX:
	if base.F64_ne(j, j) != 0 {
		goto aY
	}
	cR = cQ
aZ:
	cS = cR
	goto ao
aW:
	cQ = -2147483648
	goto aX
aY:
	cR = 0
	goto aZ
aC:
	ha = Fn1985(m, cV, cU)
	a = m.M
	Z = ha
	goto aD
aE:
	cY = cW
	goto aF
aG:
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fo
	Fn647(m, b+1840, b+256, b+240)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto aN
D:
	if base.F64_gt(k, float64(0)) != 0 {
		goto a0
	}
	cZ = 0
a1:
	aa = cZ
	goto aH
a0:
	cZ = -1
	goto a1
aJ:
	if !(85 <= uint32(H)) {
		I = 2
		goto n
	}
	if !(87 <= uint32(H)) {
		I = 4
		goto n
	}
	if H == 90 {
		goto a2
	}
	c4 = 8
a3:
	if H == 89 {
		goto a4
	}
	c5 = c4
a5:
	I = c5
	goto n
a2:
	c4 = 4
	goto a3
a4:
	c5 = 2
	goto a5
G:
	hd = Fn1972(m, aE)
	a = m.M
	aQ = hd
	goto aL
aK:
	if aP*I+ac <= ad {
		aR = aP
		goto F
	}
	n = aD
	goto j
H:
	he = Fn1972(m, n)
	a = m.M
	c6 = he
	goto aM
aA:
	if base.I32_wrap_i64(aH) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eU
	hv = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(eU))))
	if hv != 6 {
		goto o
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bT
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fN
	bU = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bT
	hw = Fn2075(m, b+1152, b+1136)
	a = m.M
	if hw == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(c8)
	goto i
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(t)
	eV = base.F64_convert_i32_s(aT)
	if e != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eV
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bQ
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bQ
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fJ
	Fn688(m, b+1808, b+1184, b+1168)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto i
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eV
	bR = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bR
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bS
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bS
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fL
	Fn688(m, b+1808, b+1216, b+1200)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto i
o:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bV
	goto i
aw:
	v = aU
	goto ax
ay:
	de = dd + v
	df = 0
	aW = df
	dg = df
	J = v + 2
	aX = 374761393
a7:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(af+J+2))))
	di = int32(int64(dh&255<<(uint(aW)%32)) | int64(dg))
	dj = aW + 8
	if dj != 32 {
		ag = dj
		aY = di
		K = aX
		goto a8
	}
	dk = 0
	ag = dk
	aY = dk
	K = base.I32_rotl(di*-1028477379+aX, int32(17)) * 668265263
a8:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		aZ = ag
		a0 = aY
		goto a9
	}
	dm = int32(int64(dl<<(uint(ag)%32)) | int64(aY))
	dn = ag + 8
	if dn == 32 {
		goto ba
	}
	aZ = dn
	a0 = dm
a9:
	if de <= J {
		goto bb
	}
	dq = aZ
	dr = a0
	ds = K
bc:
	aW = dq
	dg = dr
	J = J + 2
	aX = ds
	goto a7
bb:
	if aZ == 0 {
		L = K
		goto g
	}
	L = base.I32_rotl(a0*-1028477379+K, int32(17)) * 668265263
	goto g
ba:
	do = base.I32_rotl(dm*-1028477379+K, int32(17)) * 668265263
	dp = 0
	if J < de {
		dq = dp
		dr = dp
		ds = do
		goto bc
	}
	L = do
	goto g
aq:
	hB = Fn1985(m, dv, du)
	a = m.M
	ai = hB
	goto ar
as:
	dy = dw
	goto at
au:
	eW = float64(1)
	goto av
V:
	if base.I32_wrap_i64(l) != 5 {
		goto bd
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d8 != 0 {
		goto be
	}
	d = 0
	goto b
d:
	if x != 0 {
		goto bf
	}
	d = 0
	goto b
W:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dO&8 != 0 {
		goto bg
	}
	if a6 < 1 {
		goto f
	}
	O = N
bh:
	a7 = g + O
	hM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hM != q {
		goto bi
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if dP == base.I32_trunc_sat_f64_u(o) {
		x = O
		goto d
	}
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(a7+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(dP)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cb
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ga
	hN = Fn2075(m, b+832, b+816)
	a = m.M
	if hN != 0 {
		x = O
		goto d
	}
bi:
	dQ = O + 20
	if dQ < dI {
		O = dQ
		goto bh
	}
	goto f
X:
	dL = dJ
	goto Y
bg:
	if dO&32 == 0 {
		goto bj
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gc
	dR = b + 1952
	hO = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	iN = *(*float64)(unsafe.Add(a, uint32(b+880)))
	an = dS + base.I32_trunc_sat_f64_u(iN)
	hP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	a8 = dS + hP
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+19)))
	ao = a9 & 31
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	dU = int32(1) << (uint(a9) % 32)
	if dU < 16 {
		ap = hO
		goto I
	}
	if 15 < uint32(ao) {
		goto bk
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
bl:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ap = base.I32_trunc_sat_f64_s(S)
I:
	ba = int32(int64(a8) + int64(int32(20)<<(uint(a9)%32)))
	if ap == 0 {
		goto bm
	}
	base.MemoryFill(m, ba, int32(0), ap)
bm:
	if dT < 1 {
		goto bn
	}
	aq = 0
bo:
	hR = *(*int32)(unsafe.Add(a, uint32(a8+aq*20)))
	dV = hR
bp:
	P = dV & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if dU < 32769 {
		goto bq
	}
	dW = 2
	dX = ba + int32(uint32(P)>>(uint(dW)%32))*20 + P<<(uint(dW)%32)&12
	hS = *(*int32)(unsafe.Add(a, uint32(dX)))
	if hS != 0 {
		goto K
	}
	dY = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	bb = dY
br:
	if bb != dT {
		aq = bb
		goto bo
	}
bn:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(dR))) = cc
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = cc
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	hV = hU & 223
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(hV)
bj:
	d1 = g + N
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+19)))
	d2 = int32(int64(d1) + int64(int32(20)<<(uint(bc)%32)))
	d3 = q
bs:
	Q = d3 & int32(int64(int32(2)<<(uint(bc)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bc)%32) < 32769 {
		goto bt
	}
	d4 = 2
	hW = *(*int32)(unsafe.Add(a, uint32(d2+int32(uint32(Q)>>(uint(d4)%32))*20+Q<<(uint(d4)%32)&12)))
	bd = hW
bu:
	if bd == 0 {
		goto f
	}
	be = N + -20 + bd*20
	bf = g + be
	hY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hY != q {
		goto bv
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if d5 == base.I32_trunc_sat_f64_u(o) {
		x = be
		goto d
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cd
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ge
	hZ = Fn2075(m, b+864, b+848)
	a = m.M
	if hZ != 0 {
		x = be
		goto d
	}
bv:
	d3 = Q + 1
	goto bs
J:
	hQ = Fn1972(m, S)
	a = m.M
	ap = hQ
	goto I
bk:
	S = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto bl
bw:
	d0 = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(dZ))) = uint16(d0)
	bb = d0
	goto br
K:
	dV = P + 1
	goto bp
bq:
	dZ = ba + P>>3*20 + P<<1&14
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if hT == 0 {
		goto bw
	}
	goto K
bt:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(d2+Q>>3*20+Q<<1&14))))
	bd = hX
	goto bu
bf:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-h0), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(C, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(C)
		goto b
	}
bx:
	if base.F64_lt(C, float64(0)) != 0 {
		goto by
	}
	d6 = 2147483647
bz:
	if base.F64_ne(C, C) != 0 {
		goto bA
	}
	d7 = d6
bB:
	d = d7
	goto b
by:
	d6 = -2147483648
	goto bz
bA:
	d7 = 0
	goto bB
bC:
	d = bg + 1
	goto b
bd:
	if al != 1 {
		goto bD
	}
	d = 0
	goto b
be:
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[35]))
	h3 = *(*int32)(unsafe.Add(a, uint32(g+h2+al*24)+8))
	ar = h3 + g + 17
	bg = h1
bE:
	h4 = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if h4 != base.I32_trunc_sat_f64_u(o) {
		goto bF
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if h5&255 == 5 {
		goto bC
	}
bF:
	d9 = bg + 1
	if d8 != d9 {
		ar = ar + 12
		bg = d9
		goto bE
	}
	d = 0
	goto b
bD:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[35]))
	ec = al * 24
	ed = eb + ec
	ee = g + ed
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+6)))
	if 11 < uint32(as) {
		goto bG
	}
	if as == 0 {
		d = ea
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	bh = g + h6 + 8
	bi = 0
bH:
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if h7 == q {
		goto bI
	}
	ef = bi + 1
	if as != ef {
		bh = bh + 12
		bi = ef
		goto bH
	}
	d = 0
	goto b
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(g+eh+ec)+8))
	ei = g + h9 + at*12
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej != base.I32_trunc_sat_f64_u(o) {
		goto bJ
	}
	d = at
	goto b
bI:
	at = bi + 1
	eh = eb
	goto L
bG:
	eg = Fn1179(m, ed, as, q)
	a = m.M
	if eg == 0 {
		d = ea
		goto b
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[35]))
	at = eg
	eh = h8
	goto L
bJ:
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ei+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_s(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ce
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gg
	ia = Fn2075(m, b+912, b+896)
	a = m.M
	if ia != 0 {
		goto bK
	}
	ek = 0
bL:
	d = ek
	goto b
bK:
	ek = at
	goto bL
t:
	if base.F64_lt(s, float64(0)) != 0 {
		goto bM
	}
	el = 2147483647
bN:
	if base.F64_ne(s, s) != 0 {
		goto bO
	}
	em = el
bP:
	bj = em
	goto R
bM:
	el = -2147483648
	goto bN
bO:
	em = 0
	goto bP
S:
	iq = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ir = *(*int32)(unsafe.Add(a, _consts[35]))
	iO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ev = h + base.I32_trunc_sat_f64_u(iO)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+6)))
	if bm != 0 {
		goto bQ
	}
	ew = ev + 12
bR:
	is = *(*int32)(unsafe.Add(a, uint32(ew)))
	if bm != 0 {
		goto bS
	}
	ex = 20
bT:
	i = bj + -1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+is+ex*i+16))))
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ez = 7
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[3]))))
	bn = ey * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	it = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if uint32(it) <= uint32(ay) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4]))) = ay + eA
	iu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(iu+int32(uint32(ay)>>4)))) = uint8(ez)
	az = ay
bV:
	bo = h + az
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bo))) = 281474976841728
	eB = az + 16
	eC = 2147483647
	if uint32(eB) < uint32(eC) {
		goto bW
	}
	eD = eC
bX:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = eD
	gA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(az)
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gB
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if ax&1 == 0 {
		goto bY
	}
	eE = h + base.I32_trunc_sat_f64_u(eY)
	iw = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(eE)+6)))
	if ix != 0 {
		goto bZ
	}
	eF = i*20 + 8
b0:
	eG = *(*int32)(unsafe.Add(a, uint32(h+eF+iw)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_s(eG)
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 195
	if eG != 0 {
		goto b1
	}
	aI = 0
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aI
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gE
	Fn665(m, b+1952, b+800, b+784, b+768, -1892672149)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gG
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	eH = h + base.I32_trunc_sat_f64_u(iP)
	iz = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+6)))
	if iA != 0 {
		goto b3
	}
	eI = i*20 + 8
b4:
	eJ = *(*int32)(unsafe.Add(a, uint32(h+eI+iz)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_s(eJ)
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 195
	if eJ != 0 {
		goto b5
	}
	aJ = 0
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aJ
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gJ
	Fn665(m, b+1952, b+752, b+736, b+720, 1512546099)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(int32(uint32(ax)>>2) & 1)
	cE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cE
	cF = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cG
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gU
	Fn665(m, b+1952, b+592, b+576, b+560, -2091850227)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	eP = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(int32(uint32(ax)>>(uint(eP)%32)) & eP)
	cH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cH
	cI = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gX
	Fn665(m, b+1952, b+544, b+528, b+512, 378559351)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gZ
	goto c
T:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	goto c
U:
	en = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	eo = 7
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[3]))))
	bk = en * 12
	av = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	ie = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	if uint32(ie) <= uint32(av) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4]))) = av + ep
	ig = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ig+int32(uint32(av)>>4)))) = uint8(eo)
	aw = av
b9:
	bl = au + aw
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl))) = 281474976841728
	eq = aw + 16
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto ca
	}
	es = er
cb:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aw)
	bq = base.F64_convert_i32_s(f)
	if -1 < f {
		z = f
		goto cc
	}
	if base.F64_gt(bq, float64(0)) != 0 {
		goto cd
	}
	et = 0
ce:
	z = et
cc:
	if 2147483646 < uint32(z) {
		goto M
	}
	if base.F64_ne(bq, base.F64_convert_i32_u(z)) != 0 {
		goto M
	}
	ii = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ii) <= uint32(z) {
		goto cf
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(z) < uint32(ij) {
		goto cg
	}
cf:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cg
k:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gj
ch:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cj
	ck = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ck
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gr
	Fn665(m, b+1952, b+464, b+448, b+432, 344506837)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	cl = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cm
	cn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cn
	co = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gt
	Fn665(m, b+1952, b+416, b+400, b+384, 1217607948)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	cp = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gv
	Fn665(m, b+1952, b+368, b+352, b+336, -2091850227)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ct = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cu
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gx
	Fn665(m, b+1952, b+320, b+304, b+288, 378559351)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	goto c
b8:
	ih = Fn1985(m, ep, eo)
	a = m.M
	aw = ih
	goto b9
ca:
	es = eq
	goto cb
cd:
	et = -1
	goto ce
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bq
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ci
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gm
	Fn647(m, b+1856, b+496, b+480)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto ch
cg:
	ik = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(au+ik+z<<3)))
	if p == 0 {
		ch = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ch
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ch
		goto k
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = p
		goto k
	}
	if p&4398046511104 != 0 {
		eu = b + 1952
		*(*int64)(unsafe.Add(a, uint32(eu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
bQ:
	ew = h + ir + bm*24 + 8
	goto bR
bS:
	ex = 12
	goto bT
bU:
	iv = Fn1985(m, eA, ez)
	a = m.M
	az = iv
	goto bV
bW:
	eD = eB
	goto bX
bY:
	eK = h + base.I32_trunc_sat_f64_u(eY)
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+6)))
	if iC != 0 {
		goto ci
	}
	eM = h + eL + i*20
	eZ = *(*float64)(unsafe.Add(a, uint32(eM)+8))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(eM)+17)))
	if F != 58 {
		br = eZ
		U = F
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = F
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cy
	Fn2072(m, b+1952, b+704)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	br = iQ
	U = gK
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = U
	cz = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cA
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gO
	Fn665(m, b+1952, b+688, b+672, b+656, 344506837)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(int32(uint32(ax)>>3) & 1)
	cB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cB
	cC = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cB
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gR
	Fn665(m, b+1952, b+640, b+624, b+608, 1217607948)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto b7
bZ:
	eF = i<<3 + i&-8 + 8
	goto b0
b1:
	aI = 6
	goto b2
b3:
	eI = i<<3 + i&-8 + 8
	goto b4
b5:
	aJ = 6
	goto b6
ci:
	eN = h + eL
	eO = i << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(eN+i+eO&-64))))
	iR = *(*float64)(unsafe.Add(a, uint32(eN+eO+i&-8+8)))
	br = iR
	U = gL
	goto N
}
func Fn703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, a1, o, v, ai, p, a2, C, a3, a4, L, a5, a6, q, a7 int64
	var D, a8, a9, N, aj, ba, bb, ak, bc, bd, al, r, am, be, bf, O int64
	var P, bg, an, bh, bi, ao, s, ap, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, Q, t, bA, i, bB, bC, R int64
	var bD, bE, aq, u, ar, as, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP int64
	var S, bQ, bR, j, bS, d, bT, T, U, at, au, av, V, bU, W, X float64
	var aw, ax, ay, Y, bV, bW, w, Z, az, aA, B, aB, aC, k, bX, bY float64
	var aa, bZ, l, aD, aE, aF, ab, b0 float64
	var b1, b, e, aG, c, x, b2, b3, aH, b4, y, b5, b6, aI, aJ, aK int32
	var E, n, aL, aM, b7, b8, b9, aN, ac, ca, cb, cc, F, G, aO, cd int32
	var ce, cf, cg, ch, ci, cj, aP, ad, ck, cl, cm, H, cn, co, cp, cq int32
	var cr, cs, aQ, aR, aS, z, g, aT, ae, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, aU, af, cD, cE, cF, I, ag, cG, cH, cI, aV, cJ, aW int32
	var aX, aY, ah, J, cK, cL, cM, cN, A, cO, aZ, K, a0 int32
	f = 0
	S = float64(0)
	b1 = m.G0
	b = b1 - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = base.I32_trunc_sat_f64_u(bQ)
	c = e + aG
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto A
	}
	o = f
	y = x
	j = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	if uint32(y) < 7 {
		d = S
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b5) < 7 {
		d = S
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+b6)+48))
	if v == 0 {
		d = S
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto B
	}
	d = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto r
	}
	E = base.I32_trunc_sat_f64_s(d)
C:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	n = base.I32_wrap_i64(o)
	aL = n + -80
	if uint32(aL) < 12 {
		goto j
	}
	aM = n + -11
	if 27 < uint32(aM) {
		goto D
	}
	if int32(1)<<(uint(aM)%32)&134217731 != 0 {
		goto j
	}
D:
	switch n + -67 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto s
	default:
	}
	if n != 195 {
		goto s
	}
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b7) < 3 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b8) < 3 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+b9)+16))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto E
	}
	U = base.F64_reinterpret_i64(p)
F:
	at = float64(0)
	G = base.F64_gt(U, at) | base.F64_lt(U, at) ^ 1
l:
	if 11 < uint32(aL) {
		goto t
	}
	if G == 0 {
		goto t
	}
	aO = e + base.I32_trunc_sat_f64_u(j)
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(cd-ce+e+-4)))
	if cf <= -1 {
		goto G
	}
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn1126(m, b+352, b+64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
e:
	aa = float64(0)
	Q = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cA) < 3 {
		i = Q
		l = aa
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cB) < 3 {
		i = Q
		l = aa
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cC)+16))
	if t == 0 {
		i = Q
		l = aa
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto H
	}
	i = 1
	l = base.F64_reinterpret_i64(t)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	if 1 < uint64(i+-1) {
		goto I
	}
	aD = float64(0)
	ag = base.F64_gt(l, aD) | base.F64_lt(l, aD) ^ 1
u:
	if base.B2i32(n != 12)&base.B2i32(E != 0)&ag != 1 {
		goto J
	}
	if n != 11 {
		goto K
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
L:
	if E != 1 {
		goto M
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
v:
	m.G0 = b + 400
	return
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 == 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+b3)))
	if base.B2i32(h == 0) != 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
		o = 1
		y = x
		j = base.F64_reinterpret_i64(h)
		goto c
	}
	if h&4398046511104 != 0 {
		aH = b + 384
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		b4 = *(*int32)(unsafe.Add(a, uint32(c)))
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bR = *(*float64)(unsafe.Add(a, uint32(b)+384))
		o = a1
		y = b4
		j = bR
		goto c
	}
	o = int64(uint64(h)>>43) & 255
	y = x
	j = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
B:
	if v&4398046511104 != 0 {
		aI = b + 384
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		bS = *(*float64)(unsafe.Add(a, uint32(b)+384))
		d = bS
		goto d
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
r:
	if base.F64_lt(d, float64(0)) != 0 {
		goto N
	}
	aJ = 2147483647
O:
	if base.F64_ne(d, d) != 0 {
		goto P
	}
	aK = aJ
Q:
	E = aK
	goto C
N:
	aJ = -2147483648
	goto O
P:
	aK = 0
	goto Q
m:
	by = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	goto e
w:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	Fn688(m, b+320, b+176, b+160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto m
G:
	Fn1983(m, 42, 4240)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ch) < 3 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ci) < 3 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+cj)+16))
	if q == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(q) {
		goto R
	}
	X = base.F64_reinterpret_i64(q)
S:
	aw = float64(0)
	if base.F64_gt(X, aw)|base.F64_lt(X, aw) != 1 {
		goto b
	}
	goto e
T:
	if base.B2i32(C == 0) == 0 {
		goto U
	}
	G = 1
	goto l
x:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	if 1 < uint64(C+-1) {
		goto T
	}
	U = T
	goto F
V:
	T = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	C = int64(uint64(p)>>43) & 255
	goto x
k:
	G = 1
	goto l
E:
	if p&4398046511104 == 0 {
		goto V
	}
	aN = b + 384
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	T = bT
	C = a2
	goto x
U:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	ac = b + 80
	L = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if L != 1 {
		goto W
	}
	au = *(*float64)(unsafe.Add(a, uint32(ac)))
	av = float64(0)
	F = base.F64_gt(au, av) | base.F64_lt(au, av)
n:
	G = base.B2i32(F == 0)
	goto l
W:
	V = *(*float64)(unsafe.Add(a, uint32(ac)))
	if L&-129 == 67 {
		ca = 0
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(V))))
		F = base.B2i32(cc != ca)
		goto n
	}
	if L == 4 {
		F = base.F64_ne(V, float64(0))
		goto n
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto n
a:
	return
b:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	ak = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn647(m, b+336, b+256, b+240)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if co != 1 {
		goto X
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = bV
Y:
	Z = float64(0)
	if base.F64_gt(w, Z)|base.F64_lt(w, Z) != 1 {
		B = Z
		goto o
	}
	if base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	B = w
o:
	aB = float64(9.007199254740991e+15)
	if base.F64_gt(B, aB) != 0 {
		goto aa
	}
	aC = B
ab:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cq) < 2 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(cr) {
		goto ad
	}
ac:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
h:
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ge(k, aC) == 0 {
		goto ae
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn2059(m, aG, 2, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	goto e
af:
	if D == 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ad = b + 272
	N = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if N != 1 {
		goto ag
	}
	ax = *(*float64)(unsafe.Add(a, uint32(ad)))
	ay = float64(0)
	H = base.F64_gt(ax, ay) | base.F64_lt(ax, ay)
p:
	if H != 0 {
		goto e
	}
	goto b
R:
	if q&4398046511104 == 0 {
		goto ah
	}
	aP = b + 384
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	W = bU
	D = a7
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	if 1 < uint64(D+-1) {
		goto af
	}
	X = W
	goto S
ah:
	W = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	D = int64(uint64(q)>>43) & 255
	goto ai
ag:
	Y = *(*float64)(unsafe.Add(a, uint32(ad)))
	if N&-129 == 67 {
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[0]))
		cm = *(*int32)(unsafe.Add(a, uint32(cl+base.I32_trunc_sat_f64_u(Y))))
		H = base.B2i32(cm != ck)
		goto p
	}
	if N == 4 {
		H = base.F64_ne(Y, float64(0))
		goto p
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto p
X:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	Fn740(m, b+384, b+224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	w = bW
	goto Y
Z:
	az = float64(0)
	aA = base.F64_trunc(w)
	if base.F64_eq(aA, az) != 0 {
		B = az
		goto o
	}
	B = aA
	goto o
aa:
	aC = aB
	goto ab
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+cs)+8))
	if r == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		aQ = b + 384
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(k, float64(1))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	bi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bX = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aR = 1
	Fn2059(m, base.I32_trunc_sat_f64_u(bX), aR, b+192)
	a = m.M
	if E == aR {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	switch n + -67 {
	case 0:
		goto w
	case 1, 2, 3, 4:
		goto aj
	case 5:
		goto ak
	default:
	}
	if n == 195 {
		goto w
	}
aj:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	Fn647(m, b+384, b+112, b+96)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	goto m
ak:
	if base.F64_gt(k, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto y
	}
	z = base.I32_trunc_sat_f64_u(k)
al:
	if 2147483646 < uint32(z) {
		goto z
	}
	if base.F64_ne(k, base.F64_convert_i32_u(z)) != 0 {
		goto z
	}
	g = b + 384
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aT + base.I32_trunc_sat_f64_u(j)
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ct) <= uint32(z) {
		goto am
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(z) < uint32(cu) {
		goto an
	}
am:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
g:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bY
	goto m
y:
	if base.F64_gt(k, float64(0)) != 0 {
		goto ao
	}
	aS = 0
ap:
	z = aS
	goto al
ao:
	aS = -1
	goto ap
z:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	Fn647(m, b+384, b+144, b+128)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto g
an:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aT+cv+z<<3)))
	if s == 0 {
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(g))) = ap
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn1964(m, g, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
H:
	if t&4398046511104 != 0 {
		aU = b + 384
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bZ = *(*float64)(unsafe.Add(a, uint32(b)+384))
		i = bA
		l = bZ
		goto f
	}
	i = int64(uint64(t)>>43) & 255
	l = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
I:
	if base.B2i32(i == 0) != 0 {
		ag = 1
		goto u
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	af = b + 48
	R = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if R != 1 {
		goto aq
	}
	aE = *(*float64)(unsafe.Add(a, uint32(af)))
	aF = float64(0)
	I = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
q:
	ag = base.B2i32(I == 0)
	goto u
aq:
	ab = *(*float64)(unsafe.Add(a, uint32(af)))
	if R&-129 == 67 {
		cD = 0
		cE = *(*int32)(unsafe.Add(a, _consts[0]))
		cF = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(ab))))
		I = base.B2i32(cF != cD)
		goto q
	}
	if R == 4 {
		I = base.F64_ne(ab, float64(0))
		goto q
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto q
J:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto v
K:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cG) < 2 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(cH) {
		goto as
	}
ar:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	if as == 1 {
		aW = b + 320
		goto at
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn773(m, b+384, b+32)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aW = b + 384
at:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	b0 = *(*float64)(unsafe.Add(a, uint32(aW)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(b0, float64(-1))
	goto L
as:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+cI)+8))
	if u == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		aV = b + 384
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
M:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[3]))))
	ah = aX * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	if uint32(cK) <= uint32(J) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4]))) = J + aY
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = 72
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(J)>>4)))) = uint8(cM)
	A = J
av:
	cO = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aZ + A
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	a0 = A + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, aZ+a0, int32(0), int32(32))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	Fn2059(m, A, 0, b+16)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn2059(m, A, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto v
au:
	cN = Fn1985(m, aY, 72)
	a = m.M
	A = cN
	goto av
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ab, aN, d3, d4, d5, d6, d7, d8, bA, aO, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, bB, ei, ej, bC, ek, el, bD, bE, em, en, bF, eo int64
	var ep, eq, er, es, et, bG, bH, eu, ev, bI, ew, ex, ey, ez, bJ, bK int64
	var eA, eB, K, eC, eD, aP, eE, eF, eG, L, bL, bM, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ac, bN, eX, o int64
	var bO, eY, eZ, bP, N, aQ, p, bQ, e0, e1, e2, e3, q, e4, r, bR int64
	var e5, e6, bS, bT, bU, bV, bW, e7, e8, e9, fa, fb, fc, bX, bY, fd int64
	var fe, bZ, ff, fg, fh, fi, ad, fj, fk, fl, fm, fn, aR, fo, b0, fp int64
	var fq, b1, fr, fs, s, b2, ft, fu, fv, b3, fw, fx, fy, fz, b4, fA int64
	var fB, fC, fD, fE, k, fF, fG, fH, fI, b5, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aS, b6, ae, fZ, f0, f1 int64
	var b7, af, f2, f3, f4, b8, b9, ca, aT, aU, f5, cb, ag, O, f6, f7 int64
	var cc, ah, f8, f9, ga, cd, ai, gb, gc, gd, ce, cf, ge, gf, aV, cg int64
	var ch, ci, cj, gg, gh, gi, gj, gk, gl, gm, ck, cl, gn, gp, gq, cm int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, cn, co, cp, gA, gB, gC, gD int64
	var gE, b, aW, aX, gF, t, d, aj, cq, gG, ak, al, cr, cs, P, aY int32
	var ct, cu, aZ, cv, cw, cx, Q, gH, am, cy, gI, gJ, gK, cz, an, gL int32
	var cA, cB, gM, cC, gN, l, gO, gP, gQ, gR, a0, gS, gT, gU, ao, gV int32
	var gW, cD, cE, R, cF, gX, cG, gY, gZ, cH, cI, a1, ap, g0, g1, g2 int32
	var g3, u, g4, cJ, aq, cK, a2, a3, cL, g5, g6, cM, cN, cO, cP, g7 int32
	var g8, cQ, a4, g9, ha, hb, cR, hc, ar, a5, cS, v, a6, cT, w, hd int32
	var he, hf, cU, hg, hh, hi, a7, hj, hk, hl, cV, hm, hn, ho, hp, cW int32
	var cX, a8, as, hq, hr, hs, ht, x, hu, cY, at, cZ, au, hv, hw, c0 int32
	var a9, hx, c1, c2, ba, bb, av, c3, aw, ax, c4, hy, c5, c6, bc, ay int32
	var hz, hA, hB, hC, g, c7, c8, az, c9, bd, S, da, y, hD, hE, hF int32
	var db, hG, dc, be, dd, hH, hI, hJ, hK, de, df, dg, hL, dh, di, dj int32
	var hM, hN, dk, aA, dl, hO, aB, aC, T, dm, dn, U, bf, do, dp, bg int32
	var dq, dr, ds, bh, dt, du, aD, dv, bi, bj, hP, hQ, n, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, aE int32
	var dw, h9, aF, aG, V, dx, dy, W, bk, dz, dA, bl, dB, dC, dD, bm int32
	var ia, dE, ib, ic, id, ie, ig, dF, dG, ih int32
	var bn, ii, aH, z, h, ij, ik, il, im, dH, X, Y, dI, dJ, dK, bo float64
	var in, dL, Z, A, io, ip, bp, dM, bq, br, bs, iq, B, ir, is, dN float64
	var it, dO, iu, C, D, bt, dP, dQ, aa, dR, bu, bv, iv, dS, e, E float64
	var aI, dT, iw, ix, iy, iz, iA, dU, bw, iB, dV, dW, iC, aJ, F, i float64
	var G, aK, bx, iD, dX, dY, iE, iF, by, iG, iH, aL, H, j, iI, iJ float64
	var iK, I, bz, dZ, d0, aM, d1, d2, J, f float64
	c = 0
	gE = m.G0
	b = gE - 1792
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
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
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = base.I32_wrap_i64(ab)
	if aW&-129 == 67 {
		goto k
	}
	if aW < 6 {
		goto k
	}
	aN = ab & 4294967295
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = base.I32_trunc_sat_f64_u(bn)
	if base.B2i32(aN == 7)&base.B2i32(aX == 0) != 0 {
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3&4294967167 != 67 {
		goto ac
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d5
ad:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d8
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bA
	t = base.I32_wrap_i64(bA)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ii = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	aj = d + base.I32_trunc_sat_f64_u(ii)
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cq != -1 {
		Q = cq
		goto v
	}
	aH = float64(0)
	gG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d+(gG-ak)+-4)))
	if al < 0 {
		h = aH
		goto f
	}
	if 83 <= t {
		goto ae
	}
	P = 1
l:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if -1 < aY {
		goto af
	}
	if al < ak {
		h = aH
		goto f
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(P)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aZ = base.I32_trunc_sat_f64_s(z)
ag:
	if aZ < 0 {
		h = aH
		goto f
	}
	cv = aZ
ah:
	h = base.F64_convert_i32_u(cv)
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto x
	}
	Q = base.I32_trunc_sat_f64_s(h)
v:
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aO == 6 {
		goto ai
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d9&4294967167 != 67 {
		goto aj
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eb
ak:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ef
ai:
	am = 0
	if aW != 9 {
		l = am
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bn
	if aN != 9 {
		l = am
		goto c
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eh
	Fn572(m, b+1776, b+1376)
	a = m.M
	ij = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cy = base.I32_trunc_sat_f64_u(ij)
	if cy == 0 {
		goto al
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(d+cy))))
	if gI != 0 {
		l = am
		goto c
	}
al:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bB
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ej
	bC = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	Fn570(m, b+1760, b+1360, b+1344)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	ik = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cz = base.I32_trunc_sat_f64_u(ik)
	an = base.B2i32(gK == 6) & base.B2i32(cz == 67960)
	if aO == 6 {
		goto m
	}
	if an == 0 {
		goto m
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = el
	Fn630(m, b+1536, b+1328, 36)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bD
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bE
	em = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bD
	il = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	cA = Fn2088(m, b+1312, b+1296)
	a = m.M
	if cA != 2 {
		cC = cA
		goto am
	}
	if bF == 2 {
		goto y
	}
	if bF&4294967167 != 67 {
		goto y
	}
	cB = base.I32_trunc_sat_f64_u(il)
	if cB == 0 {
		goto an
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d+cB)))
	cC = base.B2i32(gM == 0)
am:
	if cC == 0 {
		goto m
	}
an:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eo
	er = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = et
	Fn864(m, l0, b+32, b+16, b)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
z:
	m.G0 = b + 1792
	return
d:
	cF = base.F64_eq(Z, float64(0))
	if cF != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gX != 9 {
		goto B
	}
	io = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = d + base.I32_trunc_sat_f64_u(io)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+20)))
	if gY != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 0
A:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[3]))))
	a1 = cH * 12
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	g0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(g0) <= uint32(ap) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = ap + cI
	g1 = *(*int32)(unsafe.Add(a, _consts[6]))
	g2 = 72
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(ap)>>4)))) = uint8(g2)
	u = ap
ap:
	g4 = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cJ + u
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = g4
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 4
	cK = u + 16
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	base.MemoryFill(m, cJ+cK, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(u)
	a2 = d + aX
g:
	if R == 0 {
		goto aq
	}
	ip = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = d + base.I32_trunc_sat_f64_u(ip)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+4)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+20)))
	if g5 == 0 {
		goto ar
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eO
	Fn911(m, b+1776, b+1088, b+1072, 0, cL)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
C:
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cQ = base.I32_trunc_sat_f64_u(bp)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bN = ac & 4294967295
	if bN != 7 {
		goto as
	}
	if cQ == 0 {
		goto D
	}
as:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eX
	Fn2067(m, b+1776, u, b+1024)
	a = m.M
	if cF != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bp
	if bN != 72 {
		goto E
	}
	a4 = d + cQ
	g9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if g9 == 0 {
		goto E
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ha == 0 {
		goto F
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+hb)))
	if o == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(o) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
n:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ch
au:
	iG = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iG
	if cj&4294967167 != 67 {
		goto av
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gh
aw:
	iH = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	aE = d + base.I32_trunc_sat_f64_u(iH)
	dw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dw != -1 {
		bm = dw
		goto G
	}
	aL = float64(0)
	h9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d+(h9-aF)+-4)))
	if aG < 0 {
		j = aL
		goto h
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	V = base.I32_wrap_i64(gk)
	if 83 <= V {
		goto ax
	}
	W = 1
o:
	bk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if -1 < bk {
		goto ay
	}
	if aG < aF {
		j = aL
		goto h
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aG-aF), base.F64_convert_i32_u(W)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bl = base.I32_trunc_sat_f64_s(H)
az:
	if bl < 0 {
		j = aL
		goto h
	}
	dB = bl
aA:
	j = base.F64_convert_i32_u(dB)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto I
	}
	bm = base.I32_trunc_sat_f64_s(j)
G:
	if bm != 0 {
		goto g
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gm
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ia != 9 {
		goto J
	}
	iI = *(*float64)(unsafe.Add(a, uint32(l1)))
	dE = d + base.I32_trunc_sat_f64_u(iI)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+20)))
	if ib != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(ic)
aB:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cm
	if base.I32_wrap_i64(cm) != 1 {
		goto aC
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	I = iJ
aD:
	bz = float64(0)
	if base.F64_gt(I, bz)|base.F64_lt(I, bz) != 1 {
		J = bz
		goto i
	}
	if base.F64_eq(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aM = I
		goto aE
	}
	dZ = float64(0)
	d0 = base.F64_trunc(I)
	if base.F64_eq(d0, dZ) != 0 {
		J = dZ
		goto i
	}
	aM = d0
aE:
	d1 = float64(0)
	if base.F64_le(aM, d1) != 0 {
		J = d1
		goto i
	}
	d2 = float64(9.007199254740991e+15)
	if base.F64_gt(aM, d2) != 0 {
		J = d2
		goto i
	}
	J = aM
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = A
	if base.F64_ne(A, float64(0)) != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(J, float64(1))
aG:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gz
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bn
	if aN != 9 {
		goto b
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+20)))
	if ig != 0 {
		goto b
	}
	if cn&4294967295 != 1 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto b
	}
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto aH
	}
	if base.F64_lt(base.F64_div(float64(1), f), float64(0)) != 0 {
		goto b
	}
aH:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = base.I32_trunc_sat_f64_s(f)
	goto g
L:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(d+aX)+4)))
	if cE&144 != 0 {
		goto aI
	}
	dL = float64(0)
aJ:
	Z = base.F64_convert_i32_u(cE & 1)
	R = cD
	A = dL
	L = 2
	goto d
k:
	Fn1983(m, 42, 39904)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d7
	Fn566(m, b+1776, b+1408)
	a = m.M
	gF = m.ExcPending
	if gF == 0 {
		goto ad
	}
a:
	return
ae:
	if !(85 <= uint32(t)) {
		P = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		P = 4
		goto l
	}
	if t == 90 {
		goto aK
	}
	cr = 8
aL:
	if t == 89 {
		goto aM
	}
	cs = cr
aN:
	P = cs
	goto l
aK:
	cr = 4
	goto aL
aM:
	cs = 2
	goto aN
w:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aO
	}
	ct = 2147483647
aP:
	if base.F64_ne(z, z) != 0 {
		goto aQ
	}
	cu = ct
aR:
	aZ = cu
	goto ag
af:
	if aY*P+ak <= al {
		cv = aY
		goto ah
	}
	h = aH
	goto f
aO:
	ct = -2147483648
	goto aP
aQ:
	cu = 0
	goto aR
x:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aS
	}
	cw = 2147483647
aT:
	if base.F64_ne(h, h) != 0 {
		goto aU
	}
	cx = cw
aV:
	Q = cx
	goto v
aS:
	cw = -2147483648
	goto aT
aU:
	cx = 0
	goto aV
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ed
	Fn566(m, b+1776, b+1392)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto ak
c:
	bG = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bH
	Fn570(m, b+1776, b+1280, b+1264)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = im
	if bI&4294967167 != 67 {
		goto aW
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ex
aX:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bK
	Fn630(m, b+1776, b+1232, 103)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dH = float64(0)
	X = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_ne(X, dH) != 0 {
		goto aY
	}
	Z = X
	R = l
	A = dH
	L = 2
	goto d
y:
	if cz == 67960 {
		cD = an
		goto L
	}
	l = an
	goto c
m:
	if an == 0 {
		l = am
		goto c
	}
	cD = 1
	goto L
aW:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ez
	Fn566(m, b+1760, b+1248)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto aX
aY:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eB
	Fn630(m, b+1776, b+1216, 117)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = Y
	if 1 < uint64(K+-1) {
		goto aZ
	}
	dI = float64(0)
	if base.F64_gt(Y, dI)|base.F64_lt(Y, dI) == 1 {
		Z = X
		R = l
		A = Y
		L = K
		goto d
	}
M:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eF
	Fn630(m, b+1776, b+1184, 118)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	in = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	Z = X
	R = l
	A = in
	L = eG
	goto d
aZ:
	if K == 0 {
		goto M
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eD
	a0 = b + 1200
	aP = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if aP != 1 {
		goto a0
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(a0)))
	dK = float64(0)
	ao = base.F64_gt(dJ, dK) | base.F64_lt(dJ, dK)
p:
	if ao != 0 {
		Z = X
		R = l
		A = Y
		L = K
		goto d
	}
	goto M
a0:
	bo = *(*float64)(unsafe.Add(a, uint32(a0)))
	if aP&-129 == 67 {
		gS = 0
		gT = *(*int32)(unsafe.Add(a, _consts[0]))
		gU = *(*int32)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(bo))))
		ao = base.B2i32(gU != gS)
		goto p
	}
	if aP == 4 {
		ao = base.F64_ne(bo, float64(0))
		goto p
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(bo) != 0)
	goto p
aI:
	dL = float64(1)
	goto aJ
B:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bL
	bM = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bM
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bL
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eK
	Fn650(m, b+1760, b+1168, b+1152, b+1136)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto A
ao:
	g3 = Fn1985(m, cI, 72)
	a = m.M
	u = g3
	goto ap
aq:
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eW
	Fn813(m, b+1776, b+1120, b+1104)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto C
ar:
	if cL&33 != 0 {
		goto a1
	}
	cP = 0
a2:
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eS
	Fn857(m, b+1776, b+1056, b+1040, 0, cP)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto C
a1:
	cM = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	cN = 0
	if cN < cM {
		goto a3
	}
	cO = cN
a4:
	cP = cO
	goto a2
a3:
	cO = cM
	goto a4
F:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cg
	goto n
D:
	ar = d + u
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1 <= a5 {
		goto a5
	}
	bj = 0
	O = 195
	bx = float64(0)
a6:
	if a5 != 0 {
		goto a7
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	goto z
E:
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bO
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eZ
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bO
	Fn647(m, b+1728, b+1008, b+992)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto au
at:
	if o&4398046511104 != 0 {
		cR = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
a8:
	Fn1983(m, 42, 61312)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dM = base.F64_convert_i32_s(Q)
	cS = 0
	v = cS
	a6 = cS
	N = 195
	bq = float64(0)
a9:
	br = base.F64_convert_i32_s(v)
	if -1 < v {
		w = v
		goto ba
	}
	if base.F64_gt(br, float64(0)) != 0 {
		goto bb
	}
	cT = 0
bc:
	w = cT
ba:
	if 2147483646 < uint32(w) {
		goto N
	}
	if base.F64_ne(br, base.F64_convert_i32_u(w)) != 0 {
		goto N
	}
	bs = float64(0)
	aQ = 0
	hd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(hd) <= uint32(w) {
		q = aQ
		B = bs
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(he) <= uint32(w) {
		q = aQ
		B = bs
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+hf+w<<3)))
	if p == 0 {
		q = aQ
		B = bs
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto bd
	}
	q = 1
	B = base.F64_reinterpret_i64(p)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e4
	Fn695(m, b+1776, b+784)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if hi != 72 {
		goto O
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	a7 = d + base.I32_trunc_sat_f64_u(is)
	hj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hj == 0 {
		goto O
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if hk == 0 {
		goto P
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+hl)))
	if r == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = r
q:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bU
bf:
	dN = base.F64_add(ir, float64(-1))
	it = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = it
	if bW&4294967167 != 67 {
		goto bg
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e8
bh:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fc
	bX = 4674235035908308992
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bY
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	Fn647(m, b+1776, b+720, b+704)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dO
	if base.I32_wrap_i64(bZ) == 1 {
		C = dO
		goto bi
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fg
	Fn740(m, b+1776, b+688)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	C = iu
bi:
	if base.F64_lt(dN, float64(0)) != 0 {
		goto bj
	}
	D = dN
bk:
	bt = float64(0)
	if base.F64_gt(C, bt)|base.F64_lt(C, bt) != 1 {
		aa = bt
		goto r
	}
	if base.F64_ne(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bl
	}
	aa = C
r:
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[3]))))
	a8 = cW * 12
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	hq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	if uint32(hq) <= uint32(as) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4]))) = as + cX
	hr = *(*int32)(unsafe.Add(a, _consts[6]))
	hs = 72
	*(*uint8)(unsafe.Add(a, uint32(hr+int32(uint32(as)>>4)))) = uint8(hs)
	x = as
bn:
	hu = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cY + x
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	cZ = x + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	base.MemoryFill(m, cY+cZ, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(x)
	dR = float64(0)
	if base.F64_lt(aa, dR) != 0 {
		goto bo
	}
	bu = aa
bp:
	if base.F64_ge(D, float64(1)) == 0 {
		goto bq
	}
	au = 1
br:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fi
	Fn1185(m, b+1776, b+672, au)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if base.I32_wrap_i64(ad) != 0 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		aR = ad
		dS = bv
		goto bt
	}
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ad
	if ad&4294967167 != 67 {
		goto bu
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fk
bv:
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aR = fn
	dS = iv
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aR
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fo
	Fn2067(m, b+1776, x, b+640)
	a = m.M
	c0 = au + 1
	if c0 < au {
		goto bw
	}
	a9 = c0
bx:
	if base.F64_ge(D, base.F64_convert_i32_s(a9)) != 0 {
		au = a9
		goto br
	}
bq:
	if base.F64_gt(bu, dM) != 0 {
		goto by
	}
	e = bu
bz:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b0
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fq
	b1 = 4674243832001331200
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	Fn647(m, b+1568, b+624, b+608)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aO != 6 {
		goto bA
	}
	E = base.F64_add(D, float64(4))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	ba = base.I32_trunc_sat_f64_s(E)
bB:
	bb = 0
	if bb < ba {
		goto bC
	}
	av = bb
bD:
	c3 = 4
	if c3 < av {
		goto bE
	}
	aw = c3
bF:
	if 16777217 <= av {
		goto bG
	}
	ax = aw << 3
	c4 = ax + 16
	if uint32(c4) < 8193 {
		goto bH
	}
	hy = Fn1985(m, c4, 72)
	a = m.M
	g = hy
R:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = c8 + g
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	c9 = g + 16
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(az))) = bb
	if ax == c7 {
		goto bI
	}
	base.MemoryFill(m, c8+c9, int32(0), ax)
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fs
	Fn2067(m, b+1776, g, b+592)
	a = m.M
	if base.F64_gt(D, float64(0)) == 0 {
		goto bJ
	}
	bd = d + x
	S = 0
	aI = float64(0)
bK:
	if -1 < S {
		y = S
		goto bL
	}
	if base.F64_gt(aI, float64(0)) != 0 {
		goto bM
	}
	da = 0
bN:
	y = da
bL:
	if 2147483646 < uint32(y) {
		goto S
	}
	if base.F64_ne(aI, base.F64_convert_i32_u(y)) != 0 {
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(hD) <= uint32(y) {
		goto s
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(hE) <= uint32(y) {
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+hF+y<<3)))
	if s == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(s) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = s
t:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fx
bP:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fz
	Fn2067(m, b+1776, g, b+544)
	a = m.M
	dc = S + 1
	if dc < S {
		goto bQ
	}
	be = dc
bR:
	dT = base.F64_convert_i32_s(be)
	if base.F64_gt(D, dT) != 0 {
		S = be
		aI = dT
		goto bK
	}
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fA
	dd = b + 1776
	Fn2067(m, dd, g, b+528)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fC
	Fn2067(m, dd, g, b+512)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hH != 0 {
		goto bS
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iw) == 0 {
		goto bT
	}
bS:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fE
	Fn2067(m, b+1776, g, b+496)
	a = m.M
bT:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fI
	Fn1928(m, b+1776, b+480, b+464, b+448, b+432)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ix
	if b5&4294967167 != 67 {
		goto bU
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fK
bV:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	aS = fN
	dU = iy
bW:
	bw = base.F64_convert_i32_s(a6)
	if base.F64_ge(e, bw) == 0 {
		aD = a6
		ag = N
		aK = bq
		goto T
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto U
	}
	dj = base.I32_trunc_sat_f64_s(e)
bX:
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iB))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	dV = base.F64_convert_i32_s(dj)
	if t != 195 {
		goto bY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = dV
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b6
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ae
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f1
	Fn1145(m, b+1728, b+272, b+256, b+240)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
bZ:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = N
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	dk = b + 1760
	Fn2068(m, dk, b+224, b+208)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aS
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f5
	Fn2068(m, dk, b+192, b+176)
	a = m.M
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	iC = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aA = d + base.I32_trunc_sat_f64_u(iC)
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dl != -1 {
		bh = dl
		goto V
	}
	aJ = float64(0)
	hO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d+(hO-aB)+-4)))
	if aC < 0 {
		i = aJ
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if 83 <= T {
		goto b0
	}
	U = 1
u:
	bf = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if -1 < bf {
		goto b1
	}
	if aC < aB {
		i = aJ
		goto j
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aC-aB), base.F64_convert_i32_u(U)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bg = base.I32_trunc_sat_f64_s(F)
b2:
	if bg < 0 {
		i = aJ
		goto j
	}
	dq = bg
b3:
	i = base.F64_convert_i32_u(dq)
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bh = base.I32_trunc_sat_f64_s(i)
V:
	G = base.F64_add(e, base.F64_convert_i32_s(bh))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aD = base.I32_trunc_sat_f64_s(G)
	ag = cb
	aK = dW
T:
	dv = v + 1
	if dv < v {
		goto b4
	}
	bi = dv
b5:
	if bi < a5 {
		v = bi
		a6 = aD
		N = ag
		bq = aK
		goto a9
	}
	bj = aD
	O = ag
	bx = aK
	goto a6
bb:
	cT = -1
	goto bc
Z:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	q = e3
	B = iq
	goto e
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = br
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bQ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e2
	Fn647(m, b+1776, b+816, b+800)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto Z
bd:
	if p&4398046511104 != 0 {
		cU = b + 1776
		*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto Z
	}
	q = int64(uint64(p)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
P:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bT
	goto q
O:
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bR
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e6
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bR
	Fn647(m, b+1744, b+768, b+752)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto bf
be:
	if r&4398046511104 != 0 {
		cV = b + 1760
		*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
bg:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fa
	Fn566(m, b+1760, b+736)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto bh
bj:
	D = float64(0)
	goto bk
bl:
	dP = float64(0)
	dQ = base.F64_trunc(C)
	if base.F64_eq(dQ, dP) != 0 {
		aa = dP
		goto r
	}
	aa = dQ
	goto r
bm:
	ht = Fn1985(m, cX, 72)
	a = m.M
	x = ht
	goto bn
bo:
	bu = dR
	goto bp
bu:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fm
	Fn566(m, b+1760, b+656)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto bv
bw:
	a9 = 2147483647
	goto bx
by:
	e = dM
	goto bz
bA:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if hK != 7 {
		goto b6
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(iz) == 0 {
		goto a8
	}
b6:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dg = base.I32_trunc_sat_f64_s(e)
b7:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fX
	Fn910(m, b+1776, b+400, b+384, dg, b+368, b+352, b+336)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aS = fY
	dU = iA
	goto bW
Q:
	if base.F64_lt(E, float64(0)) != 0 {
		goto b8
	}
	c1 = 2147483647
b9:
	if base.F64_ne(E, E) != 0 {
		goto ca
	}
	c2 = c1
cb:
	ba = c2
	goto bB
b8:
	c1 = -2147483648
	goto b9
ca:
	c2 = 0
	goto cb
bC:
	av = ba
	goto bD
bE:
	aw = av
	goto bF
bG:
	Fn2052(m, base.I64_extend_i32_u(aw))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+23)>>3))+uint32(_consts[38]))))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[3]))))
	bc = c5 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	hz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	if !(uint32(hz) <= uint32(ay)) {
		*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4]))) = ay + c6
		hA = *(*int32)(unsafe.Add(a, _consts[6]))
		hB = 72
		*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(ay)>>4)))) = uint8(hB)
		g = ay
		goto R
	}
	hC = Fn1985(m, c6, 72)
	a = m.M
	g = hC
	goto R
bM:
	da = -1
	goto bN
s:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b3
	goto t
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aI
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b2
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fv
	Fn647(m, b+1664, b+576, b+560)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto bP
bO:
	if s&4398046511104 != 0 {
		db = b + 1776
		*(*int64)(unsafe.Add(a, uint32(db)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(db))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto t
bQ:
	be = 2147483647
	goto bR
bU:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fM
	Fn566(m, b+1760, b+416)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto bV
aa:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cc
	}
	de = 2147483647
cd:
	if base.F64_ne(e, e) != 0 {
		goto ce
	}
	df = de
cf:
	dg = df
	goto b7
cc:
	de = -2147483648
	goto cd
ce:
	df = 0
	goto cf
U:
	if base.F64_lt(e, float64(0)) != 0 {
		goto cg
	}
	dh = 2147483647
ch:
	if base.F64_ne(e, e) != 0 {
		goto ci
	}
	di = dh
cj:
	dj = di
	goto bX
cg:
	dh = -2147483648
	goto ch
ci:
	di = 0
	goto cj
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = dV
	b7 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b7
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = af
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f4
	Fn1186(m, b+1728, b+320, b+304, b+288)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto bZ
b0:
	if !(85 <= uint32(T)) {
		U = 2
		goto u
	}
	if !(87 <= uint32(T)) {
		U = 4
		goto u
	}
	if T == 90 {
		goto ck
	}
	dm = 8
cl:
	if T == 89 {
		goto cm
	}
	dn = dm
cn:
	U = dn
	goto u
ck:
	dm = 4
	goto cl
cm:
	dn = 2
	goto cn
W:
	if base.F64_lt(F, float64(0)) != 0 {
		goto co
	}
	do = 2147483647
cp:
	if base.F64_ne(F, F) != 0 {
		goto cq
	}
	dp = do
cr:
	bg = dp
	goto b2
b1:
	if bf*U+aB <= aC {
		dq = bf
		goto b3
	}
	i = aJ
	goto j
co:
	do = -2147483648
	goto cp
cq:
	dp = 0
	goto cr
X:
	if base.F64_lt(i, float64(0)) != 0 {
		goto cs
	}
	dr = 2147483647
ct:
	if base.F64_ne(i, i) != 0 {
		goto cu
	}
	ds = dr
cv:
	bh = ds
	goto V
cs:
	dr = -2147483648
	goto ct
cu:
	ds = 0
	goto cv
Y:
	if base.F64_lt(G, float64(0)) != 0 {
		goto cw
	}
	dt = 2147483647
cx:
	if base.F64_ne(G, G) != 0 {
		goto cy
	}
	du = dt
cz:
	aD = du
	ag = cb
	aK = dW
	goto T
cw:
	dt = -2147483648
	goto cx
cy:
	du = 0
	goto cz
b4:
	bi = 2147483647
	goto b5
a7:
	if Q <= bj {
		aV = O
		by = bx
		goto cA
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iD))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 0
	dX = base.F64_convert_i32_s(Q)
	dY = base.F64_convert_i32_s(bj)
	if t != 195 {
		goto cB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dY
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = dX
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cc
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	Fn1145(m, b+1728, b+112, b+96, b+80)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
cC:
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = iE
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ge
	Fn2068(m, b+1744, b+64, b+48)
	a = m.M
	iF = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	aV = gf
	by = iF
cA:
	if aV&-129 != 67 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(by)
	hR = *(*int32)(unsafe.Add(a, _consts[39]))
	if hR != n {
		goto cD
	}
	hS = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = hS
cD:
	hT = *(*int32)(unsafe.Add(a, _consts[41]))
	if hT != n {
		goto cE
	}
	hU = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = hU
cE:
	hV = *(*int32)(unsafe.Add(a, _consts[43]))
	if hV != n {
		goto cF
	}
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = hW
cF:
	hX = *(*int32)(unsafe.Add(a, _consts[45]))
	if hX != n {
		goto cG
	}
	hY = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = hY
cG:
	hZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if hZ != n {
		goto cH
	}
	h0 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = h0
cH:
	h1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if h1 != n {
		goto cI
	}
	h2 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = h2
cI:
	h3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if h3 != n {
		goto cJ
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = h4
cJ:
	h5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if h5 != n {
		goto ab
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = h6
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*float64)(unsafe.Add(a, uint32(l0))) = by
	goto z
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = dY
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = dX
	cd = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cd
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ai
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	Fn1186(m, b+1728, b+160, b+144, b+128)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto cC
av:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gj
	Fn566(m, b+1760, b+976)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto aw
ax:
	if !(85 <= uint32(V)) {
		W = 2
		goto o
	}
	if !(87 <= uint32(V)) {
		W = 4
		goto o
	}
	if V == 90 {
		goto cK
	}
	dx = 8
cL:
	if V == 89 {
		goto cM
	}
	dy = dx
cN:
	W = dy
	goto o
cK:
	dx = 4
	goto cL
cM:
	dy = 2
	goto cN
H:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cO
	}
	dz = 2147483647
cP:
	if base.F64_ne(H, H) != 0 {
		goto cQ
	}
	dA = dz
cR:
	bl = dA
	goto az
ay:
	if bk*W+aF <= aG {
		dB = bk
		goto aA
	}
	j = aL
	goto h
cO:
	dz = -2147483648
	goto cP
cQ:
	dA = 0
	goto cR
I:
	if base.F64_lt(j, float64(0)) != 0 {
		goto cS
	}
	dC = 2147483647
cT:
	if base.F64_ne(j, j) != 0 {
		goto cU
	}
	dD = dC
cV:
	bm = dD
	goto G
cS:
	dC = -2147483648
	goto cT
cU:
	dD = 0
	goto cV
J:
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ck
	cl = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cl
	gn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ck
	Fn647(m, b+1760, b+960, b+944)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto aB
aC:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gs
	Fn740(m, b+1776, b+928)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	I = iK
	goto aD
aF:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gy
	Fn1092(m, b+1744, b+912, b+896, b+880)
	a = m.M
	goto aG
b:
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = co
	cp = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cp
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gD
	Fn650(m, b+1760, b+864, b+848, b+832)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto g
K:
	if base.F64_lt(f, float64(0)) != 0 {
		goto cW
	}
	dF = 2147483647
cX:
	if base.F64_ne(f, f) != 0 {
		goto cY
	}
	dG = dF
cZ:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dG
	goto g
cW:
	dF = -2147483648
	goto cX
cY:
	dG = 0
	goto cZ
}
func Fn1126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, x, dJ, am, dK, dL, aL, bw, aM, y, dM, z, N, bx, by, bz int64
	var dN, bA, A, bB, bC, bD, dO, dP, dQ, dR, B, dS, an, dT, dU, aN int64
	var bE, bF, bG, ao, dV, dW, bH, bI, ap, dX, dY, dZ, d0, bJ, d1, d2 int64
	var bK, d3, d4, O, P, d5, d6, bL, C, bM, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, bN, bO, bP, aO, eh, bQ, D, bR, bS, ei, ej, ek int64
	var el, bT, E, bU, bV, F, bW, bX, em, en, eo, ep, bY, G, bZ, b0 int64
	var eq, er, es, et, b1, H, b2, b3, eu, ev, ew, ex, ey, ez, eA, b4 int64
	var I, b5, eB, eC, b6, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, b7, b8, b9, aP, eP, aQ, eQ, eR, ca, eS, eT, eU, cb, J, cc int64
	var cd, eV, eW, eX, eY, ce, eZ, e0, e1, cf, e2, e3, e4, cg, e5, e6 int64
	var e7, e8, ae, ch, ci, cj, ck, e9, fa, cl, cm, fb int64
	var fc, b, g, h, e, fd, fe, ff, cn, aR, fg, fh, fi, aq, Q, fj int32
	var fk, co, fl, R, fm, fn, cp, cq, cr, cs, ct, fo, aS, fp, fq, fr int32
	var cu, fs, ft, fu, fv, cv, aT, fw, fx, fy, ar, K, fz, fA, fB, fC int32
	var fD, fE, aU, fF, fG, fH, cw, cx, cy, c, cz, S, fI, fJ, fK, cA int32
	var l, cB, cC, aV, fL, fM, fN, fO, fP, T, cD, fQ, fR, cE, aW, cF int32
	var U, i, cG, cH, V, n, cI, aX, fS, fT, fU, fV, o, cJ, cK, aY int32
	var fW, fX, fY, cL, cM, aZ, cN, W, p, cO, a0, fZ, f0, f1, f2, a1 int32
	var cP, X, q, cQ, a2, f3, f4, f5, f6, cR, cS, a3, as, f7, f8, f9 int32
	var ga, Y, gb, cT, at, cU, cV, Z, r, cW, a4, gc, gd, ge, gf, cX int32
	var aa, s, cY, a5, gg, gh, gi, gj, cZ, gk, c0, au, gl, av, aw, c1 int32
	var af, c2, c3, ag, c4, a6, gm, c5, a7, ax, c6, L, c7, c8, gn, c9 int32
	var ay, gp, az, aA, da, ah, db, dc, ai, a8, gq, a9, ba, gr, dd, bb int32
	var de, df, dg, dh, di, dj, dk, dl, dm, bc, aB, gs, gt, gu, bd, be int32
	var gv, gw, gx, gy, dn, ab, t, do, bf, gz, gA, gB, gC, dp, aC, dq int32
	var dr, gD, ds, aD, gE, aE, aF, dt, aj, du, dv, ak, bg, gF, bh, bi int32
	var gG, dw, dx, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, bj, bk, dy, dz, dA, bl, bm, gP, u, gQ, j, gR, bn, bo float64
	var dB, dC, dD, bp, bq, gS, k, br, gT, ac, bs, bt, bu, d, dE, gU float64
	var ad, gV, gW, gX, aG, aH, gY, aI, v, dF, dG, bv, gZ, dH, dI, aJ float64
	var g0, aK, w, g1, al, g2 float64
	f = 0
	fc = m.G0
	b = fc - 1296
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	gN = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(gN)
	e = g + h
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(fd) < 3 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fe) < 3 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+ff)+16))
	if x == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(x) {
		goto Y
	}
	bk = base.F64_reinterpret_i64(x)
Z:
	dy = float64(0)
	if base.F64_gt(bk, dy)|base.F64_lt(bk, dy) == 1 {
		goto D
	}
c:
	bm = float64(0)
	aM = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		goto aa
	}
	z = aM
	R = Q
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = u
	if uint32(R) < 4 {
		j = bm
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fm) < 4 {
		j = bm
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+fn)+24))
	if N == 0 {
		j = bm
		goto e
	}
	if 18444492273895866367 < uint64(N) {
		goto ab
	}
	j = base.F64_reinterpret_i64(N)
e:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cs = base.I32_trunc_sat_f64_s(j)
ac:
	switch cs {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	Fn798(m, b+1152, b+80)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ft) < 3 {
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fu) < 3 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int64)(unsafe.Add(a, uint32(g+fv)+16))
	if B == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(B) {
		goto af
	}
	bo = base.F64_reinterpret_i64(B)
ag:
	dB = float64(0)
	if base.F64_gt(bo, dB)|base.F64_lt(bo, dB) == 1 {
		goto F
	}
f:
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ch
	ci = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	Fn2059(m, h, 2, b+48)
	a = m.M
	cj = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	Fn662(m, b+1280, b+32, b+16, 344506837)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cl
	cm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	Fn2059(m, h, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	*(*float64)(unsafe.Add(a, uint32(l0))) = g2
b:
	m.G0 = b + 1296
	return
D:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
ah:
	if am == 0 {
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	aR = b + 768
	aL = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if aL != 1 {
		goto ai
	}
	dz = *(*float64)(unsafe.Add(a, uint32(aR)))
	dA = float64(0)
	aq = base.F64_gt(dz, dA) | base.F64_lt(dz, dA)
v:
	if aq == 0 {
		goto c
	}
	goto D
Y:
	if x&4398046511104 == 0 {
		goto aj
	}
	cn = b + 1280
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bj = gO
	am = dJ
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	if 1 < uint64(am+-1) {
		goto ah
	}
	bk = bj
	goto Z
aj:
	bj = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	am = int64(uint64(x)>>43) & 255
	goto ak
ai:
	bl = *(*float64)(unsafe.Add(a, uint32(aR)))
	if aL&-129 == 67 {
		fg = 0
		fh = *(*int32)(unsafe.Add(a, _consts[0]))
		fi = *(*int32)(unsafe.Add(a, uint32(fh+base.I32_trunc_sat_f64_u(bl))))
		aq = base.B2i32(fi != fg)
		goto v
	}
	if aL == 4 {
		aq = base.F64_ne(bl, float64(0))
		goto v
	}
	aq = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto v
aa:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fj == 0 {
		z = aM
		R = Q
		u = float64(0)
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int64)(unsafe.Add(a, uint32(g+fk)))
	if base.B2i32(y == 0) != 0 {
		z = aM
		R = Q
		u = float64(0)
		goto d
	}
	if !(18444492273895866367 < uint64(y)) {
		z = 1
		R = Q
		u = base.F64_reinterpret_i64(y)
		goto d
	}
	if y&4398046511104 != 0 {
		co = b + 1280
		*(*int64)(unsafe.Add(a, uint32(co)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		fl = *(*int32)(unsafe.Add(a, uint32(e)))
		dM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
		gP = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		z = dM
		R = fl
		u = gP
		goto d
	}
	z = int64(uint64(y)>>43) & 255
	R = Q
	u = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto d
ab:
	if N&4398046511104 != 0 {
		cp = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		gQ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		j = gQ
		goto e
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto e
E:
	if base.F64_lt(j, float64(0)) != 0 {
		goto al
	}
	cq = 2147483647
am:
	if base.F64_ne(j, j) != 0 {
		goto an
	}
	cr = cq
ao:
	cs = cr
	goto ac
al:
	cq = -2147483648
	goto am
an:
	cr = 0
	goto ao
ad:
	K = base.I32_wrap_i64(z)
	if K != 38 {
		goto ap
	}
	bF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bF
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	Fn2059(m, h, 2, b+256)
	a = m.M
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dW
	fz = Fn1924(m, b+240, b+224, 0)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		goto aq
	}
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
ae:
	bx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	Fn2059(m, h, 2, b+128)
	a = m.M
	ct = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ct)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	Fn703(m, b+1200, b+112)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aS = g + ct
	fp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(fp) < 3 {
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if 2 < uint32(fq) {
		goto as
	}
ar:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bA
o:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	Fn2059(m, h, 2, b+96)
	a = m.M
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
a:
	return
as:
	fr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+fr)+16))
	if A == 0 {
		bB = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bB
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bB
		goto o
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = A
		goto o
	}
	if A&4398046511104 != 0 {
		cu = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto o
F:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto b
at:
	if an == 0 {
		goto f
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	aT = b + 64
	aN = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if aN != 1 {
		goto au
	}
	dC = *(*float64)(unsafe.Add(a, uint32(aT)))
	dD = float64(0)
	ar = base.F64_gt(dC, dD) | base.F64_lt(dC, dD)
w:
	if ar == 0 {
		goto f
	}
	goto F
af:
	if B&4398046511104 == 0 {
		goto av
	}
	cv = b + 1280
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bn = gR
	an = dS
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	if 1 < uint64(an+-1) {
		goto at
	}
	bo = bn
	goto ag
av:
	bn = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	an = int64(uint64(B)>>43) & 255
	goto aw
au:
	bp = *(*float64)(unsafe.Add(a, uint32(aT)))
	if aN&-129 == 67 {
		fw = 0
		fx = *(*int32)(unsafe.Add(a, _consts[0]))
		fy = *(*int32)(unsafe.Add(a, uint32(fx+base.I32_trunc_sat_f64_u(bp))))
		ar = base.B2i32(fy != fw)
		goto w
	}
	if aN == 4 {
		ar = base.F64_ne(bp, float64(0))
		goto w
	}
	ar = base.B2i32(base.I32_trunc_sat_f64_u(bp) != 0)
	goto w
ap:
	bq = float64(0)
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(fF) < 2 {
		k = bq
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fG) < 2 {
		k = bq
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int64)(unsafe.Add(a, uint32(g+fH)+8))
	if O == 0 {
		k = bq
		goto g
	}
	if 18444492273895866367 < uint64(O) {
		goto ax
	}
	k = base.F64_reinterpret_i64(O)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto G
	}
	c = base.I32_trunc_sat_f64_s(k)
ay:
	if 1 < uint32(K+-11) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	cz = g + base.I32_trunc_sat_f64_u(u)
	S = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(S)
	br = float64(0)
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(fI) < 8 {
		ac = br
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fJ) < 8 {
		ac = br
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int64)(unsafe.Add(a, uint32(g+fK)+56))
	if P == 0 {
		ac = br
		goto h
	}
	if 18444492273895866367 < uint64(P) {
		goto aA
	}
	ac = base.F64_reinterpret_i64(P)
h:
	if S == base.I32_trunc_sat_f64_u(ac) {
		T = c
		goto aB
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d6
	l = b + 1168
	cB = 7
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = cC + h
	fL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(fL) <= uint32(cB) {
		goto aC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(cB) < uint32(fM) {
		goto aD
	}
aC:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(l))) = bL
p:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ea
	fO = Fn1127(m, b+528, b+512, c)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ec
	Fn2059(m, h, 7, b+496)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ee
	T = fO
aB:
	bs = base.F64_convert_i32_s(T)
	cD = g + S
	fQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	bt = base.F64_convert_i32_u(fQ)
	if base.F64_lt(bs, bt) == 0 {
		i = T
		d = bs
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = g + fR
	ef = *(*int64)(unsafe.Add(a, uint32(cE+T<<3)))
	if ef != -1 {
		i = T
		d = bs
		goto x
	}
	aW = T
aE:
	cF = aW + 1
	if cF < aW {
		goto aF
	}
	U = cF
aG:
	bu = base.F64_convert_i32_s(U)
	if base.F64_lt(bu, bt) == 0 {
		i = U
		d = bu
		goto x
	}
	eg = *(*int64)(unsafe.Add(a, uint32(cE+U<<3)))
	if eg == -1 {
		aW = U
		goto aE
	}
	i = U
	d = bu
x:
	if base.F64_ge(d, bt) == 0 {
		goto aH
	}
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bN
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	Fn2059(m, h, 2, b+480)
	a = m.M
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
aq:
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bI
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	Fn2059(m, h, 2, b+208)
	a = m.M
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ap
	Fn1925(m, b+1280, b+192)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	fC = Fn1926(m, b+176)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC != 0 {
		goto aI
	}
	aU = b + 1280
aJ:
	d3 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d4
	goto b
aI:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bJ
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	bK = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn662(m, b+1264, b+160, b+144, 344506837)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aU = b + 1264
	goto aJ
ax:
	if O&4398046511104 != 0 {
		cw = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		gS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		k = gS
		goto g
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto g
G:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aK
	}
	cx = 2147483647
aL:
	if base.F64_ne(k, k) != 0 {
		goto aM
	}
	cy = cx
aN:
	c = cy
	goto ay
aK:
	cx = -2147483648
	goto aL
aM:
	cy = 0
	goto aN
az:
	if 11 < uint32(K+-80) {
		goto aO
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eL
	cZ = b + 752
	gk = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = *(*float64)(unsafe.Add(a, uint32(cZ)))
	au = c0 + base.I32_trunc_sat_f64_u(gX)
	gl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c0+(gl-av)+-4)))
	if gk <= aw {
		goto aP
	}
	ax = -1
y:
	if ax <= -1 {
		goto aQ
	}
aO:
	c6 = base.I32_trunc_sat_f64_u(u)
	L = g + c6
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if c7 != -1 {
		bb = c7
		goto aR
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eN
	c8 = b + 736
	aH = float64(0)
	gn = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = *(*float64)(unsafe.Add(a, uint32(c8)))
	ay = c9 + base.I32_trunc_sat_f64_u(gY)
	gp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c9+(gp-az)+-4)))
	if aA < gn {
		v = aH
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if -1 < da {
		ba = da
		goto H
	}
	eO = *(*int64)(unsafe.Add(a, uint32(c8)+8))
	ah = base.I32_wrap_i64(eO)
	if 83 <= ah {
		goto aS
	}
	ai = 1
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if -1 < a8 {
		goto aT
	}
	if aA < az {
		v = aH
		goto q
	}
	aI = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aA-az), base.F64_convert_i32_u(ai)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto I
	}
	a9 = base.I32_trunc_sat_f64_s(aI)
aU:
	if a9 < 0 {
		v = aH
		goto q
	}
	ba = a9
H:
	v = base.F64_convert_i32_u(ba)
q:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto J
	}
	dd = base.I32_trunc_sat_f64_s(v)
aV:
	bb = dd
aR:
	if c < bb {
		goto aW
	}
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b7
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b7
	Fn2059(m, h, 2, b+720)
	a = m.M
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto b
aA:
	if P&4398046511104 != 0 {
		cA = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		gT = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		ac = gT
		goto h
	}
	ac = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto h
aD:
	fN = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cC+fN+56)))
	if C == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bM
		*(*int64)(unsafe.Add(a, uint32(l))) = bM
		goto p
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = C
		goto p
	}
	if C&4398046511104 != 0 {
		Fn1964(m, l, C)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto p
aF:
	U = 2147483647
	goto aG
aH:
	cG = 1
	dE = base.F64_convert_i32_s(i + cG)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dE
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	eh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	Fn2059(m, h, cG, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dE
	if K != 11 {
		goto aX
	}
	if -1 < i {
		V = i
		goto aY
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto aZ
	}
	cH = 0
a0:
	V = cH
aY:
	if 2147483646 < uint32(V) {
		goto K
	}
	if base.F64_ne(d, base.F64_convert_i32_u(V)) != 0 {
		goto K
	}
	n = b + 1280
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = cI + S
	fS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(fS) <= uint32(V) {
		goto a1
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if uint32(V) < uint32(fT) {
		goto a2
	}
a1:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(n))) = bQ
i:
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	el = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	*(*float64)(unsafe.Add(a, uint32(l0))) = gU
	goto b
aX:
	o = b + 1280
	cJ = 6
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = cK + h
	fW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(fW) <= uint32(cJ) {
		goto a3
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(cJ) < uint32(fX) {
		goto a4
	}
a3:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(o))) = bT
r:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aZ = base.I32_trunc_sat_f64_s(ad)
a5:
	if aZ != 1 {
		goto a6
	}
	if -1 < i {
		W = i
		goto a7
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto a8
	}
	cN = 0
a9:
	W = cN
a7:
	if 2147483646 < uint32(W) {
		goto M
	}
	if base.F64_ne(d, base.F64_convert_i32_u(W)) != 0 {
		goto M
	}
	p = b + 1280
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = cO + S
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(fZ) <= uint32(W) {
		goto ba
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(W) < uint32(f0) {
		goto bb
	}
ba:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(p))) = bV
j:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	*(*float64)(unsafe.Add(a, uint32(l0))) = gV
	goto b
aZ:
	cH = -1
	goto a0
K:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bS
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	ek = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ek
	Fn647(m, b+1280, b+288, b+272)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto i
a2:
	fU = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cI+fU+V<<3)))
	if D == 0 {
		bR = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bR
		*(*int64)(unsafe.Add(a, uint32(n))) = bR
		goto i
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = D
		goto i
	}
	if D&4398046511104 != 0 {
		Fn1964(m, n, D)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto i
a4:
	fY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cK+fY+48)))
	if E == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bU
		*(*int64)(unsafe.Add(a, uint32(o))) = bU
		goto r
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = E
		goto r
	}
	if E&4398046511104 != 0 {
		Fn1964(m, o, E)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto r
L:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bc
	}
	cL = 2147483647
bd:
	if base.F64_ne(ad, ad) != 0 {
		goto be
	}
	cM = cL
bf:
	aZ = cM
	goto a5
bc:
	cL = -2147483648
	goto bd
be:
	cM = 0
	goto bf
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(a1)
	if aZ != 2 {
		goto bg
	}
	if -1 < i {
		X = i
		goto bh
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bi
	}
	cP = 0
bj:
	X = cP
bh:
	if 2147483646 < uint32(X) {
		goto N
	}
	if base.F64_ne(d, base.F64_convert_i32_u(X)) != 0 {
		goto N
	}
	q = b + 1280
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = cQ + a1
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(f3) <= uint32(X) {
		goto bk
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(X) < uint32(f4) {
		goto bl
	}
bk:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(q))) = bY
k:
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*float64)(unsafe.Add(a, uint32(l0))) = gW
	goto b
a8:
	cN = -1
	goto a9
M:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bX
	em = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	eo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eo
	Fn647(m, b+1280, b+320, b+304)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto j
bb:
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cO+f1+W<<3)))
	if F == 0 {
		bW = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bW
		*(*int64)(unsafe.Add(a, uint32(p))) = bW
		goto j
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = F
		goto j
	}
	if F&4398046511104 != 0 {
		Fn1964(m, p, F)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto j
bg:
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[3]))))
	a3 = cR * 12
	as = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	if uint32(f7) <= uint32(as) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))) = as + cS
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	f9 = 72
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(as)>>4)))) = uint8(f9)
	Y = as
bn:
	gb = 0
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cT + Y
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	cU = Y + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	base.MemoryFill(m, cT+cU, int32(0), int32(32))
	if -1 < i {
		Z = i
		goto bo
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bp
	}
	cV = 0
bq:
	Z = cV
bo:
	if 2147483646 < uint32(Z) {
		goto O
	}
	if base.F64_ne(d, base.F64_convert_i32_u(Z)) != 0 {
		goto O
	}
	r = b + 1184
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = cW + S
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(gc) <= uint32(Z) {
		goto br
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(Z) < uint32(gd) {
		goto bs
	}
br:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(r))) = b1
l:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ey
	Fn2059(m, Y, 0, b+416)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eA
	if -1 < i {
		aa = i
		goto bt
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bu
	}
	cX = 0
bv:
	aa = cX
bt:
	if 2147483646 < uint32(aa) {
		goto P
	}
	if base.F64_ne(d, base.F64_convert_i32_u(aa)) != 0 {
		goto P
	}
	s = b + 1280
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = cY + a1
	gg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(gg) <= uint32(aa) {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(aa) < uint32(gh) {
		goto bx
	}
bw:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(s))) = b4
s:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eC
by:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eJ
	Fn2059(m, Y, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Y)
	goto b
bi:
	cP = -1
	goto bj
N:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	es = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	Fn647(m, b+1280, b+352, b+336)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto k
bl:
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cQ+f5+X<<3)))
	if G == 0 {
		bZ = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bZ
		*(*int64)(unsafe.Add(a, uint32(q))) = bZ
		goto k
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = G
		goto k
	}
	if G&4398046511104 != 0 {
		Fn1964(m, q, G)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto k
bm:
	ga = Fn1985(m, cS, 72)
	a = m.M
	Y = ga
	goto bn
bp:
	cV = -1
	goto bq
O:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b3
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	ew = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ew
	Fn647(m, b+1184, b+448, b+432)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto l
bs:
	ge = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cW+ge+Z<<3)))
	if H == 0 {
		b2 = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = b2
		*(*int64)(unsafe.Add(a, uint32(r))) = b2
		goto l
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = H
		goto l
	}
	if H&4398046511104 != 0 {
		Fn1964(m, r, H)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto l
bu:
	cX = -1
	goto bv
P:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	eF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eF
	Fn647(m, b+1280, b+400, b+384)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eH
	goto by
bx:
	gi = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	I = *(*int64)(unsafe.Add(a, uint32(cY+gi+aa<<3)))
	if I == 0 {
		b5 = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = b5
		*(*int64)(unsafe.Add(a, uint32(s))) = b5
		goto s
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = I
		goto s
	}
	if I&4398046511104 != 0 {
		Fn1964(m, s, I)
		a = m.M
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto s
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	goto b
Q:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ae = e8
	al = g1
	goto m
t:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(c)
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cg
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e7
	Fn688(m, b+1280, b+576, b+560)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto Q
aQ:
	Fn1983(m, 42, 4408)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if -1 < c1 {
		a7 = c1
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if 83 <= af {
		goto bz
	}
	ag = 1
B:
	c4 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if c4 < a6 {
		goto bA
	}
	if aw < av {
		a7 = c4
		goto A
	}
	aG = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aw-av), base.F64_convert_i32_u(ag)))
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto R
	}
	ax = base.I32_trunc_sat_f64_s(aG)
	goto y
A:
	ax = a7
	goto y
bz:
	if !(85 <= uint32(af)) {
		ag = 2
		goto B
	}
	if !(87 <= uint32(af)) {
		ag = 4
		goto B
	}
	if af == 90 {
		goto bB
	}
	c2 = 8
bC:
	if af == 89 {
		goto bD
	}
	c3 = c2
bE:
	ag = c3
	goto B
bB:
	c2 = 4
	goto bC
bD:
	c3 = 2
	goto bE
bA:
	if aw < a6*ag+av {
		goto bF
	}
	c5 = a6
bG:
	a7 = c5
	goto A
R:
	gm = Fn1972(m, aG)
	a = m.M
	ax = gm
	goto y
bF:
	c5 = -1
	goto bG
aS:
	if !(85 <= uint32(ah)) {
		ai = 2
		goto z
	}
	if !(87 <= uint32(ah)) {
		ai = 4
		goto z
	}
	if ah == 90 {
		goto bH
	}
	db = 8
bI:
	if ah == 89 {
		goto bJ
	}
	dc = db
bK:
	ai = dc
	goto z
bH:
	db = 4
	goto bI
bJ:
	dc = 2
	goto bK
I:
	gq = Fn1972(m, aI)
	a = m.M
	a9 = gq
	goto aU
aT:
	if a8*ai+az <= aA {
		ba = a8
		goto H
	}
	v = aH
	goto q
J:
	gr = Fn1972(m, v)
	a = m.M
	dd = gr
	goto aV
aW:
	de = 1
	df = c + de
	dF = base.F64_convert_i32_s(df)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dF
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	eP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eP
	Fn2059(m, h, de, b+704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dF
	if K != 67 {
		goto S
	}
	if bb <= df {
		goto S
	}
	dg = L + c<<1
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+4)))
	if dh&64512 != 55296 {
		goto t
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+6)))
	if di&-1024&65535 != 56320 {
		goto t
	}
	dG = base.F64_convert_i32_s(c + 2)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dG
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	dj = 1
	Fn2059(m, h, dj, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dG
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	dl = 67
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<(uint(dj)%32))+uint32(_consts[3]))))
	bc = dk * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4])))
	gs = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	if uint32(gs) <= uint32(aB) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[4]))) = aB + dm
	gt = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(aB)>>4)))) = uint8(dl)
	bd = aB
bM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	be = g + bd
	*(*uint16)(unsafe.Add(a, uint32(be)+6)) = uint16(di)
	*(*uint16)(unsafe.Add(a, uint32(be)+4)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(be))) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bd)
	goto b
S:
	switch K + -67 {
	case 0:
		goto t
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bN
	case 5:
		goto bO
	case 14:
		goto bP
	default:
	}
	if K == 195 {
		goto t
	}
bN:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(c)
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cf
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e4
	Fn647(m, b+1280, b+608, b+592)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto Q
bL:
	gu = Fn1985(m, dm, dl)
	a = m.M
	bd = gu
	goto bM
bP:
	dH = base.F64_convert_i32_s(c)
	if -1 < c {
		aC = c
		goto bQ
	}
	if base.F64_gt(dH, float64(0)) != 0 {
		goto bR
	}
	dp = 0
bS:
	aC = dp
bQ:
	dI = float64(0)
	ce = 0
	if base.F64_ne(dH, base.F64_convert_i32_u(aC)) != 0 {
		ae = ce
		al = dI
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if dq != -1 {
		dx = dq
		goto bT
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e0
	dr = b + 688
	aJ = float64(0)
	gD = 0
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	g0 = *(*float64)(unsafe.Add(a, uint32(dr)))
	aD = ds + base.I32_trunc_sat_f64_u(g0)
	gE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ds+(gE-aE)+-4)))
	if aF < gD {
		w = aJ
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if -1 < dt {
		bi = dt
		goto T
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(dr)+8))
	aj = base.I32_wrap_i64(e1)
	if 83 <= aj {
		goto bU
	}
	ak = 1
C:
	bg = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if -1 < bg {
		goto bV
	}
	if aF < aE {
		w = aJ
		goto u
	}
	aK = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aF-aE), base.F64_convert_i32_u(ak)))
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto U
	}
	bh = base.I32_trunc_sat_f64_s(aK)
bW:
	if bh < 0 {
		w = aJ
		goto u
	}
	bi = bh
T:
	w = base.F64_convert_i32_u(bi)
u:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto V
	}
	dw = base.I32_trunc_sat_f64_s(w)
bX:
	dx = dw
bT:
	if uint32(dx) <= uint32(aC) {
		ae = ce
		al = dI
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(g+gH+aC)+4)))
	ae = 1
	al = base.F64_convert_i32_u(gI)
	goto m
bO:
	gv = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(gv) <= uint32(c) {
		goto W
	}
	gw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(gw) <= uint32(c) {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eR = *(*int64)(unsafe.Add(a, uint32(g+gx+c<<3)))
	if eR != 0 {
		goto bY
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(c)
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	eU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eU
	Fn647(m, l0, b+640, b+624)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
bY:
	bv = base.F64_convert_i32_s(c)
	if -1 < c {
		ab = c
		goto bZ
	}
	if base.F64_gt(bv, float64(0)) != 0 {
		goto b0
	}
	dn = 0
b1:
	ab = dn
bZ:
	if 2147483646 < uint32(ab) {
		goto X
	}
	if base.F64_ne(bv, base.F64_convert_i32_u(ab)) != 0 {
		goto X
	}
	t = b + 1184
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = do + c6
	gz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(gz) <= uint32(ab) {
		goto b2
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(ab) < uint32(gA) {
		goto b3
	}
b2:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(t))) = cb
n:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ae = eY
	al = gZ
	goto m
b0:
	dn = -1
	goto b1
X:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bv
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cd
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	eX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eX
	Fn647(m, b+1184, b+672, b+656)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto n
b3:
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	J = *(*int64)(unsafe.Add(a, uint32(do+gB+ab<<3)))
	if J == 0 {
		cc = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = cc
		*(*int64)(unsafe.Add(a, uint32(t))) = cc
		goto n
	}
	if !(18444492273895866367 < uint64(J)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = J
		goto n
	}
	if J&4398046511104 != 0 {
		Fn1964(m, t, J)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto n
bR:
	dp = -1
	goto bS
bU:
	if !(85 <= uint32(aj)) {
		ak = 2
		goto C
	}
	if !(87 <= uint32(aj)) {
		ak = 4
		goto C
	}
	if aj == 90 {
		goto b4
	}
	du = 8
b5:
	if aj == 89 {
		goto b6
	}
	dv = du
b7:
	ak = dv
	goto C
b4:
	du = 4
	goto b5
b6:
	dv = 2
	goto b7
U:
	gF = Fn1972(m, aK)
	a = m.M
	bh = gF
	goto bW
bV:
	if bg*ak+aE <= aF {
		bi = bg
		goto T
	}
	w = aJ
	goto u
V:
	gG = Fn1972(m, w)
	a = m.M
	dw = gG
	goto bX
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, b, h, i, j, c, k, f int32
	_ = g
	g = 0
	d = 6
	e = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(h) <= uint32(b) {
		j = Fn1985(m, e, d)
		a = m.M
		c = j
	} else {
		*(*int32)(unsafe.Add(a, _consts[4])) = b + e
		i = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(b)>>4)))) = uint8(d)
		c = b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	return c
}

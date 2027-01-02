package p99

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p98"
	"math"
	"unsafe"
)

func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eq, b, er, es, c, e, et, eu, aZ, a0, ev, aj, a1, k, ew, a2 int32
	var ex, ey, a3, s, ez, t, ak, eA, a4, a5, a6, eB, u, eC, v, eD int32
	var w, al, eE, a7, a8, a9, eF, am, eG, eH, eI, l, x, eJ, f, ba int32
	var eK, eL, eM, eN, eO, eP, eQ, bb, y, eR, z, an, eS, bc, bd, be int32
	var eT, eU, eV, eW, A, eX, eY, ao, eZ, e0, bf, B, e1, C, ap, e2 int32
	var bg, bh, bi, e3, n, D, e4, g, bj, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, E, ff, F, aq, fg, bk, bl, bm, fh, fi, bn, G, fj int32
	var H, ar, fk, bo, bp, bq, fl, fm, fn, fo, fp, fq, fr, br, I, fs int32
	var J, as, ft, bs, bt, bu, fu, fv, bv, K, fw, L, at, fx, bw, bx int32
	var by, fy, fz, fA, fB, fC, fD, fE, bz, N, fF, O, au, fG, bA, bB int32
	var bC, fH, fI, fJ, fK, bD, av, fL, fM, i, bE, P, fN, Q, aw, fO int32
	var bF, bG, bH, fP, fQ, bI, R, fR, S, ax, fS, bJ, bK, bL, fT, fU int32
	var fV, fW, fX, fY, fZ, bM, T, f0, U, ay, f1, bN, bO, bP, f2, f3 int32
	var f4, f5, bQ, V, f6, W, az, f7, bR, bS, bT, f8, bU, bV, X, f9 int32
	var Y, aA, ga, bW, bX, bY, gb, gc, bZ, gd, b0, ge, gf, b1, b2, Z int32
	var gg, aa, aB, gh, b3, b4, b5, gi, gj, gk, gl, b6, ab, gm, ac, aC int32
	var gn, b7, b8, b9, gp, ca, cb, ad, gq, ae, aD, gr, cc, cd, ce, gs int32
	var gt, cf, gu, cg, gv, gw, ch, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var d, gG, gH, ci, gI, gJ, gK, cj, gL, gM, ck, gN, gO, cl, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, cm, cn, gY, gZ, g0, g1, co, cp, cq int64
	var cr, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, cs, hd, he, hf int64
	var hg, hh, hi, hj, hk, ct, cu, cv, cw, hl, aE, cx, cy, cz, cA, hm int64
	var aF, cB, cC, hn, ho, hp, hq, hr, hs, ht, cD, cE, hu, hv, af, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cF, cG, hK int64
	var hL, hM, hN, cH, cI, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, cJ, h3, h4, h5, h6, h7, h8, h9, ia, cK, cL, cM int64
	var cN, ib, aG, cO, cP, cQ, cR, ic, aH, cS, cT, id, ie, ig, ih, ii int64
	var ag, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, cU, cV, iD, iE, iF, iG, cW, cX, aI, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, cY, cZ, i0, i1, i2, i3, c0, c1, aJ, i4, i5, i6, i7, i8, c2 int64
	var c3, i9, ja, c4, c5, jb, jc, jd, je, jf, jg, jh, ji, c6, c7, c8 int64
	var c9, jj, jk, da, db, dc, dd, jl, jm, jn, jo, jp, jq, jr, js, jt int64
	var ju, jv, jw, de, df, jx, jy, jz, jA, dg, dh, aK, jB, jC, jD, jE int64
	var jF, di, dj, jG, jH, dk, dl, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int64
	var dm, dn, jR, jS, do, dp, ah, dq, dr, jT, jU, jV, jW, jX, jY, aL int64
	var jZ, j0, j1, j2, j3, j4, j5, ds, dt, j6, j7, j8, j9, du, dv, ka int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq int64
	var dw, dx, kr, ks, dy, dz, ai, dA, dB, kt, ku, kv, kw, kx, ky, aM int64
	var kz, kA, kB, kC, kD, kE, kF, dC, dD, kG, kH, kI, kJ, dE, dF, kK int64
	var kL, dG, dH, kM, kN, dI, dJ, kO, kP, aN, kQ, kR, kS, kT, kU, aO int64
	var kV, kW, kX, kY, kZ, k0, k1, aP, k2, k3, k4, k5, k6, aQ, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, lh, dK, j, dL, dM, dN, dO, li int64
	var lj int64
	var h, lk, ll, dP, dQ, dR, dS, dT, lm, ln, lo, lp, lq, lr, ls, dU float64
	var dV, o, p, lt, lu, lv, lw, lx, ly, lz, dW, dX, q, r, lA, lB float64
	var lC, aR, dY, lD, lE, dZ, d0, aS, d1, lF, lG, aT, d2, lH, lI, d3 float64
	var d4, aU, d5, lJ, lK, d6, d7, lL, lM, aV, d8, lN, lO, d9, ea, aW float64
	var eb, lP, lQ, lR, ec, ed, lS, lT, lU, lV, aX, ee, lW, lX, lY, ef float64
	var eg, lZ, l6, l7, l8, aY, eh, ei, ej, ek, el, em, en, eo, ep float64
	eq = m.G0
	b = eq - 4720
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(er-(b+2672)) < 131073 {
		goto t
	}
	Fn8678(m, b+2672)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
t:
	d = 0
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
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	lk = *(*float64)(unsafe.Add(a, uint32(e)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ci
	gI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ci
	Fn9164(m, b+2416, b+2096, b+2080)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_eq(ll, float64(0)) != 0 {
		goto ae
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cj+-1) {
		goto af
	}
	dP = *(*float64)(unsafe.Add(a, uint32(l5)))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto u
	}
d:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ck+-1) {
		goto ag
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l5)))
	dS = float64(0)
	aj = base.F64_gt(dR, dS) | base.F64_lt(dR, dS)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	dT = base.F64_convert_i32_s(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = dT
	a1 = 2
	Fn9120(m, b+2640, a1)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	k = c + base.I32_trunc_sat_f64_u(lm)
	ew = 514
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ew)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = dT
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if a2 != 0 {
		goto ah
	}
	ex = Fn10115(m, 468664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(ex)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cl
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gR
	Fn9394(m, b+2416, b+2032, 2287896, b+2016)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
ai:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gT
aj:
	a3 = 0
	ln = *(*float64)(unsafe.Add(a, uint32(l3)))
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gU == 7 {
		goto ak
	}
	s = a3
al:
	if s == 0 {
		t = a3
		goto am
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ez
am:
	if t == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[3])))
	if int32(uint32(ak)>>16) != t {
		goto w
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	a4 = c + eA
	a5 = ak & 65535
	a6 = a5 << 3
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gV
	lo = *(*float64)(unsafe.Add(a, uint32(a4+a6+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lo
an:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cm
	u = 0
	eC = Fn10129(m, b+1984, u, u)
	a = m.M
	if eC == u {
		goto ao
	}
	lp = *(*float64)(unsafe.Add(a, uint32(l3)))
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gY == 7 {
		goto ap
	}
	v = 0
aq:
	if v == 0 {
		w = u
		goto ar
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = eD
ar:
	if w == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[4])))
	if int32(uint32(al)>>16) != w {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	a7 = c + eE
	a8 = al & 65535
	a9 = a8 << 3
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gZ
	lq = *(*float64)(unsafe.Add(a, uint32(a7+a9+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lq
as:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = co
	am = 0
	eG = Fn10129(m, b+1952, am, am)
	a = m.M
	if eG == am {
		goto at
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eH == 0 {
		goto au
	}
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cq
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g3
	Fn10004(m, l0, b+1936, b+1920)
	a = m.M
b:
	m.G0 = b + 4720
	return
a:
	return
e:
	Fn10017(m, 42, 243456)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dK
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j
	dL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dL
	dM = 4691794648920752128
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dM
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j
	dO = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9125(m, b+2384, b+64, b+48, b+32, b+16)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b))) = lj
	Fn10015(m, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a0 = base.B2i32(uint32(aZ&-5) < 3) | base.B2i32(aZ&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(a0)
	if a0 == 0 {
		goto aj
	}
	goto d
af:
	if cj == 0 {
		goto d
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gM
	eu = Fn10003(m, b+2064)
	a = m.M
	if eu == 0 {
		goto d
	}
	goto u
ag:
	if base.B2i32(ck == 0) != 0 {
		aj = 0
		goto v
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gO
	ev = Fn10003(m, b+2048)
	a = m.M
	aj = ev
	goto v
ah:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(a2)
	goto ai
ak:
	s = base.I32_trunc_sat_f64_u(ln)
	goto al
w:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gX
	Fn9162(m, b+2416, b+2000, 131160, 4221456)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto an
ao:
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hJ
	Fn10157(m, b+2416, b+1632, 131160, 4223904)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cF
	A = 0
	eX = Fn10129(m, b+1616, A, A)
	a = m.M
	if eX == A {
		goto av
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hL
	Fn10157(m, b+2608, b+1600, 3152, 4223976)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hN
	ao = 0
	eZ = Fn10129(m, b+1584, ao, ao)
	a = m.M
	if eZ == ao {
		goto aw
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e0 == 0 {
		goto ax
	}
	cH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cH
	cI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cH
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hP
	Fn10004(m, l0, b+1568, b+1552)
	a = m.M
	goto b
ap:
	v = base.I32_trunc_sat_f64_u(lp)
	goto aq
x:
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g1
	Fn9162(m, b+2416, b+1968, 3152, 4221528)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g4
	lr = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = lr
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g6
	Fn10157(m, b+2592, b+1904, 3152, 4223544)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g8
	l = b + 2272
	x = b + 1888
	eJ = m.G0
	f = eJ - 48
	m.G0 = f
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ba == 6 {
		goto ay
	}
	if ba != 33 {
		goto az
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ha
	Fn8721(m, f+32, f+16)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = hc
	Fn8779(m, l, f)
	a = m.M
y:
	m.G0 = f + 48
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(cs+-1) {
		goto aA
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto z
	}
	goto e
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	ls = *(*float64)(unsafe.Add(a, uint32(x)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+base.I32_trunc_sat_f64_u(ls))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(eM)>>4) & 1)
	goto y
az:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto y
z:
	Fn9120(m, b+2576, 8)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hg
	Fn10157(m, b+2560, b+1856, 376, 4223616)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hk
	Fn9306(m, b+2416, b+1840, b+1824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	cu = ct + -1
	if 3 < uint64(cu) {
		goto g
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aB
	}
	cv = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cv) {
		goto aC
	}
	cw = cv
aD:
	aE = cw
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aE
	p = *(*float64)(unsafe.Add(a, uint32(l5)))
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto h
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aE
	}
	cz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cz) {
		goto aF
	}
	cA = cz
aG:
	aF = cA
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aF
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cC
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cC
	Fn9895(m, b+2624, b+1808, b+1792, b+1776, 2, b+2256)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hp
	lt = *(*float64)(unsafe.Add(a, uint32(e)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = lt
	bb = 0
	lu = *(*float64)(unsafe.Add(a, uint32(l3)))
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hq == 7 {
		goto aH
	}
	y = bb
aI:
	if y == 0 {
		z = bb
		goto aJ
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = eR
aJ:
	if z == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[6])))
	if int32(uint32(an)>>16) != z {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bc = c + eS
	bd = an & 65535
	be = bd << 3
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hr
	lv = *(*float64)(unsafe.Add(a, uint32(bc+be+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lv
aK:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cE
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hv
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = af
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cD
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hz
	Fn9933(m, b+2416, b+1744, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hB
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eV == 0 {
		goto aL
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hF
	Fn10004(m, l0, b+1664, b+1648)
	a = m.M
	goto b
aA:
	if cs == 0 {
		goto e
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = he
	eN = Fn10003(m, b+1872)
	a = m.M
	if eN == 0 {
		goto e
	}
	goto z
g:
	aE = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
aB:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
aM:
	hl = Fn9997(m, o)
	a = m.M
	aE = hl
	goto A
aC:
	cw = 9221120237041090560
	goto aD
h:
	aF = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto B
aE:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto h
	}
aN:
	hm = Fn9997(m, p)
	a = m.M
	aF = hm
	goto B
aF:
	cA = 9221120237041090560
	goto aG
aH:
	y = base.I32_trunc_sat_f64_u(lu)
	goto aI
C:
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ht
	Fn9162(m, b+2416, b+1760, 3152, 4223832)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto aK
aL:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	goto b
av:
	lB = *(*float64)(unsafe.Add(a, uint32(l3)))
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iz == 7 {
		goto aO
	}
	E = 0
aP:
	if E == 0 {
		F = A
		goto aQ
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = ff
aQ:
	if F == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[7])))
	if int32(uint32(aq)>>16) != F {
		goto D
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bk = c + fg
	bl = aq & 65535
	bm = bl << 3
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iA
	lC = *(*float64)(unsafe.Add(a, uint32(bk+bm+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lC
aR:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cU
	fi = Fn10129(m, b+1248, 127448, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	aR = base.F64_convert_i32_s(fi)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aR
	dY = float64(0)
	if base.F64_gt(aR, dY)|base.F64_lt(aR, dY) != 0 {
		goto aS
	}
	bn = 0
	lD = *(*float64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iD == 7 {
		goto aT
	}
	G = bn
aU:
	if G == 0 {
		H = bn
		goto aV
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = fj
aV:
	if H == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[8])))
	if int32(uint32(ar)>>16) != H {
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bo = c + fk
	bp = ar & 65535
	bq = bp << 3
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iE
	lE = *(*float64)(unsafe.Add(a, uint32(bo+bq+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lE
aW:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	fm = Fn10129(m, b+1216, 127432, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_s(fm)
aS:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aI
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iH
	if 1 < uint64(aI+-1) {
		goto aX
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) == 1 {
		goto F
	}
i:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iV
	br = 0
	lF = *(*float64)(unsafe.Add(a, uint32(l3)))
	iW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iW == 7 {
		goto aY
	}
	I = br
aZ:
	if I == 0 {
		J = br
		goto a0
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fs
a0:
	if J == 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[9])))
	if int32(uint32(as)>>16) != J {
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bs = c + ft
	bt = as & 65535
	bu = bt << 3
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iX
	lG = *(*float64)(unsafe.Add(a, uint32(bs+bu+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lG
a1:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cY
	fv = Fn10129(m, b+1104, 127456, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	aT = base.F64_convert_i32_s(fv)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aT
	d2 = float64(0)
	if base.F64_gt(aT, d2)|base.F64_lt(aT, d2) != 0 {
		goto a2
	}
	bv = 0
	lH = *(*float64)(unsafe.Add(a, uint32(l3)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i0 == 7 {
		goto a3
	}
	K = bv
a4:
	if K == 0 {
		L = bv
		goto a5
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fw
a5:
	if L == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[10])))
	if int32(uint32(at)>>16) != L {
		goto H
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bw = c + fx
	bx = at & 65535
	by = bx << 3
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i1
	lI = *(*float64)(unsafe.Add(a, uint32(bw+by+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lI
a6:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c0
	fz = Fn10129(m, b+1072, 127440, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_s(fz)
a2:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aJ
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i4
	if 1 < uint64(aJ+-1) {
		goto a7
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto I
	}
j:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = je
	bz = 0
	lJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jf == 7 {
		goto a8
	}
	N = bz
a9:
	if N == 0 {
		O = bz
		goto ba
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fF
ba:
	if O == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[11])))
	if int32(uint32(au)>>16) != O {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bA = c + fG
	bB = au & 65535
	bC = bB << 3
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jg
	lK = *(*float64)(unsafe.Add(a, uint32(bA+bC+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lK
bb:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c6
	Fn10157(m, b+2416, b+960, 312776, 4224912)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c8
	jj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jk
	Fn10157(m, b+2416, b+944, 468544, 4224984)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = da
	Fn10157(m, b+2576, b+928, 312776, 4225056)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if dd != 1 {
		goto bc
	}
	i = base.B2i32(dc == 1) & base.F64_eq(d6, d7)
c:
	bE = 0
	lL = *(*float64)(unsafe.Add(a, uint32(l3)))
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jt == 7 {
		goto bd
	}
	P = bE
be:
	if P == 0 {
		Q = bE
		goto bf
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fN
bf:
	if Q == 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[12])))
	if int32(uint32(aw)>>16) != Q {
		goto K
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bF = c + fO
	bG = aw & 65535
	bH = bG << 3
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ju
	lM = *(*float64)(unsafe.Add(a, uint32(bF+bH+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lM
bg:
	de = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = de
	fQ = Fn10129(m, b+832, 127448, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	aV = base.F64_convert_i32_s(fQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aV
	d8 = float64(0)
	if base.F64_gt(aV, d8)|base.F64_lt(aV, d8) != 0 {
		goto bh
	}
	bI = 0
	lN = *(*float64)(unsafe.Add(a, uint32(l3)))
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jx == 7 {
		goto bi
	}
	R = bI
bj:
	if R == 0 {
		S = bI
		goto bk
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fR
bk:
	if S == 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[13])))
	if int32(uint32(ax)>>16) != S {
		goto L
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bJ = c + fS
	bK = ax & 65535
	bL = bK << 3
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jy
	lO = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lO
bl:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dg
	fU = Fn10129(m, b+800, 127456, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_s(fU)
bh:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aK
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jB
	if 1 < uint64(aK+-1) {
		goto bm
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto M
	}
k:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = h
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+352)))
	lP = *(*float64)(unsafe.Add(a, uint32(e)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jM
	bM = 0
	lQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jN == 7 {
		goto bn
	}
	T = bM
bo:
	if T == 0 {
		U = bM
		goto bp
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = f0
bp:
	if U == 0 {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[14])))
	if int32(uint32(ay)>>16) != U {
		goto N
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bN = c + f1
	bO = ay & 65535
	bP = bO << 3
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jO
	lR = *(*float64)(unsafe.Add(a, uint32(bN+bP+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lR
bq:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dm
	jR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jS
	Fn10157(m, b+2416, b+688, 468544, 4225488)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dp
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ah
	dq = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dp
	jX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jY
	Fn9924(m, b+2416, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aL
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jZ
	if 1 < uint64(aL+-1) {
		goto br
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto O
	}
l:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = h
	km = int64(*(*uint8)(unsafe.Add(a, uint32(e)+352)))
	lW = *(*float64)(unsafe.Add(a, uint32(e)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = km
	b2 = 0
	lX = *(*float64)(unsafe.Add(a, uint32(l3)))
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kn == 7 {
		goto bs
	}
	Z = b2
bt:
	if Z == 0 {
		aa = b2
		goto bu
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = gg
bu:
	if aa == 0 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[15])))
	if int32(uint32(aB)>>16) != aa {
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	b3 = c + gh
	b4 = aB & 65535
	b5 = b4 << 3
	ko = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ko
	lY = *(*float64)(unsafe.Add(a, uint32(b3+b5+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lY
bv:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dw
	kr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ks
	Fn10157(m, b+2416, b+416, 468544, 4225920)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dz
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ai
	dA = 4683493473569996800
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	kx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ky
	Fn9924(m, b+2416, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aM
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kz
	if 1 < uint64(aM+-1) {
		goto bw
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto Q
	}
m:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aN
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kQ
	if 1 < uint64(aN+-1) {
		goto bx
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto n
	}
R:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aO
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kV
	if 1 < uint64(aO+-1) {
		goto by
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		goto o
	}
S:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aP
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = k2
	if 1 < uint64(aP+-1) {
		goto bz
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) != 1 {
		goto p
	}
T:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aQ
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = k7
	if 1 < uint64(aQ+-1) {
		goto bA
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		goto q
	}
U:
	gB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gB == 0 {
		goto bB
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lf
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = h
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hQ
	lw = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = lw
	bf = 0
	lx = *(*float64)(unsafe.Add(a, uint32(l3)))
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hR == 7 {
		goto bC
	}
	B = bf
bD:
	if B == 0 {
		C = bf
		goto bE
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = e1
bE:
	if C == 0 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[16])))
	if int32(uint32(ap)>>16) != C {
		goto V
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bg = c + e2
	bh = ap & 65535
	bi = bh << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hS
	ly = *(*float64)(unsafe.Add(a, uint32(bg+bi+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ly
bF:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hY
	n = b + 2208
	D = b + 1520
	e4 = m.G0
	g = e4 - 48
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bj == 6 {
		goto bG
	}
	if bj != 33 {
		goto bH
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h0
	Fn8721(m, g+32, g+16)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = h2
	Fn8779(m, n, g)
	a = m.M
W:
	m.G0 = g + 48
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(cJ+-1) {
		goto bI
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto X
	}
	goto f
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
bC:
	B = base.I32_trunc_sat_f64_u(lx)
	goto bD
V:
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hU
	Fn9162(m, b+2416, b+1536, 3152, 4224048)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bF
bG:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	lz = *(*float64)(unsafe.Add(a, uint32(D)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+base.I32_trunc_sat_f64_u(lz))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(e7)>>4) & 1)
	goto W
bH:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto W
X:
	Fn9120(m, b+2560, 8)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h6
	Fn10157(m, b+2544, b+1488, 376, 4224120)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ia
	Fn9306(m, b+2416, b+1472, b+1456)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	cL = cK + -1
	if 3 < uint64(cL) {
		goto r
	}
	switch base.I32_wrap_i64(cL) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bJ
	}
	cM = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cM) {
		goto bK
	}
	cN = cM
bL:
	aG = cN
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aG
	r = *(*float64)(unsafe.Add(a, uint32(l5)))
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto s
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bM
	}
	cQ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cQ) {
		goto bN
	}
	cR = cQ
bO:
	aH = cR
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cT
	id = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cT
	Fn9895(m, b+2624, b+1440, b+1424, b+1408, 2, b+2192)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = h
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ig
	lA = *(*float64)(unsafe.Add(a, uint32(e)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = lA
	ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ii
	Fn10157(m, b+2576, b+1392, 468544, 4224192)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ag
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iq
	Fn9933(m, b+2416, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = is
	fe = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fe == 0 {
		goto bP
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iw
	Fn10004(m, l0, b+1296, b+1280)
	a = m.M
	goto b
bI:
	if cJ == 0 {
		goto f
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h4
	e8 = Fn10003(m, b+1504)
	a = m.M
	if e8 == 0 {
		goto f
	}
	goto X
r:
	aG = cK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto Y
bJ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto r
	}
bQ:
	ib = Fn9997(m, q)
	a = m.M
	aG = ib
	goto Y
bK:
	cN = 9221120237041090560
	goto bL
s:
	aH = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Z
bM:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bR
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto s
	}
bR:
	ic = Fn9997(m, r)
	a = m.M
	aH = ic
	goto Z
bN:
	cR = 9221120237041090560
	goto bO
bP:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
	goto b
aO:
	E = base.I32_trunc_sat_f64_u(lB)
	goto aP
D:
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iC
	Fn9162(m, b+2416, b+1264, 131160, 4224264)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto aR
aT:
	G = base.I32_trunc_sat_f64_u(lD)
	goto aU
E:
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iG
	Fn9162(m, b+2416, b+1232, 131160, 4224336)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto aW
F:
	iK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iL
	Fn10157(m, b+2592, b+1184, 131160, 4224408)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iN
	fp = Fn10129(m, b+1168, 127448, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	aS = base.F64_convert_i32_s(fp)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aS
	d1 = float64(0)
	if base.F64_gt(aS, d1)|base.F64_lt(aS, d1) != 0 {
		goto bS
	}
	iO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iP
	Fn10157(m, b+2560, b+1152, 131160, 4224480)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iR
	fr = Fn10129(m, b+1136, 127432, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(fr)
bS:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iT
	goto i
aX:
	if aI == 0 {
		goto i
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iJ
	fn = Fn10003(m, b+1200)
	a = m.M
	if fn == 0 {
		goto i
	}
	goto F
aY:
	I = base.I32_trunc_sat_f64_u(lF)
	goto aZ
G:
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iZ
	Fn9162(m, b+2416, b+1120, 131160, 4224552)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto a1
a3:
	K = base.I32_trunc_sat_f64_u(lH)
	goto a4
H:
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i3
	Fn9162(m, b+2416, b+1088, 131160, 4224624)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto a6
I:
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i8
	Fn10157(m, b+2416, b+1040, 131160, 4224696)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c2
	fC = Fn10129(m, b+1024, 127456, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	aU = base.F64_convert_i32_s(fC)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aU
	d5 = float64(0)
	if base.F64_gt(aU, d5)|base.F64_lt(aU, d5) != 0 {
		goto bT
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ja
	Fn10157(m, b+2416, b+1008, 131160, 4224768)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c4
	fE = Fn10129(m, b+992, 127440, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(fE)
bT:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jc
	goto j
a7:
	if aJ == 0 {
		goto j
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i6
	fA = Fn10003(m, b+1056)
	a = m.M
	if fA == 0 {
		goto j
	}
	goto I
a8:
	N = base.I32_trunc_sat_f64_u(lJ)
	goto a9
J:
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ji
	Fn9162(m, b+2416, b+976, 468544, 4224840)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto bb
bc:
	bD = base.I32_wrap_i64(dc)
	av = base.I32_wrap_i64(dd)
	if av&-129 != 67 {
		goto bU
	}
	if bD&-129 == 67 {
		jl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(b)+2576))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(b)+2584))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = jo
		fL = Fn10130(m, b+880, b+864)
		a = m.M
		i = fL
		goto c
	}
bU:
	if av != bD {
		i = 0
		goto c
	}
	if av == 4 {
		jp = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = jp
		jq = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = jq
		jr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = jr
		js = *(*int64)(unsafe.Add(a, uint32(b)+2584))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = js
		fM = Fn10146(m, b+912, b+896)
		a = m.M
		i = base.B2i32(fM == 0)
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(d6) == base.I32_trunc_sat_f64_u(d7))
	goto c
bd:
	P = base.I32_trunc_sat_f64_u(lL)
	goto be
K:
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jw
	Fn9162(m, b+2416, b+848, 131160, 4225128)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bg
bi:
	R = base.I32_trunc_sat_f64_u(lN)
	goto bj
L:
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jA
	Fn9162(m, b+2416, b+816, 131160, 4225200)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto bl
M:
	jE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jF
	Fn10157(m, b+2416, b+768, 131160, 4225272)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	fX = Fn10129(m, b+752, 127448, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	aW = base.F64_convert_i32_s(fX)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aW
	eb = float64(0)
	if base.F64_gt(aW, eb)|base.F64_lt(aW, eb) != 0 {
		goto bV
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jH
	Fn10157(m, b+2416, b+736, 131160, 4225344)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dk
	fZ = Fn10129(m, b+720, 127456, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_s(fZ)
bV:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jJ
	goto k
bm:
	if aK == 0 {
		goto k
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jD
	fV = Fn10003(m, b+784)
	a = m.M
	if fV == 0 {
		goto k
	}
	goto M
bn:
	T = base.I32_trunc_sat_f64_u(lQ)
	goto bo
N:
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jQ
	Fn9162(m, b+2416, b+704, 468544, 4225416)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto bq
O:
	bQ = 0
	lS = *(*float64)(unsafe.Add(a, uint32(l3)))
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j2 == 7 {
		goto bW
	}
	V = bQ
bX:
	if V == 0 {
		W = bQ
		goto bY
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = f6
bY:
	if W == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[17])))
	if int32(uint32(az)>>16) != W {
		goto aa
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bR = c + f7
	bS = az & 65535
	bT = bS << 3
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = j3
	lT = *(*float64)(unsafe.Add(a, uint32(bR+bT+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lT
bZ:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ds
	bU = Fn10129(m, b+544, 127448, 2)
	a = m.M
	if bU != 0 {
		bZ = bU
		goto b0
	}
	bV = 0
	lU = *(*float64)(unsafe.Add(a, uint32(l3)))
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j6 == 7 {
		goto b1
	}
	X = bV
b2:
	if X == 0 {
		Y = bV
		goto b3
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = f9
b3:
	if Y == 0 {
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[18])))
	if int32(uint32(aA)>>16) != Y {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	bW = c + ga
	bX = aA & 65535
	bY = bX << 3
	j7 = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = j7
	lV = *(*float64)(unsafe.Add(a, uint32(bW+bY+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = lV
b4:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	gc = Fn10129(m, b+512, 127432, 1)
	a = m.M
	bZ = gc
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	aX = base.F64_convert_i32_s(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aX
	ee = float64(0)
	if base.F64_gt(aX, ee)|base.F64_lt(aX, ee) != 1 {
		goto b5
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kb
	Fn10157(m, b+2448, b+496, 131160, 4225704)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kd
	b0 = Fn10129(m, b+480, 127456, 2)
	a = m.M
	if b0 != 0 {
		b1 = b0
		goto b6
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kf
	Fn10157(m, b+2432, b+464, 131160, 4225776)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kh
	gf = Fn10129(m, b+448, 127440, 1)
	a = m.M
	b1 = gf
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_s(b1)
b5:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kj
	goto l
br:
	if aL == 0 {
		goto l
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j1
	f5 = Fn10003(m, b+576)
	a = m.M
	if f5 == 0 {
		goto l
	}
	goto O
bW:
	V = base.I32_trunc_sat_f64_u(lS)
	goto bX
aa:
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j5
	Fn9162(m, b+2416, b+560, 131160, 4225560)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto bZ
b1:
	X = base.I32_trunc_sat_f64_u(lU)
	goto b2
ab:
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j9
	Fn9162(m, b+2416, b+528, 131160, 4225632)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto b4
bs:
	Z = base.I32_trunc_sat_f64_u(lX)
	goto bt
P:
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kq
	Fn9162(m, b+2416, b+432, 468544, 4225848)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bv
Q:
	b6 = 0
	lZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kC == 7 {
		goto b7
	}
	ab = b6
b8:
	if ab == 0 {
		ac = b6
		goto b9
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = gm
b9:
	if ac == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[19])))
	if int32(uint32(aC)>>16) != ac {
		goto ac
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	b7 = c + gn
	b8 = aC & 65535
	b9 = b8 << 3
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kD
	l6 = *(*float64)(unsafe.Add(a, uint32(b7+b9+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = l6
ca:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	ca = Fn10129(m, b+272, 127456, 2)
	a = m.M
	if ca != 0 {
		cf = ca
		goto cb
	}
	cb = 0
	l7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kG == 7 {
		goto cc
	}
	ad = cb
cd:
	if ad == 0 {
		ae = cb
		goto ce
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = gq
ce:
	if ae == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[20])))
	if int32(uint32(aD)>>16) != ae {
		goto ad
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cc = c + gr
	cd = aD & 65535
	ce = cd << 3
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kH
	l8 = *(*float64)(unsafe.Add(a, uint32(cc+ce+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = l8
cf:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	gt = Fn10129(m, b+240, 127440, 1)
	a = m.M
	cf = gt
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	aY = base.F64_convert_i32_s(cf)
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = aY
	eh = float64(0)
	if base.F64_gt(aY, eh)|base.F64_lt(aY, eh) != 1 {
		goto cg
	}
	kK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kL
	Fn10157(m, b+2416, b+224, 131160, 4226136)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dG
	cg = Fn10129(m, b+208, 127448, 2)
	a = m.M
	if cg != 0 {
		ch = cg
		goto ch
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kN
	Fn10157(m, b+2416, b+192, 131160, 4226208)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dI
	gw = Fn10129(m, b+176, 127432, 1)
	a = m.M
	ch = gw
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_s(ch)
cg:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kP
	goto m
bw:
	if aM == 0 {
		goto m
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	gl = Fn10003(m, b+304)
	a = m.M
	if gl == 0 {
		goto m
	}
	goto Q
b7:
	ab = base.I32_trunc_sat_f64_u(lZ)
	goto b8
ac:
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kF
	Fn9162(m, b+2416, b+288, 131160, 4225992)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto ca
cc:
	ad = base.I32_trunc_sat_f64_u(l7)
	goto cd
ad:
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kJ
	Fn9162(m, b+2416, b+256, 131160, 4226064)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto cf
n:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kU
	goto R
bx:
	if aN == 0 {
		goto n
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kS
	gx = Fn10003(m, b+160)
	a = m.M
	if gx != 0 {
		goto R
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_s(i)
	if i == 0 {
		goto ci
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kZ
ci:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = k1
	goto S
by:
	if aO == 0 {
		goto o
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kX
	gy = Fn10003(m, b+144)
	a = m.M
	if gy != 0 {
		goto S
	}
	goto o
p:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = k6
	goto T
bz:
	if aP == 0 {
		goto p
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k4
	gz = Fn10003(m, b+128)
	a = m.M
	if gz != 0 {
		goto T
	}
	goto p
q:
	la = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lb
	goto U
bA:
	if aQ == 0 {
		goto q
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k9
	gA = Fn10003(m, b+112)
	a = m.M
	if gA != 0 {
		goto U
	}
	goto q
bB:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lh
	goto b
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var cx, a, cy, cz, P, d, ap, aq, cA, cB, cC, cD, ar, t, u, as int32
	var cE, p, e, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, at, au, db, dc, dd, de, df, dg, dh, v, w, av, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, x, y, aw, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, z, A, ax, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var ay, az, h, aA, Q, dZ, d0, d1, d2, d3, d4, d5, d6, aB, R, aC int32
	var aD, aE, B, d7, d8, d9, ea, eb, aF, i, aG, S, ec, ed, ee, ef int32
	var eg, eh, ei, aH, j, ej, ek, el, em, en, eo, ep, eq, er, aI, aJ int32
	var es, et, eu, ev, ew, C, D, aK, ex, ey, ez, eA, eB int32
	var c, aL, aM, aN, aO, eC, eD, eE, eF, eG, eH, eI, aP, eJ, eK, eL int64
	var eM, T, o, aQ, g, eN, eO, aR, eP, eQ, eR, eS, aS, aT, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, q, e7, e8, aU int64
	var e9, fa, aV, fb, U, V, E, fc, fd, aW, fe, ff, aX, fg, F, aY int64
	var aZ, fh, fi, a0, fj, fk, a1, fl, W, X, G, fm, fn, a2, fo, fp int64
	var a3, fq, Y, Z, H, fr, fs, a4, ft, fu, a5, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aa int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, a6, a7, ab, ac, f6, f7, f8, f9, ga, gb, gc, gd, a8, ge, gf int64
	var gg, gh, gi, gj, gk, a9, ba, gl, gm, gn, gp, gq, gr, gs, gt, bb int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, bc, gL, ad, ae, I, gM, gN, bd, gO, gP, be, gQ, af, ag, J int64
	var gR, gS, bf, gT, gU, bg, gV, bh, bi, gW, gX, bj, bk, K, gY, gZ int64
	var bl, g0, g1, bm, bn, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, bo, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, bp, hz, hA, bq, hB, ah, ai, L, hC int64
	var hD, br, hE, hF, bs, bt, bu, bv, hG, hH, bw, bx, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, by, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, bz, bA, h7, h8, h9, ia, ib, ic, bB, id int64
	var aj, ak, N, ie, ig, bC, ih, ii, bD, ij, ik, il, im, in, io, ip int64
	var iq, k, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, bE, bF, iK, bG, iL, iM, iN, iO, iP, al, iQ int64
	var iR, iS, iT, iU, iV, iW, bH, iX, iY, iZ, i0, i1, l, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, bI int64
	var bJ, jk, bK, jl, jm, jn, jo, jp, bL, n, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, bM, bN, jI, bO int64
	var jJ, jK, jL, jM, jN, bP, jO, jP, jQ, jR, bQ, jS, jT, jU, bR, jV int64
	var jW, jX, bS, bT, am, an, jY, jZ, j0, j1, j2, j3, j4, j5, bU, j6 int64
	var j7, j8, j9, ka, kb, kc, kd, ke, bV, bW, kf, kg, kh, ki, kj, kk int64
	var kl, km, kn, ko, kp, kq, kr int64
	var ks, kt, bX, O, ku, bY, bZ, kv, kw, kx, ao, b0, b1, b2, b3, ky float64
	var b4, b5, kz, b6, b7, kA, b8, b9, kB, ca, cb, cc, cd, ce, cf, kC float64
	var kD, cg, ch, kE, ci, cj, kF, ck, cl, kG, cm, cn, kH, co, cp, kI float64
	var kJ, cq, cr, kK, r, kL, cs, ct, f, kM, kN, kO, s, cu, cv, kP float64
	var kQ, cw, kR float64
	_, _ = cG, d7
	cx = m.G0
	a = cx - 5632
	m.G0 = a
	if 33030144 <= uint32(a+3568) {
		goto s
	}
	cy = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(cy-(a+3568)) < 131073 {
		goto s
	}
	Fn8678(m, a+3568)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c
	P = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	ap = Fn10106(m, P, 2)
	b = m.M
	aq = d + ap
	*(*int32)(unsafe.Add(b, uint32(aq))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(ap)
	cA = *(*int32)(unsafe.Add(b, uint32(aq)+12))
	if cA == P {
		goto R
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aL
	Fn10157(m, a+3504, a+2752, 178256, 2931000)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aN
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = eF
	Fn9870(m, a+5616, a+2736, a+2720, a+2704)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	ks = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	cD = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	T = eG
	bX = ks
	p = cD
S:
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = bX
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = o
	aQ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = o
	e = d + l2
	Fn9311(m, a+3472, a+2640, a+2624)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	O = base.F64_convert_i32_u(l2)
	g = T
b:
	cG = base.B2i32(g&4294967295 != 72)
	if g&4294967295 != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 1
	ku = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	cH = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ku))))
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = base.F64_convert_i32_u(cH)
U:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if 1 < uint64(aR+-1) {
		goto V
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto t
	}
u:
	eB = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if eB == 0 {
		goto W
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = kp
	Fn10004(m, l0, a+16, a)
	b = m.M
X:
	m.G0 = a + 5632
	return
a:
	return
R:
	ar = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	t = Fn10049(m, ar, 72)
	b = m.M
	u = d + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	as = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = as
	eH = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eI
	Fn10109(m, t, as, a+2688)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(t)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aP
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eL
	Fn9289(m, a+5616, a+2672, a+2656)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	kt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	T = eM
	bX = kt
	p = ar
	goto S
T:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eO
	Fn9872(m, a+3536, a+2608)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto U
t:
	if g&4294967295 != 72 {
		goto Y
	}
	kv = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	cK = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kv))+12))
	if cK == 0 {
		goto Z
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = eS
	Fn10157(m, a+5616, a+2528, 212672, 2931072)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eU
	Fn9881(m, a+3520, a+2512, a+2496)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
aa:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	kw = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	q = eZ
	ao = kw
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = q
	if 1 < uint64(q+-1) {
		goto ac
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto b
	}
ad:
	aU = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	if 1 < uint64(aU+-1) {
		goto ae
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(l8)))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto v
	}
c:
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kB = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kB
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = a3
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fq
	Fn10157(m, a+5616, a+2192, 104176, 2931360)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = Z
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = Y
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fs
	Fn9870(m, a+3088, a+2176, a+2160, a+2144)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if 1 < uint64(a4+-1) {
		goto af
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto w
	}
x:
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kD = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kD
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bc
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = gL
	Fn10157(m, a+5616, a+1600, 101464, 2931720)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ae
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ad
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gN
	Fn9870(m, a+3040, a+1584, a+1568, a+1552)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if 1 < uint64(bd+-1) {
		goto ag
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto y
	}
f:
	bp = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	if 1 < uint64(bp+-1) {
		goto ah
	}
	cm = *(*float64)(unsafe.Add(b, uint32(l7)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto z
	}
d:
	bD = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	kK = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kK
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bD
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ij
	Fn10157(m, a+5616, a+720, 212688, 2932584)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = in
	Fn10157(m, a+5616, a+704, 97528, 2932656)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ip
	ay = *(*int32)(unsafe.Add(b, uint32(a)+3512))
	if ay != 72 {
		goto ai
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if iq != 1 {
		goto g
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto A
	}
	h = base.I32_trunc_sat_f64_u(r)
aj:
	if 2147483646 < uint32(h) {
		goto B
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto B
	}
	kL = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	aA = base.I32_trunc_sat_f64_u(kL)
	Q = d + aA
	dZ = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(dZ) <= uint32(h) {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(d0) <= uint32(h) {
		goto h
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+d1+h<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = k
i:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bF
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = iK
	if base.I32_wrap_i64(bF) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(aA)
	bG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bG
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iL
	Fn9424(m, a+5616, a+592, h)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = iN
al:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iP
j:
	al = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = al
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iQ
	if 1 < uint64(al+-1) {
		goto am
	}
	cs = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto b
	}
an:
	aB = base.I32_trunc_sat_f64_u(ao)
	R = d + aB
	aC = base.I32_wrap_i64(q)
	aD = -129
	aE = 67
	B = *(*int32)(unsafe.Add(b, uint32(a)+3288))
	f = float64(0)
ao:
	d7 = base.B2i32(B != 72)
	if B != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = 1
	kM = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	d8 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kM))))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = base.F64_convert_i32_u(d8)
aq:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = f
	bH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bH
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if iX != bH {
		goto ar
	}
	kN = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	if base.F64_lt(f, kN) != 0 {
		goto C
	}
as:
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	g = kl
	goto b
V:
	if aR == 0 {
		goto u
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = eQ
	cJ = Fn10003(m, a+2592)
	b = m.M
	if cJ == 0 {
		goto u
	}
	goto t
Y:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = e1
	Fn10157(m, a+3488, a+2576, 212672, 6193968)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = e5
	Fn9881(m, a+5616, a+2560, a+2544)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	kx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	q = e6
	ao = kx
	goto ab
Z:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = eW
	Fn8737(m, a+5616, a+2480)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = eY
	goto aa
ac:
	if q == 0 {
		goto b
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = e8
	cQ = Fn10003(m, a+2464)
	b = m.M
	if cQ == 0 {
		goto b
	}
	goto ad
v:
	aV = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	ky = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aV
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fb
	Fn10157(m, a+5616, a+2432, 97880, 2931144)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = V
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = U
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fd
	Fn9870(m, a+3184, a+2416, a+2400, a+2384)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(aW+-1) {
		goto at
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) == 1 {
		goto b
	}
D:
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = O
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kz = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = kz
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aX
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fg
	Fn10157(m, a+3408, a+2352, 111176, 2931216)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = F
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aY
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fi
	Fn9870(m, a+3152, a+2336, a+2320, a+2304)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if 1 < uint64(a0+-1) {
		goto au
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto b
	}
E:
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = O
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kA = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = kA
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = a1
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fl
	Fn10157(m, a+5616, a+2272, 111248, 2931288)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = X
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = W
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fn
	Fn9870(m, a+3120, a+2256, a+2240, a+2224)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(a2+-1) {
		goto av
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto b
	}
	goto c
ae:
	if aU == 0 {
		goto c
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fa
	cR = Fn10003(m, a+2448)
	b = m.M
	if cR == 0 {
		goto c
	}
	goto v
at:
	if aW == 0 {
		goto D
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ff
	cU = Fn10003(m, a+2368)
	b = m.M
	if cU != 0 {
		goto b
	}
	goto D
au:
	if a0 == 0 {
		goto E
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fk
	cX = Fn10003(m, a+2288)
	b = m.M
	if cX != 0 {
		goto b
	}
	goto E
av:
	if a2 == 0 {
		goto c
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fp
	c0 = Fn10003(m, a+2208)
	b = m.M
	if c0 != 0 {
		goto b
	}
	goto c
w:
	a5 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	if 1 < uint64(a5+-1) {
		goto aw
	}
	cc = *(*float64)(unsafe.Add(b, uint32(l6)))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto F
	}
G:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gt
	Fn10157(m, a+5616, a+1712, 368, 2931648)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bb
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = gu
	if base.I32_wrap_i64(bb) != 1 {
		goto ax
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gA
	Fn9292(m, a+5616, a+1648, a+1632, a+1616)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gC
	goto b
af:
	if a4 == 0 {
		goto x
	}
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fu
	c3 = Fn10003(m, a+2128)
	b = m.M
	if c3 == 0 {
		goto x
	}
	goto w
F:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fA
	Fn10157(m, a+3424, a+2096, 368, 2931432)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fE
	Fn10157(m, a+3392, a+2080, 368, 2931504)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(a)+3400))
	if c7 != 1 {
		goto ay
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fI
	Fn9290(m, a+3376, a+2032, a+2016)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
az:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aa
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = fP
	if 1 < uint64(aa+-1) {
		goto aA
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		goto k
	}
H:
	db = *(*int32)(unsafe.Add(b, uint32(a)+3416))
	if db != 1 {
		goto aB
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fX
	Fn9292(m, a+3344, a+1936, a+1920, a+1904)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
aC:
	de = *(*int32)(unsafe.Add(b, uint32(a)+3352))
	if de != 72 {
		goto aD
	}
	kC = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	df = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kC))+12))
	if df == 0 {
		goto aE
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = a6
	Fn10157(m, a+5616, a+1824, 111680, 2931576)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ab
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = f9
	Fn9870(m, a+5616, a+1808, a+1792, a+1776)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gb
aF:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = gk
	goto b
aw:
	if a5 == 0 {
		goto G
	}
	fv = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fw
	c4 = Fn10003(m, a+2112)
	b = m.M
	if c4 == 0 {
		goto G
	}
	goto F
ay:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fM
	Fn9290(m, a+5616, a+2064, a+2048)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = fO
	goto az
k:
	at = 0
	au = Fn10106(m, at, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+au))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = base.F64_convert_i32_u(au)
	goto H
aA:
	if aa == 0 {
		goto k
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fR
	da = Fn10003(m, a+2000)
	b = m.M
	if da != 0 {
		goto H
	}
	goto k
aB:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = f3
	Fn9292(m, a+5616, a+1984, a+1968, a+1952)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = f5
	goto aC
aD:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = a9
	Fn10157(m, a+3312, a+1888, 111680, 6194040)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gr
	Fn9870(m, a+3440, a+1872, a+1856, a+1840)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
aE:
	v = Fn10049(m, p, 72)
	b = m.M
	w = d + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + 16
	av = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = av
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gd
	Fn10109(m, v, av, a+1760)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(v)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = a8
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gg
	Fn9301(m, a+5616, a+1744, a+1728)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gi
	goto aF
ax:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gI
	Fn9292(m, a+5616, a+1696, a+1680, a+1664)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gK
	goto b
y:
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = O
	be = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kE = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = kE
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = be
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gQ
	Fn10157(m, a+5616, a+1520, 101432, 2931792)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ag
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = af
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gS
	Fn9870(m, a+3008, a+1504, a+1488, a+1472)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if 1 < uint64(bf+-1) {
		goto aG
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto f
	}
I:
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = O
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kF = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = kF
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bg
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gV
	Fn10157(m, a+5616, a+1440, 99656, 2931864)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bh
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gX
	Fn10157(m, a+5616, a+1424, 146776, 2931936)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bk
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = K
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bj
	Fn9870(m, a+2976, a+1408, a+1392, a+1376)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if 1 < uint64(bl+-1) {
		goto aH
	}
	ck = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		goto b
	}
aI:
	if g&4294967295 != 72 {
		goto aJ
	}
	kG = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	dy = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kG))+12))
	if dy == 0 {
		goto aK
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bm
	Fn10157(m, a+5616, a+1264, 111680, 2932008)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = g5
	Fn10157(m, a+3296, a+1248, 146776, 2932080)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hb
	Fn9870(m, a+5616, a+1232, a+1216, a+1200)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = hd
aL:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ho
	goto b
ag:
	if bd == 0 {
		goto f
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gP
	dq = Fn10003(m, a+1536)
	b = m.M
	if dq == 0 {
		goto f
	}
	goto y
aG:
	if bf == 0 {
		goto I
	}
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gU
	dt = Fn10003(m, a+1456)
	b = m.M
	if dt != 0 {
		goto f
	}
	goto I
aH:
	if bl == 0 {
		goto b
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = g1
	dx = Fn10003(m, a+1360)
	b = m.M
	if dx == 0 {
		goto b
	}
	goto aI
aJ:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hq
	Fn10157(m, a+3264, a+1344, 111680, 6194112)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hs
	Fn10157(m, a+3248, a+1328, 146776, 6194184)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hy
	Fn9870(m, a+3360, a+1312, a+1296, a+1280)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
aK:
	he = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hf
	Fn10157(m, a+3328, a+1184, 146776, 2932152)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	x = Fn10049(m, p, 72)
	b = m.M
	y = d + x
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = x + 16
	aw = 0
	*(*int32)(unsafe.Add(b, uint32(y))) = aw
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hh
	Fn10109(m, x, aw, a+1168)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = base.F64_convert_i32_u(x)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bo
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hk
	Fn9301(m, a+5616, a+1152, a+1136)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = hm
	goto aL
z:
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kH = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kH
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bq
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hB
	Fn10157(m, a+5616, a+1104, 103928, 2932224)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ai
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ah
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hD
	Fn9870(m, a+2928, a+1088, a+1072, a+1056)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if 1 < uint64(br+-1) {
		goto aM
	}
	co = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto J
	}
K:
	bB = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	kJ = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kJ
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bB
	id = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = id
	Fn10157(m, a+5616, a+800, 103960, 2932512)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ak
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aj
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ig
	Fn9870(m, a+2880, a+784, a+768, a+752)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if 1 < uint64(bC+-1) {
		goto aN
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto b
	}
	goto d
ah:
	if bp == 0 {
		goto d
	}
	hz = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hA
	dH = Fn10003(m, a+1120)
	b = m.M
	if dH == 0 {
		goto d
	}
	goto z
J:
	if g&4294967295 != 72 {
		goto aO
	}
	kI = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	dL = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kI))+12))
	if dL == 0 {
		goto aP
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bs
	Fn10157(m, a+5616, a+944, 111680, 2932296)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bu
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hH
	Fn10157(m, a+5616, a+928, 111736, 2932368)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bx
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hL
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	Fn9870(m, a+5616, a+912, a+896, a+880)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hN
aQ:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = h0
	goto b
aM:
	if br == 0 {
		goto K
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hF
	dK = Fn10003(m, a+1040)
	b = m.M
	if dK == 0 {
		goto K
	}
	goto J
aO:
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h2
	Fn10157(m, a+5616, a+1024, 111680, 6194256)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = h6
	Fn10157(m, a+5616, a+1008, 111736, 6194328)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = bA
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ia
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bz
	Fn9870(m, a+5616, a+992, a+976, a+960)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ic
	goto b
aP:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hP
	Fn10157(m, a+5616, a+864, 111736, 2932440)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = hR
	z = Fn10049(m, p, 72)
	b = m.M
	A = d + z
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = z + 16
	ax = 0
	*(*int32)(unsafe.Add(b, uint32(A))) = ax
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hT
	Fn10109(m, z, ax, a+848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(A))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_convert_i32_u(z)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = by
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hW
	Fn9301(m, a+5616, a+832, a+816)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = hY
	goto aQ
aN:
	if bC == 0 {
		goto d
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ii
	dW = Fn10003(m, a+736)
	b = m.M
	if dW != 0 {
		goto b
	}
	goto d
h:
	bE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bE
	goto i
g:
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iH
	Fn9878(m, a+5616, a+656, a+640)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iJ
	goto j
ai:
	if ay&-129 != 67 {
		goto g
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if ix != 1 {
		goto g
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iB
	Fn9060(m, a+5616, a+688, a+672)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iD
	goto j
A:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aR
	}
	az = 0
aS:
	h = az
	goto aj
aR:
	az = -1
	goto aS
B:
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iu
	Fn9878(m, a+5616, a+624, a+608)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = iw
	goto j
ak:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
am:
	if al == 0 {
		goto b
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iS
	d6 = Fn10003(m, a+576)
	b = m.M
	if d6 == 0 {
		goto b
	}
	goto an
aT:
	Fn10017(m, 42, 97192)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iU
	Fn9872(m, a+5616, a+560)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = iW
	goto aq
C:
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = f
	if B != 72 {
		goto aU
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto L
	}
	i = base.I32_trunc_sat_f64_u(f)
aV:
	if 2147483646 < uint32(i) {
		goto M
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto M
	}
	kO = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	aG = base.I32_trunc_sat_f64_u(kO)
	S = d + aG
	ec = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(ec) <= uint32(i) {
		goto l
	}
	ed = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(ed) <= uint32(i) {
		goto l
	}
	ee = *(*int32)(unsafe.Add(b, uint32(S)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+ee+i<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = l
m:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bJ
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = jk
	if base.I32_wrap_i64(bJ) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(aG)
	bK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bK
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = jl
	Fn9424(m, a+5616, a+416, i)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = jn
aX:
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = jp
n:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if aC != 72 {
		goto aY
	}
	if bL != 1 {
		goto o
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto N
	}
	j = base.I32_trunc_sat_f64_u(s)
aZ:
	if 2147483646 < uint32(j) {
		goto O
	}
	if base.F64_ne(s, base.F64_convert_i32_u(j)) != 0 {
		goto O
	}
	ej = *(*int32)(unsafe.Add(b, uint32(R)))
	if uint32(ej) <= uint32(j) {
		goto p
	}
	ek = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(ek) <= uint32(j) {
		goto p
	}
	el = *(*int32)(unsafe.Add(b, uint32(R)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+el+j<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = n
q:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bN
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = jI
	if base.I32_wrap_i64(bN) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(aB)
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bO
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = jJ
	Fn9424(m, a+5616, a+304, j)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = jL
a1:
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = jN
r:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if 1 < uint64(bP+-1) {
		goto a2
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto P
	}
e:
	f = base.F64_add(f, float64(1))
	goto ao
ar:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i1
	ea = Fn10149(m, a+544, a+528)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != -1 {
		goto as
	}
	goto C
l:
	bI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bI
	goto m
aU:
	if B&aD != aE {
		goto a3
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jb
	Fn9060(m, a+5616, a+480, a+464)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = jd
	goto n
L:
	if base.F64_gt(f, float64(0)) != 0 {
		goto a4
	}
	aF = 0
a5:
	i = aF
	goto aV
a4:
	aF = -1
	goto a5
M:
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = i5
	Fn9878(m, a+5616, a+448, a+432)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = i7
	goto n
aW:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
a3:
	je = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jh
	Fn9878(m, a+5616, a+512, a+496)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = jj
	goto n
p:
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bM
	goto q
o:
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = jF
	Fn9878(m, a+5616, a+368, a+352)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = jH
	goto r
aY:
	if aC&aD != aE {
		goto o
	}
	if bL != 1 {
		goto o
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jz
	Fn9060(m, a+5616, a+400, a+384)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = jB
	goto r
N:
	if base.F64_gt(s, float64(0)) != 0 {
		goto a6
	}
	aH = 0
a7:
	j = aH
	goto aZ
a6:
	aH = -1
	goto a7
O:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = jt
	Fn9878(m, a+5616, a+336, a+320)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = jv
	goto r
a0:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
Q:
	goto aT
P:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jR
	Fn8719(m, a+5616, a+272)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	kP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if base.F64_eq(kP, float64(0)) != 0 {
		goto a8
	}
	if g == 0 {
		goto Q
	}
	if g != 7 {
		goto a9
	}
	kQ = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	if base.I32_trunc_sat_f64_u(kQ) == 0 {
		goto Q
	}
a9:
	aI = 0
	aJ = Fn10106(m, aI, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aJ))) = aI
	cw = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = cw
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bQ
	jS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jU
	Fn9212(m, a+5616, a+80, a+64)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = cw
	bR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bR
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jX
	Fn9899(m, a+5616, a+48, a+32)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto e
a2:
	if bP == 0 {
		goto e
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = jP
	eq = Fn10003(m, a+288)
	b = m.M
	if eq == 0 {
		goto e
	}
	goto P
a8:
	if base.I32_wrap_i64(g) != 72 {
		goto ba
	}
	kR = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	eu = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kR))+12))
	if eu == 0 {
		goto bb
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bS
	Fn10157(m, a+5616, a+192, 111680, 2932728)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = am
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j1
	Fn9870(m, a+5616, a+176, a+160, a+144)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = j3
bc:
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kc
	goto e
ba:
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ke
	Fn10157(m, a+5616, a+256, 111680, 6194400)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ki
	Fn9870(m, a+5616, a+240, a+224, a+208)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kk
	goto e
bb:
	C = Fn10049(m, p, 72)
	b = m.M
	D = d + C
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = C + 16
	aK = 0
	*(*int32)(unsafe.Add(b, uint32(D))) = aK
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j5
	Fn10109(m, C, aK, a+128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(D))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(C)
	bU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bU
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j8
	Fn9301(m, a+5616, a+112, a+96)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ka
	goto bc
W:
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kr
	goto X
}
func Fn5208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dI, b, dJ, dK, J, dL, dM, dN, dO, as, d, e, at, K, f, au int32
	var dP, dQ, av, dR, L, dS, dT, dU, aw, dV, dW, dX, j, k, dY, ax int32
	var ay, N, dZ, d0, d1, az, d2, d3, d4, d5, d6, aA, O, d7, d8, d9 int32
	var aB, ea, eb, ec, aC, ed, aD, aE, ee, ef, aF, aG, eg, eh, ei, aH int32
	var ej, ek, el, aI, aJ, em, en, eo, aK, ep, eq, aL, aM, er, es, et int32
	var eu, ev, ew, aN, P, h, aO, ex, ey, aP, ez, Q, eA, eB, eC, aQ int32
	var aR, eD, eE, eF, eG, aS, R, i, aT, eH, eI, aU, eJ, S, eK, eL int32
	var eM, aV, eN, eO, aW, aX, eP, eQ, aY, y, eR, aZ, eS, eT, eU, eV int32
	var a0, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, a1, a2, e6, e7, e8 int32
	var e9, fa, fb, T, fc, fd, fe, ff, fg, fh, a3, U, fi, fj, a4, a5 int32
	var fk, fl, fm, fn, a6, a7, fo, a8, z, a9, fp, fq, fr, fs, ft, fu int32
	var ba, bb, bc, fv, V, bd, fw, fx, fy, B, C, fz, fA, be, W, g int32
	var bf, fB, fC, bg, fD, X, fE, fF, fG, bh, fH, fI, fJ, l, bi, bj int32
	var bk, bl, Y, fK, fL, fM, bm, fN, fO, fP, fQ, fR, fS, fT, bn, bo int32
	var fU, fV int32
	var c, fW, fX, fY, fZ, bp, bq, f0, f1, f2, f3, n, f4, f5, f6, f7 int64
	var o, br, bs, f8, f9, ga, gb, gc, bt, bu, bv, gd, bw, ge, gf, Z int64
	var bx, by, gg, gh, bz, bA, aa, bB, F, p, ab, bC, gi, gj, bD, bE int64
	var bF, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, bG, bH, gx int64
	var bI, gy, gz, gA, ac, bJ, bK, q, bL, bM, gB, gC, gD, gE, bN, bO int64
	var gF, gG, gH, gI, bP, bQ, gJ, bR, gK, gL, gM, gN, gO, bS, gP, gQ int64
	var gR, gS, bT, gT, bU, bV, gU, gV, gW, gX, bW, gY, bX, bY, gZ, g0 int64
	var D, G, g1, g2, ad, ae, bZ, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, b0, he, hf, b1, b2, hg, hh, b3, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, af, b4, b5 int64
	var b6, hB, hC, b7, b8, r, hD, hE, s, b9, ca, hF, hG, hH, hI, hJ int64
	var hK, hL, ag, cb, cc, cd, hM, hN, ce, cf, hO, cg, t, hP, hQ, hR int64
	var u, ch, ci, hS, hT, hU, hV, hW, cj, hX, ck, cl, hY, hZ, cm, cn int64
	var h0, h1, h2, co, h3, h4, h5, h6, h7, h8, h9, ia, ib, cp, ic, id int64
	var ie, ig, ah, ih, A, cq, cr, cs, ii, ai, ij, ik, il, im, in, io int64
	var ct, cu, cv, cw, H, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, cx, iD, cy, iE, iF, iG, iH, iI, I, iJ, iK, iL, iM int64
	var iN, cz, cA, iO, cB, iP, iQ, iR, iS, iT, aj, ak, cC, cD, cE, cF int64
	var iU, iV, cG, cH, cI, cJ, cK, cL, iW, iX, iY, cM, iZ, cN, cO, i0 int64
	var i1, i2, i3, cP, cQ, i4, i5, cR, i6, cS, i7, i8, cT, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, cU, cV, cW, cX, al, jm int64
	var cY, cZ, jn, c0, c1, jo, jp, c2, jq, jr, js, jt, ju, jv, jw, c3 int64
	var c4, jx, c5, jy, jz, jA, am, an, ao, c6, c7, c8, jB, jC, jD, jE int64
	var v, jF, jG, jH, jI, w, c9, da, jJ, jK, jL, jM, jN, db, dc, jO int64
	var dd, jP, ap, de, jQ, x, df, jR, jS, dg, dh, di, jT, jU, jV, jW int64
	var dj, dk, jX, dl, jY, jZ, j0, j1, j2, dm, dn, j3, j4, j5, j6, do int64
	var j7, j8, dp, j9, aq, ar, ka, kb, kc, kd int64
	var ke, kf, dq, dr, kg, ds, kh, ki, kj, dt, kk, kl, km, kn, du, dv float64
	var ko, kp, kq, dw, kr, ks, dx, dy, kt, ku, kv, kw, dz, dA, E, kx float64
	var ky, kz, dB, kA, dC, kB, kC, kD, kE, kF, kG, dD, kH, kI, kJ, dE float64
	var dF, kK, kL, kM, dG, dH, kN float64
	_ = ei
	dI = m.G0
	b = dI - 5104
	m.G0 = b
	if 33030144 <= uint32(b+3056) {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dJ-(b+3056)) < 131073 {
		goto I
	}
	Fn8678(m, b+3056)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
I:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	J = Fn10114(m, l1, 1)
	a = m.M
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fX
	Fn10157(m, b+3040, b+2152, 127048, 5208072)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fZ
	Fn10157(m, b+3024, b+2136, 622128, 5208144)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bp
	ke = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3032)))
	if bq == 72 {
		goto Z
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f1
	Fn9115(m, b+3008, b+2120)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f3
	Fn10116(m, b+2104)
	a = m.M
Z:
	dO = 0
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + J
	at = base.I32_trunc_sat_f64_u(ke)
	K = d + at
	f = dO
b:
	if bq != 72 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if au <= f {
		goto d
	}
	if uint32(au) <= uint32(f) {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dP) <= uint32(f) {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dQ+f<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = n
f:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bv
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gd
	if base.I32_wrap_i64(bv) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(at)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bw
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ge
	Fn9424(m, b+2976, b+2040, f)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
ac:
	j = f + 1
g:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gf
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bx
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	k = base.I32_wrap_i64(bx)
	if uint32(k+-80) < 12 {
		ab = Z
		goto J
	}
	by = 0
	if k == 72 {
		F = by
		goto K
	}
	if k == 195 {
		F = by
		goto K
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gh
	Fn9115(m, b+2560, b+2024)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bz
	Fn10116(m, b+2008)
	a = m.M
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	ax = base.I32_trunc_sat_f64_u(kh)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bB = aa & 4294967295
	if bB != 0 {
		goto L
	}
	if ax != 0 {
		goto L
	}
	F = aa
K:
	if k != 72 {
		ab = F
		goto J
	}
	ay = base.I32_trunc_sat_f64_u(ds)
	N = d + ay
	dZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if dZ == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if d0 == 0 {
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+d1)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = p
i:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bH
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gx
	if base.I32_wrap_i64(bH) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(ay)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bI
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gy
	Fn9424(m, b+2912, b+1992, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
ae:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gA
	ac = F
M:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bJ
	if k != 72 {
		goto af
	}
	aA = base.I32_trunc_sat_f64_u(ds)
	O = d + aA
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(d7) < 2 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(d8) <= 1 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+d9)+8))
	if q == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(q) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = q
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bQ
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gJ
	if base.I32_wrap_i64(bQ) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aA)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bR
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gK
	Fn9424(m, b+2880, b+1816, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
ah:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gM
N:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gO
	aC = 0
	bS = ac
ai:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gQ
	if bS != 0 {
		goto aj
	}
	if aC == 0 {
		goto ak
	}
aj:
	Fn10117(m)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gS
	Fn9116(m, b+2560, b+1800)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(aD)
	aE = d + aD
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	ki = *(*float64)(unsafe.Add(a, uint32(aE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bT
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gT
	Fn10157(m, b+2864, b+1784, 680120, 5208216)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bU
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gX
	Fn9870(m, b+2560, b+1768, b+1752, b+1736)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(aF)
	aG = d + aF
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	kj = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bW
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gY
	Fn10157(m, b+2560, b+1720, 680136, 5208288)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bX
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g0
	Fn9900(m, b+2832, b+1704, b+1688)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	ei = base.B2i32(D == 0)
	if D == 0 {
		goto al
	}
	aH = base.I32_trunc_sat_f64_u(dt)
	if D != 7 {
		goto O
	}
	if aH != 0 {
		goto O
	}
al:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = G
	ej = Fn10129(m, b+1640, 680152, 5)
	a = m.M
	if ej != 0 {
		goto P
	}
	if D == 0 {
		goto am
	}
	aK = base.I32_trunc_sat_f64_u(dt)
an:
	if D != 7 {
		goto Q
	}
	if aK != 0 {
		goto Q
	}
am:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b0
ao:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hh
	eq = Fn10129(m, b+1528, 128040, 3)
	a = m.M
	if eq == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(aL)
	aM = d + aL
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+32)))
	kl = *(*float64)(unsafe.Add(a, uint32(aM)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b3
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hi
	Fn10157(m, b+2816, b+1512, 683416, 5208648)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hm
	Fn10157(m, b+2784, b+1496, 268120, 5208720)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hq
	Fn10157(m, b+2752, b+1480, 626656, 5208792)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hy
	Fn9876(m, b+2560, b+1464, b+1448, b+1432, b+1416)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
R:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hA
	Fn10157(m, b+2560, b+1400, 623648, 5208864)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = b4
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b4
	b6 = af & 4294967295
	if b6 == 72 {
		goto ap
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hC
	Fn9115(m, b+2560, b+1384)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b7
	Fn10116(m, b+1368)
	a = m.M
ap:
	km = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aN = base.I32_trunc_sat_f64_u(km)
	P = d + aN
	h = 0
S:
	if b6 != 72 {
		goto aq
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if aO <= h {
		goto l
	}
	if uint32(aO) <= uint32(h) {
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(ex) <= uint32(h) {
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+ey+h<<3)))
	if r == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(r) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = r
n:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c4
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jx
	if base.I32_wrap_i64(c4) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(aN)
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jy
	Fn9424(m, b+2560, b+344, h)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jA
as:
	B = b + 2800
	C = h + 1
o:
	am = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = am
	an = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	Fn10157(m, b+2560, b+328, 623672, 5208936)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ao
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c6
	c8 = ao & 4294967295
	if c8 == 72 {
		goto at
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jC
	Fn9115(m, b+2768, b+312)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jE
	Fn10116(m, b+296)
	a = m.M
at:
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	be = base.I32_trunc_sat_f64_u(kI)
	W = d + be
	g = 0
c:
	if c8 != 72 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if bf <= g {
		goto p
	}
	if uint32(bf) <= uint32(g) {
		goto q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(fB) <= uint32(g) {
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+fC+g<<3)))
	if v == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(v) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = v
r:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dc
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jO
	if base.I32_wrap_i64(dc) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(be)
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jP
	Fn9424(m, b+2720, b+232, g)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
aw:
	l = g + 1
s:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ap
	de = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bi)
	bj = d + bi
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jQ
	kL = *(*float64)(unsafe.Add(a, uint32(bj)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = kL
	bk = base.I32_wrap_i64(ap)
	if bk != 72 {
		goto ax
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bl = base.I32_trunc_sat_f64_u(kM)
	Y = d + bl
	fK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(fK) < 2 {
		goto t
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(fL) <= 1 {
		goto t
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+fM)+8))
	if x == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(x) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = x
u:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dk
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jX
	if base.I32_wrap_i64(dk) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bl)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jY
	Fn9424(m, b+2656, b+152, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
az:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = j0
T:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j2
	Fn10157(m, b+2560, b+136, 183536, 5209008)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	Fn10157(m, b+2640, b+120, 111736, 5209080)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j6
	Fn9900(m, b+2704, b+104, b+88)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(do+-1) {
		goto aA
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) != 1 {
		g = l
		goto c
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bn)
	bo = d + bn
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+32)))
	kN = *(*float64)(unsafe.Add(a, uint32(bo)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j9
	Fn10157(m, b+2560, b+56, 683432, 5209152)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kd
	Fn9870(m, b+2560, b+40, b+24, b+8)
	a = m.M
	fV = m.ExcPending
	if fV == 0 {
		g = l
		goto c
	}
a:
	return
e:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bu
	goto f
d:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if ga != 0 {
		goto aB
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(kg) == 0 {
		goto aC
	}
aB:
	Fn10117(m)
	a = m.M
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gc
	Fn9116(m, b+2560, b+2056)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
aC:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 5104
	return
aa:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f5
	Fn9207(m, b+2560, b+2088)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = f7
	kf = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	L = d + base.I32_trunc_sat_f64_u(kf)
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dS) < 3 {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dT) <= 2 {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dU)+16))
	if o == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(o) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = o
w:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(bs+-1) {
		goto aE
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) != 1 {
		j = f
		goto g
	}
	goto d
ab:
	if n&4398046511104 != 0 {
		av = b + 2560
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
v:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = br
	goto w
aD:
	if o&4398046511104 != 0 {
		aw = b + 2528
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto w
aE:
	if bs == 0 {
		j = f
		goto g
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f9
	dV = Fn10003(m, b+2072)
	a = m.M
	if dV == 0 {
		j = f
		goto g
	}
	goto d
h:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bG
	goto i
L:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gq
	Fn9207(m, b+2944, b+1976)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gu
	Fn9207(m, b+2560, b+1960)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gw
	aC = base.B2i32(bB == 0) | base.B2i32(ax != 0)
	bS = aa
	goto ai
J:
	if k&-129 != 67 {
		goto aF
	}
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bC
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gj
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bC
	Fn9060(m, b+2928, b+1912, b+1896)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ac = ab
	goto M
ad:
	if p&4398046511104 != 0 {
		az = b + 2560
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
aF:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bF
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bF
	Fn9878(m, b+2560, b+1944, b+1928)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gn
	ac = ab
	goto M
j:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bP
	goto k
af:
	if k&-129 != 67 {
		goto aG
	}
	bL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bM
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bM
	Fn9060(m, b+2560, b+1848, b+1832)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gE
	goto N
ag:
	if q&4398046511104 != 0 {
		aB = b + 2560
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
aG:
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bO
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bO
	Fn9878(m, b+2560, b+1880, b+1864)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gI
	goto N
Q:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hf
	Fn10157(m, b+2560, b+1544, 139696, 5208576)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b1
	goto ao
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(aI)
	aJ = d + aI
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(aJ)+32)))
	kk = *(*float64)(unsafe.Add(a, uint32(aJ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bZ
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g3
	Fn10157(m, b+2848, b+1624, 683400, 5208432)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g7
	Fn10157(m, b+2800, b+1608, 268120, 5208504)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hd
	Fn9870(m, b+2560, b+1592, b+1576, b+1560)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto R
O:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g2
	Fn10157(m, b+2560, b+1672, 139696, 5208360)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ad
	el = Fn10129(m, b+1656, 680152, 5)
	a = m.M
	if el == 0 {
		aK = aH
		goto an
	}
	goto P
m:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c3
	goto n
l:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if hH != 0 {
		goto aH
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(ko) == 0 {
		goto aI
	}
aH:
	Fn10117(m)
	a = m.M
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hJ
	Fn9116(m, b+2560, b+1320)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
aI:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hL
	Fn10157(m, b+2560, b+1304, 622176, 5209224)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cb
	cd = ag & 4294967295
	if cd == 72 {
		goto aJ
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hN
	Fn9115(m, b+2560, b+1288)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ce
	Fn10116(m, b+1272)
	a = m.M
aJ:
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aS = base.I32_trunc_sat_f64_u(kp)
	R = d + aS
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	i = 0
	cg = hO
	dw = kq
V:
	if cd != 72 {
		goto aK
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if aT <= i {
		goto x
	}
	if uint32(aT) <= uint32(i) {
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(eH) <= uint32(i) {
		goto y
	}
	eI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+eI+i<<3)))
	if t == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(t) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = t
z:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cA
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iO
	if base.I32_wrap_i64(cA) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(aS)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iP
	Fn9424(m, b+2560, b+792, i)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iR
aM:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iT
	T = i + 1
aN:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	Fn10157(m, b+2560, b+776, 3152, 5209296)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	Fn10157(m, b+2560, b+760, 139696, 5209368)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	fe = Fn10129(m, b+744, 98552, 18)
	a = m.M
	if fe != 0 {
		goto W
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iV
	Fn10157(m, b+2560, b+728, 3152, 5209440)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	Fn10157(m, b+2560, b+712, 139696, 5209512)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	fh = Fn10129(m, b+696, 98512, 12)
	a = m.M
	if fh != 0 {
		goto W
	}
	cK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cK
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dC
	U = d + a3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(U)+32)))
	kB = *(*float64)(unsafe.Add(a, uint32(U)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cL
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iY
	Fn5564(m, b+2560, fi, b+376, b+360)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	i = T
	goto V
aq:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hE
	Fn9207(m, b+2736, b+1352)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	Q = d + base.I32_trunc_sat_f64_u(kn)
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(eA) < 3 {
		goto A
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eB) <= 2 {
		goto A
	}
	eC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+eC)+16))
	if s == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(s) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = s
B:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(ca+-1) {
		goto aP
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		B = b + 2736
		C = h
		goto o
	}
	goto l
ar:
	if r&4398046511104 != 0 {
		aP = b + 2560
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
A:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b9
	goto B
aO:
	if s&4398046511104 != 0 {
		aQ = b + 2400
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto B
aP:
	aR = b + 2736
	if ca == 0 {
		B = aR
		C = h
		goto o
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hG
	eD = Fn10003(m, b+1336)
	a = m.M
	if eD == 0 {
		B = aR
		C = h
		goto o
	}
	goto l
y:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cz
	goto z
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cg
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if hU != 0 {
		goto aQ
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(kt) == 0 {
		goto aR
	}
aQ:
	Fn10117(m)
	a = m.M
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hW
	Fn9116(m, b+2560, b+1224)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(aW)
	aX = d + aW
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+32)))
	ku = *(*float64)(unsafe.Add(a, uint32(aX)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hX
	Fn10157(m, b+2560, b+1208, 683536, 5214408)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ck
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hZ
	Fn10157(m, b+2560, b+1192, 622144, 5214480)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cm
	aY = 2
	Fn9120(m, b+2560, aY)
	a = m.M
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h1
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	y = d + base.I32_trunc_sat_f64_u(kv)
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4611686018427387904
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = kw
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(h2)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if aZ != 0 {
		goto aS
	}
	eS = Fn10115(m, 683832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(eS)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = co
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h5
	Fn9394(m, b+2560, b+1176, 2441328, b+1160)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
aT:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ib
	Fn9870(m, b+2240, b+1144, b+1128, b+1112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(cp+-1) {
		goto aU
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		f = j
		goto b
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a0)
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ig
	Fn10157(m, b+2560, b+1080, 622144, 5214552)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ah
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ih
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = A
	eX = *(*int32)(unsafe.Add(a, uint32(d+a0)))
	E = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	cq = ah + -1
	if 3 < uint64(cq) {
		goto C
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto aV
	}
	cr = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(cr) {
		goto aW
	}
	cs = cr
aX:
	ai = cs
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ai
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = io
	Fn9927(m, b+2560, 2, as+7374, b+1064, eX, b+1048, b+1032, 1, b+2184)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ct
	Fn9115(m, b+2560, b+1016)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cv
	Fn10116(m, b+1000)
	a = m.M
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = H
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iq
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	e0 = Fn9956(m, b+984, b+968, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != 0 {
		dB = kx
		goto aY
	}
aZ:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = is
	Fn9957(m, b+2560, b+952)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iw
	e3 = Fn9958(m, b+936)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto a0
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iy
	Fn9477(m, b+2560, b+920)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iA
a0:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iC
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = d + a1
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+32)))
	ky = *(*float64)(unsafe.Add(a, uint32(a2)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iD
	Fn10157(m, b+2560, b+904, 683616, 5214624)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = kz
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iI
	Fn9870(m, b+2560, b+888, b+872, b+856)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = I
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iK
	e8 = Fn9956(m, b+840, b+824, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	dB = base.F64_convert_i32_u(a1)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = dB
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if iL != 0 {
		goto a1
	}
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(kA) == 0 {
		f = j
		goto b
	}
a1:
	Fn10117(m)
	a = m.M
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iN
	Fn9116(m, b+2560, b+808)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	f = j
	goto b
aK:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hQ
	Fn9207(m, b+2560, b+1256)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	S = d + base.I32_trunc_sat_f64_u(ks)
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(eK) < 3 {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(eL) <= 2 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+eM)+16))
	if u == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = u
E:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(ci+-1) {
		goto a3
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto F
	}
	goto x
aL:
	if t&4398046511104 != 0 {
		aU = b + 2560
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto z
D:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ch
	goto E
a2:
	if u&4398046511104 != 0 {
		aV = b + 2288
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hR
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = kr
	T = i
	goto aN
a3:
	if ci == 0 {
		goto F
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hT
	eN = Fn10003(m, b+1240)
	a = m.M
	if eN != 0 {
		goto x
	}
	goto F
aS:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aZ)
	goto aT
aU:
	if cp == 0 {
		goto X
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = id
	eV = Fn10003(m, b+1096)
	a = m.M
	if eV != 0 {
		f = j
		goto b
	}
	goto X
C:
	ai = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto Y
aV:
	if base.F64_ge(E, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto C
	}
a4:
	ii = Fn9997(m, E)
	a = m.M
	ai = ii
	goto Y
aW:
	cs = 9221120237041090560
	goto aX
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a4)
	a5 = d + a4
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+32)))
	kC = *(*float64)(unsafe.Add(a, uint32(a5)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iZ
	Fn10157(m, b+2560, b+680, 135424, 5209584)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cN
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i1
	Fn10157(m, b+2688, b+664, 594632, 5209656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i3
	Fn10157(m, b+2560, b+648, 183536, 5209728)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cP
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i5
	Fn10157(m, b+2560, b+632, 111736, 5209800)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cR
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i6
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = d + a6
	kD = *(*float64)(unsafe.Add(a, uint32(a7)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = kD
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cS
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i7
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	Fn10157(m, b+2560, b+616, 261408, 5209872)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	a8 = 2
	Fn9120(m, b+2576, a8)
	a = m.M
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	z = d + base.I32_trunc_sat_f64_u(kG)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(i8)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = kF
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = kE
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if a9 != 0 {
		goto a5
	}
	fp = Fn10115(m, 683456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(fp)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jb
	Fn9394(m, b+2560, b+600, 2440824, b+584)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
a6:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jj
	Fn9876(m, b+2560, b+568, b+552, b+536, b+520)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jl
	Fn10157(m, b+2560, b+504, 3152, 5209944)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	Fn10157(m, b+2560, b+488, 597000, 5210016)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	Fn10157(m, b+2560, b+472, 596928, 5210088)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = al
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jm
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dD
	ba = base.I32_wrap_i64(al)
	if uint32(ba) < 3 {
		goto a7
	}
	Fn10056(m, J)
	a = m.M
a7:
	cY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cY
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bb)
	bc = d + bb
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bc)+32)))
	kH = *(*float64)(unsafe.Add(a, uint32(bc)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jn
	Fn10157(m, b+2560, b+456, 683488, 5210160)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c0
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jp
	V = Fn10114(m, J, 1)
	a = m.M
	bd = d + V
	*(*uint8)(unsafe.Add(a, uint32(bd)+16)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(V)
	fw = Fn10113(m, as+8240, V)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(fw)
	c2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jw
	Fn9876(m, b+2560, b+440, b+424, b+408, b+392)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	i = T
	cg = cY
	dw = base.F64_convert_i32_u(a6)
	goto V
a5:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(a9)
	goto a6
q:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = db
	goto r
p:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if jL != 0 {
		goto a8
	}
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.I32_trunc_sat_f64_u(kK) == 0 {
		h = C
		goto S
	}
a8:
	Fn10117(m)
	a = m.M
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jN
	Fn9116(m, b+2560, b+248)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	h = C
	goto S
au:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jG
	Fn9207(m, b+2560, b+280)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jI
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	X = d + base.I32_trunc_sat_f64_u(kJ)
	fE = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fE) < 3 {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(fF) <= 2 {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+fG)+16))
	if w == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(w) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = w
H:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(da+-1) {
		goto ba
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		l = g
		goto s
	}
	goto p
av:
	if v&4398046511104 != 0 {
		bg = b + 2560
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto r
G:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c9
	goto H
a9:
	if w&4398046511104 != 0 {
		bh = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto H
ba:
	if da == 0 {
		l = g
		goto s
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jK
	fH = Fn10003(m, b+264)
	a = m.M
	if fH == 0 {
		l = g
		goto s
	}
	goto p
t:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dj
	goto u
ax:
	if bk&-129 != 67 {
		goto bb
	}
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = df
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jS
	dg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	Fn9060(m, b+2672, b+184, b+168)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto T
ay:
	if x&4398046511104 != 0 {
		bm = b + 2560
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto u
bb:
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dh
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = di
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di
	Fn9878(m, b+2560, b+216, b+200)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jW
	goto T
aA:
	if do == 0 {
		g = l
		goto c
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j8
	fT = Fn10003(m, b+72)
	a = m.M
	if fT == 0 {
		g = l
		goto c
	}
	goto U
	goto U
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cP, b, cQ, cR, cS, cT, cU, e, k, cV, cW, cX, cY, cZ, c0, c1 int32
	var ax, c2, c3, c4, c5, W, t, c6, ay, c7, c8, c9, da, db, dc, az int32
	var aA, aB, aC, l, aD, aE, dd, de, df, dg, dh, di, dj, aF, aG, aH int32
	var f, dk, dl, aI, dm, dn, do, dp, dq, dr, C, D, aJ, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, n, g, dE, dF, dG, aK, aL int32
	var dH, dI, dJ, aM, aN, aO, h, dK, dL, aP, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, E, F, aQ, dV, dW, dX, dY, dZ, aR, aS, d0, d1, d2 int32
	var d3, d4, d5, d6, d, j, d7, d8, d9, aT, aU, ea, eb, ec, aV, aW int32
	var aX, i, ed, ee, aY, ef, eg, eh, ei, aZ, u, ej, a0, ek, el, em int32
	var a1, v, en, a2, eo, ep, eq, G, H, a3, er, es, a4, w, et, a5 int32
	var eu, ev, ew, ex, ey, a6, a7, ez, eA, eB, eC, eD, x, X, eE, eF int32
	var a8, a9, eG, eH, eI, eJ, eK, eL, eM, Y, o, eN, ba, eO, eP, eQ int32
	var eR, eS, eT, bb, p, bc, bd, eU, eV, eW, eX int32
	var c, eY, eZ, e0, e1, e2, e3, be, e4, e5, bf, e6, bg, bh, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, bi, ff, bj, bk, fg, fh, bl, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, bm, bn, bo, fu, bp, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, Z, bq, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var br, bs, f1, f2, bt, bu, I, bv, f3, J, f4, f5, f6, bw, f7, f8 int64
	var f9, ga, gb, bx, by, bz, bA, bB, gc, gd, ge, gf, gg, gh, bC, gi int64
	var gj, gk, gl, gm, bD, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	var bE, gz, gA, gB, gC, gD, gE, gF, gG, bF, gH, gI, gJ, gK, bG, bH int64
	var gL, gM, bI, gN, gO, bJ, gP, gQ, gR, gS, gT, gU, gV, K, bK, gW int64
	var L, gX, gY, gZ, g0, g1, g2, g3, g4, g5, N, g6, O, g7, g8, g9 int64
	var bL, ha, hb, hc, bM, bN, hd, he, bO, bP, bQ, aa, ab, hf, hg, hh int64
	var hi, hj, hk, bR, hl, hm, hn, ho, hp, hq, hr, bS, hs, ht, hu, hv int64
	var hw, hx, hy, bT, hz, hA, hB, bU, bV, z, hC, bW, hD, ac, bX, q int64
	var P, bY, bZ, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, b0, b1 int64
	var hP, hQ, b2, hR, hS, b3, hT, hU, hV, hW, hX, hY, hZ, Q, b4, h0 int64
	var R, h1, h2, h3, h4, h5, h6, h7, h8, h9, S, b5, ia, T, ib, ic int64
	var id, b6, ie, ig, ih, ii, ij, b7, b8, b9, ik, il, im, in, io, ip int64
	var iq, ca, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int64
	var cb, iF, iG, iH, iI, iJ, cc, iK, iL, iM, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, cd, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, ce, i6 int64
	var i7, i8, cf, cg, A, i9, ja, ad, ch, ci, jb, jc, jd, je, cj, r int64
	var U, ck, cl, jf, jg, jh, ji, jj, jk, jl, jm, jn, cm, jo, ae, af int64
	var cn, co, cp, cq, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var cr, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, cs, ct, cu, jL, jM int64
	var cv, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int64
	var j2, V, ag, cw, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, cx int64
	var cy, cz, B, ki, kj, kk, kl, km, cA, cB, cC, kn, ah, ko, ai, kp float64
	var kq, kr, cD, ks, cE, cF, cG, cH, cI, cJ, s, kt, aj, ku, ak, al float64
	var kv, am, kw, kx, ky, cK, kz, kA, an, kB, ao, cL, cM, y, kC, ap float64
	var kD, aq, ar, kE, as, kF, kG, kH, cN, kI, kJ, kK, kL, kM, kN, kO float64
	var kP, at, kQ, au, cO, kR, kS, kT, kU, kV, kW, kX, av, aw, kY float64
	cP = m.G0
	b = cP - 5776
	m.G0 = b
	if 33030144 <= uint32(b+3728) {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cQ-(b+3728)) < 131073 {
		goto g
	}
	Fn8678(m, b+3728)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eZ
	Fn10157(m, b+3712, b+2592, 104176, 4544160)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = e3
	Fn9881(m, b+3184, b+2576, b+2560)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if 1 < uint64(be+-1) {
		goto t
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto h
	}
i:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gu
	Fn10157(m, b+3680, b+1824, 106216, 4545240)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gy
	Fn9881(m, b+3040, b+1808, b+1792)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bE+-1) {
		goto u
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = s
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	kt = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bJ
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gP
	Fn10157(m, b+3632, b+1632, 593608, 4545456)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gT
	Fn10157(m, b+3600, b+1616, 214592, 4545528)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gV
	Fn10157(m, b+3584, b+1600, 128032, 4545600)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if K == 0 {
		goto v
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if K != 7 {
		L = K
		ak = aj
		goto j
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		L = K
		ak = aj
		goto j
	}
v:
	bK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bK
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(aK)
	aL = n + aK
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[27]))))
	ku = *(*float64)(unsafe.Add(a, uint32(aL)+uint32(_consts[28])))
	L = gW
	ak = ku
j:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = L
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = L
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g1
	Fn9870(m, b+3552, b+1584, b+1568, b+1552)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g3
	Fn10157(m, b+3536, b+1536, 214592, 4545672)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g5
	Fn10157(m, b+3520, b+1520, 128032, 4545744)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if N == 0 {
		goto w
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if N != 7 {
		O = N
		am = al
		goto k
	}
	if base.I32_trunc_sat_f64_u(al) != 0 {
		O = N
		am = al
		goto k
	}
w:
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(aM)
	aN = n + aM
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[27]))))
	kv = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[28])))
	O = g6
	am = kv
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = O
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = g7
	aO = 5
	Fn9120(m, b+3472, aO)
	a = m.M
	kw = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	h = n + base.I32_trunc_sat_f64_u(kw)
	dK = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681760093488807936
	kx = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = kx
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(g8)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	dL = 707
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(dL)
	ky = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ky
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(g9)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if aP != 0 {
		goto x
	}
	dM = Fn10115(m, 593632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(dM)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bL
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hc
	Fn9394(m, b+3168, b+1504, 2347368, b+1488)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
y:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bM
	Fn10157(m, b+3648, b+1472, 183536, 2347656)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = he
	Fn5680(m, b+3168, dP, b+1456)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = s
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bO
	cK = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = cK
	if bO != 72 {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(cK))+12))
	if dR == 0 {
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bP
	Fn10157(m, b+3168, b+1376, 111680, 4546176)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hi
	Fn9870(m, b+3616, b+1360, b+1344, b+1328)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
B:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hp
C:
	bT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = s
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hz
	kA = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = kA
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hB
	Fn10157(m, b+3168, b+1264, 214592, 4608456)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bU
	Fn10157(m, b+3168, b+1248, 128032, 4608528)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = z
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hC
	if z == 0 {
		goto D
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if z != 7 {
		ac = z
		ao = an
		goto l
	}
	if base.I32_trunc_sat_f64_u(an) != 0 {
		ac = z
		ao = an
		goto l
	}
D:
	bW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bW
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(aR)
	aS = n + aR
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[27]))))
	kB = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[28])))
	ac = hD
	ao = kB
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = ao
	d0 = *(*int32)(unsafe.Add(a, _consts[24]))
	d1 = Fn10113(m, d0+7523, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(d1)
	bX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bX
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = q
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = P
	bY = 4693358291894403072
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = P
	bZ = 4693421170215616512
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bZ
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = q
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bY
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bZ
	Fn2490(m, b+3168, b+1232, d2, b+1216, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
b:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	m.G0 = b + 5776
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = B
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = e + l1
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	ki = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bf
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e6
	Fn10157(m, b+3648, b+2528, 593288, 4544232)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fa
	Fn9870(m, b+3696, b+2512, b+2496, b+2480)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fc
	Fn10157(m, b+3680, b+2464, 139696, 4544304)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fe
	cY = Fn10129(m, b+2448, 102208, 10)
	a = m.M
	if cY != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = B
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	kj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ff
	Fn10157(m, b+3632, b+2176, 262976, 4544376)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bj
	Fn10157(m, b+3600, b+2160, 593312, 4544448)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = B
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = e + c1
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+1104)))
	kk = *(*float64)(unsafe.Add(a, uint32(ax)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bl
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fi
	Fn10157(m, b+3520, b+2144, 465008, 4544520)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fm
	Fn10157(m, b+3488, b+2128, 214592, 4544592)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fo
	Fn10157(m, b+3472, b+2112, 368, 4544664)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if fp&4294967167 != 67 {
		goto F
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fr
G:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4693344341840625664
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4681425292198150144
	W = 3
	Fn10143(m, b+3168, W, b+3120)
	a = m.M
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	Fn9120(m, b+3440, W)
	a = m.M
	km = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	t = e + base.I32_trunc_sat_f64_u(km)
	c6 = 50115
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(c6)
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(fu)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4693343929523765248
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 4693344066962718720
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = kl
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(W)
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if ay != 0 {
		goto H
	}
	c7 = Fn10115(m, 593456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(c7)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bp
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fx
	Fn9394(m, b+3168, b+2080, 2347152, b+2064)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
I:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fD
	Fn9870(m, b+3424, b+2048, b+2032, b+2016)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fF
	Fn10157(m, b+3408, b+2000, 593496, 4544736)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fH
	Fn10157(m, b+3376, b+1984, 214592, 4544808)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fJ
	Fn10157(m, b+3360, b+1968, 128032, 4544880)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if base.B2i32(Z == 0) == 0 {
		goto J
	}
	cC = float64(0)
	aB = 7
K:
	aC = 3
	Fn9120(m, b+3328, aC)
	a = m.M
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	l = e + base.I32_trunc_sat_f64_u(kn)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(aB)
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = cC
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 4693344066962718720
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aC)
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if aE != 0 {
		goto L
	}
	dd = Fn10115(m, 593512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(dd)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bq
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fM
	Fn9394(m, b+3168, b+1952, 2347224, b+1936)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
M:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fS
	Fn9870(m, b+3312, b+1920, b+1904, b+1888)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fY
	Fn9870(m, b+3168, b+1872, b+1856, b+1840)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
t:
	if be == 0 {
		goto i
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e5
	cU = Fn10003(m, b+2544)
	a = m.M
	if cU == 0 {
		goto i
	}
	goto h
E:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f0
	Fn10157(m, b+3168, b+2432, 183536, 4544952)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = br
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f2
	Fn10157(m, b+3168, b+2416, 214592, 4545024)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bt
	Fn10157(m, b+3632, b+2400, 128032, 4545096)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if I == 0 {
		goto N
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if I != 7 {
		J = I
		ai = ah
		goto m
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		J = I
		ai = ah
		goto m
	}
N:
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bv
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aF)
	aG = e + aF
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[27]))))
	ko = *(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	J = f3
	ai = ko
m:
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = J
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = f4
	aH = 5
	Fn9120(m, b+3584, aH)
	a = m.M
	kp = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	f = e + base.I32_trunc_sat_f64_u(kp)
	dk = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dk)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	kq = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = kq
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(f5)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	dl = 707
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(dl)
	kr = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = kr
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(f6)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if aI != 0 {
		goto O
	}
	dm = Fn10115(m, 593552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(dm)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bw
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f9
	Fn9394(m, b+3168, b+2384, 2347296, b+2368)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = B
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gb
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	cD = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bx
	if bx != 72 {
		goto Q
	}
	do = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cD))+12))
	if do == 0 {
		goto R
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = by
	Fn10157(m, b+3600, b+2288, 111680, 4545168)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bA
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gf
	Fn9870(m, b+3168, b+2272, b+2256, b+2240)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
F:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ft
	Fn9072(m, b+3168, b+2096)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ay)
	goto I
J:
	cA = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	az = base.B2i32(Z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0)
	if az != 0 {
		goto S
	}
	cB = float64(0)
T:
	if az != 0 {
		goto U
	}
	aA = 7
V:
	cC = cB
	aB = aA
	goto K
S:
	cB = cA
	goto T
U:
	aA = base.I32_wrap_i64(Z)
	goto V
L:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aE)
	goto M
O:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aI)
	goto P
Q:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gm
	Fn10157(m, b+3168, b+2352, 111680, 6259416)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = ks
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bD
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gs
	Fn9870(m, b+3168, b+2336, b+2320, b+2304)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
R:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	C = Fn10049(m, dr, 72)
	a = m.M
	D = e + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gh
	Fn10109(m, C, aJ, b+2224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(C)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bC
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gk
	Fn9301(m, b+3168, b+2208, b+2192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
e:
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hO
	Fn10157(m, b+3168, b+1088, 106976, 4608600)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b0
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hQ
	Fn9881(m, b+2896, b+1072, b+1056)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(b2+-1) {
		goto W
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 37
	cO = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = cO
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	X = x + l1
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	kR = *(*float64)(unsafe.Add(a, uint32(X)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jo
	Fn10157(m, b+3168, b+384, 262976, 4609320)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	Fn10157(m, b+3168, b+368, 593312, 4609392)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = co
	cp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cp
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(a8)
	a9 = x + a8
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+1104)))
	kS = *(*float64)(unsafe.Add(a, uint32(a9)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jp
	Fn10157(m, b+3504, b+352, 465008, 4609464)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jt
	Fn10157(m, b+3472, b+336, 214592, 4609536)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jv
	Fn10157(m, b+3456, b+320, 97528, 4609608)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if jw&4294967167 != 67 {
		goto X
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jy
Y:
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 4693515796935081984
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jB
	kT = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4693515659496128512
	Fn10143(m, b+3440, 3, b+2688)
	a = m.M
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jD
	Fn10157(m, b+3424, b+288, 214592, 4609680)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jF
	Fn10157(m, b+3408, b+272, 97528, 4609752)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if jG&4294967167 != 67 {
		goto Z
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jI
aa:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4693515934374035456
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4693515796935081984
	Y = 3
	Fn10143(m, b+3376, Y, b+2640)
	a = m.M
	Fn9120(m, b+3360, Y)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	o = x + base.I32_trunc_sat_f64_u(kU)
	eN = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693368118779576320
	kV = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = kV
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(jL)
	kW = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = kW
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(jM)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(Y)
	ba = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	if ba != 0 {
		goto ab
	}
	eO = Fn10115(m, 613392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(eO)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jP
	Fn9394(m, b+3168, b+240, 2369976, b+224)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
ac:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jV
	Fn9870(m, b+3344, b+208, b+192, b+176)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jX
	Fn10157(m, b+3168, b+160, 593496, 4609824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jY
	kX = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = kX
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j0
	Fn10157(m, b+3312, b+144, 214592, 4609896)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j2
	Fn10157(m, b+3232, b+128, 128032, 4609968)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if V == 0 {
		goto ad
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if V != 7 {
		ag = V
		aw = av
		goto p
	}
	if base.I32_trunc_sat_f64_u(av) != 0 {
		ag = V
		aw = av
		goto p
	}
ad:
	ag = 7
	aw = float64(0)
p:
	bb = 3
	Fn9120(m, b+3216, bb)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	p = x + base.I32_trunc_sat_f64_u(kY)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(ag)
	bc = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 4693516552849326080
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bb)
	bd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	if bd != 0 {
		goto ae
	}
	eU = Fn10115(m, 613464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(eU)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j5
	Fn9394(m, b+3168, b+112, 2370048, b+96)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
af:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kb
	Fn9870(m, b+3200, b+80, b+64, b+48)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kh
	Fn9870(m, b+3168, b+32, b+16, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
d:
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gC
	Fn10157(m, b+3664, b+1760, 97720, 4545312)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gG
	Fn9881(m, b+3024, b+1744, b+1728)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(bF+-1) {
		goto ag
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) != 1 {
		goto f
	}
	goto c
u:
	if bE == 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gA
	dx = Fn10003(m, b+1776)
	a = m.M
	if dx != 0 {
		goto c
	}
	goto d
f:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gK
	Fn10157(m, b+3168, b+1696, 97936, 4545384)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bG
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gM
	Fn9881(m, b+3008, b+1680, b+1664)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(bI+-1) {
		goto ah
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto c
	}
	goto e
ag:
	if bF == 0 {
		goto f
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gI
	dA = Fn10003(m, b+1712)
	a = m.M
	if dA != 0 {
		goto c
	}
	goto f
ah:
	if bI == 0 {
		goto e
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gO
	dD = Fn10003(m, b+1648)
	a = m.M
	if dD == 0 {
		goto e
	}
	goto c
x:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aP)
	goto y
z:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hr
	Fn10157(m, b+3168, b+1440, 111680, 6259488)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = kz
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bS
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hw
	Fn9870(m, b+3168, b+1424, b+1408, b+1392)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hy
	goto C
A:
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	E = Fn10049(m, dU, 72)
	a = m.M
	F = n + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hk
	Fn10109(m, E, aQ, b+1312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(E)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bR
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hn
	Fn9301(m, b+3616, b+1296, b+1280)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto B
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = y
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l1
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	kC = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b3
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hT
	Fn10157(m, b+3616, b+1024, 593608, 4608672)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hX
	Fn10157(m, b+3584, b+1008, 214592, 4608744)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hZ
	Fn10157(m, b+3568, b+992, 128032, 4608816)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if Q == 0 {
		goto ai
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if Q != 7 {
		R = Q
		aq = ap
		goto q
	}
	if base.I32_trunc_sat_f64_u(ap) != 0 {
		R = Q
		aq = ap
		goto q
	}
ai:
	b4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = b4
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(aT)
	aU = d + aT
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[27]))))
	kD = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[28])))
	R = h0
	aq = kD
q:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = R
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h5
	Fn9870(m, b+3536, b+976, b+960, b+944)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h7
	Fn10157(m, b+3520, b+928, 214592, 4608888)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h9
	Fn10157(m, b+3504, b+912, 128032, 4608960)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if S == 0 {
		goto aj
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if S != 7 {
		T = S
		as = ar
		goto r
	}
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		T = S
		as = ar
		goto r
	}
aj:
	b5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = b5
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(aV)
	aW = d + aV
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[27]))))
	kE = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	T = ia
	as = kE
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = T
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ib
	aX = 5
	Fn9120(m, b+3456, aX)
	a = m.M
	kF = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	i = d + base.I32_trunc_sat_f64_u(kF)
	ed = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ed)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681760093488807936
	kG = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kG
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4693342142817370112
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ic)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	ee = 707
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(ee)
	kH = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = kH
	id = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(id)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if aY != 0 {
		goto ak
	}
	ef = Fn10115(m, 613208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(ef)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ih
	Fn9394(m, b+3168, b+896, 2369760, b+880)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = y
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ij
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	cN = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b7
	if b7 != 72 {
		goto am
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cN))+12))
	if eh == 0 {
		goto an
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	Fn10157(m, b+3168, b+768, 111680, 4609032)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = in
	aZ = 2
	Fn9120(m, b+3168, aZ)
	a = m.M
	io = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ip
	kI = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	u = d + base.I32_trunc_sat_f64_u(kI)
	ej = 195
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4693371692192366592
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = kJ
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(iq)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if a0 != 0 {
		goto ao
	}
	ek = Fn10115(m, 613264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(ek)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = it
	Fn9394(m, b+3168, b+752, 2369832, b+736)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
ap:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iz
	Fn9870(m, b+3600, b+720, b+704, b+688)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aq:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = iO
ar:
	ce = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = y
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i6
	kP = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = kP
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i8
	Fn10157(m, b+3168, b+592, 214592, 4609176)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	Fn10157(m, b+3168, b+576, 128032, 4609248)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = A
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = i9
	if A == 0 {
		goto as
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if A != 7 {
		ad = A
		au = at
		goto s
	}
	if base.I32_trunc_sat_f64_u(at) != 0 {
		ad = A
		au = at
		goto s
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(a6)
	a7 = d + a6
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[27]))))
	kQ = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[28])))
	ad = ja
	au = kQ
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = au
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ch
	ci = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ci
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jb
	Fn9900(m, b+3168, b+560, b+544)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = je
	eA = *(*int32)(unsafe.Add(a, _consts[24]))
	eB = Fn10113(m, eA+7523, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(eB)
	cj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cj
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = r
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = U
	ck = 4693358291894403072
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = U
	cl = 4693421170215616512
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cl
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	Fn2490(m, b+3168, b+528, eC, b+512, b+496, b+480, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto b
W:
	if b2 == 0 {
		goto o
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hS
	d6 = Fn10003(m, b+1040)
	a = m.M
	if d6 == 0 {
		goto o
	}
	goto n
ak:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aY)
	goto al
am:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iQ
	Fn10157(m, b+3168, b+864, 111680, 6265248)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = iR
	kM = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = kM
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iT
	a4 = 2
	Fn9120(m, b+3232, a4)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	w = d + base.I32_trunc_sat_f64_u(kN)
	et = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(et)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4693371692192366592
	kO = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = kO
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(iU)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if a5 != 0 {
		goto at
	}
	eu = Fn10115(m, 905472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(eu)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iX
	Fn9394(m, b+3168, b+848, 4609104, b+832)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
au:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i3
	Fn9870(m, b+3168, b+816, b+800, b+784)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = i5
	goto ar
an:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = iB
	a1 = 2
	Fn9120(m, b+3168, a1)
	a = m.M
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iD
	kK = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	v = d + base.I32_trunc_sat_f64_u(kK)
	en = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4693371692192366592
	kL = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = kL
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(iE)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if a2 != 0 {
		goto av
	}
	eo = Fn10115(m, 613296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(eo)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iH
	Fn9394(m, b+3168, b+672, 2369904, b+656)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
aw:
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	G = Fn10049(m, eq, 72)
	a = m.M
	H = d + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iJ
	Fn10109(m, G, a3, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(G)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iM
	Fn9301(m, b+3600, b+624, b+608)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aq
ao:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(a0)
	goto ap
av:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(a2)
	goto aw
at:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(a5)
	goto au
X:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jA
	Fn9072(m, b+3168, b+304)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto Y
Z:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jK
	Fn9072(m, b+3168, b+256)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ba)
	goto ac
ae:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bd)
	goto af
}
func Fn8552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aq, b, ar, as, l, y, at, n, au, av, aw, ax, ay, az, aA, aB int32
	var aC, z, A, c, B, aD, aE int32
	var C, aF, aG, aH, aI, o, D, E, F, G, H, I, aJ, aK, k, J int64
	var K, L, N, aL, p, O, P, Q, aM, q, R, S, T, aN, r, U int64
	var V, W, aO, s, X, Y, Z, aP, t, aa, ab, ac, aQ, u, ad, ae int64
	var af, aR, v, aS, aT, aU, aV, aW, aX, ag, aY, aZ, a0, a1, w, a2 int64
	var ah, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, ai, aj, bl, bm, ak, bn, bo, bp, bq, br, bs, bt, al int64
	var bu, bv, bw int64
	var bx, d, e, f, g, h, i, am, an, j, by, x, bz, ao, ap, bA float64
	var bB, bC float64
	aq = m.G0
	b = aq - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+512)) < 131073 {
		goto j
	}
	Fn8678(m, b+512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	y = l + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	bx = *(*float64)(unsafe.Add(a, uint32(y)+24))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	D = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l9)))
	E = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l7)))
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(I+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(l8)))
	an = float64(0)
	n = base.F64_gt(am, an) | base.F64_lt(am, an) ^ 1
k:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto b
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	p = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	O = o + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	q = Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	R = H + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	r = T
n:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	U = G + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	s = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	X = F + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	t = Z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	aa = E + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	ab = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ab) {
		goto M
	}
	ac = ab
N:
	u = ac
q:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ad = D + -1
	if 3 < uint64(ad) {
		goto h
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	ae = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ae) {
		goto P
	}
	af = ae
Q:
	v = af
r:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(n) | -2234207627640832
	Fn9895(m, b+480, b+256, b+240, b+224, 10, b+336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ag == 0 {
		goto s
	}
	if ag != 7 {
		goto R
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto s
	}
R:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn10157(m, b+320, b+208, 125408, 2695560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn10157(m, b+320, b+192, 125312, 2695632)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+320))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	*(*float64)(unsafe.Add(a, uint32(l3))) = bz
	if base.I32_wrap_i64(w) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(ah+-1) {
		goto S
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l8)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto t
	}
u:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(ai) != 4 {
		goto T
	}
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9070(m, b+464, 1, b+48, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
U:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bq
i:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = x
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	A = 2
	Fn9120(m, l0, A)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = l + base.I32_trunc_sat_f64_u(bB)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = x
	bC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bC
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bt)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	if B != 0 {
		goto V
	}
	aD = Fn10115(m, 125664)
	a = m.M
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(aD)
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9394(m, b+320, b+16, 2102928, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
W:
	m.G0 = b + 2560
	return
a:
	return
v:
	if base.B2i32(I == 0) != 0 {
		n = 1
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	at = Fn10003(m, b+272)
	a = m.M
	n = base.B2i32(at == 0)
	goto k
b:
	p = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
w:
	if base.F64_ge(j, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
X:
	aL = Fn9997(m, j)
	a = m.M
	p = aL
	goto l
x:
	N = 9221120237041090560
	goto y
c:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
Y:
	aM = Fn9997(m, i)
	a = m.M
	q = aM
	goto m
A:
	Q = 9221120237041090560
	goto B
d:
	r = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	aN = Fn9997(m, h)
	a = m.M
	r = aN
	goto n
D:
	T = 9221120237041090560
	goto E
e:
	s = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto o
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
aa:
	aO = Fn9997(m, g)
	a = m.M
	s = aO
	goto o
G:
	W = 9221120237041090560
	goto H
f:
	t = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto p
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
ab:
	aP = Fn9997(m, f)
	a = m.M
	t = aP
	goto p
J:
	Z = 9221120237041090560
	goto K
g:
	u = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
L:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto g
	}
ac:
	aQ = Fn9997(m, e)
	a = m.M
	u = aQ
	goto q
M:
	ac = 9221120237041090560
	goto N
h:
	v = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto r
O:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto h
	}
ad:
	aR = Fn9997(m, d)
	a = m.M
	v = aR
	goto r
P:
	af = 9221120237041090560
	goto Q
s:
	Fn10017(m, 42, 96968)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn10157(m, b+448, b+160, 125272, 2695704)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l9)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn9933(m, b+320, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
S:
	if ah == 0 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	ax = Fn10003(m, b+176)
	a = m.M
	if ax == 0 {
		goto u
	}
	goto t
T:
	if ai == 1 {
		z = b + 496
		goto ae
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	Fn9067(m, b+320, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = b + 320
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bA = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bA, float64(-1))
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto W
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, d4, y, d5, kR, kS, kT, kU, d6, d7, kV, kW, d8, kX, kY, kZ int64
	var k0, k1, k2, bU, k3, k4, k5, k6, bV, d9, ea, k7, k8, k9, ag, la int64
	var lb, lc, ld, eb, ec, le, lf, lg, lh, li, lj, lk, ll, bW, lm, bX int64
	var ed, ee, ln, lo, lp, ah, lq, lr, ls, lt, ef, lu, eg, lv, lw, eh int64
	var lx, ly, lz, lA, lB, lC, lD, lE, ei, ej, lF, lG, lH, lI, lJ, lK int64
	var ek, lL, lM, bY, bZ, el, em, lN, lO, lP, ai, lQ, lR, lS, lT, lU int64
	var lV, b0, lW, en, eo, ep, lX, lY, eq, lZ, l4, er, es, aT, b1, u int64
	var et, l5, l6, eu, ev, ew, ex, l7, l8, l9, ma, mb, k, mc, md, ey int64
	var me, mf, mg, mh, ez, eA, mi, mj, eB, eC, mk, ml, mm, eD, eE, mn int64
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, eF, my, mz, eG, eH, mA int64
	var mB, mC, mD, eI, eJ, eK, eL, mE, b2, mF, mG, mH, mI, b3, e, eM int64
	var mJ, mK, mL, mM, eN, eO, mN, mO, eP, mP, mQ, eQ, mR, mS, mT, mU int64
	var mV, eR, mW, mX, mY, eS, mZ, m0, m1, m2, m3, m4, m5, b4, m6, m7 int64
	var m8, m9, na, eT, eU, nb, nc, aU, nd, ne, nf, ng, nh, ni, nj, nk int64
	var eV, nl, nm, nn, no, np, nq, nr, b5, aj, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, nB, nC, nD, nE, eW, eX, eY, eZ, nF, nG, nH, nI, e0 int64
	var e1, nJ, nK, e2, nL, nM, e3, nN, nO, nP, nQ, nR, e4, nS, nT, b6 int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, b7, n6, b8, n7 int64
	var n8, e5, n9, oa, ob, oc, od, oe, of, og, e6, oh, oi, e7, oj, ok int64
	var ol, om, on, oo, op, oq, or, os, b9, ot, ou, ov, ow int64
	var ox, b, B, t, e8, C, e9, D, c, ca, fa, fb, fc, fd, ak, fe int32
	var cb, cc, ff, fg, fh, fi, cd, aV, al, fj, fk, fl, ce, cf, fm, fn int32
	var fo, fp, fq, cg, aW, fr, fs, oy, ft, aX, ch, oz, fu, z, fv, fw int32
	var E, am, fx, aY, fy, oA, fz, an, ci, oB, fA, oC, fB, fC, oD, fD int32
	var aZ, oE, cj, ck, a0, fE, fF, oF, a1, cl, a2, oG, fG, ao, fH, fI int32
	var oH, fJ, fK, oI, fL, cm, oJ, oK, fM, cn, fN, fO, ap, fP, oL, oM int32
	var co, cp, cq, oN, fQ, oO, aq, oP, fR, fS, fT, fU, F, oQ, cr, cs int32
	var oR, fV, G, ct, fW, fX, a3, a4, cu, oS, fY, a5, cv, H, oT, oU int32
	var oV, oW, oX, ar, fZ, a6, cw, oY, f0, f1, f2, f3, oZ, cx, f4, f5 int32
	var f6, f7, f8, f9, ga, o0, gb, gc, gd, cy, o1, a7, ge, o2, gf, gg int32
	var o3, gh, gi, cz, cA, o4, gj, cB, gk, o5, as, gl, o6, p, gm, gn int32
	var o7, gp, gq, gr, o8, gs, gt, o9, gu, gv, pa, pb, pc, gw, pd, pe int32
	var cC, pf, pg, ph, cD, pi, pj, gx, pk, pl, pm, pn, gy, po, pp, pq int32
	var gz, pr, ps, pt, pu, gA, pv, pw, px, gB, gC, gD, py, a8, pz, gE int32
	var pA, cE, gF, cF, pB, pC, pD, pE, pF, pG, gG, pH, gH, gI, gJ, pI int32
	var pJ, at, cG, cH, gK, I, a9, gL, gM, gN, gO, au, gP, cI, cJ, gQ int32
	var gR, gS, gT, cK, ba, av, gU, gV, gW, cL, cM, gX, gY, gZ, g0, g1 int32
	var cN, bb, g2, g3, pK, g4, bc, cO, pL, g5, A, g6, g7, aw, bd, pM int32
	var pN, h, v, q, pO, n, J, be, pP, cP, ax, g8, g9, ha, hb, bf int32
	var hc, pQ, pR, hd, he, ay, cQ, pS, hf, pT, hg, hh, pU, hi, bg, pV int32
	var cR, cS, bh, hj, hk, pW, bi, cT, bj, pX, hl, az, hm, hn, pY, ho int32
	var hp, pZ, hq, cU, p0, p1, hr, cV, hs, ht, aA, hu, p2, p3, cW, cX int32
	var cY, p4, hv, p5, K, p6, hw, hx, hy, p7, p8, hz, bk, p9, qa, hA int32
	var hB, hC, hD, hE, hF, hG, L, qb, cZ, c0, qc, hH, N, c1, hI, hJ int32
	var bl, bm, c2, qd, hK, bn, c3, O, qe, qf, qg, qh, qi, aB, hL, bo int32
	var c4, qj, hM, hN, hO, hP, qk, c5, hQ, hR, hS, hT, hU, hV, hW, ql int32
	var hX, hY, hZ, c6, qm, h0, h1, qn, h2, h3, qo, P, qp, w, qq, qr int32
	var c7, qs, qt, qu, qv, c8, c9, qw, qx, qy, qz, h4, r, h5, h6, h7 int32
	var h8, h9, qA, ia, ib, qB, ic, qC, bp, qD, id, qE, ie, ig, qF, qG int32
	var qH, ih, qI, da, d, Q, i, R, bq, qJ, db, aC, ii, ij, ik, il int32
	var br, im, qK, qL, in, io, aD, dc, qM, ip, qN, iq, ir, qO, is, bs int32
	var qP, dd, de, bt, it, iu, qQ, bu, df, bv, qR, iv, aE, iw, ix, qS int32
	var iy, iz, qT, iA, dg, qU, qV, iB, dh, iC, iD, aF, iE, qW, qX, di int32
	var dj, dk, qY, iF, qZ, S, q0, iG, q1, q2, q3, bw, dl, q4, q5, iH int32
	var iI, iJ, iK, iL, T, q6, dm, dn, q7, iM, U, do, iN, iO, bx, by int32
	var dp, q8, iP, bz, dq, V, q9, ra, rb, rc, rd, aG, iQ, bA, dr, re int32
	var iR, iS, iT, iU, rf, ds, iV, iW, iX, iY, iZ, i0, i1, rg, i2, i3 int32
	var i4, dt, rh, i5, bB, ri, i6, i7, rj, i8, i9, du, ja, rk, rl, rm int32
	var rn, jb, ro, jc, rp, rq, rr, rs, jd, rt, ru, je, jf, rv, bC, rw int32
	var jg, dv, jh, rx, aH, ji, jj, jk, ry, rz, jl, jm, rA, rB, rC, jn int32
	var rD, rE, W, jo, jp, f, dw, X, bD, rF, dx, aI, jq, bE, jr, rG int32
	var rH, js, jt, aJ, dy, rI, ju, rJ, jv, jw, rK, jx, bF, rL, dz, dA int32
	var bG, jy, jz, rM, bH, dB, bI, rN, jA, aK, jB, jC, rO, jD, jE, rP int32
	var jF, dC, rQ, rR, jG, dD, jH, jI, aL, jJ, rS, rT, dE, dF, dG, rU int32
	var jK, rV, Y, rW, jL, rX, rY, rZ, bJ, dH, r0, r1, jM, jN, jO, jP int32
	var jQ, Z, r2, dI, dJ, r3, jR, aa, dK, jS, jT, bK, bL, dL, r4, jU int32
	var bM, dM, ab, r5, r6, r7, r8, r9, aM, jV, bN, dN, sa, jW, jX, jY int32
	var jZ, sb, dO, j0, j1, j2, j3, j4, j5, j6, sc, j7, j8, j9, dP, sd int32
	var ka, bO, se, kb, kc, sf, kd, ke, dQ, kf, sg, sh, si, kg, sj, kh int32
	var sk, sl, ki, kj, dR, aN, sm, kk, dS, kl, sn, km, kn, ko, so, sp int32
	var kp, kq, sq, kr, sr, ss, dT, st, su, sv, sw, sx, sy, aO, dU, s int32
	var ks, kt, sz, ku, kv, kw, sA, kx, ky, sB, kz, kA, sC, sD, sE, kB int32
	var sF, sG, dV, sH, sI, sJ, dW, sK, sL, kC, sM, sN, sO, sP, sQ, sR int32
	var kD, bP, sS, aP, ac, sT, sU, kE, dX, sV, bQ, sW, dY, sX, bR, l float64
	var dZ, d0, sY, bS, kF, sZ, d1, kG, x, g, s0, aQ, ad, kH, s1, s2 float64
	var s3, s4, s5, bT, s6, kI, d2, j, s7, aR, ae, s8, s9, ta, kJ, tb float64
	var tc, td, kK, te, kL, d3, tf, aS, af, tg, kM, th, ti, kN, kO, tj float64
	var kP, tk, kQ float64
	_ = qp
	o = 0
	ox = m.G0
	b = ox - 1776
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = o
	kD = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = base.I32_trunc_sat_f64_u(kD)
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_wrap_i64(d4)
	if t != 7 {
		goto c
	}
	if B == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e8 = base.I32_wrap_i64(y)
	if e8&-129 != 67 {
		goto c
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(bP)
	e9 = 2147483647
	if uint32(C) < uint32(e9) {
		goto aR
	}
	D = e9
aS:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(c+C)))
	if e8 != 67 {
		goto aT
	}
	fa = 1
	fb = ca << (uint(fa) % 32)
	if fa <= fb {
		goto aU
	}
	z = 374761393
l:
	fv = (int32(uint32(z)>>15) ^ z) * -2048144777
	fw = (int32(uint32(fv)>>13) ^ fv) * -1028477379
	E = int32(uint32(fw)>>16) ^ fw
	am = c + B
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(am)+6)))
	switch fx {
	case 0:
		goto aV
	case 1:
		goto c
	default:
	}
	fR = *(*int32)(unsafe.Add(a, _consts[40]))
	fS = fx * 24
	fT = fR + fS
	fU = c + fT
	F = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+6)))
	if 11 < uint32(F) {
		goto aW
	}
	if F == 0 {
		goto c
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	cr = 0
	cs = c + oQ + 8
aX:
	oR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if oR == E {
		goto aY
	}
	fV = cr + 1
	if F != fV {
		cr = fV
		cs = cs + 12
		goto aX
	}
c:
	if t != 33 {
		goto aZ
	}
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bV) != 7 {
		ag = bV
		bQ = dX
		goto G
	}
	if base.I32_trunc_sat_f64_u(dX) == 0 {
		ag = bV
		bQ = dX
		goto G
	}
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d9
	ea = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ea
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	Fn9293(m, b+1744, b+96, b+80)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	sV = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	ag = k9
	bQ = sV
G:
	gy = base.I32_wrap_i64(ag)
	if gy != 5 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bQ
H:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ec
	le = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	lg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lj
	Fn9298(m, b+1760, b+48, b+32, b+16, b)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	sW = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_eq(sW, float64(0)) != 0 {
		goto a1
	}
	lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ll
d:
	m.G0 = b + 1776
	return
a2:
	Fn10017(m, 42, 3544)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn10017(m, 42, 3856)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10017(m, 42, 3816)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	D = C
	goto aS
aT:
	cg = D + ca
	if ca < 4 {
		aX = D
		ch = 374761393
		goto a5
	}
	aW = D
	fr = 374761393
a6:
	fs = aW + 4
	oy = *(*int32)(unsafe.Add(a, uint32(c+4+aW)))
	ft = base.I32_rotl(oy*-1028477379+fr, int32(17)) * 668265263
	if aW+8 <= cg {
		aW = fs
		fr = ft
		goto a6
	}
	aX = fs
	ch = ft
a5:
	if cg == aX {
		z = ch
		goto l
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c+aX)+4))
	fu = -1
	z = base.I32_rotl(oz&int32(int64(fu<<(uint((cg-aX)<<3)%32))^int64(fu))*-1028477379+ch, int32(17)) * 668265263
	goto l
aU:
	fc = fb + D
	fd = 0
	ak = D + 2
	fe = fd
	cb = fd
	cc = 374761393
a7:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak+2))))
	fg = int32(int64(ff&255<<(uint(cb)%32)) | int64(fe))
	fh = cb + 8
	if fh != 32 {
		cd = fg
		aV = fh
		al = cc
		goto a8
	}
	fi = 0
	cd = fi
	aV = fi
	al = base.I32_rotl(fg*-1028477379+cc, int32(17)) * 668265263
a8:
	fj = int32(uint32(ff) >> 8)
	if fj == 0 {
		ce = cd
		cf = aV
		goto a9
	}
	fk = int32(int64(fj<<(uint(aV)%32)) | int64(cd))
	fl = aV + 8
	if fl == 32 {
		goto ba
	}
	ce = fk
	cf = fl
a9:
	if fc <= ak {
		goto bb
	}
	fo = ce
	fp = cf
	fq = al
bc:
	ak = ak + 2
	fe = fo
	cb = fp
	cc = fq
	goto a7
bb:
	if cf == 0 {
		z = al
		goto l
	}
	z = base.I32_rotl(ce*-1028477379+al, int32(17)) * 668265263
	goto l
ba:
	fm = base.I32_rotl(fk*-1028477379+al, int32(17)) * 668265263
	fn = 0
	if ak < fc {
		fo = fn
		fp = fn
		fq = fm
		goto bc
	}
	z = fm
	goto l
v:
	kZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k0
	o4 = *(*int32)(unsafe.Add(a, _consts[40]))
	sT = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	gj = c + base.I32_trunc_sat_f64_u(sT)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(gj)+6)))
	if cB != 0 {
		goto bd
	}
	gk = gj + 12
be:
	o5 = *(*int32)(unsafe.Add(a, uint32(gk)))
	as = cA + -1
	if cB != 0 {
		goto bf
	}
	gl = 20
bg:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+o5+as*gl+16))))
	if o6&9 != 8 {
		goto c
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k2
	sU = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	p = base.I32_trunc_sat_f64_u(sU)
	gm = c + p
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kE = *(*float64)(unsafe.Add(a, uint32(l3)))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(gm)+6)))
	if o7 != 0 {
		goto bh
	}
	gp = c + gn + as*20
	*(*uint8)(unsafe.Add(a, uint32(gp)+17)) = uint8(bU)
	*(*float64)(unsafe.Add(a, uint32(gp)+8)) = kE
bi:
	if uint32(base.I32_wrap_i64(bU)) < 3 {
		goto i
	}
	if p == 0 {
		goto i
	}
	o8 = 0
	gs = *(*int32)(unsafe.Add(a, _consts[41]))
	if gs == o8 {
		goto i
	}
	gt = int32(uint32(p) >> 4)
	if uint32(p) < uint32(gs) {
		goto bj
	}
	o9 = *(*int32)(unsafe.Add(a, _consts[42]))
	gu = int32(uint32(p) >> 5)
	gv = o9 + gu&134217472 + gu&224
	k3 = *(*int64)(unsafe.Add(a, uint32(gv)))
	k4 = *(*int64)(unsafe.Add(a, uint32(gv)+16))
	if k3&(int64(1)<<(uint(base.I64_extend_i32_u(gt))%64))&(k4^-1) == 0 {
		goto bk
	}
bj:
	pa = *(*int32)(unsafe.Add(a, _consts[43]))
	pb = 1
	*(*uint8)(unsafe.Add(a, uint32(pa+int32(uint32(p)>>9)))) = uint8(pb)
bk:
	pc = *(*int32)(unsafe.Add(a, _consts[44]))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(pc+gt))))
	if gw == 7 {
		goto i
	}
	if gw == 246 {
		goto i
	}
	pd = 7
	pe = *(*int32)(unsafe.Add(a, _consts[45]))
	cC = int32(uint32(p) >> 13)
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe+cC))))
	switch pf + -1 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
i:
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k6
	goto d
I:
	if cz == 0 {
		goto c
	}
	cA = cz
	goto v
J:
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bn
	}
	gh = 2147483647
bo:
	if base.F64_ne(ac, ac) != 0 {
		goto bp
	}
	gi = gh
bq:
	cz = gi
	goto I
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = kD
	aY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if fy&8 != 0 {
		goto br
	}
	oA = *(*int32)(unsafe.Add(a, uint32(am)))
	fz = oA * 20
	if fz < 1 {
		goto c
	}
	an = aY
bs:
	ci = c + an
	oB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if oB != E {
		goto bt
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if fA == C {
		aq = an
		goto s
	}
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(ci+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d5
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kS
	oC = Fn10130(m, b+1520, b+1504)
	a = m.M
	if oC != 0 {
		aq = an
		goto s
	}
bt:
	fB = an + 20
	if fB < fz+aY {
		an = fB
		goto bs
	}
	goto c
s:
	if aq == 0 {
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ac = base.F64_add(base.F64_div(base.F64_convert_i32_s(aq-oP), float64(20)), float64(1))
	if base.F64_gt(ac, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ac, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cz = base.I32_trunc_sat_f64_s(ac)
	goto I
br:
	if fy&32 == 0 {
		goto bu
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kU
	fC = b + 1760
	oD = 0
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	sS = *(*float64)(unsafe.Add(a, uint32(b+1568)))
	aZ = fD + base.I32_trunc_sat_f64_u(sS)
	oE = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	cj = fD + oE
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+19)))
	a0 = ck & 31
	fE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fF = int32(1) << (uint(ck) % 32)
	if fF < 16 {
		a1 = oD
		goto K
	}
	if 15 < uint32(a0) {
		goto bv
	}
	aP = base.F64_convert_i32_u(int32(5) << (uint(a0) % 32))
bw:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto L
	}
	a1 = base.I32_trunc_sat_f64_s(aP)
K:
	cl = int32(int64(cj) + int64(int32(20)<<(uint(ck)%32)))
	if a1 == 0 {
		goto bx
	}
	base.MemoryFill(m, cl, int32(0), a1)
bx:
	if fE < 1 {
		goto by
	}
	a2 = 0
bz:
	oG = *(*int32)(unsafe.Add(a, uint32(cj+a2*20)))
	fG = oG
bA:
	ao = fG & int32(int64(int32(2)<<(uint(a0)%32))+int64(int32(-1)))
	if fF < 32769 {
		goto bB
	}
	fH = 2
	fI = cl + int32(uint32(ao)>>(uint(fH)%32))*20 + ao<<(uint(fH)%32)&12
	oH = *(*int32)(unsafe.Add(a, uint32(fI)))
	if oH != 0 {
		goto M
	}
	fJ = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	cm = fJ
bC:
	if cm != fE {
		a2 = cm
		goto bz
	}
by:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(fC))) = d6
	*(*int64)(unsafe.Add(a, uint32(fC)+8)) = d6
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	oK = oJ & 223
	*(*uint8)(unsafe.Add(a, uint32(aZ)+4)) = uint8(oK)
bu:
	fM = c + aY
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+19)))
	fN = int32(int64(fM) + int64(int32(20)<<(uint(cn)%32)))
	fO = E
bD:
	ap = fO & int32(int64(int32(2)<<(uint(cn)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cn)%32) < 32769 {
		goto bE
	}
	fP = 2
	oL = *(*int32)(unsafe.Add(a, uint32(fN+int32(uint32(ap)>>(uint(fP)%32))*20+ap<<(uint(fP)%32)&12)))
	co = oL
bF:
	if co == 0 {
		goto c
	}
	cp = aY + -20 + co*20
	cq = c + cp
	oN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if oN != E {
		goto bG
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if fQ == C {
		aq = cp
		goto s
	}
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d7
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kW
	oO = Fn10130(m, b+1552, b+1536)
	a = m.M
	if oO != 0 {
		aq = cp
		goto s
	}
bG:
	fO = ap + 1
	goto bD
L:
	oF = Fn10005(m, aP)
	a = m.M
	a1 = oF
	goto K
bv:
	aP = base.F64_convert_i32_s(int32(10) << (uint(a0) % 32))
	goto bw
bH:
	fL = a2 + 1
	*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(fL)
	cm = fL
	goto bC
M:
	fG = ao + 1
	goto bA
bB:
	fK = cl + ao>>3*20 + ao<<1&14
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
	if oI == 0 {
		goto bH
	}
	goto M
bE:
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(fN+ap>>3*20+ap<<1&14))))
	co = oM
	goto bF
N:
	o2 = *(*int32)(unsafe.Add(a, uint32(c+ge+fS)+8))
	gf = c + o2 + a7*12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if gg == C {
		cA = a7
		goto v
	}
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(gf+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(gg)
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d8
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kY
	o3 = Fn10130(m, b+1488, b+1472)
	a = m.M
	if o3 == 0 {
		goto c
	}
	cA = a7
	goto v
aY:
	a7 = cr + 1
	ge = fR
	goto N
aW:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = G + fT
	fW = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	a3 = 32
bI:
	a4 = a3 << 1
	if a3 < F<<1 {
		a3 = a4
		goto bI
	}
	cu = a3 + -1
	if fW != 0 {
		f4 = fW
		goto bJ
	}
	if uint32(a4) < 8193 {
		goto bK
	}
	oS = Fn10019(m, a4, 0)
	a = m.M
	ar = oS
w:
	fZ = 2147483647
	if uint32(ar) < uint32(fZ) {
		goto bL
	}
	a6 = fZ
bM:
	if F < 1 {
		goto bN
	}
	cw = 0
bO:
	oY = *(*int32)(unsafe.Add(a, uint32(G+fX+8+cw*12)))
	f0 = oY
bP:
	f1 = f0 & cu
	f2 = 1
	f3 = G + a6 + f1<<(uint(f2)%32)
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
	if oZ != 0 {
		f0 = f1 + f2
		goto bP
	}
	cx = cw + 1
	*(*uint16)(unsafe.Add(a, uint32(f3))) = uint16(cx)
	if cx < F {
		cw = cx
		goto bO
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = a6
	f4 = a6
bJ:
	f5 = G + f4
	f6 = E & cu
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f5+f6<<1))))
	if f7 == 0 {
		goto O
	}
	f8 = f7
	f9 = f6
bQ:
	ga = f8 & 65535
	o0 = *(*int32)(unsafe.Add(a, uint32(G+fX+-4+ga*12)))
	if o0 == E {
		goto bR
	}
	gb = 1
	gc = (f9 + gb) & cu
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(f5+gc<<(uint(gb)%32)))))
	if gd == 0 {
		goto O
	}
	f8 = gd
	f9 = gc
	goto bQ
P:
	if cy == 0 {
		goto c
	}
	o1 = *(*int32)(unsafe.Add(a, _consts[40]))
	a7 = cy
	ge = o1
	goto N
bK:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>3))+uint32(_consts[46]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1)+uint32(_consts[47]))))
	cv = fY * 12
	H = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	oT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[49])))
	if uint32(oT) <= uint32(H) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48]))) = H + a5
	oU = 0
	oV = *(*int32)(unsafe.Add(a, _consts[44]))
	oW = 254
	*(*uint8)(unsafe.Add(a, uint32(oV+int32(uint32(H)>>4)))) = uint8(oW)
	if a5 == oU {
		ar = H
		goto w
	}
	base.MemoryFill(m, G+H, int32(0), a5)
	ar = H
	goto w
bS:
	oX = Fn10019(m, a5, 0)
	a = m.M
	ar = oX
	goto w
bL:
	a6 = ar
	goto bM
O:
	cy = 0
	goto P
bR:
	cy = ga
	goto P
bn:
	gh = -2147483648
	goto bo
bp:
	gi = 0
	goto bq
bd:
	gk = c + o4 + cB*24 + 8
	goto be
bf:
	gl = 12
	goto bg
bh:
	gq = c + gn
	gr = as << 3
	*(*float64)(unsafe.Add(a, uint32(gq+gr+as&-8+8))) = kE
	*(*uint8)(unsafe.Add(a, uint32(gq+as+gr&-64))) = uint8(bU)
	goto bi
Q:
	pm = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*uint8)(unsafe.Add(a, uint32(pm+int32(uint32(p)>>4)))) = uint8(pd)
	goto i
bm:
	if p&8191 != 0 {
		goto i
	}
	goto Q
bl:
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[50]))
	cD = ph + cC*12
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	if pi&8 == pg {
		gx = cC
		goto bT
	}
	pj = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gx = pj
bT:
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	pl = base.I32_rem_u_s(p-gx<<13, pk)
	if pl == 0 {
		goto Q
	}
	goto i
m:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	R = i + a8
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+6)))
	if bq != 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dZ
	qJ = *(*int32)(unsafe.Add(a, uint32(R)))
	db = qJ * 20
	aC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ii = db + aC
	if Q == 0 {
		goto bV
	}
	if db < 1 {
		goto e
	}
	ij = base.I32_trunc_sat_f64_u(j)
	ik = 2147483647
	if uint32(ij) < uint32(ik) {
		goto bW
	}
	il = ik
bX:
	br = aC
bY:
	im = i + br
	qK = *(*int32)(unsafe.Add(a, uint32(im+4)))
	if qK != il {
		goto bZ
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(im+18))))
	if qL&255 == 5 {
		S = br
		goto n
	}
bZ:
	in = br + 20
	if in < ii {
		br = in
		goto bY
	}
e:
	if t != 7 {
		goto b0
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mR
	ja = base.I32_wrap_i64(eQ)
	if ja == 7 {
		goto R
	}
	if ja != 33 {
		goto b1
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mT
	Fn9297(m, b+1744, b+624)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
S:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mY
b2:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = m9
	if d == 212292208 {
		goto b3
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	b5 = na
b4:
	if b5 == 0 {
		goto j
	}
	aj = b5
T:
	kK = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if aj != 7 {
		goto b5
	}
	if base.I32_trunc_sat_f64_u(kK) == 0 {
		goto j
	}
b5:
	jn = base.I32_wrap_i64(aj)
	if jn == 7 {
		kL = kK
		eW = aj
		goto U
	}
	if jn != 33 {
		goto b6
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nz
	Fn9298(m, b+1760, b+528, b+512, b+496, b+480)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nB
	goto d
x:
	e = b3
	j = d2
	d = da
	Q = 0
	goto m
k:
	if q == -1 {
		e = k
		j = g
		d = h
		Q = v
		goto m
	}
	if P != 0 {
		e = k
		j = g
		d = h
		Q = v
		goto m
	}
	qp = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	qq = *(*int32)(unsafe.Add(a, _consts[51]))
	if qq != 0 {
		goto b7
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(w+a8)+5)))
	if qr&255 == 0 {
		goto y
	}
b7:
	s1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c7 = w + base.I32_trunc_sat_f64_u(s1)
	qs = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(qs) <= uint32(q) {
		goto V
	}
	qt = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if uint32(qt) <= uint32(q) {
		goto V
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	mm = *(*int64)(unsafe.Add(a, uint32(w+qu+q<<3)))
	if mm != 0 {
		goto y
	}
V:
	eD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eD
	eE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eE
	mn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mr
	Fn9219(m, b+1760, b+960, b+944, h, b+928, b+912)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_eq(s2, float64(0)) != 0 {
		goto y
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
	goto d
f:
	P = 0
	goto k
b8:
	if be == 1 {
		goto f
	}
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[40]))
	hE = be * 24
	hF = hD + hE
	hG = n + hF
	L = int32(*(*uint16)(unsafe.Add(a, uint32(hG)+6)))
	if 11 < uint32(L) {
		goto b9
	}
	if L == 0 {
		P = hC
		goto k
	}
	qb = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	cZ = 0
	c0 = n + qb + 8
ca:
	qc = *(*int32)(unsafe.Add(a, uint32(c0)))
	if qc == h {
		goto cb
	}
	hH = cZ + 1
	if L == hH {
		goto f
	}
	cZ = hH
	c0 = c0 + 12
	goto ca
W:
	e = eB
	j = kH
	d = hB
	Q = 1
	goto m
o:
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = md
	q = Fn9209(m, b+1088)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	J = n + a8
	be = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if be != 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dZ
	pP = *(*int32)(unsafe.Add(a, uint32(J)))
	cP = pP * 20
	ax = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g8 = cP + ax
	if v == 0 {
		goto cd
	}
	if cP < 1 {
		goto f
	}
	g9 = base.I32_trunc_sat_f64_u(g)
	ha = 2147483647
	if uint32(g9) < uint32(ha) {
		goto ce
	}
	hb = ha
cf:
	bf = ax
cg:
	hc = n + bf
	pQ = *(*int32)(unsafe.Add(a, uint32(hc+4)))
	if pQ != hb {
		goto ch
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(hc+18))))
	if pR&255 == 5 {
		K = bf
		goto p
	}
ch:
	hd = bf + 20
	if hd < g8 {
		bf = hd
		goto cg
	}
	goto f
X:
	cH = base.I32_trunc_sat_f64_u(x)
	gK = 2147483647
	if uint32(cH) < uint32(gK) {
		goto ci
	}
	I = gK
cj:
	a9 = *(*int32)(unsafe.Add(a, uint32(at+cH)))
	if cG != 67 {
		goto ck
	}
	gL = 1
	gM = a9 << (uint(gL) % 32)
	if gL <= gM {
		goto cl
	}
	A = 374761393
q:
	g6 = (int32(uint32(A)>>15) ^ A) * -2048144777
	g7 = (int32(uint32(g6)>>13) ^ g6) * -1028477379
	aw = int32(uint32(g7)>>16) ^ g7
	if t != 72 {
		b3 = u
		d2 = x
		da = aw
		goto x
	}
	bd = 0
	if cG != 195 {
		k = u
		g = x
		h = aw
		v = bd
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = u
	if base.I32_wrap_i64(u) != 195 {
		k = u
		g = x
		h = aw
		v = bd
		goto o
	}
	if a9 != 6 {
		k = u
		g = x
		h = aw
		v = bd
		goto o
	}
	et = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = et
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l6
	eu = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = et
	pM = Fn10130(m, b+1168, b+1152)
	a = m.M
	if pM == 0 {
		k = u
		g = x
		h = aw
		v = bd
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(B)
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ev
	ew = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ew
	ex = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ev
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l8
	Fn9083(m, b+1760, b+1136, b+1120, b+1104)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mb
	goto d
cm:
	Fn10017(m, 42, 3168)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn10017(m, 42, 71936)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bW
	lm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lm
	if base.I32_wrap_i64(bW) == 7 {
		bY = bW
		goto Y
	}
	if 11 < uint32(t+-80) {
		goto cn
	}
	dY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bX) != 7 {
		ah = bX
		bR = dY
		goto Z
	}
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		ah = bX
		bR = dY
		goto Z
	}
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ed
	ee = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ee
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	Fn9293(m, b+1744, b+1424, b+1408)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	sX = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	ah = lp
	bR = sX
Z:
	gz = base.I32_wrap_i64(ah)
	if gz != 5 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bR
aa:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ef
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l2))) = lu
	if ef&4294967167 == 67 {
		goto cp
	}
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eg
cq:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eh
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lx
	if base.I32_wrap_i64(eh) != 1 {
		goto g
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l1)))
	lz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ly
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lD
	Fn9584(m, l0, b+1344, b+1328, b+1312)
	a = m.M
	pt = m.ExcPending
	if pt == 0 {
		goto d
	}
a:
	return
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bQ
	if gy&-129 == 67 {
		la = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = la
		lb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lb
		goto H
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ld
	Fn9072(m, b+1744, b+64)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto H
Y:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	a8 = base.I32_trunc_sat_f64_u(dZ)
	if a8 == 0 {
		goto cm
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bZ) != 7 {
		ai = bZ
		bS = d0
		goto ab
	}
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		ai = bZ
		bS = d0
		goto ab
	}
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = el
	em = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = em
	lN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = el
	Fn9293(m, b+1744, b+1296, b+1280)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	sY = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	ai = lP
	bS = sY
ab:
	gE = base.I32_wrap_i64(ai)
	if gE != 5 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bS
ac:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l2))) = lV
	if t != 36 {
		goto cs
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kF = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	gF = *(*int32)(unsafe.Add(a, uint32(cE+B)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b0
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lW
	cF = Fn9209(m, b+1248)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	if cF == -1 {
		goto ct
	}
	if cF < gF {
		goto cu
	}
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = en
z:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if pF != 0 {
		goto cv
	}
	sZ = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(sZ) == 0 {
		goto cw
	}
cv:
	Fn10017(m, 42, 3200)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lK
	Fn9295(m, b+1680, b+1360)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(ek) == 7 {
		bY = ek
		goto Y
	}
	lL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lM
	goto d
cn:
	if t != 9 {
		goto g
	}
	pu = *(*int32)(unsafe.Add(a, _consts[0]))
	gA = pu + B
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+20)))
	if pv != 0 {
		goto g
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lE&4294967167 != 67 {
		goto g
	}
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ei
	ej = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ej
	lF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ei
	pw = Fn10130(m, b+1456, b+1440)
	a = m.M
	if pw == 0 {
		goto g
	}
	px = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if px != 1 {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(l, base.F64_trunc(l)) != 0 {
		goto g
	}
	if base.F64_gt(l, float64(2.147483647e+09)) != 0 {
		goto g
	}
	if base.F64_lt(l, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto cx
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto g
	}
cx:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	gD = base.I32_trunc_sat_f64_s(l)
cy:
	*(*int32)(unsafe.Add(a, uint32(gA)+8)) = gD
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lI
	goto d
co:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bR
	if gz&-129 == 67 {
		lq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lq
		lr = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lr
		goto aa
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lt
	Fn9072(m, b+1744, b+1392)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	goto aa
cp:
	lv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lw
	Fn8938(m, b+1760, b+1376)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto cq
ad:
	if base.F64_lt(l, float64(0)) != 0 {
		goto cz
	}
	gB = 2147483647
cA:
	if base.F64_ne(l, l) != 0 {
		goto cB
	}
	gC = gB
cC:
	gD = gC
	goto cy
cz:
	gB = -2147483648
	goto cA
cB:
	gC = 0
	goto cC
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bS
	if gE&-129 == 67 {
		lQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lQ
		lR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lR
		goto ac
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lT
	Fn9072(m, b+1744, b+1264)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto ac
cD:
	gI = 0
	gJ = 1
	if t == 72 {
		k = aT
		g = d1
		h = gI
		v = gJ
		goto o
	}
	e = aT
	j = d1
	d = gI
	Q = gJ
	goto m
cw:
	kG = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gH = base.I32_wrap_i64(b1)
	if gH != 5 {
		u = b1
		x = kG
		at = cE
		cG = gH
		goto X
	}
	eB = b1
	kH = kG
	hB = 0
	goto W
cs:
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gG = base.I32_wrap_i64(aT)
	if gG == 5 {
		goto cD
	}
	pH = *(*int32)(unsafe.Add(a, _consts[0]))
	u = aT
	x = d1
	at = pH
	cG = gG
	goto X
ct:
	if base.I32_wrap_i64(b0) != 195 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = kF
	pD = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(kF))))
	if pD != 6 {
		goto A
	}
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eq
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l4
	er = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eq
	pE = Fn10130(m, b+1200, b+1184)
	a = m.M
	if pE == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(gF)
	goto z
cu:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(cF)
	eo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eo
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ep
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lY
	Fn9060(m, b+1632, b+1232, b+1216)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto z
A:
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = es
	goto z
ci:
	I = cH
	goto cj
ck:
	cN = I + a9
	if a9 < 4 {
		bc = I
		cO = 374761393
		goto cE
	}
	bb = I
	g2 = 374761393
cF:
	g3 = bb + 4
	pK = *(*int32)(unsafe.Add(a, uint32(at+4+bb)))
	g4 = base.I32_rotl(pK*-1028477379+g2, int32(17)) * 668265263
	if bb+8 <= cN {
		bb = g3
		g2 = g4
		goto cF
	}
	bc = g3
	cO = g4
cE:
	if cN == bc {
		A = cO
		goto q
	}
	pL = *(*int32)(unsafe.Add(a, uint32(at+bc)+4))
	g5 = -1
	A = base.I32_rotl(pL&int32(int64(g5<<(uint((cN-bc)<<3)%32))^int64(g5))*-1028477379+cO, int32(17)) * 668265263
	goto q
cl:
	gN = gM + I
	gO = 0
	au = I + 2
	gP = gO
	cI = gO
	cJ = 374761393
cG:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(at+au+2))))
	gR = int32(int64(gQ&255<<(uint(cI)%32)) | int64(gP))
	gS = cI + 8
	if gS != 32 {
		cK = gR
		ba = gS
		av = cJ
		goto cH
	}
	gT = 0
	cK = gT
	ba = gT
	av = base.I32_rotl(gR*-1028477379+cJ, int32(17)) * 668265263
cH:
	gU = int32(uint32(gQ) >> 8)
	if gU == 0 {
		cL = cK
		cM = ba
		goto cI
	}
	gV = int32(int64(gU<<(uint(ba)%32)) | int64(cK))
	gW = ba + 8
	if gW == 32 {
		goto cJ
	}
	cL = gV
	cM = gW
cI:
	if gN <= au {
		goto cK
	}
	gZ = cL
	g0 = cM
	g1 = av
cL:
	au = au + 2
	gP = gZ
	cI = g0
	cJ = g1
	goto cG
cK:
	if cM == 0 {
		A = av
		goto q
	}
	A = base.I32_rotl(cL*-1028477379+av, int32(17)) * 668265263
	goto q
cJ:
	gX = base.I32_rotl(gV*-1028477379+av, int32(17)) * 668265263
	gY = 0
	if au < gN {
		gZ = gY
		g0 = gY
		g1 = gX
		goto cL
	}
	A = gX
	goto q
cc:
	if v == 0 {
		goto b8
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if hy == 0 {
		goto f
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[40]))
	p8 = *(*int32)(unsafe.Add(a, uint32(n+p7+be*24)+8))
	hz = hy
	bk = p8 + n + 17
cM:
	p9 = *(*int32)(unsafe.Add(a, uint32(bk+-5)))
	if p9 != base.I32_trunc_sat_f64_u(g) {
		goto cN
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if qa&255 == 5 {
		eB = k
		kH = g
		hB = h
		goto W
	}
cN:
	hA = hz + -1
	if hA == 0 {
		goto f
	}
	hz = hA
	bk = bk + 12
	goto cM
p:
	if K == 0 {
		goto f
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ad = base.F64_add(base.F64_div(base.F64_convert_i32_s(K-p6), float64(20)), float64(1))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	P = base.I32_trunc_sat_f64_s(ad)
	goto k
cd:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if he&8 != 0 {
		goto cO
	}
	if cP < 1 {
		goto f
	}
	ay = ax
cP:
	cQ = n + ay
	pS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if pS != h {
		goto cQ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if hf == base.I32_trunc_sat_f64_u(g) {
		K = ay
		goto p
	}
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(cQ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(hf)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ey
	me = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mf
	pT = Fn10130(m, b+992, b+976)
	a = m.M
	if pT != 0 {
		K = ay
		goto p
	}
cQ:
	hg = ay + 20
	if hg < g8 {
		ay = hg
		goto cP
	}
	goto f
ce:
	hb = g9
	goto cf
cO:
	if he&32 == 0 {
		goto cR
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mh
	hh = b + 1760
	pU = 0
	hi = *(*int32)(unsafe.Add(a, _consts[0]))
	s0 = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	bg = hi + base.I32_trunc_sat_f64_u(s0)
	pV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cR = hi + pV
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+19)))
	bh = cS & 31
	hj = *(*int32)(unsafe.Add(a, uint32(bg)))
	hk = int32(1) << (uint(cS) % 32)
	if hk < 16 {
		bi = pU
		goto af
	}
	if 15 < uint32(bh) {
		goto cS
	}
	aQ = base.F64_convert_i32_u(int32(5) << (uint(bh) % 32))
cT:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	bi = base.I32_trunc_sat_f64_s(aQ)
af:
	cT = int32(int64(cR) + int64(int32(20)<<(uint(cS)%32)))
	if bi == 0 {
		goto cU
	}
	base.MemoryFill(m, cT, int32(0), bi)
cU:
	if hj < 1 {
		goto cV
	}
	bj = 0
cW:
	pX = *(*int32)(unsafe.Add(a, uint32(cR+bj*20)))
	hl = pX
cX:
	az = hl & int32(int64(int32(2)<<(uint(bh)%32))+int64(int32(-1)))
	if hk < 32769 {
		goto cY
	}
	hm = 2
	hn = cT + int32(uint32(az)>>(uint(hm)%32))*20 + az<<(uint(hm)%32)&12
	pY = *(*int32)(unsafe.Add(a, uint32(hn)))
	if pY != 0 {
		goto ah
	}
	ho = bj + 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	cU = ho
cZ:
	if cU != hj {
		bj = cU
		goto cW
	}
cV:
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(hh))) = ez
	*(*int64)(unsafe.Add(a, uint32(hh)+8)) = ez
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	p1 = p0 & 223
	*(*uint8)(unsafe.Add(a, uint32(bg)+4)) = uint8(p1)
cR:
	hr = n + ax
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+19)))
	hs = int32(int64(hr) + int64(int32(20)<<(uint(cV)%32)))
	ht = h
c0:
	aA = ht & int32(int64(int32(2)<<(uint(cV)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cV)%32) < 32769 {
		goto c1
	}
	hu = 2
	p2 = *(*int32)(unsafe.Add(a, uint32(hs+int32(uint32(aA)>>(uint(hu)%32))*20+aA<<(uint(hu)%32)&12)))
	cW = p2
c2:
	if cW == 0 {
		goto f
	}
	cX = ax + -20 + cW*20
	cY = n + cX
	p4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if p4 != h {
		goto c3
	}
	hv = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if hv == base.I32_trunc_sat_f64_u(g) {
		K = cX
		goto p
	}
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(cY)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(hv)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eA
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mj
	p5 = Fn10130(m, b+1024, b+1008)
	a = m.M
	if p5 != 0 {
		K = cX
		goto p
	}
c3:
	ht = aA + 1
	goto c0
ag:
	pW = Fn10005(m, aQ)
	a = m.M
	bi = pW
	goto af
cS:
	aQ = base.F64_convert_i32_s(int32(10) << (uint(bh) % 32))
	goto cT
c4:
	hq = bj + 1
	*(*uint16)(unsafe.Add(a, uint32(hp))) = uint16(hq)
	cU = hq
	goto cZ
ah:
	hl = az + 1
	goto cX
cY:
	hp = cT + az>>3*20 + az<<1&14
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(hp))))
	if pZ == 0 {
		goto c4
	}
	goto ah
c1:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(hs+aA>>3*20+aA<<1&14))))
	cW = p3
	goto c2
ae:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto c5
	}
	hw = 2147483647
c6:
	if base.F64_ne(ad, ad) != 0 {
		goto c7
	}
	hx = hw
c8:
	P = hx
	goto k
c5:
	hw = -2147483648
	goto c6
c7:
	hx = 0
	goto c8
ai:
	qn = *(*int32)(unsafe.Add(a, uint32(n+h0+hE)+8))
	h2 = n + qn + h1*12
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if h3 == base.I32_trunc_sat_f64_u(g) {
		b3 = k
		d2 = g
		da = h
		goto x
	}
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(h2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(h3)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eC
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ml
	qo = Fn10130(m, b+1072, b+1056)
	a = m.M
	if qo != 0 {
		b3 = k
		d2 = g
		da = h
		goto x
	}
	P = 0
	goto k
cb:
	h0 = hD
	h1 = cZ + 1
	goto ai
b9:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = N + hF
	hI = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	bl = 32
c9:
	bm = bl << 1
	if bl < L<<1 {
		bl = bm
		goto c9
	}
	c2 = bl + -1
	if hI != 0 {
		hQ = hI
		goto da
	}
	if uint32(bm) < 8193 {
		goto db
	}
	qd = Fn10019(m, bm, 0)
	a = m.M
	aB = qd
B:
	hL = 2147483647
	if uint32(aB) < uint32(hL) {
		goto dc
	}
	bo = hL
dd:
	if L < 1 {
		goto de
	}
	c4 = 0
df:
	qj = *(*int32)(unsafe.Add(a, uint32(N+hJ+8+c4*12)))
	hM = qj
dg:
	hN = hM & c2
	hO = 1
	hP = N + bo + hN<<(uint(hO)%32)
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(hP))))
	if qk != 0 {
		hM = hN + hO
		goto dg
	}
	c5 = c4 + 1
	*(*uint16)(unsafe.Add(a, uint32(hP))) = uint16(c5)
	if c5 < L {
		c4 = c5
		goto df
	}
de:
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bo
	hQ = bo
da:
	hR = N + hQ
	hS = h & c2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hR+hS<<1))))
	if hT == 0 {
		goto aj
	}
	hU = hT
	hV = hS
dh:
	hW = hU & 65535
	ql = *(*int32)(unsafe.Add(a, uint32(N+hJ+-4+hW*12)))
	if ql == h {
		goto di
	}
	hX = 1
	hY = (hV + hX) & c2
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(hR+hY<<(uint(hX)%32)))))
	if hZ == 0 {
		goto aj
	}
	hU = hZ
	hV = hY
	goto dh
ak:
	if c6 == 0 {
		P = hC
		goto k
	}
	qm = *(*int32)(unsafe.Add(a, _consts[40]))
	h0 = qm
	h1 = c6
	goto ai
db:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm)>>3))+uint32(_consts[46]))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(hK<<1)+uint32(_consts[47]))))
	c3 = hK * 12
	O = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
	qe = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	if uint32(qe) <= uint32(O) {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48]))) = O + bn
	qf = 0
	qg = *(*int32)(unsafe.Add(a, _consts[44]))
	qh = 254
	*(*uint8)(unsafe.Add(a, uint32(qg+int32(uint32(O)>>4)))) = uint8(qh)
	if bn == qf {
		aB = O
		goto B
	}
	base.MemoryFill(m, N+O, int32(0), bn)
	aB = O
	goto B
dj:
	qi = Fn10019(m, bn, 0)
	a = m.M
	aB = qi
	goto B
dc:
	bo = aB
	goto dd
aj:
	c6 = 0
	goto ak
di:
	c6 = hW
	goto ak
y:
	s3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c8 = base.I32_trunc_sat_f64_u(s3)
	c9 = w + c8
	qw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(qw) <= uint32(q) {
		goto al
	}
	qx = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if uint32(qx) <= uint32(q) {
		goto al
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	mv = *(*int64)(unsafe.Add(a, uint32(w+qy+q<<3)))
	if mv != 0 {
		goto dk
	}
al:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mx
	Fn9344(m, b+1760, b+896)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_ne(s4, float64(0)) != 0 {
		goto dl
	}
dk:
	h4 = 2147483647
	if uint32(c8) < uint32(h4) {
		goto dm
	}
	r = h4
dn:
	h5 = q + 1
	h6 = Fn10111(m, r, h5)
	a = m.M
	h7 = 2147483647
	if uint32(h6) < uint32(h7) {
		goto do
	}
	h8 = h7
dp:
	h9 = w + r
	qA = *(*int32)(unsafe.Add(a, uint32(h9)))
	if q < qA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = h5
dq:
	ia = h8 + q<<3
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ib = base.I32_wrap_i64(eF)
	if ib != 1 {
		goto C
	}
	if eF == 1 {
		ic = l3
		goto dr
	}
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mz
	Fn9067(m, b+1760, b+880)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	ic = b + 1760
dr:
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eG
	eH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eH
	s5 = *(*float64)(unsafe.Add(a, uint32(ic)))
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eH
	qC = Fn10154(m, b+864, b+848)
	a = m.M
	if qC == 0 {
		goto C
	}
	if base.F64_ne(base.F64_div(float64(1), s5), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(w+ia))) = -2243003720663040
am:
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mI
	goto d
dl:
	Fn10017(m, 42, 3544)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	r = c8
	goto dn
do:
	h8 = h6
	goto dp
C:
	mC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mD
	bp = b + 832
	eI = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	eJ = eI + -1
	if 3 < uint64(eJ) {
		goto an
	}
	switch base.I32_wrap_i64(eJ) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto ds
	}
	eK = *(*int64)(unsafe.Add(a, uint32(bp)))
	if 18444492273895866367 < uint64(eK) {
		goto dt
	}
	eL = eK
du:
	b2 = eL
ao:
	*(*int64)(unsafe.Add(a, uint32(w+ia))) = b2
	if uint32(ib) < 3 {
		goto am
	}
	if r == 0 {
		goto t
	}
	qD = 0
	id = *(*int32)(unsafe.Add(a, _consts[41]))
	if id == qD {
		goto t
	}
	if uint32(r) < uint32(id) {
		goto dv
	}
	qE = *(*int32)(unsafe.Add(a, _consts[42]))
	ie = int32(uint32(r) >> 5)
	ig = qE + ie&134217472 + ie&224
	mF = *(*int64)(unsafe.Add(a, uint32(ig)))
	mG = *(*int64)(unsafe.Add(a, uint32(ig)+16))
	if mF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(mG^-1) == 0 {
		goto dw
	}
dv:
	qF = *(*int32)(unsafe.Add(a, _consts[43]))
	qG = 1
	*(*uint8)(unsafe.Add(a, uint32(qF+int32(uint32(r)>>9)))) = uint8(qG)
dw:
	qH = *(*int32)(unsafe.Add(a, _consts[44]))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(qH+int32(uint32(r)>>4)))))
	if ih == 72 {
		goto t
	}
	if ih == 246 {
		goto t
	}
	Fn10053(m, r, 72)
	a = m.M
t:
	goto am
ap:
	b2 = eI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(kI)) | -2251799813685248
	goto ao
an:
	s6 = *(*float64)(unsafe.Add(a, uint32(bp)))
	kI = s6
	goto ap
ds:
	bT = *(*float64)(unsafe.Add(a, uint32(bp)))
	if base.F64_ge(bT, float64(0)) == 0 {
		goto dx
	}
	if base.F64_lt(bT, float64(4.294967296e+09)) != 0 {
		kI = bT
		goto ap
	}
dx:
	mE = Fn9997(m, bT)
	a = m.M
	b2 = mE
	goto ao
dt:
	eL = 9221120237041090560
	goto du
aq:
	or = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = os
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	tk = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	s = base.I32_trunc_sat_f64_u(tk)
	ks = dU + s
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(ks)+6)))
	if sz != 0 {
		goto dy
	}
	ku = dU + kt + aO*20
	*(*uint8)(unsafe.Add(a, uint32(ku)+17)) = uint8(b9)
	*(*float64)(unsafe.Add(a, uint32(ku)+8)) = kQ
dz:
	if uint32(base.I32_wrap_i64(b9)) < 3 {
		goto h
	}
	if s == 0 {
		goto h
	}
	sA = 0
	kx = *(*int32)(unsafe.Add(a, _consts[41]))
	if kx == sA {
		goto h
	}
	ky = int32(uint32(s) >> 4)
	if uint32(s) < uint32(kx) {
		goto dA
	}
	sB = *(*int32)(unsafe.Add(a, _consts[42]))
	kz = int32(uint32(s) >> 5)
	kA = sB + kz&134217472 + kz&224
	ot = *(*int64)(unsafe.Add(a, uint32(kA)))
	ou = *(*int64)(unsafe.Add(a, uint32(kA)+16))
	if ot&(int64(1)<<(uint(base.I64_extend_i32_u(ky))%64))&(ou^-1) == 0 {
		goto dB
	}
dA:
	sC = *(*int32)(unsafe.Add(a, _consts[43]))
	sD = 1
	*(*uint8)(unsafe.Add(a, uint32(sC+int32(uint32(s)>>9)))) = uint8(sD)
dB:
	sE = *(*int32)(unsafe.Add(a, _consts[44]))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(sE+ky))))
	if kB == 7 {
		goto h
	}
	if kB == 246 {
		goto h
	}
	sF = 7
	sG = *(*int32)(unsafe.Add(a, _consts[45]))
	dV = int32(uint32(s) >> 13)
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(sG+dV))))
	switch sH + -1 {
	case 0:
		goto dC
	case 1:
		goto dD
	default:
	}
h:
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ow
	goto d
j:
	og = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = og
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e6
	kr = base.I32_wrap_i64(e6)
	if kr == 7 {
		goto ar
	}
	if kr != 33 {
		goto dE
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oi
	Fn8776(m, b+1760, b+176)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(e7+-1) {
		goto dF
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	kO = float64(0)
	dT = base.F64_gt(kN, kO) | base.F64_lt(kN, kO) ^ 1
as:
	kP = base.F64_convert_i32_u(dT)
dG:
	if base.F64_ne(kP, float64(0)) != 0 {
		goto a2
	}
dH:
	on = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oq
	sx = Fn9137(m, b+128, b+112, d, 14)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	aO = sx
	goto aq
u:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nk
	rw = *(*int32)(unsafe.Add(a, _consts[40]))
	tc = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jg = i + base.I32_trunc_sat_f64_u(tc)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(jg)+6)))
	if dv != 0 {
		goto dI
	}
	jh = jg + 12
dJ:
	rx = *(*int32)(unsafe.Add(a, uint32(jh)))
	aH = bC + -1
	if dv != 0 {
		goto dK
	}
	ji = 20
dL:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(i+rx+aH*ji+16))))
	if jj&1 == 0 {
		goto dM
	}
	td = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	jk = i + base.I32_trunc_sat_f64_u(td)
	ry = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(jk)+6)))
	if rz != 0 {
		goto dN
	}
	jl = aH*20 + 8
dO:
	jm = *(*int32)(unsafe.Add(a, uint32(i+jl+ry)+4))
	if jm == 0 {
		goto dP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(jm)
	eV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eV
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = np
	Fn9870(m, b+1760, b+704, b+688, b+672)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nr
	goto d
dQ:
	bC = dl + 1
	goto u
at:
	if du != 0 {
		bC = du
		goto u
	}
	goto e
au:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto dR
	}
	i8 = 2147483647
dS:
	if base.F64_ne(ae, ae) != 0 {
		goto dT
	}
	i9 = i8
dU:
	du = i9
	goto at
bU:
	if Q == 0 {
		goto dV
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if iG == 0 {
		goto e
	}
	q1 = 0
	q2 = *(*int32)(unsafe.Add(a, _consts[40]))
	q3 = *(*int32)(unsafe.Add(a, uint32(i+q2+bq*24)+8))
	bw = q3 + i + 17
	dl = q1
dW:
	q4 = *(*int32)(unsafe.Add(a, uint32(bw+-5)))
	if q4 != base.I32_trunc_sat_f64_u(j) {
		goto dX
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if q5&255 == 5 {
		goto dQ
	}
dX:
	iH = dl + 1
	if iG != iH {
		bw = bw + 12
		dl = iH
		goto dW
	}
	goto e
n:
	if S == 0 {
		goto e
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ae = base.F64_add(base.F64_div(base.F64_convert_i32_s(S-q0), float64(20)), float64(1))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto au
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto au
	}
	du = base.I32_trunc_sat_f64_s(ae)
	goto at
bV:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if io&8 != 0 {
		goto dY
	}
	if db < 1 {
		goto e
	}
	aD = aC
dZ:
	dc = i + aD
	qM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if qM != d {
		goto d0
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dc+4)))
	if ip == base.I32_trunc_sat_f64_u(j) {
		S = aD
		goto n
	}
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(dc+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(ip)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eM
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mK
	qN = Fn10130(m, b+736, b+720)
	a = m.M
	if qN != 0 {
		S = aD
		goto n
	}
d0:
	iq = aD + 20
	if iq < ii {
		aD = iq
		goto dZ
	}
	goto e
bW:
	il = ij
	goto bX
dY:
	if io&32 == 0 {
		goto d1
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mM
	ir = b + 1760
	qO = 0
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	s7 = *(*float64)(unsafe.Add(a, uint32(b+784)))
	bs = is + base.I32_trunc_sat_f64_u(s7)
	qP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	dd = is + qP
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+19)))
	bt = de & 31
	it = *(*int32)(unsafe.Add(a, uint32(bs)))
	iu = int32(1) << (uint(de) % 32)
	if iu < 16 {
		bu = qO
		goto av
	}
	if 15 < uint32(bt) {
		goto d2
	}
	aR = base.F64_convert_i32_u(int32(5) << (uint(bt) % 32))
d3:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	bu = base.I32_trunc_sat_f64_s(aR)
av:
	df = int32(int64(dd) + int64(int32(20)<<(uint(de)%32)))
	if bu == 0 {
		goto d4
	}
	base.MemoryFill(m, df, int32(0), bu)
d4:
	if it < 1 {
		goto d5
	}
	bv = 0
d6:
	qR = *(*int32)(unsafe.Add(a, uint32(dd+bv*20)))
	iv = qR
d7:
	aE = iv & int32(int64(int32(2)<<(uint(bt)%32))+int64(int32(-1)))
	if iu < 32769 {
		goto d8
	}
	iw = 2
	ix = df + int32(uint32(aE)>>(uint(iw)%32))*20 + aE<<(uint(iw)%32)&12
	qS = *(*int32)(unsafe.Add(a, uint32(ix)))
	if qS != 0 {
		goto ax
	}
	iy = bv + 1
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	dg = iy
d9:
	if dg != it {
		bv = dg
		goto d6
	}
d5:
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(ir))) = eN
	*(*int64)(unsafe.Add(a, uint32(ir)+8)) = eN
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	qV = qU & 223
	*(*uint8)(unsafe.Add(a, uint32(bs)+4)) = uint8(qV)
d1:
	iB = i + aC
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+19)))
	iC = int32(int64(iB) + int64(int32(20)<<(uint(dh)%32)))
	iD = d
ea:
	aF = iD & int32(int64(int32(2)<<(uint(dh)%32))+int64(int32(-1)))
	if int32(1)<<(uint(dh)%32) < 32769 {
		goto eb
	}
	iE = 2
	qW = *(*int32)(unsafe.Add(a, uint32(iC+int32(uint32(aF)>>(uint(iE)%32))*20+aF<<(uint(iE)%32)&12)))
	di = qW
ec:
	if di == 0 {
		goto e
	}
	dj = aC + -20 + di*20
	dk = i + dj
	qY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if qY != d {
		goto ed
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if iF == base.I32_trunc_sat_f64_u(j) {
		S = dj
		goto n
	}
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(dk)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(iF)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eO
	mN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mO
	qZ = Fn10130(m, b+768, b+752)
	a = m.M
	if qZ != 0 {
		S = dj
		goto n
	}
ed:
	iD = aF + 1
	goto ea
aw:
	qQ = Fn10005(m, aR)
	a = m.M
	bu = qQ
	goto av
d2:
	aR = base.F64_convert_i32_s(int32(10) << (uint(bt) % 32))
	goto d3
ee:
	iA = bv + 1
	*(*uint16)(unsafe.Add(a, uint32(iz))) = uint16(iA)
	dg = iA
	goto d9
ax:
	iv = aE + 1
	goto d7
d8:
	iz = df + aE>>3*20 + aE<<1&14
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(iz))))
	if qT == 0 {
		goto ee
	}
	goto ax
eb:
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(iC+aF>>3*20+aF<<1&14))))
	di = qX
	goto ec
dV:
	if bq == 1 {
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, _consts[40]))
	iJ = bq * 24
	iK = iI + iJ
	iL = i + iK
	T = int32(*(*uint16)(unsafe.Add(a, uint32(iL)+6)))
	if 11 < uint32(T) {
		goto ef
	}
	if T == 0 {
		goto e
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(iL)+8))
	dm = i + q6 + 8
	dn = 0
eg:
	q7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if q7 == d {
		goto eh
	}
	iM = dn + 1
	if T != iM {
		dm = dm + 12
		dn = iM
		goto eg
	}
	goto e
ay:
	ri = *(*int32)(unsafe.Add(a, uint32(i+i5+iJ)+8))
	i6 = i + ri + bB*12
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	if i7 == base.I32_trunc_sat_f64_u(j) {
		bC = bB
		goto u
	}
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(i6+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(i7)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eP
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mQ
	rj = Fn10130(m, b+816, b+800)
	a = m.M
	if rj == 0 {
		goto e
	}
	bC = bB
	goto u
eh:
	i5 = iI
	bB = dn + 1
	goto ay
ef:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	do = U + iK
	iN = *(*int32)(unsafe.Add(a, uint32(do)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(do)+8))
	bx = 32
ei:
	by = bx << 1
	if bx < T<<1 {
		bx = by
		goto ei
	}
	dp = bx + -1
	if iN != 0 {
		iV = iN
		goto ej
	}
	if uint32(by) < 8193 {
		goto ek
	}
	q8 = Fn10019(m, by, 0)
	a = m.M
	aG = q8
D:
	iQ = 2147483647
	if uint32(aG) < uint32(iQ) {
		goto el
	}
	bA = iQ
em:
	if T < 1 {
		goto en
	}
	dr = 0
eo:
	re = *(*int32)(unsafe.Add(a, uint32(U+iO+8+dr*12)))
	iR = re
ep:
	iS = iR & dp
	iT = 1
	iU = U + bA + iS<<(uint(iT)%32)
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(iU))))
	if rf != 0 {
		iR = iS + iT
		goto ep
	}
	ds = dr + 1
	*(*uint16)(unsafe.Add(a, uint32(iU))) = uint16(ds)
	if ds < T {
		dr = ds
		goto eo
	}
en:
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = bA
	iV = bA
ej:
	iW = U + iV
	iX = d & dp
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iW+iX<<1))))
	if iY == 0 {
		goto az
	}
	iZ = iY
	i0 = iX
eq:
	i1 = iZ & 65535
	rg = *(*int32)(unsafe.Add(a, uint32(U+iO+-4+i1*12)))
	if rg == d {
		goto er
	}
	i2 = 1
	i3 = (i0 + i2) & dp
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(iW+i3<<(uint(i2)%32)))))
	if i4 == 0 {
		goto az
	}
	iZ = i4
	i0 = i3
	goto eq
aA:
	if dt == 0 {
		goto e
	}
	rh = *(*int32)(unsafe.Add(a, _consts[40]))
	i5 = rh
	bB = dt
	goto ay
ek:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(by)>>3))+uint32(_consts[46]))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(iP<<1)+uint32(_consts[47]))))
	dq = iP * 12
	V = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48])))
	q9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[49])))
	if uint32(q9) <= uint32(V) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48]))) = V + bz
	ra = 0
	rb = *(*int32)(unsafe.Add(a, _consts[44]))
	rc = 254
	*(*uint8)(unsafe.Add(a, uint32(rb+int32(uint32(V)>>4)))) = uint8(rc)
	if bz == ra {
		aG = V
		goto D
	}
	base.MemoryFill(m, U+V, int32(0), bz)
	aG = V
	goto D
es:
	rd = Fn10019(m, bz, 0)
	a = m.M
	aG = rd
	goto D
el:
	bA = aG
	goto em
az:
	dt = 0
	goto aA
er:
	dt = i1
	goto aA
dR:
	i8 = -2147483648
	goto dS
dT:
	i9 = 0
	goto dU
b0:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eS
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mZ
	jc = base.I32_wrap_i64(eS)
	if jc == 7 {
		goto aB
	}
	if jc != 33 {
		goto et
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = m1
	Fn9297(m, b+1744, b+656)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	s9 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	kJ = s9
	b4 = m2
eu:
	if base.I32_wrap_i64(b4) == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = kJ
ev:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = m7
	goto b2
R:
	rn = *(*int32)(unsafe.Add(a, _consts[0]))
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	jb = rn + base.I32_trunc_sat_f64_u(s8)
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(jb)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mW
	ro = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(ro)
	goto S
b1:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mV
	Fn9295(m, b+1760, b+608)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if rm == 7 {
		goto R
	}
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eR
	goto S
aC:
	Fn9435(m, b+1760, t)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto ev
aB:
	rs = *(*int32)(unsafe.Add(a, _consts[0]))
	ta = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	jd = rs + base.I32_trunc_sat_f64_u(ta)
	m5 = int64(*(*uint8)(unsafe.Add(a, uint32(jd)+5)))
	rt = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	kJ = base.F64_convert_i32_s(rt)
	b4 = m5
	goto eu
et:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = m4
	Fn9295(m, b+1760, b+640)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if rr != 7 {
		goto aC
	}
	goto aB
b3:
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eT
	eU = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eU
	nb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eT
	je = Fn10130(m, b+592, b+576)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aU) != 7 {
		goto ew
	}
	tb = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(tb) == 0 {
		aj = aU
		goto T
	}
	if je == 0 {
		aj = aU
		goto T
	}
ex:
	jf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jf < 6 {
		goto aD
	}
	if jf&-129 == 67 {
		goto aD
	}
	nd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ng
	Fn9299(m, b+1760, b+560, b+544)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
aD:
	nh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ni
	goto d
ew:
	if je == 0 {
		b5 = aU
		goto b4
	}
	goto ex
ey:
	Fn10017(m, 42, 3200)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Fn10017(m, 42, 3816)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	if jj&8 == 0 {
		goto ey
	}
	aO = aH
	goto aq
dI:
	jh = i + rw + dv*24 + 8
	goto dJ
dK:
	ji = 12
	goto dL
dN:
	jl = aH<<3 + aH&-8 + 8
	goto dO
U:
	W = base.I32_trunc_sat_f64_u(j)
	jo = 2147483647
	if uint32(W) < uint32(jo) {
		goto ez
	}
	jp = jo
eA:
	eX = e & 4294967295
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = kL
	eY = eW
eB:
	dw = base.I32_trunc_sat_f64_u(d3)
	if dw == 0 {
		goto b
	}
	X = f + dw
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if bD != 0 {
		goto eC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = d3
	rF = *(*int32)(unsafe.Add(a, uint32(X)))
	dx = rF * 20
	aI = *(*int32)(unsafe.Add(a, uint32(X)+12))
	jq = dx + aI
	if eX != 5 {
		goto eD
	}
	if dx < 1 {
		goto b
	}
	bE = aI
eE:
	jr = f + bE
	rG = *(*int32)(unsafe.Add(a, uint32(jr+4)))
	if rG != jp {
		goto eF
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(jr+18))))
	if rH&255 == 5 {
		Y = bE
		goto r
	}
eF:
	js = bE + 20
	if js < jq {
		bE = js
		goto eE
	}
b:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e3
	nN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nN
	kf = base.I32_wrap_i64(e3)
	if kf == 7 {
		goto aE
	}
	if kf != 33 {
		goto eG
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nP
	Fn9297(m, b+1744, b+288)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
aF:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nT
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b6
	kh = base.I32_wrap_i64(b6)
	if kh == 7 {
		b8 = b6
		goto aG
	}
	if kh != 33 {
		goto eH
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n1
	Fn9298(m, b+1760, b+256, b+240, b+224, b+208)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n3
	goto d
b6:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nD
	Fn9295(m, b+1648, b+464)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	te = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	kL = te
	eW = nE
	goto U
ez:
	jp = W
	goto eA
aH:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n8
	sm = *(*int32)(unsafe.Add(a, _consts[40]))
	th = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	kk = f + base.I32_trunc_sat_f64_u(th)
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(kk)+6)))
	if dS != 0 {
		goto eI
	}
	kl = kk + 12
eJ:
	sn = *(*int32)(unsafe.Add(a, uint32(kl)))
	if dS != 0 {
		goto eK
	}
	km = 20
eL:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(f+sn+aN*km+16))))
	if kn&1 == 0 {
		goto eM
	}
	ti = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	ko = f + base.I32_trunc_sat_f64_u(ti)
	so = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(ko)+6)))
	if sp != 0 {
		goto eN
	}
	kp = aN*20 + 8
eO:
	kq = *(*int32)(unsafe.Add(a, uint32(f+kp+so)+4))
	if kq == 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(kq)
	e5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e5
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = od
	Fn9870(m, b+1760, b+336, b+320, b+304)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
	goto d
E:
	aN = dR + -1
	goto aH
aI:
	if dQ != 0 {
		dR = dQ
		goto E
	}
	goto b
aJ:
	if base.F64_lt(af, float64(0)) != 0 {
		goto eP
	}
	kd = 2147483647
eQ:
	if base.F64_ne(af, af) != 0 {
		goto eR
	}
	ke = kd
eS:
	dQ = ke
	goto aI
eC:
	if eX != 5 {
		goto eT
	}
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if jL == 0 {
		goto b
	}
	rX = 0
	rY = *(*int32)(unsafe.Add(a, _consts[40]))
	rZ = *(*int32)(unsafe.Add(a, uint32(f+rY+bD*24)+8))
	bJ = f + 17 + rZ
	dH = rX
eU:
	r0 = *(*int32)(unsafe.Add(a, uint32(bJ+-5)))
	if r0 != W {
		goto eV
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if r1&255 == 5 {
		aN = dH
		goto aH
	}
eV:
	jM = dH + 1
	if jL != jM {
		bJ = bJ + 12
		dH = jM
		goto eU
	}
	goto b
r:
	if Y == 0 {
		goto b
	}
	rW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(Y-rW), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	dQ = base.I32_trunc_sat_f64_s(af)
	goto aI
eD:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if jt&8 != 0 {
		goto eW
	}
	if dx < 1 {
		goto b
	}
	aJ = aI
eX:
	dy = f + aJ
	rI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if rI != d {
		goto eY
	}
	ju = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	if ju == W {
		Y = aJ
		goto r
	}
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(dy+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(ju)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eZ
	nF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nG
	rJ = Fn10130(m, b+368, b+352)
	a = m.M
	if rJ != 0 {
		Y = aJ
		goto r
	}
eY:
	jv = aJ + 20
	if jv < jq {
		aJ = jv
		goto eX
	}
	goto b
eW:
	if jt&32 == 0 {
		goto eZ
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nI
	jw = b + 1760
	rK = 0
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	tf = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bF = jx + base.I32_trunc_sat_f64_u(tf)
	rL = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	dz = jx + rL
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+19)))
	bG = dA & 31
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	jz = int32(1) << (uint(dA) % 32)
	if jz < 16 {
		bH = rK
		goto aK
	}
	if 15 < uint32(bG) {
		goto e0
	}
	aS = base.F64_convert_i32_u(int32(5) << (uint(bG) % 32))
e1:
	if base.F64_gt(aS, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aS, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	bH = base.I32_trunc_sat_f64_s(aS)
aK:
	dB = int32(int64(dz) + int64(int32(20)<<(uint(dA)%32)))
	if bH == 0 {
		goto e2
	}
	base.MemoryFill(m, dB, int32(0), bH)
e2:
	if jy < 1 {
		goto e3
	}
	bI = 0
e4:
	rN = *(*int32)(unsafe.Add(a, uint32(dz+bI*20)))
	jA = rN
e5:
	aK = jA & int32(int64(int32(2)<<(uint(bG)%32))+int64(int32(-1)))
	if jz < 32769 {
		goto e6
	}
	jB = 2
	jC = dB + int32(uint32(aK)>>(uint(jB)%32))*20 + aK<<(uint(jB)%32)&12
	rO = *(*int32)(unsafe.Add(a, uint32(jC)))
	if rO != 0 {
		goto aM
	}
	jD = bI + 1
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	dC = jD
e7:
	if dC != jy {
		bI = dC
		goto e4
	}
e3:
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(jw))) = e0
	*(*int64)(unsafe.Add(a, uint32(jw)+8)) = e0
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	rR = rQ & 223
	*(*uint8)(unsafe.Add(a, uint32(bF)+4)) = uint8(rR)
eZ:
	jG = f + aI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+19)))
	jH = int32(int64(jG) + int64(int32(20)<<(uint(dD)%32)))
	jI = d
e8:
	aL = jI & int32(int64(int32(2)<<(uint(dD)%32))+int64(int32(-1)))
	if int32(1)<<(uint(dD)%32) < 32769 {
		goto e9
	}
	jJ = 2
	rS = *(*int32)(unsafe.Add(a, uint32(jH+int32(uint32(aL)>>(uint(jJ)%32))*20+aL<<(uint(jJ)%32)&12)))
	dE = rS
fa:
	if dE == 0 {
		goto b
	}
	dF = aI + -20 + dE*20
	dG = f + dF
	rU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if rU != d {
		goto fb
	}
	jK = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if jK == W {
		Y = dF
		goto r
	}
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(dG)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(jK)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e1
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nK
	rV = Fn10130(m, b+400, b+384)
	a = m.M
	if rV != 0 {
		Y = dF
		goto r
	}
fb:
	jI = aL + 1
	goto e8
aL:
	rM = Fn10005(m, aS)
	a = m.M
	bH = rM
	goto aK
e0:
	aS = base.F64_convert_i32_s(int32(10) << (uint(bG) % 32))
	goto e1
fc:
	jF = bI + 1
	*(*uint16)(unsafe.Add(a, uint32(jE))) = uint16(jF)
	dC = jF
	goto e7
aM:
	jA = aK + 1
	goto e5
e6:
	jE = dB + aK>>3*20 + aK<<1&14
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(jE))))
	if rP == 0 {
		goto fc
	}
	goto aM
e9:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(jH+aL>>3*20+aL<<1&14))))
	dE = rT
	goto fa
eT:
	if bD == 1 {
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, _consts[40]))
	jO = bD * 24
	jP = jN + jO
	jQ = f + jP
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(jQ)+6)))
	if 11 < uint32(Z) {
		goto fd
	}
	if Z == 0 {
		goto b
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(jQ)+8))
	dI = f + r2 + 8
	dJ = 0
fe:
	r3 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if r3 == d {
		goto ff
	}
	jR = dJ + 1
	if Z != jR {
		dI = dI + 12
		dJ = jR
		goto fe
	}
	goto b
aN:
	se = *(*int32)(unsafe.Add(a, uint32(f+ka+jO)+8))
	kb = f + se + bO*12
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if kc == W {
		dR = bO
		goto E
	}
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(kb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(kc)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e2
	nL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nM
	sf = Fn10130(m, b+448, b+432)
	a = m.M
	if sf == 0 {
		goto b
	}
	dR = bO
	goto E
ff:
	ka = jN
	bO = dJ + 1
	goto aN
fd:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = aa + jP
	jS = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	bK = 32
fg:
	bL = bK << 1
	if bK < Z<<1 {
		bK = bL
		goto fg
	}
	dL = bK + -1
	if jS != 0 {
		j0 = jS
		goto fh
	}
	if uint32(bL) < 8193 {
		goto fi
	}
	r4 = Fn10019(m, bL, 0)
	a = m.M
	aM = r4
F:
	jV = 2147483647
	if uint32(aM) < uint32(jV) {
		goto fj
	}
	bN = jV
fk:
	if Z < 1 {
		goto fl
	}
	dN = 0
fm:
	sa = *(*int32)(unsafe.Add(a, uint32(aa+jT+8+dN*12)))
	jW = sa
fn:
	jX = jW & dL
	jY = 1
	jZ = aa + bN + jX<<(uint(jY)%32)
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(jZ))))
	if sb != 0 {
		jW = jX + jY
		goto fn
	}
	dO = dN + 1
	*(*uint16)(unsafe.Add(a, uint32(jZ))) = uint16(dO)
	if dO < Z {
		dN = dO
		goto fm
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = bN
	j0 = bN
fh:
	j1 = aa + j0
	j2 = d & dL
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(j1+j2<<1))))
	if j3 == 0 {
		goto aO
	}
	j4 = j3
	j5 = j2
fo:
	j6 = j4 & 65535
	sc = *(*int32)(unsafe.Add(a, uint32(aa+jT+-4+j6*12)))
	if sc == d {
		goto fp
	}
	j7 = 1
	j8 = (j5 + j7) & dL
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(j1+j8<<(uint(j7)%32)))))
	if j9 == 0 {
		goto aO
	}
	j4 = j9
	j5 = j8
	goto fo
aP:
	if dP == 0 {
		goto b
	}
	sd = *(*int32)(unsafe.Add(a, _consts[40]))
	ka = sd
	bO = dP
	goto aN
fi:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bL)>>3))+uint32(_consts[46]))))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(jU<<1)+uint32(_consts[47]))))
	dM = jU * 12
	ab = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[48])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[49])))
	if uint32(r5) <= uint32(ab) {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[48]))) = ab + bM
	r6 = 0
	r7 = *(*int32)(unsafe.Add(a, _consts[44]))
	r8 = 254
	*(*uint8)(unsafe.Add(a, uint32(r7+int32(uint32(ab)>>4)))) = uint8(r8)
	if bM == r6 {
		aM = ab
		goto F
	}
	base.MemoryFill(m, aa+ab, int32(0), bM)
	aM = ab
	goto F
fq:
	r9 = Fn10019(m, bM, 0)
	a = m.M
	aM = r9
	goto F
fj:
	bN = aM
	goto fk
aO:
	dP = 0
	goto aP
fp:
	dP = j6
	goto aP
eP:
	kd = -2147483648
	goto eQ
eR:
	ke = 0
	goto eS
aE:
	tg = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	kg = f + base.I32_trunc_sat_f64_u(tg)
	nS = int64(*(*uint8)(unsafe.Add(a, uint32(kg)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = nS
	sj = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(sj)
	goto aF
eG:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nR
	Fn9295(m, b+1760, b+272)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if si == 7 {
		goto aE
	}
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e4
	goto aF
aG:
	kM = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ki = base.I32_trunc_sat_f64_u(kM)
	if ki == dw {
		goto j
	}
	kj = 0
	if base.B2i32(b8 == 7)&base.B2i32(ki == kj) == kj {
		d3 = kM
		eY = b8
		goto eB
	}
	goto j
eH:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n5
	Fn9295(m, b+1760, b+192)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b7
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n6
	if b7 == 0 {
		goto j
	}
	b8 = b7
	goto aG
eM:
	if kn&8 == 0 {
		goto a3
	}
	goto j
eI:
	kl = f + sm + dS*24 + 8
	goto eJ
eK:
	km = 12
	goto eL
eN:
	kp = aN<<3 + aN&-8 + 8
	goto eO
ar:
	sv = *(*int32)(unsafe.Add(a, _consts[0]))
	tj = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(sv+base.I32_trunc_sat_f64_u(tj))+4)))
	kP = base.F64_convert_i32_u(sw & 1)
	goto dG
dE:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = om
	Fn9295(m, b+1744, b+144)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if su != 7 {
		goto dH
	}
	goto ar
dF:
	if base.B2i32(e7 == 0) != 0 {
		dT = 1
		goto as
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ok
	ss = Fn10003(m, b+160)
	a = m.M
	dT = base.B2i32(ss == 0)
	goto as
dy:
	kv = dU + kt
	kw = aO << 3
	*(*float64)(unsafe.Add(a, uint32(kv+kw+aO&-8+8))) = kQ
	*(*uint8)(unsafe.Add(a, uint32(kv+aO+kw&-64))) = uint8(b9)
	goto dz
aQ:
	sO = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*uint8)(unsafe.Add(a, uint32(sO+int32(uint32(s)>>4)))) = uint8(sF)
	goto h
dD:
	if s&8191 != 0 {
		goto h
	}
	goto aQ
dC:
	sI = 0
	sJ = *(*int32)(unsafe.Add(a, _consts[50]))
	dW = sJ + dV*12
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+2)))
	if sK&8 == sI {
		kC = dV
		goto fr
	}
	sL = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	kC = sL
fr:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	sN = base.I32_rem_u_s(s-kC<<13, sM)
	if sN == 0 {
		goto aQ
	}
	goto h
	goto h
}

package p108

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p107"
	"unsafe"
)

func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dE, b, dF, dG, aS, c, g, dH, h, ad, dI, aT, aU, aV, dJ, dK int32
	var aW, i, dL, j, ae, dM, aX, aY, aZ, dN, dO, dP, a0, k, dQ, l int32
	var af, dR, a1, a2, a3, dS, dT, dU, dV, dW, dX, dY, a4, n, dZ, o int32
	var ag, d0, a5, a6, a7, d1, d2, d3, d4, a8, f, p, d5, e, a9, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, ba, q, eg, r, ah, eh, bb int32
	var bc, bd, ei, ej, ek, el, em, en, eo, ep, be, s, eq, t, ai, er int32
	var bf, bg, bh, es, et, eu, ev, ew, ex, bi, u, ey, v, aj, ez, bj int32
	var bk, bl, eA, eB, eC, eD, bm, w, eE, x, ak, eF, bn, bo, bp, eG int32
	var eH, eI, eJ, bq, y, eK, z, al, eL, br, bs, bt, eM, eN, eO, bu int32
	var A, eP, B, am, eQ, bv, bw, bx, eR, eS, eT, eU, eV, eW, by, C int32
	var eX, D, an, eY, bz, bA, bB, eZ, e0, e1, e2, e3, e4, bC, bD, ao int32
	var ap, bE, aq, E, F, e5, e6, e7, e8, e9, fa, bF, G, fb, H, ar int32
	var fc, bG, bH, bI, fd, fe, bJ, I, ff, J, as, fg, bK, bL, bM, fh int32
	var fi, fj, bN, K, fk, L, at, fl, bO, bP, bQ, fm, fn, fo, fp, bR int32
	var N, fq, O, au, fr, bS, bT, bU, fs, ft, bV, bW, fu, fv, bX, P int32
	var fw, Q, av, fx, bY, bZ, b0, fy, fz, b1, R, fA, S, aw, fB, b2 int32
	var b3, b4, fC, fD, fE, fF, fG, fH, b5, T, fI, U, ax, fJ, b6, b7 int32
	var b8, fK, fL, b9, V, fM, W, ay, fN, ca, cb, cc, fO, fP, fQ, cd int32
	var X, fR, Y, az, fS, ce, cf, cg, fT, fU, ch, Z, fV, aa, aA, fW int32
	var ci, cj, ck, fX, fY, fZ, f0 int32
	var d, f1, f2, f3, f4, cl, cm, f5, f6, cn, f7, f8, f9, ga, co, gb int64
	var cp, cq, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, aB, aC int64
	var gp, gq, gr, gs, gt, gu, gv, gw, cr, gx, gy, cs, ct, gz, gA, cu int64
	var cv, cw, gB, gC, gD, gE, gF, gG, aD, aE, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, cx, gP, gQ, gR, gS, gT, cy, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, cz, cA, g4, g5, cB, g6, g7, g8, g9, ha, hb, hc, hd int64
	var cC, he, hf, hg, hh, hi, hj, hk, hl, cD, cE, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, cF, cG, hE int64
	var hF, cH, cI, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, aF, aG, hZ, h0, h1, h2, h3, h4, cJ, h5 int64
	var h6, cK, h7, h8, h9, ia, ib, ic, cL, cM, cN, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, aH, aI, ir, is, it, iu, cO, iv int64
	var iw, ix, iy, iz, iA, cP, cQ, cR, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, cS, cT, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, cU, i0, i1, ab, ac, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, cV, jo int64
	var jp, cW, cX, jq, jr, js, jt, ju, jv, jw, jx, aJ, aK, jy, jz, jA int64
	var jB, jC, jD, jE, jF, cY, cZ, c0, c1, jG, jH, jI, jJ, jK, jL, c2 int64
	var c3, c4, c5, jM, jN, c6, jO, jP, jQ, jR, jS, jT, c7, c8, aL, jU int64
	var c9, jV, jW, jX, da, jY, jZ, j0, j1, j2, j3, j4, db, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, aM, aN, ki, kj, kk, kl int64
	var km, kn, dc, ko, kp, kq, kr, ks, kt, ku, kv, aO, aP, dd, de, kw int64
	var kx, ky, kz, kA, kB, kC, kD, df, dg, dh, di, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, aQ, aR, kM, kN, kO, kP, kQ, kR, kS, kT, dj, kU, kV int64
	var kW, kX, kY, kZ, k0 int64
	var k1, k2, k3, k4, k5, k6, k7, dk, dl, k8, k9, la, lb, dm, dn, do float64
	var dp, dq, dr, lc, ld, le, lf, ds, lg, lh, dt, du, dv, dw, li, lj float64
	var lk, ll, lm, dx, dy, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx float64
	var ly, lz, lA, dz, dA, lB, lC, lD, dB, lE, lF, lG, lH, dC, dD, lI float64
	var lJ, lK, lL, lM, lN, lO, lP float64
	dE = m.G0
	b = dE - 4592
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dF-(b+2544)) < 131073 {
		goto h
	}
	Fn8678(m, b+2544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	aS = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f1 == 7 {
		goto U
	}
	g = aS
V:
	if g == 0 {
		h = aS
		goto W
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dH
W:
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(ad)>>16) != h {
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aT = c + dI
	aU = ad & 65535
	aV = aU << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f2
	k2 = *(*float64)(unsafe.Add(a, uint32(aT+aV+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = k2
X:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cl
	Fn10157(m, b+2496, b+2040, 263368, 3302232)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 0
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f6
	cn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cn
	aW = 0
	k3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f7 == cn {
		goto Y
	}
	i = aW
Z:
	if i == 0 {
		j = aW
		goto aa
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dL
aa:
	if j == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[3])))
	if int32(uint32(ae)>>16) != j {
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aX = c + dM
	aY = ae & 65535
	aZ = aY << 3
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f8
	k4 = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = k4
ab:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = co
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gb
	if base.I32_wrap_i64(co) == 0 {
		goto ac
	}
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cp
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cq
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cq
	Fn9166(m, b+2224, b+2008, 263368, b+1992, 3302376, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gh
	Fn9907(m, b+2224, b+1976)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gj
	a0 = 0
	k5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gk == 7 {
		goto ad
	}
	k = a0
ae:
	if k == 0 {
		l = a0
		goto af
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dQ
af:
	if l == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(af)>>16) != l {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a1 = c + dR
	a2 = af & 65535
	a3 = a2 << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gl
	k6 = *(*float64)(unsafe.Add(a, uint32(a1+a3+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = k6
ag:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aC
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gs
	Fn9870(m, b+2464, b+1944, b+1928, b+1912)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if dU == 0 {
		goto ah
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gw
	Fn9166(m, b+2512, b+1896, 129200, b+1880, 3302520, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if cr == 0 {
		goto l
	}
	if cr != 7 {
		goto ai
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(k7) == 0 {
		goto l
	}
ai:
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gy
	Fn10157(m, b+2224, b+1864, 290720, 3302592)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cs
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gA
	Fn10157(m, b+2224, b+1848, 245624, 3302664)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cu
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(cw+-1) {
		goto aj
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto m
	}
c:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cB+-1) {
		goto ak
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto n
	}
d:
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cC+-1) {
		goto al
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l6)))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto o
	}
p:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hz
	be = 0
	le = *(*float64)(unsafe.Add(a, uint32(l2)))
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hA == 7 {
		goto am
	}
	s = be
an:
	if s == 0 {
		t = be
		goto ao
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eq
ao:
	if t == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[5])))
	if int32(uint32(ai)>>16) != t {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bf = c + er
	bg = ai & 65535
	bh = bg << 3
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hB
	lf = *(*float64)(unsafe.Add(a, uint32(bf+bh+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lf
ap:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cF
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hF
	Fn10157(m, b+2224, b+1448, 97528, 3303312)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cH
	eu = Fn10129(m, b+1432, 102424, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hG
	if eu != 0 {
		goto aq
	}
	ds = float64(1)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = ds
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 2
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hI
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hO
	Fn9933(m, b+2352, b+1416, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if ew == 0 {
		goto as
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hS
	Fn9166(m, b+2336, b+1336, 124488, b+1320, 3303384, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
at:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hU
	bi = 0
	lg = *(*float64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hV == 7 {
		goto au
	}
	u = bi
av:
	if u == 0 {
		v = bi
		goto aw
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ey
aw:
	if v == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[6])))
	if int32(uint32(aj)>>16) != v {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bj = c + ez
	bk = aj & 65535
	bl = bk << 3
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hW
	lh = *(*float64)(unsafe.Add(a, uint32(bj+bl+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lh
ax:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h4
	Fn9876(m, b+2320, b+1288, b+1272, b+1256, b+1240)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(cJ+-1) {
		goto ay
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) == 1 {
		goto s
	}
b:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(dc+-1) {
		goto az
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) == 1 {
		goto t
	}
e:
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kH
	cd = 0
	lM = *(*float64)(unsafe.Add(a, uint32(l2)))
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kI == 7 {
		goto aA
	}
	X = cd
aB:
	if X == 0 {
		Y = cd
		goto aC
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = fR
aC:
	if Y == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[7])))
	if int32(uint32(az)>>16) != Y {
		goto u
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	ce = c + fS
	cf = az & 65535
	cg = cf << 3
	kJ = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kJ
	lN = *(*float64)(unsafe.Add(a, uint32(ce+cg+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lN
aD:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kP
	Fn9870(m, b+2224, b+88, b+72, b+56)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ch = 0
	lO = *(*float64)(unsafe.Add(a, uint32(l2)))
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kQ == 7 {
		goto aE
	}
	Z = ch
aF:
	if Z == 0 {
		aa = ch
		goto aG
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = fV
aG:
	if aa == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[8])))
	if int32(uint32(aA)>>16) != aa {
		goto v
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	ci = c + fW
	cj = aA & 65535
	ck = cj << 3
	kR = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kR
	lP = *(*float64)(unsafe.Add(a, uint32(ci+ck+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lP
w:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dj
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kU
	if base.I32_wrap_i64(dj) == 0 {
		goto aH
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kY
	Fn9166(m, b+2224, b+24, 263368, b+8, 3305256, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k0
aI:
	m.G0 = b + 4592
	return
a:
	return
U:
	g = base.I32_trunc_sat_f64_u(k1)
	goto V
i:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f4
	Fn9162(m, b+2224, b+2056, 245536, 3302160)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto X
Y:
	i = base.I32_trunc_sat_f64_u(k3)
	goto Z
j:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ga
	Fn9162(m, b+2224, b+2024, 245536, 3302304)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ab
f:
	Fn10017(m, 42, 243456)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jp
	e9 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if e9 == 0 {
		goto aJ
	}
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cW
	cX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cX
	jq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cX
	Fn9166(m, b+2224, b+728, 211112, b+712, 3304104, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jt
	bF = 0
	lv = *(*float64)(unsafe.Add(a, uint32(l2)))
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ju == 7 {
		goto aK
	}
	G = bF
aL:
	if G == 0 {
		H = bF
		goto aM
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = fb
aM:
	if H == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[9])))
	if int32(uint32(ar)>>16) != H {
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bG = c + fc
	bH = ar & 65535
	bI = bH << 3
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jv
	lw = *(*float64)(unsafe.Add(a, uint32(bG+bI+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lw
aN:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jB
	Fn9870(m, b+2224, b+680, b+664, b+648)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bJ = 0
	lx = *(*float64)(unsafe.Add(a, uint32(l2)))
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jC == 7 {
		goto aO
	}
	I = bJ
aP:
	if I == 0 {
		J = bJ
		goto aQ
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = ff
aQ:
	if J == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[10])))
	if int32(uint32(as)>>16) != J {
		goto z
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bK = c + fg
	bL = as & 65535
	bM = bL << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jD
	ly = *(*float64)(unsafe.Add(a, uint32(bK+bM+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ly
aR:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	Fn10157(m, b+2224, b+616, 267504, 3304320)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jH
	Fn9881(m, b+2224, b+600, b+584)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bN = 0
	lz = *(*float64)(unsafe.Add(a, uint32(l2)))
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jI == 7 {
		goto aS
	}
	K = bN
aT:
	if K == 0 {
		L = bN
		goto aU
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fk
aU:
	if L == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[11])))
	if int32(uint32(at)>>16) != L {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bO = c + fl
	bP = at & 65535
	bQ = bP << 3
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jJ
	lA = *(*float64)(unsafe.Add(a, uint32(bO+bQ+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lA
aV:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c2
	Fn10157(m, b+2224, b+552, 214584, 3304464)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c4
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jN
	Fn9881(m, b+2224, b+536, b+520)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(c6+-1) {
		goto aW
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto B
	}
g:
	bX = 0
	lE = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto aX
	}
	P = bX
aY:
	if P == 0 {
		Q = bX
		goto aZ
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fw
aZ:
	if Q == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[12])))
	if int32(uint32(av)>>16) != Q {
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bY = c + fx
	bZ = av & 65535
	b0 = bZ << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j2
	lF = *(*float64)(unsafe.Add(a, uint32(bY+b0+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lF
a0:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = db
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j5
	if base.I32_wrap_i64(db) == 0 {
		goto a1
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j9
	Fn9166(m, b+2224, b+376, 263368, b+360, 3304752, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kd
	b1 = 0
	lG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ke == 7 {
		goto a2
	}
	R = b1
a3:
	if R == 0 {
		S = b1
		goto a4
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fA
a4:
	if S == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[13])))
	if int32(uint32(aw)>>16) != S {
		goto D
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b2 = c + fB
	b3 = aw & 65535
	b4 = b3 << 3
	kf = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kf
	lH = *(*float64)(unsafe.Add(a, uint32(b2+b4+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lH
a5:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	ki = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kn
	Fn9876(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto aI
E:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cV
	goto x
as:
	Fn10017(m, 42, 96824)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn10017(m, 42, 96824)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96968)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	k = base.I32_trunc_sat_f64_u(k5)
	goto ae
k:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gn
	Fn9162(m, b+2224, b+1960, 269176, 3302448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto ag
m:
	a4 = 0
	k8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gD == 7 {
		goto a7
	}
	n = a4
a8:
	if n == 0 {
		o = a4
		goto a9
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dZ
a9:
	if o == 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(ag)>>16) != o {
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a5 = c + d0
	a6 = ag & 65535
	a7 = a6 << 3
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gE
	k9 = *(*float64)(unsafe.Add(a, uint32(a5+a7+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = k9
ba:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aD
	Fn10157(m, b+2448, b+1800, 214544, 3302808)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gI
	Fn1048(m, b+2384, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gO
	Fn9870(m, b+2224, b+1784, b+1768, b+1752)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(l1)
	a8 = c + l1
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+1072)))
	la = *(*float64)(unsafe.Add(a, uint32(a8)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cx
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gP
	f = b + 2192
	p = b + 1736
	d5 = m.G0
	e = d5 - 48
	m.G0 = e
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a9 == 6 {
		goto bb
	}
	if a9 != 33 {
		goto bc
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gR
	Fn8721(m, e+32, e+16)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = gT
	Fn8779(m, f, e)
	a = m.M
G:
	m.G0 = e + 48
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(cy+-1) {
		goto bd
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto H
	}
	goto f
aj:
	if cw == 0 {
		goto c
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gC
	dY = Fn10003(m, b+1832)
	a = m.M
	if dY == 0 {
		goto c
	}
	goto m
a7:
	n = base.I32_trunc_sat_f64_u(k8)
	goto a8
F:
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gG
	Fn9162(m, b+2224, b+1816, 268152, 3302736)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	lb = *(*float64)(unsafe.Add(a, uint32(p)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(lb))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(d8)>>4) & 1)
	goto G
bc:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto G
H:
	Fn9120(m, b+2224, 8)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gZ
	Fn10157(m, b+2400, b+1704, 376, 3302952)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g3
	Fn9306(m, b+2224, b+1688, b+1672)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = -2251799813685248
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cA
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cA
	Fn9895(m, b+2480, b+1656, b+1640, b+1624, 0, b+2184)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto c
bd:
	if cy == 0 {
		goto f
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gV
	d9 = Fn10003(m, b+1720)
	a = m.M
	if d9 == 0 {
		goto f
	}
	goto H
n:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hb
	Fn9166(m, b+2224, b+1592, 128088, b+1576, 3303024, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hd
	goto d
ak:
	if cB == 0 {
		goto d
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g7
	ed = Fn10003(m, b+1608)
	a = m.M
	if ed == 0 {
		goto d
	}
	goto n
o:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hh
	ba = 0
	lc = *(*float64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hi == 7 {
		goto be
	}
	q = ba
bf:
	if q == 0 {
		r = ba
		goto bg
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = eg
bg:
	if r == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[16])))
	if int32(uint32(ah)>>16) != r {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bb = c + eh
	bc = ah & 65535
	bd = bc << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hj
	ld = *(*float64)(unsafe.Add(a, uint32(bb+bd+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ld
bh:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hn
	Fn9881(m, b+2224, b+1528, b+1512)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hp
	ek = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if ek == 0 {
		goto a6
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ht
	Fn9166(m, b+2224, b+1496, 124488, b+1480, 3303168, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hv
	goto at
al:
	if cC == 0 {
		goto p
	}
	he = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hf
	ef = Fn10003(m, b+1560)
	a = m.M
	if ef == 0 {
		goto p
	}
	goto o
be:
	q = base.I32_trunc_sat_f64_u(lc)
	goto bf
I:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hl
	Fn9162(m, b+2224, b+1544, 281120, 3303096)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bh
am:
	s = base.I32_trunc_sat_f64_u(le)
	goto an
q:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hD
	Fn9162(m, b+2224, b+1464, 281120, 3303240)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ap
aq:
	ds = float64(0)
	goto ar
au:
	u = base.I32_trunc_sat_f64_u(lg)
	goto av
r:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hY
	Fn9162(m, b+2224, b+1304, 245464, 3303456)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto ax
s:
	cK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cK+-1) {
		goto bi
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l6)))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto b
	}
J:
	bm = 0
	li = *(*float64)(unsafe.Add(a, uint32(l2)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h9 == 7 {
		goto bj
	}
	w = bm
bk:
	if w == 0 {
		x = bm
		goto bl
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = eE
bl:
	if x == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[17])))
	if int32(uint32(ak)>>16) != x {
		goto K
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bn = c + eF
	bo = ak & 65535
	bp = bo << 3
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ia
	lj = *(*float64)(unsafe.Add(a, uint32(bn+bp+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lj
bm:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cL
	Fn10157(m, b+2224, b+1176, 262976, 3303600)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cN
	id = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = id
	if base.I32_wrap_i64(cN) != 72 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	eI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lk))))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(eI)
bo:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = im
	bq = 0
	ll = *(*float64)(unsafe.Add(a, uint32(l2)))
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if in == 7 {
		goto bp
	}
	y = bq
bq:
	if y == 0 {
		z = bq
		goto br
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = eK
br:
	if z == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[18])))
	if int32(uint32(al)>>16) != z {
		goto L
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	br = c + eL
	bs = al & 65535
	bt = bs << 3
	io = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = io
	lm = *(*float64)(unsafe.Add(a, uint32(br+bt+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lm
bs:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aI
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iu
	Fn9870(m, b+2288, b+1128, b+1112, b+1096)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(cO+-1) {
		goto bt
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto b
	}
bu:
	bu = 0
	ln = *(*float64)(unsafe.Add(a, uint32(l2)))
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ix == 7 {
		goto bv
	}
	A = bu
bw:
	if A == 0 {
		B = bu
		goto bx
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eP
bx:
	if B == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[19])))
	if int32(uint32(am)>>16) != B {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bv = c + eQ
	bw = am & 65535
	bx = bw << 3
	iy = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iy
	lo = *(*float64)(unsafe.Add(a, uint32(bv+bx+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lo
by:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cP
	Fn10157(m, b+2224, b+1048, 262976, 3303816)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cR
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iB
	if base.I32_wrap_i64(cR) != 72 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	eT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lp))))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(eT)
bA:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if iG != 1 {
		goto N
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if iH != 1 {
		goto N
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	lr = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(lq, lr) != 0 {
		goto O
	}
	goto E
ay:
	if cJ == 0 {
		goto b
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h6
	eC = Fn10003(m, b+1224)
	a = m.M
	if eC == 0 {
		goto b
	}
	goto s
bi:
	if cK == 0 {
		goto J
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h8
	eD = Fn10003(m, b+1208)
	a = m.M
	if eD != 0 {
		goto b
	}
	goto J
bj:
	w = base.I32_trunc_sat_f64_u(li)
	goto bk
K:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ic
	Fn9162(m, b+2224, b+1192, 245536, 3303528)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bm
bn:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ig
	Fn9872(m, b+2224, b+1160)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ii
	goto bo
bp:
	y = base.I32_trunc_sat_f64_u(ll)
	goto bq
L:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iq
	Fn9162(m, b+2224, b+1144, 280912, 3303672)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bs
bt:
	if cO == 0 {
		goto b
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iw
	eO = Fn10003(m, b+1080)
	a = m.M
	if eO == 0 {
		goto b
	}
	goto bu
bv:
	A = base.I32_trunc_sat_f64_u(ln)
	goto bw
M:
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iA
	Fn9162(m, b+2224, b+1064, 245536, 3303744)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto by
bz:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iD
	Fn9872(m, b+2224, b+1032)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iF
	goto bA
O:
	by = 0
	ls = *(*float64)(unsafe.Add(a, uint32(l2)))
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iM == 7 {
		goto bB
	}
	C = by
bC:
	if C == 0 {
		D = by
		goto bD
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eX
bD:
	if D == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[20])))
	if int32(uint32(an)>>16) != D {
		goto P
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bz = c + eY
	bA = an & 65535
	bB = bA << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iN
	lt = *(*float64)(unsafe.Add(a, uint32(bz+bB+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lt
bE:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cS
	Fn10157(m, b+2368, b+968, 262976, 3303960)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if e1 != 72 {
		goto bF
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	e2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lu))+12))
	if e2 == 0 {
		goto bG
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iR
	Fn10157(m, b+2256, b+888, 262536, 3304032)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iX
	Fn9870(m, b+2224, b+872, b+856, b+840)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iZ
bH:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jb
bI:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jn
	goto x
N:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iL
	eV = Fn10149(m, b+1016, b+1000)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 1 {
		goto E
	}
	goto O
bB:
	C = base.I32_trunc_sat_f64_u(ls)
	goto bC
P:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iP
	Fn9162(m, b+2224, b+984, 245536, 3303888)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto bE
bF:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jd
	Fn10157(m, b+2240, b+952, 262536, 6203760)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jj
	Fn9870(m, b+2224, b+936, b+920, b+904)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jl
	goto bI
bG:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bD = 72
	ao = Fn10049(m, bC, bD)
	a = m.M
	ap = c + ao
	cU = 2
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cU
	bE = 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ao + bE
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	E = Fn10049(m, bC, bD)
	a = m.M
	F = c + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + bE
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i1
	Fn10109(m, E, aq, b+824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = base.F64_convert_i32_u(ao)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = base.F64_convert_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ac
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	Fn8740(m, b+2224, b+808, b+792, b+776, b+760, b+744)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = i9
	goto bH
a1:
	Fn10017(m, 42, 96824)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 97192)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	G = base.I32_trunc_sat_f64_u(lv)
	goto aL
y:
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jx
	Fn9162(m, b+2224, b+696, 268968, 3304176)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto aN
aO:
	I = base.I32_trunc_sat_f64_u(lx)
	goto aP
z:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jF
	Fn9162(m, b+2224, b+632, 268152, 3304248)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto aR
aS:
	K = base.I32_trunc_sat_f64_u(lz)
	goto aT
A:
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jL
	Fn9162(m, b+2224, b+568, 268152, 3304392)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aV
B:
	bR = 0
	lB = *(*float64)(unsafe.Add(a, uint32(l2)))
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jQ == 7 {
		goto bJ
	}
	N = bR
bK:
	if N == 0 {
		O = bR
		goto bL
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fq
bL:
	if O == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[22])))
	if int32(uint32(au)>>16) != O {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bS = c + fr
	bT = au & 65535
	bU = bT << 3
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jR
	lC = *(*float64)(unsafe.Add(a, uint32(bS+bU+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lC
bM:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	Fn10157(m, b+2224, b+472, 262976, 3304608)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aL
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jU
	if aL == 0 {
		goto Q
	}
	if aL != 7 {
		goto bN
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(lD) == 0 {
		goto Q
	}
bN:
	bV = 0
	bW = Fn10106(m, bV, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bW))) = bV
	dB = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+2104)) = dB
	c9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c9
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jX
	Fn9212(m, b+2224, b+456, b+440)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2088)) = dB
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = da
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j0
	Fn9899(m, b+2224, b+424, b+408)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto g
aW:
	if c6 == 0 {
		goto g
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jP
	fp = Fn10003(m, b+504)
	a = m.M
	if fp == 0 {
		goto g
	}
	goto B
bJ:
	N = base.I32_trunc_sat_f64_u(lB)
	goto bK
R:
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jT
	Fn9162(m, b+2224, b+488, 245536, 3304536)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto bM
aX:
	P = base.I32_trunc_sat_f64_u(lE)
	goto aY
C:
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j4
	Fn9162(m, b+2224, b+392, 245536, 3304680)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto a0
a2:
	R = base.I32_trunc_sat_f64_u(lG)
	goto a3
D:
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kh
	Fn9162(m, b+2224, b+344, 280872, 3304824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto a5
t:
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kr
	b5 = 0
	lI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ks == 7 {
		goto bO
	}
	T = b5
bP:
	if T == 0 {
		U = b5
		goto bQ
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = fI
bQ:
	if U == 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[23])))
	if int32(uint32(ax)>>16) != U {
		goto S
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	b6 = c + fJ
	b7 = ax & 65535
	b8 = b7 << 3
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kt
	lJ = *(*float64)(unsafe.Add(a, uint32(b6+b8+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lJ
bR:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aO
	dd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dd
	de = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kz
	Fn9876(m, b+2224, b+232, b+216, b+200, b+184)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	b9 = 0
	lK = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto bS
	}
	V = b9
bT:
	if V == 0 {
		W = b9
		goto bU
	}
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fM
bU:
	if W == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[24])))
	if int32(uint32(ay)>>16) != W {
		goto T
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	ca = c + fN
	cb = ay & 65535
	cc = cb << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kB
	lL = *(*float64)(unsafe.Add(a, uint32(ca+cc+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = lL
bV:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	Fn10157(m, b+2224, b+152, 214584, 3305040)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kF
	Fn9881(m, b+2224, b+136, b+120)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto e
az:
	if dc == 0 {
		goto e
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kp
	fH = Fn10003(m, b+264)
	a = m.M
	if fH == 0 {
		goto e
	}
	goto t
bO:
	T = base.I32_trunc_sat_f64_u(lI)
	goto bP
S:
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kv
	Fn9162(m, b+2224, b+248, 268664, 3304896)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto bR
bS:
	V = base.I32_trunc_sat_f64_u(lK)
	goto bT
T:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kD
	Fn9162(m, b+2224, b+168, 268152, 3304968)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto bV
aA:
	X = base.I32_trunc_sat_f64_u(lM)
	goto aB
u:
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kL
	Fn9162(m, b+2224, b+104, 245488, 3305112)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto aD
aE:
	Z = base.I32_trunc_sat_f64_u(lO)
	goto aF
v:
	kS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kT
	Fn9162(m, b+2224, b+40, 245536, 3305184)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bU, b, bV, bW, bX, f, e, d, bY, bZ, b0, C, b1, b2, b3, b4 int32
	var D, b5, b6, b7, b8, E, b9, ca, cb, cc, F, cd, ce, cf, cg, G int32
	var ch, ci, cj, ck, cl, cm, H, I, cn, co, cp, cq, J, cr, cs, ct int32
	var cu, cv, K, cw, cx, cy, L, cz, cA, cB, cC, cD, cE, cF, N, O int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, P, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var Q, R, db, dc, dd, S, T, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, dP, dQ, U, dR, dS, V, dT, dU, dV, dW, dX, W, dY, dZ, X int64
	var Y, d0, d1, Z, aa, d2, d3, ab, d4, d5, ac, ad, d6, d7, ae, d8 int64
	var d9, u, ea, af, eb, ec, ag, ed, ee, ah, ai, ef, eg, eh, ei, ej int64
	var aj, ek, el, ak, em, en, al, eo, ep, eq, am, er, es, an, et, eu int64
	var ao, ev, ap, ew, ex, aq, ey, ez, ar, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, k, eK, eL, eM, eN, eO, eP, eQ, eR, eS, as, at, v int64
	var eT, eU, eV, eW, eX, eY, au, eZ, e0, e1, av, aw, e2, e3, l, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, fc, ax, fd, fe, ff, fg, fh, fi, fj int64
	var ay, az, aA, fk, fl, aB, aC, fm, fn, fo, fp, fq, fr, fs, aD, aE int64
	var aF, ft, fu, aG, aH, fv, fw, fx, fy, fz, fA, fB, aI, aJ, aK, fC int64
	var fD, aL, aM, fE, fF, fG, fH, fI, fJ, fK, aN, aO, aP, fL, fM, fN int64
	var fO, fP, fQ, fR, w, fS, fT, fU, fV, fW, fX, fY, fZ, f0, aQ, aR int64
	var aS, f1, f2, aT, aU, aV, f3, f4, aW, f5, f6, f7, f8, f9, ga, gb int64
	var aX, aY, aZ, a0, gc, gd, a1, ge, gf, a2, gg, gh, gi, gj, gk, a3 int64
	var a4, a5, a6, gl, a7, gm, gn, gp, n, a8, a9, gq, gr, gs, gt, ba int64
	var gu, gv, gw, gx, bb, bc, x, bd, gy, gz, be, gA, gB, gC, o, bf int64
	var bg, gD, gE, gF, gG, gH, gI, gJ, gK, gL, bh, bi, bj, bk, gM, gN int64
	var gO, bl, bm, bn, gP, gQ, gR, gS, bo, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, bp, bq, g, hp, hq, br, hr int64
	var hs, ht, hu, hv, hw, bs, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, bt, bu, p int64
	var hU, hV, hW, hX, bv, hY, hZ, h0, bw, bx, by, h1, h2, h3, h4, h int64
	var h5, q, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, r, ix, iy, iz int64
	var iA, bz, bA, i, iB, iC, bB, iD, iE, iF, iG, iH, iI, j, iJ, s int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, bC, bD, t, i6, i7, i8, i9 int64
	var ja, bE, bF, bG, bH, jb, jc, jd, bI, bJ, bK, je, jf, jg, bL, jh float64
	var bM, ji, jj, jk, bN, bO, bP, bQ, bR, bS, y, z, bT, A, B float64
	bU = m.G0
	b = bU - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bV-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
g:
	c = 0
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
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dQ
	Fn10157(m, b+3552, b+1872, 125304, 5670096)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(ja)
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bY + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694884620192186368
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bQ
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bv
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h0
	Fn10157(m, b+5616, b+704, 747848, 5670600)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	Fn4250(m, b+3392, l1, b+688)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(by+-1) {
		goto L
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto i
	}
j:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iI
	Fn10157(m, b+5616, b+528, 747848, 5670888)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iJ
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(772296)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iL
O:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iQ&4294967167 != 67 {
		goto P
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iS
Q:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iY
	Fn10157(m, b+3472, b+480, 724936, 5670960)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i0
	Fn9896(m, b+3456, b+464)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i1&4294967167 != 67 {
		goto R
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i3
l:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bD
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4694880909340442624
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4694881321657303040
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bQ = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bN
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bk
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gO
	Fn10157(m, b+5616, b+1040, 747848, 5671104)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	Fn4250(m, b+3344, l1, b+1024)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bn+-1) {
		goto S
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto o
	}
p:
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hw
	Fn10157(m, b+5616, b+864, 747848, 5671392)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hx
	if bs&4294967167 != 67 {
		goto T
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hz
U:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hE&4294967167 != 67 {
		goto V
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hG
W:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hM
	Fn10157(m, b+3488, b+816, 725136, 5671464)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hO
	Fn9896(m, b+3472, b+800)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hP&4294967167 != 67 {
		goto X
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hR
Y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bu
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4694881390376779776
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4694881321657303040
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bN = float64(127448)
	goto n
d:
	be = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[27]))))
	jk = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gC
	Fn10157(m, b+3488, b+368, 473728, 5670456)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bf = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gG
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gH&4294967167 != 67 {
		goto Z
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gJ
aa:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4694880565743058944
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bM
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a6
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gl
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gm
	ji = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ji
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gp
	Fn10157(m, b+3424, b+1696, 212688, 5672400)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gt
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jj
	if ba&4294967167 != 67 {
		goto ab
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gv
ac:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bc
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bd
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bd
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bM = float64(772608)
	goto r
ad:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gf
	Fn10157(m, b+5616, b+1568, 747848, 5672544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gg
	if a2&4294967167 != 67 {
		goto ae
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gi
af:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4694884826350616576
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a0
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gd
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c8 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c8 != 0 {
		goto ad
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4694884345314279424
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gb
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aW
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f5 != aW {
		goto ai
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jh, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f4
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto u
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4694883314522128384
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4694883726838988800
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f2
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto w
al:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fl
	Fn10157(m, b+5616, b+1376, 444352, 5671680)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cO = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cO == 0 {
		goto am
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fn
	Fn10157(m, b+3520, b+1344, 722640, 5671752)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fo&4294967167 != 67 {
		goto an
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fq
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4694881665254686720
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4694882146291023872
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4694881665254686720
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4694882008852070400
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fj
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto x
e:
	bN = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fh
	cL = Fn10003(m, b+1056)
	a = m.M
	if cL != 0 {
		goto q
	}
	goto e
f:
	bQ = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ff
	cK = Fn10003(m, b+720)
	a = m.M
	if cK != 0 {
		goto m
	}
	goto f
as:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eW
	Fn10157(m, b+3536, b+400, 473728, 5670312)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cD != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cE = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	bI = base.F64_convert_i32_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bI
	bK = bI
au:
	if base.F64_eq(bK, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eG
	L = e + l1
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eH
	jc = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jc
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	Fn10157(m, b+3472, b+64, 45304, 5670240)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eO&4294967167 != 67 {
		goto av
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eQ
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4694880153426198528
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4694880428304105472
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eE
	Fn9072(m, b+5616, b+80)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cu
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ex
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cw = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cw == 0 {
		goto b
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ez
	Fn10157(m, b+5616, b+1824, 747848, 5672472)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eA
	if ar&4294967167 != 67 {
		goto ah
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eC
	goto t
K:
	if f != 195 {
		goto aA
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cp
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	er = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = es
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cr = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cr == 0 {
		goto b
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eu
	Fn10157(m, b+5616, b+1760, 212688, 5672328)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ev
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	ct = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(ct)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cl
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = el
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cn = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cn == 0 {
		goto b
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = en
	Fn10157(m, b+5616, b+1504, 748272, 5672256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eo
	if al&4294967167 != 67 {
		goto ak
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eq
	goto w
I:
	if f != 195 {
		goto aE
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cf
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ec
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	ch = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ch == 0 {
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ee
	Fn10157(m, b+5616, b+1440, 444352, 5671536)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	cj = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cj == 0 {
		goto al
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
	Fn10157(m, b+3520, b+1408, 142880, 5671608)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if eh&4294967167 != 67 {
		goto ap
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ej
	goto x
E:
	if f != 195 {
		goto aG
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cb
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d7
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	cd = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cd == 0 {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d9
	Fn10157(m, b+5616, b+1072, 723208, 5671032)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ea
	if 1 < uint64(u+-1) {
		goto aq
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b7
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d3
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b9 = Fn10130(m, b+768, b+752)
	a = m.M
	if b9 == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d5
	Fn10157(m, b+3536, b+736, 723208, 5670528)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b3
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b5 = Fn10130(m, b+432, b+416)
	a = m.M
	if b5 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b6 = Fn10130(m, b+160, b+144)
	a = m.M
	if b6 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694884620192186368
	goto c
G:
	if f != 195 {
		goto aM
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bZ
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	b1 = Fn10130(m, b+128, b+112)
	a = m.M
	if b1 == 0 {
		goto b
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	Fn10157(m, b+3536, b+96, 232304, 5670168)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dV&4294967167 != 67 {
		goto ax
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dX
	goto z
aM:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b0
	goto aN
aK:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b4
	goto aL
aI:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b8
	goto aJ
aG:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cc
	goto aH
aE:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cg
	goto aF
aC:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cm
	goto aD
aA:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cq
	goto aB
ay:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cv
	goto az
av:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	Fn9072(m, b+5616, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))))
	je = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e1
	Fn10157(m, b+3456, b+272, 473728, 5670384)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e3
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e7
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e8&4294967167 != 67 {
		goto aO
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fa
aP:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fd
	jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4694880153426198528
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bJ) != 1 {
		goto d
	}
	goto y
at:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eY
	Fn9872(m, b+3520, b+384)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bK = bJ
	goto au
aO:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fc
	Fn9072(m, b+5616, b+176)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aP
am:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fu
	Fn10157(m, b+5616, b+1312, 444352, 5671824)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cS = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cS == 0 {
		goto aR
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fw
	Fn10157(m, b+3520, b+1280, 206696, 5671896)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fx&4294967167 != 67 {
		goto aS
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fz
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4694882283729977344
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4694882558607884288
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fs
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ao
aR:
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fD
	Fn10157(m, b+5616, b+1248, 444352, 5671968)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cW = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cW == 0 {
		goto aU
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fF
	Fn10157(m, b+3520, b+1216, 137896, 5672040)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fG&4294967167 != 67 {
		goto aV
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fI
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4694882696046837760
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4694883039644221440
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fB
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fL
	jg = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jg
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fN
	Fn10157(m, b+3504, b+1184, 444352, 5672112)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fR
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if w == 0 {
		goto A
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bL
aY:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fW&4294967167 != 67 {
		goto aZ
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fY
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4694883177083174912
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fK
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aW
A:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fT
	Fn10157(m, b+3472, b+1136, 444352, 5672184)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fV
	goto aY
aZ:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f0
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto a0
v:
	bM = float64(772632)
	goto r
ai:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f9
	c5 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 1 {
		goto s
	}
	goto v
ae:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gk
	Fn9072(m, b+5616, b+1552)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto af
ab:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gx
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ac
Z:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gL
	Fn9072(m, b+5616, b+288)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aa
o:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gS
	Fn10157(m, b+5616, b+992, 747848, 5671176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bo
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gT
	if bo&4294967167 != 67 {
		goto a1
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gV
a2:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g0&4294967167 != 67 {
		goto a3
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g2
a4:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g8
	Fn10157(m, b+3488, b+944, 725136, 5671248)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ha
	Fn9896(m, b+3472, b+928)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hb&4294967167 != 67 {
		goto a5
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hd
a6:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hj
	Fn10157(m, b+3440, b+896, 760424, 5671320)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hk&4294967167 != 67 {
		goto a7
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hm
a8:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bq
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694881390376779776
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	br = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = br
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4694881252937826304
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bn == 0 {
		goto p
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gQ
	dj = Fn10003(m, b+1008)
	a = m.M
	if dj == 0 {
		goto p
	}
	goto o
a1:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gX
	Fn9072(m, b+5616, b+976)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a2
a3:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g4
	Fn9072(m, b+5616, b+960)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a4
a5:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hf
	Fn9072(m, b+5616, b+912)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a6
a7:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ho
	Fn9072(m, b+5616, b+880)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a8
T:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hB
	Fn9072(m, b+5616, b+848)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto U
V:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hI
	Fn9072(m, b+5616, b+832)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto W
X:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hT
	Fn9072(m, b+5616, b+784)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto Y
i:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h4
	Fn10157(m, b+5616, b+656, 747848, 5670672)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h5
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(772296)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h7
bb:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ic&4294967167 != 67 {
		goto bc
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ie
bd:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = il
	Fn10157(m, b+3472, b+608, 724936, 5670744)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = in
	Fn9896(m, b+3456, b+592)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if io&4294967167 != 67 {
		goto be
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iq
bf:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iw
	Fn10157(m, b+3424, b+560, 760424, 5670816)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bT) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4694874380990152704
bh:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iy
bi:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bA
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4694880909340442624
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	bB = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bB
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4694881252937826304
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if by == 0 {
		goto j
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h2
	dA = Fn10003(m, b+672)
	a = m.M
	if dA == 0 {
		goto j
	}
	goto i
ba:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h9
	Fn9072(m, b+5616, b+640)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bb
bc:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ih
	Fn9072(m, b+5616, b+624)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto bd
be:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = is
	Fn9072(m, b+5616, b+576)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bf
bj:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iA
	Fn9072(m, b+2912, b+544)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iN
	Fn9072(m, b+5616, b+512)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto O
P:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iU
	Fn9072(m, b+5616, b+496)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto Q
R:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i5
	Fn9072(m, b+5616, b+448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bT, b, bU, bV, bW, f, e, d, bX, bY, bZ, C, b0, b1, b2, b3 int32
	var D, b4, b5, b6, b7, E, b8, b9, ca, cb, F, cc, cd, ce, cf, G int32
	var cg, ch, ci, cj, ck, cl, H, I, cm, cn, co, cp, J, cq, cr, cs int32
	var ct, cu, K, cv, cw, cx, L, cy, cz, cA, cB, cC, cD, cE, N, O int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, P, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var Q, R, da, db, dc, S, T, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var c, dO, dP, U, dQ, dR, V, dS, dT, dU, dV, dW, W, dX, dY, X int64
	var Y, dZ, d0, Z, aa, d1, d2, ab, d3, d4, ac, ad, d5, d6, ae, d7 int64
	var d8, u, d9, af, ea, eb, ag, ec, ed, ah, ai, ee, ef, eg, eh, ei int64
	var aj, ej, ek, ak, el, em, al, en, eo, ep, am, eq, er, an, es, et int64
	var ao, eu, ap, ev, ew, aq, ex, ey, ar, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, k, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, as, at, v int64
	var eS, eT, eU, eV, eW, eX, au, eY, eZ, e0, av, aw, e1, e2, l, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, ax, fc, fd, fe, ff, fg, fh, fi int64
	var ay, az, aA, fj, fk, aB, aC, fl, fm, fn, fo, fp, fq, fr, aD, aE int64
	var aF, fs, ft, aG, aH, fu, fv, fw, fx, fy, fz, fA, aI, aJ, aK, fB int64
	var fC, aL, aM, fD, fE, fF, fG, fH, fI, fJ, aN, aO, aP, fK, fL, fM int64
	var fN, fO, fP, fQ, w, fR, fS, fT, fU, fV, fW, fX, fY, fZ, aQ, aR int64
	var aS, f0, f1, aT, aU, aV, f2, f3, aW, f4, f5, f6, f7, f8, f9, ga int64
	var aX, aY, aZ, a0, gb, gc, a1, gd, ge, a2, gf, gg, gh, gi, gj, a3 int64
	var a4, a5, a6, gk, a7, gl, gm, gn, n, a8, a9, gp, gq, gr, gs, ba int64
	var gt, gu, gv, gw, bb, bc, x, gx, gy, bd, gz, gA, gB, o, be, bf int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, bg, bh, bi, bj, gL, gM, gN int64
	var bk, bl, bm, gO, gP, gQ, gR, bn, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, bo, bp, g, ho, hp, bq, hq, hr int64
	var hs, ht, hu, hv, br, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bs, bt, p, hT int64
	var hU, hV, hW, bu, hX, hY, hZ, bv, bw, bx, h0, h1, h2, h3, h, h4 int64
	var q, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, r, iw, ix, iy, iz int64
	var by, bz, i, iA, iB, bA, iC, iD, iE, iF, iG, iH, j, iI, s, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, bB, bC, t, i5, i6, i7, i8 int64
	var i9, bD, bE, bF, bG, ja, jb, jc, bH, bI, bJ, jd, je, jf, bK, jg float64
	var bL, jh, ji, jj, bM, bN, bO, bP, bQ, bR, y, z, bS, A, B float64
	bT = m.G0
	b = bT - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bU-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	c = 0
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
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dP
	Fn10157(m, b+3552, b+1872, 125304, 5726040)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i9)
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bX + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695163827426164736
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bu
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hZ
	Fn10157(m, b+5616, b+704, 747848, 5726544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	Fn4299(m, b+3392, l1, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bx+-1) {
		goto L
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto i
	}
j:
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iH
	Fn10157(m, b+5616, b+528, 747848, 5726832)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iI
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(804816)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iK
O:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iP&4294967167 != 67 {
		goto P
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iR
Q:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iX
	Fn10157(m, b+3472, b+480, 724936, 5726904)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iZ
	Fn9896(m, b+3456, b+464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i0&4294967167 != 67 {
		goto R
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i2
l:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bC
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695160254013374464
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695160803769188352
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bP = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bM
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bj
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gN
	Fn10157(m, b+5616, b+1040, 747848, 5727048)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bk
	Fn4299(m, b+3344, l1, b+1024)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bm+-1) {
		goto S
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto o
	}
p:
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hv
	Fn10157(m, b+5616, b+864, 747848, 5727336)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = br
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hw
	if br&4294967167 != 67 {
		goto T
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hy
U:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hD&4294967167 != 67 {
		goto V
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hF
W:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hL
	Fn10157(m, b+3488, b+816, 725136, 5727408)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hN
	Fn9896(m, b+3472, b+800)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hO&4294967167 != 67 {
		goto X
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hQ
Y:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bt
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695160872488665088
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695160803769188352
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bM = float64(127448)
	goto n
d:
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(S)
	T = e + S
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[27]))))
	jj = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gB
	Fn10157(m, b+3488, b+368, 473728, 5726400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	be = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gF
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gG&4294967167 != 67 {
		goto Z
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gI
aa:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695159910415990784
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bL
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a6
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gk
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(Q)
	R = e + Q
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gl
	jh = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jh
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	Fn10157(m, b+3424, b+1696, 212688, 5728344)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a8 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gs
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ji
	if ba&4294967167 != 67 {
		goto ab
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gu
ac:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bc
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695163415109304320
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bL = float64(474904)
	goto r
ad:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ge
	Fn10157(m, b+5616, b+1568, 747848, 5728488)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gf
	if a2&4294967167 != 67 {
		goto ae
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gh
af:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695164033584594944
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a0
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gc
	a1 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a0
	c7 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c7 != 0 {
		goto ad
	}
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695163621267734528
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ga
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aW
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f4 != aW {
		goto ai
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jg, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f3
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto u
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695162865353490432
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695163277670350848
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f1
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto w
al:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fk
	Fn10157(m, b+5616, b+1376, 444352, 5727624)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	cN = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cN == 0 {
		goto am
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fm
	Fn10157(m, b+3520, b+1344, 722640, 5727696)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fn&4294967167 != 67 {
		goto an
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fp
ao:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695161422244478976
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695161697122385920
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695161147366572032
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4694882008852070400
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fi
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
e:
	bM = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	cK = Fn10003(m, b+1056)
	a = m.M
	if cK != 0 {
		goto q
	}
	goto e
f:
	bP = float64(127440)
	goto h
ar:
	if ac == 0 {
		goto f
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fe
	cJ = Fn10003(m, b+720)
	a = m.M
	if cJ != 0 {
		goto m
	}
	goto f
as:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn10157(m, b+3536, b+400, 473728, 5726256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cC != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cD = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jc))))
	bH = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bH
	bJ = bH
au:
	if base.F64_eq(bJ, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eF
	L = e + l1
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eG
	jb = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jb
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	Fn10157(m, b+3472, b+64, 45304, 5726184)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eN&4294967167 != 67 {
		goto av
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eP
aw:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695159498099130368
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695159772977037312
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	Fn9072(m, b+5616, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = ct
az:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	cv = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cv == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ey
	Fn10157(m, b+5616, b+1824, 747848, 5728416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ez
	if ar&4294967167 != 67 {
		goto ah
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eB
	goto t
K:
	if f != 195 {
		goto aA
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = co
aB:
	if J != 117 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = am
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = er
	an = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cq = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cq == 0 {
		goto b
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = et
	Fn10157(m, b+5616, b+1760, 212688, 5728272)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eu
	if base.I32_wrap_i64(ao) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ja))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cs)
	goto u
J:
	if f != 195 {
		goto aC
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ck
aD:
	I = H & 65535
	if I == 105 {
		goto ag
	}
	if I != 110 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	ak = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aj
	cm = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cm == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = em
	Fn10157(m, b+5616, b+1504, 748272, 5728200)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = en
	if al&4294967167 != 67 {
		goto ak
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ep
	goto w
I:
	if f != 195 {
		goto aE
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = ce
aF:
	if G != 105 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = af
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eb
	ag = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	cg = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cg == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ed
	Fn10157(m, b+5616, b+1440, 444352, 5727480)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	ci = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ci == 0 {
		goto al
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ef
	Fn10157(m, b+3520, b+1408, 142880, 5727552)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if eg&4294967167 != 67 {
		goto ap
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ei
	goto x
E:
	if f != 195 {
		goto aG
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ca
aH:
	if F != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d6
	ae = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	cc = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cc == 0 {
		goto b
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d8
	Fn10157(m, b+5616, b+1072, 723208, 5726976)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d9
	if 1 < uint64(u+-1) {
		goto aq
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b6
aJ:
	if E != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d2
	ab = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	b8 = Fn10130(m, b+768, b+752)
	a = m.M
	if b8 == 0 {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	Fn10157(m, b+3536, b+736, 723208, 5726472)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ac+-1) {
		goto ar
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b2
aL:
	if D != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	X = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	b4 = Fn10130(m, b+432, b+416)
	a = m.M
	if b4 != 0 {
		goto as
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d0
	Z = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	b5 = Fn10130(m, b+160, b+144)
	a = m.M
	if b5 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695163827426164736
	goto c
G:
	if f != 195 {
		goto aM
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bY
aN:
	if C != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = U
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	V = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	b0 = Fn10130(m, b+128, b+112)
	a = m.M
	if b0 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	Fn10157(m, b+3536, b+96, 232304, 5726112)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dU&4294967167 != 67 {
		goto ax
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dW
	goto z
aM:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bZ
	goto aN
aK:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b3
	goto aL
aI:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b7
	goto aJ
aG:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cb
	goto aH
aE:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cf
	goto aF
aC:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cl
	goto aD
aA:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cp
	goto aB
ay:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cu
	goto az
av:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	Fn9072(m, b+5616, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(N)
	O = e + N
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))))
	jd = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	Fn10157(m, b+3456, b+272, 473728, 5726328)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e6
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e7&4294967167 != 67 {
		goto aO
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e9
aP:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fc
	je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695159498099130368
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bI) != 1 {
		goto d
	}
	goto y
at:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	Fn9872(m, b+3520, b+384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bJ = bI
	goto au
aO:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	Fn9072(m, b+5616, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aP
am:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ft
	Fn10157(m, b+5616, b+1312, 444352, 5727768)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	cR = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cR == 0 {
		goto aR
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fv
	Fn10157(m, b+3520, b+1280, 206696, 5727840)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fw&4294967167 != 67 {
		goto aS
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fy
aT:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695161834561339392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695162109439246336
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fr
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ao
aR:
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fC
	Fn10157(m, b+5616, b+1248, 444352, 5727912)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cV = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cV == 0 {
		goto aU
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	Fn10157(m, b+3520, b+1216, 137896, 5727984)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fF&4294967167 != 67 {
		goto aV
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fH
aW:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695162246878199808
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fK
	jf = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jf
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fM
	Fn10157(m, b+3504, b+1184, 444352, 5728056)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fQ
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if w == 0 {
		goto A
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bK
aY:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fV&4294967167 != 67 {
		goto aZ
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fX
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695162727914536960
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fJ
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aW
A:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fS
	Fn10157(m, b+3472, b+1136, 444352, 5728128)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fU
	goto aY
aZ:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fZ
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto a0
v:
	bL = float64(0)
	goto r
ai:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f8
	c4 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 1 {
		goto s
	}
	goto v
ae:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gj
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto af
ab:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gw
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ac
Z:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	Fn9072(m, b+5616, b+288)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aa
o:
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gR
	Fn10157(m, b+5616, b+992, 747848, 5727120)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bn
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gS
	if bn&4294967167 != 67 {
		goto a1
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gU
a2:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gZ&4294967167 != 67 {
		goto a3
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g1
a4:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g7
	Fn10157(m, b+3488, b+944, 725136, 5727192)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g9
	Fn9896(m, b+3472, b+928)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if ha&4294967167 != 67 {
		goto a5
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hc
a6:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	Fn10157(m, b+3440, b+896, 760424, 5727264)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hj&4294967167 != 67 {
		goto a7
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hl
a8:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bp
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695160872488665088
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	bq = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bq
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 0
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695160666330234880
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bm == 0 {
		goto p
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
	di = Fn10003(m, b+1008)
	a = m.M
	if di == 0 {
		goto p
	}
	goto o
a1:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gW
	Fn9072(m, b+5616, b+976)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a2
a3:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g3
	Fn9072(m, b+5616, b+960)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a4
a5:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = he
	Fn9072(m, b+5616, b+912)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a6
a7:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hn
	Fn9072(m, b+5616, b+880)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a8
T:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hA
	Fn9072(m, b+5616, b+848)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto U
V:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hH
	Fn9072(m, b+5616, b+832)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto W
X:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hS
	Fn9072(m, b+5616, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto Y
i:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h3
	Fn10157(m, b+5616, b+656, 747848, 5726616)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h4
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(804816)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h6
bb:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ib&4294967167 != 67 {
		goto bc
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = id
bd:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ik
	Fn10157(m, b+3472, b+608, 724936, 5726688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = im
	Fn9896(m, b+3456, b+592)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if in&4294967167 != 67 {
		goto be
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ip
bf:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iv
	Fn10157(m, b+3424, b+560, 760424, 5726760)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4695154344138375168
bh:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ix
bi:
	by = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bz
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695160254013374464
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	bA = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bA
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695160666330234880
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bx == 0 {
		goto j
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h1
	dz = Fn10003(m, b+672)
	a = m.M
	if dz == 0 {
		goto j
	}
	goto i
ba:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h8
	Fn9072(m, b+5616, b+640)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bb
bc:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ig
	Fn9072(m, b+5616, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bd
be:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ir
	Fn9072(m, b+5616, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bf
bj:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iz
	Fn9072(m, b+2912, b+544)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iM
	Fn9072(m, b+5616, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto O
P:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iT
	Fn9072(m, b+5616, b+496)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto Q
R:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i4
	Fn9072(m, b+5616, b+448)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bS, b, bT, bU, bV, f, e, d, bW, bX, bY, A, bZ, b0, b1, b2 int32
	var B, b3, b4, b5, b6, C, b7, b8, b9, ca, D, cb, cc, cd, ce, E int32
	var cf, cg, ch, ci, cj, ck, F, G, cl, cm, cn, co, H, cp, cq, cr int32
	var cs, ct, I, cu, cv, cw, J, K, cx, cy, cz, cA, cB, cC, cD, L int32
	var N, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, O, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, P, Q, c9, da, db, R, S, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var c, dN, dO, T, dP, dQ, U, dR, dS, dT, dU, dV, V, dW, dX, W int64
	var X, dY, dZ, Y, Z, d0, d1, aa, d2, d3, ab, ac, d4, d5, ad, d6 int64
	var d7, u, d8, ae, d9, ea, af, eb, ec, ag, ah, ed, ee, ef, eg, eh int64
	var ai, ei, ej, aj, ek, el, ak, em, en, eo, al, ep, eq, am, er, es int64
	var an, et, ao, eu, ev, ap, ew, ex, aq, ey, ez, eA, eB, eC, eD, eE int64
	var eF, eG, eH, k, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ar, as, at int64
	var eR, eS, eT, eU, eV, eW, au, eX, eY, eZ, av, aw, e0, e1, l, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, ax int64
	var ay, fi, fj, az, aA, fk, fl, fm, fn, fo, fp, fq, aB, aC, aD, fr int64
	var fs, aE, aF, ft, fu, fv, fw, fx, fy, fz, aG, aH, aI, fA, fB, aJ int64
	var aK, fC, fD, fE, fF, fG, fH, fI, aL, aM, fJ, fK, fL, fM, fN, fO int64
	var fP, v, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aN, aO, aP, fZ, f0 int64
	var aQ, aR, f1, f2, aS, f3, f4, f5, f6, f7, f8, f9, aT, aU, aV, aW int64
	var ga, gb, aX, gc, gd, aY, ge, gf, gg, gh, gi, aZ, a0, a1, gj, a2 int64
	var gk, gl, gm, n, a3, a4, gn, gp, gq, gr, a5, gs, gt, gu, gv, a6 int64
	var a7, gw, gx, a8, a9, gy, gz, gA, o, ba, bb, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, bc, bd, be, gK, gL, gM, bf, bg, bh, gN, gO, gP int64
	var gQ, bi, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, bj, bk, g, hn, ho, bl, hp, hq, bm, hr, hs, ht, hu, bn int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, bo, bp, p, hS, hT, hU, hV, bq, br int64
	var hW, hX, hY, bs, bt, bu, hZ, h0, h1, h2, h, h3, q, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, it, iu, r, iv, iw, ix, iy, bv, bw, i, iz int64
	var iA, bx, iB, iC, by, iD, iE, iF, iG, j, iH, s, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, bz, bA, t, i4, i5, i6, i7, bB int64
	var i8, bC, bD, bE, bF, i9, ja, jb, bG, bH, bI, jc, jd, je, bJ, jf float64
	var bK, jg, jh, ji, bL, bM, bN, bO, bP, bQ, w, x, bR, y, z float64
	bS = m.G0
	b = bS - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bT-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	c = 0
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
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn10157(m, b+3552, b+1872, 125304, 5757072)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(i8)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bW + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695330265998819328
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bO
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = br
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn10157(m, b+5616, b+704, 747848, 5757576)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	Fn4395(m, b+3392, l1, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bu+-1) {
		goto L
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto i
	}
j:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iG
	Fn10157(m, b+5616, b+528, 747848, 5757864)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iH
	if j == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		s = j
		z = y
		goto k
	}
M:
	s = 67
	z = float64(824208)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iJ
O:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iO&4294967167 != 67 {
		goto P
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iQ
Q:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	Fn10157(m, b+3472, b+480, 724936, 5757936)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iY
	Fn9896(m, b+3456, b+464)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if iZ&4294967167 != 67 {
		goto R
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i1
l:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bA
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695326898744459264
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4676634170280116224
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bB
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bO = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = be
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gM
	Fn10157(m, b+5616, b+1040, 747848, 5758080)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bf
	Fn4395(m, b+3344, l1, b+1024)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bh+-1) {
		goto S
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto o
	}
p:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hu
	Fn10157(m, b+5616, b+864, 747848, 5758368)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bn
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hv
	if bn&4294967167 != 67 {
		goto T
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hx
U:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hC&4294967167 != 67 {
		goto V
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hE
W:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	Fn10157(m, b+3488, b+816, 725136, 5758440)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hM
	Fn9896(m, b+3472, b+800)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hN&4294967167 != 67 {
		goto X
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hP
Y:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bp
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695327242341842944
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4676634170280116224
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bq
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bL = float64(127448)
	goto n
d:
	a9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(R)
	S = e + R
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
	ji = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gA
	Fn10157(m, b+3488, b+368, 473728, 5757432)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	ba = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gE
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gF&4294967167 != 67 {
		goto Z
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gH
aa:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695326005391261696
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bK
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a1
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gj
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(P)
	Q = e + P
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gk
	jg = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jg
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn10157(m, b+3424, b+1696, 212688, 5759376)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a3 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gr
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jh
	if a5&4294967167 != 67 {
		goto ab
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gt
ac:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695329647523528704
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gx
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bK = float64(763976)
	goto r
ad:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gd
	Fn10157(m, b+5616, b+1568, 747848, 5759520)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aY
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ge
	if aY&4294967167 != 67 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gg
af:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695330540876726272
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aW
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	aX = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aW
	c6 = Fn10130(m, b+1600, b+1584)
	a = m.M
	if c6 != 0 {
		goto ad
	}
	goto b
t:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695329991120912384
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4607182418800017408
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aS
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f3 != aS {
		goto ai
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jf, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f2
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695329029048238080
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695329372645621760
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f0
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto w
al:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fj
	Fn10157(m, b+5616, b+1376, 444352, 5758656)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	cM = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cM == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	Fn10157(m, b+3520, b+1344, 722640, 5758728)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fm&4294967167 != 67 {
		goto an
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fo
ao:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695327448500273152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695327998256087040
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695327448500273152
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695327654658703360
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
e:
	bL = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ff
	cJ = Fn10003(m, b+1056)
	a = m.M
	if cJ != 0 {
		goto q
	}
	goto e
f:
	bO = float64(127440)
	goto h
ar:
	if ab == 0 {
		goto f
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	cI = Fn10003(m, b+720)
	a = m.M
	if cI != 0 {
		goto m
	}
	goto f
as:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eU
	Fn10157(m, b+3536, b+400, 473728, 5757288)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cB != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jb))))
	bG = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bG
	bI = bG
au:
	if base.F64_eq(bI, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(J)
	K = e + J
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[31]))))
	ja = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	Fn10157(m, b+3456, b+64, 45304, 5757216)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	Fn9870(m, b+3440, b+48, b+32, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if eM&4294967167 != 67 {
		goto av
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eO
aw:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = as
	at = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695325524354924544
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695181694490116096
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eC
	Fn9072(m, b+5616, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cs
az:
	if I != 105 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ao
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ev
	ap = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ao
	cu = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cu == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ex
	Fn10157(m, b+5616, b+1824, 747848, 5759448)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ey
	if aq&4294967167 != 67 {
		goto ah
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eA
	goto t
K:
	if f != 195 {
		goto aA
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cn
aB:
	if H != 117 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = al
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eq
	am = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = al
	cp = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cp == 0 {
		goto b
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = es
	Fn10157(m, b+5616, b+1760, 212688, 5759304)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = an
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = et
	if base.I32_wrap_i64(an) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cr = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(i9))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cr)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = cj
aD:
	G = F & 65535
	if G == 105 {
		goto ag
	}
	if G != 110 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ai
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ej
	aj = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	cl = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cl == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = el
	Fn10157(m, b+5616, b+1504, 748272, 5759232)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ak
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = em
	if ak&4294967167 != 67 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eo
	goto w
I:
	if f != 195 {
		goto aE
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = cd
aF:
	if E != 105 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ae
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ea
	af = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	cf = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cf == 0 {
		goto b
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ec
	Fn10157(m, b+5616, b+1440, 444352, 5758512)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ag
	ch = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if ch == 0 {
		goto al
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ee
	Fn10157(m, b+3520, b+1408, 142880, 5758584)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ef&4294967167 != 67 {
		goto ap
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eh
	goto x
E:
	if f != 195 {
		goto aG
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b9
aH:
	if D != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d5
	ad = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	cb = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	Fn10157(m, b+5616, b+1072, 723208, 5758008)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d8
	if 1 < uint64(u+-1) {
		goto aq
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b5
aJ:
	if C != 116 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Z
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	aa = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	b7 = Fn10130(m, b+768, b+752)
	a = m.M
	if b7 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	Fn10157(m, b+3536, b+736, 723208, 5757504)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ab+-1) {
		goto ar
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = b1
aL:
	if B != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = V
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	W = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	b3 = Fn10130(m, b+432, b+416)
	a = m.M
	if b3 != 0 {
		goto as
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = X
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	Y = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	b4 = Fn10130(m, b+160, b+144)
	a = m.M
	if b4 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695330265998819328
	goto c
G:
	if f != 195 {
		goto aM
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bX
aN:
	if A != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = T
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	U = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	bZ = Fn10130(m, b+128, b+112)
	a = m.M
	if bZ == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	Fn10157(m, b+3536, b+96, 232304, 5757144)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dT&4294967167 != 67 {
		goto ax
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dV
	goto z
aM:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bY
	goto aN
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = b2
	goto aL
aI:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b6
	goto aJ
aG:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = ca
	goto aH
aE:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = ce
	goto aF
aC:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = ck
	goto aD
aA:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = co
	goto aB
ay:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = ct
	goto az
av:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	Fn9072(m, b+5616, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(L)
	N = e + L
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[29]))))
	jc = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3456, b+272, 473728, 5757360)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e5
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if e6&4294967167 != 67 {
		goto aO
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e8
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fb
	jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695325524354924544
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(au) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bH) != 1 {
		goto d
	}
	goto y
at:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn9872(m, b+3520, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if au != 1 {
		goto aQ
	}
	bI = bH
	goto au
aO:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn9072(m, b+5616, b+176)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aP
am:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fs
	Fn10157(m, b+5616, b+1312, 444352, 5758800)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	cQ = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cQ == 0 {
		goto aR
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fu
	Fn10157(m, b+3520, b+1280, 206696, 5758872)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fv&4294967167 != 67 {
		goto aS
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fx
aT:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695327448500273152
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695328204414517248
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fq
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ao
aR:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fB
	Fn10157(m, b+5616, b+1248, 444352, 5758944)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	cU = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cU == 0 {
		goto aU
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	Fn10157(m, b+3520, b+1216, 137896, 5759016)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fE&4294967167 != 67 {
		goto aV
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fG
aW:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695328341853470720
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695328548011900928
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fz
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	O = e + l1
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fJ
	je = *(*float64)(unsafe.Add(a, uint32(O)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = je
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fL
	Fn10157(m, b+3504, b+1184, 444352, 5759088)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if v == 0 {
		goto A
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if v != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bJ
aY:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fU&4294967167 != 67 {
		goto aZ
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fW
a0:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695328891609284608
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9072(m, b+5616, b+1200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aW
A:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fR
	Fn10157(m, b+3472, b+1136, 444352, 5759160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fT
	goto aY
aZ:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fY
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto a0
v:
	bK = float64(0)
	goto r
ai:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	c3 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 1 {
		goto s
	}
	goto v
ae:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gi
	Fn9072(m, b+5616, b+1552)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
ab:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	Fn9072(m, b+2912, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ac
Z:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gJ
	Fn9072(m, b+5616, b+288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aa
o:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	Fn10157(m, b+5616, b+992, 747848, 5758152)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bi
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gR
	if bi&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gT
a2:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if gY&4294967167 != 67 {
		goto a3
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g0
a4:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g6
	Fn10157(m, b+3488, b+944, 725136, 5758224)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g8
	Fn9896(m, b+3472, b+928)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if g9&4294967167 != 67 {
		goto a5
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hb
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	Fn10157(m, b+3440, b+896, 760424, 5758296)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hi&4294967167 != 67 {
		goto a7
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hk
a8:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bk
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695327242341842944
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	bl = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bl
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bm
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bm
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bh == 0 {
		goto p
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gO
	dh = Fn10003(m, b+1008)
	a = m.M
	if dh == 0 {
		goto p
	}
	goto o
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gV
	Fn9072(m, b+5616, b+976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto a2
a3:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	Fn9072(m, b+5616, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a4
a5:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn9072(m, b+5616, b+912)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a6
a7:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9072(m, b+5616, b+880)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a8
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	Fn9072(m, b+5616, b+848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto U
V:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	Fn9072(m, b+5616, b+832)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto W
X:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hR
	Fn9072(m, b+5616, b+784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto Y
i:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	Fn10157(m, b+5616, b+656, 747848, 5757648)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	if h == 0 {
		goto a9
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		x = w
		goto B
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		q = h
		x = w
		goto B
	}
a9:
	q = 67
	x = float64(824208)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h5
bb:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ia&4294967167 != 67 {
		goto bc
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ic
bd:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ij
	Fn10157(m, b+3472, b+608, 724936, 5757720)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = il
	Fn9896(m, b+3456, b+592)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if im&4294967167 != 67 {
		goto be
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = io
bf:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	Fn10157(m, b+3424, b+560, 760424, 5757792)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4695318996004634624
bh:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iw
bi:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695326898744459264
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	bx = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bx
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = by
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = by
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bu == 0 {
		goto j
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	dy = Fn10003(m, b+672)
	a = m.M
	if dy == 0 {
		goto j
	}
	goto i
ba:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h7
	Fn9072(m, b+5616, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	Fn9072(m, b+5616, b+624)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bd
be:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	Fn9072(m, b+5616, b+576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bf
bj:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	Fn9072(m, b+2912, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iL
	Fn9072(m, b+5616, b+512)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto O
P:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	Fn9072(m, b+5616, b+496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto Q
R:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i3
	Fn9072(m, b+5616, b+448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, b, bY, bZ, b0, f, e, d, b1, b2, b3, C, b4, D, E, b5 int32
	var b6, b7, b8, F, b9, ca, cb, cc, G, cd, ce, cf, cg, H, ch, ci int32
	var cj, ck, I, cl, cm, cn, co, cp, cq, J, K, cr, cs, ct, cu, L int32
	var cv, cw, cx, cy, cz, N, cA, cB, cC, cD, cE, cF, cG, cH, cI, O int32
	var P, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, Q, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, R, S, de, df, dg, T, U, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var c, dS, dT, V, dU, dV, W, X, dW, dX, dY, k, dZ, d0, d1, d2 int64
	var d3, d4, d5, Y, d6, d7, Z, aa, d8, d9, ab, ac, ea, eb, ad, ec int64
	var ed, ae, af, ee, ef, ag, eg, eh, u, ei, ah, ej, ek, ai, el, em int64
	var aj, ak, en, eo, ep, eq, er, al, es, et, am, eu, ev, an, ew, ex int64
	var ey, ao, ez, eA, ap, eB, eC, aq, eD, ar, eE, eF, as, eG, eH, at int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, au, av int64
	var v, eW, eX, eY, eZ, e0, e1, aw, e2, e3, e4, ax, ay, e5, e6, l int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, az, fg, fh, fi, fj, fk, fl int64
	var fm, aA, aB, aC, fn, fo, aD, aE, fp, fq, fr, fs, ft, fu, fv, aF int64
	var aG, aH, fw, fx, aI, aJ, fy, fz, fA, fB, fC, fD, fE, aK, aL, aM int64
	var fF, fG, aN, aO, fH, fI, fJ, fK, fL, fM, fN, aP, aQ, aR, fO, fP int64
	var fQ, fR, fS, fT, fU, w, fV, fW, fX, fY, fZ, f0, f1, f2, f3, aS int64
	var aT, aU, f4, f5, aV, aW, aX, f6, f7, aY, f8, f9, ga, gb, gc, gd int64
	var ge, aZ, a0, a1, a2, gf, gg, a3, gh, gi, a4, gj, gk, gl, gm, gn int64
	var a5, a6, a7, a8, gp, a9, gq, gr, gs, n, ba, bb, gt, gu, gv, gw int64
	var bc, gx, gy, gz, gA, bd, be, x, gB, gC, bf, gD, gE, gF, o, bg int64
	var bh, gG, gH, gI, gJ, gK, gL, gM, gN, gO, bi, bj, bk, bl, gP, gQ int64
	var gR, bm, bn, bo, gS, gT, gU, gV, bp, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, bq, br, g, hs, ht, hu, hv int64
	var bs, hw, hx, hy, hz, bt, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, bu, bv, p int64
	var hX, hY, hZ, h0, bw, bx, h1, h2, h3, by, bz, bA, h4, h5, h6, h7 int64
	var h, h8, q, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, r, iA, iB int64
	var iC, iD, bB, bC, i, iE, iF, iG, iH, bD, iI, iJ, iK, iL, j, iM int64
	var s, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, bE, bF, t, i9, ja, jb, jc, bG int64
	var jd, je, bH, bI, bJ, bK, jf, jg, bL, bM, bN, jh, ji, jj, bO, jk float64
	var bP, jl, jm, jn, bQ, bR, bS, bT, bU, bV, y, z, bW, A, B float64
	bX = m.G0
	b = bX - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bY-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
g:
	c = 0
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
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dT
	Fn10157(m, b+3552, b+1872, 125304, 5700192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jd)
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch b1 + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695022127865135104
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bT
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bx
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h3
	Fn10157(m, b+5616, b+704, 747848, 5700696)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	Fn4492(m, b+3392, l1, b+688)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bA+-1) {
		goto L
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto i
	}
j:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iL
	Fn10157(m, b+5616, b+528, 747848, 5700984)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iM
	if j == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		s = j
		B = A
		goto k
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		s = j
		B = A
		goto k
	}
M:
	s = 195
	B = float64(787648)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto N
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iO
O:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iT&4294967167 != 67 {
		goto P
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iV
Q:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i1
	Fn10157(m, b+3472, b+480, 724936, 5701056)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i3
	Fn9896(m, b+3456, b+464)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i4&4294967167 != 67 {
		goto R
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i6
l:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bF
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695018485732868096
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695018966769205248
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = t
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bG
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bT = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bQ
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bl
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gR
	Fn10157(m, b+5616, b+1040, 747848, 5701200)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	Fn4492(m, b+3344, l1, b+1024)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bo+-1) {
		goto S
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto o
	}
p:
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hz
	Fn10157(m, b+5616, b+864, 747848, 5701488)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bt
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hA
	if bt&4294967167 != 67 {
		goto T
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hC
U:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hH&4294967167 != 67 {
		goto V
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hJ
W:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hP
	Fn10157(m, b+3488, b+816, 725136, 5701560)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hR
	Fn9896(m, b+3472, b+800)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if hS&4294967167 != 67 {
		goto X
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hU
Y:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bv
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695019035488681984
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695018966769205248
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = p
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bw
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bQ = float64(127448)
	goto n
d:
	bf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(T)
	U = e + T
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))))
	jn = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gF
	Fn10157(m, b+3488, b+368, 473728, 5700552)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bg = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gJ
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gK&4294967167 != 67 {
		goto Z
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gM
aa:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695018073416007680
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bP
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a8
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gp
	a9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(R)
	S = e + R
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gq
	jl = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jl
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gs
	Fn10157(m, b+3424, b+1696, 212688, 5702496)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	ba = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ba
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gw
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jm
	if bc&4294967167 != 67 {
		goto ab
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gy
ac:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = be
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695021509389844480
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	bP = float64(788648)
	goto r
ad:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gi
	Fn10157(m, b+5616, b+1568, 747848, 5702640)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a4
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gj
	if a4&4294967167 != 67 {
		goto ae
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gl
af:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695022265304088576
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a2
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gg
	a3 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	db = Fn10130(m, b+1600, b+1584)
	a = m.M
	if db != 0 {
		goto ad
	}
	goto b
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695021921706704896
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ge
	Fn9072(m, b+5616, b+1808)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4607182418800017408
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f8 != aY {
		goto ai
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jk, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f7
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto u
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695021097072984064
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f5
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto w
al:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fo
	Fn10157(m, b+5616, b+1376, 444352, 5701776)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aD
	cR = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cR == 0 {
		goto am
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	Fn10157(m, b+3520, b+1344, 722640, 5701848)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fr&4294967167 != 67 {
		goto an
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ft
ao:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695019791402926080
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695019379086065664
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fm
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto x
e:
	bQ = float64(127432)
	goto n
aq:
	if u == 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fk
	cO = Fn10003(m, b+1056)
	a = m.M
	if cO != 0 {
		goto q
	}
	goto e
f:
	bT = float64(127440)
	goto h
ar:
	if ae == 0 {
		goto f
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fi
	cN = Fn10003(m, b+720)
	a = m.M
	if cN != 0 {
		goto m
	}
	goto f
as:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eZ
	Fn10157(m, b+3536, b+400, 473728, 5700408)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cG != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jg))))
	bL = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	bN = bL
au:
	if base.F64_eq(bN, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	Fn10157(m, b+3440, b+16, 232304, 5700336)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if eR&4294967167 != 67 {
		goto av
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eT
aw:
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = av
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695017317501763584
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695017592379670528
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
ax:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eM
	Fn9072(m, b+5616, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = cy
az:
	if N != 105 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ar
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eF
	as = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ar
	cA = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cA == 0 {
		goto b
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eH
	Fn10157(m, b+5616, b+1824, 747848, 5702568)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = at
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eI
	if at&4294967167 != 67 {
		goto ah
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eK
	goto t
K:
	if f != 195 {
		goto aA
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = ct
aB:
	if L != 117 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ao
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eA
	ap = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ao
	cv = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cv == 0 {
		goto b
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eC
	Fn10157(m, b+5616, b+1760, 212688, 5702424)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aq
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eD
	if base.I32_wrap_i64(aq) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cx = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jf))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cx)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cp
aD:
	K = J & 65535
	if K == 105 {
		goto ag
	}
	if K != 110 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = al
	es = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = et
	am = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = al
	cr = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cr == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ev
	Fn10157(m, b+5616, b+1504, 748272, 5702352)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = an
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ew
	if an&4294967167 != 67 {
		goto ak
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ey
	goto w
I:
	if f != 195 {
		goto aE
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cj
aF:
	if I != 105 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ah
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ek
	ai = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	cl = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cl == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = em
	Fn10157(m, b+5616, b+1440, 444352, 5701632)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aj
	cn = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cn == 0 {
		goto al
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eo
	Fn10157(m, b+3520, b+1408, 142880, 5701704)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ep&4294967167 != 67 {
		goto ap
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = er
	goto x
E:
	if f != 195 {
		goto aG
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cf
aH:
	if H != 116 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = af
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ef
	ag = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	ch = Fn10130(m, b+1104, b+1088)
	a = m.M
	if ch == 0 {
		goto b
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eh
	Fn10157(m, b+5616, b+1072, 723208, 5701128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = u
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ei
	if 1 < uint64(u+-1) {
		goto aq
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aI
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = cb
aJ:
	if G != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ac
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eb
	ad = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	cd = Fn10130(m, b+768, b+752)
	a = m.M
	if cd == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ed
	Fn10157(m, b+3536, b+736, 723208, 5700624)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ae+-1) {
		goto ar
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aK
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b7
aL:
	if F != 105 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Y
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d7
	Z = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	b9 = Fn10130(m, b+432, b+416)
	a = m.M
	if b9 != 0 {
		goto as
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aa
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d9
	ab = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ca = Fn10130(m, b+160, b+144)
	a = m.M
	if ca == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695022127865135104
	goto c
G:
	if f != 195 {
		goto aM
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = b2
aN:
	if C != 105 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = V
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dV
	W = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	b4 = Fn10130(m, b+128, b+112)
	a = m.M
	if b4 == 0 {
		goto b
	}
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	D = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(D)
	E = e + D
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))))
	je = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	Fn10157(m, b+3488, b+96, 45304, 5700264)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	Fn9870(m, b+3472, b+80, b+64, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if d3&4294967167 != 67 {
		goto ax
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d5
	goto z
aM:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = b3
	goto aN
aK:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b8
	goto aL
aI:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = cc
	goto aJ
aG:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cg
	goto aH
aE:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = ck
	goto aF
aC:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cq
	goto aD
aA:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = cu
	goto aB
ay:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = cz
	goto az
av:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b))) = eV
	Fn9072(m, b+5616, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aw
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(O)
	P = e + O
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[29]))))
	jh = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e4
	Fn10157(m, b+3456, b+272, 473728, 5700480)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e6
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fa
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fb&4294967167 != 67 {
		goto aO
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fd
aP:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fg
	ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695017798538100736
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(aw) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bM) != 1 {
		goto d
	}
	goto y
at:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e1
	Fn9872(m, b+3520, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if aw != 1 {
		goto aQ
	}
	bN = bM
	goto au
aO:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	Fn9072(m, b+5616, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aP
am:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fx
	Fn10157(m, b+5616, b+1312, 444352, 5701920)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aI
	cV = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cV == 0 {
		goto aR
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fz
	Fn10157(m, b+3520, b+1280, 206696, 5701992)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fA&4294967167 != 67 {
		goto aS
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fC
aT:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695020135000309760
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fv
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ao
aR:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fG
	Fn10157(m, b+5616, b+1248, 444352, 5702064)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	cZ = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cZ == 0 {
		goto aU
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fI
	Fn10157(m, b+3520, b+1216, 137896, 5702136)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fJ&4294967167 != 67 {
		goto aV
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fL
aW:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695020547317170176
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fE
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	Q = e + l1
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fO
	jj = *(*float64)(unsafe.Add(a, uint32(Q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jj
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fQ
	Fn10157(m, b+3504, b+1184, 444352, 5702208)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fU
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if w == 0 {
		goto A
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if w != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bO
aY:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fZ&4294967167 != 67 {
		goto aZ
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f1
a0:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695020959634030592
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fN
	Fn9072(m, b+5616, b+1200)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aW
A:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fW
	Fn10157(m, b+3472, b+1136, 444352, 5702280)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fY
	goto aY
aZ:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f3
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a0
v:
	bP = float64(788664)
	goto r
ai:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gc
	c8 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 1 {
		goto s
	}
	goto v
ae:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gn
	Fn9072(m, b+5616, b+1552)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto af
ab:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gA
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto ac
Z:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gO
	Fn9072(m, b+5616, b+288)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aa
o:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gV
	Fn10157(m, b+5616, b+992, 747848, 5701272)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bp
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gW
	if bp&4294967167 != 67 {
		goto a1
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gY
a2:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g3&4294967167 != 67 {
		goto a3
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g5
a4:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hb
	Fn10157(m, b+3488, b+944, 725136, 5701344)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hd
	Fn9896(m, b+3472, b+928)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if he&4294967167 != 67 {
		goto a5
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hg
a6:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hm
	Fn10157(m, b+3440, b+896, 760424, 5701416)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if hn&4294967167 != 67 {
		goto a7
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hp
a8:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = br
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695019035488681984
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695018829330251776
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bs
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bs
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bo == 0 {
		goto p
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gT
	dm = Fn10003(m, b+1008)
	a = m.M
	if dm == 0 {
		goto p
	}
	goto o
a1:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g0
	Fn9072(m, b+5616, b+976)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a2
a3:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g7
	Fn9072(m, b+5616, b+960)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a4
a5:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hi
	Fn9072(m, b+5616, b+912)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto a6
a7:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hr
	Fn9072(m, b+5616, b+880)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto a8
T:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hE
	Fn9072(m, b+5616, b+848)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto U
V:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hL
	Fn9072(m, b+5616, b+832)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto W
X:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hW
	Fn9072(m, b+5616, b+784)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto Y
i:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h7
	Fn10157(m, b+5616, b+656, 747848, 5700768)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h8
	if h == 0 {
		goto a9
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		z = y
		goto B
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = h
		z = y
		goto B
	}
a9:
	q = 195
	z = float64(787648)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto ba
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ia
bb:
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ig&4294967167 != 67 {
		goto bc
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ii
bd:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = io
	Fn10157(m, b+3472, b+608, 724936, 5700840)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iq
	Fn9896(m, b+3456, b+592)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if ir&4294967167 != 67 {
		goto be
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = it
bf:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iz
	Fn10157(m, b+3424, b+560, 760424, 5700912)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if r == 0 {
		goto bg
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if r != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(bW) != 0 {
		goto C
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4695011957382578176
bh:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iB
bi:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bC
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695018485732868096
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695018829330251776
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = i
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bD
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bD
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bA == 0 {
		goto j
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h5
	dD = Fn10003(m, b+672)
	a = m.M
	if dD == 0 {
		goto j
	}
	goto i
ba:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ic
	Fn9072(m, b+5616, b+640)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bb
bc:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ik
	Fn9072(m, b+5616, b+624)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bd
be:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iv
	Fn9072(m, b+5616, b+576)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto bf
bj:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iD
	Fn9072(m, b+2912, b+544)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto bi
C:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = r
	if r&4294967167 != 67 {
		goto bj
	}
	goto bh
N:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iQ
	Fn9072(m, b+5616, b+512)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto O
P:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iX
	Fn9072(m, b+5616, b+496)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto Q
R:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i8
	Fn9072(m, b+5616, b+448)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, bm, cZ, c0, hM, hN, hO, O, hP, hQ, hR, hS, hT, hU, ar, hV int64
	var hW, hX, hY, c1, c2, hZ, h0, h1, c3, h2, c4, h3, h4, c5, h5, h6 int64
	var h7, h8, h9, r, ia, ib, ic, id, c6, s, c7, ie, ig, ih, ii, c8 int64
	var c9, ij, ik, da, il, im, in, db, io, ip, iq, ir, dc, dd, is, it int64
	var de, iu, iv, bn, iw, df, dg, dh, ix, iy, di, dj, iz, iA, dk, iB int64
	var iC, dl, dm, dn, iD, iE, do, bo, iF, iG, dp, t, dq, iH, iI, iJ int64
	var iK, dr, ds, iL, iM, dt, iN, iO int64
	var iP, b, iQ, du, iR, u, g, iS, iT, dv, iU, iV, iW, as, bp, dw int32
	var v, at, bq, dx, dy, dz, dA, br, dB, P, bs, dC, dD, dE, dF, au int32
	var bt, Q, dG, dH, dI, bu, bv, dJ, dK, dL, dM, dN, iX, av, iY, iZ int32
	var i0, i1, c, aw, bw, dO, w, bx, dP, dQ, dR, dS, by, dT, R, bz int32
	var dU, dV, dW, dX, ax, bA, S, dY, dZ, d0, bB, bC, d1, d2, d3, d4 int32
	var d5, bD, ay, d6, d7, i2, d8, az, bE, i3, d9, bF, ea, eb, T, ec int32
	var ed, k, ee, l, aA, i4, bG, U, ef, eg, eh, ei, aB, ej, i5, i6 int32
	var ek, el, V, bH, i7, em, i8, en, eo, i9, ep, aC, ja, bI, bJ, aD int32
	var eq, er, jb, aE, bK, aF, jc, es, W, et, eu, jd, ev, ew, je, ex int32
	var bL, jf, jg, ey, bM, ez, eA, X, eB, jh, ji, bN, bO, bP, jj, eC int32
	var jk, x, jl, eD, jm, jn, jo, aG, bQ, jp, jq, eE, eF, eG, eH, eI int32
	var y, jr, bR, bS, js, eJ, z, bT, eK, eL, aH, aI, bU, jt, eM, aJ int32
	var bV, A, ju, jv, jw, jx, jy, Y, eN, aK, bW, jz, eO, eP, eQ, eR int32
	var jA, bX, eS, eT, eU, eV, eW, eX, eY, jB, eZ, e0, e1, bY, jC, aL int32
	var e2, jD, e3, e4, jE, e5, e6, bZ, aM, jF, b0, e7, jG, e8, jH, d int32
	var b1, jI, jJ, jK, b2, aN, e9, fa, jL, fb, aO, b3, jM, fc, b4, fd int32
	var fe, Z, ff, fg, n, e, o, aP, jN, b5, aa, fh, fi, fj, fk, aQ int32
	var fl, jO, jP, fm, fn, ab, b6, jQ, fo, jR, fp, fq, jS, fr, aR, jT int32
	var b7, b8, aS, fs, ft, jU, aT, b9, aU, jV, fu, ac, fv, fw, jW, fx int32
	var fy, jX, fz, ca, jY, jZ, fA, cb, fB, fC, ad, fD, j0, j1, cc, cd int32
	var ce, j2, fE, j3, B, j4, fF, j5, j6, j7, aV, cf, j8, j9, fG, fH int32
	var fI, fJ, fK, C, ka, cg, ch, kb, fL, D, ci, fM, fN, aW, aX, cj int32
	var kc, fO, aY, ck, E, kd, ke, kf, kg, kh, ae, fP, aZ, cl, ki, fQ int32
	var fR, fS, fT, kj, cm, fU, fV, fW, fX, fY, fZ, f0, kk, f1, f2, f3 int32
	var cn, kl, a0, f4, km, f5, f6, kn, f7, f8, co, a1, ko, cp, f9, kp int32
	var ga, kq, cq, gb, cr, kr, ks, kt, ku, kv, kw, gc, gd, kx, a2, ky int32
	var a3, cs, ge, F, a4, ct, gf, gg, gh, gi, cu, gj, af, cv, gk, gl int32
	var gm, gn, a5, cw, ag, gp, gq, gr, cx, cy, gs, gt, gu, gv, gw, cz int32
	var a6, gx, gy, kz, gz, a7, cA, kA, gA, cB, gB, gC, ah, gD, gE, p int32
	var gF, f, q, a8, kB, cC, ai, gG, gH, gI, gJ, a9, gK, kC, kD, gL int32
	var gM, aj, cD, kE, gN, kF, gO, gP, kG, gQ, ba, kH, cE, cF, bb, gR int32
	var gS, kI, bc, cG, bd, kJ, gT, ak, gU, gV, kK, gW, gX, kL, gY, cH int32
	var kM, kN, gZ, cI, g0, g1, al, g2, kO, kP, cJ, cK, cL, kQ, g3, kR int32
	var G, kS, g4, kT, kU, kV, be, cM, kW, kX, g5, g6, g7, g8, g9, H int32
	var kY, cN, cO, kZ, ha, I, cP, hb, hc, bf, bg, cQ, k0, hd, bh, cR int32
	var J, k1, k2, k3, k4, k5, am, he, bi, cS, k6, hf, hg, hh, hi, k7 int32
	var cT, hj, hk, hl, hm, hn, ho, hp, k8, hq, hr, hs, cU, k9, bj, ht int32
	var la, hu, hv, lb, hw, hx, cV, bk, lc, cW, hy, ld, hz, le int32
	var cX, lf, bl, hA, lg, hB, lh, hC, h, hD, i, li, an, K, hE, hF float64
	var cY, lj, ao, L, hG, hH, lk, hI, hJ, hK, hL, j, ll, ap, N float64
	aq = 0
	iP = m.G0
	b = iP - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bm) != 7 {
		bl = cX
		O = bm
		goto x
	}
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		bl = cX
		O = bm
		goto x
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	c0 = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c0
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cZ
	Fn9293(m, b+784, b+672, b+656)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto d
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+784))
	hO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	bl = lf
	O = hO
x:
	du = base.I32_wrap_i64(O)
	if du != 5 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bl
y:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hU
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 0 {
		goto z
	}
	hA = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(hA)
	if ar != 7 {
		goto ad
	}
	if u == 0 {
		goto z
	}
ad:
	g = base.I32_wrap_i64(ar)
	if g != 33 {
		goto ae
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hY
	Fn8789(m, b+736, b+48, b+32)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto d
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if iT != 0 {
		goto A
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+736))
	dv = base.I32_trunc_sat_f64_u(lg)
	if dv != 0 {
		goto A
	}
	if dv != 0 {
		goto af
	}
	hB = float64(0)
ag:
	hC = hB
	c3 = 2
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*float64)(unsafe.Add(a, uint32(l0))) = hC
e:
	m.G0 = b + 816
	return
d:
	return
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bl
	if du&-129 == 67 {
		hP = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = hQ
		goto y
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hS
	Fn9072(m, b+784, b+640)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto d
	}
	goto y
f:
	iF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iG
	Fn9295(m, b+800, b+208)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto d
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(dp) != 7 {
		goto a
	}
	hL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	j = *(*float64)(unsafe.Add(a, uint32(b)+752))
	t = *(*int64)(unsafe.Add(a, uint32(b)+760))
	a3 = base.I32_wrap_i64(t)
	if a3 == 5 {
		p = 0
		goto B
	}
	cs = base.I32_trunc_sat_f64_u(j)
	ge = 2147483647
	if uint32(cs) < uint32(ge) {
		goto ai
	}
	F = ge
aj:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = *(*int32)(unsafe.Add(a, uint32(a4+cs)))
	if a3 != 67 {
		goto ak
	}
	gf = 1
	gg = ct << (uint(gf) % 32)
	if gf <= gg {
		goto al
	}
	ah = 374761393
o:
	gD = (int32(uint32(ah)>>15) ^ ah) * -2048144777
	gE = (int32(uint32(gD)>>13) ^ gD) * -1028477379
	p = int32(uint32(gE)>>16) ^ gE
B:
	gF = base.I32_trunc_sat_f64_u(hL)
	if gF == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = f + gF
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if a8 != 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = hL
	kB = *(*int32)(unsafe.Add(a, uint32(q)))
	cC = kB * 20
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gG = cC + ai
	if a3 != 5 {
		goto an
	}
	if cC < 1 {
		goto a
	}
	gH = base.I32_trunc_sat_f64_u(j)
	gI = 2147483647
	if uint32(gH) < uint32(gI) {
		goto ao
	}
	gJ = gI
ap:
	a9 = ai
aq:
	gK = f + a9
	kC = *(*int32)(unsafe.Add(a, uint32(gK+4)))
	if kC != gJ {
		goto ar
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(gK+18))))
	if kD&255 == 5 {
		G = a9
		goto g
	}
ar:
	gL = a9 + 20
	if gL < gG {
		a9 = gL
		goto aq
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	hG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = *(*int32)(unsafe.Add(a, uint32(cq+u)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bn
	iw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iw
	cr = Fn9209(m, b+624)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto d
	}
	if cr == -1 {
		goto as
	}
	if cr < gb {
		goto at
	}
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = df
j:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if kw != 0 {
		goto au
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(lk) == 0 {
		goto f
	}
au:
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dn
	iD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iE
	do = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dn
	hI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	gc = Fn10151(m, b+512, b+496)
	a = m.M
	if gc != 2 {
		a2 = gc
		goto q
	}
	gd = 0
	if base.B2i32(bo != 2)&base.B2i32(bo != 1) != 0 {
		a2 = gd
		goto q
	}
	if bo == 2 {
		goto av
	}
	hJ = hI
aw:
	if base.F64_ne(hJ, float64(0)) != 0 {
		a2 = gd
		goto q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cq)+352))
	a2 = base.B2i32(kx == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if a2 != 0 {
		goto ax
	}
	hK = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(l0))) = hK
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = e + u
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if aP != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = hA
	jN = *(*int32)(unsafe.Add(a, uint32(o)))
	b5 = jN * 20
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fh = b5 + aa
	if as != 5 {
		goto aA
	}
	if b5 < 1 {
		goto c
	}
	fi = base.I32_trunc_sat_f64_u(h)
	fj = 2147483647
	if uint32(fi) < uint32(fj) {
		goto aB
	}
	fk = fj
aC:
	aQ = aa
aD:
	fl = e + aQ
	jO = *(*int32)(unsafe.Add(a, uint32(fl+4)))
	if jO != fk {
		goto aE
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(fl+18))))
	if jP&255 == 5 {
		B = aQ
		goto h
	}
aE:
	fm = aQ + 20
	if fm < fh {
		aQ = fm
		goto aD
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
k:
	ff = (int32(uint32(Z)>>15) ^ Z) * -2048144777
	fg = (int32(uint32(ff)>>13) ^ ff) * -1028477379
	n = int32(uint32(fg)>>16) ^ fg
	goto r
aF:
	b2 = bq + v
	if bq < 4 {
		aO = v
		b3 = 374761393
		goto aG
	}
	aN = v
	e9 = 374761393
aH:
	fa = aN + 4
	jL = *(*int32)(unsafe.Add(a, uint32(at+4+aN)))
	fb = base.I32_rotl(jL*-1028477379+e9, int32(17)) * 668265263
	if aN+8 <= b2 {
		aN = fa
		e9 = fb
		goto aH
	}
	aO = fa
	b3 = fb
aG:
	if b2 == aO {
		b4 = b3
		goto aI
	}
	jM = *(*int32)(unsafe.Add(a, uint32(at+aO)+4))
	fc = -1
	b4 = base.I32_rotl(jM&int32(int64(fc<<(uint((b2-aO)<<3)%32))^int64(fc))*-1028477379+b3, int32(17)) * 668265263
aI:
	fd = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fe = (int32(uint32(fd)>>13) ^ fd) * -1028477379
	n = int32(uint32(fe)>>16) ^ fe
	goto r
aJ:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ib
	av = Fn9209(m, b+480)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto d
	}
	if av == -1 {
		goto f
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = id
	Fn9295(m, b+800, b+464)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto d
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(c6) == 7 {
		goto aK
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i0
b:
	hE = float64(0)
	b1 = d + u
	jI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(jI) <= uint32(av) {
		cY = hE
		goto C
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if uint32(jJ) <= uint32(av) {
		cY = hE
		goto C
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	in = *(*int64)(unsafe.Add(a, uint32(d+jK+av<<3)))
	if in != 0 {
		goto aL
	}
	hF = float64(0)
aM:
	cY = hF
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cY
	goto e
z:
	Fn10017(m, 42, 63552)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if 11 < uint32(g+-80) {
		goto aN
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if h2&4294967167 == 67 {
		goto aO
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
aP:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c5
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h5
	if base.I32_wrap_i64(c5) != 1 {
		goto f
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h9
	Fn9227(m, l0, b+80, b+64)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto d
	}
	goto e
A:
	c1 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c2
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h0
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	Fn9303(m, b+800, b+16, b, -2091850227)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto d
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	lh = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hC = lh
	c3 = h1
	goto ah
af:
	hB = float64(1)
	goto ag
aN:
	if 66 < g {
		goto aQ
	}
	if g == 7 {
		goto aR
	}
	if g != 36 {
		goto f
	}
	goto p
aO:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h4
	Fn8938(m, b+800, b+224)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto d
	}
	goto aP
aR:
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	r = *(*int64)(unsafe.Add(a, uint32(b)+760))
	as = base.I32_wrap_i64(r)
	if as == 5 {
		n = 0
		goto r
	}
	bp = base.I32_trunc_sat_f64_u(h)
	dw = 2147483647
	if uint32(bp) < uint32(dw) {
		goto aS
	}
	v = dw
aT:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(at+bp)))
	if as != 67 {
		goto aF
	}
	dx = 1
	dy = bq << (uint(dx) % 32)
	if dx <= dy {
		goto aU
	}
	Z = 374761393
	goto k
aQ:
	if g == 67 {
		goto p
	}
	if g == 72 {
		goto aJ
	}
	if g == 195 {
		goto p
	}
	goto f
aS:
	v = bp
	goto aT
aU:
	dz = dy + v
	dA = 0
	br = dA
	dB = dA
	P = v + 2
	bs = 374761393
aV:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(at+P+2))))
	dD = int32(int64(dC&255<<(uint(br)%32)) | int64(dB))
	dE = br + 8
	if dE != 32 {
		au = dE
		bt = dD
		Q = bs
		goto aW
	}
	dF = 0
	au = dF
	bt = dF
	Q = base.I32_rotl(dD*-1028477379+bs, int32(17)) * 668265263
aW:
	dG = int32(uint32(dC) >> 8)
	if dG == 0 {
		bu = au
		bv = bt
		goto aX
	}
	dH = int32(int64(dG<<(uint(au)%32)) | int64(bt))
	dI = au + 8
	if dI == 32 {
		goto aY
	}
	bu = dI
	bv = dH
aX:
	if dz <= P {
		goto aZ
	}
	dL = bu
	dM = bv
	dN = Q
a0:
	br = dL
	dB = dM
	P = P + 2
	bs = dN
	goto aV
aZ:
	if bu == 0 {
		Z = Q
		goto k
	}
	Z = base.I32_rotl(bv*-1028477379+Q, int32(17)) * 668265263
	goto k
aY:
	dJ = base.I32_rotl(dH*-1028477379+Q, int32(17)) * 668265263
	dK = 0
	if P < dz {
		dL = dK
		dM = dK
		dN = dJ
		goto a0
	}
	Z = dJ
	goto k
aK:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i1 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	s = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aw = base.I32_wrap_i64(s)
	if aw == 5 {
		k = i1
		goto D
	}
	bw = base.I32_trunc_sat_f64_u(i)
	dO = 2147483647
	if uint32(bw) < uint32(dO) {
		goto a1
	}
	w = dO
a2:
	bx = *(*int32)(unsafe.Add(a, uint32(c+bw)))
	if aw != 67 {
		goto a3
	}
	dP = 1
	dQ = bx << (uint(dP) % 32)
	if dP <= dQ {
		goto a4
	}
	T = 374761393
s:
	ec = (int32(uint32(T)>>15) ^ T) * -2048144777
	ed = (int32(uint32(ec)>>13) ^ ec) * -1028477379
	k = int32(uint32(ed)>>16) ^ ed
D:
	ee = base.I32_trunc_sat_f64_u(hD)
	if ee == 0 {
		d = c
		goto b
	}
	l = c + ee
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aA != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = hD
	i4 = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = i4 * 20
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ef = bG + U
	if aw != 5 {
		goto a6
	}
	if bG < 1 {
		d = c
		goto b
	}
	eg = base.I32_trunc_sat_f64_u(i)
	eh = 2147483647
	if uint32(eg) < uint32(eh) {
		goto a7
	}
	ei = eh
a8:
	aB = U
a9:
	ej = c + aB
	i5 = *(*int32)(unsafe.Add(a, uint32(ej+4)))
	if i5 != ei {
		goto ba
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ej+18))))
	if i6&255 == 5 {
		x = aB
		goto i
	}
ba:
	ek = aB + 20
	if ef <= ek {
		d = c
		goto b
	}
	aB = ek
	goto a9
a1:
	w = bw
	goto a2
a3:
	bD = bx + w
	if bx < 4 {
		az = w
		bE = 374761393
		goto bb
	}
	ay = w
	d6 = 374761393
bc:
	d7 = ay + 4
	i2 = *(*int32)(unsafe.Add(a, uint32(c+4+ay)))
	d8 = base.I32_rotl(i2*-1028477379+d6, int32(17)) * 668265263
	if ay+8 <= bD {
		ay = d7
		d6 = d8
		goto bc
	}
	az = d7
	bE = d8
bb:
	if bD == az {
		bF = bE
		goto bd
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c+az)+4))
	d9 = -1
	bF = base.I32_rotl(i3&int32(int64(d9<<(uint((bD-az)<<3)%32))^int64(d9))*-1028477379+bE, int32(17)) * 668265263
bd:
	ea = (int32(uint32(bF)>>15) ^ bF) * -2048144777
	eb = (int32(uint32(ea)>>13) ^ ea) * -1028477379
	k = int32(uint32(eb)>>16) ^ eb
	goto D
a4:
	dR = dQ + w
	dS = 0
	by = dS
	dT = dS
	R = w + 2
	bz = 374761393
be:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+R+2))))
	dV = int32(int64(dU&255<<(uint(by)%32)) | int64(dT))
	dW = by + 8
	if dW != 32 {
		ax = dW
		bA = dV
		S = bz
		goto bf
	}
	dX = 0
	ax = dX
	bA = dX
	S = base.I32_rotl(dV*-1028477379+bz, int32(17)) * 668265263
bf:
	dY = int32(uint32(dU) >> 8)
	if dY == 0 {
		bB = ax
		bC = bA
		goto bg
	}
	dZ = int32(int64(dY<<(uint(ax)%32)) | int64(bA))
	d0 = ax + 8
	if d0 == 32 {
		goto bh
	}
	bB = d0
	bC = dZ
bg:
	if dR <= R {
		goto bi
	}
	d3 = bB
	d4 = bC
	d5 = S
bj:
	by = d3
	dT = d4
	R = R + 2
	bz = d5
	goto be
bi:
	if bB == 0 {
		T = S
		goto s
	}
	T = base.I32_rotl(bC*-1028477379+S, int32(17)) * 668265263
	goto s
bh:
	d1 = base.I32_rotl(dZ*-1028477379+S, int32(17)) * 668265263
	d2 = 0
	if R < dR {
		d3 = d2
		d4 = d2
		d5 = d1
		goto bj
	}
	T = d1
	goto s
l:
	jF = *(*int32)(unsafe.Add(a, _consts[35]))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if b0 != 0 {
		goto bk
	}
	e7 = l + 12
bl:
	jG = *(*int32)(unsafe.Add(a, uint32(e7)))
	if b0 != 0 {
		goto bm
	}
	e8 = 20
bn:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c+jG+(aM+-1)*e8+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jH)>>2) & 1)
	goto e
bo:
	aM = bQ + 1
	goto l
E:
	if bZ == 0 {
		d = c
		goto b
	}
	aM = bZ
	goto l
F:
	if base.F64_lt(K, float64(0)) != 0 {
		goto bp
	}
	e5 = 2147483647
bq:
	if base.F64_ne(K, K) != 0 {
		goto br
	}
	e6 = e5
bs:
	bZ = e6
	goto E
a5:
	if aw != 5 {
		goto bt
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eD == 0 {
		d = c
		goto b
	}
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[35]))
	jo = *(*int32)(unsafe.Add(a, uint32(c+jn+aA*24)+8))
	aG = jo + c + 17
	bQ = jm
bu:
	jp = *(*int32)(unsafe.Add(a, uint32(aG+-5)))
	if jp != base.I32_trunc_sat_f64_u(i) {
		goto bv
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if jq&255 == 5 {
		goto bo
	}
bv:
	eE = bQ + 1
	if eD == eE {
		d = c
		goto b
	}
	aG = aG + 12
	bQ = eE
	goto bu
i:
	if x == 0 {
		d = c
		goto b
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-jl), float64(20)), float64(1))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bZ = base.I32_trunc_sat_f64_s(K)
	goto E
a6:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if el&8 != 0 {
		goto bw
	}
	if bG < 1 {
		d = c
		goto b
	}
	V = U
bx:
	bH = c + V
	i7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if i7 != k {
		goto by
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if em == base.I32_trunc_sat_f64_u(i) {
		x = V
		goto i
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bH+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(em)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	ie = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ig
	i8 = Fn10130(m, b+368, b+352)
	a = m.M
	if i8 != 0 {
		x = V
		goto i
	}
by:
	en = V + 20
	if ef <= en {
		d = c
		goto b
	}
	V = en
	goto bx
a7:
	ei = eg
	goto a8
bw:
	if el&32 == 0 {
		goto bz
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ii
	eo = b + 800
	i9 = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	li = *(*float64)(unsafe.Add(a, uint32(b+416)))
	aC = ep + base.I32_trunc_sat_f64_u(li)
	ja = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bI = ep + ja
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+19)))
	aD = bJ & 31
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	er = int32(1) << (uint(bJ) % 32)
	if er < 16 {
		aE = i9
		goto G
	}
	if 15 < uint32(aD) {
		goto bA
	}
	an = base.F64_convert_i32_u(int32(5) << (uint(aD) % 32))
bB:
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto H
	}
	aE = base.I32_trunc_sat_f64_s(an)
G:
	bK = int32(int64(bI) + int64(int32(20)<<(uint(bJ)%32)))
	if aE == 0 {
		goto bC
	}
	base.MemoryFill(m, bK, int32(0), aE)
bC:
	if eq < 1 {
		goto bD
	}
	aF = 0
bE:
	jc = *(*int32)(unsafe.Add(a, uint32(bI+aF*20)))
	es = jc
bF:
	W = es & int32(int64(int32(2)<<(uint(aD)%32))+int64(int32(-1)))
	if er < 32769 {
		goto bG
	}
	et = 2
	eu = bK + int32(uint32(W)>>(uint(et)%32))*20 + W<<(uint(et)%32)&12
	jd = *(*int32)(unsafe.Add(a, uint32(eu)))
	if jd != 0 {
		goto I
	}
	ev = aF + 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	bL = ev
bH:
	if bL != eq {
		aF = bL
		goto bE
	}
bD:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(eo))) = c8
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = c8
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	jg = jf & 223
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(jg)
bz:
	ey = c + U
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+19)))
	ez = int32(int64(ey) + int64(int32(20)<<(uint(bM)%32)))
	eA = k
bI:
	X = eA & int32(int64(int32(2)<<(uint(bM)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bM)%32) < 32769 {
		goto bJ
	}
	eB = 2
	jh = *(*int32)(unsafe.Add(a, uint32(ez+int32(uint32(X)>>(uint(eB)%32))*20+X<<(uint(eB)%32)&12)))
	bN = jh
bK:
	if bN == 0 {
		d = c
		goto b
	}
	bO = U + -20 + bN*20
	bP = c + bO
	jj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if jj != k {
		goto bL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if eC == base.I32_trunc_sat_f64_u(i) {
		x = bO
		goto i
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eC)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	ij = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ik
	jk = Fn10130(m, b+400, b+384)
	a = m.M
	if jk != 0 {
		x = bO
		goto i
	}
bL:
	eA = X + 1
	goto bI
H:
	jb = Fn10005(m, an)
	a = m.M
	aE = jb
	goto G
bA:
	an = base.F64_convert_i32_s(int32(10) << (uint(aD) % 32))
	goto bB
bM:
	ex = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(ew))) = uint16(ex)
	bL = ex
	goto bH
I:
	es = W + 1
	goto bF
bG:
	ew = bK + W>>3*20 + W<<1&14
	je = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	if je == 0 {
		goto bM
	}
	goto I
bJ:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(ez+X>>3*20+X<<1&14))))
	bN = ji
	goto bK
bt:
	if aA == 1 {
		d = c
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, _consts[35]))
	eG = aA * 24
	eH = eF + eG
	eI = c + eH
	y = int32(*(*uint16)(unsafe.Add(a, uint32(eI)+6)))
	if 11 < uint32(y) {
		goto bN
	}
	if y == 0 {
		d = c
		goto b
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	bR = c + jr + 8
	bS = 0
bO:
	js = *(*int32)(unsafe.Add(a, uint32(bR)))
	if js == k {
		goto bP
	}
	eJ = bS + 1
	if y == eJ {
		d = c
		goto b
	}
	bR = bR + 12
	bS = eJ
	goto bO
J:
	jD = *(*int32)(unsafe.Add(a, uint32(c+e2+eG)+8))
	e3 = c + jD + aL*12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == base.I32_trunc_sat_f64_u(i) {
		aM = aL
		goto l
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(e3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(e4)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	il = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = im
	jE = Fn10130(m, b+448, b+432)
	a = m.M
	if jE == 0 {
		d = c
		goto b
	}
	aM = aL
	goto l
bP:
	aL = bS + 1
	e2 = eF
	goto J
bN:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = z + eH
	eK = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aH = 32
bQ:
	aI = aH << 1
	if aH < y<<1 {
		aH = aI
		goto bQ
	}
	bU = aH + -1
	if eK != 0 {
		eS = eK
		goto bR
	}
	if uint32(aI) < 8193 {
		goto bS
	}
	jt = Fn10019(m, aI, 0)
	a = m.M
	Y = jt
t:
	eN = 2147483647
	if uint32(Y) < uint32(eN) {
		goto bT
	}
	aK = eN
bU:
	if y < 1 {
		goto bV
	}
	bW = 0
bW:
	jz = *(*int32)(unsafe.Add(a, uint32(z+eL+8+bW*12)))
	eO = jz
bX:
	eP = eO & bU
	eQ = 1
	eR = z + aK + eP<<(uint(eQ)%32)
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if jA != 0 {
		eO = eP + eQ
		goto bX
	}
	bX = bW + 1
	*(*uint16)(unsafe.Add(a, uint32(eR))) = uint16(bX)
	if bX < y {
		bW = bX
		goto bW
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aK
	eS = aK
bR:
	eT = z + eS
	eU = k & bU
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eT+eU<<1))))
	if eV == 0 {
		goto K
	}
	eW = eV
	eX = eU
bY:
	eY = eW & 65535
	jB = *(*int32)(unsafe.Add(a, uint32(z+eL+-4+eY*12)))
	if jB == k {
		goto bZ
	}
	eZ = 1
	e0 = (eX + eZ) & bU
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(eT+e0<<(uint(eZ)%32)))))
	if e1 == 0 {
		goto K
	}
	eW = e1
	eX = e0
	goto bY
L:
	if bY == 0 {
		d = c
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, _consts[35]))
	aL = bY
	e2 = jC
	goto J
bS:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>3))+uint32(_consts[36]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(eM<<1)+uint32(_consts[37]))))
	bV = eM * 12
	A = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[38])))
	ju = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[39])))
	if uint32(ju) <= uint32(A) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[38]))) = A + aJ
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[40]))
	jx = 254
	*(*uint8)(unsafe.Add(a, uint32(jw+int32(uint32(A)>>4)))) = uint8(jx)
	if aJ == jv {
		Y = A
		goto t
	}
	base.MemoryFill(m, z+A, int32(0), aJ)
	Y = A
	goto t
b0:
	jy = Fn10019(m, aJ, 0)
	a = m.M
	Y = jy
	goto t
bT:
	aK = Y
	goto bU
K:
	bY = 0
	goto L
bZ:
	bY = eY
	goto L
bp:
	e5 = -2147483648
	goto bq
br:
	e6 = 0
	goto bs
bk:
	e7 = c + jF + b0*24 + 8
	goto bl
bm:
	e8 = 12
	goto bn
aL:
	hF = float64(1)
	goto aM
m:
	ko = *(*int32)(unsafe.Add(a, _consts[35]))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if cp != 0 {
		goto b1
	}
	f9 = o + 12
b2:
	kp = *(*int32)(unsafe.Add(a, uint32(f9)))
	if cp != 0 {
		goto b3
	}
	ga = 20
b4:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e+kp+(a1+-1)*ga+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(kq)>>2) & 1)
	goto e
b5:
	a1 = cf + 1
	goto m
M:
	if co != 0 {
		a1 = co
		goto m
	}
	goto c
N:
	if base.F64_lt(L, float64(0)) != 0 {
		goto b6
	}
	f7 = 2147483647
b7:
	if base.F64_ne(L, L) != 0 {
		goto b8
	}
	f8 = f7
b9:
	co = f8
	goto M
az:
	if as != 5 {
		goto ca
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if fF == 0 {
		goto c
	}
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[35]))
	j7 = *(*int32)(unsafe.Add(a, uint32(e+j6+aP*24)+8))
	aV = j7 + e + 17
	cf = j5
cb:
	j8 = *(*int32)(unsafe.Add(a, uint32(aV+-5)))
	if j8 != base.I32_trunc_sat_f64_u(h) {
		goto cc
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if j9&255 == 5 {
		goto b5
	}
cc:
	fG = cf + 1
	if fF != fG {
		aV = aV + 12
		cf = fG
		goto cb
	}
	goto c
h:
	if B == 0 {
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	L = base.F64_add(base.F64_div(base.F64_convert_i32_s(B-j4), float64(20)), float64(1))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto N
	}
	co = base.I32_trunc_sat_f64_s(L)
	goto M
aA:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fn&8 != 0 {
		goto cd
	}
	if b5 < 1 {
		goto c
	}
	ab = aa
ce:
	b6 = e + ab
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if jQ != n {
		goto cf
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fo == base.I32_trunc_sat_f64_u(h) {
		B = ab
		goto h
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fo)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = db
	io = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ip
	jR = Fn10130(m, b+256, b+240)
	a = m.M
	if jR != 0 {
		B = ab
		goto h
	}
cf:
	fp = ab + 20
	if fp < fh {
		ab = fp
		goto ce
	}
	goto c
aB:
	fk = fi
	goto aC
cd:
	if fn&32 == 0 {
		goto cg
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ir
	fq = b + 800
	jS = 0
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	lj = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aR = fr + base.I32_trunc_sat_f64_u(lj)
	jT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b7 = fr + jT
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aS = b8 & 31
	fs = *(*int32)(unsafe.Add(a, uint32(aR)))
	ft = int32(1) << (uint(b8) % 32)
	if ft < 16 {
		aT = jS
		goto O
	}
	if 15 < uint32(aS) {
		goto ch
	}
	ao = base.F64_convert_i32_u(int32(5) << (uint(aS) % 32))
ci:
	if base.F64_gt(ao, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ao, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aT = base.I32_trunc_sat_f64_s(ao)
O:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aT == 0 {
		goto cj
	}
	base.MemoryFill(m, b9, int32(0), aT)
cj:
	if fs < 1 {
		goto ck
	}
	aU = 0
cl:
	jV = *(*int32)(unsafe.Add(a, uint32(b7+aU*20)))
	fu = jV
cm:
	ac = fu & int32(int64(int32(2)<<(uint(aS)%32))+int64(int32(-1)))
	if ft < 32769 {
		goto cn
	}
	fv = 2
	fw = b9 + int32(uint32(ac)>>(uint(fv)%32))*20 + ac<<(uint(fv)%32)&12
	jW = *(*int32)(unsafe.Add(a, uint32(fw)))
	if jW != 0 {
		goto Q
	}
	fx = aU + 1
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	ca = fx
co:
	if ca != fs {
		aU = ca
		goto cl
	}
ck:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(fq))) = dc
	*(*int64)(unsafe.Add(a, uint32(fq)+8)) = dc
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	jZ = jY & 223
	*(*uint8)(unsafe.Add(a, uint32(aR)+4)) = uint8(jZ)
cg:
	fA = e + aa
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+19)))
	fB = int32(int64(fA) + int64(int32(20)<<(uint(cb)%32)))
	fC = n
cp:
	ad = fC & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cq
	}
	fD = 2
	j0 = *(*int32)(unsafe.Add(a, uint32(fB+int32(uint32(ad)>>(uint(fD)%32))*20+ad<<(uint(fD)%32)&12)))
	cc = j0
cr:
	if cc == 0 {
		goto c
	}
	cd = aa + -20 + cc*20
	ce = e + cd
	j2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if j2 != n {
		goto cs
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fE == base.I32_trunc_sat_f64_u(h) {
		B = cd
		goto h
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dd
	is = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = it
	j3 = Fn10130(m, b+288, b+272)
	a = m.M
	if j3 != 0 {
		B = cd
		goto h
	}
cs:
	fC = ad + 1
	goto cp
P:
	jU = Fn10005(m, ao)
	a = m.M
	aT = jU
	goto O
ch:
	ao = base.F64_convert_i32_s(int32(10) << (uint(aS) % 32))
	goto ci
ct:
	fz = aU + 1
	*(*uint16)(unsafe.Add(a, uint32(fy))) = uint16(fz)
	ca = fz
	goto co
Q:
	fu = ac + 1
	goto cm
cn:
	fy = b9 + ac>>3*20 + ac<<1&14
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	if jX == 0 {
		goto ct
	}
	goto Q
cq:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(fB+ad>>3*20+ad<<1&14))))
	cc = j1
	goto cr
ca:
	if aP == 1 {
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, _consts[35]))
	fI = aP * 24
	fJ = fH + fI
	fK = e + fJ
	C = int32(*(*uint16)(unsafe.Add(a, uint32(fK)+6)))
	if 11 < uint32(C) {
		goto cu
	}
	if C == 0 {
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	cg = e + ka + 8
	ch = 0
cv:
	kb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if kb == n {
		goto cw
	}
	fL = ch + 1
	if C != fL {
		cg = cg + 12
		ch = fL
		goto cv
	}
	goto c
R:
	km = *(*int32)(unsafe.Add(a, uint32(e+f4+fI)+8))
	f5 = e + km + a0*12
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if f6 == base.I32_trunc_sat_f64_u(h) {
		a1 = a0
		goto m
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(f5+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f6)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = de
	iu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iv
	kn = Fn10130(m, b+336, b+320)
	a = m.M
	if kn == 0 {
		goto c
	}
	a1 = a0
	goto m
cw:
	a0 = ch + 1
	f4 = fH
	goto R
cu:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = D + fJ
	fM = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	aW = 32
cx:
	aX = aW << 1
	if aW < C<<1 {
		aW = aX
		goto cx
	}
	cj = aW + -1
	if fM != 0 {
		fU = fM
		goto cy
	}
	if uint32(aX) < 8193 {
		goto cz
	}
	kc = Fn10019(m, aX, 0)
	a = m.M
	ae = kc
u:
	fP = 2147483647
	if uint32(ae) < uint32(fP) {
		goto cA
	}
	aZ = fP
cB:
	if C < 1 {
		goto cC
	}
	cl = 0
cD:
	ki = *(*int32)(unsafe.Add(a, uint32(D+fN+8+cl*12)))
	fQ = ki
cE:
	fR = fQ & cj
	fS = 1
	fT = D + aZ + fR<<(uint(fS)%32)
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	if kj != 0 {
		fQ = fR + fS
		goto cE
	}
	cm = cl + 1
	*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(cm)
	if cm < C {
		cl = cm
		goto cD
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = aZ
	fU = aZ
cy:
	fV = D + fU
	fW = n & cj
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fV+fW<<1))))
	if fX == 0 {
		goto S
	}
	fY = fX
	fZ = fW
cF:
	f0 = fY & 65535
	kk = *(*int32)(unsafe.Add(a, uint32(D+fN+-4+f0*12)))
	if kk == n {
		goto cG
	}
	f1 = 1
	f2 = (fZ + f1) & cj
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(fV+f2<<(uint(f1)%32)))))
	if f3 == 0 {
		goto S
	}
	fY = f3
	fZ = f2
	goto cF
T:
	if cn == 0 {
		goto c
	}
	kl = *(*int32)(unsafe.Add(a, _consts[35]))
	a0 = cn
	f4 = kl
	goto R
cz:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>3))+uint32(_consts[36]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fO<<1)+uint32(_consts[37]))))
	ck = fO * 12
	E = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[38])))
	kd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	if uint32(kd) <= uint32(E) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[38]))) = E + aY
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[40]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(E)>>4)))) = uint8(kg)
	if aY == ke {
		ae = E
		goto u
	}
	base.MemoryFill(m, D+E, int32(0), aY)
	ae = E
	goto u
cH:
	kh = Fn10019(m, aY, 0)
	a = m.M
	ae = kh
	goto u
cA:
	aZ = ae
	goto cB
S:
	cn = 0
	goto T
cG:
	cn = f0
	goto T
b6:
	f7 = -2147483648
	goto b7
b8:
	f8 = 0
	goto b9
b1:
	f9 = e + ko + cp*24 + 8
	goto b2
b3:
	ga = 12
	goto b4
as:
	if base.I32_wrap_i64(bn) != 195 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = hG
	ku = *(*int32)(unsafe.Add(a, uint32(cq+base.I32_trunc_sat_f64_u(hG))))
	if ku != 6 {
		goto v
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	iB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iC
	dl = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dk
	kv = Fn10130(m, b+544, b+528)
	a = m.M
	if kv == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(gb)
	goto j
at:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(u)
	hH = base.F64_convert_i32_s(cr)
	if g != 195 {
		goto cI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = hH
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dg
	dh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dh
	ix = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dh
	iy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iy
	Fn9060(m, b+688, b+576, b+560)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto d
	}
	goto j
cI:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = hH
	di = 67
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = di
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dj
	iz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	iA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iA
	Fn9060(m, b+688, b+608, b+592)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto j
v:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	goto j
av:
	hJ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hI))
	goto aw
ax:
	hK = float64(0)
	goto ay
ai:
	F = cs
	goto aj
ak:
	cz = ct + F
	if ct < 4 {
		a7 = F
		cA = 374761393
		goto cJ
	}
	a6 = F
	gx = 374761393
cK:
	gy = a6 + 4
	kz = *(*int32)(unsafe.Add(a, uint32(a4+4+a6)))
	gz = base.I32_rotl(kz*-1028477379+gx, int32(17)) * 668265263
	if a6+8 <= cz {
		a6 = gy
		gx = gz
		goto cK
	}
	a7 = gy
	cA = gz
cJ:
	if cz == a7 {
		cB = cA
		goto cL
	}
	kA = *(*int32)(unsafe.Add(a, uint32(a4+a7)+4))
	gA = -1
	cB = base.I32_rotl(kA&int32(int64(gA<<(uint((cz-a7)<<3)%32))^int64(gA))*-1028477379+cA, int32(17)) * 668265263
cL:
	gB = (int32(uint32(cB)>>15) ^ cB) * -2048144777
	gC = (int32(uint32(gB)>>13) ^ gB) * -1028477379
	p = int32(uint32(gC)>>16) ^ gC
	goto B
al:
	gh = gg + F
	gi = 0
	cu = gi
	gj = gi
	af = F + 2
	cv = 374761393
cM:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a4+af+2))))
	gl = int32(int64(gk&255<<(uint(cu)%32)) | int64(gj))
	gm = cu + 8
	if gm != 32 {
		a5 = gm
		cw = gl
		ag = cv
		goto cN
	}
	gn = 0
	a5 = gn
	cw = gn
	ag = base.I32_rotl(gl*-1028477379+cv, int32(17)) * 668265263
cN:
	gp = int32(uint32(gk) >> 8)
	if gp == 0 {
		cx = a5
		cy = cw
		goto cO
	}
	gq = int32(int64(gp<<(uint(a5)%32)) | int64(cw))
	gr = a5 + 8
	if gr == 32 {
		goto cP
	}
	cx = gr
	cy = gq
cO:
	if gh <= af {
		goto cQ
	}
	gu = cx
	gv = cy
	gw = ag
cR:
	cu = gu
	gj = gv
	af = af + 2
	cv = gw
	goto cM
cQ:
	if cx == 0 {
		ah = ag
		goto o
	}
	ah = base.I32_rotl(cy*-1028477379+ag, int32(17)) * 668265263
	goto o
cP:
	gs = base.I32_rotl(gq*-1028477379+ag, int32(17)) * 668265263
	gt = 0
	if af < gh {
		gu = gt
		gv = gt
		gw = gs
		goto cR
	}
	ah = gs
	goto o
n:
	lc = *(*int32)(unsafe.Add(a, _consts[35]))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if cW != 0 {
		goto cS
	}
	hy = q + 12
cT:
	ld = *(*int32)(unsafe.Add(a, uint32(hy)))
	if cW != 0 {
		goto cU
	}
	hz = 20
cV:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(f+ld+(bk+-1)*hz+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(le)>>2) & 1)
	goto e
cW:
	bk = cM + 1
	goto n
U:
	if cV == 0 {
		goto a
	}
	bk = cV
	goto n
V:
	if base.F64_lt(N, float64(0)) != 0 {
		goto cX
	}
	hw = 2147483647
cY:
	if base.F64_ne(N, N) != 0 {
		goto cZ
	}
	hx = hw
c0:
	cV = hx
	goto U
am:
	if a3 != 5 {
		goto c1
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if g4 == 0 {
		goto a
	}
	kT = 0
	kU = *(*int32)(unsafe.Add(a, _consts[35]))
	kV = *(*int32)(unsafe.Add(a, uint32(f+kU+a8*24)+8))
	be = kV + f + 17
	cM = kT
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(be+-5)))
	if kW != base.I32_trunc_sat_f64_u(j) {
		goto c3
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if kX&255 == 5 {
		goto cW
	}
c3:
	g5 = cM + 1
	if g4 != g5 {
		be = be + 12
		cM = g5
		goto c2
	}
	goto a
g:
	if G == 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = base.F64_add(base.F64_div(base.F64_convert_i32_s(G-kS), float64(20)), float64(1))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto V
	}
	cV = base.I32_trunc_sat_f64_s(N)
	goto U
an:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if gM&8 != 0 {
		goto c4
	}
	if cC < 1 {
		goto a
	}
	aj = ai
c5:
	cD = f + aj
	kE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if kE != p {
		goto c6
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if gN == base.I32_trunc_sat_f64_u(j) {
		G = aj
		goto g
	}
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(cD+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(gN)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dq
	iH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iI
	kF = Fn10130(m, b+112, b+96)
	a = m.M
	if kF != 0 {
		G = aj
		goto g
	}
c6:
	gO = aj + 20
	if gO < gG {
		aj = gO
		goto c5
	}
	goto a
ao:
	gJ = gH
	goto ap
c4:
	if gM&32 == 0 {
		goto c7
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iK
	gP = b + 800
	kG = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ll = *(*float64)(unsafe.Add(a, uint32(b+160)))
	ba = gQ + base.I32_trunc_sat_f64_u(ll)
	kH = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	cE = gQ + kH
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+19)))
	bb = cF & 31
	gR = *(*int32)(unsafe.Add(a, uint32(ba)))
	gS = int32(1) << (uint(cF) % 32)
	if gS < 16 {
		bc = kG
		goto W
	}
	if 15 < uint32(bb) {
		goto c8
	}
	ap = base.F64_convert_i32_u(int32(5) << (uint(bb) % 32))
c9:
	if base.F64_gt(ap, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(ap, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bc = base.I32_trunc_sat_f64_s(ap)
W:
	cG = int32(int64(cE) + int64(int32(20)<<(uint(cF)%32)))
	if bc == 0 {
		goto da
	}
	base.MemoryFill(m, cG, int32(0), bc)
da:
	if gR < 1 {
		goto db
	}
	bd = 0
dc:
	kJ = *(*int32)(unsafe.Add(a, uint32(cE+bd*20)))
	gT = kJ
dd:
	ak = gT & int32(int64(int32(2)<<(uint(bb)%32))+int64(int32(-1)))
	if gS < 32769 {
		goto de
	}
	gU = 2
	gV = cG + int32(uint32(ak)>>(uint(gU)%32))*20 + ak<<(uint(gU)%32)&12
	kK = *(*int32)(unsafe.Add(a, uint32(gV)))
	if kK != 0 {
		goto Y
	}
	gW = bd + 1
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	cH = gW
df:
	if cH != gR {
		bd = cH
		goto dc
	}
db:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(gP))) = dr
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = dr
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	kN = kM & 223
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(kN)
c7:
	gZ = f + ai
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+19)))
	g0 = int32(int64(gZ) + int64(int32(20)<<(uint(cI)%32)))
	g1 = p
dg:
	al = g1 & int32(int64(int32(2)<<(uint(cI)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cI)%32) < 32769 {
		goto dh
	}
	g2 = 2
	kO = *(*int32)(unsafe.Add(a, uint32(g0+int32(uint32(al)>>(uint(g2)%32))*20+al<<(uint(g2)%32)&12)))
	cJ = kO
di:
	if cJ == 0 {
		goto a
	}
	cK = ai + -20 + cJ*20
	cL = f + cK
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if kQ != p {
		goto dj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if g3 == base.I32_trunc_sat_f64_u(j) {
		G = cK
		goto g
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(cL)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(g3)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	iL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iM
	kR = Fn10130(m, b+144, b+128)
	a = m.M
	if kR != 0 {
		G = cK
		goto g
	}
dj:
	g1 = al + 1
	goto dg
X:
	kI = Fn10005(m, ap)
	a = m.M
	bc = kI
	goto W
c8:
	ap = base.F64_convert_i32_s(int32(10) << (uint(bb) % 32))
	goto c9
dk:
	gY = bd + 1
	*(*uint16)(unsafe.Add(a, uint32(gX))) = uint16(gY)
	cH = gY
	goto df
Y:
	gT = ak + 1
	goto dd
de:
	gX = cG + ak>>3*20 + ak<<1&14
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(gX))))
	if kL == 0 {
		goto dk
	}
	goto Y
dh:
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(g0+al>>3*20+al<<1&14))))
	cJ = kP
	goto di
c1:
	if a8 == 1 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[35]))
	g7 = a8 * 24
	g8 = g6 + g7
	g9 = f + g8
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g9)+6)))
	if 11 < uint32(H) {
		goto dl
	}
	if H == 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	cN = f + kY + 8
	cO = 0
dm:
	kZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if kZ == p {
		goto dn
	}
	ha = cO + 1
	if H != ha {
		cN = cN + 12
		cO = ha
		goto dm
	}
	goto a
Z:
	la = *(*int32)(unsafe.Add(a, uint32(f+ht+g7)+8))
	hu = f + la + bj*12
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv == base.I32_trunc_sat_f64_u(j) {
		bk = bj
		goto n
	}
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(hu+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(hv)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	iN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iO
	lb = Fn10130(m, b+192, b+176)
	a = m.M
	if lb == 0 {
		goto a
	}
	bk = bj
	goto n
dn:
	bj = cO + 1
	ht = g6
	goto Z
dl:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = I + g8
	hb = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	bf = 32
do:
	bg = bf << 1
	if bf < H<<1 {
		bf = bg
		goto do
	}
	cQ = bf + -1
	if hb != 0 {
		hj = hb
		goto dp
	}
	if uint32(bg) < 8193 {
		goto dq
	}
	k0 = Fn10019(m, bg, 0)
	a = m.M
	am = k0
w:
	he = 2147483647
	if uint32(am) < uint32(he) {
		goto dr
	}
	bi = he
ds:
	if H < 1 {
		goto dt
	}
	cS = 0
du:
	k6 = *(*int32)(unsafe.Add(a, uint32(I+hc+8+cS*12)))
	hf = k6
dv:
	hg = hf & cQ
	hh = 1
	hi = I + bi + hg<<(uint(hh)%32)
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	if k7 != 0 {
		hf = hg + hh
		goto dv
	}
	cT = cS + 1
	*(*uint16)(unsafe.Add(a, uint32(hi))) = uint16(cT)
	if cT < H {
		cS = cT
		goto du
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bi
	hj = bi
dp:
	hk = I + hj
	hl = p & cQ
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(hk+hl<<1))))
	if hm == 0 {
		goto aa
	}
	hn = hm
	ho = hl
dw:
	hp = hn & 65535
	k8 = *(*int32)(unsafe.Add(a, uint32(I+hc+-4+hp*12)))
	if k8 == p {
		goto dx
	}
	hq = 1
	hr = (ho + hq) & cQ
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(hk+hr<<(uint(hq)%32)))))
	if hs == 0 {
		goto aa
	}
	hn = hs
	ho = hr
	goto dw
ab:
	if cU == 0 {
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[35]))
	bj = cU
	ht = k9
	goto Z
dq:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>3))+uint32(_consts[36]))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(hd<<1)+uint32(_consts[37]))))
	cR = hd * 12
	J = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[38])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[39])))
	if uint32(k1) <= uint32(J) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[38]))) = J + bh
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[40]))
	k4 = 254
	*(*uint8)(unsafe.Add(a, uint32(k3+int32(uint32(J)>>4)))) = uint8(k4)
	if bh == k2 {
		am = J
		goto w
	}
	base.MemoryFill(m, I+J, int32(0), bh)
	am = J
	goto w
dy:
	k5 = Fn10019(m, bh, 0)
	a = m.M
	am = k5
	goto w
dr:
	bi = am
	goto ds
aa:
	cU = 0
	goto ab
dx:
	cU = hp
	goto ab
cX:
	hw = -2147483648
	goto cY
cZ:
	hx = 0
	goto c0
cS:
	hy = f + lc + cW*24 + 8
	goto cT
cU:
	hz = 12
	goto cV
}

package p15

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p14"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var fu, b, fv, fw, i, fx, bj, bk, an, I, fy, fz, fA, fB, c, fC int32
	var J, bl, bm, fD, bn, fE, bo, bp, fF, e, fG, bq, fH, br, bs, fI int32
	var fJ, fK, fL, fM, K, fN, bt, bu, bv, fO, bw, A, fP, fQ, f, bx int32
	var ao, fR, fS, fT, by, bz, bA, bB, ap, fU, aq, ar, fV, fW, D, fX int32
	var fY, bC, fZ, bD, bE, f0, f1, bF, bG, as, f2, bH, f3, bI, bJ, f4 int32
	var f5, f6, f7, f8, bK, B, f9, ga, g, bL, at, gb, gc, gd, bM, bN int32
	var bO, bP, au, ge, av, aw, gf, gg, E, gh, ax, gi, gj, gk, L, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, ay, gv, gw, gx, N, gy, gz, gA int32
	var gB, bQ, bR, bS, az, O, gC, gD, gE, F, P, bT, gF, bU, gG, aA int32
	var bV, bW, gH, gI, bX, gJ, gK, bY, gL, bZ, b0, gM, gN, gO, b1, b2 int32
	var aB, Q, gP, gQ, gR, gS, u, b3, gT, R, b4, gU, b5, gV, aC, b6 int32
	var b7, gW, gX, b8, gY, gZ, b9, g0, ca, g1, aD, aE, aF, g2, g3, g4 int32
	var aG, g5, g6, g7, S, j, cb, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, T, s, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, cc, cd, aH, U int32
	var hH, hI, hJ, hK, v, ce, hL, V, cf, hM, cg, hN, aI, ch, ci, hO int32
	var hP, cj, ck, cl, hQ, cm, hR, aJ, cn, co, hS, cp, hT, hU, aK, hV int32
	var hW, aL, hX, cq, hY, cr, cs, hZ, h0, h1, aM, aN, ct, h2, W, cu int32
	var cv, h3, h4, h5, aO, h6, h7, h8, X, h9, ia, ib, ic, cw, cx, cy int32
	var aP, Y, id, ie, ig, G, Z, cz, ih, cA, ii, aQ, cB, cC, ij, ik int32
	var cD, il, im, cE, in, cF, cG, io, ip, iq, cH, cI, ir, cJ, is, cK int32
	var C, it, iu, h, cL, aR, iv, iw, ix, cM, cN, cO, cP, aS, iy, aT int32
	var aU, iz, iA, H, iB, cQ, iC, cR, iD, iE, cS, cT, aV, aa, iF, iG int32
	var iH, iI, w, cU, iJ, ab, cV, iK, cW, iL, aW, cX, cY, iM, iN, cZ int32
	var c0, iO, c1, iP, aX, c2, c3, iQ, c4, c5, iR, aY, aZ, a0 int32
	var d, c6, c7, iS, iT, c8, iU, iV, iW, iX, iY, iZ, i0, i1, i2, c9 int64
	var x, da, db, i3, i4, i5, i6, i7, dc, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, jl, dd, de, df, jm, jn, dg, y, dh, di int64
	var jo, jp, jq, jr, js, dj, jt, ju, jv, jw, dk, jx, jy, dl, jz, jA int64
	var dm, jB, jC, a1, dn, do, dp, dq, jD, jE, jF, jG, jH, jI, dr, ds int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, dt, du, dv, dw int64
	var jV, jW, jX, jY, jZ, j0, dx, dy, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc, dz, kd, ke, kf, dA, kg, kh, a2, ki, kj, kk, kl int64
	var dB, dC, dD, km, kn, ko, kp, kq, kr, ks, kt, ku, a3, a4, dE, dF int64
	var kv, kw, kx, ky, dG, kz, kA, kB, dH, dI, dJ, dK, dL, ac, dM, dN int64
	var dO, dP, kC, kD, kE, dQ, a5, kF, kG, kH, kI, dR, dS, dT, dU, dV int64
	var ad, dW, dX, kJ, dY, dZ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var d0, d1, kU, kV, kW, kX, d2, d3, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, d4, ae, k8, k9, a6, d5, d6, d7, la, lb, lc, ld, le, lf int64
	var d8, d9, lg, lh, li, lj, ea, eb, ec, ed, ee, af, ef, lk, ll, eg int64
	var eh, ei, ej, ek, ag, el, em, t, lm, en, eo, ep, eq, ln, lo, lp int64
	var lq, lr, ls, er, es, lt, lu, lv, lw, lx, ly, et, lz, lA, lB, lC int64
	var eu, ev, lD, lE, lF, lG, lH, lI, ew, lJ, lK, a7, lL, lM, lN, lO int64
	var a8, a9, ex, ey, lP, lQ, lR, lS, lT, lU, lV, lW, ba, bb, ez, eA int64
	var lX, lY, lZ, l7, l8, l9, ma, mb, eB, eC, eD, eE, eF, ah, eG, eH int64
	var eI, eJ, mc, md, me, mf, eK, mg, mh, mi, mj, eL, mk, ml, mm, eM int64
	var z, eN, eO, mn, mo, mp, mq, mr, eP, ms, mt, mu, mv, mw, mx, eQ int64
	var eR, eS, my, mz, mA, mB, mC, eT, eU, eV, eW, eX, ai, eY, mD, mE int64
	var eZ, e0, e1, e2, e3, aj, e4, mF, mG, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, ak, mP, mQ, mR, mS, e5, e6, e7, mT, mU, mV, mW, e8, bc float64
	var e9, fa, fb, fc, bd, mX, fd, fe, ff, fg, be, mY, mZ, k, fh, fi float64
	var l, m0, fj, al, fk, fl, fm, bf, m1, bg, n, o, m2, fn, m3, am float64
	var fo, fp, fq, fr, fs, bh, p, m4, m5, m6, m7, m8, ft, bi, q, r float64
	var m9 float64
	fu = m.G0
	b = fu - 4496
	m.G0 = b
	if 33030144 <= uint32(b+2432) {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fv-(b+2432)) < 131073 {
		goto B
	}
	Fn474(m, b+2432)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
B:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = 12
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[2]))))
	an = bj * fx
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	fy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	if uint32(fy) <= uint32(I) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3]))) = I + bk
	fz = *(*int32)(unsafe.Add(a, _consts[5]))
	fA = 37
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(I)>>4)))) = uint8(fA)
	c = I
ah:
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fC+c))) = l1
	J = c + 32
	bl = 0
ai:
	bm = 0
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = fD + J
	*(*uint8)(unsafe.Add(a, uint32(bn+-16))) = uint8(bm)
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(bn+-24))) = c6
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = fE + J
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(bo+-8))) = c6
	bp = bl + 2
	if 6 != bp {
		J = J + 32
		bl = bp
		goto ai
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fF+c)+4)) = 6
	e = i + c
	mN = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = mN
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(c7)
	if uint32(base.I32_wrap_i64(c7)) < 3 {
		goto i
	}
	fG = 0
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	if bq == fG {
		goto i
	}
	if uint32(c) < uint32(bq) {
		goto aj
	}
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	br = int32(uint32(c) >> 5)
	bs = fH + br&134217472 + br&224
	iS = *(*int64)(unsafe.Add(a, uint32(bs)))
	iT = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	if iS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(iT^-1) == 0 {
		goto i
	}
aj:
	fI = *(*int32)(unsafe.Add(a, _consts[7]))
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(fI+int32(uint32(c)>>9)))) = uint8(fJ)
i:
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn98(m, b+4480, fK)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	K = i + fM
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c8
	mO = *(*float64)(unsafe.Add(a, uint32(K)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = mO
	if c8 != 1 {
		goto ak
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iV
al:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+2592)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(K)+2584)) = base.F64_add(ak, float64(1))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(bu)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ak
	bv = i + bu
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+2480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iY
	mP = *(*float64)(unsafe.Add(a, uint32(bv)+2472))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = mP
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	Fn2110(m, b+2400, b+1664, 99976, 1139040)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if bw != 33 {
		goto am
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i2
	A = b + 2176
	fP = 0
	fQ = m.G0
	f = fQ - 48
	m.G0 = f
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	mQ = *(*float64)(unsafe.Add(a, uint32(b+1648)))
	ao = bx + base.I32_trunc_sat_f64_u(mQ)
	fR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fR == fP {
		goto an
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if fS != 0 {
		goto ao
	}
an:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c9
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c9
c:
	db = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = db
	i3 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i3
	by = base.I32_wrap_i64(db)
	if by == 33 {
		goto ap
	}
	if by != 6 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665131079630323712
C:
	m.G0 = f + 48
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i7
	bz = b + 1632
	bA = 7648
	bB = 8
	dc = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	if dc&-129 == 67 {
		goto ar
	}
	D = 0
d:
	e6 = base.F64_convert_i32_s(D)
as:
	if base.F64_eq(e6, float64(0)) != 0 {
		goto at
	}
	fX = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(fX)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	fY = 0
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	if bC == fY {
		goto D
	}
	if uint32(c) < uint32(bC) {
		goto au
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = int32(uint32(c) >> 5)
	bE = fZ + bD&134217472 + bD&224
	jc = *(*int64)(unsafe.Add(a, uint32(bE)))
	jd = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	if jc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(jd^-1) == 0 {
		goto D
	}
au:
	f0 = *(*int32)(unsafe.Add(a, _consts[7]))
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f0+int32(uint32(c)>>9)))) = uint8(f1)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bF)
	bG = i + bF
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2464)))
	e7 = *(*float64)(unsafe.Add(a, uint32(bG)+2456))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = e7
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(as)
	if uint32(as) < 3 {
		goto j
	}
	f2 = 0
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	if bH == f2 {
		goto j
	}
	if uint32(c) < uint32(bH) {
		goto av
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = int32(uint32(c) >> 5)
	bJ = f3 + bI&134217472 + bI&224
	je = *(*int64)(unsafe.Add(a, uint32(bJ)))
	jf = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if je&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(jf^-1) == 0 {
		goto j
	}
av:
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(c)>>9)))) = uint8(f5)
j:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jh
	Fn2110(m, b+2352, b+1280, 100000, 1139112)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jl
	Fn2110(m, b+4480, b+1264, 100016, 1139184)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dd
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+2392))
	if f8 != 7 {
		goto aw
	}
	mT = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(mT) == 0 {
		goto b
	}
aw:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	bK = base.I32_wrap_i64(df)
	if bK != 33 {
		goto ax
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jn
	B = b + 2160
	f9 = 0
	ga = m.G0
	g = ga - 48
	m.G0 = g
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	mU = *(*float64)(unsafe.Add(a, uint32(b+1248)))
	at = bL + base.I32_trunc_sat_f64_u(mU)
	gb = *(*int32)(unsafe.Add(a, uint32(at)))
	if gb == f9 {
		goto ay
	}
	gc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if gc != 0 {
		goto az
	}
ay:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dg
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dg
e:
	di = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = di
	jo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = jo
	bM = base.I32_wrap_i64(di)
	if bM == 33 {
		goto aA
	}
	if bM != 6 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
E:
	m.G0 = g + 48
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = js
	bN = b + 1232
	bO = 7648
	bP = 8
	dj = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if dj&-129 == 67 {
		goto aC
	}
	E = 0
f:
	bc = base.F64_convert_i32_s(E)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bc
	if base.F64_eq(bc, float64(0)) != 0 {
		goto b
	}
	dk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dk
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jy
	dl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dk
	Fn1301(m, b+2320, b+1216, b+1200)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if df&4294967295 != 6 {
		goto aE
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jA
	Fn581(m, b+2128, b+1024)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(dm+-1) {
		goto aF
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	fa = float64(0)
	if base.F64_gt(e9, fa)|base.F64_lt(e9, fa) == 1 {
		goto F
	}
G:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kT
	d0 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d0
	d1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d1
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d1
	Fn1301(m, b+4480, b+832, b+816)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kX
	d2 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d2
	d3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d3
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kZ
	Fn1301(m, b+2272, b+800, b+784)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k2
	Fn1307(m, b+4480, b+768, b+752, b+736, b+720)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
aG:
	fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = fj
	ae = d4
	al = fj
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	if 1 < uint64(ae+-1) {
		goto aI
	}
	fk = float64(0)
	if base.F64_gt(al, fk)|base.F64_lt(al, fk) == 1 {
		goto H
	}
b:
	h5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if h5 != 6 {
		goto aJ
	}
	lH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lI
	Fn581(m, b+1904, b+320)
	a = m.M
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(ew+-1) {
		goto aK
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		goto I
	}
J:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cx = 72
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[2]))))
	aP = cw * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	id = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(id) <= uint32(Y) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = Y + cy
	ie = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(Y)>>4)))) = uint8(cx)
	G = Y
aM:
	Z = i + G
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	ma = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mb
	cz = b + 208
	p = *(*float64)(unsafe.Add(a, uint32(cz)))
	eB = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	eC = eB + -1
	if 3 < uint64(eC) {
		goto k
	}
	switch base.I32_wrap_i64(eC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aN
	}
	eD = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(eD) {
		goto aO
	}
	eE = eD
aP:
	ah = eE
K:
	ij = 0
	ik = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = ik + G
	*(*int32)(unsafe.Add(a, uint32(cD))) = 1
	if ah == 0 {
		goto aQ
	}
	eG = ah
aR:
	*(*int64)(unsafe.Add(a, uint32(cD+ij)+16)) = eG
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	eH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eH
	eI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eI
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(G)
	mc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	md = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eH
	me = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mc
	Fn670(m, b+4480, b+192, b+176, b+160)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
aS:
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mf
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = m4
aT:
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(eK)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = m5
	if uint32(base.I32_wrap_i64(eK)) < 3 {
		goto l
	}
	im = 0
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	if cE == im {
		goto l
	}
	if uint32(c) < uint32(cE) {
		goto aU
	}
	in = *(*int32)(unsafe.Add(a, _consts[8]))
	cF = int32(uint32(c) >> 5)
	cG = in + cF&134217472 + cF&224
	mg = *(*int64)(unsafe.Add(a, uint32(cG)))
	mh = *(*int64)(unsafe.Add(a, uint32(cG)+16))
	if mg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(mh^-1) == 0 {
		goto l
	}
aU:
	io = *(*int32)(unsafe.Add(a, _consts[7]))
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(io+int32(uint32(c)>>9)))) = uint8(ip)
l:
	iq = 0
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	cI = Fn1981(m, iq, 6)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = cI + ir
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cH + 224
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(cI)
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mj
	Fn2110(m, b+4480, b+144, 99976, 1139400)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eL
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mk
	cK = base.I32_wrap_i64(eL)
	if cK != 33 {
		goto aV
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mm
	C = b + 1824
	it = 0
	iu = m.G0
	h = iu - 48
	m.G0 = h
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	m6 = *(*float64)(unsafe.Add(a, uint32(b+128)))
	aR = cL + base.I32_trunc_sat_f64_u(m6)
	iv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if iv == it {
		goto aW
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if iw != 0 {
		goto aX
	}
aW:
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = eM
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eM
g:
	eO = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eO
	mn = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = mn
	cM = base.I32_wrap_i64(eO)
	if cM == 33 {
		goto aY
	}
	if cM != 6 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665131079630323712
L:
	m.G0 = h + 48
	mq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mr
	cN = b + 112
	cO = 7648
	cP = 8
	eP = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	if eP&-129 == 67 {
		goto a0
	}
	H = 0
h:
	bi = base.F64_convert_i32_s(H)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bi
	if base.F64_eq(bi, float64(0)) != 0 {
		goto a2
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = mx
	iB = 0
	cQ = Fn1981(m, iB, 6)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = cQ + iC
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cR))) = cH + 225
	eQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eQ
	eR = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eR
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cQ)
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eS
	my = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eQ
	Fn674(m, b+4480, b+96, b+80, b+64, 312528044)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
a2:
	iE = 3
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	aV = cS * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	iF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(iF) <= uint32(aa) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = aa + cT
	iG = *(*int32)(unsafe.Add(a, _consts[5]))
	iH = 72
	*(*uint8)(unsafe.Add(a, uint32(iG+int32(uint32(aa)>>4)))) = uint8(iH)
	w = aa
a4:
	cU = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = iJ + w
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU
	mB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mC
	cV = b + 48
	q = *(*float64)(unsafe.Add(a, uint32(cV)))
	eT = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	eU = eT + -1
	if 3 < uint64(eU) {
		goto m
	}
	switch base.I32_wrap_i64(eU) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a5
	}
	eV = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(eV) {
		goto a6
	}
	eW = eV
a7:
	ai = eW
M:
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = iN + w
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 1
	if ai == 0 {
		goto a8
	}
	eY = ai
a9:
	*(*int64)(unsafe.Add(a, uint32(cZ+iM)+16)) = eY
	mD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mE
	c0 = b + 32
	r = *(*float64)(unsafe.Add(a, uint32(c0)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	e0 = eZ + -1
	if 3 < uint64(e0) {
		goto n
	}
	switch base.I32_wrap_i64(e0) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ba
	}
	e1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(e1) {
		goto bb
	}
	e2 = e1
bc:
	aj = e2
N:
	iQ = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = iQ + w
	*(*int32)(unsafe.Add(a, uint32(c4))) = 2
	if aj == 0 {
		goto bd
	}
	e4 = aj
be:
	*(*int64)(unsafe.Add(a, uint32(c4+8)+16)) = e4
	c5 = i + w
	*(*int64)(unsafe.Add(a, uint32(c5)+32)) = -2234207627640832
	*(*int32)(unsafe.Add(a, uint32(c5))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 72
	iR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iR == 0 {
		goto bf
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mI
	aY = b + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ < 6 {
		goto O
	}
	if aZ&2147483519 == 67 {
		goto O
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m9) != 0) != 0 {
		a0 = aY
		goto bg
	}
O:
	a0 = b
bg:
	mJ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mK
o:
	m.G0 = b + 4496
	return
a:
	return
ag:
	fB = Fn2003(m, bk, 37)
	a = m.M
	c = fB
	goto ah
ak:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iX
	Fn749(m, b+4480, b+1680)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto al
am:
	if bw == 6 {
		goto bh
	}
	e5 = float64(0)
bi:
	e6 = e5
	goto as
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	x = *(*int64)(unsafe.Add(a, uint32(bx+fT)))
	if x == 0 {
		da = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = da
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = da
		goto c
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
		goto c
	}
	if x&4398046511104 != 0 {
		Fn1982(m, f+32, x)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto c
aq:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665148671816368128
	goto C
ap:
	i4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i5
	Fn1045(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	mR = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mR))
	goto C
ar:
	mS = *(*float64)(unsafe.Add(a, uint32(bz)))
	ap = base.I32_trunc_sat_f64_u(mS)
	if bA == ap {
		D = 1
		goto d
	}
	fU = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = aq + ap
	fV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fV != bB {
		goto bj
	}
	if dc == 195 {
		goto bk
	}
	fW = Fn2091(m, bA, ap, bB)
	a = m.M
	D = fW
	goto d
bj:
	D = fU
	goto d
bk:
	i8 = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	i9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	ja = *(*int64)(unsafe.Add(a, uint32(ar+4)))
	jb = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	D = base.B2i32(i8 == i9) & base.B2i32(ja == jb)
	goto d
bh:
	e5 = float64(1)
	goto bi
at:
	gu = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gu != 6 {
		goto bl
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kf
	Fn581(m, b+1792, b+1536)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(dA+-1) {
		goto bm
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	fe = float64(0)
	if base.F64_gt(fd, fe)|base.F64_lt(fd, fe) == 1 {
		goto P
	}
Q:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bR = 72
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[2]))))
	az = bQ * 12
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	gC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	if uint32(gC) <= uint32(O) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3]))) = O + bS
	gD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gD+int32(uint32(O)>>4)))) = uint8(bR)
	F = O
bo:
	P = i + F
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	kA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kB
	bT = b + 1424
	k = *(*float64)(unsafe.Add(a, uint32(bT)))
	dH = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	dI = dH + -1
	if 3 < uint64(dI) {
		goto p
	}
	switch base.I32_wrap_i64(dI) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bp
	}
	dJ = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dJ) {
		goto bq
	}
	dK = dJ
br:
	ac = dK
R:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = gI + F
	*(*int32)(unsafe.Add(a, uint32(bX))) = 1
	if ac == 0 {
		goto bs
	}
	dM = ac
bt:
	*(*int64)(unsafe.Add(a, uint32(bX+gH)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dN
	dO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dO
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dP
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(F)
	kC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dN
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kC
	Fn670(m, b+4480, b+1408, b+1392, b+1376)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
bu:
	fh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = fh
	a5 = dQ
	fi = fh
bv:
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = fi
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto q
	}
	gK = 0
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	if bY == gK {
		goto q
	}
	if uint32(c) < uint32(bY) {
		goto bw
	}
	gL = *(*int32)(unsafe.Add(a, _consts[8]))
	bZ = int32(uint32(c) >> 5)
	b0 = gL + bZ&134217472 + bZ&224
	kF = *(*int64)(unsafe.Add(a, uint32(b0)))
	kG = *(*int64)(unsafe.Add(a, uint32(b0)+16))
	if kF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(kG^-1) == 0 {
		goto q
	}
bw:
	gM = *(*int32)(unsafe.Add(a, _consts[7]))
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(gM+int32(uint32(c)>>9)))) = uint8(gN)
q:
	gO = 3
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[2]))))
	aB = b1 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	if uint32(gP) <= uint32(Q) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3]))) = Q + b2
	gQ = *(*int32)(unsafe.Add(a, _consts[5]))
	gR = 72
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(Q)>>4)))) = uint8(gR)
	u = Q
by:
	b3 = 0
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	R = gT + u
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	kH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kI
	b4 = b + 1360
	l = *(*float64)(unsafe.Add(a, uint32(b4)))
	dR = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto r
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bz
	}
	dT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dT) {
		goto bA
	}
	dU = dT
bB:
	ad = dU
S:
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = gX + u
	*(*int32)(unsafe.Add(a, uint32(b8))) = 1
	if ad == 0 {
		goto bC
	}
	dW = ad
bD:
	*(*int64)(unsafe.Add(a, uint32(b8+gW)+16)) = dW
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[13]))
	b9 = Fn1981(m, gY, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = b9 + g0
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ca))) = gZ + 226
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(b9)
	dX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dX
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kJ
	Fn2077(m, u, 1, b+1344)
	a = m.M
	dY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dY
	Fn2077(m, u, 2, b+1328)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(u)
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g1 == 0 {
		goto bE
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kN
	aD = b + 1312
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE < 6 {
		goto T
	}
	if aE&2147483519 == 67 {
		goto T
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.B2i32(aE != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m0) != 0) != 0 {
		aF = aD
		goto bF
	}
T:
	aF = b + 1296
bF:
	kO = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kP
	goto o
ax:
	if bK == 6 {
		goto bG
	}
	e8 = float64(0)
bH:
	bc = e8
	goto aD
az:
	gd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	y = *(*int64)(unsafe.Add(a, uint32(bL+gd)))
	if y == 0 {
		dh = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = dh
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = dh
		goto e
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = y
		goto e
	}
	if y&4398046511104 != 0 {
		Fn1982(m, g+32, y)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto e
aB:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto E
aA:
	jp = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jq
	Fn1045(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	mV = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(mV))
	goto E
aC:
	mW = *(*float64)(unsafe.Add(a, uint32(bN)))
	au = base.I32_trunc_sat_f64_u(mW)
	if bO == au {
		E = 1
		goto f
	}
	ge = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = av + au
	gf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gf != bP {
		goto bI
	}
	if dj == 195 {
		goto bJ
	}
	gg = Fn2091(m, bO, au, bP)
	a = m.M
	E = gg
	goto f
bI:
	E = ge
	goto f
bJ:
	jt = *(*int64)(unsafe.Add(a, uint32(aw+4)))
	ju = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[15])))
	jv = *(*int64)(unsafe.Add(a, uint32(aw+4)))
	jw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[15])))
	E = base.B2i32(jt == ju) & base.B2i32(jv == jw)
	goto f
bG:
	e8 = float64(1)
	goto bH
aE:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dt
	Fn2110(m, b+2256, b+1184, 72288, 1257696)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dw
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jY = *(*int64)(unsafe.Add(a, uint32(l4)))
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jX
	Fn1301(m, b+2208, b+1168, b+1152)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dx
	dy = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dx
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j2
	Fn1301(m, b+2192, b+1136, b+1120)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j7
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kc
	Fn1939(m, b+4480, b+1104, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dz
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kd
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ae = dz
	al = mX
	goto aH
F:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dn
	Fn2110(m, b+2288, b+992, 72288, 1139256)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dp = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dp
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dq
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jF
	Fn1301(m, b+2240, b+976, b+960)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dr
	ds = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dr
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jK
	Fn1301(m, b+2224, b+944, b+928)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	jQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jP
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jU
	Fn1939(m, b+4480, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto aG
aF:
	if dm == 0 {
		goto G
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jC
	ax = b + 1008
	a1 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if a1 != 1 {
		goto bK
	}
	fb = *(*float64)(unsafe.Add(a, uint32(ax)))
	fc = float64(0)
	L = base.F64_gt(fb, fc) | base.F64_lt(fb, fc)
s:
	if L == 0 {
		goto G
	}
	goto F
bK:
	bd = *(*float64)(unsafe.Add(a, uint32(ax)))
	if a1&-129 == 67 {
		gi = 0
		gj = *(*int32)(unsafe.Add(a, _consts[0]))
		gk = *(*int32)(unsafe.Add(a, uint32(gj+base.I32_trunc_sat_f64_u(bd))))
		L = base.B2i32(gk != gi)
		goto s
	}
	if a1 == 4 {
		L = base.F64_ne(bd, float64(0))
		goto s
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0)
	goto s
bl:
	kr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ku
	Fn2110(m, b+4480, b+1616, 74576, 1257840)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a3
	dE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dE
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a3
	kv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kv
	kx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ky
	Fn1307(m, b+4480, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dG
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kz
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	a5 = dG
	fi = mZ
	goto bv
P:
	ki = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kl
	Fn2110(m, b+4480, b+1504, 74576, 1139760)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = mY
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dB
	dC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dC
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dB
	km = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ko = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kn
	kp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kq
	Fn1307(m, b+4480, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto bu
bm:
	if dA == 0 {
		goto Q
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kh
	ay = b + 1520
	a2 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if a2 != 1 {
		goto bL
	}
	ff = *(*float64)(unsafe.Add(a, uint32(ay)))
	fg = float64(0)
	N = base.F64_gt(ff, fg) | base.F64_lt(ff, fg)
t:
	if N == 0 {
		goto Q
	}
	goto P
bL:
	be = *(*float64)(unsafe.Add(a, uint32(ay)))
	if a2&-129 == 67 {
		gv = 0
		gw = *(*int32)(unsafe.Add(a, _consts[0]))
		gx = *(*int32)(unsafe.Add(a, uint32(gw+base.I32_trunc_sat_f64_u(be))))
		N = base.B2i32(gx != gv)
		goto t
	}
	if a2 == 4 {
		N = base.F64_ne(be, float64(0))
		goto t
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(be) != 0)
	goto t
bn:
	gE = Fn2003(m, bS, bR)
	a = m.M
	F = gE
	goto bo
p:
	ac = dH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto R
bp:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto p
	}
bM:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bW = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bN:
	ac = base.I64_extend_i32_u(bW) | -2212217395085312
	goto R
bq:
	dK = 9221120237041090560
	goto br
U:
	gF = 0
	bU = Fn1981(m, gF, 4)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bU + gG
	dL = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(k, float64(0))
	if uint64(dL) < 4294967296 {
		goto bO
	}
	bV = 2
bP:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bV
	bW = bU
	goto bN
bO:
	bV = 1
	goto bP
bs:
	dM = -2243003720663040
	goto bt
bx:
	gS = Fn2003(m, b2, 72)
	a = m.M
	u = gS
	goto by
r:
	ad = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto S
bz:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
bQ:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	b7 = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bR:
	ad = base.I64_extend_i32_u(b7) | -2212217395085312
	goto S
bA:
	dU = 9221120237041090560
	goto bB
V:
	gU = 0
	b5 = Fn1981(m, gU, 4)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = b5 + gV
	dV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(l, float64(0))
	if uint64(dV) < 4294967296 {
		goto bS
	}
	b6 = 2
bT:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b6
	b7 = b5
	goto bR
bS:
	b6 = 1
	goto bT
bC:
	dW = -2243003720663040
	goto bD
bE:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kR
	goto o
H:
	m1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	j = base.I32_trunc_sat_f64_u(m1)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if cb&127 != 67 {
		goto bU
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[16]))
	if g8 != j {
		goto bV
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = g9
bV:
	ha = *(*int32)(unsafe.Add(a, _consts[18]))
	if ha != j {
		goto bW
	}
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hb
bW:
	hc = *(*int32)(unsafe.Add(a, _consts[20]))
	if hc != j {
		goto bX
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = hd
bX:
	he = *(*int32)(unsafe.Add(a, _consts[22]))
	if he != j {
		goto bY
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = hf
bY:
	hg = *(*int32)(unsafe.Add(a, _consts[24]))
	if hg != j {
		goto bZ
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = hh
bZ:
	hi = *(*int32)(unsafe.Add(a, _consts[26]))
	if hi != j {
		goto b0
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = hj
b0:
	hk = *(*int32)(unsafe.Add(a, _consts[28]))
	if hk != j {
		goto b1
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = hl
b1:
	hm = *(*int32)(unsafe.Add(a, _consts[30]))
	if hm != j {
		goto u
	}
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = hn
u:
	bg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	d5 = base.I64_extend_i32_u(T)
	if d5&127 != 67 {
		goto W
	}
	s = base.I32_trunc_sat_f64_u(bg)
	ho = *(*int32)(unsafe.Add(a, _consts[16]))
	if ho != s {
		goto b2
	}
	hp = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = hp
b2:
	hq = *(*int32)(unsafe.Add(a, _consts[18]))
	if hq != s {
		goto b3
	}
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = hr
b3:
	hs = *(*int32)(unsafe.Add(a, _consts[20]))
	if hs != s {
		goto b4
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ht
b4:
	hu = *(*int32)(unsafe.Add(a, _consts[22]))
	if hu != s {
		goto b5
	}
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = hv
b5:
	hw = *(*int32)(unsafe.Add(a, _consts[24]))
	if hw != s {
		goto b6
	}
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = hx
b6:
	hy = *(*int32)(unsafe.Add(a, _consts[26]))
	if hy != s {
		goto b7
	}
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = hz
b7:
	hA = *(*int32)(unsafe.Add(a, _consts[28]))
	if hA != s {
		goto b8
	}
	hB = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = hB
b8:
	hC = *(*int32)(unsafe.Add(a, _consts[30]))
	if hC != s {
		goto W
	}
	hD = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = hD
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = bg
	if uint32(T) < 6 {
		goto v
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0)&base.B2i32(T == 7) != 0 {
		goto v
	}
	if T|128 == 195 {
		goto v
	}
	d6 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d7
	la = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d7
	Fn660(m, b+4480, b+528, b+512)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ld
b9:
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d8
	d9 = 4679982732942508032
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lh
	Fn897(m, b+2304, b+496, b+480)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
ca:
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fn
	aL = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aL)
	if uint32(aL) < 3 {
		aM = aL
		am = fn
		goto cb
	}
	hX = 0
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	if cq == hX {
		goto X
	}
	if uint32(c) < uint32(cq) {
		goto cc
	}
	hY = *(*int32)(unsafe.Add(a, _consts[8]))
	cr = int32(uint32(c) >> 5)
	cs = hY + cr&134217472 + cr&224
	lx = *(*int64)(unsafe.Add(a, uint32(cs)))
	ly = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if lx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ly^-1) == 0 {
		goto X
	}
cc:
	hZ = *(*int32)(unsafe.Add(a, _consts[7]))
	h0 = 1
	*(*uint8)(unsafe.Add(a, uint32(hZ+int32(uint32(c)>>9)))) = uint8(h0)
X:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	m3 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	aM = h1
	am = m3
cb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.I64_extend_i32_u(aM) & 255
	aN = aM & 255
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	et = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if et != 1 {
		goto cd
	}
	W = base.B2i32(aN == 1) & base.F64_eq(fo, am)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_s(W)
	if W == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(cu)
	cv = i + cu
	*(*float64)(unsafe.Add(a, uint32(cv)+2600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+2608)) = uint8(h3)
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eu
	ev = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ev
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lE
	Fn1301(m, l5, b+432, b+416)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lG
	goto b
aI:
	if ae == 0 {
		goto b
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k9
	aG = b + 704
	a6 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if a6 != 1 {
		goto ce
	}
	fl = *(*float64)(unsafe.Add(a, uint32(aG)))
	fm = float64(0)
	S = base.F64_gt(fl, fm) | base.F64_lt(fl, fm)
w:
	if S == 0 {
		goto b
	}
	goto H
ce:
	bf = *(*float64)(unsafe.Add(a, uint32(aG)))
	if a6&-129 == 67 {
		g5 = 0
		g6 = *(*int32)(unsafe.Add(a, _consts[0]))
		g7 = *(*int32)(unsafe.Add(a, uint32(g6+base.I32_trunc_sat_f64_u(bf))))
		S = base.B2i32(g7 != g5)
		goto w
	}
	if a6 == 4 {
		S = base.F64_ne(bf, float64(0))
		goto w
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0)
	goto w
cf:
	hG = 3
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[2]))))
	aH = cc * 12
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	hH = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	if uint32(hH) <= uint32(U) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3]))) = U + cd
	hI = *(*int32)(unsafe.Add(a, _consts[5]))
	hJ = 72
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(U)>>4)))) = uint8(hJ)
	v = U
ch:
	ce = 0
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	V = hL + v
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	li = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lj
	cf = b + 688
	n = *(*float64)(unsafe.Add(a, uint32(cf)))
	ea = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	eb = ea + -1
	if 3 < uint64(eb) {
		goto x
	}
	switch base.I32_wrap_i64(eb) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto ci
	}
	ec = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ec) {
		goto cj
	}
	ed = ec
ck:
	af = ed
Z:
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = hP + v
	*(*int32)(unsafe.Add(a, uint32(cj))) = 1
	if af == 0 {
		goto cl
	}
	ef = af
cm:
	*(*int64)(unsafe.Add(a, uint32(cj+hO)+16)) = ef
	ck = i + v
	*(*int32)(unsafe.Add(a, uint32(ck))) = 2
	*(*int64)(unsafe.Add(a, uint32(ck)+24)) = -2190227162529792
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ll
	cl = b + 672
	o = *(*float64)(unsafe.Add(a, uint32(cl)))
	eg = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	eh = eg + -1
	if 3 < uint64(eh) {
		goto y
	}
	switch base.I32_wrap_i64(eh) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cn
	}
	ei = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ei) {
		goto co
	}
	ej = ei
cp:
	ag = ej
aa:
	hS = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = hS + v
	*(*int32)(unsafe.Add(a, uint32(cp))) = 3
	if ag == 0 {
		goto cq
	}
	el = ag
cr:
	*(*int64)(unsafe.Add(a, uint32(cp+16)+16)) = el
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(v)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = em
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lm
	Fn846(m, b+4480, b+656, b+640, b+624)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	Fn91(m, b+2256, b+608, float64(0))
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if aK < 6 {
		goto z
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.B2i32(aK == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m2) == 0) != 0 {
		goto z
	}
	if aK|128 == 195 {
		goto z
	}
	ep = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ep
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eq
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	Fn660(m, b+4480, b+592, b+576)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lq
cs:
	er = 4681611109663244288
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = er
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = es
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	Fn897(m, b+4480, b+560, b+544)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lw
	goto ca
bU:
	if cb != 0 {
		goto u
	}
	if j == 0 {
		goto cf
	}
	goto u
v:
	le = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lf
	goto b9
cg:
	hK = Fn2003(m, cd, 72)
	a = m.M
	v = hK
	goto ch
x:
	af = ea<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto Z
ci:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto x
	}
ct:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cu:
	af = base.I64_extend_i32_u(ci) | -2212217395085312
	goto Z
cj:
	ed = 9221120237041090560
	goto ck
ab:
	hM = 0
	cg = Fn1981(m, hM, 4)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = cg + hN
	ee = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(n, float64(0))
	if uint64(ee) < 4294967296 {
		goto cv
	}
	ch = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ch
	ci = cg
	goto cu
cv:
	ch = 1
	goto cw
cl:
	ef = -2243003720663040
	goto cm
y:
	ag = eg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto aa
cn:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto y
	}
cx:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	co = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cy:
	ag = base.I64_extend_i32_u(co) | -2212217395085312
	goto aa
co:
	ej = 9221120237041090560
	goto cp
ac:
	hQ = 0
	cm = Fn1981(m, hQ, 4)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cm + hR
	ek = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(o, float64(0))
	if uint64(ek) < 4294967296 {
		goto cz
	}
	cn = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cn
	co = cm
	goto cy
cz:
	cn = 1
	goto cA
cq:
	el = -2243003720663040
	goto cr
z:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ls
	goto cs
cd:
	ct = base.I32_wrap_i64(et)
	if ct&-129 != 67 {
		goto cB
	}
	if aN&127 == 67 {
		lz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = lz
		lA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = lA
		lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = lB
		lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = lC
		h2 = Fn2093(m, b+464, b+448)
		a = m.M
		W = h2
		goto Y
	}
cB:
	if ct != aN {
		*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
		goto b
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(fo) == base.I32_trunc_sat_f64_u(am))
	goto Y
aJ:
	lT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lW
	Fn2110(m, b+4480, b+400, 74576, 1257768)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ba
	ez = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ez
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	lX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lX
	lZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l7
	Fn1307(m, b+4480, b+384, b+368, b+352, b+336)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = l9
	goto aT
I:
	lL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lO
	Fn2110(m, b+4480, b+288, 74576, 1139328)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a8
	ex = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ex
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lP
	lR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lS
	Fn1307(m, b+4480, b+272, b+256, b+240, b+224)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto aS
aK:
	if ew == 0 {
		goto J
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lK
	aO = b + 304
	a7 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if a7 != 1 {
		goto cC
	}
	fr = *(*float64)(unsafe.Add(a, uint32(aO)))
	fs = float64(0)
	X = base.F64_gt(fr, fs) | base.F64_lt(fr, fs)
A:
	if X == 0 {
		goto J
	}
	goto I
cC:
	bh = *(*float64)(unsafe.Add(a, uint32(aO)))
	if a7&-129 == 67 {
		h6 = 0
		h7 = *(*int32)(unsafe.Add(a, _consts[0]))
		h8 = *(*int32)(unsafe.Add(a, uint32(h7+base.I32_trunc_sat_f64_u(bh))))
		X = base.B2i32(h8 != h6)
		goto A
	}
	if a7 == 4 {
		X = base.F64_ne(bh, float64(0))
		goto A
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0)
	goto A
aL:
	ig = Fn2003(m, cy, cx)
	a = m.M
	G = ig
	goto aM
k:
	ah = eB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto K
aN:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cD
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cD:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	cC = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cE:
	ah = base.I64_extend_i32_u(cC) | -2212217395085312
	goto K
aO:
	eE = 9221120237041090560
	goto aP
ad:
	ih = 0
	cA = Fn1981(m, ih, 4)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = cA + ii
	eF = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(p, float64(0))
	if uint64(eF) < 4294967296 {
		goto cF
	}
	cB = 2
cG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cB
	cC = cA
	goto cE
cF:
	cB = 1
	goto cG
aQ:
	eG = -2243003720663040
	goto aR
aV:
	if cK == 6 {
		goto cH
	}
	ft = float64(0)
cI:
	bi = ft
	goto a1
aX:
	ix = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	z = *(*int64)(unsafe.Add(a, uint32(cL+ix)))
	if z == 0 {
		eN = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = eN
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = eN
		goto g
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = z
		goto g
	}
	if z&4398046511104 != 0 {
		Fn1982(m, h+32, z)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto g
aZ:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665148671816368128
	goto L
aY:
	mo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = mp
	Fn1045(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	m7 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m7))
	goto L
a0:
	m8 = *(*float64)(unsafe.Add(a, uint32(cN)))
	aS = base.I32_trunc_sat_f64_u(m8)
	if cO == aS {
		H = 1
		goto h
	}
	iy = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = aT + aS
	iz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if iz != cP {
		goto cJ
	}
	if eP == 195 {
		goto cK
	}
	iA = Fn2091(m, cO, aS, cP)
	a = m.M
	H = iA
	goto h
cJ:
	H = iy
	goto h
cK:
	ms = *(*int64)(unsafe.Add(a, uint32(aU+4)))
	mt = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	mu = *(*int64)(unsafe.Add(a, uint32(aU+4)))
	mv = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	H = base.B2i32(ms == mt) & base.B2i32(mu == mv)
	goto h
cH:
	ft = float64(1)
	goto cI
a3:
	iI = Fn2003(m, cT, 72)
	a = m.M
	w = iI
	goto a4
m:
	ai = eT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto M
a5:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cL
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
cL:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cM:
	ai = base.I64_extend_i32_u(cY) | -2212217395085312
	goto M
a6:
	eW = 9221120237041090560
	goto a7
ae:
	iK = 0
	cW = Fn1981(m, iK, 4)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = cW + iL
	eX = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(q, float64(0))
	if uint64(eX) < 4294967296 {
		goto cN
	}
	cX = 2
cO:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cX
	cY = cW
	goto cM
cN:
	cX = 1
	goto cO
a8:
	eY = -2243003720663040
	goto a9
n:
	aj = eZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto N
ba:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cP
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
cP:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	c3 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cQ:
	aj = base.I64_extend_i32_u(c3) | -2212217395085312
	goto N
bb:
	e2 = 9221120237041090560
	goto bc
af:
	iO = 0
	c1 = Fn1981(m, iO, 4)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = c1 + iP
	e3 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(r, float64(0))
	if uint64(e3) < 4294967296 {
		goto cR
	}
	c2 = 2
cS:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c2
	c3 = c1
	goto cQ
cR:
	c2 = 1
	goto cS
bd:
	e4 = -2243003720663040
	goto be
bf:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mM
	goto o
}
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	a := m.M
	var fy, b, fz, fA, fB, bp, c, g, fC, D, aA, fD, bq, br, bs, fE int32
	var fF, bt, fG, bu, bv, fH, fI, fJ, bw, E, fK, F, aB, fL, bx, by int32
	var bz, fM, fN, bA, h, fO, G, aC, fP, bB, bC, bD, bE, fQ, bF, fR int32
	var bG, bH, fS, fT, fU, bI, i, fV, H, aD, fW, bJ, bK, bL, bM, fX int32
	var bN, fY, bO, bP, fZ, f0, f1, bQ, j, f2, I, aE, f3, bR, bS, bT int32
	var bU, f4, bV, f5, bW, bX, f6, f7, f8, bY, bZ, b0, d, f9, J, aF int32
	var ga, b1, b2, b3, b4, gb, b5, gc, b6, b7, gd, ge, gf, b8, K, gg int32
	var L, aG, gh, b9, ca, cb, gi, gj, cc, k, gk, N, aH, gl, cd, ce int32
	var cf, gm, gn, cg, gp, ch, ci, gq, gr, gs, cj, O, gt, P, aI, gu int32
	var ck, cl, cm, gv, gw, cn, Q, gx, R, aJ, gy, co, cp, cq, gz, gA int32
	var gB, S, aK, gC, cr, cs, ct, gD, gE, gF, T, aL, gG, cu, cv, cw int32
	var cx, gH, cy, gI, cz, cA, gJ, gK, gL, cB, l, gM, U, aM, gN, cC int32
	var cD, cE, gO, gP, cF, gQ, cG, cH, gR, gS, gT, gU, V, aN, gV, cI int32
	var cJ, cK, gW, gX, cL, gY, cM, cN, gZ, g0, g1, cO, W, g2, X, aO int32
	var g3, cP, cQ, cR, g4, g5, cS, n, g6, Y, aP, g7, cT, cU, cV, cW int32
	var g8, cX, g9, cY, cZ, ha, hb, hc, c0, c1, c2, aQ, Z, hd, he, hf int32
	var hg, t, hh, c3, aa, c4, c5, hi, ab, aR, hj, c6, c7, c8, hk, hl int32
	var c9, hm, da, db, hn, ho, hp, dc, o, hq, ac, aS, hr, dd, de, df int32
	var hs, ht, dg, hu, dh, di, hv, hw, hx, dj, dk, dl, aT, ad, hy, hz int32
	var hA, hB, u, hC, dm, ae, dn, do, hD, af, aU, hE, dp, dq, dr, hF int32
	var hG, ds, hH, dt, du, hI, hJ, hK, dv, dw, dx, aV, ag, hL, hM, hN int32
	var hO, v, hP, dy, ah, dz, dA, hQ, ai, aW, hR, dB, dC, dD, hS, hT int32
	var dE, hU, dF, dG, hV, hW, hX, dH, dI, dJ, aX, aj, hY, hZ, h0, h1 int32
	var w, h2, dK, ak, dL, dM, h3, al, aY, h4, dN, dO, dP, h5, h6, dQ int32
	var h7, dR, dS, h8, h9, ia, dT, p, ib, am, aZ, ic, dU, dV, dW, id int32
	var ie, dX, ig, dY, dZ, ih, ii, ij, ik, an, a0, il, d0, d1, d2, im int32
	var in, d3, io, d4, d5, ip, iq, ir, d6, is, ao, a1, it, d7, d8, d9 int32
	var ea, iu, eb, iv, ec, ed, iw, ix, iy, ee, a2, iz, ap, a3, iA, ef int32
	var eg, eh, ei, iB, ej, iC, ek, el, iD, iE, iF, em, a4, iG, aq, a5 int32
	var iH, en, eo, ep, eq, iI, er, iJ, es, et, iK, iL, iM, eu, iN, ar int32
	var a6, iO, ev, ew, ex, ey, iP, ez, iQ, eA, eB, iR, iS, iT, eC, a7 int32
	var iU, as, a8, iV, eD, eE, eF, eG, iW, eH, iX, eI, eJ, iY, iZ, i0 int32
	var eK, a9, i1, at, ba, i2, eL, eM, eN, eO, i3, eP, i4, eQ, eR, i5 int32
	var i6, i7, eS, q, i8, au, bb, i9, eT, eU, eV, ja, jb, eW, jc, eX int32
	var eY, jd, je, jf, eZ, e0, r, jg, av, bc, jh, e1, e2, e3, e4, ji int32
	var e5, jj, e6, e7, jk, jl, jm, jn, jo, jp int32
	var e8, e9, s, fa, e, fb, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int64
	var jA, jB, jC, fc, jD, jE, jF, jG, jH, jI, jJ, fd, jK, jL, jM, jN int64
	var jO, jP, jQ, fe, jR, jS, jT, jU, jV, jW, ff, aw, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, j6, j7, fg, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, bd, kt, ku int64
	var kv, kw, kx, ky, kz, fh, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, fi, kT, kU, kV, kW, kX, kY int64
	var kZ, k0, k1, k2, k3, k4, fj, k5, k6, k7, k8, k9, la, lb, lc, ld int64
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int64
	var fk, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, be, lH int64
	var x, lI, lJ, lK, lL, lM, lN, bf, lO, y, lP, lQ, lR, lS, lT, lU int64
	var bg, lV, z, lW, lX, lY, lZ, ma, mb, bh, mc, A, md, me, mf, mg int64
	var mh, mi, bi, mj, B, mk, ml, mm, mn, mo, mp, bj, mq, C, mr, ms int64
	var mt, mu, mv, mw, bk, fl, mx, my, mz, mA, mB, mC, mD, fm, ax, mE int64
	var mF, mG, mH, mI, mJ, mK, mL, fn int64
	var mM, mN, mO, mP, mQ, mR, mS, mT, fo, f, bl, mU, mV, mW, mX, mY float64
	var mZ, m0, m1, m2, fp, m3, fq, fr, fs, m4, bm, m5, ay, m6, ft, m7 float64
	var fu, bn, m8, az, m9, fv, na, fw, nb, fx, bo float64
	fy = m.G0
	b = fy - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto A
	}
	fz = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fz-(b+1120)) < 131073 {
		goto A
	}
	Fn474(m, b+1120)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
A:
	e8 = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e8
	e9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e9
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	fa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = s
	Fn1134(m, b+1104, b+1024, b+1008, b+992)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fb
	bp = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	mM = *(*float64)(unsafe.Add(a, uint32(l3)))
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jq == fb {
		goto an
	}
	g = bp
ao:
	if g == 0 {
		D = bp
		goto ap
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	D = fC
ap:
	if D == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[32])))
	if int32(uint32(aA)>>16) != D {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	bq = c + fD
	br = aA & 65535
	bs = br << 3
	*(*int64)(unsafe.Add(a, uint32(bq+bs+aA&65528)+8)) = 0
	fE = 7
	*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))) = uint8(fE)
	fF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	if bt == fF {
		goto o
	}
	if uint32(g) < uint32(bt) {
		goto aq
	}
	fG = *(*int32)(unsafe.Add(a, _consts[8]))
	bu = int32(uint32(g) >> 5)
	bv = fG + bu&134217472 + bu&224
	jr = *(*int64)(unsafe.Add(a, uint32(bv)))
	js = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if jr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(js^-1) == 0 {
		goto o
	}
aq:
	fH = *(*int32)(unsafe.Add(a, _consts[7]))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(g)>>9)))) = uint8(fI)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	bw = 0
	mN = *(*float64)(unsafe.Add(a, uint32(l3)))
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jx == 7 {
		goto ar
	}
	E = bw
as:
	if E == 0 {
		F = bw
		goto at
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = fK
at:
	if F == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[33])))
	if int32(uint32(aB)>>16) != F {
		goto C
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bx = c + fL
	by = aB & 65535
	bz = by << 3
	*(*int64)(unsafe.Add(a, uint32(bx+bz+aB&65528)+8)) = 0
	fM = 2
	*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))) = uint8(fM)
au:
	bA = 0
	mO = *(*float64)(unsafe.Add(a, uint32(l3)))
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jC == 7 {
		goto av
	}
	h = bA
aw:
	if h == 0 {
		G = bA
		goto ax
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	G = fO
ax:
	if G == 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[34])))
	if int32(uint32(aC)>>16) != G {
		goto D
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bB = c + fP
	bC = aC & 65535
	bD = 3
	bE = bC << (uint(bD) % 32)
	mP = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bB+bE+aC&65528)+8)) = mP
	*(*uint8)(unsafe.Add(a, uint32(bB+bC+bE&524224))) = uint8(fc)
	if uint32(base.I32_wrap_i64(fc)) < uint32(bD) {
		goto b
	}
	fQ = 0
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	if bF == fQ {
		goto b
	}
	if uint32(h) < uint32(bF) {
		goto ay
	}
	fR = *(*int32)(unsafe.Add(a, _consts[8]))
	bG = int32(uint32(h) >> 5)
	bH = fR + bG&134217472 + bG&224
	jD = *(*int64)(unsafe.Add(a, uint32(bH)))
	jE = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if jD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(jE^-1) == 0 {
		goto b
	}
ay:
	fS = *(*int32)(unsafe.Add(a, _consts[7]))
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(h)>>9)))) = uint8(fT)
b:
	bI = 0
	mQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jJ == 7 {
		goto az
	}
	i = bI
aA:
	if i == 0 {
		H = bI
		goto aB
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	H = fV
aB:
	if H == 0 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[35])))
	if int32(uint32(aD)>>16) != H {
		goto E
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bJ = c + fW
	bK = aD & 65535
	bL = 3
	bM = bK << (uint(bL) % 32)
	mR = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(bJ+bM+aD&65528)+8)) = mR
	*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bM&524224))) = uint8(fd)
	if uint32(base.I32_wrap_i64(fd)) < uint32(bL) {
		goto c
	}
	fX = 0
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	if bN == fX {
		goto c
	}
	if uint32(i) < uint32(bN) {
		goto aC
	}
	fY = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = int32(uint32(i) >> 5)
	bP = fY + bO&134217472 + bO&224
	jK = *(*int64)(unsafe.Add(a, uint32(bP)))
	jL = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if jK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(jL^-1) == 0 {
		goto c
	}
aC:
	fZ = *(*int32)(unsafe.Add(a, _consts[7]))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(i)>>9)))) = uint8(f0)
c:
	bQ = 0
	mS = *(*float64)(unsafe.Add(a, uint32(l3)))
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jQ == 7 {
		goto aD
	}
	j = bQ
aE:
	if j == 0 {
		I = bQ
		goto aF
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	I = f2
aF:
	if I == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[36])))
	if int32(uint32(aE)>>16) != I {
		goto F
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bR = c + f3
	bS = aE & 65535
	bT = 3
	bU = bS << (uint(bT) % 32)
	mT = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(bR+bU+aE&65528)+8)) = mT
	*(*uint8)(unsafe.Add(a, uint32(bR+bS+bU&524224))) = uint8(fe)
	if uint32(base.I32_wrap_i64(fe)) < uint32(bT) {
		goto d
	}
	f4 = 0
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	if bV == f4 {
		goto d
	}
	if uint32(j) < uint32(bV) {
		goto aG
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[8]))
	bW = int32(uint32(j) >> 5)
	bX = f5 + bW&134217472 + bW&224
	jR = *(*int64)(unsafe.Add(a, uint32(bX)))
	jS = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if jR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(jS^-1) == 0 {
		goto d
	}
aG:
	f6 = *(*int32)(unsafe.Add(a, _consts[7]))
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(j)>>9)))) = uint8(f7)
d:
	fo = *(*float64)(unsafe.Add(a, uint32(l7)))
	ff = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	bY = base.I32_wrap_i64(ff) | base.I32_trunc_sat_f64_u(fo)
	if bY != 0 {
		goto aH
	}
	aw = 1
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aw
	if bY != 0 {
		goto aJ
	}
	bl = float64(12800)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	bZ = 0
	b0 = base.I32_trunc_sat_f64_u(f)
	if e == 7 {
		goto aL
	}
	d = bZ
aM:
	if d == 0 {
		J = bZ
		goto aN
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	J = f9
aN:
	if J == 0 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[37])))
	if int32(uint32(aF)>>16) != J {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b1 = c + ga
	b2 = aF & 65535
	b3 = 3
	b4 = b2 << (uint(b3) % 32)
	*(*float64)(unsafe.Add(a, uint32(b1+b4+aF&65528)+8)) = bl
	*(*uint8)(unsafe.Add(a, uint32(b1+b2+b4&524224))) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < uint32(b3) {
		goto e
	}
	gb = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b5 == gb {
		goto e
	}
	if uint32(d) < uint32(b5) {
		goto aO
	}
	gc = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = int32(uint32(d) >> 5)
	b7 = gc + b6&134217472 + b6&224
	jX = *(*int64)(unsafe.Add(a, uint32(b7)))
	jY = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if jX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jY^-1) == 0 {
		goto e
	}
aO:
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(d)>>9)))) = uint8(ge)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4621819117588971520
	b8 = 0
	mU = *(*float64)(unsafe.Add(a, uint32(l3)))
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j3 == 7 {
		goto aP
	}
	K = b8
aQ:
	if K == 0 {
		L = b8
		goto aR
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = gg
aR:
	if L == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[38])))
	if int32(uint32(aG)>>16) != L {
		goto H
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	b9 = c + gh
	ca = aG & 65535
	cb = ca << 3
	*(*int64)(unsafe.Add(a, uint32(b9+cb+aG&65528)+8)) = 4621819117588971520
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))) = uint8(gi)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fg
	cc = 0
	mV = *(*float64)(unsafe.Add(a, uint32(l3)))
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j8 == fg {
		goto aT
	}
	k = cc
aU:
	if k == 0 {
		N = cc
		goto aV
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	N = gk
aV:
	if N == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[39])))
	if int32(uint32(aH)>>16) != N {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	cd = c + gl
	ce = aH & 65535
	cf = ce << 3
	*(*int64)(unsafe.Add(a, uint32(cd+cf+aH&65528)+8)) = 0
	gm = 7
	*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))) = uint8(gm)
	gn = 0
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	if cg == gn {
		goto p
	}
	if uint32(k) < uint32(cg) {
		goto aW
	}
	gp = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = int32(uint32(k) >> 5)
	ci = gp + ch&134217472 + ch&224
	j9 = *(*int64)(unsafe.Add(a, uint32(ci)))
	ka = *(*int64)(unsafe.Add(a, uint32(ci)+16))
	if j9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(ka^-1) == 0 {
		goto p
	}
aW:
	gq = *(*int32)(unsafe.Add(a, _consts[7]))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(k)>>9)))) = uint8(gr)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	cj = 0
	mW = *(*float64)(unsafe.Add(a, uint32(l3)))
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kf == 7 {
		goto aX
	}
	O = cj
aY:
	if O == 0 {
		P = cj
		goto aZ
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = gt
aZ:
	if P == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[40])))
	if int32(uint32(aI)>>16) != P {
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	ck = c + gu
	cl = aI & 65535
	cm = cl << 3
	*(*int64)(unsafe.Add(a, uint32(ck+cm+aI&65528)+8)) = 0
	gv = 2
	*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))) = uint8(gv)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	cn = 0
	mX = *(*float64)(unsafe.Add(a, uint32(l3)))
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kk == 7 {
		goto a1
	}
	Q = cn
a2:
	if Q == 0 {
		R = cn
		goto a3
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gx
a3:
	if R == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[41])))
	if int32(uint32(aJ)>>16) != R {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	co = c + gy
	cp = aJ & 65535
	cq = cp << 3
	*(*int64)(unsafe.Add(a, uint32(co+cq+aJ&65528)+8)) = 0
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))) = uint8(gz)
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	if d != 0 {
		goto a5
	}
	S = 0
a6:
	if S == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[42])))
	if int32(uint32(aK)>>16) != S {
		goto L
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cr = c + gC
	cs = aK & 65535
	ct = cs << 3
	*(*int64)(unsafe.Add(a, uint32(cr+ct+aK&65528)+8)) = 0
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+cs+ct&524224))) = uint8(gD)
a7:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bd
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = f
	if d != 0 {
		goto a8
	}
	T = 0
a9:
	if T == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[43])))
	if int32(uint32(aL)>>16) != T {
		goto M
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cu = c + gG
	cv = aL & 65535
	cw = 3
	cx = cv << (uint(cw) % 32)
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(cu+cx+aL&65528)+8)) = mY
	*(*uint8)(unsafe.Add(a, uint32(cu+cv+cx&524224))) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < uint32(cw) {
		goto f
	}
	gH = 0
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	if cy == gH {
		goto f
	}
	if uint32(d) < uint32(cy) {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, _consts[8]))
	cz = int32(uint32(d) >> 5)
	cA = gI + cz&134217472 + cz&224
	ku = *(*int64)(unsafe.Add(a, uint32(cA)))
	kv = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if ku&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kv^-1) == 0 {
		goto f
	}
ba:
	gJ = *(*int32)(unsafe.Add(a, _consts[7]))
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(d)>>9)))) = uint8(gK)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fh = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fh
	cB = 0
	mZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kA == fh {
		goto bb
	}
	l = cB
bc:
	if l == 0 {
		U = cB
		goto bd
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	U = gM
bd:
	if U == 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[44])))
	if int32(uint32(aM)>>16) != U {
		goto N
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	cC = c + gN
	cD = aM & 65535
	cE = cD << 3
	*(*int64)(unsafe.Add(a, uint32(cC+cE+aM&65528)+8)) = 0
	gO = 7
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))) = uint8(gO)
	gP = 0
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	if cF == gP {
		goto q
	}
	if uint32(l) < uint32(cF) {
		goto be
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[8]))
	cG = int32(uint32(l) >> 5)
	cH = gQ + cG&134217472 + cG&224
	kB = *(*int64)(unsafe.Add(a, uint32(cH)))
	kC = *(*int64)(unsafe.Add(a, uint32(cH)+16))
	if kB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(kC^-1) == 0 {
		goto q
	}
be:
	gR = *(*int32)(unsafe.Add(a, _consts[7]))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(l)>>9)))) = uint8(gS)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	if d != 0 {
		goto bf
	}
	V = 0
bg:
	if V == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[45])))
	if int32(uint32(aN)>>16) != V {
		goto O
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cI = c + gV
	cJ = aN & 65535
	cK = cJ << 3
	*(*int64)(unsafe.Add(a, uint32(cI+cK+aN&65528)+8)) = 0
	gW = 7
	*(*uint8)(unsafe.Add(a, uint32(cI+cJ+cK&524224))) = uint8(gW)
	gX = 0
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	if cL == gX {
		goto r
	}
	if uint32(d) < uint32(cL) {
		goto bh
	}
	gY = *(*int32)(unsafe.Add(a, _consts[8]))
	cM = int32(uint32(d) >> 5)
	cN = gY + cM&134217472 + cM&224
	kH = *(*int64)(unsafe.Add(a, uint32(cN)))
	kI = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if kH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kI^-1) == 0 {
		goto r
	}
bh:
	gZ = *(*int32)(unsafe.Add(a, _consts[7]))
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(d)>>9)))) = uint8(g0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	cO = 0
	m0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kN == 7 {
		goto bi
	}
	W = cO
bj:
	if W == 0 {
		X = cO
		goto bk
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = g2
bk:
	if X == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[46])))
	if int32(uint32(aO)>>16) != X {
		goto P
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cP = c + g3
	cQ = aO & 65535
	cR = cQ << 3
	*(*int64)(unsafe.Add(a, uint32(cP+cR+aO&65528)+8)) = 0
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cP+cQ+cR&524224))) = uint8(g4)
bl:
	cS = 0
	m1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kS == 7 {
		goto bm
	}
	n = cS
bn:
	if n == 0 {
		Y = cS
		goto bo
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	Y = g6
bo:
	if Y == 0 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[47])))
	if int32(uint32(aP)>>16) != Y {
		goto Q
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	g7 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	cT = c + g7
	cU = aP & 65535
	cV = 3
	cW = cU << (uint(cV) % 32)
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(cT+cW+aP&65528)+8)) = m2
	*(*uint8)(unsafe.Add(a, uint32(cT+cU+cW&524224))) = uint8(fi)
	if uint32(base.I32_wrap_i64(fi)) < uint32(cV) {
		goto g
	}
	g8 = 0
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	if cX == g8 {
		goto g
	}
	if uint32(n) < uint32(cX) {
		goto bp
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[8]))
	cY = int32(uint32(n) >> 5)
	cZ = g9 + cY&134217472 + cY&224
	kT = *(*int64)(unsafe.Add(a, uint32(cZ)))
	kU = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if kT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(kU^-1) == 0 {
		goto g
	}
bp:
	ha = *(*int32)(unsafe.Add(a, _consts[7]))
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(ha+int32(uint32(n)>>9)))) = uint8(hb)
g:
	c0 = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[2]))))
	aQ = c1 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	hd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if uint32(hd) <= uint32(Z) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3]))) = Z + c2
	he = *(*int32)(unsafe.Add(a, _consts[5]))
	hf = 72
	*(*uint8)(unsafe.Add(a, uint32(he+int32(uint32(Z)>>4)))) = uint8(hf)
	t = Z
br:
	hh = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = c3 + t
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 4
	c4 = t + 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	base.MemoryFill(m, c3+c4, int32(0), int32(32))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c+t))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 72
	fp = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fp
	if d == c5 {
		ab = c0
		goto bs
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ab = hi
bs:
	if ab == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[49])))
	if int32(uint32(aR)>>16) != ab {
		goto R
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	c6 = c + hj
	c7 = aR & 65535
	c8 = c7 << 3
	*(*float64)(unsafe.Add(a, uint32(c6+c8+aR&65528)+8)) = fp
	hk = 72
	*(*uint8)(unsafe.Add(a, uint32(c6+c7+c8&524224))) = uint8(hk)
	hl = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c9 == hl {
		goto s
	}
	if uint32(d) < uint32(c9) {
		goto bt
	}
	hm = *(*int32)(unsafe.Add(a, _consts[8]))
	da = int32(uint32(d) >> 5)
	db = hm + da&134217472 + da&224
	kZ = *(*int64)(unsafe.Add(a, uint32(db)))
	k0 = *(*int64)(unsafe.Add(a, uint32(db)+16))
	if kZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(k0^-1) == 0 {
		goto s
	}
bt:
	hn = *(*int32)(unsafe.Add(a, _consts[7]))
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(d)>>9)))) = uint8(ho)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fj
	dc = 0
	m3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k5 == fj {
		goto bu
	}
	o = dc
bv:
	if o == 0 {
		ac = dc
		goto bw
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	ac = hq
bw:
	if ac == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[50])))
	if int32(uint32(aS)>>16) != ac {
		goto S
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	dd = c + hr
	de = aS & 65535
	df = de << 3
	*(*int64)(unsafe.Add(a, uint32(dd+df+aS&65528)+8)) = 0
	hs = 7
	*(*uint8)(unsafe.Add(a, uint32(dd+de+df&524224))) = uint8(hs)
	ht = 0
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	if dg == ht {
		goto t
	}
	if uint32(o) < uint32(dg) {
		goto bx
	}
	hu = *(*int32)(unsafe.Add(a, _consts[8]))
	dh = int32(uint32(o) >> 5)
	di = hu + dh&134217472 + dh&224
	k6 = *(*int64)(unsafe.Add(a, uint32(di)))
	k7 = *(*int64)(unsafe.Add(a, uint32(di)+16))
	if k6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(k7^-1) == 0 {
		goto t
	}
bx:
	hv = *(*int32)(unsafe.Add(a, _consts[7]))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(o)>>9)))) = uint8(hw)
t:
	dj = 0
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[2]))))
	aT = dk * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	hy = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if uint32(hy) <= uint32(ad) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3]))) = ad + dl
	hz = *(*int32)(unsafe.Add(a, _consts[5]))
	hA = 72
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(ad)>>4)))) = uint8(hA)
	u = ad
bz:
	hC = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = dm + u
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 4
	dn = u + 16
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(ae))) = dj
	base.MemoryFill(m, dm+dn, int32(0), int32(32))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c+u))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 72
	fq = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fq
	if d == do {
		af = dj
		goto bA
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	af = hD
bA:
	if af == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[51])))
	if int32(uint32(aU)>>16) != af {
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	dp = c + hE
	dq = aU & 65535
	dr = dq << 3
	*(*float64)(unsafe.Add(a, uint32(dp+dr+aU&65528)+8)) = fq
	hF = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+dq+dr&524224))) = uint8(hF)
	hG = 0
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	if ds == hG {
		goto u
	}
	if uint32(d) < uint32(ds) {
		goto bB
	}
	hH = *(*int32)(unsafe.Add(a, _consts[8]))
	dt = int32(uint32(d) >> 5)
	du = hH + dt&134217472 + dt&224
	lc = *(*int64)(unsafe.Add(a, uint32(du)))
	ld = *(*int64)(unsafe.Add(a, uint32(du)+16))
	if lc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ld^-1) == 0 {
		goto u
	}
bB:
	hI = *(*int32)(unsafe.Add(a, _consts[7]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(d)>>9)))) = uint8(hJ)
u:
	dv = 0
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[2]))))
	aV = dw * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	hL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(hL) <= uint32(ag) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = ag + dx
	hM = *(*int32)(unsafe.Add(a, _consts[5]))
	hN = 72
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(ag)>>4)))) = uint8(hN)
	v = ag
bD:
	hP = 0
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = dy + v
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 4
	dz = v + 16
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	base.MemoryFill(m, dy+dz, int32(0), int32(32))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(c+v))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 72
	fr = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fr
	if d == dA {
		ai = dv
		goto bE
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ai = hQ
bE:
	if ai == 0 {
		goto U
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[52])))
	if int32(uint32(aW)>>16) != ai {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	dB = c + hR
	dC = aW & 65535
	dD = dC << 3
	*(*float64)(unsafe.Add(a, uint32(dB+dD+aW&65528)+8)) = fr
	hS = 72
	*(*uint8)(unsafe.Add(a, uint32(dB+dC+dD&524224))) = uint8(hS)
	hT = 0
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	if dE == hT {
		goto v
	}
	if uint32(d) < uint32(dE) {
		goto bF
	}
	hU = *(*int32)(unsafe.Add(a, _consts[8]))
	dF = int32(uint32(d) >> 5)
	dG = hU + dF&134217472 + dF&224
	li = *(*int64)(unsafe.Add(a, uint32(dG)))
	lj = *(*int64)(unsafe.Add(a, uint32(dG)+16))
	if li&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lj^-1) == 0 {
		goto v
	}
bF:
	hV = *(*int32)(unsafe.Add(a, _consts[7]))
	hW = 1
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(d)>>9)))) = uint8(hW)
v:
	dH = 0
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1)+uint32(_consts[2]))))
	aX = dI * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	hY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	if uint32(hY) <= uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3]))) = aj + dJ
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	h0 = 72
	*(*uint8)(unsafe.Add(a, uint32(hZ+int32(uint32(aj)>>4)))) = uint8(h0)
	w = aj
bH:
	h2 = 0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = dK + w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 4
	dL = w + 16
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	base.MemoryFill(m, dK+dL, int32(0), int32(32))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(c+w))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 72
	fs = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fs
	if d == dM {
		al = dH
		goto bI
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	al = h3
bI:
	if al == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[53])))
	if int32(uint32(aY)>>16) != al {
		goto V
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	dN = c + h4
	dO = aY & 65535
	dP = dO << 3
	*(*float64)(unsafe.Add(a, uint32(dN+dP+aY&65528)+8)) = fs
	h5 = 72
	*(*uint8)(unsafe.Add(a, uint32(dN+dO+dP&524224))) = uint8(h5)
	h6 = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if dQ == h6 {
		goto w
	}
	if uint32(d) < uint32(dQ) {
		goto bJ
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[8]))
	dR = int32(uint32(d) >> 5)
	dS = h7 + dR&134217472 + dR&224
	lo = *(*int64)(unsafe.Add(a, uint32(dS)))
	lp = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if lo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lp^-1) == 0 {
		goto w
	}
bJ:
	h8 = *(*int32)(unsafe.Add(a, _consts[7]))
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(h8+int32(uint32(d)>>9)))) = uint8(h9)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fk
	dT = 0
	m4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lu == fk {
		goto bK
	}
	p = dT
bL:
	if p == 0 {
		am = dT
		goto bM
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	am = ib
bM:
	if am == 0 {
		goto W
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[54])))
	if int32(uint32(aZ)>>16) != am {
		goto W
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	dU = c + ic
	dV = aZ & 65535
	dW = dV << 3
	*(*int64)(unsafe.Add(a, uint32(dU+dW+aZ&65528)+8)) = 0
	id = 7
	*(*uint8)(unsafe.Add(a, uint32(dU+dV+dW&524224))) = uint8(id)
	ie = 0
	dX = *(*int32)(unsafe.Add(a, _consts[6]))
	if dX == ie {
		goto x
	}
	if uint32(p) < uint32(dX) {
		goto bN
	}
	ig = *(*int32)(unsafe.Add(a, _consts[8]))
	dY = int32(uint32(p) >> 5)
	dZ = ig + dY&134217472 + dY&224
	lv = *(*int64)(unsafe.Add(a, uint32(dZ)))
	lw = *(*int64)(unsafe.Add(a, uint32(dZ)+16))
	if lv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(lw^-1) == 0 {
		goto x
	}
bN:
	ih = *(*int32)(unsafe.Add(a, _consts[7]))
	ii = 1
	*(*uint8)(unsafe.Add(a, uint32(ih+int32(uint32(p)>>9)))) = uint8(ii)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	if d != 0 {
		goto bO
	}
	an = 0
bP:
	if an == 0 {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[55])))
	if int32(uint32(a0)>>16) != an {
		goto X
	}
	il = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	d0 = c + il
	d1 = a0 & 65535
	d2 = d1 << 3
	*(*int64)(unsafe.Add(a, uint32(d0+d2+a0&65528)+8)) = 0
	im = 7
	*(*uint8)(unsafe.Add(a, uint32(d0+d1+d2&524224))) = uint8(im)
	in = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d3 == in {
		goto y
	}
	if uint32(d) < uint32(d3) {
		goto bQ
	}
	io = *(*int32)(unsafe.Add(a, _consts[8]))
	d4 = int32(uint32(d) >> 5)
	d5 = io + d4&134217472 + d4&224
	lB = *(*int64)(unsafe.Add(a, uint32(d5)))
	lC = *(*int64)(unsafe.Add(a, uint32(d5)+16))
	if lB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lC^-1) == 0 {
		goto y
	}
bQ:
	ip = *(*int32)(unsafe.Add(a, _consts[7]))
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(ip+int32(uint32(d)>>9)))) = uint8(iq)
y:
	bm = *(*float64)(unsafe.Add(a, uint32(l8)))
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if base.I32_wrap_i64(be) != 0 {
		x = be
		ay = bm
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bm) != 0 {
		x = be
		ay = bm
		goto Y
	}
	d6 = c + l1
	m5 = *(*float64)(unsafe.Add(a, uint32(d6)+2872))
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(d6)+2880)))
	x = lH
	ay = m5
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ay
	if d != 0 {
		goto bR
	}
	ao = 0
bS:
	if ao == 0 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+ao<<2&28)+uint32(_consts[56])))
	if int32(uint32(a1)>>16) != ao {
		goto Z
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	d7 = c + it
	d8 = a1 & 65535
	d9 = 3
	ea = d8 << (uint(d9) % 32)
	*(*float64)(unsafe.Add(a, uint32(d7+ea+a1&65528)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(d7+d8+ea&524224))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < uint32(d9) {
		goto h
	}
	iu = 0
	eb = *(*int32)(unsafe.Add(a, _consts[6]))
	if eb == iu {
		goto h
	}
	if uint32(d) < uint32(eb) {
		goto bT
	}
	iv = *(*int32)(unsafe.Add(a, _consts[8]))
	ec = int32(uint32(d) >> 5)
	ed = iv + ec&134217472 + ec&224
	lI = *(*int64)(unsafe.Add(a, uint32(ed)))
	lJ = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	if lI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lJ^-1) == 0 {
		goto h
	}
bT:
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	ix = 1
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(d)>>9)))) = uint8(ix)
h:
	bf = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if base.I32_wrap_i64(bf) != 0 {
		a2 = l9
		y = bf
		goto aa
	}
	m6 = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(m6) != 0 {
		a2 = l9
		y = bf
		goto aa
	}
	ee = c + l1
	lO = int64(*(*uint8)(unsafe.Add(a, uint32(ee)+2304)))
	a2 = ee + 2296
	y = lO
aa:
	ft = *(*float64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ft
	if d != 0 {
		goto bU
	}
	ap = 0
bV:
	if ap == 0 {
		goto ab
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[57])))
	if int32(uint32(a3)>>16) != ap {
		goto ab
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ef = c + iA
	eg = a3 & 65535
	eh = 3
	ei = eg << (uint(eh) % 32)
	*(*float64)(unsafe.Add(a, uint32(ef+ei+a3&65528)+8)) = ft
	*(*uint8)(unsafe.Add(a, uint32(ef+eg+ei&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(eh) {
		goto i
	}
	iB = 0
	ej = *(*int32)(unsafe.Add(a, _consts[6]))
	if ej == iB {
		goto i
	}
	if uint32(d) < uint32(ej) {
		goto bW
	}
	iC = *(*int32)(unsafe.Add(a, _consts[8]))
	ek = int32(uint32(d) >> 5)
	el = iC + ek&134217472 + ek&224
	lP = *(*int64)(unsafe.Add(a, uint32(el)))
	lQ = *(*int64)(unsafe.Add(a, uint32(el)+16))
	if lP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lQ^-1) == 0 {
		goto i
	}
bW:
	iD = *(*int32)(unsafe.Add(a, _consts[7]))
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(iD+int32(uint32(d)>>9)))) = uint8(iE)
i:
	bg = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	if base.I32_wrap_i64(bg) != 0 {
		a4 = l10
		z = bg
		goto ac
	}
	m7 = *(*float64)(unsafe.Add(a, uint32(l10)))
	if base.I32_trunc_sat_f64_u(m7) != 0 {
		a4 = l10
		z = bg
		goto ac
	}
	em = c + l1
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(em)+2304)))
	a4 = em + 2296
	z = lV
ac:
	fu = *(*float64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fu
	if d != 0 {
		goto bX
	}
	aq = 0
bY:
	if aq == 0 {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+aq<<2&28)+uint32(_consts[58])))
	if int32(uint32(a5)>>16) != aq {
		goto ad
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	en = c + iH
	eo = a5 & 65535
	ep = 3
	eq = eo << (uint(ep) % 32)
	*(*float64)(unsafe.Add(a, uint32(en+eq+a5&65528)+8)) = fu
	*(*uint8)(unsafe.Add(a, uint32(en+eo+eq&524224))) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < uint32(ep) {
		goto j
	}
	iI = 0
	er = *(*int32)(unsafe.Add(a, _consts[6]))
	if er == iI {
		goto j
	}
	if uint32(d) < uint32(er) {
		goto bZ
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[8]))
	es = int32(uint32(d) >> 5)
	et = iJ + es&134217472 + es&224
	lW = *(*int64)(unsafe.Add(a, uint32(et)))
	lX = *(*int64)(unsafe.Add(a, uint32(et)+16))
	if lW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lX^-1) == 0 {
		goto j
	}
bZ:
	iK = *(*int32)(unsafe.Add(a, _consts[7]))
	iL = 1
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(d)>>9)))) = uint8(iL)
j:
	bn = *(*float64)(unsafe.Add(a, uint32(l11)))
	bh = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if base.I32_wrap_i64(bh) != 0 {
		A = bh
		az = bn
		goto ae
	}
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		A = bh
		az = bn
		goto ae
	}
	eu = c + l1
	m8 = *(*float64)(unsafe.Add(a, uint32(eu)+2296))
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(eu)+2304)))
	A = mc
	az = m8
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = az
	if d != 0 {
		goto b0
	}
	ar = 0
b1:
	if ar == 0 {
		goto af
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[59])))
	if int32(uint32(a6)>>16) != ar {
		goto af
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ev = c + iO
	ew = a6 & 65535
	ex = 3
	ey = ew << (uint(ex) % 32)
	*(*float64)(unsafe.Add(a, uint32(ev+ey+a6&65528)+8)) = az
	*(*uint8)(unsafe.Add(a, uint32(ev+ew+ey&524224))) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < uint32(ex) {
		goto k
	}
	iP = 0
	ez = *(*int32)(unsafe.Add(a, _consts[6]))
	if ez == iP {
		goto k
	}
	if uint32(d) < uint32(ez) {
		goto b2
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[8]))
	eA = int32(uint32(d) >> 5)
	eB = iQ + eA&134217472 + eA&224
	md = *(*int64)(unsafe.Add(a, uint32(eB)))
	me = *(*int64)(unsafe.Add(a, uint32(eB)+16))
	if md&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(me^-1) == 0 {
		goto k
	}
b2:
	iR = *(*int32)(unsafe.Add(a, _consts[7]))
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(iR+int32(uint32(d)>>9)))) = uint8(iS)
k:
	bi = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	if base.I32_wrap_i64(bi) != 0 {
		a7 = l12
		B = bi
		goto ag
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(l12)))
	if base.I32_trunc_sat_f64_u(m9) != 0 {
		a7 = l12
		B = bi
		goto ag
	}
	eC = c + l1
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(eC)+2304)))
	a7 = eC + 2296
	B = mj
ag:
	fv = *(*float64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fv
	if d != 0 {
		goto b3
	}
	as = 0
b4:
	if as == 0 {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[60])))
	if int32(uint32(a8)>>16) != as {
		goto ah
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	eD = c + iV
	eE = a8 & 65535
	eF = 3
	eG = eE << (uint(eF) % 32)
	*(*float64)(unsafe.Add(a, uint32(eD+eG+a8&65528)+8)) = fv
	*(*uint8)(unsafe.Add(a, uint32(eD+eE+eG&524224))) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(eF) {
		goto l
	}
	iW = 0
	eH = *(*int32)(unsafe.Add(a, _consts[6]))
	if eH == iW {
		goto l
	}
	if uint32(d) < uint32(eH) {
		goto b5
	}
	iX = *(*int32)(unsafe.Add(a, _consts[8]))
	eI = int32(uint32(d) >> 5)
	eJ = iX + eI&134217472 + eI&224
	mk = *(*int64)(unsafe.Add(a, uint32(eJ)))
	ml = *(*int64)(unsafe.Add(a, uint32(eJ)+16))
	if mk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ml^-1) == 0 {
		goto l
	}
b5:
	iY = *(*int32)(unsafe.Add(a, _consts[7]))
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(d)>>9)))) = uint8(iZ)
l:
	bj = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if base.I32_wrap_i64(bj) != 0 {
		a9 = l13
		C = bj
		goto ai
	}
	na = *(*float64)(unsafe.Add(a, uint32(l13)))
	if base.I32_trunc_sat_f64_u(na) != 0 {
		a9 = l13
		C = bj
		goto ai
	}
	eK = c + l1
	mq = int64(*(*uint8)(unsafe.Add(a, uint32(eK)+2304)))
	a9 = eK + 2296
	C = mq
ai:
	fw = *(*float64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = fw
	if d != 0 {
		goto b6
	}
	at = 0
b7:
	if at == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[61])))
	if int32(uint32(ba)>>16) != at {
		goto aj
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	eL = c + i2
	eM = ba & 65535
	eN = 3
	eO = eM << (uint(eN) % 32)
	*(*float64)(unsafe.Add(a, uint32(eL+eO+ba&65528)+8)) = fw
	*(*uint8)(unsafe.Add(a, uint32(eL+eM+eO&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(eN) {
		goto m
	}
	i3 = 0
	eP = *(*int32)(unsafe.Add(a, _consts[6]))
	if eP == i3 {
		goto m
	}
	if uint32(d) < uint32(eP) {
		goto b8
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[8]))
	eQ = int32(uint32(d) >> 5)
	eR = i4 + eQ&134217472 + eQ&224
	mr = *(*int64)(unsafe.Add(a, uint32(eR)))
	ms = *(*int64)(unsafe.Add(a, uint32(eR)+16))
	if mr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ms^-1) == 0 {
		goto m
	}
b8:
	i5 = *(*int32)(unsafe.Add(a, _consts[7]))
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(i5+int32(uint32(d)>>9)))) = uint8(i6)
m:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(bk) == 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 0
	fl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fl
	eS = 0
	nb = *(*float64)(unsafe.Add(a, uint32(l3)))
	mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mx == fl {
		goto ca
	}
	q = eS
cb:
	if q == 0 {
		au = eS
		goto cc
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	au = i8
cc:
	if au == 0 {
		goto ak
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+au<<2&28)+uint32(_consts[62])))
	if int32(uint32(bb)>>16) != au {
		goto ak
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	eT = c + i9
	eU = bb & 65535
	eV = eU << 3
	*(*int64)(unsafe.Add(a, uint32(eT+eV+bb&65528)+8)) = 0
	ja = 7
	*(*uint8)(unsafe.Add(a, uint32(eT+eU+eV&524224))) = uint8(ja)
	jb = 0
	eW = *(*int32)(unsafe.Add(a, _consts[6]))
	if eW == jb {
		goto z
	}
	if uint32(q) < uint32(eW) {
		goto cd
	}
	jc = *(*int32)(unsafe.Add(a, _consts[8]))
	eX = int32(uint32(q) >> 5)
	eY = jc + eX&134217472 + eX&224
	my = *(*int64)(unsafe.Add(a, uint32(eY)))
	mz = *(*int64)(unsafe.Add(a, uint32(eY)+16))
	if my&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(mz^-1) == 0 {
		goto z
	}
cd:
	jd = *(*int32)(unsafe.Add(a, _consts[7]))
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(jd+int32(uint32(q)>>9)))) = uint8(je)
z:
	fx = *(*float64)(unsafe.Add(a, uint32(l14)))
	fm = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	eZ = base.I32_wrap_i64(fm) | base.I32_trunc_sat_f64_u(fx)
	if eZ != 0 {
		goto ce
	}
	ax = 7
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ax
	if eZ != 0 {
		goto cg
	}
	bo = float64(0)
ch:
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bk
	e0 = 0
	if bk == 7 {
		goto ci
	}
	r = e0
cj:
	if r == 0 {
		av = e0
		goto ck
	}
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	av = jg
ck:
	if av == 0 {
		goto al
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+av<<2&28)+uint32(_consts[63])))
	if int32(uint32(bc)>>16) != av {
		goto al
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	e1 = c + jh
	e2 = bc & 65535
	e3 = 3
	e4 = e2 << (uint(e3) % 32)
	*(*float64)(unsafe.Add(a, uint32(e1+e4+bc&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(e1+e2+e4&524224))) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < uint32(e3) {
		goto n
	}
	ji = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e5 == ji {
		goto n
	}
	if uint32(r) < uint32(e5) {
		goto cl
	}
	jj = *(*int32)(unsafe.Add(a, _consts[8]))
	e6 = int32(uint32(r) >> 5)
	e7 = jj + e6&134217472 + e6&224
	mE = *(*int64)(unsafe.Add(a, uint32(e7)))
	mF = *(*int64)(unsafe.Add(a, uint32(e7)+16))
	if mE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(mF^-1) == 0 {
		goto n
	}
cl:
	jk = *(*int32)(unsafe.Add(a, _consts[7]))
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(jk+int32(uint32(r)>>9)))) = uint8(jl)
n:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jn == 0 {
		goto cm
	}
	mK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mL
cn:
	m.G0 = b + 3216
	return
a:
	return
b9:
	Fn2001(m, 42, 72808)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2001(m, 42, 72808)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	g = base.I32_trunc_sat_f64_u(mM)
	goto ao
B:
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jw
	Fn727(m, b+3200, b+976, 87968, b+960, 1140480, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto o
ar:
	E = base.I32_trunc_sat_f64_u(mN)
	goto as
C:
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jB
	Fn727(m, b+3200, b+944, 87928, b+928, 1140552, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto au
av:
	h = base.I32_trunc_sat_f64_u(mO)
	goto aw
D:
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jI
	Fn727(m, b+3200, b+912, 85840, b+896, 1140624, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto b
az:
	i = base.I32_trunc_sat_f64_u(mQ)
	goto aA
E:
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jP
	Fn727(m, b+3200, b+880, 85864, b+864, 1140696, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto c
aD:
	j = base.I32_trunc_sat_f64_u(mS)
	goto aE
F:
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jW
	Fn727(m, b+3200, b+848, 100736, b+832, 1140768, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto d
aH:
	aw = ff
	goto aI
aJ:
	bl = fo
	goto aK
aL:
	d = b0
	goto aM
G:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j2
	Fn727(m, b+3200, b+816, 89776, b+800, 1140840, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto e
aP:
	K = base.I32_trunc_sat_f64_u(mU)
	goto aQ
H:
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j7
	Fn727(m, b+3200, b+784, 73776, b+768, 1140912, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto aS
aT:
	k = base.I32_trunc_sat_f64_u(mV)
	goto aU
I:
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ke
	Fn727(m, b+3200, b+752, 100760, b+736, 1140984, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto p
aX:
	O = base.I32_trunc_sat_f64_u(mW)
	goto aY
J:
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kj
	Fn727(m, b+3200, b+720, 100776, b+704, 1141056, 1)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto a0
a1:
	Q = base.I32_trunc_sat_f64_u(mX)
	goto a2
K:
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ko
	Fn727(m, b+3200, b+688, 88576, b+672, 1141128, 1)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto a4
a5:
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	S = gB
	goto a6
L:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ks
	Fn727(m, b+3200, b+656, 88832, b+640, 1141200, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto a7
a8:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	T = gF
	goto a9
M:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kz
	Fn727(m, b+3200, b+624, 88016, b+608, 1141272, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto f
bb:
	l = base.I32_trunc_sat_f64_u(mZ)
	goto bc
N:
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kG
	Fn727(m, b+3200, b+592, 88040, b+576, 1141344, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto q
bf:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	V = gU
	goto bg
O:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kM
	Fn727(m, b+3200, b+560, 88064, b+544, 1141416, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto r
bi:
	W = base.I32_trunc_sat_f64_u(m0)
	goto bj
P:
	kO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kR
	Fn727(m, b+3200, b+528, 88096, b+512, 1141488, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto bl
bm:
	n = base.I32_trunc_sat_f64_u(m1)
	goto bn
Q:
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kY
	Fn727(m, b+3200, b+496, 100792, b+480, 1141560, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto g
bq:
	hg = Fn2003(m, c2, 72)
	a = m.M
	t = hg
	goto br
R:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k4
	Fn727(m, b+3200, b+464, 87952, b+448, 1141632, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto s
bu:
	o = base.I32_trunc_sat_f64_u(m3)
	goto bv
S:
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lb
	Fn727(m, b+3200, b+432, 100816, b+416, 1141704, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto t
by:
	hB = Fn2003(m, dl, 72)
	a = m.M
	u = hB
	goto bz
T:
	le = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lh
	Fn727(m, b+3200, b+400, 89816, b+384, 1141776, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto u
bC:
	hO = Fn2003(m, dx, 72)
	a = m.M
	v = hO
	goto bD
U:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ln
	Fn727(m, b+3200, b+368, 89456, b+352, 1141848, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto v
bG:
	h1 = Fn2003(m, dJ, 72)
	a = m.M
	w = h1
	goto bH
V:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lt
	Fn727(m, b+3200, b+336, 89672, b+320, 1141920, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto w
bK:
	p = base.I32_trunc_sat_f64_u(m4)
	goto bL
W:
	lx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lA
	Fn727(m, b+3200, b+304, 88856, b+288, 1141992, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto x
bO:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	an = ik
	goto bP
X:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lG
	Fn727(m, b+3200, b+272, 90664, b+256, 1142064, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto y
bR:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ao = is
	goto bS
Z:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lN
	Fn727(m, b+3200, b+240, 89328, b+224, 1142856, 1)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto h
bU:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ap = iz
	goto bV
ab:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lU
	Fn727(m, b+3200, b+208, 89304, b+192, 1142928, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto i
bX:
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	aq = iG
	goto bY
ad:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mb
	Fn727(m, b+3200, b+176, 89696, b+160, 1143000, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto j
b0:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ar = iN
	goto b1
af:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mi
	Fn727(m, b+3200, b+144, 89440, b+128, 1143072, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto k
b3:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	as = iU
	goto b4
ah:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mp
	Fn727(m, b+3200, b+112, 101048, b+96, 1143144, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto l
b6:
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	at = i1
	goto b7
aj:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mw
	Fn727(m, b+3200, b+80, 101064, b+64, 1143216, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto m
ca:
	q = base.I32_trunc_sat_f64_u(nb)
	goto cb
ak:
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mD
	Fn727(m, b+3200, b+48, 90736, b+32, 1143288, 1)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto z
ce:
	ax = fm
	goto cf
cg:
	bo = fx
	goto ch
ci:
	r = b0
	goto cj
al:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mJ
	Fn727(m, b+3200, b+16, 100000, b, 1143360, 1)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto n
cm:
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	goto cn
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var c7, b, c8, c9, da, db, E, e, F, dc, dd, de, df, dg, aE, n int32
	var aF, Z, dh, di, dj, aG, dk, dl, dm, dn, aa, aH, ab, u, do, dp int32
	var dq, dr, ds, dt, aI, du, dv, aJ, ac, dw, dx, dy, aK, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, ad, dK, dL, dM, G, dN, aL, aM int32
	var ae, H, dO, dP, dQ, y, I, aN, dR, aO, dS, af, aP, aQ, dT, dU int32
	var aR, dV, dW, dX, dY, dZ, d0, d1, d2, aS, d3, d4, aT, d5, aU, d6 int32
	var aV, d7, d8, d9, ea, aW, eb, ec, ed, ag, ee, ef, eg, J, eh, aX int32
	var aY, ah, K, ei, ej, ek, z, L, aZ, el, a0, em, ai, a1, a2, en int32
	var eo, a3, ep, eq, er, aj, v, es, et, d, a4, ak, eu, ev, ew, a5 int32
	var a6, a7, a8, al, ex, am, an, ey, ez, eA, eB, eC, eD, A, a9, B int32
	var ba, N, eE, eF, eG, eH, eI, eJ, O, eK, eL, eM, eN, eO, eP, eQ int32
	var ao, bb, bc, ap, eR, aq, P, C, ar, eS, eT, eU, bd, be, eV, eW int32
	var eX, eY, eZ, as, e0, e1, e2, Q, e3, e4, bf, e5, e6, bg, bh, bi int32
	var at, R, e7, e8, e9, D, S, bj, fa, bk, fb, au, bl, bm, fc, fd int32
	var bn, fe, ff, fg int32
	var c, bo, fh, fi, fj, fk, fl, fm, fn, fo, o, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, bp, bq, fF, br, fG int64
	var fH, fI, bs, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bt int64
	var fV, fW, bu, bv, bw, fX, fY, fZ, f0, p, bx, by, f1, f2, bz, bA int64
	var bB, bC, f3, f4, f5, f6, q, bD, bE, f7, f8, f9, ga, bF, bG, gb int64
	var gc, gd, ge, bH, bI, gf, bJ, gg, gh, gi, gj, gk, gl, gm, bK, bL int64
	var w, bM, bN, bO, T, x, bP, gn, gp, bQ, bR, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, bS, bT, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, U, bU, gM, gN, av, gO, gP, bV, gQ, gR, gS, bW, bX int64
	var bY, bZ, b0, V, b1, b2, gT, gU, gV, gW, gX, b3, b4, aw, ax, gY int64
	var gZ, g0, g1, g2, g3, b5, b6, g4, b7, g5, g6, g7, r, b8, b9, g8 int64
	var ca, g9, ha, hb, k, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, cb, hq, cc, cd, hr, hs, ce, cf, cg, ch, ci, cj, ck int64
	var ht, cl, cm, hu, hv, hw, cn, co, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, hH, hI, W, cp, hJ, hK, ay, hL, hM, cq, hN, hO, hP, cr int64
	var cs, ct, cu, cv, X, cw, cx, hQ, hR, hS, hT, hU, cy, cz, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, cA, s, cB, cC, h7, h8 int64
	var h9, ia, ib, cD, cE, ic, cF, id, ie, ig, ih, ii, ij, t, cG, cH int64
	var ik, il, im, in, io, ip, cI, iq, ir, az, is, it, iu, iv, iw, ix int64
	var iy, iz, cJ, cK, cL, cM, cN, cO, cP, cQ, Y, cR, l, cS, cT, cU int64
	var iA, g, iB, iC, iD, iE int64
	var f, iF, iG, iH, iI, iJ, iK, iL, iM, cV, cW, cX, cY, aA, h, iN float64
	var iO, iP, iQ, cZ, c0, c1, c2, aB, i, iR, iS, iT, aC, iU, iV, iW float64
	var c3, c4, c5, c6, aD, j float64
	_, _, _, _ = da, dc, eG, eN
	c7 = m.G0
	b = c7 - 4512
	m.G0 = b
	if 33030144 <= uint32(b+2464) {
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(c8-(b+2464)) < 131073 {
		goto B
	}
	Fn474(m, b+2464)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
B:
	c = 0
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
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[13]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	dc = base.B2i32(F != 72)
	bo = c
	f = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	if F != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	iF = *(*float64)(unsafe.Add(a, uint32(l7)))
	dd = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iF))))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(dd)
T:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if fj != 1 {
		goto C
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fk != 1 {
		goto C
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_lt(iG, iH) != 0 {
		goto D
	}
U:
	cb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cb
	hq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hq
	aV = base.I32_wrap_i64(cb)
	if aV == 72 {
		goto V
	}
	if aV == 0 {
		goto W
	}
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cc
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cd
	hr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hr
	Fn727(m, b+2240, b+1504, 304, b+1488, 1200312, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ce
X:
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if cl != 7 {
		goto Y
	}
	iO = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		goto i
	}
Y:
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if cm != 7 {
		goto Z
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto aa
	}
Z:
	hu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hv
	Fn2110(m, b+2448, b+1472, 73776, 1200384)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aW = base.B2i32(hw != 1) | base.F64_ne(iQ, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(aW)
	if aW != 1 {
		goto c
	}
	if cm == 0 {
		goto ab
	}
	cn = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = co
	hx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = co
	Fn727(m, b+2240, b+1456, 73776, b+1440, 1200456, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hE
	Fn727(m, b+2240, b+1424, 89712, b+1408, 1200528, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hI
	Fn2110(m, b+2240, b+1392, 88544, 1200600)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = W
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = W
	if 1 < uint64(W+-1) {
		goto ac
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto E
	}
c:
	aj = base.I32_wrap_i64(cl)
	if aj != 33 {
		goto ad
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h6
	v = b + 1648
	es = 0
	et = m.G0
	d = et - 48
	m.G0 = d
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	iR = *(*float64)(unsafe.Add(a, uint32(b+1232)))
	ak = a4 + base.I32_trunc_sat_f64_u(iR)
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eu == es {
		goto ae
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if ev != 0 {
		goto af
	}
ae:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cA
d:
	cC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cC
	h7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h7
	a5 = base.I32_wrap_i64(cC)
	if a5 == 33 {
		goto ag
	}
	if a5 != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
F:
	m.G0 = d + 48
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ib
	a6 = b + 1216
	a7 = 7664
	a8 = 6
	cD = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if cD&-129 == 67 {
		goto ai
	}
	A = 0
e:
	aC = base.F64_convert_i32_s(A)
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = aC
	if base.F64_eq(aC, float64(0)) != 0 {
		goto i
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cE
	ic = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ic
	a9 = 0
	cF = cE & 4294967295
	if cF != 7 {
		O = a9
		goto j
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	B = base.I32_trunc_sat_f64_u(iU)
	ba = e + B
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+6)))
	if N == 0 {
		O = B
		goto j
	}
	id = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ie
	eE = Fn715(m, b+1200)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != 0 {
		O = B
		goto j
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = *(*int32)(unsafe.Add(a, _consts[64]))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eH+eI+N*24)+22)))
	if eJ == 0 {
		goto ak
	}
	O = B
j:
	ig = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ih
	Fn857(m, b+2240, b+1184)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ij
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	eL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iV))))
	ao = 65536
	bb = a9
	bc = O
	ap = eL
al:
	eR = *(*int32)(unsafe.Add(a, _consts[65]))
	if ap == 0 {
		goto i
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	aq = e + base.I32_trunc_sat_f64_u(iW)
	P = 0
	C = bb + e + 4
	ar = e
am:
	if ao != 65536 {
		goto an
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(eS) <= uint32(P) {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(eT) <= uint32(P) {
		goto k
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	t = *(*int64)(unsafe.Add(a, uint32(ar+eU)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = t
l:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = il
ap:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(e+bc)+6)))
	if ao == eX {
		goto f
	}
	if cF != 7 {
		goto aq
	}
	eY = *(*int32)(unsafe.Add(a, _consts[65]))
	if eY == eR {
		goto f
	}
aq:
	im = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ip
	Fn632(m, b+1632, b+1168, b+1152)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(cI+-1) {
		goto ar
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto f
	}
b:
	bf = P + 1
	if ap != bf {
		P = bf
		C = C + 12
		ar = ar + 8
		goto am
	}
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e5 == 0 {
		goto as
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iz
at:
	m.G0 = b + 4512
	return
a:
	return
S:
	fh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fi
	Fn1308(m, b+2432, b+1600)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto T
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = f
	if F != 72 {
		goto au
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	iI = *(*float64)(unsafe.Add(a, uint32(l7)))
	aF = base.I32_trunc_sat_f64_u(iI)
	Z = e + aF
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dh) <= uint32(n) {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(di) <= uint32(n) {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dj+n<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = o
n:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bq
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fF
	if base.I32_wrap_i64(bq) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aF)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = br
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fG
	Fn1095(m, b+2368, b+816, n)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
ax:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fI
o:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bs
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fJ
	aa = base.I32_wrap_i64(bs)
	if aa != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(aH)
	if aH != 4 {
		goto az
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fN
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	ab = base.I32_trunc_sat_f64_u(iK)
	u = e + ab
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(do) < 3 {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 2 < uint32(dp) {
		goto aA
	}
I:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b5
p:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b6
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g4
	if base.I32_wrap_i64(b6) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ab)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	Fn1095(m, b+2336, b+160, 2)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aB:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g7
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(d0) < 4 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(d1) <= 3 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+d2)+24))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = r
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b9
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = g8
	if base.I32_wrap_i64(b9) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(ab)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g9
	Fn1095(m, b+2304, b+144, 3)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
aD:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hb
J:
	if bo == 6 {
		goto aE
	}
	d4 = 0
	aT = Fn1981(m, d4, 6)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = aT + d5
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aU))) = db + 299
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aT)
aE:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = k
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	he = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hp
	Fn270(m, b+2240, b+128, l2, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bo = 6
	f = base.F64_add(f, float64(1))
	goto h
C:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fo
	df = Fn2105(m, b+1584, b+1568)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df != -1 {
		goto U
	}
	goto D
m:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bp
	goto n
au:
	if F&-129 != 67 {
		goto aF
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fw
	Fn697(m, b+2240, b+880, b+864)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fy
	goto o
G:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aG
	}
	aE = 0
aH:
	n = aE
	goto av
aG:
	aE = -1
	goto aH
H:
	fp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fs
	Fn1301(m, b+2384, b+848, b+832)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto o
aw:
	if o&4398046511104 != 0 {
		aG = b + 2240
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
aF:
	fz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fC
	Fn1301(m, b+2240, b+912, b+896)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fE
	goto o
s:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gm
	bK = 4678811203303112704
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bK
	bL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bL
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = w
	bM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	Fn1134(m, b+2240, b+576, b+560, b+544)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bO
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = T
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = T
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = x
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	Fn420(m, b+2272, l2, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if dE == 0 {
		goto aI
	}
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bQ
	bR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bR
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn727(m, b+2240, b+448, 88544, b+432, 1199880, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gx
	Fn727(m, b+2240, b+416, 89560, b+400, 1199952, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gz
	bS = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gB
	Fn727(m, b+2240, b+384, 73776, b+368, 1200024, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gH
	Fn727(m, b+2240, b+352, 89712, b+336, 1200096, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gL
	Fn2110(m, b+2240, b+320, 88544, 1200168)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = U
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = U
	if 1 < uint64(U+-1) {
		goto aJ
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto K
	}
t:
	f = base.F64_add(f, float64(1))
	goto h
g:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bI
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gf
	if base.I32_wrap_i64(bI) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(aJ)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bJ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gg
	Fn1095(m, b+2240, b+592, 5)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gi
aK:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gk
	goto s
u:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bH
	goto g
L:
	if aa&-129 != 67 {
		goto aL
	}
	bD = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bE
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	Fn697(m, b+2240, b+624, b+608)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ga
	goto s
az:
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aJ = base.I32_trunc_sat_f64_u(iM)
	ac = e + aJ
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dw) < 6 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dx) <= 5 {
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dy)+40))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = q
	goto g
aN:
	bx = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = by
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	Fn1301(m, b+2240, b+784, b+768)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bz
	bB = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f4
	Fn1301(m, b+2240, b+752, b+736)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f6
	goto J
aA:
	dt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dt)+16))
	if p == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(p) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = p
	goto p
ay:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fP
	Fn1308(m, b+2400, b+800)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if fQ != 1 {
		goto L
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ne(iL, float64(4)) != 0 {
		goto L
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fU
	if aa&-129 != 67 {
		goto aN
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bt
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fW
	bu = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	Fn697(m, b+2352, b+720, b+704)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bv = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	Fn697(m, b+2320, b+688, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto J
aO:
	if p&4398046511104 != 0 {
		aI = b + 2240
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto p
aM:
	if q&4398046511104 != 0 {
		aK = b + 2240
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
aL:
	bF = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bG
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	Fn1301(m, b+2240, b+656, b+640)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ge
	goto s
aI:
	Fn2001(m, 42, 72808)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gP
	Fn2110(m, b+2240, b+288, 89816, 1200240)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bV
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gQ
	if base.I32_wrap_i64(bV) != 72 {
		goto aP
	}
	aL = 72
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	ae = E * 12
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(dO) <= uint32(H) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = H + aM
	dP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(H)>>4)))) = uint8(aL)
	y = H
aR:
	I = e + y
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gS
	aN = b + 208
	h = *(*float64)(unsafe.Add(a, uint32(aN)))
	bW = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	bX = bW + -1
	if 3 < uint64(bX) {
		goto v
	}
	switch base.I32_wrap_i64(bX) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto aS
	}
	bY = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bY) {
		goto aT
	}
	bZ = bY
aU:
	V = bZ
M:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = dU + y
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1
	if V == 0 {
		goto aV
	}
	b1 = V
aW:
	*(*int64)(unsafe.Add(a, uint32(aR+dT)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(y)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gV
	Fn669(m, b+2240, b+192, b+176)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gX
	f = base.F64_add(f, float64(1))
	goto h
aJ:
	if U == 0 {
		goto t
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gN
	ad = b + 304
	av = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if av != 1 {
		goto aX
	}
	cX = *(*float64)(unsafe.Add(a, uint32(ad)))
	cY = float64(0)
	G = base.F64_gt(cX, cY) | base.F64_lt(cX, cY)
w:
	if G == 0 {
		goto t
	}
	goto K
aX:
	aA = *(*float64)(unsafe.Add(a, uint32(ad)))
	if av&-129 == 67 {
		dK = 0
		dL = *(*int32)(unsafe.Add(a, _consts[0]))
		dM = *(*int32)(unsafe.Add(a, uint32(dL+base.I32_trunc_sat_f64_u(aA))))
		G = base.B2i32(dM != dK)
		goto w
	}
	if av == 4 {
		G = base.F64_ne(aA, float64(0))
		goto w
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto w
aP:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	Fn2110(m, b+2240, b+272, 108584, 1266624)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g1
	Fn1300(m, b+2240, b+256, b+240, b+224)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = g3
	goto t
aQ:
	dQ = Fn2003(m, aM, aL)
	a = m.M
	y = dQ
	goto aR
v:
	V = bW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto M
aS:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto v
	}
aY:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aZ:
	V = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto M
aT:
	bZ = 9221120237041090560
	goto aU
N:
	dR = 0
	aO = Fn1981(m, dR, 4)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	af = aO + dS
	b0 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(af))) = base.F64_lt(h, float64(0))
	if uint64(b0) < 4294967296 {
		goto a0
	}
	aP = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aP
	aQ = aO
	goto aZ
a0:
	aP = 1
	goto a1
aV:
	b1 = -2243003720663040
	goto aW
q:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b8
	goto r
aC:
	if r&4398046511104 != 0 {
		aS = b + 2240
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
W:
	Fn2001(m, 42, 72808)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iN))
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cg
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ci
	cj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cj
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ck
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ht
	Fn709(m, b+2240, b+1552, b+1536, b+1520)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 0
	goto X
aa:
	bg = 72
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[2]))))
	at = bh * 12
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	e7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	if uint32(e7) <= uint32(R) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3]))) = R + bi
	e8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(e8+int32(uint32(R)>>4)))) = uint8(bg)
	D = R
a3:
	S = e + D
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	cK = 4647275010795241472
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	bj = b + 1072
	j = *(*float64)(unsafe.Add(a, uint32(bj)))
	cM = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto x
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto a4
	}
	cO = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cO) {
		goto a5
	}
	cP = cO
a6:
	Y = cP
O:
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = fd + D
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	if Y == 0 {
		goto a7
	}
	cR = Y
a8:
	*(*int64)(unsafe.Add(a, uint32(bn+fc)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	cS = 4647275010795241472
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = l
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(D)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cU
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iA
	Fn240(m, b+2448, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iC
	Fn751(m, b+1744, b+992, b+976, b+960, b+944)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iE
	Fn1999(m, b+928)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2001(m, 42, 72808)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hM
	Fn2110(m, b+2240, b+1360, 89816, 1200672)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cq
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hN
	if base.I32_wrap_i64(cq) != 72 {
		goto a9
	}
	aX = 72
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	ah = E * 12
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	ei = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(ei) <= uint32(K) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = K + aY
	ej = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(K)>>4)))) = uint8(aX)
	z = K
bb:
	L = e + z
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	hO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hP
	aZ = b + 1280
	i = *(*float64)(unsafe.Add(a, uint32(aZ)))
	cr = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto y
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto bc
	}
	ct = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ct) {
		goto bd
	}
	cu = ct
be:
	X = cu
P:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = eo + z
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	if X == 0 {
		goto bf
	}
	cw = X
bg:
	*(*int64)(unsafe.Add(a, uint32(a3+en)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(z)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cx
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hS
	Fn669(m, b+2240, b+1264, b+1248)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hU
bh:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h4
	goto c
ac:
	if W == 0 {
		goto c
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hK
	ag = b + 1376
	ay = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if ay != 1 {
		goto bi
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(ag)))
	c2 = float64(0)
	J = base.F64_gt(c1, c2) | base.F64_lt(c1, c2)
z:
	if J == 0 {
		goto c
	}
	goto E
bi:
	aB = *(*float64)(unsafe.Add(a, uint32(ag)))
	if ay&-129 == 67 {
		ee = 0
		ef = *(*int32)(unsafe.Add(a, _consts[0]))
		eg = *(*int32)(unsafe.Add(a, uint32(ef+base.I32_trunc_sat_f64_u(aB))))
		J = base.B2i32(eg != ee)
		goto z
	}
	if ay == 4 {
		J = base.F64_ne(aB, float64(0))
		goto z
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto z
a9:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cy
	Fn2110(m, b+2256, b+1344, 108584, 1266696)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h0
	Fn1300(m, b+2240, b+1328, b+1312, b+1296)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h2
	goto bh
ba:
	ek = Fn2003(m, aY, aX)
	a = m.M
	z = ek
	goto bb
y:
	X = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto P
bc:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto y
	}
bj:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bk:
	X = base.I64_extend_i32_u(a2) | -2212217395085312
	goto P
bd:
	cu = 9221120237041090560
	goto be
Q:
	el = 0
	a0 = Fn1981(m, el, 4)
	a = m.M
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = a0 + em
	cv = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(i, float64(0))
	if uint64(cv) < 4294967296 {
		goto bl
	}
	a1 = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a1
	a2 = a0
	goto bk
bl:
	a1 = 1
	goto bm
bf:
	cw = -2243003720663040
	goto bg
ad:
	aC = base.F64_convert_i32_u(base.B2i32(2 < uint32(aj&-5)) & base.B2i32(aj&-129 != 67))
	goto aj
af:
	ew = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a4+ew)))
	if s == 0 {
		cB = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cB
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cB
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn1982(m, d+32, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
ah:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto F
ag:
	h8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h9
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	iS = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iS))
	goto F
ai:
	iT = *(*float64)(unsafe.Add(a, uint32(a6)))
	al = base.I32_trunc_sat_f64_u(iT)
	if a7 == al {
		A = 1
		goto e
	}
	ex = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am + al
	ey = *(*int32)(unsafe.Add(a, uint32(an)))
	if ey != a8 {
		goto bn
	}
	if cD == 195 {
		goto bo
	}
	ez = Fn2091(m, a7, al, a8)
	a = m.M
	A = ez
	goto e
bn:
	A = ex
	goto e
bo:
	eA = *(*int32)(unsafe.Add(a, uint32(an+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	eC = *(*int32)(unsafe.Add(a, uint32(an+6)))
	eD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[67])))
	A = base.B2i32(eA == eB) & base.B2i32(eC == eD)
	goto e
ak:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	eP = *(*int32)(unsafe.Add(a, _consts[64]))
	eQ = *(*int32)(unsafe.Add(a, uint32(eO+eP+N*24)+8))
	ao = N
	bb = eQ + 8
	bc = B
	ap = eM
	goto al
k:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cH
	goto l
an:
	be = 4
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(C+be))))
	if eV&be == 0 {
		goto b
	}
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(C+5))))
	if cG == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cG
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(eW)
	goto ap
ao:
	if t&4398046511104 != 0 {
		bd = b + 2240
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
f:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = it
	Fn630(m, b+1616, b+1120)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ix
	Fn801(m, b+2240, b+1104, b+1088)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
ar:
	if cI == 0 {
		goto b
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ir
	as = b + 1136
	az = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if az != 1 {
		goto bp
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(as)))
	c6 = float64(0)
	Q = base.F64_gt(c5, c6) | base.F64_lt(c5, c6)
A:
	if Q == 0 {
		goto b
	}
	goto f
bp:
	aD = *(*float64)(unsafe.Add(a, uint32(as)))
	if az&-129 == 67 {
		e0 = 0
		e1 = *(*int32)(unsafe.Add(a, _consts[0]))
		e2 = *(*int32)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(aD))))
		Q = base.B2i32(e2 != e0)
		goto A
	}
	if az == 4 {
		Q = base.F64_ne(aD, float64(0))
		goto A
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto A
as:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto at
a2:
	e9 = Fn2003(m, bi, bg)
	a = m.M
	D = e9
	goto a3
x:
	Y = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto O
a4:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto x
	}
bq:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bm = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
br:
	Y = base.I64_extend_i32_u(bm) | -2212217395085312
	goto O
a5:
	cP = 9221120237041090560
	goto a6
R:
	fa = 0
	bk = Fn1981(m, fa, 4)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bk + fb
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(j, float64(0))
	if uint64(cQ) < 4294967296 {
		goto bs
	}
	bl = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bl
	bm = bk
	goto br
bs:
	bl = 1
	goto bt
a7:
	cR = -2243003720663040
	goto a8
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dS, b, dT, dU, I, d, J, bk, dV, bl, bm, ap, K, dW, dX, dY int32
	var dZ, L, d0, d1, N, bn, bo, bp, d2, d3, d4, aq, d5, bq, d6, ar int32
	var d7, d8, br, v, bs, O, d9, ea, eb, ec, ed, ee, P, ef, eg, eh int32
	var ei, ej, ek, el, bt, bu, as, at, em, au, bv, w, Q, av, aw, en int32
	var eo, ep, bw, eq, er, es, et, eu, ax, ev, ew, ex, R, ay, ey, ez int32
	var eA, S, eB, eC, eD, eE, eF, bx, az, eG, eH, eI, x, by, bz, bA int32
	var aA, eJ, bB, bC, eK, eL, aB, aC, aD, bD, bE, bF, bG, aE, T, bH int32
	var bI, bJ, aF, eM, aG, aH, eN, eO, eP, eQ, eR, eS, y, bK, bL, bM int32
	var aI, eT, aJ, aK, eU, eV, z, bN, bO, bP, aL, eW, bQ, bR, eX, eY int32
	var aM, aN, aO, bS, bT, bU, bV, aP, A, eZ, e0, bW, l, e1, e2, e3 int32
	var e4, e5, e6, e7, bX, bY, U, e8, e9, fa, bZ, V, b0, b1, b2, fb int32
	var b3, W, fc, X, b4, fd, Y, b5, B, b6, b7, C, aQ, fe, aR, aS int32
	var ff, b8, b9, ca, fg, cb, cc, fh, fi, cd, ce, Z, fj, fk, fl, cf int32
	var cg, ch, aT, aa, fm, fn, fo, D, ab, ci, fp, cj, fq, aU, ck, cl int32
	var fr, fs, cm, ft, cn, n, fu, fv, fw, fx, fy, co, cp, ac, fz, fA int32
	var fB, cq, ad, cr, cs, ct, fC, cu, ae, fD, af, cv, fE, ag, cw, E int32
	var cx, cy, F, aV, fF, aW, aX, fG, cz, cA, cB, fH, cC, cD, fI, fJ int32
	var fK, fL, fM, fN, aY, aZ, a0, fO, fP, fQ, fR, fS, fT, fU, a1, fV int32
	var fW, fX, fY int32
	var c, fZ, f0, f1, f2, f3, f4, ah, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, a2, gf, gg, cE, gh, gi, gj, cF, gk, cG, gl, gm, cH, gn int64
	var gp, cI, cJ, gq, gr, gs, gt, cK, gu, cL, gv, gw, gx, gy, gz, gA int64
	var o, cM, cN, gB, gC, gD, gE, gF, gG, cO, gH, gI, a3, gJ, gK, cP int64
	var gL, gM, cQ, gN, gO, a4, cR, cS, cT, gP, gQ, gR, gS, gT, gU, gV int64
	var cU, cV, cW, gW, gX, gY, gZ, g0, g1, g2, cX, cY, g3, g4, g5, g6 int64
	var a5, g7, g8, a6, g9, ha, cZ, hb, hc, c0, hd, he, c1, hf, hg, hh int64
	var hi, hj, hk, c2, hl, hm, hn, ho, a7, p, hp, a8, c3, hq, hr, a9 int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int64
	var c4, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ie, ig, ih, ii, c5, c6, c7, c8, c9, ai, da, i, db, ij, ik int64
	var il, dc, q, im, in, io, ip, iq, ir, dd, de, is, df, it, iu, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, dg, iI, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, dh, di, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, jh, ji, jj, dj, dk, jk, jl, jm, jn, dl, dm, jo, jp, dn int64
	var jq, jr, do, js, jt, dp, ju, jv, dq, f, jw, jx, jy, jz int64
	var ba, jA, jB, jC, dr, jD, jE, jF, jG, ds, dt, du, dv, bb, jH, dw float64
	var dx, dy, dz, bc, jI, jJ, bd, dA, dB, dC, dD, be, dE, jK, r, dF float64
	var jL, dG, aj, dH, jM, G, dI, jN, jO, dJ, bf, bg, dK, g, H, jP float64
	var dL, jQ, bh, jR, jS, jT, s, jU, jV, ak, al, j, dM, bi, dN, jW float64
	var am, h, e, u, jX, jY, jZ, dO, j0, j1, t, j2, j3, an, ao, k float64
	var dP, bj, dQ, dR, j4, j5 float64
	_, _ = eb, ei
	dS = m.G0
	b = dS - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dT-(b+2048)) < 131073 {
		goto E
	}
	Fn474(m, b+2048)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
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
	ba = *(*float64)(unsafe.Add(a, uint32(l4)))
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = base.I32_wrap_i64(fZ)
	switch I {
	case 0:
		goto ak
	default:
	case 7:
		goto al
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = d + l1
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(J)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f0
	jA = *(*float64)(unsafe.Add(a, uint32(J)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = jA
	bk = b + 2000
	dV = 2
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[2]))))
	ap = bl * 12
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if uint32(dW) <= uint32(K) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = K + bm
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	dY = 7
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(K)>>4)))) = uint8(dY)
	L = K
an:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_convert_i32_u(L)
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	N = d1 + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(dV)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(d0)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	bn = L + 16
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto ao
	}
	bp = bo
ap:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bp
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f4
	Fn2110(m, b+1952, b+1312, 72792, 1072368)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ga
	Fn1307(m, b+1968, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gc
	Fn2110(m, b+2032, b+1232, 73544, 1072440)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ge
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if a2 == 0 {
		goto i
	}
	jB = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = base.I32_trunc_sat_f64_u(jB)
	if a2 != 7 {
		goto aq
	}
	if aq == 0 {
		goto i
	}
aq:
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gg
	Fn2110(m, b+4096, b+1216, 73544, 1072512)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cE
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gh
	if base.I32_wrap_i64(cE) == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4607182418800017408
as:
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gj
	Fn2110(m, b+4096, b+1200, 73544, 1072584)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cF
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gk
	ar = base.I32_wrap_i64(cF)
	if ar < 6 {
		goto j
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.B2i32(ar == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jD) == 0) != 0 {
		goto j
	}
	if ar|128 == 195 {
		goto j
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cG
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gm
	cH = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	Fn660(m, b+1984, b+1184, b+1168)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
at:
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cI
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gr
	Fn897(m, b+1936, b+1152, b+1136)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gt
au:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cK
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gu
	br = 0
	cL = cK & 4294967295
	if cL != 7 {
		P = br
		goto k
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	v = base.I32_trunc_sat_f64_u(jE)
	bs = d + v
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+6)))
	if O == 0 {
		P = v
		goto k
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gw
	d9 = Fn715(m, b+1120)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != 0 {
		P = v
		goto k
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*int32)(unsafe.Add(a, _consts[64]))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ec+ed+O*24)+22)))
	if ee == 0 {
		goto av
	}
	P = v
k:
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gy
	Fn857(m, b+4096, b+1104)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gA
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	eg = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jF))))
	bt = P
	bu = br
	as = eg
	at = 65536
aw:
	em = *(*int32)(unsafe.Add(a, _consts[65]))
	if as == 0 {
		goto i
	}
	au = d + aq
	bv = base.I32_wrap_i64(a2)
	w = bu + d + 4
	Q = 0
	av = d
ax:
	if at != 65536 {
		goto ay
	}
	jG = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aw = d + base.I32_trunc_sat_f64_u(jG)
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(en) <= uint32(Q) {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(eo) <= uint32(Q) {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	o = *(*int64)(unsafe.Add(a, uint32(av+ep)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o
m:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gC
aA:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(d+bt)+6)))
	if at == es {
		goto c
	}
	if cL != 7 {
		goto aB
	}
	et = *(*int32)(unsafe.Add(a, _consts[65]))
	if et == em {
		goto c
	}
aB:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gG
	Fn632(m, b+1632, b+1088, b+1072)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(cO+-1) {
		goto aC
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto c
	}
b:
	cd = Q + 1
	if as != cd {
		w = w + 12
		Q = cd
		av = av + 8
		goto ax
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	jW = *(*float64)(unsafe.Add(a, uint32(l7)))
	ce = base.I32_trunc_sat_f64_u(jW)
	Z = d + ce
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	am = base.F64_add(base.F64_convert_i32_u(fj), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = am
	if base.F64_ne(am, float64(1)) != 0 {
		goto aD
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fk == 0 {
		goto aE
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = id
	Fn727(m, b+4096, b+112, 74728, b+96, 1072800, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ig
G:
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i7
	Fn2110(m, b+4096, b+80, 73696, 1072944)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jb
	Fn344(m, b+2016, l1, b+64, b+48, b+32)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fN == 0 {
		goto aF
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jf
	aY = b + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ < 6 {
		goto H
	}
	if aZ&2147483519 == 67 {
		goto H
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(j4) != 0) != 0 {
		a0 = aY
		goto aG
	}
H:
	a0 = b
aG:
	jg = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jh
aH:
	m.G0 = b + 4112
	return
a:
	return
I:
	if I < 6 {
		goto n
	}
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ba) == 0) != 0 {
		goto n
	}
	if I|128 == 195 {
		goto n
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dj
	dk = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dk
	jk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dj
	Fn660(m, b+2032, b+1520, b+1504)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
aI:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dl
	dm = 4679865085198336000
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dl
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jp
	Fn897(m, b+2016, b+1488, b+1472)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if a1 < 6 {
		goto o
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.B2i32(a1 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j5) == 0) != 0 {
		goto o
	}
	if a1|128 == 195 {
		goto o
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dn
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jr
	do = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dn
	Fn660(m, b+2000, b+1456, b+1440)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
aJ:
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dp
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jv
	dq = 4679789768651833344
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dp
	Fn897(m, b+1984, b+1424, b+1408)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jx
	Fn751(m, b+1744, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jz
	Fn1999(m, b+1328)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto I
	}
	goto F
ak:
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto F
	}
	goto I
am:
	dZ = Fn2003(m, bm, 7)
	a = m.M
	L = dZ
	goto an
ao:
	bp = bn
	goto ap
aK:
	Fn2001(m, 42, 72808)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn2001(m, 42, 72808)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn2001(m, 42, 72808)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bq = base.I32_trunc_sat_f64_u(jC)
	if bq != 0 {
		goto aN
	}
	dr = float64(0)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = dr
	if bq == 0 {
		goto au
	}
	goto as
aN:
	dr = float64(1)
	goto aO
j:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gp
	goto at
av:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = *(*int32)(unsafe.Add(a, _consts[64]))
	el = *(*int32)(unsafe.Add(a, uint32(ej+ek+O*24)+8))
	bt = v
	bu = el + 8
	as = eh
	at = O
	goto aw
l:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = cN
	goto m
ay:
	bw = 4
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(w+bw))))
	if eq&bw == 0 {
		goto b
	}
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	if cM == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cM
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(er)
	goto aA
az:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
c:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gK
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(J)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cP
	jH = *(*float64)(unsafe.Add(a, uint32(J)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = jH
	if cP != 6 {
		goto aP
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gM
	Fn581(m, b+1616, b+960)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(cQ+-1) {
		goto aQ
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto J
	}
K:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g3
	Fn1300(m, b+4096, b+848, b+832, b+816)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
L:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a5
	if 1 < uint64(a5+-1) {
		goto aR
	}
	dA = float64(0)
	bx = base.F64_gt(bd, dA) | base.F64_lt(bd, dA)
	if bx != 0 {
		goto M
	}
	if bx != 0 {
		goto aS
	}
	dB = float64(1)
aT:
	r = dB
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = r
	dF = float64(0)
	if base.F64_gt(r, dF)|base.F64_lt(r, dF) != 0 {
		aj = r
		goto aU
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hc
	bH = b + 768
	bI = 74696
	bJ = 6
	c0 = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if c0&-129 == 67 {
		goto aV
	}
	y = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	dG = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = dG
	aj = dG
aU:
	dH = float64(0)
	if base.F64_gt(aj, dH)|base.F64_lt(aj, dH) != 0 {
		G = aj
		goto aW
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = he
	bK = b + 752
	bL = 74712
	bM = 8
	c1 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	if c1&-129 == 67 {
		goto aX
	}
	z = 0
e:
	G = base.F64_convert_i32_s(z)
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = G
	dI = float64(0)
	if base.F64_gt(G, dI)|base.F64_lt(G, dI) != 0 {
		bg = G
		goto aY
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hk
	bN = b + 736
	bO = 73688
	bP = 3
	c2 = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if c2&-129 == 67 {
		goto aZ
	}
	A = 0
q:
	if A != 0 {
		goto a0
	}
	bf = base.F64_convert_i32_u(A)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bf
	bg = bf
aY:
	dK = float64(0)
	if base.F64_gt(bg, dK)|base.F64_lt(bg, dK) != 0 {
		goto b
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ho
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if bv != 72 {
		goto a2
	}
	if a7 != 1 {
		goto r
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto N
	}
	l = base.I32_trunc_sat_f64_u(H)
a3:
	if 2147483646 < uint32(l) {
		goto O
	}
	if base.F64_ne(H, base.F64_convert_i32_u(l)) != 0 {
		goto O
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(e1) <= uint32(l) {
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(e2) <= uint32(l) {
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+e3+l<<3)))
	if p == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(p) {
		goto a4
	}
	a9 = 1
	bh = base.F64_reinterpret_i64(p)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bh
s:
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if base.I32_wrap_i64(a7) != 1 {
		goto a5
	}
	bX = base.I32_wrap_i64(c4)
	switch bX + -72 {
	case 0:
		goto a6
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a7
	case 9:
		goto a8
	default:
	}
	if bX == 0 {
		goto aK
	}
a7:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h3
	Fn659(m, b+4096, b+448, b+432, b+416)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto b
aC:
	if cO == 0 {
		goto b
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gI
	ax = b + 1056
	a3 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if a3 != 1 {
		goto a9
	}
	du = *(*float64)(unsafe.Add(a, uint32(ax)))
	dv = float64(0)
	R = base.F64_gt(du, dv) | base.F64_lt(du, dv)
t:
	if R == 0 {
		goto b
	}
	goto c
a9:
	bb = *(*float64)(unsafe.Add(a, uint32(ax)))
	if a3&-129 == 67 {
		ev = 0
		ew = *(*int32)(unsafe.Add(a, _consts[0]))
		ex = *(*int32)(unsafe.Add(a, uint32(ew+base.I32_trunc_sat_f64_u(bb))))
		R = base.B2i32(ex != ev)
		goto t
	}
	if a3 == 4 {
		R = base.F64_ne(bb, float64(0))
		goto t
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto t
aP:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cU
	Fn2110(m, b+4096, b+1040, 72288, 1251864)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = jJ
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cW
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g2
	Fn1307(m, b+4096, b+1024, b+1008, b+992, b+976)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto L
J:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cR
	Fn2110(m, b+4096, b+928, 72288, 1072656)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = jI
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gV
	Fn1307(m, b+4096, b+912, b+896, b+880, b+864)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto L
aQ:
	if cQ == 0 {
		goto K
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gO
	ay = b + 944
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if a4 != 1 {
		goto ba
	}
	dy = *(*float64)(unsafe.Add(a, uint32(ay)))
	dz = float64(0)
	S = base.F64_gt(dy, dz) | base.F64_lt(dy, dz)
u:
	if S == 0 {
		goto K
	}
	goto J
ba:
	bc = *(*float64)(unsafe.Add(a, uint32(ay)))
	if a4&-129 == 67 {
		ey = 0
		ez = *(*int32)(unsafe.Add(a, _consts[0]))
		eA = *(*int32)(unsafe.Add(a, uint32(ez+base.I32_trunc_sat_f64_u(bc))))
		S = base.B2i32(eA != ey)
		goto u
	}
	if a4 == 4 {
		S = base.F64_ne(bc, float64(0))
		goto u
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0)
	goto u
M:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ha
	by = b + 784
	bz = 73544
	bA = 3
	cZ = *(*int64)(unsafe.Add(a, uint32(by)+8))
	if cZ&-129 == 67 {
		goto bb
	}
	T = 0
v:
	r = base.F64_convert_i32_s(T)
	goto p
aR:
	if a5 != 0 {
		goto bc
	}
	r = float64(1)
	goto p
aS:
	dB = float64(0)
	goto aT
bc:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g8
	az = b + 800
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if a6 != 1 {
		goto bd
	}
	dC = *(*float64)(unsafe.Add(a, uint32(az)))
	dD = float64(0)
	x = base.F64_gt(dC, dD) | base.F64_lt(dC, dD)
w:
	if x != 0 {
		goto M
	}
	if x != 0 {
		goto be
	}
	dE = float64(1)
bf:
	r = dE
	goto p
bd:
	be = *(*float64)(unsafe.Add(a, uint32(az)))
	if a6&-129 == 67 {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[0]))
		eI = *(*int32)(unsafe.Add(a, uint32(eH+base.I32_trunc_sat_f64_u(be))))
		x = base.B2i32(eI != eG)
		goto w
	}
	if a6 == 4 {
		x = base.F64_ne(be, float64(0))
		goto w
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(be) != 0)
	goto w
be:
	dE = float64(0)
	goto bf
bb:
	jK = *(*float64)(unsafe.Add(a, uint32(by)))
	aA = base.I32_trunc_sat_f64_u(jK)
	if bz == aA {
		T = 1
		goto v
	}
	eJ = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = bB + aA
	eK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eK != bA {
		aE = eJ
		goto x
	}
	if cZ == 195 {
		goto bg
	}
	eL = Fn2091(m, bz, aA, bA)
	a = m.M
	T = eL
	goto v
x:
	T = aE
	goto v
bg:
	aB = bC + 4
	aC = bB + 73548
	aD = 2
bh:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bF = base.B2i32(bD == bE)
	if bD != bE {
		aE = bF
		goto x
	}
	bG = 1
	if aD != 0 {
		aB = aB + bG
		aC = aC + bG
		aD = aD + -1
		goto bh
	}
	aE = bF
	goto x
aV:
	jL = *(*float64)(unsafe.Add(a, uint32(bH)))
	aF = base.I32_trunc_sat_f64_u(jL)
	if bI == aF {
		y = 1
		goto d
	}
	eM = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = aG + aF
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eN != bJ {
		goto bi
	}
	if c0 == 195 {
		goto bj
	}
	eO = Fn2091(m, bI, aF, bJ)
	a = m.M
	y = eO
	goto d
bi:
	y = eM
	goto d
bj:
	eP = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[70])))
	eR = *(*int32)(unsafe.Add(a, uint32(aH+6)))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[71])))
	y = base.B2i32(eP == eQ) & base.B2i32(eR == eS)
	goto d
aX:
	jM = *(*float64)(unsafe.Add(a, uint32(bK)))
	aI = base.I32_trunc_sat_f64_u(jM)
	if bL == aI {
		z = 1
		goto e
	}
	eT = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = aJ + aI
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eU != bM {
		goto bk
	}
	if c1 == 195 {
		goto bl
	}
	eV = Fn2091(m, bL, aI, bM)
	a = m.M
	z = eV
	goto e
bk:
	z = eT
	goto e
bl:
	hf = *(*int64)(unsafe.Add(a, uint32(aK+4)))
	hg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	hh = *(*int64)(unsafe.Add(a, uint32(aK+4)))
	hi = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	z = base.B2i32(hf == hg) & base.B2i32(hh == hi)
	goto e
a0:
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hm
	Fn2110(m, b+1856, b+720, 73688, 1072728)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	jO = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if e0|base.I32_trunc_sat_f64_u(jO) != 0 {
		goto bm
	}
	dJ = float64(1)
bn:
	bf = dJ
	goto a1
aZ:
	jN = *(*float64)(unsafe.Add(a, uint32(bN)))
	aL = base.I32_trunc_sat_f64_u(jN)
	if bO == aL {
		A = 1
		goto q
	}
	eW = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = bQ + aL
	eX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eX != bP {
		aP = eW
		goto y
	}
	if c2 == 195 {
		goto bo
	}
	eY = Fn2091(m, bO, aL, bP)
	a = m.M
	A = eY
	goto q
y:
	A = aP
	goto q
bo:
	aM = bR + 4
	aN = bQ + 73692
	aO = 2
bp:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bU = base.B2i32(bS == bT)
	if bS != bT {
		aP = bU
		goto y
	}
	bV = 1
	if aO != 0 {
		aM = aM + bV
		aN = aN + bV
		aO = aO + -1
		goto bp
	}
	aP = bU
	goto y
bm:
	dJ = float64(0)
	goto bn
r:
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hF
	Fn1301(m, b+4096, b+672, b+656)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hH
	goto s
a2:
	if bv&-129 != 67 {
		goto r
	}
	if a7 != 1 {
		goto r
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hz
	Fn697(m, b+4096, b+704, b+688)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hB
	goto s
N:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bq
	}
	bW = 0
br:
	l = bW
	goto a3
bq:
	bW = -1
	goto br
O:
	hs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hv
	Fn1301(m, b+1840, b+640, b+624)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto s
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aq)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hq
	Fn1095(m, b+4096, b+608, l)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	a9 = hr
	bh = jQ
	goto P
a4:
	if p&4398046511104 == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	jP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	a8 = hp
	dL = jP
bt:
	if base.I32_wrap_i64(a8) != 0 {
		a9 = a8
		bh = dL
		goto P
	}
	goto f
bs:
	a8 = int64(uint64(p)>>43) & 255
	dL = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto bt
a5:
	if c4 == 0 {
		goto aM
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h9
	Fn659(m, b+4096, b+592, b+576, b+560)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
a8:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if hQ != 1 {
		goto bu
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	s = jS
bv:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	V = base.I32_trunc_sat_f64_u(g)
bw:
	if base.F64_ne(g, base.F64_convert_i32_u(V)) != 0 {
		goto b
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	b0 = d + base.I32_trunc_sat_f64_u(jU)
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 != -1 {
		ca = b1
		goto bx
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hW
	b2 = b + 528
	fb = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*float64)(unsafe.Add(a, uint32(b2)))
	W = b3 + base.I32_trunc_sat_f64_u(jV)
	fc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b4 = fc - X + b3
	fd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if fd&2147483647 == 2147483646 {
		b8 = fb
		goto R
	}
	ak = float64(0)
	Y = *(*int32)(unsafe.Add(a, uint32(b4+-4)))
	if Y < 0 {
		j = ak
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if -1 < b5 {
		aS = b5
		goto S
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	B = base.I32_wrap_i64(hX)
	if 83 <= B {
		goto by
	}
	C = 1
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if -1 < aQ {
		goto bz
	}
	if Y < X {
		j = ak
		goto g
	}
	al = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(C)))
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto T
	}
	aR = base.I32_trunc_sat_f64_s(al)
bA:
	if aR < 0 {
		j = ak
		goto g
	}
	aS = aR
S:
	j = base.F64_convert_i32_u(aS)
g:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto U
	}
	b9 = base.I32_trunc_sat_f64_s(j)
bB:
	ca = b9
bx:
	if uint32(ca) <= uint32(V) {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bC
	}
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bD:
	*(*uint8)(unsafe.Add(a, uint32(d+fg+V)+4)) = uint8(cc)
	goto b
a6:
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto V
	}
	U = base.I32_trunc_sat_f64_u(g)
bE:
	if 2147483646 < uint32(U) {
		goto W
	}
	if base.F64_ne(g, base.F64_convert_i32_u(U)) != 0 {
		goto W
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hJ
	Fn2077(m, base.I32_trunc_sat_f64_u(jR), U, b+464)
	a = m.M
	goto b
V:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bF
	}
	bY = 0
bG:
	U = bY
	goto bE
bF:
	bY = -1
	goto bG
W:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hP
	Fn659(m, b+4096, b+512, b+496, b+480)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
bu:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if e9 != 1 {
		goto bH
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = hS
bI:
	jT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	s = jT
	goto bv
bH:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hU
	Fn749(m, b+4096, b+544)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto bI
Q:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bJ
	}
	bZ = 0
bK:
	V = bZ
	goto bw
bJ:
	bZ = -1
	goto bK
R:
	b9 = b8
	goto bB
by:
	if !(85 <= uint32(B)) {
		C = 2
		goto z
	}
	if !(87 <= uint32(B)) {
		C = 4
		goto z
	}
	if B == 90 {
		goto bL
	}
	b6 = 8
bM:
	if B == 89 {
		goto bN
	}
	b7 = b6
bO:
	C = b7
	goto z
bL:
	b6 = 4
	goto bM
bN:
	b7 = 2
	goto bO
T:
	fe = Fn1990(m, al)
	a = m.M
	aR = fe
	goto bA
bz:
	if aQ*C+X <= Y {
		aS = aQ
		goto S
	}
	j = ak
	goto g
U:
	ff = Fn1990(m, j)
	a = m.M
	b8 = ff
	goto R
bC:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cb = 0
		goto bP
	}
	dM = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dM)), s)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto bQ
	}
	dN = bi
bR:
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dN))
bP:
	cc = cb
	goto bD
bQ:
	dN = base.F64_add(bi, dM)
	goto bR
aE:
	Fn2001(m, 42, 72808)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn2001(m, 42, 72808)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if base.F64_gt(am, float64(1)) == 0 {
		goto G
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cg = 72
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[2]))))
	aT = cf * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	fm = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if uint32(fm) <= uint32(aa) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3]))) = aa + ch
	fn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fn+int32(uint32(aa)>>4)))) = uint8(cg)
	D = aa
bU:
	ab = d + D
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ii
	ci = b + 400
	h = *(*float64)(unsafe.Add(a, uint32(ci)))
	c5 = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	c6 = c5 + -1
	if 3 < uint64(c6) {
		goto A
	}
	switch base.I32_wrap_i64(c6) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bV
	}
	c7 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(c7) {
		goto bW
	}
	c8 = c7
bX:
	ai = c8
X:
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = fs + D
	*(*int32)(unsafe.Add(a, uint32(cm))) = 1
	if ai == 0 {
		goto bY
	}
	da = ai
bZ:
	*(*int64)(unsafe.Add(a, uint32(cm+fr)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = i
	db = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ij
	Fn565(m, b+1824, b+384, b+368, b+352)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	e = float64(0)
b0:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = il
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = e
	u = base.F64_add(e, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = u
	if base.F64_gt(u, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	n = base.I32_trunc_sat_f64_u(u)
b1:
	if 2147483646 < uint32(n) {
		goto Z
	}
	if base.F64_ne(u, base.F64_convert_i32_u(n)) != 0 {
		goto Z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(fu) <= uint32(n) {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(fv) <= uint32(n) {
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+fw+n<<3)))
	if q == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(q) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
C:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = de
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = is
	if base.I32_wrap_i64(de) != 0 {
		goto b3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ce)
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	it = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = it
	Fn1095(m, b+4096, b+304, n)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iv
b3:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ix
b4:
	co = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	switch co + -72 {
	case 0:
		goto b5
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b6
	case 9:
		goto b7
	default:
	}
	if co == 0 {
		goto aL
	}
b6:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iX
	Fn659(m, b+4096, b+192, b+176, b+160)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iZ
aa:
	dR = base.F64_add(e, float64(1))
	if base.F64_lt(dR, am) != 0 {
		e = dR
		goto b0
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fJ == 0 {
		goto bS
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i3
	Fn727(m, b+4096, b+144, 74728, b+128, 1072872, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i5
	goto G
bT:
	fo = Fn2003(m, ch, cg)
	a = m.M
	D = fo
	goto bU
A:
	ai = c5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto X
bV:
	if base.F64_ge(h, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto A
	}
b8:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	cl = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
b9:
	ai = base.I64_extend_i32_u(cl) | -2212217395085312
	goto X
bW:
	c8 = 9221120237041090560
	goto bX
ab:
	fp = 0
	cj = Fn1981(m, fp, 4)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = cj + fq
	c9 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(h, float64(0))
	if uint64(c9) < 4294967296 {
		goto ca
	}
	ck = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ck
	cl = cj
	goto b9
ca:
	ck = 1
	goto cb
bY:
	da = -2243003720663040
	goto bZ
Y:
	if base.F64_gt(u, float64(0)) != 0 {
		goto cc
	}
	cn = 0
cd:
	n = cn
	goto b1
cc:
	cn = -1
	goto cd
B:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = dd
	goto C
Z:
	im = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ip
	Fn656(m, b+4096, b+336, b+320)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ir
	goto b4
b2:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto C
b7:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if iI != 1 {
		goto ce
	}
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	t = j0
cf:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	ad = base.I32_trunc_sat_f64_u(e)
cg:
	if base.F64_ne(e, base.F64_convert_i32_u(ad)) != 0 {
		goto ad
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cr = d + base.I32_trunc_sat_f64_u(j2)
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs != -1 {
		cB = cs
		goto ch
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iO
	ct = b + 272
	fC = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	j3 = *(*float64)(unsafe.Add(a, uint32(ct)))
	ae = cu + base.I32_trunc_sat_f64_u(j3)
	fD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cv = fD - af + cu
	fE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fE&2147483647 == 2147483646 {
		cz = fC
		goto ae
	}
	an = float64(0)
	ag = *(*int32)(unsafe.Add(a, uint32(cv+-4)))
	if ag < 0 {
		k = an
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if -1 < cw {
		aX = cw
		goto af
	}
	iP = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	E = base.I32_wrap_i64(iP)
	if 83 <= E {
		goto ci
	}
	F = 1
D:
	aV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if -1 < aV {
		goto cj
	}
	if ag < af {
		k = an
		goto h
	}
	ao = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(F)))
	if base.F64_gt(ao, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(ao, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	aW = base.I32_trunc_sat_f64_s(ao)
ck:
	if aW < 0 {
		k = an
		goto h
	}
	aX = aW
af:
	k = base.F64_convert_i32_u(aX)
h:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	cA = base.I32_trunc_sat_f64_s(k)
cl:
	cB = cA
ch:
	if uint32(cB) <= uint32(ad) {
		goto ad
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto cm
	}
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
cn:
	*(*uint8)(unsafe.Add(a, uint32(d+fH+ad)+4)) = uint8(cD)
ad:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iR
	goto aa
b5:
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	ac = base.I32_trunc_sat_f64_u(e)
co:
	if 2147483646 < uint32(ac) {
		goto aj
	}
	if base.F64_ne(e, base.F64_convert_i32_u(ac)) != 0 {
		goto aj
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iz
	Fn2077(m, base.I32_trunc_sat_f64_u(jX), ac, b+208)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	jY = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dg = iA
	dO = jY
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = dO
	goto aa
ai:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cq
	}
	cp = 0
cr:
	ac = cp
	goto co
cq:
	cp = -1
	goto cr
aj:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iG
	Fn659(m, b+4096, b+256, b+240, b+224)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	dg = iH
	dO = jZ
	goto cp
ce:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if fA != 1 {
		goto cs
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = iK
ct:
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	t = j1
	goto cf
cs:
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iM
	Fn749(m, b+4096, b+288)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto ct
ac:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cu
	}
	cq = 0
cv:
	ad = cq
	goto cg
cu:
	cq = -1
	goto cv
ae:
	cA = cz
	goto cl
ci:
	if !(85 <= uint32(E)) {
		F = 2
		goto D
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto D
	}
	if E == 90 {
		goto cw
	}
	cx = 8
cx:
	if E == 89 {
		goto cy
	}
	cy = cx
cz:
	F = cy
	goto D
cw:
	cx = 4
	goto cx
cy:
	cy = 2
	goto cz
ag:
	fF = Fn1990(m, ao)
	a = m.M
	aW = fF
	goto ck
cj:
	if aV*F+af <= ag {
		aX = aV
		goto af
	}
	k = an
	goto h
ah:
	fG = Fn1990(m, k)
	a = m.M
	cz = fG
	goto ae
cm:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		cC = 0
		goto cA
	}
	dP = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), dP)), t)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto cB
	}
	dQ = bj
cC:
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dQ))
cA:
	cD = cC
	goto cn
cB:
	dQ = base.F64_add(bj, dP)
	goto cC
aF:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jj
	goto aH
n:
	jm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jn
	goto aI
o:
	js = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jt
	goto aJ
}
func Fn533(m *base.Module) {
	a := m.M
	var c, aS, aT, aU, aV, aW, aX, aY, G, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, H, a7, a8, gx, gy, gz, a9, ba, bb, bc, bd, be, bf, bg, I int64
	var bh, bi, bj, bk, bl, bm, bn, bo, J, bp, bq, br, bs, bt, bu, bv int64
	var bw, K, bx, by, gA, gB, gC, bz, bA, bB, bC, bD, bE, bF, L, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, N, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var O, bW, bX, bY, bZ, b0, b1, b2, b3, P, b4, b5, gD, gE, gF, b6 int64
	var b7, b8, b9, ca, cb, cc, Q, cd, ce, cf, cg, ch, ci, cj, ck, R int64
	var cl, cm, cn, co, cp, cq, cr, cs, S, ct, cu, cv, cw, cx, cy, cz int64
	var cA, T, cB, cC, cD, cE, cF, cG, cH, cI, U, cJ, cK, gG, gH, gI int64
	var cL, cM, cN, cO, cP, cQ, cR, V, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var W, c0, c1, gJ, gK, gL, c2, c3, gM, gN, c4, c5, gO, gP, gQ, gR int64
	var gS, gT, c6, gU, gV, gW, gX, gY, c7, c8, gZ, g0, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, g1, g2, g3, g4, dj, dk, g5, g6, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, g7, g8, g9, ha, dv, dw, hb, hc int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, hd, he, dJ, dK int64
	var hf, hg, dL, dM, hh, hi, hj, hk, dN, hl, dO, X, dP, hm, hn, dQ int64
	var dR, ho, hp, hq, hr, hs, ht, dS, dT, hu, hv, hw, hx, hy, hz, dU int64
	var dV, hA, hB, hC, hD, hE, hF, dW, dX, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, dY, x, dZ, d0, hQ, d1, hR, hS, hT, ap, aq, hU, hV int64
	var hW, hX, d2, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, d3 int64
	var d4, d5, d6, ia, ib, d7, d8, d9, ea, ic, id, eb, ec, ie, ig, ih int64
	var ii, ij, ik, ed, ee, ef, il, im, in, io, ip, eg, eh, iq, ir, is int64
	var it, iu, iv, iw, ix, ei, ej, iy, iz, iA, iB, ek, el, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, em, en, iK, iL, iM, iN, iO, iP, eo, ep, iQ int64
	var iR, eq, er, es, iS, iT, et, eu, ev, ew, iU, iV int64
	var iW, b, ex, ey, ar, Y, iX, iY, iZ, i0, Z, i1, ez, i2, eA, i3 int32
	var A, eB, eC, eD, as, aa, i4, i5, i6, B, ab, eE, i7, eF, i8, at int32
	var eG, eH, i9, ja, eI, eJ, jb, eK, jc, au, eL, eM, jd, eN, je, eO int32
	var eP, eQ, av, ac, jf, jg, jh, y, ad, eR, ji, eS, jj, aw, eT, eU int32
	var jk, jl, eV, eW, jm, eX, jn, ax, eY, eZ, jo, e0, e1, jp, e2, jq int32
	var ay, e3, e4, jr, e5, js, e6, e7, e8, az, ae, jt, ju, jv, w, af int32
	var e9, jw, fa, jx, aA, fb, fc, jy, jz, fd, fe, jA, ff, jB, aB, fg int32
	var fh, jC, fi, fj, jD, fk, jE, aC, fl, fm, jF, fn, fo, jG, fp, jH int32
	var aD, fq, fr, jI, fs, jJ, ft, fu, fv, aE, ag, jK, jL, jM, d, ah int32
	var fw, jN, fx, jO, aF, fy, fz, jP, jQ, fA, fB, jR, fC, jS, aG, fD int32
	var fE, jT, fF, fG, jU, fH, jV, aH, fI, fJ, jW, fK, fL, jX, fM, jY int32
	var aI, fN, fO, jZ, fP, fQ, j0, fR, j1, aJ, fS, fT, j2, fU, j3, fV int32
	var fW, fX, aK, ai, j4, j5, j6, C, aj, fY, j7, fZ, j8, aL, f0, f1 int32
	var j9, ka, f2, f3, kb, f4, kc, aM, f5, f6, kd, f7, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var f8, f9, aN, ak, ky, kz, kA, kB, D, ga, kC, al, kD, kE, kF, kG int32
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, aO, z, k7, e, gb, aP int32
	var k8, k9, la, lb, lc, ld, le, am, lf, E, lg, aQ, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, gc, an, gd, lq, ge, lr, ls, lt, lu, lv, gf int32
	var gg, lw, gh, lx, gi, gj, ly, gk, lz, lA, lB, lC, lD, lE, lF, gl int32
	var gm, lG, gn, lH, lI, lJ, ao, lK, F, lL, aR, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v float64
	var gp, gq, gr, lZ, gs, gt, gu, gv, gw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = kf, kg, kr, ks, kK, kL, lc, ld, lj, lk, lB, lC
	c = 0
	iW = m.G0
	b = iW - 2800
	m.G0 = b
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
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[2]))))
	ar = ex * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	iX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	if uint32(iX) <= uint32(Y) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3]))) = Y + ey
	iY = *(*int32)(unsafe.Add(a, _consts[5]))
	iZ = 37
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(Y)>>4)))) = uint8(iZ)
	Z = Y
ab:
	i1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i1+Z))) = 0
	ez = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = i2 + Z + ez
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eA)+16)) = uint8(ez)
	i3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i3+Z)+4)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = 72
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[2]))))
	as = eC * 12
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	i4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	if uint32(i4) <= uint32(aa) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3]))) = aa + eD
	i5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(i5+int32(uint32(aa)>>4)))) = uint8(eB)
	B = aa
ad:
	ab = A + B
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	aS = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aS
	eE = b + 1792
	f = *(*float64)(unsafe.Add(a, uint32(eE)))
	aU = *(*int64)(unsafe.Add(a, uint32(eE)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto c
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ae
	}
	aW = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aW) {
		goto af
	}
	aX = aW
ag:
	G = aX
s:
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = ja + B
	*(*int32)(unsafe.Add(a, uint32(eI))) = 1
	if G == 0 {
		goto ah
	}
	aZ = G
ai:
	*(*int64)(unsafe.Add(a, uint32(eI+i9)+16)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a0
	a1 = 4679586908756508672
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a0
	eJ = b + 1776
	g = *(*float64)(unsafe.Add(a, uint32(eJ)))
	a2 = *(*int64)(unsafe.Add(a, uint32(eJ)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto d
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aj
	}
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto ak
	}
	a5 = a4
al:
	H = a5
t:
	jd = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = jd + B
	*(*int32)(unsafe.Add(a, uint32(eN))) = 2
	if H == 0 {
		goto am
	}
	a7 = H
an:
	*(*int64)(unsafe.Add(a, uint32(eN+8)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(B)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a8
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gx
	Fn526(m, b+2656, b+1760)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[74])) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[75])) = gz
	eO = 72
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eP<<1)+uint32(_consts[2]))))
	av = eP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	jf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	if uint32(jf) <= uint32(ac) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3]))) = ac + eQ
	jg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jg+int32(uint32(ac)>>4)))) = uint8(eO)
	y = ac
ap:
	ad = A + y
	a9 = 3
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ba = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ba
	eR = b + 1744
	h = *(*float64)(unsafe.Add(a, uint32(eR)))
	bc = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	bd = bc + -1
	if uint64(a9) < uint64(bd) {
		goto e
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aq
	}
	be = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(be) {
		goto ar
	}
	bf = be
as:
	I = bf
u:
	jk = 0
	jl = *(*int32)(unsafe.Add(a, _consts[0]))
	eV = jl + y
	*(*int32)(unsafe.Add(a, uint32(eV))) = 1
	if I == 0 {
		goto at
	}
	bh = I
au:
	*(*int64)(unsafe.Add(a, uint32(eV+jk)+16)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bi
	bj = 4679589657535578112
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bi
	eW = b + 1728
	i = *(*float64)(unsafe.Add(a, uint32(eW)))
	bk = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto f
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto av
	}
	bm = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bm) {
		goto aw
	}
	bn = bm
ax:
	J = bn
v:
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = jo + y
	*(*int32)(unsafe.Add(a, uint32(e0))) = 2
	if J == 0 {
		goto ay
	}
	bp = J
az:
	*(*int64)(unsafe.Add(a, uint32(e0+8)+16)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bq
	br = 4679590207291392000
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bq
	e1 = b + 1712
	j = *(*float64)(unsafe.Add(a, uint32(e1)))
	bs = *(*int64)(unsafe.Add(a, uint32(e1)+8))
	bt = bs + -1
	if 3 < uint64(bt) {
		goto g
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aA
	}
	bu = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bu) {
		goto aB
	}
	bv = bu
aC:
	K = bv
w:
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = jr + y
	*(*int32)(unsafe.Add(a, uint32(e5))) = 3
	if K == 0 {
		goto aD
	}
	bx = K
aE:
	*(*int64)(unsafe.Add(a, uint32(e5+16)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(ad))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(y)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = by
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gA
	Fn526(m, b+2656, b+1696)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[76])) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[77])) = gC
	e6 = 72
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(e7<<1)+uint32(_consts[2]))))
	az = e7 * 12
	ae = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	jt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	if uint32(jt) <= uint32(ae) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3]))) = ae + e8
	ju = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ju+int32(uint32(ae)>>4)))) = uint8(e6)
	w = ae
aG:
	af = A + w
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	bz = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bz
	e9 = b + 1680
	k = *(*float64)(unsafe.Add(a, uint32(e9)))
	bB = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto h
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aH
	}
	bD = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bD) {
		goto aI
	}
	bE = bD
aJ:
	L = bE
x:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = jz + w
	*(*int32)(unsafe.Add(a, uint32(fd))) = 1
	if L == 0 {
		goto aK
	}
	bG = L
aL:
	*(*int64)(unsafe.Add(a, uint32(fd+jy)+16)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bH
	bI = 4679589657535578112
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bH
	fe = b + 1664
	l = *(*float64)(unsafe.Add(a, uint32(fe)))
	bJ = *(*int64)(unsafe.Add(a, uint32(fe)+8))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto i
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aM
	}
	bL = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bL) {
		goto aN
	}
	bM = bL
aO:
	N = bM
y:
	jC = *(*int32)(unsafe.Add(a, _consts[0]))
	fi = jC + w
	*(*int32)(unsafe.Add(a, uint32(fi))) = 2
	if N == 0 {
		goto aP
	}
	bO = N
aQ:
	*(*int64)(unsafe.Add(a, uint32(fi+8)+16)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bP
	bQ = 4679603951186739200
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bP
	fj = b + 1648
	n = *(*float64)(unsafe.Add(a, uint32(fj)))
	bR = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto j
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aR
	}
	bT = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bT) {
		goto aS
	}
	bU = bT
aT:
	O = bU
z:
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = jF + w
	*(*int32)(unsafe.Add(a, uint32(fn))) = 3
	if O == 0 {
		goto aU
	}
	bW = O
aV:
	*(*int64)(unsafe.Add(a, uint32(fn+16)+16)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bX
	bY = 4679604500942553088
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bX
	fo = b + 1632
	o = *(*float64)(unsafe.Add(a, uint32(fo)))
	bZ = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto k
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aW
	}
	b1 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(b1) {
		goto aX
	}
	b2 = b1
aY:
	P = b2
A:
	jI = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = jI + w
	*(*int32)(unsafe.Add(a, uint32(fs))) = 4
	if P == 0 {
		goto aZ
	}
	b4 = P
a0:
	*(*int64)(unsafe.Add(a, uint32(fs+24)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(af))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(w)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b5
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gD
	Fn526(m, b+2656, b+1616)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[78])) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[79])) = gF
	ft = 72
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu<<1)+uint32(_consts[2]))))
	aE = fu * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	jK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	if uint32(jK) <= uint32(ag) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3]))) = ag + fv
	jL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jL+int32(uint32(ag)>>4)))) = uint8(ft)
	d = ag
a2:
	ah = A + d
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	b6 = 4679607249721622528
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b6
	fw = b + 1600
	p = *(*float64)(unsafe.Add(a, uint32(fw)))
	b8 = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto l
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a3
	}
	ca = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ca) {
		goto a4
	}
	cb = ca
a5:
	Q = cb
B:
	jP = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = jQ + d
	*(*int32)(unsafe.Add(a, uint32(fA))) = 1
	if Q == 0 {
		goto a6
	}
	cd = Q
a7:
	*(*int64)(unsafe.Add(a, uint32(fA+jP)+16)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ce
	cf = 4679607799477436416
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ce
	fB = b + 1584
	q = *(*float64)(unsafe.Add(a, uint32(fB)))
	cg = *(*int64)(unsafe.Add(a, uint32(fB)+8))
	ch = cg + -1
	if 3 < uint64(ch) {
		goto m
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a8
	}
	ci = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ci) {
		goto a9
	}
	cj = ci
ba:
	R = cj
C:
	jT = *(*int32)(unsafe.Add(a, _consts[0]))
	fF = jT + d
	*(*int32)(unsafe.Add(a, uint32(fF))) = 2
	if R == 0 {
		goto bb
	}
	cl = R
bc:
	*(*int64)(unsafe.Add(a, uint32(fF+8)+16)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cm
	cn = 4679608349233250304
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cm
	fG = b + 1568
	r = *(*float64)(unsafe.Add(a, uint32(fG)))
	co = *(*int64)(unsafe.Add(a, uint32(fG)+8))
	cp = co + -1
	if 3 < uint64(cp) {
		goto n
	}
	switch base.I32_wrap_i64(cp) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bd
	}
	cq = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cq) {
		goto be
	}
	cr = cq
bf:
	S = cr
D:
	jW = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = jW + d
	*(*int32)(unsafe.Add(a, uint32(fK))) = 3
	if S == 0 {
		goto bg
	}
	ct = S
bh:
	*(*int64)(unsafe.Add(a, uint32(fK+16)+16)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cu
	cv = 4679608898989064192
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cu
	fL = b + 1552
	s = *(*float64)(unsafe.Add(a, uint32(fL)))
	cw = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto o
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bi
	}
	cy = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cy) {
		goto bj
	}
	cz = cy
bk:
	T = cz
E:
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = jZ + d
	*(*int32)(unsafe.Add(a, uint32(fP))) = 4
	if T == 0 {
		goto bl
	}
	cB = T
bm:
	*(*int64)(unsafe.Add(a, uint32(fP+24)+16)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cC
	cD = 4679609448744878080
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cC
	fQ = b + 1536
	t = *(*float64)(unsafe.Add(a, uint32(fQ)))
	cE = *(*int64)(unsafe.Add(a, uint32(fQ)+8))
	cF = cE + -1
	if 3 < uint64(cF) {
		goto p
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bn
	}
	cG = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cG) {
		goto bo
	}
	cH = cG
bp:
	U = cH
F:
	j2 = *(*int32)(unsafe.Add(a, _consts[0]))
	fU = j2 + d
	*(*int32)(unsafe.Add(a, uint32(fU))) = 5
	if U == 0 {
		goto bq
	}
	cJ = U
br:
	*(*int64)(unsafe.Add(a, uint32(fU+32)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ah))) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(d)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cK
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gG
	Fn526(m, b+2656, b+1520)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[81])) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[82])) = gI
	fV = 72
	fW = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fW<<1)+uint32(_consts[2]))))
	aK = fW * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if uint32(j4) <= uint32(ai) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3]))) = ai + fX
	j5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(ai)>>4)))) = uint8(fV)
	C = ai
bt:
	aj = A + C
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	cL = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cL
	fY = b + 1504
	u = *(*float64)(unsafe.Add(a, uint32(fY)))
	cN = *(*int64)(unsafe.Add(a, uint32(fY)+8))
	cO = cN + -1
	if 3 < uint64(cO) {
		goto q
	}
	switch base.I32_wrap_i64(cO) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bu
	}
	cP = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cP) {
		goto bv
	}
	cQ = cP
bw:
	V = cQ
G:
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = ka + C
	*(*int32)(unsafe.Add(a, uint32(f2))) = 1
	if V == 0 {
		goto bx
	}
	cS = V
by:
	*(*int64)(unsafe.Add(a, uint32(f2+j9)+16)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cT
	cU = 4679612747279761408
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cT
	f3 = b + 1488
	v = *(*float64)(unsafe.Add(a, uint32(f3)))
	cV = *(*int64)(unsafe.Add(a, uint32(f3)+8))
	cW = cV + -1
	if 3 < uint64(cW) {
		goto r
	}
	switch base.I32_wrap_i64(cW) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bz
	}
	cX = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cX) {
		goto bA
	}
	cY = cX
bB:
	W = cY
H:
	kd = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = kd + C
	*(*int32)(unsafe.Add(a, uint32(f7))) = 2
	if W == 0 {
		goto bC
	}
	c0 = W
bD:
	*(*int64)(unsafe.Add(a, uint32(f7+8)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aj))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(C)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c1
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gJ
	Fn526(m, b+2656, b+1472)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = 8
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[83])) = gK
	kg = 0
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[84])) = gL
	c2 = 4679616045814644736
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c3
	gM = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gM
	gN = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gN
	Fn671(m, b+2784, b+1456, b+1440, 795997144)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c4
	c5 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c4
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gP
	Fn671(m, b+2768, b+1424, b+1408, 132808088)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gQ
	gR = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gT
	Fn1298(m, b+2752, b+1392, b+1376)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	kk = Fn975(m)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(kk)
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c6
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gV
	gW = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gY
	Fn475(m, b+2656, b+1360, b+1344, b+1328)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	c7 = 4679617145326272512
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c8
	gZ = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gZ
	g0 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g0
	Fn671(m, b+2656, b+1312, b+1296, -1309052332)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = da
	db = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = db
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c9
	Fn671(m, b+2656, b+1280, b+1264, 132808088)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = de
	df = 4679618244837900288
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dd
	Fn671(m, b+2656, b+1248, b+1232, 1183039982)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = di
	g1 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g1
	g2 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	Fn1298(m, b+2656, b+1216, b+1200)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = 8
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[91])) = g3
	ks = 0
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[92])) = g4
	dj = 4679617145326272512
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dj
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dk
	g5 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g5
	g6 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g6
	Fn671(m, b+2656, b+1184, b+1168, -1309052332)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dm
	dn = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dl
	Fn671(m, b+2656, b+1152, b+1136, 132808088)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dq
	dr = 4679619894105341952
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dp
	Fn671(m, b+2656, b+1120, b+1104, -475492168)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = du
	g7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	Fn1298(m, b+2656, b+1088, b+1072)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[93])) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[94])) = ha
	kx = 2
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(f8<<1)+uint32(_consts[2]))))
	aN = f8 * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	ky = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(ky) <= uint32(ak) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = ak + f9
	kz = *(*int32)(unsafe.Add(a, _consts[5]))
	kA = 72
	*(*uint8)(unsafe.Add(a, uint32(kz+int32(uint32(ak)>>4)))) = uint8(kA)
	D = ak
bF:
	ga = 0
	kC = *(*int32)(unsafe.Add(a, _consts[0]))
	al = kC + D
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = kx
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	dv = 4679617145326272512
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dw
	hb = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hc
	Fn671(m, b+2656, b+1056, b+1040, -1309052332)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dy
	dz = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dz
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dx
	Fn671(m, b+2656, b+1024, b+1008, 132808088)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dC
	dD = 4679618244837900288
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	Fn671(m, b+2656, b+992, b+976, 1183039982)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dF
	kG = 0
	Fn2077(m, D, kG, b+960)
	a = m.M
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dH
	dI = 4679617145326272512
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dH
	hd = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = he
	Fn671(m, b+2736, b+944, b+928, -1309052332)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dJ
	dK = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dJ
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hg
	Fn671(m, b+2720, b+912, b+896, 132808088)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dL
	dM = 4679619894105341952
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dL
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hi
	Fn671(m, b+2704, b+880, b+864, -475492168)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hk
	Fn2077(m, D, 1, b+848)
	a = m.M
	kK = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = base.F64_convert_i32_u(D)
	kL = 8
	dN = 72
	*(*int64)(unsafe.Add(a, _consts[96])) = dN
	*(*int64)(unsafe.Add(a, _consts[97])) = dN
	hl = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, _consts[98])) = hl
	dO = 4679621543372783616
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dO
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = X
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	Fn695(m, b+2656, b+832, b+816)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[99])) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[100])) = hn
	kN = Fn971(m)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(kN)
	kP = *(*int32)(unsafe.Add(a, _consts[101]))
	if kP == 0 {
		goto bG
	}
	dQ = 4679648481407664128
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dQ
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dR
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hq
	hr = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hr
	Fn674(m, b+2656, b+800, b+784, b+768, 588181694)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ht
	kR = *(*int32)(unsafe.Add(a, _consts[103]))
	if kR != 0 {
		gp = float64(62320)
		goto bH
	}
	kS = Fn965(m)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	gp = base.F64_convert_i32_u(kS)
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gp
	kU = *(*int32)(unsafe.Add(a, _consts[101]))
	if kU == 0 {
		goto bI
	}
	dS = 4679649031163478016
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dT
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hx
	Fn674(m, b+2656, b+752, b+736, b+720, 561236152)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hz
	kW = *(*int32)(unsafe.Add(a, _consts[104]))
	if kW != 0 {
		gq = float64(62328)
		goto bJ
	}
	kX = Fn954(m)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	gq = base.F64_convert_i32_u(kX)
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gq
	kZ = *(*int32)(unsafe.Add(a, _consts[101]))
	if kZ == 0 {
		goto bK
	}
	dU = 4679649580919291904
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dU
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hD
	Fn674(m, b+2656, b+704, b+688, b+672, 1324961726)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hF
	k1 = *(*int32)(unsafe.Add(a, _consts[105]))
	if k1 != 0 {
		gr = float64(62288)
		goto bL
	}
	k2 = Fn952(m)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	gr = base.F64_convert_i32_u(k2)
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gr
	k4 = *(*int32)(unsafe.Add(a, _consts[101]))
	if k4 == 0 {
		goto bM
	}
	dW = 4679650680430919680
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dW
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hJ
	Fn674(m, b+2656, b+656, b+640, b+624, -1711475521)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hL
	hM = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hM
	hN = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hN
	Fn1033(m, b+2656, b+608)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hP
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aO = base.I32_trunc_sat_f64_u(lZ)
	z = 0
bN:
	k7 = *(*int32)(unsafe.Add(a, uint32(A+aO)))
	if k7 <= z {
		goto bO
	}
	e = b + 2656
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = gb + aO
	k8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(k8) <= uint32(z) {
		goto bP
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(z) < uint32(k9) {
		goto bQ
	}
bP:
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dY
	*(*int64)(unsafe.Add(a, uint32(e))) = dY
b:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d0
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hQ
	if base.I32_wrap_i64(d0) != 0 {
		goto bR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aO)
	d1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d1
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hR
	Fn1095(m, b+2656, b+96, z)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hT
bR:
	lc = 0
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[106])) = ap
	ld = 8
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[107])) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	hU = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hV
	Fn836(m, b+2000, b+80, b+64)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hX
	am = b + 48
	lf = m.G0
	E = lf - 16
	m.G0 = E
	d2 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if 1 < uint64(d2+-1) {
		goto bS
	}
	gs = *(*float64)(unsafe.Add(a, uint32(am)))
	gt = float64(0)
	aQ = base.F64_gt(gs, gt) | base.F64_lt(gs, gt)
I:
	m.G0 = E + 16
	if aQ != 0 {
		goto bT
	}
	h0 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h0
	h1 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h1
	Fn630(m, b+1984, b+32)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	Fn801(m, b+2656, b+16, b)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
bT:
	z = z + 1
	goto bN
aa:
	i0 = Fn2003(m, ey, 37)
	a = m.M
	Z = i0
	goto ab
ac:
	i6 = Fn2003(m, eD, eB)
	a = m.M
	B = i6
	goto ad
c:
	G = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto s
ae:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
bU:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	eH = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bV:
	G = base.I64_extend_i32_u(eH) | -2212217395085312
	goto s
af:
	aX = 9221120237041090560
	goto ag
J:
	i7 = 0
	eF = Fn1981(m, i7, 4)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	at = eF + i8
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(f, float64(0))
	if uint64(aY) < 4294967296 {
		goto bW
	}
	eG = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eG
	eH = eF
	goto bV
bW:
	eG = 1
	goto bX
ah:
	aZ = -2243003720663040
	goto ai
d:
	H = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
aj:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
bY:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	eM = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bZ:
	H = base.I64_extend_i32_u(eM) | -2212217395085312
	goto t
ak:
	a5 = 9221120237041090560
	goto al
K:
	jb = 0
	eK = Fn1981(m, jb, 4)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	au = eK + jc
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(g, float64(0))
	if uint64(a6) < 4294967296 {
		goto b0
	}
	eL = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eL
	eM = eK
	goto bZ
b0:
	eL = 1
	goto b1
am:
	a7 = -2243003720663040
	goto an
a:
	return
ao:
	jh = Fn2003(m, eQ, eO)
	a = m.M
	y = jh
	goto ap
e:
	I = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
aq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
b2:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	eU = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
b3:
	I = base.I64_extend_i32_u(eU) | -2212217395085312
	goto u
ar:
	bf = 9221120237041090560
	goto as
L:
	ji = 0
	eS = Fn1981(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = eS + jj
	bg = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(h, float64(0))
	if uint64(bg) < 4294967296 {
		goto b4
	}
	eT = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = eT
	eU = eS
	goto b3
b4:
	eT = 1
	goto b5
at:
	bh = -2243003720663040
	goto au
f:
	J = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
av:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
b6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	eZ = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b7:
	J = base.I64_extend_i32_u(eZ) | -2212217395085312
	goto v
aw:
	bn = 9221120237041090560
	goto ax
M:
	jm = 0
	eX = Fn1981(m, jm, 4)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = eX + jn
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(i, float64(0))
	if uint64(bo) < 4294967296 {
		goto b8
	}
	eY = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = eY
	eZ = eX
	goto b7
b8:
	eY = 1
	goto b9
ay:
	bp = -2243003720663040
	goto az
g:
	K = bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
aA:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
ca:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	e4 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
cb:
	K = base.I64_extend_i32_u(e4) | -2212217395085312
	goto w
aB:
	bv = 9221120237041090560
	goto aC
N:
	jp = 0
	e2 = Fn1981(m, jp, 4)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = e2 + jq
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(j, float64(0))
	if uint64(bw) < 4294967296 {
		goto cc
	}
	e3 = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = e3
	e4 = e2
	goto cb
cc:
	e3 = 1
	goto cd
aD:
	bx = -2243003720663040
	goto aE
aF:
	jv = Fn2003(m, e8, e6)
	a = m.M
	w = jv
	goto aG
h:
	L = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto x
aH:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
ce:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	fc = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cf:
	L = base.I64_extend_i32_u(fc) | -2212217395085312
	goto x
aI:
	bE = 9221120237041090560
	goto aJ
O:
	jw = 0
	fa = Fn1981(m, jw, 4)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = fa + jx
	bF = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(k, float64(0))
	if uint64(bF) < 4294967296 {
		goto cg
	}
	fb = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fb
	fc = fa
	goto cf
cg:
	fb = 1
	goto ch
aK:
	bG = -2243003720663040
	goto aL
i:
	N = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto y
aM:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
ci:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	fh = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cj:
	N = base.I64_extend_i32_u(fh) | -2212217395085312
	goto y
aN:
	bM = 9221120237041090560
	goto aO
P:
	jA = 0
	ff = Fn1981(m, jA, 4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = ff + jB
	bN = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(l, float64(0))
	if uint64(bN) < 4294967296 {
		goto ck
	}
	fg = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fg
	fh = ff
	goto cj
ck:
	fg = 1
	goto cl
aP:
	bO = -2243003720663040
	goto aQ
j:
	O = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto z
aR:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
cm:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	fm = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cn:
	O = base.I64_extend_i32_u(fm) | -2212217395085312
	goto z
aS:
	bU = 9221120237041090560
	goto aT
Q:
	jD = 0
	fk = Fn1981(m, jD, 4)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = fk + jE
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(bV) < 4294967296 {
		goto co
	}
	fl = 2
cp:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fl
	fm = fk
	goto cn
co:
	fl = 1
	goto cp
aU:
	bW = -2243003720663040
	goto aV
k:
	P = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto A
aW:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cq
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
cq:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	fr = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cr:
	P = base.I64_extend_i32_u(fr) | -2212217395085312
	goto A
aX:
	b2 = 9221120237041090560
	goto aY
R:
	jG = 0
	fp = Fn1981(m, jG, 4)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = fp + jH
	b3 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(o, float64(0))
	if uint64(b3) < 4294967296 {
		goto cs
	}
	fq = 2
ct:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fq
	fr = fp
	goto cr
cs:
	fq = 1
	goto ct
aZ:
	b4 = -2243003720663040
	goto a0
a1:
	jM = Fn2003(m, fv, ft)
	a = m.M
	d = jM
	goto a2
l:
	Q = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto B
a3:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
cu:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	fz = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cv:
	Q = base.I64_extend_i32_u(fz) | -2212217395085312
	goto B
a4:
	cb = 9221120237041090560
	goto a5
S:
	jN = 0
	fx = Fn1981(m, jN, 4)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = fx + jO
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(p, float64(0))
	if uint64(cc) < 4294967296 {
		goto cw
	}
	fy = 2
cx:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = fy
	fz = fx
	goto cv
cw:
	fy = 1
	goto cx
a6:
	cd = -2243003720663040
	goto a7
m:
	R = cg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto C
a8:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
cy:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	fE = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cz:
	R = base.I64_extend_i32_u(fE) | -2212217395085312
	goto C
a9:
	cj = 9221120237041090560
	goto ba
T:
	jR = 0
	fC = Fn1981(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = fC + jS
	ck = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(q, float64(0))
	if uint64(ck) < 4294967296 {
		goto cA
	}
	fD = 2
cB:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = fD
	fE = fC
	goto cz
cA:
	fD = 1
	goto cB
bb:
	cl = -2243003720663040
	goto bc
n:
	S = co<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
bd:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
cC:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	fJ = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cD:
	S = base.I64_extend_i32_u(fJ) | -2212217395085312
	goto D
be:
	cr = 9221120237041090560
	goto bf
U:
	jU = 0
	fH = Fn1981(m, jU, 4)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = fH + jV
	cs = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(r, float64(0))
	if uint64(cs) < 4294967296 {
		goto cE
	}
	fI = 2
cF:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fI
	fJ = fH
	goto cD
cE:
	fI = 1
	goto cF
bg:
	ct = -2243003720663040
	goto bh
o:
	T = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto E
bi:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cG
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto o
	}
cG:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	fO = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cH:
	T = base.I64_extend_i32_u(fO) | -2212217395085312
	goto E
bj:
	cz = 9221120237041090560
	goto bk
V:
	jX = 0
	fM = Fn1981(m, jX, 4)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = fM + jY
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(s, float64(0))
	if uint64(cA) < 4294967296 {
		goto cI
	}
	fN = 2
cJ:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fN
	fO = fM
	goto cH
cI:
	fN = 1
	goto cJ
bl:
	cB = -2243003720663040
	goto bm
p:
	U = cE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto F
bn:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto p
	}
cK:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	fT = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cL:
	U = base.I64_extend_i32_u(fT) | -2212217395085312
	goto F
bo:
	cH = 9221120237041090560
	goto bp
W:
	j0 = 0
	fR = Fn1981(m, j0, 4)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = fR + j1
	cI = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(t, float64(0))
	if uint64(cI) < 4294967296 {
		goto cM
	}
	fS = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fS
	fT = fR
	goto cL
cM:
	fS = 1
	goto cN
bq:
	cJ = -2243003720663040
	goto br
bs:
	j6 = Fn2003(m, fX, fV)
	a = m.M
	C = j6
	goto bt
q:
	V = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto G
bu:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto q
	}
cO:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	f1 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cP:
	V = base.I64_extend_i32_u(f1) | -2212217395085312
	goto G
bv:
	cQ = 9221120237041090560
	goto bw
X:
	j7 = 0
	fZ = Fn1981(m, j7, 4)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = fZ + j8
	cR = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(u, float64(0))
	if uint64(cR) < 4294967296 {
		goto cQ
	}
	f0 = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = f0
	f1 = fZ
	goto cP
cQ:
	f0 = 1
	goto cR
bx:
	cS = -2243003720663040
	goto by
r:
	W = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto H
bz:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
cS:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	f6 = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cT:
	W = base.I64_extend_i32_u(f6) | -2212217395085312
	goto H
bA:
	cY = 9221120237041090560
	goto bB
Y:
	kb = 0
	f4 = Fn1981(m, kb, 4)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = f4 + kc
	cZ = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(v, float64(0))
	if uint64(cZ) < 4294967296 {
		goto cU
	}
	f5 = 2
cV:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = f5
	f6 = f4
	goto cT
cU:
	f5 = 1
	goto cV
bC:
	c0 = -2243003720663040
	goto bD
bE:
	kB = Fn2003(m, f9, 72)
	a = m.M
	D = kB
	goto bF
cW:
	Fn2001(m, 42, 69368)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn2001(m, 42, 69368)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn2001(m, 42, 69368)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn2001(m, 42, 69368)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn2001(m, 42, 69368)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn2001(m, 42, 69368)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn2001(m, 42, 69368)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn2001(m, 42, 69368)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn2001(m, 42, 69368)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn2001(m, 42, 69368)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn2001(m, 42, 69368)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	lj = 0
	h6 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h6
	lk = 8
	h7 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h7
	h8 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h8
	h9 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h9
	Fn666(m, b+2656, b+592, b+576)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, _consts[101]))
	if lm == 0 {
		goto c2
	}
	d3 = 4679490701489078272
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d3
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d6
	Fn674(m, b+2656, b+560, b+544, b+528, -199021106)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ib
	lo = *(*int32)(unsafe.Add(a, _consts[101]))
	if lo == 0 {
		goto c1
	}
	d7 = 4679607799477436416
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ea
	Fn674(m, b+2656, b+512, b+496, b+480, -1368812677)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	gc = 0
	ic = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ic
	id = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = id
	an = *(*int32)(unsafe.Add(a, _consts[108]))
	gd = Fn1981(m, gc, 6)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = gd + lq
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(ge))) = an + 60
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gd)
	lr = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lr == 0 {
		goto c0
	}
	eb = 4679652329698361344
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ec
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ec
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ii
	Fn674(m, b+2656, b+464, b+448, b+432, 492411378)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ik
	lt = *(*int32)(unsafe.Add(a, _consts[104]))
	if lt != 0 {
		gu = float64(62328)
		goto c3
	}
	lu = Fn954(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gu = base.F64_convert_i32_u(lu)
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gu
	gf = 0
	gg = Fn1981(m, gf, 6)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = gg + lw
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(gh))) = an + 61
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gg)
	ed = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ed
	ee = 4679653978965803008
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ee
	ef = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ed
	il = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = in
	Fn674(m, b+2656, b+416, b+400, b+384, -723495549)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	gi = 0
	io = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = io
	ip = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ip
	gj = Fn1981(m, gi, 6)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = gj + ly
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(gk))) = an + 62
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gj)
	lz = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lz == 0 {
		goto cZ
	}
	eg = 4679655628233244672
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eg
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eh
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	is = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = it
	Fn674(m, b+2656, b+368, b+352, b+336, 280507039)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iv
	lB = 0
	iw = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
	lC = 8
	ix = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ix
	ei = 4679657827256500224
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ei
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ej
	iy = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iy
	iz = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iz
	Fn671(m, b+2656, b+320, b+304, 1079421440)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iB
	lE = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lE == 0 {
		goto cY
	}
	ek = 4679656727744872448
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = el
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = el
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iF
	Fn674(m, b+2656, b+288, b+272, b+256, 156637649)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iH
	gl = 0
	iI = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iI
	iJ = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iJ
	gm = Fn1981(m, gl, 6)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, _consts[0]))
	gn = gm + lG
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(gn))) = an + 63
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gm)
	lH = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lH == 0 {
		goto cX
	}
	em = 4679658377012314112
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = em
	en = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = en
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = en
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iN
	Fn674(m, b+2656, b+240, b+224, b+208, 2022770350)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iP
	eo = 4679659476523941888
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	iQ = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iR
	Fn671(m, b+2656, b+192, b+176, 740530769)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	ao = b + 160
	lK = m.G0
	F = lK - 16
	m.G0 = F
	es = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if 1 < uint64(es+-1) {
		goto c4
	}
	gv = *(*float64)(unsafe.Add(a, uint32(ao)))
	gw = float64(0)
	aR = base.F64_gt(gv, gw) | base.F64_lt(gv, gw)
Z:
	m.G0 = F + 16
	if aR == 0 {
		goto c5
	}
	lM = *(*int32)(unsafe.Add(a, _consts[101]))
	if lM == 0 {
		goto cW
	}
	et = 4679660576035569664
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = et
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eu
	ev = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ev
	ew = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ew
	iU = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iV
	Fn674(m, b+2656, b+144, b+128, b+112, 1387444787)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
c5:
	m.G0 = b + 2800
	return
bQ:
	la = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = *(*int64)(unsafe.Add(a, uint32(gb+la+z<<3)))
	if x == 0 {
		dZ = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dZ
		*(*int64)(unsafe.Add(a, uint32(e))) = dZ
		goto b
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = x
		goto b
	}
	if x&4398046511104 != 0 {
		Fn1982(m, e, x)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto b
bS:
	if base.B2i32(d2 == 0) != 0 {
		aQ = 0
		goto I
	}
	hY = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(E))) = hZ
	lg = Fn1987(m, E)
	a = m.M
	aQ = lg
	goto I
c4:
	if base.B2i32(es == 0) != 0 {
		aR = 0
		goto Z
	}
	iS = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(F))) = iT
	lL = Fn1987(m, F)
	a = m.M
	aR = lL
	goto Z
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, aY, aZ, W, z, a0, a1, X, Y, A, Z, B, aa, ab, t, ac int64
	var ad, ae, a2, a3, a4, af, C, a5, a6, ag, ah, D, ai, E, aj, ak int64
	var u, al, am, an, a7, a8, a9, ba, d, ao, ap, F, bb, aq, bc, bd int64
	var ar, as int64
	var be, b, at, au, G, n, bf, e, o, bg, bh, bi, H, bj, v, I int32
	var f, bk, bl, bm, bn, bo, J, bp, bq, br, bs, av, w, K, g, bt int32
	var bu, bv, bw, bx, by, bz, h, p, bA, bB, bC, L, bD, x, N, i int32
	var bE, bF, bG, bH, bI, O, bJ, bK, bL, bM, q, aw, P, bN, r, c int32
	var s, bO, ax, y, bP, ay, az, bQ, bR, bS, aA, bT, Q, bU, bV, bW int32
	var R, bX, bY, aB, bZ, b0, b1, b2, aC, aD, b3, S, aE, b4, b5, b6 int32
	var b7, aF, aG, aH, aI, aJ, aK, aL, b8, aM, aN, aO, aP, aQ, b9, aR int32
	var aS, aT, aU, aV int32
	var j, ca, T, k, aW, U, aX, l float64
	_, _, _, _, _, _ = bh, bp, bs, bB, bJ, bM
	V = 0
	be = m.G0
	b = be - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	G = base.I32_trunc_sat_f64_s(j)
k:
	n = G << 2
	if uint32(n) < 8193 {
		goto l
	}
	bf = m.G0
	e = bf - 32
	m.G0 = e
	o = n
f:
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	if bg != 0 {
		goto m
	}
	Fn2005(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	at = 2147483647
o:
	if base.F64_ne(j, j) != 0 {
		goto p
	}
	au = at
q:
	G = au
	goto k
n:
	at = -2147483648
	goto o
p:
	au = 0
	goto q
b:
	aw = 2147483647
	if uint32(q) < uint32(aw) {
		goto r
	}
	P = aw
s:
	bN = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == bN {
		goto t
	}
	base.MemoryFill(m, r+P, int32(0), n)
t:
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ca)
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	if c == 0 {
		goto a
	}
	bO = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	if ax == bO {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(a8)
	if uint32(c) < uint32(ax) {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = int32(uint32(c) >> 5)
	az = bP + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ba^-1) == 0 {
		goto v
	}
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
v:
	if y < 1 {
		goto a
	}
	if uint32(y+-196) < 52 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>4)))))
	if aA == y&255 {
		goto a
	}
	if aA == 246 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[109]))
	Q = int32(uint32(c) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+Q))))
	switch bU + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = r + b2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 1 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = float64(0)
	S = 0
z:
	d = *(*int64)(unsafe.Add(a, uint32(r+b3+S<<3)))
	if d == -1 {
		goto A
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	b4 = Fn599(m, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(b4)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aF = b7 + -1
	k = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	aI = r + b6
	aJ = aH & aF
	aK = 2
	aL = aI + aJ<<(uint(aK)%32)
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(b8+1) < uint32(aK) {
		aR = aL
		goto F
	}
	aM = aJ
G:
	aN = 1
	aO = (aM + aN) & aF
	aP = 2
	aQ = aI + aO<<(uint(aP)%32)
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(aP) <= uint32(b9+aN) {
		aM = aO
		goto G
	}
	aR = aQ
F:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn2103(m, b+128, b+16, b)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aU = base.I32_trunc_sat_f64_s(l)
H:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
A:
	aV = S + 1
	if aV != aD {
		T = base.F64_add(T, float64(1))
		S = aV
		goto z
	}
y:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 144
	return
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[110]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[2]))))
	K = av * 12
	g = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(bt) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = g + w
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = 254
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(g)>>4)))) = uint8(bw)
	if w == bu {
		q = g
		goto b
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, by+g, bx, w)
	q = g
	goto b
J:
	q = J
	goto b
K:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	a2 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[113]))
	bs = Fn1975(m, br, 33561946, e)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = f + v
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = -2
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(f)>>4)))) = uint8(bm)
	if v == 0 {
		J = f
		goto c
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bo+f, bn, v)
	J = f
	goto c
m:
	bh = 0
	aY = *(*int64)(unsafe.Add(a, _consts[114]))
	aZ = *(*int64)(unsafe.Add(a, _consts[115]))
	W = aY + aZ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a0 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a0 < 51 {
		B = z
		goto M
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[118]))
	X = a1 << 1
	Y = 134217728
	if X < Y {
		goto N
	}
	A = Y
O:
	if z < A {
		goto P
	}
	Z = z
Q:
	B = Z
M:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(ab) < uint64(aa) {
		goto R
	}
	t = 0
S:
	ac = 1048576
	if uint64(ac) < uint64(t) {
		goto T
	}
	ad = ac
U:
	if uint64(t) < uint64(B) {
		goto V
	}
	ae = B
W:
	if W < ae {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, W)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bi = Fn2025(m, o, 0)
	a = m.M
	J = bi
	goto c
N:
	A = X
	goto O
P:
	Z = A
	goto Q
R:
	t = int64(uint64(aa-ab) >> 2)
	goto S
T:
	ad = t
	goto U
V:
	ae = ad
	goto W
Y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[110]))))
	bj = Fn2023(m, H)
	a = m.M
	if bj == 0 {
		goto K
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[2]))))
	I = H * 12
	f = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(bk) <= uint32(f) {
		o = v
		goto f
	}
	goto L
I:
	bz = m.G0
	h = bz - 32
	m.G0 = h
	p = w
i:
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if bA != 0 {
		goto Z
	}
	Fn2005(m)
	a = m.M
	goto i
aa:
	q = O
	goto b
ab:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	a7 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a7) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[113]))
	bM = Fn1975(m, bL, 33561946, h)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = i + x
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(i)>>4)))) = uint8(bG)
	if x == 0 {
		O = i
		goto d
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bI+i, bH, x)
	O = i
	goto d
Z:
	bB = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[114]))
	a4 = *(*int64)(unsafe.Add(a, _consts[115]))
	af = a3 + a4
	C = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a5 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a5 < 51 {
		E = C
		goto ad
	}
	a6 = *(*int64)(unsafe.Add(a, _consts[118]))
	ag = a6 << 1
	ah = 134217728
	if ag < ah {
		goto ae
	}
	D = ah
af:
	if C < D {
		goto ag
	}
	ai = C
ah:
	E = ai
ad:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(ak) < uint64(aj) {
		goto ai
	}
	u = 0
aj:
	al = 1048576
	if uint64(al) < uint64(u) {
		goto ak
	}
	am = al
al:
	if uint64(u) < uint64(E) {
		goto am
	}
	an = E
an:
	if af < an {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, af)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bC = Fn2025(m, p, 0)
	a = m.M
	O = bC
	goto d
ae:
	D = ag
	goto af
ag:
	ai = D
	goto ah
ai:
	u = int64(uint64(aj-ak) >> 2)
	goto aj
ak:
	am = u
	goto al
am:
	an = am
	goto an
ap:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[110]))))
	bD = Fn2023(m, L)
	a = m.M
	if bD == 0 {
		goto ab
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[2]))))
	N = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(bE) <= uint32(i) {
		p = x
		goto i
	}
	goto ac
r:
	P = q
	goto s
j:
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>4)))) = uint8(y)
	goto a
x:
	if c&8191 != 0 {
		goto a
	}
	goto j
w:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[119]))
	R = bW + Q*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bX&8 == bV {
		aB = Q
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aB = bY
aq:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	b0 = base.I32_rem_u_s(c-aB<<13, bZ)
	if b0 == 0 {
		goto j
	}
	goto a
B:
	if d&4398046511104 != 0 {
		aE = b + 128
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
C:
	return
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aG = 0
		goto ar
	}
	aW = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(U, float64(0)) != 0 {
		goto as
	}
	aX = U
at:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ar:
	aH = aG
	goto E
as:
	aX = base.F64_add(U, aW)
	goto at
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto au
	}
	aS = 2147483647
av:
	if base.F64_ne(l, l) != 0 {
		goto aw
	}
	aT = aS
ax:
	aU = aT
	goto H
au:
	aS = -2147483648
	goto av
aw:
	aT = 0
	goto ax
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aZ, b, a0, a1, ai, r, s, N, aj, a2, O, ak, al, am, a3, an int32
	var t, P, c, a4, a5, a6, a7, a8, h, ao, u, v, ap, aq, i, j int32
	var Q, a9, ba, bb, ar, as, at, au, bc, av, w, R, aw, bd, S, x int32
	var T, ax, be, U, ay, az, aA, bf, aB, y, V, d, bg, bh, bi, bj int32
	var bk, k, aC, z, A, aD, aE, e, l, W, bl, bm, bn, X, B, Y int32
	var aF, bo, Z, aG, aH, aI, bp, aJ, C, aa, f, bq, br, bs, bt, bu int32
	var n, aK, D, E, aL, aM, F, o, ab, bv, bw, bx, aN, aO, by, ac int32
	var G, ad, aP, bz, ae, aQ, aR, aS, bA, aT, H, af, g, bB, bC, bD int32
	var bE, bF, p, aU, I, J, aV, aW, K, q, ag, bG, bH, bI, aX int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ah, aY, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, L float64
	aZ = m.G0
	b = aZ - 192
	m.G0 = b
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	Fn808(m, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 != 0 {
		goto l
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		aX = l0
		goto m
	}
l:
	L = *(*float64)(unsafe.Add(a, uint32(l7)))
	ah = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aY = ah & 4294967295
	if aY != 0 {
		goto n
	}
	ai = base.I32_trunc_sat_f64_u(L)
	if ai == 0 {
		w = l0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	if ai != 0 {
		goto g
	}
	w = l0
b:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn624(m, w, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	x = S + aw
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = T + 1
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ax <= be {
		e = aw
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ay = ax << 1
	az = ay << (uint(U) % 32)
	aA = int32(int64(az) + int64(int32(12)))
	if uint32(aA) < 8193 {
		goto o
	}
	bf = Fn2003(m, aA, 0)
	a = m.M
	k = bf
c:
	aC = 2147483647
	if uint32(k) < uint32(aC) {
		goto p
	}
	z = aC
q:
	A = S + z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	aD = T << (uint(U&31) % 32)
	if aD == 0 {
		e = z
		goto h
	}
	aE = 12
	base.MemoryCopy(m, A+aE, x+aE, aD)
	e = z
h:
	l = R + e
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bl == 0 {
		goto r
	}
	bm = 58
	*(*uint16)(unsafe.Add(a, uint32(l+W<<1)+12)) = uint16(bm)
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	if aY != 0 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		aN = e
		goto u
	}
t:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	B = X + e
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = Y + 1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aF <= bo {
		F = e
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = aF << 1
	aH = aG << (uint(Z) % 32)
	aI = int32(int64(aH) + int64(int32(12)))
	if uint32(aI) < 8193 {
		goto v
	}
	bp = Fn2003(m, aI, 0)
	a = m.M
	n = bp
d:
	aK = 2147483647
	if uint32(n) < uint32(aK) {
		goto w
	}
	D = aK
x:
	E = X + D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	aL = Y << (uint(Z&31) % 32)
	if aL == 0 {
		F = D
		goto i
	}
	aM = 12
	base.MemoryCopy(m, E+aM, B+aM, aL)
	F = D
i:
	o = R + F
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv == 0 {
		goto y
	}
	bw = 32
	*(*uint16)(unsafe.Add(a, uint32(o+ab<<1)+12)) = uint16(bw)
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	aN = F
u:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = Fn714(m, aN, b+64, b+48, b+32, l6, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ac + aO
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = ad + 1
	bz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aP <= bz {
		K = aO
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aQ = aP << 1
	aR = aQ << (uint(ae) % 32)
	aS = int32(int64(aR) + int64(int32(12)))
	if uint32(aS) < 8193 {
		goto A
	}
	bA = Fn2003(m, aS, 0)
	a = m.M
	p = bA
e:
	aU = 2147483647
	if uint32(p) < uint32(aU) {
		goto B
	}
	I = aU
C:
	J = ac + I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	aV = ad << (uint(ae&31) % 32)
	if aV == 0 {
		K = I
		goto j
	}
	aW = 12
	base.MemoryCopy(m, J+aW, G+aW, aV)
	K = I
j:
	q = R + K
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bG == 0 {
		goto D
	}
	bH = 44
	*(*uint16)(unsafe.Add(a, uint32(q+ag<<1)+12)) = uint16(bH)
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	aX = K
m:
	m.G0 = b + 192
	return aX
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + l0
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = N + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aj <= a2 {
		i = l0
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ak = aj << 1
	al = ak << (uint(O) % 32)
	am = int32(int64(al) + int64(int32(12)))
	if uint32(am) < 8193 {
		goto F
	}
	a3 = Fn2003(m, am, 0)
	a = m.M
	h = a3
f:
	ao = 2147483647
	if uint32(h) < uint32(ao) {
		goto G
	}
	u = ao
H:
	v = r + u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	ap = N << (uint(O&31) % 32)
	if ap == 0 {
		i = u
		goto k
	}
	aq = 12
	base.MemoryCopy(m, v+aq, s+aq, ap)
	i = u
k:
	j = r + i
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 == 0 {
		goto I
	}
	ba = 10
	*(*uint16)(unsafe.Add(a, uint32(j+Q<<1)+12)) = uint16(ba)
J:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + ar
	if l6 < ar {
		w = i
		goto b
	}
	as = i
	at = l6
K:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	au = Fn623(m, as, b+96)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	av = at + -1
	if av != 0 {
		as = au
		at = av
		goto K
	}
	w = au
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	goto g
F:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(al)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[2]))))
	P = an * 12
	c = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(a4) <= uint32(c) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = c + t
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = 254
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(c)>>4)))) = uint8(a7)
	if t == a5 {
		h = c
		goto f
	}
	base.MemoryFill(m, r+c, int32(0), t)
	h = c
	goto f
L:
	a8 = Fn2003(m, t, 0)
	a = m.M
	h = a8
	goto f
G:
	u = h
	goto H
I:
	bb = 10
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+12)) = uint8(bb)
	goto J
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(az)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[2]))))
	V = aB * 12
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(bg) <= uint32(d) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = d + y
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = 254
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(d)>>4)))) = uint8(bj)
	if y == bh {
		k = d
		goto c
	}
	base.MemoryFill(m, S+d, int32(0), y)
	k = d
	goto c
M:
	bk = Fn2003(m, y, 0)
	a = m.M
	k = bk
	goto c
p:
	z = k
	goto q
r:
	bn = 58
	*(*uint8)(unsafe.Add(a, uint32(l+W)+12)) = uint8(bn)
	goto s
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aH)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	aa = aJ * 12
	f = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(bq) <= uint32(f) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = f + C
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = 254
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(f)>>4)))) = uint8(bt)
	if C == br {
		n = f
		goto d
	}
	base.MemoryFill(m, X+f, int32(0), C)
	n = f
	goto d
N:
	bu = Fn2003(m, C, 0)
	a = m.M
	n = bu
	goto d
w:
	D = n
	goto x
y:
	bx = 32
	*(*uint8)(unsafe.Add(a, uint32(o+ab)+12)) = uint8(bx)
	goto z
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aR)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[2]))))
	af = aT * 12
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(bB) <= uint32(g) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = g + H
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if H == bC {
		p = g
		goto e
	}
	base.MemoryFill(m, ac+g, int32(0), H)
	p = g
	goto e
O:
	bF = Fn2003(m, H, 0)
	a = m.M
	p = bF
	goto e
B:
	I = p
	goto C
D:
	bI = 44
	*(*uint8)(unsafe.Add(a, uint32(q+ag)+12)) = uint8(bI)
	goto E
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, bA, eZ, e0, bB, e1, e2, bC, e3, e4, e5, e6, e7, e8, az int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, bD, bE, fq, fr, fs, ft, bF, fu, fv, fw, fx, fy, fz, aA, fA int64
	var bG, fB, fC, bH, bI, bJ, fD, fE, bK, fF, fG, aB, fH, fI, fJ, bL int64
	var e, bM, fK, fL, fM, fN, bN, bO, fO, fP, bP, fQ, fR, bQ, fS, fT int64
	var fU, fV, fW, bR, fX, fY, fZ, bS, f0, f1, f2, f3, f4, f5, f6, aC int64
	var f7, f8, z, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, bT, bU, bV, bW, gn, gp, gq, gr, bX, bY, gs, gt, bZ, gu, gv int64
	var b0, gw, gx, gy, gz, gA, b1, gB, gC, aD, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, gO, aE, gP, aF, gQ, gR, b2, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, b3, g1, g2, g3, g4, g5, g6, g7, g8, b4, g9 int64
	var ha, b5, hb, hc, aG, hd, he, hf, hg, hh, hi, hj, hk, aH, hl, hm int64
	var hn, ho int64
	var hp, b, f, n, d, i, U, aI, aJ, p, b6, b7, b8, b9, V, ca int32
	var hq, hr, cb, cc, A, aK, hs, cd, ht, ce, aL, aM, W, cf, cg, ch int32
	var X, aN, Y, hu, ci, B, cj, ck, hv, cl, cm, hw, cn, aO, hx, hy int32
	var co, aP, cp, cq, C, cr, hz, hA, aQ, aR, aS, hB, cs, hC, q, hD int32
	var ct, cu, hE, hF, hG, Z, aT, hH, hI, cv, cw, cx, cy, cz, aa, hJ int32
	var aU, aV, hK, cA, cB, hL, ab, cC, hM, cD, cE, hN, cF, aW, D, hO int32
	var cG, aX, cH, hP, cI, E, hQ, cJ, hR, cK, cL, cM, hS, cN, cO, hT int32
	var cP, cQ, hU, hV, hW, cR, hX, hY, aY, hZ, h0, h1, aZ, h2, h3, cS int32
	var h4, h5, h6, h7, h8, cT, h9, ia, ib, cU, cV, cW, ic, cX, cY, a0 int32
	var id, ie, ig, ih, ii, ij, ik, cZ, c, r, ac, il, a1, F, c0, c1 int32
	var c2, c3, ad, c4, im, in, c5, c6, G, a2, io, c7, ip, c8, c9, iq int32
	var da, ae, ir, a3, a4, af, db, dc, is, ag, a5, ah, it, dd, H, de int32
	var df, iu, dg, dh, iv, di, a6, iw, ix, dj, a7, dk, dl, I, dm, iy int32
	var iz, a8, a9, ba, iA, dn, iB, s, iC, do, iD, iE, iF, ai, bb, iG int32
	var iH, dp, dq, dr, ds, dt, aj, iI, bc, bd, iJ, du, dv, iK, ak, dw int32
	var iL, dx, dy, iM, dz, dA, be, dB, iN, iO, iP, dC, iQ, dD, iR, iS int32
	var iT, dE, iU, iV, dF, iW, iX, t, dG, dH, bf, u, al, iY, bg, J int32
	var dI, am, dJ, iZ, i0, dK, dL, K, bh, i1, dM, i2, dN, dO, i3, dP int32
	var an, i4, bi, bj, ao, dQ, dR, i5, ap, bk, aq, i6, dS, L, dT, dU int32
	var i7, dV, dW, i8, dX, bl, i9, ja, dY, bm, dZ, d0, N, d1, jb, jc int32
	var bn, bo, bp, jd, d2, je, v, jf, d3, jg, d4, jh, ar, bq, ji, jj int32
	var d5, d6, d7, d8, d9, as, jk, br, bs, jl, ea, eb, jm, ec, at, jn int32
	var ed, ee, jo, ef, eg, bt, eh, jp, jq, jr, ei, js, ej, jt, ju, ek int32
	var el, au, jv, em, av, en, eo, jw, ep, O, eq, jx, er, es, jy, jz int32
	var jA, jB, bu, jC, et, P, eu, aw, ev, ew, jD, ex, ey, jE, ez, eA int32
	var jF, eB, jG, bv, jH, jI, jJ, ax, jK, jL, jM, jN, jO, Q, j, eC int32
	var eD, jP, eE, eF, eG, jQ, eH, eI, jR, eJ, eK, jS, jT, jU, eL, jV int32
	var jW, bw, jX, jY, jZ, bx, j0, j1, eM, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, l, o, w, ka, eN, kb, g, eO, kc, eP, h, kd, R, x, ke float64
	var kf, kg, eQ, eR, kh, eS, by, ki, S, y, kj, eT, kk, kl, eU, eV float64
	var eW, eX, bz, km, ay, kn, eY float64
	T = 0
	hp = m.G0
	b = hp - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	j9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(j9)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 7 {
		goto d
	}
	if f == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = d + f
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if U != 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = aI * 20
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b6 = aJ + p
	if base.I32_wrap_i64(k) != 5 {
		goto ad
	}
	if aJ < 1 {
		goto i
	}
	b7 = base.I32_trunc_sat_f64_u(l)
	b8 = 2147483647
	if uint32(b7) < uint32(b8) {
		goto ae
	}
	b9 = b8
af:
	V = p
ag:
	ca = d + V
	hq = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if hq != b9 {
		goto ah
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ca+18))))
	if hr&255 == 5 {
		q = V
		goto k
	}
ah:
	cb = V + 20
	if cb < b6 {
		V = cb
		goto ag
	}
d:
	if n != 33 {
		goto ai
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	Fn665(m, b+1104, b+48, b+32, b+16, b)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(kb, float64(0)) != 0 {
		goto aj
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
f:
	m.G0 = b + 1120
	return
q:
	Fn2001(m, 42, 4656)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2001(m, 42, 4816)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2001(m, 42, 4776)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2001(m, 42, 4736)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cZ = base.I32_trunc_sat_f64_u(eP)
	if cZ == 0 {
		goto an
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = c + cZ
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if ac != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eP
	il = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = il * 20
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c0 = a1 + F
	if base.I32_wrap_i64(e) != 5 {
		goto ap
	}
	if a1 < 1 {
		goto c
	}
	c1 = base.I32_trunc_sat_f64_u(h)
	c2 = 2147483647
	if uint32(c1) < uint32(c2) {
		goto aq
	}
	c3 = c2
ar:
	ad = F
as:
	c4 = c + ad
	im = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	if im != c3 {
		goto at
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(c4+18))))
	if in&255 == 5 {
		s = ad
		goto l
	}
at:
	c5 = ad + 20
	if c5 < c0 {
		ad = c5
		goto as
	}
c:
	if n != 7 {
		goto au
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bQ
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fS
	dB = base.I32_wrap_i64(bQ)
	if dB == 7 {
		goto v
	}
	if dB != 33 {
		goto av
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fU
	Fn664(m, b+1088, b+512)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
w:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fZ
aw:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f9
	if z == 0 {
		goto j
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if z != 7 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(eR) == 0 {
		goto j
	}
ax:
	dF = base.I32_wrap_i64(z)
	if dF == 7 {
		bT = z
		eS = eR
		goto x
	}
	if dF != 33 {
		goto ay
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gh
	Fn665(m, b+1104, b+480, b+464, b+448, b+432)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto f
y:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fG
	Fn662(m, b+1104, b+768)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fH
	if base.I32_wrap_i64(aB) == 7 {
		bL = aB
		goto u
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fJ
	goto f
z:
	kc = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(kc) != 0 {
		goto q
	}
	goto y
o:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bK
	goto z
aj:
	Fn2001(m, 42, 51592)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(bF) == 7 {
		bL = bF
		goto u
	}
	if 11 < uint32(n+-80) {
		goto az
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fz
	Fn659(m, l0, b+752, b+736, b+720)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto f
m:
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e8
	hO = *(*int32)(unsafe.Add(a, _consts[64]))
	ka = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cG = d + base.I32_trunc_sat_f64_u(ka)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+6)))
	if aX != 0 {
		goto aA
	}
	cH = cG + 12
aB:
	hP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if aX != 0 {
		goto aC
	}
	cI = 20
aD:
	E = D + -1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+hP+cI*E+16))))
	if hQ&9 != 8 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eN = *(*float64)(unsafe.Add(a, uint32(l3)))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if hR != 0 {
		goto aE
	}
	cK = d + cJ + E*20
	*(*uint8)(unsafe.Add(a, uint32(cK)+17)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(cK)+8)) = eN
aF:
	if uint32(base.I32_wrap_i64(az)) < 3 {
		goto h
	}
	hS = 0
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	if cN == hS {
		goto h
	}
	cO = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cN) {
		goto aG
	}
	hT = *(*int32)(unsafe.Add(a, _consts[8]))
	cP = int32(uint32(f) >> 5)
	cQ = hT + cP&134217472 + cP&224
	e9 = *(*int64)(unsafe.Add(a, uint32(cQ)))
	fa = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if e9&(int64(1)<<(uint(base.I64_extend_i32_u(cO))%64))&(fa^-1) == 0 {
		goto aH
	}
aG:
	hU = *(*int32)(unsafe.Add(a, _consts[7]))
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(f)>>9)))) = uint8(hV)
aH:
	hW = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(hW+cO))))
	if cR == 7 {
		goto h
	}
	if cR == 246 {
		goto h
	}
	hX = 7
	hY = *(*int32)(unsafe.Add(a, _consts[109]))
	aY = int32(uint32(f) >> 13)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+aY))))
	switch hZ + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
h:
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fc
	goto f
i:
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e6
	goto e
A:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aK
	}
	cF = 2147483647
aL:
	if base.F64_ne(w, w) != 0 {
		goto aM
	}
	aW = cF
aN:
	if aW != 0 {
		D = aW
		goto m
	}
	goto d
ac:
	if base.I32_wrap_i64(k) != 5 {
		goto aO
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cu == 0 {
		goto i
	}
	hE = 0
	hF = *(*int32)(unsafe.Add(a, _consts[64]))
	hG = *(*int32)(unsafe.Add(a, uint32(d+hF+U*24)+8))
	Z = hG + d + 17
	aT = hE
aP:
	hH = *(*int32)(unsafe.Add(a, uint32(Z+-5)))
	if hH != base.I32_trunc_sat_f64_u(l) {
		goto aQ
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hI&255 == 5 {
		goto aR
	}
aQ:
	cv = aT + 1
	if cu != cv {
		Z = Z + 12
		aT = cv
		goto aP
	}
	goto d
k:
	if q == 0 {
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(q-hD), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto A
	}
	ct = base.I32_trunc_sat_f64_s(w)
	if ct != 0 {
		D = ct
		goto m
	}
	goto d
ad:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cc&8 != 0 {
		goto aS
	}
	if aJ < 1 {
		goto i
	}
	A = p
aT:
	aK = d + A
	hs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if hs != l4 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if cd == base.I32_trunc_sat_f64_u(l) {
		q = A
		goto k
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(aK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bA
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e0
	ht = Fn2093(m, b+912, b+896)
	a = m.M
	if ht != 0 {
		q = A
		goto k
	}
aU:
	ce = A + 20
	if ce < b6 {
		A = ce
		goto aT
	}
	goto d
ae:
	b9 = b7
	goto af
aS:
	if cc&32 == 0 {
		goto aV
	}
	aL = d + p
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	W = aM & 31
	cf = int32(1) << (uint(aM) % 32)
	if cf < 16 {
		X = 0
		goto B
	}
	if 15 < uint32(W) {
		goto aW
	}
	o = base.F64_convert_i32_u(int32(5) << (uint(W) % 32))
aX:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto C
	}
	X = base.I32_trunc_sat_f64_s(o)
B:
	aN = int32(int64(aL) + int64(int32(20)<<(uint(aM)%32)))
	if X == 0 {
		goto aY
	}
	base.MemoryFill(m, aN, int32(0), X)
aY:
	if aI < 1 {
		goto aZ
	}
	Y = 0
a0:
	hu = *(*int32)(unsafe.Add(a, uint32(aL+Y*20)))
	ci = hu
a1:
	B = ci & int32(int64(int32(2)<<(uint(W)%32))+int64(int32(-1)))
	if cf < 32769 {
		goto a2
	}
	cj = 2
	ck = aN + int32(uint32(B)>>(uint(cj)%32))*20 + B<<(uint(cj)%32)&12
	hv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if hv != 0 {
		goto D
	}
	cl = Y + 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	aO = cl
a3:
	if aO != aI {
		Y = aO
		goto a0
	}
aZ:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	hy = hx & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(hy)
aV:
	co = d + p
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(co)+19)))
	cp = int32(int64(co) + int64(int32(20)<<(uint(aP)%32)))
	cq = l4
a4:
	C = cq & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aP)%32) < 32769 {
		goto a5
	}
	cr = 2
	hz = *(*int32)(unsafe.Add(a, uint32(cp+int32(uint32(C)>>(uint(cr)%32))*20+C<<(uint(cr)%32)&12)))
	aQ = hz
a6:
	if aQ == 0 {
		goto d
	}
	aR = p + -20 + aQ*20
	aS = d + aR
	hB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hB != l4 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cs == base.I32_trunc_sat_f64_u(l) {
		q = aR
		goto k
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cs)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e2
	hC = Fn2093(m, b+944, b+928)
	a = m.M
	if hC != 0 {
		q = aR
		goto k
	}
a7:
	cq = C + 1
	goto a4
C:
	if base.F64_lt(o, float64(0)) != 0 {
		goto a8
	}
	cg = 2147483647
a9:
	if base.F64_ne(o, o) != 0 {
		goto ba
	}
	ch = cg
bb:
	X = ch
	goto B
aW:
	o = base.F64_convert_i32_s(int32(10) << (uint(W) % 32))
	goto aX
a8:
	cg = -2147483648
	goto a9
ba:
	ch = 0
	goto bb
bc:
	cn = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(cn)
	aO = cn
	goto a3
D:
	ci = B + 1
	goto a1
a2:
	cm = aN + B>>3*20 + B<<1&14
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if hw == 0 {
		goto bc
	}
	goto D
a5:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cp+C>>3*20+C<<1&14))))
	aQ = hA
	goto a6
aR:
	D = aT + 1
	goto m
aO:
	if U == 1 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	cx = U * 24
	cy = cw + cx
	cz = d + cy
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+6)))
	if 11 < uint32(aa) {
		goto bd
	}
	if aa == 0 {
		goto i
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	aU = d + hJ + 8
	aV = 0
be:
	hK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hK == l4 {
		goto bf
	}
	cA = aV + 1
	if aa != cA {
		aU = aU + 12
		aV = cA
		goto be
	}
	goto d
E:
	hM = *(*int32)(unsafe.Add(a, uint32(d+cC+cx)+8))
	cD = d + hM + ab*12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == base.I32_trunc_sat_f64_u(l) {
		D = ab
		goto m
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(cD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cE)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e4
	hN = Fn2093(m, b+976, b+960)
	a = m.M
	if hN != 0 {
		D = ab
		goto m
	}
	goto d
bf:
	ab = aV + 1
	cC = cw
	goto E
bd:
	cB = Fn1188(m, cy, aa, l4)
	a = m.M
	if cB == 0 {
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, _consts[64]))
	ab = cB
	cC = hL
	goto E
aK:
	cF = -2147483648
	goto aL
aM:
	aW = 0
	goto aN
aA:
	cH = d + hO + aX*24 + 8
	goto aB
aC:
	cI = 12
	goto aD
aE:
	cL = d + cJ
	cM = E << 3
	*(*float64)(unsafe.Add(a, uint32(cL+cM+E&-8+8))) = eN
	*(*uint8)(unsafe.Add(a, uint32(cL+E+cM&-64))) = uint8(az)
	goto aF
F:
	h6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(h6+int32(uint32(f)>>4)))) = uint8(hX)
	goto h
aJ:
	if f&8191 != 0 {
		goto h
	}
	goto F
aI:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[119]))
	aZ = h1 + aY*12
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	if h2&8 == h0 {
		cS = aY
		goto bg
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cS = h3
bg:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	h5 = base.I32_rem_u_s(f-cS<<13, h4)
	if h5 == 0 {
		goto F
	}
	goto h
ai:
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fo
	if n != 9 {
		goto e
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = h8 + f
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+20)))
	if h9 != 0 {
		goto e
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp&4294967167 != 67 {
		goto e
	}
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bD
	bE = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bE
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	ia = Fn2093(m, b+880, b+864)
	a = m.M
	if ia == 0 {
		goto e
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ib != 1 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(g, base.F64_trunc(g)) != 0 {
		goto e
	}
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto bh
	}
	if base.F64_lt(base.F64_div(float64(1), g), float64(0)) != 0 {
		goto e
	}
bh:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto G
	}
	cW = base.I32_trunc_sat_f64_s(g)
bi:
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cW
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto f
a:
	return
G:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bj
	}
	cU = 2147483647
bk:
	if base.F64_ne(g, g) != 0 {
		goto bl
	}
	cV = cU
bm:
	cW = cV
	goto bi
bj:
	cU = -2147483648
	goto bk
bl:
	cV = 0
	goto bm
az:
	if n != 36 {
		goto y
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fA
	a0 = Fn802(m, b+848)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if a0 == -1 {
		goto bn
	}
	if !(a0 < cY) {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(a0)
	bI = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bJ
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fE
	Fn697(m, b+992, b+832, b+816)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ii != 0 {
		goto q
	}
	goto z
bn:
	if base.I32_wrap_i64(aA) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eO
	ie = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_trunc_sat_f64_u(eO))))
	if ie != 6 {
		goto o
	}
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bG
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fC
	bH = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	ig = Fn2093(m, b+800, b+784)
	a = m.M
	if ig == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(cY)
	goto q
H:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hk
	kn = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	j = base.I32_trunc_sat_f64_u(kn)
	eC = c + j
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eY = *(*float64)(unsafe.Add(a, uint32(l3)))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(eC)+6)))
	if jP != 0 {
		goto bo
	}
	eE = c + eD + Q*20
	*(*uint8)(unsafe.Add(a, uint32(eE)+17)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(eE)+8)) = eY
bp:
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto g
	}
	if j == 0 {
		goto g
	}
	jQ = 0
	eH = *(*int32)(unsafe.Add(a, _consts[6]))
	if eH == jQ {
		goto g
	}
	eI = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eH) {
		goto bq
	}
	jR = *(*int32)(unsafe.Add(a, _consts[8]))
	eJ = int32(uint32(j) >> 5)
	eK = jR + eJ&134217472 + eJ&224
	hl = *(*int64)(unsafe.Add(a, uint32(eK)))
	hm = *(*int64)(unsafe.Add(a, uint32(eK)+16))
	if hl&(int64(1)<<(uint(base.I64_extend_i32_u(eI))%64))&(hm^-1) == 0 {
		goto br
	}
bq:
	jS = *(*int32)(unsafe.Add(a, _consts[7]))
	jT = 1
	*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(j)>>9)))) = uint8(jT)
br:
	jU = *(*int32)(unsafe.Add(a, _consts[5]))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(jU+eI))))
	if eL == 7 {
		goto g
	}
	if eL == 246 {
		goto g
	}
	jV = 7
	jW = *(*int32)(unsafe.Add(a, _consts[109]))
	bw = int32(uint32(j) >> 13)
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(jW+bw))))
	switch jX + -1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
g:
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ho
	goto f
j:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g8
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b4
	eB = base.I32_wrap_i64(b4)
	if eB == 7 {
		goto I
	}
	if eB != 33 {
		goto bu
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ha
	Fn791(m, b+1104, b+128)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(b5+-1) {
		goto bv
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	eV = float64(0)
	ay = base.F64_convert_i32_u(base.F64_gt(eU, eV) | base.F64_lt(eU, eV) ^ 1)
r:
	if base.F64_ne(ay, float64(0)) != 0 {
		goto ak
	}
bw:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hi
	jN = Fn719(m, b+80, b+64, l4, 14)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	Q = jN
	goto H
J:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g0
	kl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	eu = c + base.I32_trunc_sat_f64_u(kl)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eu)+6)))
	ev = eu + 12
	if aw != 0 {
		goto bx
	}
	ew = ev
by:
	jD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if aw != 0 {
		goto bz
	}
	ex = 20
bA:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c+jD+ex*P+16))))
	if ey&1 == 0 {
		goto bB
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ev)))
	if aw != 0 {
		goto bC
	}
	ez = P*20 + 8
bD:
	eA = *(*int32)(unsafe.Add(a, uint32(c+ez+jE)+4))
	if eA == 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(eA)
	b3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b3
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g5
	Fn1300(m, b+1104, b+288, b+272, b+256)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g7
	goto f
s:
	jC = *(*int32)(unsafe.Add(a, _consts[64]))
	et = jC
	P = bu + -1
	goto J
bE:
	Fn2001(m, 42, 4656)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn2001(m, 42, 4736)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2001(m, 42, 4704)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gR
	jv = *(*int32)(unsafe.Add(a, _consts[64]))
	kk = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	em = c + base.I32_trunc_sat_f64_u(kk)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(em)+6)))
	en = em + 12
	if av != 0 {
		goto bG
	}
	eo = en
bH:
	jw = *(*int32)(unsafe.Add(a, uint32(eo)))
	if av != 0 {
		goto bI
	}
	ep = 20
bJ:
	O = au + -1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c+jw+ep*O+16))))
	if eq&1 == 0 {
		goto bK
	}
	jx = *(*int32)(unsafe.Add(a, uint32(en)))
	if av != 0 {
		goto bL
	}
	er = O*20 + 8
bM:
	es = *(*int32)(unsafe.Add(a, uint32(c+er+jx)+4))
	if es == 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(es)
	b2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gW
	Fn1300(m, b+1104, b+592, b+576, b+560)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gY
	goto f
bN:
	au = bb + 1
	goto p
K:
	if be != 0 {
		au = be
		goto p
	}
	goto c
L:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bO
	}
	dz = 2147483647
bP:
	if base.F64_ne(x, x) != 0 {
		goto bQ
	}
	dA = dz
bR:
	be = dA
	goto K
ao:
	if base.I32_wrap_i64(e) != 5 {
		goto bS
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if do == 0 {
		goto c
	}
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[64]))
	iF = *(*int32)(unsafe.Add(a, uint32(c+iE+ac*24)+8))
	ai = iF + c + 17
	bb = iD
bT:
	iG = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	if iG != base.I32_trunc_sat_f64_u(h) {
		goto bU
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if iH&255 == 5 {
		goto bN
	}
bU:
	dp = bb + 1
	if do != dp {
		ai = ai + 12
		bb = dp
		goto bT
	}
	goto c
l:
	if s == 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-iC), float64(20)), float64(1))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto L
	}
	be = base.I32_trunc_sat_f64_s(x)
	goto K
ap:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c6&8 != 0 {
		goto bV
	}
	if a1 < 1 {
		goto c
	}
	G = F
bW:
	a2 = c + G
	io = *(*int32)(unsafe.Add(a, uint32(a2)))
	if io != l4 {
		goto bX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if c7 == base.I32_trunc_sat_f64_u(h) {
		s = G
		goto l
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(a2+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(c7)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fL
	ip = Fn2093(m, b+624, b+608)
	a = m.M
	if ip != 0 {
		s = G
		goto l
	}
bX:
	c8 = G + 20
	if c8 < c0 {
		G = c8
		goto bW
	}
	goto c
aq:
	c3 = c1
	goto ar
bV:
	if c6&32 == 0 {
		goto bY
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fN
	c9 = b + 1104
	iq = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	kd = *(*float64)(unsafe.Add(a, uint32(b+672)))
	ae = da + base.I32_trunc_sat_f64_u(kd)
	ir = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a3 = da + ir
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+19)))
	af = a4 & 31
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	dc = int32(1) << (uint(a4) % 32)
	if dc < 16 {
		ag = iq
		goto M
	}
	if 15 < uint32(af) {
		goto bZ
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
b0:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto N
	}
	ag = base.I32_trunc_sat_f64_s(R)
M:
	a5 = int32(int64(a3) + int64(int32(20)<<(uint(a4)%32)))
	if ag == 0 {
		goto b1
	}
	base.MemoryFill(m, a5, int32(0), ag)
b1:
	if db < 1 {
		goto b2
	}
	ah = 0
b3:
	it = *(*int32)(unsafe.Add(a, uint32(a3+ah*20)))
	dd = it
b4:
	H = dd & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if dc < 32769 {
		goto b5
	}
	de = 2
	df = a5 + int32(uint32(H)>>(uint(de)%32))*20 + H<<(uint(de)%32)&12
	iu = *(*int32)(unsafe.Add(a, uint32(df)))
	if iu != 0 {
		goto O
	}
	dg = ah + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	a6 = dg
b6:
	if a6 != db {
		ah = a6
		goto b3
	}
b2:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(c9))) = bN
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = bN
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ix = iw & 223
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(ix)
bY:
	dj = c + F
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+19)))
	dk = int32(int64(dj) + int64(int32(20)<<(uint(a7)%32)))
	dl = l4
b7:
	I = dl & int32(int64(int32(2)<<(uint(a7)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a7)%32) < 32769 {
		goto b8
	}
	dm = 2
	iy = *(*int32)(unsafe.Add(a, uint32(dk+int32(uint32(I)>>(uint(dm)%32))*20+I<<(uint(dm)%32)&12)))
	a8 = iy
b9:
	if a8 == 0 {
		goto c
	}
	a9 = F + -20 + a8*20
	ba = c + a9
	iA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if iA != l4 {
		goto ca
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if dn == base.I32_trunc_sat_f64_u(h) {
		s = a9
		goto l
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dn)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fP
	iB = Fn2093(m, b+656, b+640)
	a = m.M
	if iB != 0 {
		s = a9
		goto l
	}
ca:
	dl = I + 1
	goto b7
N:
	is = Fn1990(m, R)
	a = m.M
	ag = is
	goto M
bZ:
	R = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto b0
cb:
	di = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(dh))) = uint16(di)
	a6 = di
	goto b6
O:
	dd = H + 1
	goto b4
b5:
	dh = a5 + H>>3*20 + H<<1&14
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	if iv == 0 {
		goto cb
	}
	goto O
b8:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(dk+I>>3*20+I<<1&14))))
	a8 = iz
	goto b9
bS:
	if ac == 1 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, _consts[64]))
	dr = ac * 24
	ds = dq + dr
	dt = c + ds
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+6)))
	if 11 < uint32(aj) {
		goto cc
	}
	if aj == 0 {
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	bc = c + iI + 8
	bd = 0
cd:
	iJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if iJ == l4 {
		goto ce
	}
	du = bd + 1
	if aj != du {
		bc = bc + 12
		bd = du
		goto cd
	}
	goto c
P:
	iL = *(*int32)(unsafe.Add(a, uint32(c+dw+dr)+8))
	dx = c + iL + ak*12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy == base.I32_trunc_sat_f64_u(h) {
		au = ak
		goto p
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(dx+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dy)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fR
	iM = Fn2093(m, b+704, b+688)
	a = m.M
	if iM == 0 {
		goto c
	}
	au = ak
	goto p
ce:
	ak = bd + 1
	dw = dq
	goto P
cc:
	dv = Fn1188(m, ds, aj, l4)
	a = m.M
	if dv == 0 {
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = dv
	dw = iK
	goto P
bO:
	dz = -2147483648
	goto bP
bQ:
	dA = 0
	goto bR
au:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f0
	dD = base.I32_wrap_i64(bS)
	if dD == 7 {
		goto Q
	}
	if dD != 33 {
		goto cf
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f2
	Fn664(m, b+1088, b+544)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aC = f3
	eQ = kf
cg:
	if base.I32_wrap_i64(aC) == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eQ
ch:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f8
	goto aw
v:
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dC = c + base.I32_trunc_sat_f64_u(ke)
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(dC)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fX
	iQ = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(iQ)
	goto w
av:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fW
	Fn662(m, b+1104, b+496)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iP == 7 {
		goto v
	}
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bR
	goto w
R:
	Fn1039(m, b+1104, n)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto ch
Q:
	kg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dE = c + base.I32_trunc_sat_f64_u(kg)
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(dE)+5)))
	iU = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	aC = f6
	eQ = base.F64_convert_i32_s(iU)
	goto cg
cf:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f5
	Fn662(m, b+1104, b+528)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iT != 7 {
		goto R
	}
	goto Q
x:
	t = base.I32_trunc_sat_f64_u(h)
	dG = 2147483647
	if uint32(t) < uint32(dG) {
		goto ci
	}
	dH = dG
cj:
	bU = e & 4294967295
	bV = bT
	by = eS
ck:
	bf = base.I32_trunc_sat_f64_u(by)
	if bf == 0 {
		goto b
	}
	u = c + bf
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if al != 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = by
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = iY * 20
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dI = bg + J
	if bU != 5 {
		goto cm
	}
	if bg < 1 {
		goto b
	}
	am = J
cn:
	dJ = c + am
	iZ = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	if iZ != dH {
		goto co
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+18))))
	if i0&255 == 5 {
		v = am
		goto n
	}
co:
	dK = am + 20
	if dK < dI {
		am = dK
		goto cn
	}
b:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b0
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gw
	eh = base.I32_wrap_i64(b0)
	if eh == 7 {
		goto S
	}
	if eh != 33 {
		goto cp
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gy
	Fn664(m, b+1088, b+240)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
T:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	ej = base.I32_wrap_i64(aD)
	if ej == 7 {
		aF = aD
		goto U
	}
	if ej != 33 {
		goto cq
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	Fn665(m, b+1104, b+208, b+192, b+176, b+160)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	goto f
ay:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gl
	Fn662(m, b+1008, b+416)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	kh = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bT = gm
	eS = kh
	goto x
ci:
	dH = t
	goto cj
V:
	if bt != 0 {
		bu = bt
		goto s
	}
	goto b
W:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cr
	}
	ef = 2147483647
cs:
	if base.F64_ne(y, y) != 0 {
		goto ct
	}
	eg = ef
cu:
	bt = eg
	goto V
cl:
	if bU != 5 {
		goto cv
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if d3 == 0 {
		goto b
	}
	jg = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[64]))
	jh = *(*int32)(unsafe.Add(a, uint32(c+d4+al*24)+8))
	ar = c + 17 + jh
	bq = jg
cw:
	ji = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if ji != t {
		goto cx
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jj&255 == 5 {
		et = d4
		P = bq
		goto J
	}
cx:
	d5 = bq + 1
	if d3 != d5 {
		ar = ar + 12
		bq = d5
		goto cw
	}
	goto b
n:
	if v == 0 {
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(v-jf), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bt = base.I32_trunc_sat_f64_s(y)
	goto V
cm:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dL&8 != 0 {
		goto cy
	}
	if bg < 1 {
		goto b
	}
	K = J
cz:
	bh = c + K
	i1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if i1 != l4 {
		goto cA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if dM == t {
		v = K
		goto n
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(bh+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dM)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bW
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gp
	i2 = Fn2093(m, b+320, b+304)
	a = m.M
	if i2 != 0 {
		v = K
		goto n
	}
cA:
	dN = K + 20
	if dN < dI {
		K = dN
		goto cz
	}
	goto b
cy:
	if dL&32 == 0 {
		goto cB
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gr
	dO = b + 1104
	i3 = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	ki = *(*float64)(unsafe.Add(a, uint32(b+368)))
	an = dP + base.I32_trunc_sat_f64_u(ki)
	i4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bi = dP + i4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+19)))
	ao = bj & 31
	dQ = *(*int32)(unsafe.Add(a, uint32(an)))
	dR = int32(1) << (uint(bj) % 32)
	if dR < 16 {
		ap = i3
		goto X
	}
	if 15 < uint32(ao) {
		goto cC
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
cD:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	ap = base.I32_trunc_sat_f64_s(S)
X:
	bk = int32(int64(bi) + int64(int32(20)<<(uint(bj)%32)))
	if ap == 0 {
		goto cE
	}
	base.MemoryFill(m, bk, int32(0), ap)
cE:
	if dQ < 1 {
		goto cF
	}
	aq = 0
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(bi+aq*20)))
	dS = i6
cH:
	L = dS & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if dR < 32769 {
		goto cI
	}
	dT = 2
	dU = bk + int32(uint32(L)>>(uint(dT)%32))*20 + L<<(uint(dT)%32)&12
	i7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if i7 != 0 {
		goto Z
	}
	dV = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	bl = dV
cJ:
	if bl != dQ {
		aq = bl
		goto cG
	}
cF:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(dO))) = bX
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = bX
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	ja = i9 & 223
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(ja)
cB:
	dY = c + J
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+19)))
	dZ = int32(int64(dY) + int64(int32(20)<<(uint(bm)%32)))
	d0 = l4
cK:
	N = d0 & int32(int64(int32(2)<<(uint(bm)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bm)%32) < 32769 {
		goto cL
	}
	d1 = 2
	jb = *(*int32)(unsafe.Add(a, uint32(dZ+int32(uint32(N)>>(uint(d1)%32))*20+N<<(uint(d1)%32)&12)))
	bn = jb
cM:
	if bn == 0 {
		goto b
	}
	bo = J + -20 + bn*20
	bp = c + bo
	jd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jd != l4 {
		goto cN
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if d2 == t {
		v = bo
		goto n
	}
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(d2)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bY
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gt
	je = Fn2093(m, b+352, b+336)
	a = m.M
	if je != 0 {
		v = bo
		goto n
	}
cN:
	d0 = N + 1
	goto cK
Y:
	i5 = Fn1990(m, S)
	a = m.M
	ap = i5
	goto X
cC:
	S = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto cD
cO:
	dX = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(dW))) = uint16(dX)
	bl = dX
	goto cJ
Z:
	dS = L + 1
	goto cH
cI:
	dW = bk + L>>3*20 + L<<1&14
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	if i8 == 0 {
		goto cO
	}
	goto Z
cL:
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(dZ+N>>3*20+N<<1&14))))
	bn = jc
	goto cM
cv:
	if al == 1 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[64]))
	d7 = al * 24
	d8 = d6 + d7
	d9 = c + d8
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+6)))
	if 11 < uint32(as) {
		goto cP
	}
	if as == 0 {
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	br = c + jk + 8
	bs = 0
cQ:
	jl = *(*int32)(unsafe.Add(a, uint32(br)))
	if jl == l4 {
		goto cR
	}
	ea = bs + 1
	if as != ea {
		br = br + 12
		bs = ea
		goto cQ
	}
	goto b
aa:
	jn = *(*int32)(unsafe.Add(a, uint32(c+ec+d7)+8))
	ed = c + jn + at*12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if ee == t {
		bu = at
		goto s
	}
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ed+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(ee)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gv
	jo = Fn2093(m, b+400, b+384)
	a = m.M
	if jo == 0 {
		goto b
	}
	bu = at
	goto s
cR:
	ec = d6
	at = bs + 1
	goto aa
cP:
	eb = Fn1188(m, d8, as, l4)
	a = m.M
	if eb == 0 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, _consts[64]))
	ec = jm
	at = eb
	goto aa
cr:
	ef = -2147483648
	goto cs
ct:
	eg = 0
	goto cu
S:
	kj = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ei = c + base.I32_trunc_sat_f64_u(kj)
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(ei)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gB
	js = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(js)
	goto T
cp:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gA
	Fn662(m, b+1104, b+224)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if jr == 7 {
		goto S
	}
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b1
	goto T
U:
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ek = base.I32_trunc_sat_f64_u(eT)
	if ek == bf {
		goto j
	}
	el = 0
	if base.B2i32(aF == 7)&base.B2i32(ek == el) == el {
		bV = aF
		by = eT
		goto ck
	}
	goto j
cq:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gO
	Fn662(m, b+1104, b+144)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
	if aE == 0 {
		goto j
	}
	aF = aE
	goto U
bK:
	if eq&8 == 0 {
		goto bE
	}
	Q = O
	goto H
bG:
	eo = c + jv + av*24 + 8
	goto bH
bI:
	ep = 12
	goto bJ
bL:
	er = O<<3 + O&-8 + 8
	goto bM
bB:
	if ey&8 == 0 {
		goto al
	}
	goto j
bx:
	ew = c + et + aw*24 + 8
	goto by
bz:
	ex = 12
	goto bA
bC:
	ez = P<<3 + P&-8 + 8
	goto bD
I:
	km = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(km))+4)))
	ay = base.F64_convert_i32_u(jM & 1)
	goto r
bu:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = he
	Fn662(m, b+1088, b+96)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if jL != 7 {
		goto bw
	}
	goto I
bv:
	if base.B2i32(b5 == 0) != 0 {
		ay = base.F64_convert_i32_u(int32(1))
		goto r
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	bv = b + 112
	aG = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	if aG != 1 {
		goto cS
	}
	eW = *(*float64)(unsafe.Add(a, uint32(bv)))
	eX = float64(0)
	ax = base.F64_gt(eW, eX) | base.F64_lt(eW, eX)
t:
	ay = base.F64_convert_i32_u(base.B2i32(ax == 0))
	goto r
cS:
	bz = *(*float64)(unsafe.Add(a, uint32(bv)))
	if aG&-129 == 67 {
		jH = 0
		jI = *(*int32)(unsafe.Add(a, _consts[0]))
		jJ = *(*int32)(unsafe.Add(a, uint32(jI+base.I32_trunc_sat_f64_u(bz))))
		ax = base.B2i32(jJ != jH)
		goto t
	}
	if aG == 4 {
		ax = base.F64_ne(bz, float64(0))
		goto t
	}
	ax = base.B2i32(base.I32_trunc_sat_f64_u(bz) != 0)
	goto t
bo:
	eF = c + eD
	eG = Q << 3
	*(*float64)(unsafe.Add(a, uint32(eF+eG+Q&-8+8))) = eY
	*(*uint8)(unsafe.Add(a, uint32(eF+Q+eG&-64))) = uint8(aH)
	goto bp
ab:
	j4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(j)>>4)))) = uint8(jV)
	goto g
bt:
	if j&8191 != 0 {
		goto g
	}
	goto ab
bs:
	jY = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[119]))
	bx = jZ + bw*12
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
	if j0&8 == jY {
		eM = bw
		goto cT
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	eM = j1
cT:
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	j3 = base.I32_rem_u_s(j-eM<<13, j2)
	if j3 == 0 {
		goto ab
	}
	goto g
	goto g
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aL, o, db, dc, dd, de, df, dg, r, bd, E, be, dh, di, s int64
	var bf, aM, aN, dj, dk, bg, dl, dm, bh, bi, dn, do, aO, bj, bk, dp int64
	var dq, bl, bm, bn, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, bo, V int64
	var dR, dS, dT, t, bp, dU, dV, dW, dX, dY, bq, dZ, d0, br, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, bs, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, u, bt, W, aP, eC, eD, aQ, v, eE, eF, eG, eH int64
	var bu, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, e, bv int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, bw, fp int64
	var fq, fr, fs, F, bx, ft, fu, fv, fw, fx, by, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga int64
	var gb, b, aR, gc, c, X, bz, bA, G, gd, ge, bB, Y, H, gf, Z int32
	var bC, aa, bD, aS, gg, gh, bE, gi, gj, gk, aT, gl, gm, gn, ab, gp int32
	var gq, bF, bG, ac, gr, gs, gt, bH, ad, I, bI, gu, ae, bJ, gv, af int32
	var aU, bK, bL, bM, bN, ag, gw, bO, bP, gx, gy, bQ, bR, gz, w, bS int32
	var n, gA, gB, gC, gD, bT, B, gE, gF, gG, bU, gH, gI, bV, bW, ah int32
	var gJ, gK, gL, bX, ai, J, bY, gM, aj, bZ, gN, ak, aV, b0, b1, b2 int32
	var b3, al, gO, b4, b5, gP, gQ, b6, aW, gR, am, b7, p, an, b8, aX int32
	var gS, gT, b9, ca, C, gU, gV, gW, cb, gX, cc, ao, cd, gY, ap, aq int32
	var aY, ce, cf, cg, ch, aZ, gZ, g0, g1, g2, g3, g4, ci, cj, ar, g5 int32
	var g6, g7, ck, as, K, cl, g8, at, cm, g9, au, a0, cn, co, cp, cq int32
	var av, ha, cr, cs, hb, hc, ct, cu, hd, he, hf, hg, q, hh, hi, hj int32
	var a1, aw, ax, a2, ay, D, a3, az, cv, hk, cw, hl, hm, hn, a4, ho int32
	var cx, cy, cz, L, cA, a5, hp, cB, hq, hr, hs, ht, hu, cC, cD, cE int32
	var hv, cF, cG, cH, aA, hw, hx, hy, cI, aB, N, cJ, hz, aC, cK, hA int32
	var aD, a6, cL, cM, cN, cO, aE, hB, cP, cQ, hC, hD, cR, cS, cT, cU int32
	var hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, cV, cW, cX, cY, a7, hP, O, hQ, hR, x, P float64
	var hS, aF, f, cZ, a8, c0, c1, aG, hT, Q, hU, hV, c2, hW, hX, y float64
	var R, hY, aH, g, c3, a9, c4, hZ, h, ba, c5, aI, i, h0, j, h1 float64
	var S, h2, z, T, h3, aJ, k, c6, bb, c7, h4, U, c8, h5, h6, h7 float64
	var h8, A, h9, aK, l, c9, bc, da float64
	d = 0
	gb = m.G0
	b = gb - 1424
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == d {
		goto D
	}
	hK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aL != 7 {
		goto al
	}
	hL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(hL) == 0 {
		goto D
	}
al:
	aR = base.I32_wrap_i64(aL)
	if uint32(aR+-1) < 2 {
		goto E
	}
	if aR == 195 {
		goto E
	}
	if aR != 67 {
		goto am
	}
E:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = o
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dc
	Fn1133(m, b+1232, b+1152, b+1136, b+1120)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
an:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dg
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	X = c + base.I32_trunc_sat_f64_u(hK)
	bz = *(*int32)(unsafe.Add(a, uint32(X)))
	if bz < 1 {
		goto ao
	}
	bA = bz
	G = 0
ap:
	if uint32(bA) <= uint32(G) {
		goto m
	}
	gd = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(gd) <= uint32(G) {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(X)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+ge+G<<3)))
	if r == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(r) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = E
	be = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	if E == 0 {
		goto c
	}
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Y = base.I32_trunc_sat_f64_u(hM)
	if E != 7 {
		goto ar
	}
	if Y == 0 {
		goto c
	}
ar:
	H = base.I32_wrap_i64(E)
	switch H + -33 {
	case 0:
		goto as
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto o
	case 3, 34:
		goto F
	case 39:
		goto at
	default:
	}
	if H != 195 {
		goto o
	}
F:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	Fn678(m, b+1344, b+304, 7)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	am = c + base.I32_trunc_sat_f64_u(hZ)
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b7 < 1 {
		goto c
	}
	p = c + Y
	an = 0
	b8 = b7
	aX = c
au:
	if uint32(b8) <= uint32(an) {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gS) <= uint32(an) {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = *(*int64)(unsafe.Add(a, uint32(aX+gT)))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = u
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eD
	if base.I32_wrap_i64(W) != 1 {
		goto aw
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	switch H + -67 {
	case 0:
		goto G
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto ax
	case 5:
		goto ay
	case 14:
		goto az
	default:
	}
	if H == 195 {
		goto G
	}
ax:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	Fn656(m, b+1408, b+192, b+176)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
f:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	e = eU
	j = h0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = j
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if g4 != 1 {
		goto aA
	}
	ci = base.I32_wrap_i64(bv)
	switch ci + -72 {
	case 0:
		goto aB
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aC
	case 9:
		goto aD
	default:
	}
	if ci == 0 {
		goto aE
	}
aC:
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fc
	Fn659(m, b+1408, b+32, b+16, b)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
e:
	ct = an + 1
	cu = *(*int32)(unsafe.Add(a, uint32(am)))
	if ct < cu {
		an = ct
		b8 = cu
		aX = aX + 8
		goto au
	}
c:
	cT = G + 1
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if cT < cU {
		bA = cU
		G = cT
		goto ap
	}
ao:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	m.G0 = b + 1424
	return
aF:
	Fn2001(m, 42, 46288)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn2001(m, 42, 46288)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn2001(m, 42, 46288)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2001(m, 42, 46288)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2001(m, 42, 5024)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = de
	goto an
a:
	return
aI:
	Fn2001(m, 42, 46288)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bd
	goto n
aq:
	if r&4398046511104 != 0 {
		bB = b + 1408
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto n
H:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fk
	Fn662(m, b+1360, b+544)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if hg != 7 {
		goto c
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	q = c + base.I32_trunc_sat_f64_u(h4)
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if hh != 0 {
		goto aJ
	}
	hi = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = hi
aK:
	if a1 < 1 {
		goto c
	}
	aw = 0
	ax = aw
	a2 = 8
	ay = aw
	D = aw
	a3 = aw
aL:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if az != 0 {
		goto aM
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c+(ay+cv)+16))))
	if hk&4 == 0 {
		goto I
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fm
	cw = c + cv + D*20
	cx = cw
	cy = cw + 18
aN:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	L = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	U = base.F64_convert_i32_s(L)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(cz) & 255
	if az != 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = c + (ay + cA)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if hp&1 == 0 {
		goto aP
	}
	cC = cA
	cD = D*20 + 8
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	cE = *(*int32)(unsafe.Add(a, uint32(c+cD+cC)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(cE)
	if cE != 0 {
		goto aR
	}
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bw
g:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fx
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if cz&255 != 1 {
		goto aS
	}
	cG = base.I32_wrap_i64(by)
	switch cG + -72 {
	case 0:
		goto aT
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aU
	case 9:
		goto aV
	default:
	}
	if cG == 0 {
		goto aH
	}
aU:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fY
	Fn659(m, b+1264, b+352, b+336, b+320)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
r:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f8
I:
	cR = 8
	cS = D + 1
	if a1 != cS {
		ax = ax + 12
		a2 = a2 + cR
		ay = ay + 20
		D = cS
		a3 = a3 + cR
		goto aL
	}
	goto c
aW:
	Fn2001(m, 42, 46288)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if 11 < uint32(H+-80) {
		goto H
	}
	goto F
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 72
	c1 = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c1
	w = c + Y
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if bS < 1 {
		goto H
	}
	n = 0
aX:
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(gA) <= uint32(n) {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(gB) <= uint32(n) {
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int64)(unsafe.Add(a, uint32(c+gC+n<<3)))
	if dQ == 0 {
		goto s
	}
	aG = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aG
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bo
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dT
	Fn1032(m, b+1328, b+1104, b+1088)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = c1
	if -1 < n {
		B = n
		goto aY
	}
	if base.F64_gt(aG, float64(0)) != 0 {
		goto aZ
	}
	bT = 0
a0:
	B = bT
aY:
	if 2147483646 < uint32(B) {
		goto J
	}
	if base.F64_ne(aG, base.F64_convert_i32_u(B)) != 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(gE) <= uint32(B) {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(gF) <= uint32(B) {
		goto t
	}
	gG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+gG+B<<3)))
	if t == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(t) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = t
u:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d0
a2:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if gI != 1 {
		goto a3
	}
	bV = base.I32_wrap_i64(br)
	switch bV + -72 {
	case 0:
		goto a4
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a5
	case 9:
		goto a6
	default:
	}
	if bV == 0 {
		goto aG
	}
a5:
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = en
	Fn659(m, b+1408, b+912, b+896, b+880)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ep
v:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ez
s:
	b6 = n + 1
	if b6 < n {
		goto a7
	}
	aW = b6
a8:
	if aW < bS {
		n = aW
		goto aX
	}
	goto o
as:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = di
	Fn860(m, b+1344, b+864)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	Z = c + base.I32_trunc_sat_f64_u(hN)
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bC < 1 {
		goto c
	}
	aa = 0
	bD = bC
	aS = c
a9:
	if uint32(bD) <= uint32(aa) {
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(gg) <= uint32(aa) {
		goto w
	}
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aS+gh)))
	if s == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(s) {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = s
x:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aM
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	Fn818(m, b+1296, b+848, b+832)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if gj != 0 {
		goto bb
	}
	hO = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(hO) == 0 {
		goto b
	}
bb:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bg
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dm
	bh = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	Fn671(m, b+1280, b+816, b+800, -2091850227)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bi+-1) {
		goto bc
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto K
	}
b:
	bQ = aa + 1
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bQ < bR {
		aa = bQ
		bD = bR
		aS = aS + 8
		goto a9
	}
	goto c
bd:
	Fn2001(m, 42, 46288)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bf
	goto x
ba:
	if s&4398046511104 != 0 {
		bE = b + 1408
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto x
K:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bk
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dq
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bm
	Fn661(m, b+1248, b+768, b+752, b+736)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if gq != 1 {
		goto be
	}
	bF = base.I32_wrap_i64(bn)
	switch bF + -72 {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bg
	case 9:
		goto bh
	default:
	}
	if bF == 0 {
		goto aF
	}
bg:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dJ
	Fn659(m, b+1408, b+592, b+576, b+560)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto b
bc:
	if bi == 0 {
		goto b
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = do
	aT = b + 784
	aO = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if aO != 1 {
		goto bi
	}
	cX = *(*float64)(unsafe.Add(a, uint32(aT)))
	cY = float64(0)
	ab = base.F64_gt(cX, cY) | base.F64_lt(cX, cY)
y:
	if ab == 0 {
		goto b
	}
	goto K
bi:
	a7 = *(*float64)(unsafe.Add(a, uint32(aT)))
	if aO&-129 == 67 {
		gl = 0
		gm = *(*int32)(unsafe.Add(a, _consts[0]))
		gn = *(*int32)(unsafe.Add(a, uint32(gm+base.I32_trunc_sat_f64_u(a7))))
		ab = base.B2i32(gn != gl)
		goto y
	}
	if aO == 4 {
		ab = base.F64_ne(a7, float64(0))
		goto y
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto y
be:
	if bn == 0 {
		goto bd
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dP
	Fn659(m, b+1408, b+720, b+704, b+688)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
bh:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dz != 1 {
		goto bj
	}
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	x = hQ
bk:
	P = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto L
	}
	ad = base.I32_trunc_sat_f64_u(P)
bl:
	if base.F64_ne(P, base.F64_convert_i32_u(ad)) != 0 {
		goto b
	}
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	I = c + base.I32_trunc_sat_f64_u(hS)
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if bI != -1 {
		ag = bI
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bJ = gu - ae + c
	gv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gv&2147483647 == 2147483646 {
		ag = 0
		goto z
	}
	aF = float64(0)
	af = *(*int32)(unsafe.Add(a, uint32(bJ+-4)))
	if af < 0 {
		f = aF
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if -1 < aU {
		goto bm
	}
	if af < ae {
		f = aF
		goto h
	}
	bK = af - ae
	if 0 <= bK {
		bL = bK
		goto M
	}
	f = aF
h:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto N
	}
	ag = base.I32_trunc_sat_f64_s(f)
z:
	if uint32(ag) <= uint32(ad) {
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bo:
	*(*uint8)(unsafe.Add(a, uint32(c+gw+ad)+4)) = uint8(bP)
	goto b
bf:
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	O = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto O
	}
	ac = base.I32_trunc_sat_f64_u(O)
bp:
	if 2147483646 < uint32(ac) {
		goto P
	}
	if base.F64_ne(O, base.F64_convert_i32_u(ac)) != 0 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	Fn2077(m, base.I32_trunc_sat_f64_u(hP), ac, b+608)
	a = m.M
	goto b
O:
	if base.F64_gt(O, float64(0)) != 0 {
		goto bq
	}
	bG = 0
br:
	ac = bG
	goto bp
bq:
	bG = -1
	goto br
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dy
	Fn659(m, b+1408, b+656, b+640, b+624)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto b
bj:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if gs != 1 {
		goto bs
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dB
bt:
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	x = hR
	goto bk
bs:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dD
	Fn749(m, b+1408, b+672)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto bt
L:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bu
	}
	bH = 0
bv:
	ad = bH
	goto bl
bu:
	bH = -1
	goto bv
M:
	f = base.F64_convert_i32_u(bL)
	goto h
bm:
	if af < aU+ae {
		f = aF
		goto h
	}
	bL = aU
	goto M
N:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bw
	}
	bM = 2147483647
bx:
	if base.F64_ne(f, f) != 0 {
		goto by
	}
	bN = bM
bz:
	ag = bN
	goto z
bw:
	bM = -2147483648
	goto bx
by:
	bN = 0
	goto bz
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bO = 0
		goto bA
	}
	cZ = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), cZ)), x)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto bB
	}
	c0 = a8
bC:
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
bA:
	bP = bO
	goto bo
bB:
	c0 = base.F64_add(a8, cZ)
	goto bC
aZ:
	bT = -1
	goto a0
t:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bq
	goto u
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aG
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bp
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dW
	Fn656(m, b+1408, b+1072, b+1056)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dY
	goto a2
a1:
	if t&4398046511104 != 0 {
		bU = b + 1408
		*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto u
a3:
	if br == 0 {
		goto aW
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ev
	Fn659(m, b+1408, b+1040, b+1024, b+1008)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ex
	goto v
a6:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if eb != 1 {
		goto bD
	}
	hW = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	y = hW
bE:
	R = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	ai = base.I32_trunc_sat_f64_u(R)
bF:
	if base.F64_ne(R, base.F64_convert_i32_u(ai)) != 0 {
		goto R
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	J = c + base.I32_trunc_sat_f64_u(hY)
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if bY != -1 {
		al = bY
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bZ = gM - aj + c
	gN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gN&2147483647 == 2147483646 {
		al = 0
		goto A
	}
	aH = float64(0)
	ak = *(*int32)(unsafe.Add(a, uint32(bZ+-4)))
	if ak < 0 {
		g = aH
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < aV {
		goto bG
	}
	if ak < aj {
		g = aH
		goto i
	}
	b0 = ak - aj
	if 0 <= b0 {
		b1 = b0
		goto S
	}
	g = aH
i:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto T
	}
	al = base.I32_trunc_sat_f64_s(g)
A:
	if uint32(al) <= uint32(ai) {
		goto R
	}
	gO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
bI:
	*(*uint8)(unsafe.Add(a, uint32(c+gO+ai)+4)) = uint8(b5)
R:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eh
	goto v
a4:
	hT = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto U
	}
	ah = base.I32_trunc_sat_f64_u(Q)
bJ:
	if 2147483646 < uint32(ah) {
		goto V
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(ah)) != 0 {
		goto V
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d2
	Fn2077(m, base.I32_trunc_sat_f64_u(hT), ah, b+928)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bs = d3
	c2 = hU
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = c2
	goto v
U:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto bL
	}
	bW = 0
bM:
	ah = bW
	goto bJ
bL:
	bW = -1
	goto bM
V:
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d9
	Fn659(m, b+1408, b+976, b+960, b+944)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	hV = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bs = ea
	c2 = hV
	goto bK
bD:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if gK != 1 {
		goto bN
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ed
bO:
	hX = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	y = hX
	goto bE
bN:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ef
	Fn749(m, b+1408, b+992)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto bO
Q:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bP
	}
	bX = 0
bQ:
	ai = bX
	goto bF
bP:
	bX = -1
	goto bQ
S:
	g = base.F64_convert_i32_u(b1)
	goto i
bG:
	if ak < aV+aj {
		g = aH
		goto i
	}
	b1 = aV
	goto S
T:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bR
	}
	b2 = 2147483647
bS:
	if base.F64_ne(g, g) != 0 {
		goto bT
	}
	b3 = b2
bU:
	al = b3
	goto A
bR:
	b2 = -2147483648
	goto bS
bT:
	b3 = 0
	goto bU
bH:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		b4 = 0
		goto bV
	}
	c3 = float64(4.294967296e+09)
	a9 = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), c3)), y)
	if base.F64_lt(a9, float64(0)) != 0 {
		goto bW
	}
	c4 = a9
bX:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c4))
bV:
	b5 = b4
	goto bI
bW:
	c4 = base.F64_add(a9, c3)
	goto bX
a7:
	aW = 2147483647
	goto a8
bY:
	Fn2001(m, 42, 46288)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bt
	goto q
av:
	if u&4398046511104 != 0 {
		b9 = b + 1408
		*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
G:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eT
	Fn697(m, b+1408, b+256, b+240)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto f
aw:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	Fn656(m, b+1408, b+288, b+272)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto f
az:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto W
	}
	ao = base.I32_trunc_sat_f64_u(h)
bZ:
	c5 = float64(0)
	bu = 0
	if base.F64_ne(h, base.F64_convert_i32_u(ao)) != 0 {
		e = bu
		j = c5
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if cd != -1 {
		aZ = cd
		goto X
	}
	aI = float64(0)
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c+(gY-ap)+-4)))
	if aq < 0 {
		i = aI
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < aY {
		goto b0
	}
	if aq < ap {
		i = aI
		goto j
	}
	ce = aq - ap
	if 0 <= ce {
		cf = ce
		goto Y
	}
	i = aI
j:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	aZ = base.I32_trunc_sat_f64_s(i)
X:
	if uint32(aZ) <= uint32(ao) {
		e = bu
		j = c5
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+gZ+ao)+4)))
	e = 1
	j = base.F64_convert_i32_u(g0)
	goto d
ay:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	C = base.I32_trunc_sat_f64_u(h)
b1:
	if 2147483646 < uint32(C) {
		goto ab
	}
	if base.F64_ne(h, base.F64_convert_i32_u(C)) != 0 {
		goto ab
	}
	ba = float64(0)
	aQ = 0
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(gU) <= uint32(C) {
		e = aQ
		j = ba
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(gV) <= uint32(C) {
		e = aQ
		j = ba
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+gW+C<<3)))
	if v == 0 {
		e = aQ
		j = ba
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto b2
	}
	e = 1
	j = base.F64_reinterpret_i64(v)
	goto d
aa:
	if base.F64_gt(h, float64(0)) != 0 {
		goto b3
	}
	ca = 0
b4:
	C = ca
	goto b1
b3:
	ca = -1
	goto b4
ab:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eH
	Fn656(m, b+1408, b+224, b+208)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto f
b2:
	if v&4398046511104 != 0 {
		cb = b + 1408
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto f
	}
	e = int64(uint64(v)>>43) & 255
	j = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
W:
	if base.F64_gt(h, float64(0)) != 0 {
		goto b5
	}
	cc = 0
b6:
	ao = cc
	goto bZ
b5:
	cc = -1
	goto b6
Y:
	i = base.F64_convert_i32_u(cf)
	goto j
b0:
	if aq < aY+ap {
		i = aI
		goto j
	}
	cf = aY
	goto Y
Z:
	if base.F64_lt(i, float64(0)) != 0 {
		goto b7
	}
	cg = 2147483647
b8:
	if base.F64_ne(i, i) != 0 {
		goto b9
	}
	ch = cg
ca:
	aZ = ch
	goto X
b7:
	cg = -2147483648
	goto b8
b9:
	ch = 0
	goto ca
aA:
	if bv == 0 {
		goto bY
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fi
	Fn659(m, b+1408, b+160, b+144, b+128)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto e
aD:
	if e == 1 {
		z = j
		goto cb
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if g6 != 1 {
		goto cc
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e4
cd:
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	z = h2
cb:
	T = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	as = base.I32_trunc_sat_f64_u(T)
ce:
	if base.F64_ne(T, base.F64_convert_i32_u(as)) != 0 {
		goto e
	}
	h3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	K = c + base.I32_trunc_sat_f64_u(h3)
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if cl != -1 {
		av = cl
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	at = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cm = g8 - at + c
	g9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if g9&2147483647 == 2147483646 {
		av = 0
		goto B
	}
	aJ = float64(0)
	au = *(*int32)(unsafe.Add(a, uint32(cm+-4)))
	if au < 0 {
		k = aJ
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < a0 {
		goto cf
	}
	if au < at {
		k = aJ
		goto k
	}
	cn = au - at
	if 0 <= cn {
		co = cn
		goto ad
	}
	k = aJ
k:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	av = base.I32_trunc_sat_f64_s(k)
B:
	if uint32(av) <= uint32(as) {
		goto e
	}
	ha = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto cg
	}
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ch:
	*(*uint8)(unsafe.Add(a, uint32(c+ha+as)+4)) = uint8(cs)
	goto e
aB:
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	S = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto af
	}
	ar = base.I32_trunc_sat_f64_u(S)
ci:
	if 2147483646 < uint32(ar) {
		goto ag
	}
	if base.F64_ne(S, base.F64_convert_i32_u(ar)) != 0 {
		goto ag
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eW
	Fn2077(m, base.I32_trunc_sat_f64_u(h1), ar, b+48)
	a = m.M
	goto e
af:
	if base.F64_gt(S, float64(0)) != 0 {
		goto cj
	}
	cj = 0
ck:
	ar = cj
	goto ci
cj:
	cj = -1
	goto ck
ag:
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	Fn659(m, b+1408, b+96, b+80, b+64)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto e
cc:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e6
	Fn749(m, b+1408, b+112)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto cd
ac:
	if base.F64_gt(T, float64(0)) != 0 {
		goto cl
	}
	ck = 0
cm:
	as = ck
	goto ce
cl:
	ck = -1
	goto cm
ad:
	k = base.F64_convert_i32_u(co)
	goto k
cf:
	if au < a0+at {
		k = aJ
		goto k
	}
	co = a0
	goto ad
ae:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cn
	}
	cp = 2147483647
co:
	if base.F64_ne(k, k) != 0 {
		goto cp
	}
	cq = cp
cq:
	av = cq
	goto B
cn:
	cp = -2147483648
	goto co
cp:
	cq = 0
	goto cq
cg:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cr = 0
		goto cr
	}
	c6 = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c6)), z)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto cs
	}
	c7 = bb
ct:
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
cr:
	cs = cr
	goto ch
cs:
	c7 = base.F64_add(bb, c6)
	goto ct
aJ:
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	a1 = hj
	goto aK
aM:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[64]))
	hn = *(*int32)(unsafe.Add(a, uint32(c+hm+az*24)+8))
	a4 = c + (ax + hn)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a4+16))))
	if ho&4 == hl {
		goto I
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fo
	cx = a4 + 8
	cy = a4 + 17
	goto aN
cu:
	cF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(c+(D+cF+a3&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fv
	h5 = *(*float64)(unsafe.Add(a, uint32(c+(cF+cB))))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = h5
	goto g
aP:
	c8 = *(*float64)(unsafe.Add(a, uint32(a5+8)))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(a5+17))))
	if F != 58 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = F
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn2090(m, b+1408, b+496)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fu
	goto g
aO:
	cB = a2 + D&-8
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[64]))
	hs = *(*int32)(unsafe.Add(a, uint32(c+hr+az*24)+8))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c+(ax+hs)+16))))
	if ht&1 == hq {
		goto cu
	}
	hu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = hu
	cD = cB
	goto aQ
aR:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fs
	Fn1311(m, b+1232, b+528, b+512)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto g
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c8
	goto g
aS:
	if by == 0 {
		goto aI
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f4
	Fn659(m, b+1408, b+480, b+464, b+448)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f6
	goto r
aV:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if fM != 1 {
		goto cw
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	A = h7
cx:
	if -1 < L {
		aB = L
		goto cy
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto cz
	}
	cI = 0
cA:
	aB = cI
cy:
	if base.F64_ne(U, base.F64_convert_i32_u(aB)) != 0 {
		goto ah
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	N = c + base.I32_trunc_sat_f64_u(h9)
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cJ != -1 {
		aE = cJ
		goto C
	}
	hz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cK = hz - aC + c
	hA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if hA&2147483647 == 2147483646 {
		aE = 0
		goto C
	}
	aK = float64(0)
	aD = *(*int32)(unsafe.Add(a, uint32(cK+-4)))
	if aD < 0 {
		l = aK
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if -1 < a6 {
		goto cB
	}
	if aD < aC {
		l = aK
		goto l
	}
	cL = aD - aC
	if 0 <= cL {
		cM = cL
		goto ai
	}
	l = aK
l:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	aE = base.I32_trunc_sat_f64_s(l)
C:
	if uint32(aE) <= uint32(aB) {
		goto ah
	}
	hB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto cC
	}
	cQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
cD:
	*(*uint8)(unsafe.Add(a, uint32(c+hB+aB)+4)) = uint8(cQ)
ah:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fS
	goto r
aT:
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if -1 < L {
		aA = L
		goto cE
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto cF
	}
	cH = 0
cG:
	aA = cH
cE:
	if 2147483646 < uint32(aA) {
		goto ak
	}
	if base.F64_ne(U, base.F64_convert_i32_u(aA)) != 0 {
		goto ak
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fz
	Fn2077(m, base.I32_trunc_sat_f64_u(h6), aA, b+368)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fB
cH:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fL
	goto r
cF:
	cH = -1
	goto cG
ak:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	Fn659(m, b+1408, b+416, b+400, b+384)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fJ
	goto cH
cw:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if hx != 1 {
		goto cI
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fO
cJ:
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	A = h8
	goto cx
cI:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	Fn749(m, b+1408, b+432)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto cJ
cz:
	cI = -1
	goto cA
ai:
	l = base.F64_convert_i32_u(cM)
	goto l
cB:
	if aD < a6+aC {
		l = aK
		goto l
	}
	cM = a6
	goto ai
aj:
	if base.F64_lt(l, float64(0)) != 0 {
		goto cK
	}
	cN = 2147483647
cL:
	if base.F64_ne(l, l) != 0 {
		goto cM
	}
	cO = cN
cN:
	aE = cO
	goto C
cK:
	cN = -2147483648
	goto cL
cM:
	cO = 0
	goto cN
cC:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		cP = 0
		goto cO
	}
	c9 = float64(4.294967296e+09)
	bc = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), c9)), A)
	if base.F64_lt(bc, float64(0)) != 0 {
		goto cP
	}
	da = bc
cQ:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
cO:
	cQ = cP
	goto cD
cP:
	da = base.F64_add(bc, c9)
	goto cQ
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, a6, eS, eT, eU, eV, eW, eX, ca, cb, eY, eZ, cc, a7, e0, e1 int64
	var cd, ce, a8, cf, a9, cg, ch, al, ci, cj, ck, e2, e3, e4, cl, ba int64
	var e5, e6, cm, cn, bb, co, bc, cp, cq, am, cr, cs, ct, e7, cu, cv int64
	var e8, e9, fa, fb, cw, cx, cy, cz, cA, cB, cC, cD, fc, fd, cE, fe int64
	var ff, fg, fh, fi, cF, cG, fj, fk, fl, fm, cH, s, cI, bd, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv, cJ, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, cK, fG, fH, fI, fJ, fK, cL, fL, fM, fN, fO, fP, fQ, fR int64
	var be, fS, fT, cM, cN, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, cO, bf, f7, f8, cP, cQ, bg, cR, bh, cS, cT, an, cU, cV int64
	var cW, f9, ga, gb, cX, bi, gc, gd, cY, cZ, bj, c0, bk, c1, c2, ao int64
	var c3, c4, c5, ge, gf, gg, ap, gh, gi, c6, gj, gk, gl, gm, gn, t int64
	var c7, bl, c8, c9, u, da, gp, gq, gr, gs, gt, gu, gv, gw, db, gx int64
	var gy, gz, aq, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, dc, dd, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, de, g9, ha, hb, hc, hd, df, dg int64
	var v, dh, di, he, hf, hg, hh, S, dj, hi, hj, hk, hl, hm, dk, w int64
	var dl, hn, ho, hp, hq, hr, hs, ht, hu, dm, hv, hw, hx, ar, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var hQ, dn, do, dp, dq, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8 int64
	var h9, b, l, ia, ib, ic, id, ie, ig, as, at, au, T, dr, ih, ds int32
	var dt, du, ii, z, U, ij, ik, il, bm, im, av, bn, A, in, io, ip int32
	var iq, ir, bo, is, it, iu, iv, dv, aw, bp, B, iw, ix, iy, iz, iA int32
	var C, V, iB, iC, iD, bq, iE, ax, br, D, iF, iG, iH, iI, iJ, bs int32
	var iK, iL, iM, iN, W, dw, ay, az, dx, dy, X, iO, iP, iQ, dz, iR int32
	var iS, iT, dA, iU, iV, iW, iX, iY, Y, E, iZ, n, dB, dC, i0, aA int32
	var dD, i1, i2, i3, i4, i5, i6, i7, dE, bt, dF, aB, bu, i8, i9, ja int32
	var dG, dH, jb, dI, dJ, aC, jc, jd, je, F, dK, aD, Z, bv, jf, jg int32
	var jh, dL, bw, bx, ji, jj, jk, jl, by, jm, jn, jo, jp, bz, aE, aF int32
	var x, jq, dM, dN, dO, jr, G, aa, js, jt, ju, bA, jv, aG, bB, H int32
	var jw, jx, jy, jz, jA, bC, jB, jC, jD, jE, dP, aH, bD, I, jF, jG int32
	var jH, jI, jJ, J, ab, jK, jL, jM, bE, jN, aI, bF, K, jO, jP, jQ int32
	var jR, jS, bG, jT, jU, jV, jW, ac, dQ, aJ, aK, dR, dS, ad, bH, jX int32
	var jY, dT, dU, bI, dV, jZ, j0, dW, j1, j2, L, ae, bJ, j3, j4, c int32
	var j5, af, N, j6, o, dX, dY, j7, aL, dZ, aM, d0, d1, d2, d3, aN int32
	var bK, d4, j8, j9, d5, d6, O, i, d7, bL, ka, kb, kc, kd, d8, aO int32
	var d9, ea, ke, eb, aP, kf, aQ, aR, ec, ag, ed, ee, ah, bM, kg, bN int32
	var bO, kh, ef, eg, ki, kj, kk, kl, km, eh, kn, ei, ej, ko, kp, ai int32
	var ek, bP, kq, kr, el, ks, em, kt, aS, ku, en, kv, kw, kx, eo, bQ int32
	var bR, ep, bS, bT, aT, eq, aU, bU, bV, aV, y, bW, P, j, er, bX int32
	var ky, kz, kA, bY, kB, kC, bZ, kD, kE, b0, kF, kG, kH, b1, kI, aW int32
	var kJ, e, kK, es, et, Q, k, eu, b2, kL, kM, kN, kO, ev, aX, ew int32
	var ex, kP, ey, aY, kQ, aZ, a0, ez, aj, eA, eB, ak, b3, kR, b4, b5 int32
	var kS, eC, eD, kT, kU, kV, kW, kX, kY, kZ, k0, R, eE, eF, a1, k1 int32
	var k2, g, k3 int32
	var p, k4, k5, eG, eH, eI, k6, k7, k8, k9, la, eJ, eK, eL, b6, lb float64
	var eM, lc, b7, eN, eO, ld, le, lf, lg, lh, h, eP, a2, li, a3, q float64
	var b8, lj, lk, ll, f, lm, eQ, ln, eR, a4, lo, a5, r, b9 float64
	_, _, _, _, _, _, _, _, _, _, _, _ = ik, is, iv, iC, iK, iN, jt, jB, jE, jL, jT, jW
	d = 0
	h9 = m.G0
	b = h9 - 1568
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(a6)
	if l&-129 != 67 {
		goto ag
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eT
	ia = Fn624(m, l0, b)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	g = ia
b:
	m.G0 = b + 1568
	return g
p:
	Fn2001(m, 42, 39456)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	if l != 1 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a6
	if a6 != 1 {
		goto ai
	}
	eG = p
	eH = p
aj:
	eI = base.F64_sub(eH, eG)
	if base.F64_eq(eI, eI) != 0 {
		goto ak
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ca
	cb = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	ie = Fn623(m, l0, b+16)
	a = m.M
	ig = m.ExcPending
	if ig == 0 {
		g = ie
		goto b
	}
a:
	return 0
ah:
	switch l + -2 {
	case 0:
		goto al
	default:
	case 5:
		goto am
	}
G:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cC
	cD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cD
	k6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fc
	Y = b + 1168
	E = b + 1152
	iZ = m.G0
	n = iZ - 32
	m.G0 = n
	cE = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if cE != 1 {
		goto an
	}
	fe = *(*int64)(unsafe.Add(a, uint32(E)+8))
	k7 = *(*float64)(unsafe.Add(a, uint32(Y)))
	k8 = *(*float64)(unsafe.Add(a, uint32(E)))
	aA = base.B2i32(fe == 1) & base.F64_eq(k7, k8)
q:
	m.G0 = n + 32
	if iY != 7 {
		goto h
	}
	if aA != 0 {
		goto h
	}
	dD = base.I32_trunc_sat_f64_u(k6)
	if dD == 0 {
		goto h
	}
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2+dD)+4)))
	if i3&4 == i1 {
		goto h
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cF
	cG = 4675653405908140032
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cG
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cF
	Fn671(m, b+1504, b+1136, b+1120, -1663660735)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fm
	i5 = Fn623(m, l0, b+1104)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	g = i5
	goto b
ai:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	Fn782(m, b+1552, b+96)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	Fn782(m, b+1536, b+80)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	eG = k5
	eH = k4
	goto aj
ak:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = as + l0
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	T = *(*int32)(unsafe.Add(a, uint32(at)))
	dr = T + 25
	ih = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if dr <= ih {
		X = l0
		goto r
	}
	ds = dr << 1
	dt = ds << (uint(au) % 32)
	du = int32(int64(dt) + int64(int32(12)))
	if uint32(du) < 8193 {
		goto ao
	}
	ii = m.G0
	z = ii - 32
	m.G0 = z
	U = du
H:
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	if ij != 0 {
		goto ap
	}
	Fn2005(m)
	a = m.M
	goto H
r:
	if au == 0 {
		goto aq
	}
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cu
	cv = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cv
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	Fn1032(m, b+1504, b+64, b+48)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fb
	iP = Fn623(m, X, b+32)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	g = iP
	goto b
i:
	dw = 2147483647
	if uint32(W) < uint32(dw) {
		goto ar
	}
	ay = dw
as:
	az = as + ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(az))) = T
	dx = T << (uint(au&31) % 32)
	if dx == 0 {
		X = ay
		goto r
	}
	dy = 12
	base.MemoryCopy(m, az+dy, at+dy, dx)
	X = ay
	goto r
ao:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(dt)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[2]))))
	bp = dv * 12
	B = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	iw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	if uint32(iw) <= uint32(B) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3]))) = B + aw
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[5]))
	iz = 254
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(B)>>4)))) = uint8(iz)
	if aw == ix {
		W = B
		goto i
	}
	base.MemoryFill(m, as+B, int32(0), aw)
	W = B
	goto i
au:
	W = bo
	goto i
av:
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = it
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	e2 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(e2) >> 20)
	iu = *(*int32)(unsafe.Add(a, _consts[113]))
	iv = Fn1975(m, iu, 33561946, z)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = z + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))) = A + av
	io = *(*int32)(unsafe.Add(a, _consts[5]))
	ip = -2
	*(*uint8)(unsafe.Add(a, uint32(io+int32(uint32(A)>>4)))) = uint8(ip)
	if av == 0 {
		bo = A
		goto s
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ir+A, iq, av)
	bo = A
	goto s
ap:
	ik = 0
	eY = *(*int64)(unsafe.Add(a, _consts[114]))
	eZ = *(*int64)(unsafe.Add(a, _consts[115]))
	cc = eY + eZ
	a7 = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	e0 = *(*int64)(unsafe.Add(a, _consts[117]))
	if e0 < 51 {
		a9 = a7
		goto ax
	}
	e1 = *(*int64)(unsafe.Add(a, _consts[118]))
	cd = e1 << 1
	ce = 134217728
	if cd < ce {
		goto ay
	}
	a8 = ce
az:
	if a7 < a8 {
		goto aA
	}
	cf = a7
aB:
	a9 = cf
ax:
	cg = 134217728
	ch = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(ch) < uint64(cg) {
		goto aC
	}
	al = 0
aD:
	ci = 1048576
	if uint64(ci) < uint64(al) {
		goto aE
	}
	cj = ci
aF:
	if uint64(al) < uint64(a9) {
		goto aG
	}
	ck = a9
aH:
	if cc < ck {
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, cc)
	a = m.M
aI:
	if uint32(U) < 8193 {
		goto aJ
	}
	il = Fn2025(m, U, 0)
	a = m.M
	bo = il
	goto s
ay:
	a8 = cd
	goto az
aA:
	cf = a8
	goto aB
aC:
	al = int64(uint64(cg-ch) >> 2)
	goto aD
aE:
	cj = al
	goto aF
aG:
	ck = cj
	goto aH
aJ:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[110]))))
	im = Fn2023(m, bm)
	a = m.M
	if im == 0 {
		goto av
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[2]))))
	bn = bm * 12
	A = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	in = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	if uint32(in) <= uint32(A) {
		U = av
		goto H
	}
	goto aw
at:
	iA = m.G0
	C = iA - 32
	m.G0 = C
	V = aw
I:
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	if iB != 0 {
		goto aK
	}
	Fn2005(m)
	a = m.M
	goto I
aL:
	W = bs
	goto i
aM:
	iK = 0
	iL = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = iL
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	e7 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(e7) >> 20)
	iM = *(*int32)(unsafe.Add(a, _consts[113]))
	iN = Fn1975(m, iM, 33561946, C)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = C + 32
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3]))) = D + ax
	iG = *(*int32)(unsafe.Add(a, _consts[5]))
	iH = -2
	*(*uint8)(unsafe.Add(a, uint32(iG+int32(uint32(D)>>4)))) = uint8(iH)
	if ax == 0 {
		bs = D
		goto t
	}
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iJ+D, iI, ax)
	bs = D
	goto t
aK:
	iC = 0
	e3 = *(*int64)(unsafe.Add(a, _consts[114]))
	e4 = *(*int64)(unsafe.Add(a, _consts[115]))
	cl = e3 + e4
	ba = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	e5 = *(*int64)(unsafe.Add(a, _consts[117]))
	if e5 < 51 {
		bc = ba
		goto aO
	}
	e6 = *(*int64)(unsafe.Add(a, _consts[118]))
	cm = e6 << 1
	cn = 134217728
	if cm < cn {
		goto aP
	}
	bb = cn
aQ:
	if ba < bb {
		goto aR
	}
	co = ba
aS:
	bc = co
aO:
	cp = 134217728
	cq = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(cq) < uint64(cp) {
		goto aT
	}
	am = 0
aU:
	cr = 1048576
	if uint64(cr) < uint64(am) {
		goto aV
	}
	cs = cr
aW:
	if uint64(am) < uint64(bc) {
		goto aX
	}
	ct = bc
aY:
	if cl < ct {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, cl)
	a = m.M
aZ:
	if uint32(V) < 8193 {
		goto a0
	}
	iD = Fn2025(m, V, 0)
	a = m.M
	bs = iD
	goto t
aP:
	bb = cm
	goto aQ
aR:
	co = bb
	goto aS
aT:
	am = int64(uint64(cp-cq) >> 2)
	goto aU
aV:
	cs = am
	goto aW
aX:
	ct = cs
	goto aY
a0:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[110]))))
	iE = Fn2023(m, bq)
	a = m.M
	if iE == 0 {
		goto aM
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[2]))))
	br = bq * 12
	D = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3])))
	iF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	if uint32(iF) <= uint32(D) {
		V = ax
		goto I
	}
	goto aN
ar:
	ay = W
	goto as
aq:
	dz = as + X
	iR = Fn2097(m, dz+T+12, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz))) = iR + T
	g = X
	goto b
al:
	dA = base.I32_trunc_sat_f64_u(p)
	if dA != 1 {
		goto a1
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cy
	cz = 4657953467724201984
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cy
	iU = Fn623(m, l0, b+1200)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	g = iU
	goto b
am:
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto G
	}
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cw
	cx = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cw
	iS = Fn623(m, l0, b+1184)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	g = iS
	goto b
a1:
	if dA != 0 {
		goto G
	}
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cA
	cB = 4657971059910246400
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cA
	iW = Fn623(m, l0, b+1216)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	g = iW
	goto b
an:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dC = base.I32_wrap_i64(cE)
	if dC&-129 != 67 {
		goto a2
	}
	if dB&-129 == 67 {
		ff = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(n))) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = fi
		i0 = Fn2093(m, n+16, n)
		a = m.M
		aA = i0
		goto q
	}
a2:
	if dC != dB {
		aA = 0
		goto q
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(Y)))
	la = *(*float64)(unsafe.Add(a, uint32(E)))
	aA = base.B2i32(base.I32_trunc_sat_f64_u(k9) == base.I32_trunc_sat_f64_u(la))
	goto q
h:
	eJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if l4&(l4+-1) != 0 {
		goto J
	}
	if l4 < 1 {
		goto J
	}
	i7 = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = dE + base.I32_trunc_sat_f64_u(eJ)
	eK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dF = base.I32_wrap_i64(cH)
	aB = i7
	bu = dE
a3:
	i8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(i8) <= uint32(aB) {
		goto u
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uint32(i9) <= uint32(aB) {
		goto u
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bu+ja)))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = s
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bd
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fn
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if bd != 1 {
		goto a5
	}
	if cH != 1 {
		goto j
	}
	if base.F64_eq(eL, eK) != 0 {
		goto p
	}
j:
	dI = aB + 1
	if l4 != dI {
		aB = dI
		bu = bu + 8
		goto a3
	}
J:
	b6 = base.F64_convert_i32_s(l4)
	if -1 < l4 {
		aC = l4
		goto a6
	}
	if base.F64_gt(b6, float64(0)) != 0 {
		goto a7
	}
	dJ = 0
a8:
	aC = dJ
a6:
	if 2147483646 < uint32(aC) {
		goto K
	}
	if base.F64_ne(b6, base.F64_convert_i32_u(aC)) != 0 {
		goto K
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ft
	Fn2077(m, base.I32_trunc_sat_f64_u(eJ), aC, b+1008)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fv
a9:
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fC
	Fn894(m, b+1552, b+992)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	lb = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_eq(lb, float64(0)) != 0 {
		goto ba
	}
	je = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = 91
	aD = Fn621(m, l0, 1)
	a = m.M
	Z = F + aD
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	jf = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if jf == je {
		goto bb
	}
	*(*uint16)(unsafe.Add(a, uint32(Z+bv<<1)+12)) = uint16(dK)
bc:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bv + 1
	jg = *(*int32)(unsafe.Add(a, uint32(F+aD)))
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fE
	Fn704(m, b+1552, b+336)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_gt(eM, float64(0)) == 0 {
		dV = aD
		goto L
	}
	dL = l4 + 1
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	lc = *(*float64)(unsafe.Add(a, uint32(l5)))
	bw = 0
	b7 = float64(0)
	bx = aD
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = b7
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cK
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cK
	Fn657(m, b+1488, b+320, b+304)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = b7
	fL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cL
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fR
	Fn808(m, b+1552, b+288, b+272, b+256, b+240)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if fF != 0 {
		goto be
	}
	if base.I32_trunc_sat_f64_u(lc) == 0 {
		by = bx
		goto bf
	}
be:
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fT
	jk = Fn629(m, bx, dL, b+224)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	by = jk
bf:
	if base.I32_wrap_i64(be) != 0 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(eN) != 0 {
		goto M
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cM
	cN = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	jm = Fn623(m, by, b+128)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bz = jm
bg:
	aE = F + bz
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	jq = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if x < jq {
		ad = bz
		goto w
	}
	dM = x<<1 + 2
	dN = dM << (uint(aF) % 32)
	dO = int32(int64(dN) + int64(int32(12)))
	if uint32(dO) < 8193 {
		goto bh
	}
	jr = m.G0
	G = jr - 32
	m.G0 = G
	aa = dO
N:
	js = *(*int32)(unsafe.Add(a, _consts[6]))
	if js != 0 {
		goto bi
	}
	Fn2005(m)
	a = m.M
	goto N
u:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cI
	goto v
a4:
	if s&4398046511104 != 0 {
		dG = b + 1552
		*(*int64)(unsafe.Add(a, uint32(dG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto v
a5:
	dH = base.I32_wrap_i64(bd)
	if dH&-129 != 67 {
		goto bj
	}
	if dF&-129 == 67 {
		goto bk
	}
bj:
	if dH != dF {
		goto j
	}
	if base.I32_trunc_sat_f64_u(eL) != base.I32_trunc_sat_f64_u(eK) {
		goto j
	}
	goto p
bk:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fr
	jb = Fn2093(m, b+1088, b+1072)
	a = m.M
	if jb != 0 {
		goto p
	}
	goto j
a7:
	dJ = -1
	goto a8
K:
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = b6
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	fz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fA
	Fn659(m, b+1504, b+1056, b+1040, b+1024)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto a9
ba:
	dW = 123
	j1 = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn621(m, l0, 1)
	a = m.M
	ae = j2 + L
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if j3 == j1 {
		goto bl
	}
	*(*uint16)(unsafe.Add(a, uint32(ae+bJ<<1)+12)) = uint16(dW)
bm:
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ + 1
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ap
	j4 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j5 = *(*int32)(unsafe.Add(a, uint32(L+c)))
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ap
	af = b + 976
	N = b + 960
	j6 = m.G0
	o = j6 - 32
	m.G0 = o
	c6 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if c6 != 1 {
		goto bn
	}
	gj = *(*int64)(unsafe.Add(a, uint32(N)+8))
	ld = *(*float64)(unsafe.Add(a, uint32(af)))
	le = *(*float64)(unsafe.Add(a, uint32(N)))
	aL = base.B2i32(gj == 1) & base.F64_eq(ld, le)
x:
	m.G0 = o + 32
	if aL != 0 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 72
	lh = *(*float64)(unsafe.Add(a, uint32(l3)))
	dZ = base.I32_trunc_sat_f64_u(lh)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(dZ)
	aM = c + dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if d0 < 1 {
		a1 = L
		goto y
	}
	d1 = base.I32_trunc_sat_f64_u(p)
	d2 = c + d1
	d3 = d0
	aN = 0
	bK = c
	d4 = L
bp:
	if uint32(d3) <= uint32(aN) {
		goto z
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(j8) <= uint32(aN) {
		goto z
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bK+j9)))
	if t == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(t) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = t
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bl
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	if base.I32_wrap_i64(bl) != 1 {
		goto br
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	switch l + -67 {
	case 0:
		goto O
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bs
	case 5:
		goto bt
	case 14:
		goto bu
	default:
	}
	if l == 195 {
		goto O
	}
bs:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gE
	Fn656(m, b+1552, b+496, b+480)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gG
k:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dd
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dd
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g6
	eh = Fn622(m, d4, b+464, b+448, b+432, b+416, b+400, l4+1, b+384, b+368)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ei = aN + 1
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ei < ej {
		d3 = ej
		aN = ei
		bK = bK + 8
		d4 = eh
		goto bp
	}
	a1 = eh
y:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h8
	k1 = Fn628(m, a1, j5, 125, l4, b+352)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	g = k1
	goto b
bb:
	*(*uint8)(unsafe.Add(a, uint32(Z+bv)+12)) = uint8(dK)
	goto bc
L:
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gg
	jZ = Fn628(m, dV, jg, 93, l4, b+112)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	g = jZ
	goto b
bv:
	dV = ad
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = be
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fU
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	jo = Fn714(m, by, b+208, b+192, b+176, dL, b+160, b+144)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	bz = jo
	goto bg
w:
	bH = F + ad
	if aF == 0 {
		goto bw
	}
	jX = 44
	*(*uint16)(unsafe.Add(a, uint32(bH+x<<1)+12)) = uint16(jX)
bx:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = x + dT
	dU = bw + dT
	if dU < bw {
		goto by
	}
	bI = dU
bz:
	eO = base.F64_convert_i32_s(bI)
	if base.F64_gt(eM, eO) != 0 {
		bw = bI
		b7 = eO
		bx = ad
		goto bd
	}
	goto bv
l:
	dQ = 2147483647
	if uint32(ac) < uint32(dQ) {
		goto bA
	}
	aJ = dQ
bB:
	aK = F + aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	dR = x << (uint(aF&31) % 32)
	if dR == 0 {
		ad = aJ
		goto w
	}
	dS = 12
	base.MemoryCopy(m, aK+dS, aE+dS, dR)
	ad = aJ
	goto w
bh:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(dN)+int64(int32(19))))>>3))+uint32(_consts[110]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[2]))))
	bD = dP * 12
	I = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	jF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	if uint32(jF) <= uint32(I) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3]))) = I + aH
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[5]))
	jI = 254
	*(*uint8)(unsafe.Add(a, uint32(jH+int32(uint32(I)>>4)))) = uint8(jI)
	if aH == jG {
		ac = I
		goto l
	}
	base.MemoryFill(m, F+I, int32(0), aH)
	ac = I
	goto l
bD:
	ac = bC
	goto l
bE:
	jB = 0
	jC = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = jC
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	f9 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(f9) >> 20)
	jD = *(*int32)(unsafe.Add(a, _consts[113]))
	jE = Fn1975(m, jD, 33561946, G)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = G + 32
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = H + aG
	jx = *(*int32)(unsafe.Add(a, _consts[5]))
	jy = -2
	*(*uint8)(unsafe.Add(a, uint32(jx+int32(uint32(H)>>4)))) = uint8(jy)
	if aG == 0 {
		bC = H
		goto B
	}
	jz = 0
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jA+H, jz, aG)
	bC = H
	goto B
bi:
	jt = 0
	f5 = *(*int64)(unsafe.Add(a, _consts[114]))
	f6 = *(*int64)(unsafe.Add(a, _consts[115]))
	cO = f5 + f6
	bf = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	f7 = *(*int64)(unsafe.Add(a, _consts[117]))
	if f7 < 51 {
		bh = bf
		goto bG
	}
	f8 = *(*int64)(unsafe.Add(a, _consts[118]))
	cP = f8 << 1
	cQ = 134217728
	if cP < cQ {
		goto bH
	}
	bg = cQ
bI:
	if bf < bg {
		goto bJ
	}
	cR = bf
bK:
	bh = cR
bG:
	cS = 134217728
	cT = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(cT) < uint64(cS) {
		goto bL
	}
	an = 0
bM:
	cU = 1048576
	if uint64(cU) < uint64(an) {
		goto bN
	}
	cV = cU
bO:
	if uint64(an) < uint64(bh) {
		goto bP
	}
	cW = bh
bQ:
	if cO < cW {
		goto bR
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, cO)
	a = m.M
bR:
	if uint32(aa) < 8193 {
		goto bS
	}
	ju = Fn2025(m, aa, 0)
	a = m.M
	bC = ju
	goto B
bH:
	bg = cP
	goto bI
bJ:
	cR = bg
	goto bK
bL:
	an = int64(uint64(cS-cT) >> 2)
	goto bM
bN:
	cV = an
	goto bO
bP:
	cW = cV
	goto bQ
bS:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[110]))))
	jv = Fn2023(m, bA)
	a = m.M
	if jv == 0 {
		goto bE
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[2]))))
	bB = bA * 12
	H = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	jw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(jw) <= uint32(H) {
		aa = aG
		goto N
	}
	goto bF
bC:
	jJ = m.G0
	J = jJ - 32
	m.G0 = J
	ab = aH
P:
	jK = *(*int32)(unsafe.Add(a, _consts[6]))
	if jK != 0 {
		goto bT
	}
	Fn2005(m)
	a = m.M
	goto P
bU:
	ac = bG
	goto l
bV:
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = jU
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	ge = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(ge) >> 20)
	jV = *(*int32)(unsafe.Add(a, _consts[113]))
	jW = Fn1975(m, jV, 33561946, J)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = J + 32
	goto bU
bW:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3]))) = K + aI
	jP = *(*int32)(unsafe.Add(a, _consts[5]))
	jQ = -2
	*(*uint8)(unsafe.Add(a, uint32(jP+int32(uint32(K)>>4)))) = uint8(jQ)
	if aI == 0 {
		bG = K
		goto C
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jS+K, jR, aI)
	bG = K
	goto C
bT:
	jL = 0
	ga = *(*int64)(unsafe.Add(a, _consts[114]))
	gb = *(*int64)(unsafe.Add(a, _consts[115]))
	cX = ga + gb
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	gc = *(*int64)(unsafe.Add(a, _consts[117]))
	if gc < 51 {
		bk = bi
		goto bX
	}
	gd = *(*int64)(unsafe.Add(a, _consts[118]))
	cY = gd << 1
	cZ = 134217728
	if cY < cZ {
		goto bY
	}
	bj = cZ
bZ:
	if bi < bj {
		goto b0
	}
	c0 = bi
b1:
	bk = c0
bX:
	c1 = 134217728
	c2 = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	if uint64(c2) < uint64(c1) {
		goto b2
	}
	ao = 0
b3:
	c3 = 1048576
	if uint64(c3) < uint64(ao) {
		goto b4
	}
	c4 = c3
b5:
	if uint64(ao) < uint64(bk) {
		goto b6
	}
	c5 = bk
b7:
	if cX < c5 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn2024(m, cX)
	a = m.M
b8:
	if uint32(ab) < 8193 {
		goto b9
	}
	jM = Fn2025(m, ab, 0)
	a = m.M
	bG = jM
	goto C
bY:
	bj = cY
	goto bZ
b0:
	c0 = bj
	goto b1
b2:
	ao = int64(uint64(c1-c2) >> 2)
	goto b3
b4:
	c4 = ao
	goto b5
b6:
	c5 = c4
	goto b7
b9:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[110]))))
	jN = Fn2023(m, bE)
	a = m.M
	if jN == 0 {
		goto bV
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[2]))))
	bF = bE * 12
	K = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	jO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	if uint32(jO) <= uint32(K) {
		ab = aI
		goto P
	}
	goto bW
bA:
	aJ = ac
	goto bB
bw:
	jY = 44
	*(*uint8)(unsafe.Add(a, uint32(bH+x)+12)) = uint8(jY)
	goto bx
by:
	bI = 2147483647
	goto bz
bl:
	*(*uint8)(unsafe.Add(a, uint32(ae+bJ)+12)) = uint8(dW)
	goto bm
bo:
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g8
	ko = Fn715(m, b+944)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = de
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g9
	if base.I32_wrap_i64(de) != 7 {
		aS = j4
		goto D
	}
	lj = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	ai = base.I32_trunc_sat_f64_u(lj)
	ek = c + ai
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+6)))
	if bP == 0 {
		aS = ai
		goto D
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hb
	kq = Fn715(m, b+928)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq != 0 {
		aS = ai
		goto D
	}
	el = 0
	ks = *(*int32)(unsafe.Add(a, _consts[64]))
	em = c + ks + bP*24
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(em)+22)))
	if kt == el {
		goto ca
	}
	aS = ai
D:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	Fn857(m, b+1488, b+912)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	en = base.I32_trunc_sat_f64_u(lk)
	kv = *(*int32)(unsafe.Add(a, uint32(c+en)))
	eo = 0
	bQ = aS
	bR = kv
	ep = en
	bS = 65536
cb:
	if bR == 0 {
		a1 = L
		goto y
	}
	bT = base.I32_trunc_sat_f64_u(p)
	aT = 0
	eq = 1
	aU = c + bT
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ll = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = aT
	bV = aT
	aV = eo
	y = aT
	bW = 8
	P = L
cc:
	if bS != 65536 {
		goto cd
	}
	j = b + 1472
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = er + ep
	ky = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(ky) <= uint32(y) {
		goto ce
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if uint32(y) < uint32(kz) {
		goto cf
	}
ce:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(j))) = dg
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if bZ == 5 {
		R = P
		goto m
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if ko == 0 {
		goto cg
	}
	if df == 0 {
		goto Q
	}
	if base.B2i32(df != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ll) != aT)^eq != 0 {
		goto Q
	}
	he = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hh
	Fn686(m, b+1552, b+896, b+880)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_eq(lm, float64(0)) != 0 {
		R = P
		goto m
	}
cg:
	if base.B2i32(l != 7)|base.B2i32(bQ != bT) != 0 {
		goto d
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(c+bQ)+6)))
	if bS != kE {
		goto d
	}
	b0 = c + aV
	kF = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if kF != base.I32_trunc_sat_f64_u(f) {
		goto d
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(b0+9))))
	if bZ != kG {
		goto d
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if kH&1 != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+6)))
	if kI != 0 {
		goto ch
	}
	aW = b + 1552
	kJ = m.G0
	e = kJ - 48
	m.G0 = e
	kK = *(*int32)(unsafe.Add(a, _consts[0]))
	es = kK + (bV + b1)
	eQ = *(*float64)(unsafe.Add(a, uint32(es)+8))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(es)+17)))
	if S != 58 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = S
	dj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dj
	*(*int64)(unsafe.Add(a, uint32(e))) = dj
	Fn2090(m, e+32, e)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aW))) = hj
cj:
	m.G0 = e + 48
ck:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hm
cl:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dq
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dq
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h6
	kZ = Fn622(m, P, b+720, b+704, b+688, b+672, b+656, l4+eq, b+640, b+624)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	R = kZ
m:
	eE = 8
	eF = y + 1
	if bR != eF {
		bU = bU + eE
		bV = bV + 20
		aV = aV + 12
		y = eF
		bW = bW + eE
		P = R
		goto cc
	}
	a1 = R
	goto y
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dY = base.I32_wrap_i64(c6)
	if dY&-129 != 67 {
		goto cm
	}
	if dX&-129 == 67 {
		gk = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = gk
		gl = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(o))) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = gn
		j7 = Fn2093(m, o+16, o)
		a = m.M
		aL = j7
		goto x
	}
cm:
	if dY != dX {
		aL = 0
		goto x
	}
	lf = *(*float64)(unsafe.Add(a, uint32(af)))
	lg = *(*float64)(unsafe.Add(a, uint32(N)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(lf) == base.I32_trunc_sat_f64_u(lg))
	goto x
z:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c7
	goto A
bq:
	if t&4398046511104 != 0 {
		d5 = b + 1552
		*(*int64)(unsafe.Add(a, uint32(d5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto A
O:
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gQ
	Fn697(m, b+1440, b+560, b+544)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto k
br:
	gH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gK
	Fn656(m, b+1552, b+608, b+592)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gM
	goto k
bu:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto R
	}
	aO = base.I32_trunc_sat_f64_u(h)
cn:
	db = 0
	eP = float64(0)
	if base.F64_ne(h, base.F64_convert_i32_u(aO)) != 0 {
		aq = db
		b8 = eP
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d9 != -1 {
		eg = d9
		goto co
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gy
	ea = b + 576
	a2 = float64(0)
	ke = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	li = *(*float64)(unsafe.Add(a, uint32(ea)))
	aP = eb + base.I32_trunc_sat_f64_u(li)
	kf = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(eb+(kf-aQ)+-4)))
	if aR < ke {
		q = a2
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if -1 < ec {
		bO = ec
		goto T
	}
	gz = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	ag = base.I32_wrap_i64(gz)
	if 83 <= ag {
		goto cp
	}
	ah = 1
E:
	bM = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if -1 < bM {
		goto cq
	}
	if aR < aQ {
		q = a2
		goto n
	}
	a3 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aR-aQ), base.F64_convert_i32_u(ah)))
	if base.F64_gt(a3, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(a3, float64(2.147483648e+09)) == 0 {
		goto U
	}
	bN = base.I32_trunc_sat_f64_s(a3)
cr:
	if bN < 0 {
		q = a2
		goto n
	}
	bO = bN
T:
	q = base.F64_convert_i32_u(bO)
n:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto V
	}
	ef = base.I32_trunc_sat_f64_s(q)
cs:
	eg = ef
co:
	if uint32(eg) <= uint32(aO) {
		aq = db
		b8 = eP
		goto S
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c+ki+aO)+4)))
	aq = 1
	b8 = base.F64_convert_i32_u(kj)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aq
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gA
	goto k
bt:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto W
	}
	O = base.I32_trunc_sat_f64_u(h)
ct:
	if 2147483646 < uint32(O) {
		goto X
	}
	if base.F64_ne(h, base.F64_convert_i32_u(O)) != 0 {
		goto X
	}
	i = b + 1424
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = d7 + d1
	ka = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(ka) <= uint32(O) {
		goto cu
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if uint32(O) < uint32(kb) {
		goto cv
	}
cu:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(i))) = c9
e:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gw
	goto k
W:
	if base.F64_gt(h, float64(0)) != 0 {
		goto cw
	}
	d6 = 0
cx:
	O = d6
	goto ct
cw:
	d6 = -1
	goto cx
X:
	gp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gs
	Fn656(m, b+1552, b+528, b+512)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gu
	goto e
cv:
	kc = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d7+kc+O<<3)))
	if u == 0 {
		da = 0
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = da
		*(*int64)(unsafe.Add(a, uint32(i))) = da
		goto e
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(i))) = u
		goto e
	}
	if u&4398046511104 != 0 {
		Fn1982(m, i, u)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto e
R:
	if base.F64_gt(h, float64(0)) != 0 {
		goto cy
	}
	d8 = 0
cz:
	aO = d8
	goto cn
cy:
	d8 = -1
	goto cz
cp:
	if !(85 <= uint32(ag)) {
		ah = 2
		goto E
	}
	if !(87 <= uint32(ag)) {
		ah = 4
		goto E
	}
	if ag == 90 {
		goto cA
	}
	ed = 8
cB:
	if ag == 89 {
		goto cC
	}
	ee = ed
cD:
	ah = ee
	goto E
cA:
	ed = 4
	goto cB
cC:
	ee = 2
	goto cD
U:
	kg = Fn1990(m, a3)
	a = m.M
	bN = kg
	goto cr
cq:
	if bM*ah+aQ <= aR {
		bO = bM
		goto T
	}
	q = a2
	goto n
V:
	kh = Fn1990(m, q)
	a = m.M
	ef = kh
	goto cs
ca:
	kw = *(*int32)(unsafe.Add(a, uint32(em)+8))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	eo = kw + 8
	bQ = ai
	bR = kx
	ep = el
	bS = bP
	goto cb
cd:
	bY = c + aV
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(bY+8))))
	if kB&4 == 0 {
		R = P
		goto m
	}
	di = int64(*(*uint8)(unsafe.Add(a, uint32(bY+9))))
	if di == 5 {
		R = P
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = di
	kC = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(kC)
	goto c
cf:
	kA = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	v = *(*int64)(unsafe.Add(a, uint32(er+kA+y<<3)))
	if v == 0 {
		dh = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = dh
		*(*int64)(unsafe.Add(a, uint32(j))) = dh
		goto c
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = v
		goto c
	}
	if v&4398046511104 != 0 {
		Fn1982(m, j, v)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto c
f:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dn
	goto cl
Y:
	hL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hO
	Fn697(m, b+1552, b+816, b+800)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hQ
	goto f
Q:
	Fn2001(m, 42, 39504)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if bZ != 1 {
		goto cE
	}
	switch l + -67 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto cF
	case 5:
		goto cG
	case 14:
		goto cH
	default:
	}
	if l == 195 {
		goto Y
	}
cF:
	hz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hC
	Fn656(m, b+1552, b+752, b+736)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hE
	goto f
ch:
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(c+(y+b1+bU&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hk
	ln = *(*float64)(unsafe.Add(a, uint32(c+(b1+(bW+y&-8)))))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ln
	goto ck
ci:
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(aW))) = eQ
	goto cj
cE:
	hF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hI
	Fn656(m, b+1552, b+864, b+848)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hK
	goto f
cH:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	aX = base.I32_trunc_sat_f64_u(f)
cI:
	dm = 0
	eR = float64(0)
	if base.F64_ne(f, base.F64_convert_i32_u(aX)) != 0 {
		ar = dm
		b9 = eR
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ew != -1 {
		eD = ew
		goto cJ
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hw
	ex = b + 832
	a4 = float64(0)
	kP = 0
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	lo = *(*float64)(unsafe.Add(a, uint32(ex)))
	aY = ey + base.I32_trunc_sat_f64_u(lo)
	kQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ey+(kQ-aZ)+-4)))
	if a0 < kP {
		r = a4
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if -1 < ez {
		b5 = ez
		goto ab
	}
	hx = *(*int64)(unsafe.Add(a, uint32(ex)+8))
	aj = base.I32_wrap_i64(hx)
	if 83 <= aj {
		goto cK
	}
	ak = 1
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if -1 < b3 {
		goto cL
	}
	if a0 < aZ {
		r = a4
		goto o
	}
	a5 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(a0-aZ), base.F64_convert_i32_u(ak)))
	if base.F64_gt(a5, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(a5, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	b4 = base.I32_trunc_sat_f64_s(a5)
cM:
	if b4 < 0 {
		r = a4
		goto o
	}
	b5 = b4
ab:
	r = base.F64_convert_i32_u(b5)
o:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	eC = base.I32_trunc_sat_f64_s(r)
cN:
	eD = eC
cJ:
	if uint32(eD) <= uint32(aX) {
		ar = dm
		b9 = eR
		goto aa
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(c+kT+aX)+4)))
	ar = 1
	b9 = base.F64_convert_i32_u(kU)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hy
	goto f
cG:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	Q = base.I32_trunc_sat_f64_u(f)
cO:
	if 2147483646 < uint32(Q) {
		goto af
	}
	if base.F64_ne(f, base.F64_convert_i32_u(Q)) != 0 {
		goto af
	}
	k = b + 1408
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = eu + bT
	kL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(kL) <= uint32(Q) {
		goto cP
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uint32(Q) < uint32(kM) {
		goto cQ
	}
cP:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(k))) = dk
g:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hu
	goto f
ae:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cR
	}
	et = 0
cS:
	Q = et
	goto cO
cR:
	et = -1
	goto cS
af:
	hn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hq
	Fn656(m, b+1552, b+784, b+768)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hs
	goto g
cQ:
	kN = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	w = *(*int64)(unsafe.Add(a, uint32(eu+kN+Q<<3)))
	if w == 0 {
		dl = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dl
		*(*int64)(unsafe.Add(a, uint32(k))) = dl
		goto g
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = w
		goto g
	}
	if w&4398046511104 != 0 {
		Fn1982(m, k, w)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
Z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cT
	}
	ev = 0
cU:
	aX = ev
	goto cI
cT:
	ev = -1
	goto cU
cK:
	if !(85 <= uint32(aj)) {
		ak = 2
		goto F
	}
	if !(87 <= uint32(aj)) {
		ak = 4
		goto F
	}
	if aj == 90 {
		goto cV
	}
	eA = 8
cW:
	if aj == 89 {
		goto cX
	}
	eB = eA
cY:
	ak = eB
	goto F
cV:
	eA = 4
	goto cW
cX:
	eB = 2
	goto cY
ac:
	kR = Fn1990(m, a5)
	a = m.M
	b4 = kR
	goto cM
cL:
	if b3*ak+aZ <= a0 {
		b5 = b3
		goto ab
	}
	r = a4
	goto o
ad:
	kS = Fn1990(m, r)
	a = m.M
	eC = kS
	goto cN
}
func Fn1268(m *base.Module) {
	return
}

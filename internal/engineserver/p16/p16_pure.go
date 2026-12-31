package p16

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p15"
	"math"
	"unsafe"
)

func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn390(m, b+2432)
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
	Fn92(m, b+4480, fK)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	K = i + fM
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c8
	mO = *(*float64)(unsafe.Add(a, uint32(K)+1400))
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
	*(*uint8)(unsafe.Add(a, uint32(K)+1408)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(K)+1400)) = base.F64_add(ak, float64(1))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(bu)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ak
	bv = i + bu
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+1296)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iY
	mP = *(*float64)(unsafe.Add(a, uint32(bv)+1288))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = mP
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	Fn1867(m, b+2400, b+1664, 92984, 1150248)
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1280)))
	e7 = *(*float64)(unsafe.Add(a, uint32(bG)+1272))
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
	Fn1867(m, b+2352, b+1280, 93008, 1150320)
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
	Fn1867(m, b+4480, b+1264, 93024, 1150392)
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
	Fn1160(m, b+2320, b+1216, b+1200)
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
	Fn993(m, b+2128, b+1024)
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
	Fn1160(m, b+4480, b+832, b+816)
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
	Fn1160(m, b+2272, b+800, b+784)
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
	Fn1166(m, b+4480, b+768, b+752, b+736, b+720)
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
	Fn993(m, b+1904, b+320)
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
	Fn806(m, b+4480, b+192, b+176, b+160)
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
	cI = Fn1738(m, iq, 6)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = cI + ir
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cH + 210
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(cI)
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mj
	Fn1867(m, b+4480, b+144, 92984, 1150608)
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
	cQ = Fn1738(m, iB, 6)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = cQ + iC
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cR))) = cH + 211
	eQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eQ
	eR = 4681126225035395072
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
	Fn810(m, b+4480, b+96, b+80, b+64, 312528044)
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
	fB = Fn1760(m, bk, 37)
	a = m.M
	c = fB
	goto ah
ak:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iX
	Fn477(m, b+4480, b+1680)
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
		Fn1739(m, f+32, x)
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
	Fn732(m, f+32, f)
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
	fW = Fn1848(m, bA, ap, bB)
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
	Fn993(m, b+1792, b+1536)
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
	Fn806(m, b+4480, b+1408, b+1392, b+1376)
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
	b9 = Fn1738(m, gY, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = b9 + g0
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ca))) = gZ + 212
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(b9)
	dX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dX
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kJ
	Fn1834(m, u, 1, b+1344)
	a = m.M
	dY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dY
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dY
	Fn1834(m, u, 2, b+1328)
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
		Fn1739(m, g+32, y)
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
	Fn732(m, g+32, g)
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
	gg = Fn1848(m, bO, au, bP)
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
	Fn1867(m, b+2256, b+1184, 66696, 1273584)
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
	Fn1160(m, b+2208, b+1168, b+1152)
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
	Fn1160(m, b+2192, b+1136, b+1120)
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
	Fn1696(m, b+4480, b+1104, b+1088, b+1072, b+1056, b+1040)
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
	Fn1867(m, b+2288, b+992, 66696, 1150464)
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
	Fn1160(m, b+2240, b+976, b+960)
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
	Fn1160(m, b+2224, b+944, b+928)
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
	Fn1696(m, b+4480, b+912, b+896, b+880, b+864, b+848)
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
	Fn1867(m, b+4480, b+1616, 68992, 1273728)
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
	Fn1166(m, b+4480, b+1600, b+1584, b+1568, b+1552)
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
	Fn1867(m, b+4480, b+1504, 68992, 1150968)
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
	Fn1166(m, b+4480, b+1488, b+1472, b+1456, b+1440)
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
	gE = Fn1760(m, bS, bR)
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
	bU = Fn1738(m, gF, 4)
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
	gS = Fn1760(m, b2, 72)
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
	b5 = Fn1738(m, gU, 4)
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
	Fn795(m, b+4480, b+528, b+512)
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
	d9 = 4679599003384414208
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lh
	Fn740(m, b+2304, b+496, b+480)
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
	*(*float64)(unsafe.Add(a, uint32(cv)+1416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+1424)) = uint8(h3)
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
	Fn1160(m, l5, b+432, b+416)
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
	Fn835(m, b+4480, b+656, b+640, b+624)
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
	Fn79(m, b+2256, b+608, float64(0))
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
	Fn795(m, b+4480, b+592, b+576)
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
	er = 4681130623081906176
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = er
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = es
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	Fn740(m, b+4480, b+560, b+544)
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
	hK = Fn1760(m, cd, 72)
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
	cg = Fn1738(m, hM, 4)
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
	cm = Fn1738(m, hQ, 4)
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
		h2 = Fn1850(m, b+464, b+448)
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
	Fn1867(m, b+4480, b+400, 68992, 1273656)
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
	Fn1166(m, b+4480, b+384, b+368, b+352, b+336)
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
	Fn1867(m, b+4480, b+288, 68992, 1150536)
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
	Fn1166(m, b+4480, b+272, b+256, b+240, b+224)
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
	ig = Fn1760(m, cy, cx)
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
	cA = Fn1738(m, ih, 4)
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
		Fn1739(m, h+32, z)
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
	Fn732(m, h+32, h)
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
	iA = Fn1848(m, cO, aS, cP)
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
	iI = Fn1760(m, cT, 72)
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
	cW = Fn1738(m, iK, 4)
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
	c1 = Fn1738(m, iO, 4)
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
func Fn112(m *base.Module, l0 int32) {
	a := m.M
	var ia, b, ib, ic, id, h, bV, bW, aV, N, ie, ig, ih, ii, c, ij int32
	var O, bX, bY, ik, bZ, il, b0, b1, im, d, in, io, b2, ip, b3, b4 int32
	var iq, ir, is, it, b5, iu, b6, b7, iv, iw, ix, iy, b8, iz, b9, ca int32
	var iA, iB, iC, iD, cb, iE, cc, cd, iF, iG, iH, iI, ce, iJ, cf, cg int32
	var iK, iL, iM, iN, iO, iP, ch, iQ, ci, cj, iR, iS, iT, e, ck, iU int32
	var cl, iV, iW, cm, iX, cn, co, iY, iZ, cp, cq, i0, cr, cs, i1, ct int32
	var cu, aW, P, i2, i3, i4, i5, Q, i6, i7, R, cv, cw, cx, S, i8 int32
	var i9, cy, ja, jb, r, jc, E, aX, cz, aY, jd, je, jf, aZ, a0, a1 int32
	var jg, jh, cA, cB, ji, jj, jk, cC, cD, a2, T, jl, jm, jn, jo, j int32
	var jp, U, cE, cF, jq, cG, jr, cH, cI, js, V, jt, cJ, ju, cK, cL int32
	var jv, jw, cM, C, cN, jx, cO, jy, jz, cP, jA, cQ, cR, jB, jC, jD int32
	var cS, jE, cT, jF, cU, cV, a3, W, jG, jH, jI, jJ, X, jK, jL, Y int32
	var cW, cX, cY, Z, jM, jN, cZ, jO, jP, s, jQ, F, a4, c0, a5, jR int32
	var jS, jT, a6, a7, a8, jU, jV, c1, c2, jW, jX, jY, c3, c4, a9, aa int32
	var jZ, j0, j1, j2, k, j3, ab, c5, c6, j4, c7, j5, c8, c9, j6, ac int32
	var j7, da, j8, db, dc, j9, ka, dd, de, kb, df, kc, kd, dg, ke, dh int32
	var di, kf, kg, kh, dj, ki, dk, kj, dl, dm, ba, ad, kk, kl, km, kn int32
	var ae, ko, kp, af, dn, do, dp, ag, kq, kr, dq, ks, kt, t, ku, G int32
	var bb, dr, bc, kv, kw, kx, bd, be, bf, ky, kz, ds, dt, kA, kB, kC int32
	var du, dv, bg, ah, kD, kE, kF, kG, l, kH, ai, dw, dx, kI, dy, kJ int32
	var dz, dA, kK, aj, kL, dB, kM, dC, dD, kN, kO, dE, dF, kP, dG, kQ int32
	var kR, dH, kS, dI, dJ, kT, kU, kV, dK, kW, dL, kX, dM, dN, bh, ak int32
	var kY, kZ, k0, k1, al, k2, k3, am, dO, dP, dQ, an, k4, k5, dR, k6 int32
	var k7, u, k8, H, bi, dS, bj, k9, la, lb, bk, bl, bm, lc, ld, dT int32
	var dU, le, lf, lg, dV, dW, bn, ao, lh, li, lj, lk, n, ll, ap, dX int32
	var dY, lm, dZ, ln, d0, d1, lo, aq, lp, d2, lq, d3, d4, lr, ls, d5 int32
	var d6, lt, d7, lu, lv, d8, lw, d9, ea, lx, ly, lz, eb, lA, ec, lB int32
	var ed, ee, bo, ar, lC, lD, lE, lF, as, lG, lH, at, ef, eg, eh, au int32
	var lI, lJ, ei, lK, lL, v, lM, I, bp, ej, bq, lN, lO, lP, br, bs int32
	var bt, lQ, lR, ek, el, lS, lT, lU, em, en, bu, av, lV, lW, lX, lY int32
	var o, lZ, aw, eo, ep, l1, eq, l2, er, es, l3, ax, l4, et, l5, eu int32
	var ev, l6, l7, ew, ex, l8, ey, ez, eA, l9, eB, ma, eC, eD, bv, ay int32
	var mb, mc, md, me, az, mf, mg, aA, eE, eF, eG, aB, mh, mi, eH, mj int32
	var mk, w, ml, J, bw, eI, bx, mm, mn, mo, by, bz, bA, mp, mq, eJ int32
	var eK, mr, ms, mt, eL, eM, bB, aC, mu, mv, mw, mx, p, my, aD, eN int32
	var eO, mz, eP, mA, eQ, eR, mB, aE, mC, eS, mD, eT, eU, mE, mF, eV int32
	var eW, mG, eX, mH, mI, eY, mJ, eZ, e0, mK, mL, mM, e1, mN, e2, mO int32
	var e3, e4, bC, aF, mP, mQ, mR, mS, aG, mT, mU, aH, e5, e6, e7, aI int32
	var mV, mW, e8, mX, mY, x, mZ, K, bD, e9, bE, m0, m1, m2, bF, bG int32
	var bH, m3, m4, fa, fb, m5, m6, m7, fc, fd, bI, aJ, m8, m9, na, nb int32
	var q, nc, aK, fe, ff, nd, fg, ne, fh, fi, nf, aL, ng, fj, nh, fk int32
	var fl, ni, nj, fm, fn, nk, fo, nl, nm, nn, no, np, fp, nq, fq, fr int32
	var nr, ns, nt, nu, nv, fs, nw, ft, fu, nx, ny, fv, fw, nz, fx, nA int32
	var nB, bJ, nC, nD, nE, aM, nF, L, bK, nG, i, fy, nH, fz, bL, nI int32
	var nJ, nK, nL, nM, nN, bM, nO, nP, nQ, aN, nR, fA, fB, bN, nS, nT int32
	var nU, aO, nV, nW, nX, fC, fD, nY, fE, nZ, fF, fG, n0, fH, n1, n2 int32
	var n3, fI, n4, fJ, fK, n5, n6, n7, fL, n8, fM, n9, oa, fN, ob, fO int32
	var fP, oc, od, oe, fQ, of, fR, og, oh, oi, fS, fT, bO, aP, oj, ok int32
	var ol, om, f, fU, on, aQ, fV, fW, oo, fX, fY, fZ, op, f0, oq, f1 int32
	var or, f2, os, f3, ot, f4, ou, ov, ow, ox, oy, oz, oA, f5, oB, f6 int32
	var f7, f8, oC, f9, ga, gb, oD, gc, gd, ge, oE, gf, oF, gg, oG, gh int32
	var oH, gi, oI, gj, oJ, gk, oK, gl, oL, oM, oN, oO, oP, oQ, oR int32
	var g, gm, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, gn, o2, gp, o3 int64
	var o4, o5, o6, gq, gr, o7, gs, o8, o9, pa, gt, gu, pb, pc, pd, pe int64
	var pf, pg, gv, gw, ph, gx, pi, pj, pk, gy, gz, pl, pm, pn, po, pp int64
	var pq, gA, gB, pr, gC, ps, pt, pu, gD, gE, pv, pw, px, py, pz, pA int64
	var gF, gG, pB, gH, pC, pD, pE, gI, gJ, pF, pG, pH, pI, pJ, pK, gK int64
	var gL, pL, gM, pM, pN, pO, gN, gO, pP, pQ, pR, pS, gP, gQ, pT, gR int64
	var pU, pV, pW, gS, gT, pX, pY, pZ, p0, p1, p2, gU, gV, p3, gW, p4 int64
	var p5, p6, gX, gY, p7, p8, aR, p9, qa, y, qb, qc, aS, qd, qe, gZ int64
	var g0, z, g1, qf, qg, aT, qh, qi, g2, g3, A, g4, qj, qk, g5, ql int64
	var qm, qn, qo, qp, g6, qq, g7, qr, qs, bP, g8, g9, qt, qu, qv, qw int64
	var ha, D, hb, hc, hd, he, qx, qy, bQ, qz, qA, qB, qC, hf, qD, qE int64
	var bR, qF, qG, qH, qI, qJ, qK, qL, qM, hg, hh, qN, qO, qP, qQ, hi int64
	var hj, hk, qR, qS, qT, hl, hm, hn, qU, qV, qW, qX, qY, qZ, q0, q1 int64
	var q2, q3, q4, q5, q6, q7, q8, ho, q9, hp, ra, hq, rb, hr, rc, rd int64
	var re, hs, ht, rf, rg, hu, hv, rh, ri, hw, hx, rj, rk, rl, rm, rn int64
	var ro, rp, rq, rr, rs, rt, ru, hy, rv, aU, hz, rw, hA, rx, hB, ry int64
	var hC, rz, hD, rA, hE, rB, B, rC, rD, rE, rF, rG, rH, rI, rJ, hF int64
	var hG, hH int64
	var rK, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW float64
	var rL, rM, hX, hY, hZ, h0, h1, bS, rN, rO, h2, h3, h4, h5, bT, h6 float64
	var h7, h8, h9, bU, rP float64
	ia = m.G0
	b = ia - 6272
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ib-(b+2176)) < 131073 {
		goto r
	}
	Fn390(m, b+2176)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
r:
	g = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g
	id = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[2]))))
	aV = bV * 12
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	ie = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	if uint32(ie) <= uint32(N) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))) = N + bW
	ig = *(*int32)(unsafe.Add(a, _consts[5]))
	ih = 37
	*(*uint8)(unsafe.Add(a, uint32(ig+int32(uint32(N)>>4)))) = uint8(ih)
	c = N
T:
	ij = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ij+c))) = id
	O = c + 32
	bX = 0
U:
	bY = 0
	ik = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = ik + O
	*(*uint8)(unsafe.Add(a, uint32(bZ+-16))) = uint8(bY)
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(bZ+-24))) = gm
	il = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = il + O
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(b0+-8))) = gm
	b1 = bX + 2
	if 16 != b1 {
		O = O + 32
		bX = b1
		goto U
	}
	im = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(im+c)+4)) = 16
	d = h + c
	in = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4678253750907830272
	io = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b2 == io {
		goto s
	}
	if uint32(c) < uint32(b2) {
		goto V
	}
	ip = *(*int32)(unsafe.Add(a, _consts[8]))
	b3 = int32(uint32(c) >> 5)
	b4 = ip + b3&134217472 + b3&224
	oS = *(*int64)(unsafe.Add(a, uint32(b4)))
	oT = *(*int64)(unsafe.Add(a, uint32(b4)+16))
	if oS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(oT^-1) == 0 {
		goto s
	}
V:
	iq = *(*int32)(unsafe.Add(a, _consts[7]))
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(c)>>9)))) = uint8(ir)
s:
	is = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(is)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4678255949931085824
	it = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b5 == it {
		goto t
	}
	if uint32(c) < uint32(b5) {
		goto W
	}
	iu = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = int32(uint32(c) >> 5)
	b7 = iu + b6&134217472 + b6&224
	oU = *(*int64)(unsafe.Add(a, uint32(b7)))
	oV = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if oU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(oV^-1) == 0 {
		goto t
	}
W:
	iv = *(*int32)(unsafe.Add(a, _consts[7]))
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(iv+int32(uint32(c)>>9)))) = uint8(iw)
t:
	ix = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ix)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4678257049442713600
	iy = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b8 == iy {
		goto u
	}
	if uint32(c) < uint32(b8) {
		goto X
	}
	iz = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = int32(uint32(c) >> 5)
	ca = iz + b9&134217472 + b9&224
	oW = *(*int64)(unsafe.Add(a, uint32(ca)))
	oX = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	if oW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(oX^-1) == 0 {
		goto u
	}
X:
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(iA+int32(uint32(c)>>9)))) = uint8(iB)
u:
	iC = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(iC)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4678258148954341376
	iD = 0
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == iD {
		goto v
	}
	if uint32(c) < uint32(cb) {
		goto Y
	}
	iE = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = int32(uint32(c) >> 5)
	cd = iE + cc&134217472 + cc&224
	oY = *(*int64)(unsafe.Add(a, uint32(cd)))
	oZ = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if oY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(oZ^-1) == 0 {
		goto v
	}
Y:
	iF = *(*int32)(unsafe.Add(a, _consts[7]))
	iG = 1
	*(*uint8)(unsafe.Add(a, uint32(iF+int32(uint32(c)>>9)))) = uint8(iG)
v:
	iH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(iH)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4678259248465969152
	iI = 0
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	if ce == iI {
		goto w
	}
	if uint32(c) < uint32(ce) {
		goto Z
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = int32(uint32(c) >> 5)
	cg = iJ + cf&134217472 + cf&224
	o0 = *(*int64)(unsafe.Add(a, uint32(cg)))
	o1 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if o0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(o1^-1) == 0 {
		goto w
	}
Z:
	iK = *(*int32)(unsafe.Add(a, _consts[7]))
	iL = 1
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(c)>>9)))) = uint8(iL)
w:
	iM = Fn663(m)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(iM)
	gn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gn
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = o2
	Fn1867(m, b+4224, b+1344, 66672, 1052040)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	rK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(gp)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = rK
	if uint32(base.I32_wrap_i64(gp)) < 3 {
		goto c
	}
	iP = 0
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	if ch == iP {
		goto c
	}
	if uint32(c) < uint32(ch) {
		goto aa
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = int32(uint32(c) >> 5)
	cj = iQ + ci&134217472 + ci&224
	o3 = *(*int64)(unsafe.Add(a, uint32(cj)))
	o4 = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if o3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(o4^-1) == 0 {
		goto c
	}
aa:
	iR = *(*int32)(unsafe.Add(a, _consts[7]))
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(iR+int32(uint32(c)>>9)))) = uint8(iS)
c:
	iT = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	ck = Fn1738(m, iT, 6)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = ck + iU
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cl))) = e + 4
	iV = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(iV)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(ck)
	iW = 0
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	if cm == iW {
		goto x
	}
	if uint32(c) < uint32(cm) {
		goto ab
	}
	iX = *(*int32)(unsafe.Add(a, _consts[8]))
	cn = int32(uint32(c) >> 5)
	co = iX + cn&134217472 + cn&224
	o5 = *(*int64)(unsafe.Add(a, uint32(co)))
	o6 = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if o5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(o6^-1) == 0 {
		goto x
	}
ab:
	iY = *(*int32)(unsafe.Add(a, _consts[7]))
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(c)>>9)))) = uint8(iZ)
x:
	cp = 0
	cq = Fn1738(m, cp, 6)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = cq + i0
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr))) = e + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hI = base.F64_convert_i32_u(cq)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hI
	cs = b + 2144
	i1 = 2
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[2]))))
	aW = ct * 12
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	if uint32(i2) <= uint32(P) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[3]))) = P + cu
	i3 = *(*int32)(unsafe.Add(a, _consts[5]))
	i4 = 7
	*(*uint8)(unsafe.Add(a, uint32(i3+int32(uint32(P)>>4)))) = uint8(i4)
	Q = P
ad:
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cs))) = base.F64_convert_i32_u(Q)
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = i7 + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(i1)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(i6)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	cv = Q + 16
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto ae
	}
	cx = cw
af:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cx
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	S = h + base.I32_trunc_sat_f64_u(hJ)
	i8 = 6
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(i8)
	*(*float64)(unsafe.Add(a, uint32(S)+24)) = hI
	i9 = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(i9)
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if cy != 0 {
		goto ag
	}
	ja = 0
	jb = m.G0
	r = jb - 32
	m.G0 = r
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[36])))
	aX = Fn1828(m, E, E)
	a = m.M
	cz = E << 3
	if cz == ja {
		goto ah
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	jd = *(*int32)(unsafe.Add(a, uint32(aY+aX)+4))
	base.MemoryCopy(m, aY+jd, aY+70304, cz)
ah:
	if E < 1 {
		goto ai
	}
	je = 0
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = 70304
	a0 = je
	a1 = jf
aj:
	gq = *(*int64)(unsafe.Add(a, uint32(a1+aZ)))
	if gq&-8796093022208 != -1618481116086272 {
		cA = a1
		goto ak
	}
	jg = Fn1837(m, base.I32_wrap_i64(gq))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = base.F64_convert_i32_u(jg)
	gr = 72
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gr
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gr
	o7 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = o7
	Fn1834(m, aX, a0, r)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = jh
ak:
	cB = a0 + 1
	if E != cB {
		aZ = aZ + 8
		a0 = cB
		a1 = cA
		goto aj
	}
ai:
	m.G0 = r + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aX)
	gs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gs
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pa
	Fn721(m, b+4224, b+1328, 1053912, b+1312)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
al:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto y
	}
	jj = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(jj-(b+4224)) < 131073 {
		goto y
	}
	Fn390(m, b+4224)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
y:
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[2]))))
	a2 = cC * 12
	T = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	jl = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if uint32(jl) <= uint32(T) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = T + cD
	jm = *(*int32)(unsafe.Add(a, _consts[5]))
	jn = 37
	*(*uint8)(unsafe.Add(a, uint32(jm+int32(uint32(T)>>4)))) = uint8(jn)
	j = T
an:
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(jp+j))) = c
	U = j + 32
	cE = 0
ao:
	cF = 0
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = jq + U
	*(*uint8)(unsafe.Add(a, uint32(cG+-16))) = uint8(cF)
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(cG+-24))) = gu
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = jr + U
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cF)
	*(*int64)(unsafe.Add(a, uint32(cH+-8))) = gu
	cI = cE + 2
	if 2 != cI {
		U = U + 32
		cE = cI
		goto ao
	}
	js = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(js+j)+4)) = 2
	V = h + j
	*(*uint8)(unsafe.Add(a, uint32(V)+32)) = uint8(gt)
	*(*float64)(unsafe.Add(a, uint32(V)+24)) = hJ
	if uint32(base.I32_wrap_i64(gt)) < 3 {
		goto d
	}
	jt = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if cJ == jt {
		goto d
	}
	if uint32(j) < uint32(cJ) {
		goto ap
	}
	ju = *(*int32)(unsafe.Add(a, _consts[8]))
	cK = int32(uint32(j) >> 5)
	cL = ju + cK&134217472 + cK&224
	pb = *(*int64)(unsafe.Add(a, uint32(cL)))
	pc = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	if pb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(pc^-1) == 0 {
		goto d
	}
ap:
	jv = *(*int32)(unsafe.Add(a, _consts[7]))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(jv+int32(uint32(j)>>9)))) = uint8(jw)
d:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	C = e + 3
	cN = Fn1738(m, cM, 6)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = cN + jx
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(cO))) = C
	jy = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(jy)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(cN)
	jz = 0
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	if cP == jz {
		goto z
	}
	if uint32(c) < uint32(cP) {
		goto aq
	}
	jA = *(*int32)(unsafe.Add(a, _consts[8]))
	cQ = int32(uint32(c) >> 5)
	cR = jA + cQ&134217472 + cQ&224
	pd = *(*int64)(unsafe.Add(a, uint32(cR)))
	pe = *(*int64)(unsafe.Add(a, uint32(cR)+16))
	if pd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pe^-1) == 0 {
		goto z
	}
aq:
	jB = *(*int32)(unsafe.Add(a, _consts[7]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(c)>>9)))) = uint8(jC)
z:
	jD = 0
	cS = Fn1738(m, jD, 6)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = cS + jE
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cT))) = e + 76
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hK = base.F64_convert_i32_u(cS)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hK
	jF = 2
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[2]))))
	a3 = cU * 12
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	jG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if uint32(jG) <= uint32(W) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3]))) = W + cV
	jH = *(*int32)(unsafe.Add(a, _consts[5]))
	jI = 7
	*(*uint8)(unsafe.Add(a, uint32(jH+int32(uint32(W)>>4)))) = uint8(jI)
	X = W
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(X)
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = jL + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(jF)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(jK)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	cW = X + 16
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto at
	}
	cY = cX
au:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cY
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pg
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	Z = h + base.I32_trunc_sat_f64_u(hL)
	jM = 6
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(jM)
	*(*float64)(unsafe.Add(a, uint32(Z)+24)) = hK
	jN = 1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(jN)
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	if cZ != 0 {
		goto av
	}
	jO = 0
	jP = m.G0
	s = jP - 32
	m.G0 = s
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[38])))
	a4 = Fn1828(m, F, F)
	a = m.M
	c0 = F << 3
	if c0 == jO {
		goto aw
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	jR = *(*int32)(unsafe.Add(a, uint32(a5+a4)+4))
	base.MemoryCopy(m, a5+jR, a5+70360, c0)
aw:
	if F < 1 {
		goto ax
	}
	jS = 0
	jT = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = 70360
	a7 = jS
	a8 = jT
ay:
	gv = *(*int64)(unsafe.Add(a, uint32(a8+a6)))
	if gv&-8796093022208 != -1618481116086272 {
		c1 = a8
		goto az
	}
	jU = Fn1837(m, base.I32_wrap_i64(gv))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_convert_i32_u(jU)
	gw = 72
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gw
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gw
	ph = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = ph
	Fn1834(m, a4, a7, s)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = jV
az:
	c2 = a7 + 1
	if F != c2 {
		a6 = a6 + 8
		a7 = c2
		a8 = c1
		goto ay
	}
ax:
	m.G0 = s + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(a4)
	gx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gx
	pi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pk
	Fn721(m, b+4224, b+1296, 1053984, b+1280)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
aA:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto A
	}
	jX = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(jX-(b+4224)) < 131073 {
		goto A
	}
	Fn390(m, b+4224)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
A:
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<1)+uint32(_consts[2]))))
	a9 = c3 * 12
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	jZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	if uint32(jZ) <= uint32(aa) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3]))) = aa + c4
	j0 = *(*int32)(unsafe.Add(a, _consts[5]))
	j1 = 37
	*(*uint8)(unsafe.Add(a, uint32(j0+int32(uint32(aa)>>4)))) = uint8(j1)
	k = aa
aC:
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j3+k))) = c
	ab = k + 32
	c5 = 0
aD:
	c6 = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = j4 + ab
	*(*uint8)(unsafe.Add(a, uint32(c7+-16))) = uint8(c6)
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(c7+-24))) = gz
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = j5 + ab
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(c8+-8))) = gz
	c9 = c5 + 2
	if 2 != c9 {
		ab = ab + 32
		c5 = c9
		goto aD
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j6+k)+4)) = 2
	ac = h + k
	*(*uint8)(unsafe.Add(a, uint32(ac)+32)) = uint8(gy)
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = hL
	if uint32(base.I32_wrap_i64(gy)) < 3 {
		goto e
	}
	j7 = 0
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	if da == j7 {
		goto e
	}
	if uint32(k) < uint32(da) {
		goto aE
	}
	j8 = *(*int32)(unsafe.Add(a, _consts[8]))
	db = int32(uint32(k) >> 5)
	dc = j8 + db&134217472 + db&224
	pl = *(*int64)(unsafe.Add(a, uint32(dc)))
	pm = *(*int64)(unsafe.Add(a, uint32(dc)+16))
	if pl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(pm^-1) == 0 {
		goto e
	}
aE:
	j9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ka = 1
	*(*uint8)(unsafe.Add(a, uint32(j9+int32(uint32(k)>>9)))) = uint8(ka)
e:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	de = Fn1738(m, dd, 6)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, _consts[0]))
	df = de + kb
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(df))) = C
	kc = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(kc)
	hM = base.F64_convert_i32_u(de)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hM
	kd = 0
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	if dg == kd {
		goto B
	}
	if uint32(c) < uint32(dg) {
		goto aF
	}
	ke = *(*int32)(unsafe.Add(a, _consts[8]))
	dh = int32(uint32(c) >> 5)
	di = ke + dh&134217472 + dh&224
	pn = *(*int64)(unsafe.Add(a, uint32(di)))
	po = *(*int64)(unsafe.Add(a, uint32(di)+16))
	if pn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(po^-1) == 0 {
		goto B
	}
aF:
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	kg = 1
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(c)>>9)))) = uint8(kg)
B:
	kh = 0
	dj = Fn1738(m, kh, 6)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = dj + ki
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dk))) = e + 77
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hN = base.F64_convert_i32_u(dj)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hN
	kj = 2
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[2]))))
	ba = dl * 12
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	kk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if uint32(kk) <= uint32(ad) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3]))) = ad + dm
	kl = *(*int32)(unsafe.Add(a, _consts[5]))
	km = 7
	*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(ad)>>4)))) = uint8(km)
	ae = ad
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ae)
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	af = kp + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(kj)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ko)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	dn = ae + 16
	do = 2147483647
	if uint32(dn) < uint32(do) {
		goto aI
	}
	dp = do
aJ:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dp
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pq
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ag = h + base.I32_trunc_sat_f64_u(hO)
	kq = 6
	*(*uint8)(unsafe.Add(a, uint32(ag)+16)) = uint8(kq)
	*(*float64)(unsafe.Add(a, uint32(ag)+24)) = hN
	kr = 1
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(kr)
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if dq != 0 {
		goto aK
	}
	ks = 0
	kt = m.G0
	t = kt - 32
	m.G0 = t
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[40])))
	bb = Fn1828(m, G, G)
	a = m.M
	dr = G << 3
	if dr == ks {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	kv = *(*int32)(unsafe.Add(a, uint32(bc+bb)+4))
	base.MemoryCopy(m, bc+kv, bc+71976, dr)
aL:
	if G < 1 {
		goto aM
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = 71976
	be = kw
	bf = kx
aN:
	gA = *(*int64)(unsafe.Add(a, uint32(bf+bd)))
	if gA&-8796093022208 != -1618481116086272 {
		ds = bf
		goto aO
	}
	ky = Fn1837(m, base.I32_wrap_i64(gA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(ky)
	gB = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gB
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gB
	pr = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = pr
	Fn1834(m, bb, be, t)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = kz
aO:
	dt = be + 1
	if G != dt {
		bd = bd + 8
		be = dt
		bf = ds
		goto aN
	}
aM:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bb)
	gC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gC
	ps = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pu
	Fn721(m, b+4224, b+1264, 1054704, b+1248)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
aP:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto C
	}
	kB = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(kB-(b+4224)) < 131073 {
		goto C
	}
	Fn390(m, b+4224)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
C:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1)+uint32(_consts[2]))))
	bg = du * 12
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	kD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(kD) <= uint32(ah) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = ah + dv
	kE = *(*int32)(unsafe.Add(a, _consts[5]))
	kF = 37
	*(*uint8)(unsafe.Add(a, uint32(kE+int32(uint32(ah)>>4)))) = uint8(kF)
	l = ah
aR:
	kH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kH+l))) = c
	ai = l + 32
	dw = 0
aS:
	dx = 0
	kI = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = kI + ai
	*(*uint8)(unsafe.Add(a, uint32(dy+-16))) = uint8(dx)
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(dy+-24))) = gE
	kJ = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = kJ + ai
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dx)
	*(*int64)(unsafe.Add(a, uint32(dz+-8))) = gE
	dA = dw + 2
	if 2 != dA {
		ai = ai + 32
		dw = dA
		goto aS
	}
	kK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(kK+l)+4)) = 2
	aj = h + l
	*(*uint8)(unsafe.Add(a, uint32(aj)+32)) = uint8(gD)
	*(*float64)(unsafe.Add(a, uint32(aj)+24)) = hO
	if uint32(base.I32_wrap_i64(gD)) < 3 {
		goto f
	}
	kL = 0
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	if dB == kL {
		goto f
	}
	if uint32(l) < uint32(dB) {
		goto aT
	}
	kM = *(*int32)(unsafe.Add(a, _consts[8]))
	dC = int32(uint32(l) >> 5)
	dD = kM + dC&134217472 + dC&224
	pv = *(*int64)(unsafe.Add(a, uint32(dD)))
	pw = *(*int64)(unsafe.Add(a, uint32(dD)+16))
	if pv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(pw^-1) == 0 {
		goto f
	}
aT:
	kN = *(*int32)(unsafe.Add(a, _consts[7]))
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(kN+int32(uint32(l)>>9)))) = uint8(kO)
f:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(dE)
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	dF = Fn1738(m, dE, 6)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = dF + kP
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(dG))) = C
	kQ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(kQ)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(dF)
	kR = 0
	dH = *(*int32)(unsafe.Add(a, _consts[6]))
	if dH == kR {
		goto D
	}
	if uint32(c) < uint32(dH) {
		goto aU
	}
	kS = *(*int32)(unsafe.Add(a, _consts[8]))
	dI = int32(uint32(c) >> 5)
	dJ = kS + dI&134217472 + dI&224
	px = *(*int64)(unsafe.Add(a, uint32(dJ)))
	py = *(*int64)(unsafe.Add(a, uint32(dJ)+16))
	if px&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(py^-1) == 0 {
		goto D
	}
aU:
	kT = *(*int32)(unsafe.Add(a, _consts[7]))
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(kT+int32(uint32(c)>>9)))) = uint8(kU)
D:
	kV = 0
	dK = Fn1738(m, kV, 6)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = dK + kW
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = e + 96
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hP = base.F64_convert_i32_u(dK)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hP
	kX = 2
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dM<<1)+uint32(_consts[2]))))
	bh = dM * 12
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	kY = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	if uint32(kY) <= uint32(ak) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3]))) = ak + dN
	kZ = *(*int32)(unsafe.Add(a, _consts[5]))
	k0 = 7
	*(*uint8)(unsafe.Add(a, uint32(kZ+int32(uint32(ak)>>4)))) = uint8(k0)
	al = ak
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(al)
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = k3 + al
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(kX)
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(k2)
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = 65536
	dO = al + 16
	dP = 2147483647
	if uint32(dO) < uint32(dP) {
		goto aX
	}
	dQ = dP
aY:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dQ
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pA
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	an = h + base.I32_trunc_sat_f64_u(hQ)
	k4 = 6
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(k4)
	*(*float64)(unsafe.Add(a, uint32(an)+24)) = hP
	k5 = 1
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(k5)
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if dR != 0 {
		goto aZ
	}
	k6 = 0
	k7 = m.G0
	u = k7 - 32
	m.G0 = u
	k8 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[42])))
	bi = Fn1828(m, H, H)
	a = m.M
	dS = H << 3
	if dS == k6 {
		goto a0
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	k9 = *(*int32)(unsafe.Add(a, uint32(bj+bi)+4))
	base.MemoryCopy(m, bj+k9, bj+72096, dS)
a0:
	if H < 1 {
		goto a1
	}
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = 72096
	bl = la
	bm = lb
a2:
	gF = *(*int64)(unsafe.Add(a, uint32(bm+bk)))
	if gF&-8796093022208 != -1618481116086272 {
		dT = bm
		goto a3
	}
	lc = Fn1837(m, base.I32_wrap_i64(gF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(lc)
	gG = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gG
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gG
	pB = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = pB
	Fn1834(m, bi, bl, u)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = ld
a3:
	dU = bl + 1
	if H != dU {
		bk = bk + 8
		bl = dU
		bm = dT
		goto a2
	}
a1:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(bi)
	gH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gH
	pC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pE
	Fn721(m, b+4224, b+1232, 1054848, b+1216)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
a4:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(lf-(b+4224)) < 131073 {
		goto E
	}
	Fn390(m, b+4224)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
E:
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV<<1)+uint32(_consts[2]))))
	bn = dV * 12
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	lh = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	if uint32(lh) <= uint32(ao) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))) = ao + dW
	li = *(*int32)(unsafe.Add(a, _consts[5]))
	lj = 37
	*(*uint8)(unsafe.Add(a, uint32(li+int32(uint32(ao)>>4)))) = uint8(lj)
	n = ao
a6:
	ll = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ll+n))) = c
	ap = n + 32
	dX = 0
a7:
	dY = 0
	lm = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = lm + ap
	*(*uint8)(unsafe.Add(a, uint32(dZ+-16))) = uint8(dY)
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(dZ+-24))) = gJ
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = ln + ap
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(d0+-8))) = gJ
	d1 = dX + 2
	if 2 != d1 {
		ap = ap + 32
		dX = d1
		goto a7
	}
	lo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lo+n)+4)) = 2
	aq = h + n
	*(*uint8)(unsafe.Add(a, uint32(aq)+32)) = uint8(gI)
	*(*float64)(unsafe.Add(a, uint32(aq)+24)) = hQ
	if uint32(base.I32_wrap_i64(gI)) < 3 {
		goto g
	}
	lp = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d2 == lp {
		goto g
	}
	if uint32(n) < uint32(d2) {
		goto a8
	}
	lq = *(*int32)(unsafe.Add(a, _consts[8]))
	d3 = int32(uint32(n) >> 5)
	d4 = lq + d3&134217472 + d3&224
	pF = *(*int64)(unsafe.Add(a, uint32(d4)))
	pG = *(*int64)(unsafe.Add(a, uint32(d4)+16))
	if pF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(pG^-1) == 0 {
		goto g
	}
a8:
	lr = *(*int32)(unsafe.Add(a, _consts[7]))
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(lr+int32(uint32(n)>>9)))) = uint8(ls)
g:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(d5)
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	d6 = Fn1738(m, d5, 6)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = d6 + lt
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d7))) = C
	lu = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(lu)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(d6)
	lv = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d8 == lv {
		goto F
	}
	if uint32(c) < uint32(d8) {
		goto a9
	}
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	d9 = int32(uint32(c) >> 5)
	ea = lw + d9&134217472 + d9&224
	pH = *(*int64)(unsafe.Add(a, uint32(ea)))
	pI = *(*int64)(unsafe.Add(a, uint32(ea)+16))
	if pH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(pI^-1) == 0 {
		goto F
	}
a9:
	lx = *(*int32)(unsafe.Add(a, _consts[7]))
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(lx+int32(uint32(c)>>9)))) = uint8(ly)
F:
	lz = 0
	eb = Fn1738(m, lz, 6)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = eb + lA
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ec))) = e + 98
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hR = base.F64_convert_i32_u(eb)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hR
	lB = 2
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ed<<1)+uint32(_consts[2]))))
	bo = ed * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	lC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if uint32(lC) <= uint32(ar) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3]))) = ar + ee
	lD = *(*int32)(unsafe.Add(a, _consts[5]))
	lE = 7
	*(*uint8)(unsafe.Add(a, uint32(lD+int32(uint32(ar)>>4)))) = uint8(lE)
	as = ar
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(as)
	lG = 0
	lH = *(*int32)(unsafe.Add(a, _consts[0]))
	at = lH + as
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(lB)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(lG)
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 65536
	ef = as + 16
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto bc
	}
	eh = eg
bd:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = eh
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pK
	hS = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	au = h + base.I32_trunc_sat_f64_u(hS)
	lI = 6
	*(*uint8)(unsafe.Add(a, uint32(au)+16)) = uint8(lI)
	*(*float64)(unsafe.Add(a, uint32(au)+24)) = hR
	lJ = 1
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(lJ)
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if ei != 0 {
		goto be
	}
	lK = 0
	lL = m.G0
	v = lL - 32
	m.G0 = v
	lM = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[44])))
	bp = Fn1828(m, I, I)
	a = m.M
	ej = I << 3
	if ej == lK {
		goto bf
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = *(*int32)(unsafe.Add(a, uint32(bq+bp)+4))
	base.MemoryCopy(m, bq+lN, bq+100032, ej)
bf:
	if I < 1 {
		goto bg
	}
	lO = 0
	lP = *(*int32)(unsafe.Add(a, _consts[0]))
	br = 100032
	bs = lO
	bt = lP
bh:
	gK = *(*int64)(unsafe.Add(a, uint32(bt+br)))
	if gK&-8796093022208 != -1618481116086272 {
		ek = bt
		goto bi
	}
	lQ = Fn1837(m, base.I32_wrap_i64(gK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(lQ)
	gL = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gL
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gL
	pL = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = pL
	Fn1834(m, bp, bs, v)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = lR
bi:
	el = bs + 1
	if I != el {
		br = br + 8
		bs = el
		bt = ek
		goto bh
	}
bg:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bp)
	gM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gM
	pM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pO
	Fn721(m, b+4224, b+1200, 1062336, b+1184)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
bj:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto G
	}
	lT = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(lT-(b+4224)) < 131073 {
		goto G
	}
	Fn390(m, b+4224)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
G:
	em = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(em<<1)+uint32(_consts[2]))))
	bu = em * 12
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	lV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if uint32(lV) <= uint32(av) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3]))) = av + en
	lW = *(*int32)(unsafe.Add(a, _consts[5]))
	lX = 37
	*(*uint8)(unsafe.Add(a, uint32(lW+int32(uint32(av)>>4)))) = uint8(lX)
	o = av
bl:
	lZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(lZ+o))) = c
	aw = o + 32
	eo = 0
bm:
	ep = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = l1 + aw
	*(*uint8)(unsafe.Add(a, uint32(eq+-16))) = uint8(ep)
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(eq+-24))) = gO
	l2 = *(*int32)(unsafe.Add(a, _consts[0]))
	er = l2 + aw
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(ep)
	*(*int64)(unsafe.Add(a, uint32(er+-8))) = gO
	es = eo + 2
	if 2 != es {
		aw = aw + 32
		eo = es
		goto bm
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3+o)+4)) = 2
	ax = h + o
	*(*uint8)(unsafe.Add(a, uint32(ax)+32)) = uint8(gN)
	*(*float64)(unsafe.Add(a, uint32(ax)+24)) = hS
	if uint32(base.I32_wrap_i64(gN)) < 3 {
		goto h
	}
	l4 = 0
	et = *(*int32)(unsafe.Add(a, _consts[6]))
	if et == l4 {
		goto h
	}
	if uint32(o) < uint32(et) {
		goto bn
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[8]))
	eu = int32(uint32(o) >> 5)
	ev = l5 + eu&134217472 + eu&224
	pP = *(*int64)(unsafe.Add(a, uint32(ev)))
	pQ = *(*int64)(unsafe.Add(a, uint32(ev)+16))
	if pP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(pQ^-1) == 0 {
		goto h
	}
bn:
	l6 = *(*int32)(unsafe.Add(a, _consts[7]))
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6+int32(uint32(o)>>9)))) = uint8(l7)
h:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	ex = Fn1738(m, ew, 6)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = ex + l8
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ey))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(ex)
	ez = 0
	eA = Fn1738(m, ez, 6)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = eA + l9
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eB))) = e + 315
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hT = base.F64_convert_i32_u(eA)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hT
	ma = 2
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[2]))))
	bv = eC * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	mb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if uint32(mb) <= uint32(ay) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3]))) = ay + eD
	mc = *(*int32)(unsafe.Add(a, _consts[5]))
	md = 7
	*(*uint8)(unsafe.Add(a, uint32(mc+int32(uint32(ay)>>4)))) = uint8(md)
	az = ay
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(az)
	mf = 0
	mg = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = mg + az
	*(*uint16)(unsafe.Add(a, uint32(aA)+2)) = uint16(ma)
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(mf)
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = 65536
	eE = az + 16
	eF = 2147483647
	if uint32(eE) < uint32(eF) {
		goto bq
	}
	eG = eF
br:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eG
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = pS
	hU = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aB = h + base.I32_trunc_sat_f64_u(hU)
	mh = 6
	*(*uint8)(unsafe.Add(a, uint32(aB)+16)) = uint8(mh)
	*(*float64)(unsafe.Add(a, uint32(aB)+24)) = hT
	mi = 1
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(mi)
	eH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	if eH != 0 {
		goto bs
	}
	mj = 0
	mk = m.G0
	w = mk - 32
	m.G0 = w
	ml = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[46])))
	bw = Fn1828(m, J, J)
	a = m.M
	eI = J << 3
	if eI == mj {
		goto bt
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	mm = *(*int32)(unsafe.Add(a, uint32(bx+bw)+4))
	base.MemoryCopy(m, bx+mm, bx+100192, eI)
bt:
	if J < 1 {
		goto bu
	}
	mn = 0
	mo = *(*int32)(unsafe.Add(a, _consts[0]))
	by = 100192
	bz = mn
	bA = mo
bv:
	gP = *(*int64)(unsafe.Add(a, uint32(bA+by)))
	if gP&-8796093022208 != -1618481116086272 {
		eJ = bA
		goto bw
	}
	mp = Fn1837(m, base.I32_wrap_i64(gP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(mp)
	gQ = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = gQ
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gQ
	pT = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = pT
	Fn1834(m, bw, bz, w)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = mq
bw:
	eK = bz + 1
	if J != eK {
		by = by + 8
		bz = eK
		bA = eJ
		goto bv
	}
bu:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bw)
	gR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gR
	pU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pW
	Fn721(m, b+4224, b+1168, 1062480, b+1152)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
bx:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto H
	}
	ms = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ms-(b+4224)) < 131073 {
		goto H
	}
	Fn390(m, b+4224)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
H:
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL<<1)+uint32(_consts[2]))))
	bB = eL * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	mu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	if uint32(mu) <= uint32(aC) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3]))) = aC + eM
	mv = *(*int32)(unsafe.Add(a, _consts[5]))
	mw = 37
	*(*uint8)(unsafe.Add(a, uint32(mv+int32(uint32(aC)>>4)))) = uint8(mw)
	p = aC
bz:
	my = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(my+p))) = c
	aD = p + 32
	eN = 0
bA:
	eO = 0
	mz = *(*int32)(unsafe.Add(a, _consts[0]))
	eP = mz + aD
	*(*uint8)(unsafe.Add(a, uint32(eP+-16))) = uint8(eO)
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(eP+-24))) = gT
	mA = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = mA + aD
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(eO)
	*(*int64)(unsafe.Add(a, uint32(eQ+-8))) = gT
	eR = eN + 2
	if 2 != eR {
		aD = aD + 32
		eN = eR
		goto bA
	}
	mB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mB+p)+4)) = 2
	aE = h + p
	*(*uint8)(unsafe.Add(a, uint32(aE)+32)) = uint8(gS)
	*(*float64)(unsafe.Add(a, uint32(aE)+24)) = hU
	if uint32(base.I32_wrap_i64(gS)) < 3 {
		goto i
	}
	mC = 0
	eS = *(*int32)(unsafe.Add(a, _consts[6]))
	if eS == mC {
		goto i
	}
	if uint32(p) < uint32(eS) {
		goto bB
	}
	mD = *(*int32)(unsafe.Add(a, _consts[8]))
	eT = int32(uint32(p) >> 5)
	eU = mD + eT&134217472 + eT&224
	pX = *(*int64)(unsafe.Add(a, uint32(eU)))
	pY = *(*int64)(unsafe.Add(a, uint32(eU)+16))
	if pX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(pY^-1) == 0 {
		goto i
	}
bB:
	mE = *(*int32)(unsafe.Add(a, _consts[7]))
	mF = 1
	*(*uint8)(unsafe.Add(a, uint32(mE+int32(uint32(p)>>9)))) = uint8(mF)
i:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 0
	eW = Fn1738(m, eV, 6)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = eW + mG
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(eX))) = C
	mH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(mH)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(eW)
	mI = 0
	eY = *(*int32)(unsafe.Add(a, _consts[6]))
	if eY == mI {
		goto I
	}
	if uint32(c) < uint32(eY) {
		goto bC
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[8]))
	eZ = int32(uint32(c) >> 5)
	e0 = mJ + eZ&134217472 + eZ&224
	pZ = *(*int64)(unsafe.Add(a, uint32(e0)))
	p0 = *(*int64)(unsafe.Add(a, uint32(e0)+16))
	if pZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(p0^-1) == 0 {
		goto I
	}
bC:
	mK = *(*int32)(unsafe.Add(a, _consts[7]))
	mL = 1
	*(*uint8)(unsafe.Add(a, uint32(mK+int32(uint32(c)>>9)))) = uint8(mL)
I:
	mM = 0
	e1 = Fn1738(m, mM, 6)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = e1 + mN
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e2))) = e + 317
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	hV = base.F64_convert_i32_u(e1)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = hV
	mO = 2
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(e3<<1)+uint32(_consts[2]))))
	bC = e3 * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3])))
	mP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	if uint32(mP) <= uint32(aF) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3]))) = aF + e4
	mQ = *(*int32)(unsafe.Add(a, _consts[5]))
	mR = 7
	*(*uint8)(unsafe.Add(a, uint32(mQ+int32(uint32(aF)>>4)))) = uint8(mR)
	aG = aF
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aG)
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = mU + aG
	*(*uint16)(unsafe.Add(a, uint32(aH)+2)) = uint16(mO)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(mT)
	*(*int64)(unsafe.Add(a, uint32(aH)+4)) = 65536
	e5 = aG + 16
	e6 = 2147483647
	if uint32(e5) < uint32(e6) {
		goto bF
	}
	e7 = e6
bG:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = e7
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = p2
	hW = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	aI = h + base.I32_trunc_sat_f64_u(hW)
	mV = 6
	*(*uint8)(unsafe.Add(a, uint32(aI)+16)) = uint8(mV)
	*(*float64)(unsafe.Add(a, uint32(aI)+24)) = hV
	mW = 1
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(mW)
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if e8 != 0 {
		goto bH
	}
	mX = 0
	mY = m.G0
	x = mY - 32
	m.G0 = x
	mZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[48])))
	bD = Fn1828(m, K, K)
	a = m.M
	e9 = K << 3
	if e9 == mX {
		goto bI
	}
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	m0 = *(*int32)(unsafe.Add(a, uint32(bE+bD)+4))
	base.MemoryCopy(m, bE+m0, bE+100256, e9)
bI:
	if K < 1 {
		goto bJ
	}
	m1 = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = 100256
	bG = m1
	bH = m2
bK:
	gU = *(*int64)(unsafe.Add(a, uint32(bH+bF)))
	if gU&-8796093022208 != -1618481116086272 {
		fa = bH
		goto bL
	}
	m3 = Fn1837(m, base.I32_wrap_i64(gU))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(m3)
	gV = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = gV
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = gV
	p3 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = p3
	Fn1834(m, bD, bG, x)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = m4
bL:
	fb = bG + 1
	if K != fb {
		bF = bF + 8
		bG = fb
		bH = fa
		goto bK
	}
bJ:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bD)
	gW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gW
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p6
	Fn721(m, b+4224, b+1136, 1062552, b+1120)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
bM:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 33030144 <= uint32(b+4224) {
		goto J
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(m6-(b+4224)) < 131073 {
		goto J
	}
	Fn390(m, b+4224)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
J:
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fc<<1)+uint32(_consts[2]))))
	bI = fc * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	if uint32(m8) <= uint32(aJ) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3]))) = aJ + fd
	m9 = *(*int32)(unsafe.Add(a, _consts[5]))
	na = 37
	*(*uint8)(unsafe.Add(a, uint32(m9+int32(uint32(aJ)>>4)))) = uint8(na)
	q = aJ
bO:
	nc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nc+q))) = c
	aK = q + 32
	fe = 0
bP:
	ff = 0
	nd = *(*int32)(unsafe.Add(a, _consts[0]))
	fg = nd + aK
	*(*uint8)(unsafe.Add(a, uint32(fg+-16))) = uint8(ff)
	gY = 0
	*(*int64)(unsafe.Add(a, uint32(fg+-24))) = gY
	ne = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = ne + aK
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(ff)
	*(*int64)(unsafe.Add(a, uint32(fh+-8))) = gY
	fi = fe + 2
	if 2 != fi {
		aK = aK + 32
		fe = fi
		goto bP
	}
	nf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nf+q)+4)) = 2
	aL = h + q
	*(*uint8)(unsafe.Add(a, uint32(aL)+32)) = uint8(gX)
	*(*float64)(unsafe.Add(a, uint32(aL)+24)) = hW
	if uint32(base.I32_wrap_i64(gX)) < 3 {
		goto j
	}
	ng = 0
	fj = *(*int32)(unsafe.Add(a, _consts[6]))
	if fj == ng {
		goto j
	}
	if uint32(q) < uint32(fj) {
		goto bQ
	}
	nh = *(*int32)(unsafe.Add(a, _consts[8]))
	fk = int32(uint32(q) >> 5)
	fl = nh + fk&134217472 + fk&224
	p7 = *(*int64)(unsafe.Add(a, uint32(fl)))
	p8 = *(*int64)(unsafe.Add(a, uint32(fl)+16))
	if p7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(p8^-1) == 0 {
		goto j
	}
bQ:
	ni = *(*int32)(unsafe.Add(a, _consts[7]))
	nj = 1
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(q)>>9)))) = uint8(nj)
j:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+16)) = uint8(fm)
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	fn = Fn1738(m, fm, 6)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = fn + nk
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(fo))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 6
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(fn)
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qa
	Fn1170(m, b+2160, b+1104, b+1088)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	qb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qc
	Fn113(m, b+2080, c, b+1072, b+1056, b+1040)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aS
	qd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qe
	Fn1170(m, b+4224, b+1024, b+1008)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gZ
	Fn113(m, b+2064, c, b+992, b+976, b+960)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	rL = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = rL
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(g1)
	if uint32(base.I32_wrap_i64(g1)) < 3 {
		goto k
	}
	np = 0
	fp = *(*int32)(unsafe.Add(a, _consts[6]))
	if fp == np {
		goto k
	}
	if uint32(c) < uint32(fp) {
		goto bR
	}
	nq = *(*int32)(unsafe.Add(a, _consts[8]))
	fq = int32(uint32(c) >> 5)
	fr = nq + fq&134217472 + fq&224
	qf = *(*int64)(unsafe.Add(a, uint32(fr)))
	qg = *(*int64)(unsafe.Add(a, uint32(fr)+16))
	if qf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qg^-1) == 0 {
		goto k
	}
bR:
	nr = *(*int32)(unsafe.Add(a, _consts[7]))
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(nr+int32(uint32(c)>>9)))) = uint8(ns)
k:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aT
	qh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	Fn1170(m, b+4224, b+944, b+928)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g3
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g2
	Fn113(m, b+4224, c, b+912, b+896, b+880)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	rM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(g4)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = rM
	if uint32(base.I32_wrap_i64(g4)) < 3 {
		goto l
	}
	nv = 0
	fs = *(*int32)(unsafe.Add(a, _consts[6]))
	if fs == nv {
		goto l
	}
	if uint32(c) < uint32(fs) {
		goto bS
	}
	nw = *(*int32)(unsafe.Add(a, _consts[8]))
	ft = int32(uint32(c) >> 5)
	fu = nw + ft&134217472 + ft&224
	qj = *(*int64)(unsafe.Add(a, uint32(fu)))
	qk = *(*int64)(unsafe.Add(a, uint32(fu)+16))
	if qj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qk^-1) == 0 {
		goto l
	}
bS:
	nx = *(*int32)(unsafe.Add(a, _consts[7]))
	ny = 1
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(c)>>9)))) = uint8(ny)
l:
	fv = 0
	fw = Fn1738(m, fv, 6)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = fw + nz
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(fx))) = e + 336
	hX = base.F64_convert_i32_u(fw)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hX
	g5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g5
	ql = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ql
	Fn1867(m, b+4224, b+864, 328, 1251984)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qp
	Fn1867(m, b+4224, b+848, 68704, 1252056)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = g6
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = qq
	if base.I32_wrap_i64(g6) != 7 {
		goto K
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(g7+-1) {
		goto bT
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	hZ = float64(0)
	if base.F64_gt(hY, hZ)|base.F64_lt(hY, hZ) != 1 {
		goto m
	}
K:
	qv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qw
	L = b + 1680
	bK = b + 816
	nG = m.G0
	i = nG - 48
	m.G0 = i
	fy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if fy == 6 {
		goto bU
	}
	if fy != 33 {
		goto bV
	}
	nH = 0
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	rN = *(*float64)(unsafe.Add(a, uint32(bK)))
	bL = fz + base.I32_trunc_sat_f64_u(rN)
	nI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if nI == nH {
		goto bW
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if nJ != 0 {
		goto bX
	}
bW:
	ha = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ha
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ha
b:
	hc = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hd
	*(*int64)(unsafe.Add(a, uint32(i))) = hd
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hc
	Fn726(m, L, i)
	a = m.M
L:
	m.G0 = i + 48
	he = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(he+-1) {
		goto bY
	}
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	h3 = float64(0)
	if base.F64_gt(h2, h3)|base.F64_lt(h2, h3) == 1 {
		goto M
	}
N:
	Fn1758(m, 42, 100360)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
S:
	ii = Fn1760(m, bW, 37)
	a = m.M
	c = ii
	goto T
ac:
	i5 = Fn1760(m, cu, 7)
	a = m.M
	Q = i5
	goto ad
ae:
	cx = cv
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(cy)
	goto al
am:
	jo = Fn1760(m, cD, 37)
	a = m.M
	j = jo
	goto an
ar:
	jJ = Fn1760(m, cV, 7)
	a = m.M
	X = jJ
	goto as
at:
	cY = cW
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(Z)+6)) = uint16(cZ)
	goto aA
aB:
	j2 = Fn1760(m, c4, 37)
	a = m.M
	k = j2
	goto aC
aG:
	kn = Fn1760(m, dm, 7)
	a = m.M
	ae = kn
	goto aH
aI:
	dp = dn
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(ag)+6)) = uint16(dq)
	goto aP
aQ:
	kG = Fn1760(m, dv, 37)
	a = m.M
	l = kG
	goto aR
aV:
	k1 = Fn1760(m, dN, 7)
	a = m.M
	al = k1
	goto aW
aX:
	dQ = dO
	goto aY
aZ:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(dR)
	goto a4
a5:
	lk = Fn1760(m, dW, 37)
	a = m.M
	n = lk
	goto a6
ba:
	lF = Fn1760(m, ee, 7)
	a = m.M
	as = lF
	goto bb
bc:
	eh = ef
	goto bd
be:
	*(*uint16)(unsafe.Add(a, uint32(au)+6)) = uint16(ei)
	goto bj
bk:
	lY = Fn1760(m, en, 37)
	a = m.M
	o = lY
	goto bl
bo:
	me = Fn1760(m, eD, 7)
	a = m.M
	az = me
	goto bp
bq:
	eG = eE
	goto br
bs:
	*(*uint16)(unsafe.Add(a, uint32(aB)+6)) = uint16(eH)
	goto bx
by:
	mx = Fn1760(m, eM, 37)
	a = m.M
	p = mx
	goto bz
bD:
	mS = Fn1760(m, e4, 7)
	a = m.M
	aG = mS
	goto bE
bF:
	e7 = e5
	goto bG
bH:
	*(*uint16)(unsafe.Add(a, uint32(aI)+6)) = uint16(e8)
	goto bM
bN:
	nb = Fn1760(m, fd, 37)
	a = m.M
	q = nb
	goto bO
n:
	Fn1758(m, 42, 100416)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hg
	hh = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hh
	qN = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hg
	qP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = qQ
	Fn498(m, b+4224, b+640, b+624, b+608, 0)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	fC = 0
	fD = Fn1738(m, fC, 6)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = fD + nY
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(fE))) = e + 318
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(fD)
	hi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hi
	hj = 4681640796477194240
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hj
	hk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hk
	qR = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = qT
	Fn708(m, b+4224, b+592, b+576, b+560)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	fF = 0
	fG = Fn1738(m, fF, 6)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fH = fG + n0
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(fH))) = e + 319
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(fG)
	hl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hl
	hm = 4679512691721633792
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hm
	hn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hn
	qU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = qW
	Fn708(m, b+4224, b+544, b+528, b+512)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(n2)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = hX
	n3 = 0
	fI = *(*int32)(unsafe.Add(a, _consts[6]))
	if fI == n3 {
		goto P
	}
	if uint32(c) < uint32(fI) {
		goto bZ
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[8]))
	fJ = int32(uint32(c) >> 5)
	fK = n4 + fJ&134217472 + fJ&224
	qX = *(*int64)(unsafe.Add(a, uint32(fK)))
	qY = *(*int64)(unsafe.Add(a, uint32(fK)+16))
	if qX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(qY^-1) == 0 {
		goto P
	}
bZ:
	n5 = *(*int32)(unsafe.Add(a, _consts[7]))
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(n5+int32(uint32(c)>>9)))) = uint8(n6)
P:
	n7 = 0
	fL = Fn1738(m, n7, 6)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, _consts[0]))
	fM = fL + n8
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fM))) = e + 320
	n9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(n9)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(fL)
	oa = 0
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	if fN == oa {
		goto Q
	}
	if uint32(c) < uint32(fN) {
		goto b0
	}
	ob = *(*int32)(unsafe.Add(a, _consts[8]))
	fO = int32(uint32(c) >> 5)
	fP = ob + fO&134217472 + fO&224
	qZ = *(*int64)(unsafe.Add(a, uint32(fP)))
	q0 = *(*int64)(unsafe.Add(a, uint32(fP)+16))
	if qZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(q0^-1) == 0 {
		goto Q
	}
b0:
	oc = *(*int32)(unsafe.Add(a, _consts[7]))
	od = 1
	*(*uint8)(unsafe.Add(a, uint32(oc+int32(uint32(c)>>9)))) = uint8(od)
Q:
	q1 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = q1
	oe = 0
	q2 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = q2
	fQ = Fn1738(m, oe, 6)
	a = m.M
	of = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = fQ + of
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(fR))) = e + 321
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(fQ)
	og = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if og == 0 {
		goto b1
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q6
	Fn529(m, b+4224, b+496, 100696, b+480, 1253064, 1)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = q8
	oi = 20
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(fS<<1)+uint32(_consts[2]))))
	bO = fS * 12
	aP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[3])))
	oj = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[4])))
	if uint32(oj) <= uint32(aP) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[3]))) = aP + fT
	ok = *(*int32)(unsafe.Add(a, _consts[5]))
	ol = 72
	*(*uint8)(unsafe.Add(a, uint32(ok+int32(uint32(aP)>>4)))) = uint8(ol)
	f = aP
b3:
	fU = 0
	on = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = on + f
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = oi
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fU
	fV = 0
	fW = Fn1738(m, fV, 6)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	fX = fW + oo
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(fX))) = e + 322
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(fW)
	ho = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ho
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q9
	fY = 0
	Fn1834(m, f, fY, b+464)
	a = m.M
	fZ = Fn1738(m, fY, 6)
	a = m.M
	op = *(*int32)(unsafe.Add(a, _consts[0]))
	f0 = fZ + op
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f0))) = e + 323
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(fZ)
	hp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hp
	ra = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ra
	Fn1834(m, f, 1, b+448)
	a = m.M
	oq = 0
	f1 = Fn1738(m, oq, 6)
	a = m.M
	or = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = f1 + or
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f2))) = e + 325
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(f1)
	hq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hq
	rb = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rb
	Fn1834(m, f, 2, b+432)
	a = m.M
	os = 0
	f3 = Fn1738(m, os, 6)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, _consts[0]))
	f4 = f3 + ot
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f4))) = e + 326
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(f3)
	hr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hr
	rc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rc
	Fn1834(m, f, 3, b+416)
	a = m.M
	rd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = re
	Fn1867(m, b+4224, b+400, 70072, 1253568)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hs
	Fn1834(m, f, 4, b+384)
	a = m.M
	rf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rg
	Fn1867(m, b+4224, b+368, 69944, 1253640)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hu
	Fn1834(m, f, 5, b+352)
	a = m.M
	rh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ri
	Fn1867(m, b+4224, b+336, 70048, 1253712)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hw
	Fn1834(m, f, 6, b+320)
	a = m.M
	rj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = rk
	Fn1867(m, b+2000, b+304, 69880, 1253784)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rm
	Fn1834(m, f, 7, b+288)
	a = m.M
	rn = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ro
	Fn1867(m, b+1984, b+272, 69160, 1253856)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rq
	Fn1834(m, f, 8, b+256)
	a = m.M
	rr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rs
	Fn1867(m, b+1968, b+240, 69984, 1253928)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ru
	Fn1834(m, f, 9, b+224)
	a = m.M
	oA = 0
	f5 = Fn1738(m, oA, 6)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = f5 + oB
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f6))) = e + 327
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(f5)
	hy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hy
	rv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rv
	Fn1834(m, f, 10, b+208)
	a = m.M
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	Fn1834(m, f, 11, b+192)
	a = m.M
	f7 = 0
	f8 = Fn1738(m, f7, 6)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = f8 + oC
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(f9))) = e + 328
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(f8)
	hz = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hz
	rw = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rw
	Fn1834(m, f, 12, b+176)
	a = m.M
	ga = 0
	gb = Fn1738(m, ga, 6)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, _consts[0]))
	gc = gb + oD
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(gc))) = e + 330
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(gb)
	hA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hA
	rx = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rx
	Fn1834(m, f, 13, b+160)
	a = m.M
	gd = 0
	ge = Fn1738(m, gd, 6)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, _consts[0]))
	gf = ge + oE
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(gf))) = e + 331
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ge)
	hB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hB
	ry = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ry
	Fn1834(m, f, 14, b+144)
	a = m.M
	oF = 0
	gg = Fn1738(m, oF, 6)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = gg + oG
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gh))) = e + 332
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(gg)
	hC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hC
	rz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rz
	Fn1834(m, f, 15, b+128)
	a = m.M
	oH = 0
	gi = Fn1738(m, oH, 6)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, _consts[0]))
	gj = gi + oI
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gj))) = e + 333
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(gi)
	hD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hD
	rA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rA
	Fn1834(m, f, 16, b+112)
	a = m.M
	oJ = 0
	gk = Fn1738(m, oJ, 6)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = gk + oK
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gl))) = e + 334
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(gk)
	hE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	rB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rB
	Fn1834(m, f, 17, b+96)
	a = m.M
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn1834(m, f, 18, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1834(m, f, 19, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(f)
	oL = *(*int32)(unsafe.Add(a, _consts[49]))
	if oL == 0 {
		goto b4
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rD
	rE = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rE
	rF = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rF
	Fn529(m, b+4224, b+48, 100736, b+32, 1254360, 1)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rJ
	Fn1867(m, b+4224, b+16, 99536, 1254432)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hG
	*(*int64)(unsafe.Add(a, uint32(b))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hF
	rP = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	Fn1834(m, base.I32_trunc_sat_f64_u(rP), 19, b)
	a = m.M
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(l0))) = hH
	m.G0 = b + 6272
	return
m:
	g8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g8
	g9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g9
	qt = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g8
	Fn816(m, b+4224, b+672, b+656)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto O
bT:
	if g7 == 0 {
		goto m
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qs
	bJ = b + 832
	bP = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	if bP != 1 {
		goto b5
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(bJ)))
	h1 = float64(0)
	aM = base.F64_gt(h0, h1) | base.F64_lt(h0, h1)
o:
	if aM != 0 {
		goto K
	}
	goto m
b5:
	bS = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if bP&-129 == 67 {
		nC = 0
		nD = *(*int32)(unsafe.Add(a, _consts[0]))
		nE = *(*int32)(unsafe.Add(a, uint32(nD+base.I32_trunc_sat_f64_u(bS))))
		aM = base.B2i32(nE != nC)
		goto o
	}
	if bP == 4 {
		aM = base.F64_ne(bS, float64(0))
		goto o
	}
	aM = base.B2i32(base.I32_trunc_sat_f64_u(bS) != 0)
	goto o
bU:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	nL = *(*int32)(unsafe.Add(a, _consts[0]))
	rO = *(*float64)(unsafe.Add(a, uint32(bK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL+base.I32_trunc_sat_f64_u(rO))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(int32(uint32(nN)>>4) & 1)
	goto L
bV:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	goto L
bX:
	nK = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	D = *(*int64)(unsafe.Add(a, uint32(fz+nK)))
	if D == 0 {
		hb = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = hb
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = hb
		goto b
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = D
		goto b
	}
	if D&4398046511104 != 0 {
		Fn1739(m, i+32, D)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto b
M:
	qz = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qA
	Fn1867(m, b+2032, b+784, 328, 1252128)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qC
	fA = b + 1664
	*(*int64)(unsafe.Add(a, uint32(fA)+8)) = 2
	fB = *(*int32)(unsafe.Add(a, uint32(b+768)+8))
	*(*float64)(unsafe.Add(a, uint32(fA))) = base.F64_convert_i32_u(base.B2i32(5 < fB) & base.B2i32(fB&-129 != 67))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(hf+-1) {
		goto b6
	}
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	h7 = float64(0)
	if base.F64_gt(h6, h7)|base.F64_lt(h6, h7) == 1 {
		goto R
	}
	goto n
bY:
	if he == 0 {
		goto N
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qy
	bM = b + 800
	bQ = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	if bQ != 1 {
		goto b7
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(bM)))
	h5 = float64(0)
	aN = base.F64_gt(h4, h5) | base.F64_lt(h4, h5)
p:
	if aN == 0 {
		goto N
	}
	goto M
b7:
	bT = *(*float64)(unsafe.Add(a, uint32(bM)))
	if bQ&-129 == 67 {
		nO = 0
		nP = *(*int32)(unsafe.Add(a, _consts[0]))
		nQ = *(*int32)(unsafe.Add(a, uint32(nP+base.I32_trunc_sat_f64_u(bT))))
		aN = base.B2i32(nQ != nO)
		goto p
	}
	if bQ == 4 {
		aN = base.F64_ne(bT, float64(0))
		goto p
	}
	aN = base.B2i32(base.I32_trunc_sat_f64_u(bT) != 0)
	goto p
R:
	qF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qI
	Fn816(m, b+4224, b+736, b+720)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qM
	Fn816(m, b+4224, b+704, b+688)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto O
b6:
	if hf == 0 {
		goto n
	}
	qD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qE
	bN = b + 752
	bR = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if bR != 1 {
		goto b8
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(bN)))
	h9 = float64(0)
	aO = base.F64_gt(h8, h9) | base.F64_lt(h8, h9)
q:
	if aO == 0 {
		goto n
	}
	goto R
b8:
	bU = *(*float64)(unsafe.Add(a, uint32(bN)))
	if bR&-129 == 67 {
		nS = 0
		nT = *(*int32)(unsafe.Add(a, _consts[0]))
		nU = *(*int32)(unsafe.Add(a, uint32(nT+base.I32_trunc_sat_f64_u(bU))))
		aO = base.B2i32(nU != nS)
		goto q
	}
	if bR == 4 {
		aO = base.F64_ne(bU, float64(0))
		goto q
	}
	aO = base.B2i32(base.I32_trunc_sat_f64_u(bU) != 0)
	goto q
b4:
	Fn1758(m, 42, 67216)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn1758(m, 42, 67216)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	om = Fn1760(m, fT, 72)
	a = m.M
	f = om
	goto b3
}
func Fn266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cB, b, cC, cD, l, d, I, J, cE, cF, cG, s, K, cH, cI, cJ int32
	var t, cK, cL, L, cM, cN, cO, u, cP, cQ, cR, N, cS, cT, cU, v int32
	var cV, cW, cX, O, cY, cZ, c0, w, c1, c2, c3, aD, P, c4, c5, c6 int32
	var x, Q, c7, c8, c9, y, aE, da, db, dc, R, dd, de, S, df, dg int32
	var dh, di, dj, dk, dl, dm, aF, dn, aG, do, aH, aI, dp, dq, dr, ds int32
	var T, dt, du, dv, z, dw, n, dx, dy, dz, dA, dB, dC, aJ, h, dD int32
	var e, dE, aK, U, dF, aL, dG, dH, dI, dJ, dK, aM, i, dL, f, dM int32
	var aN, V, dN, dO, dP, aO, aP, W, A, dQ, dR, dS, dT, o, dU, aQ int32
	var B, aR, dV, aS, aT, X, C, dW, dX, dY, dZ, D, d0, d1, E, aU int32
	var aV, aW, j, d2, d3, aX, d4, d5, g, d6, p, Y, aY, Z, d7, d8 int32
	var d9, aa, ab, ac, ea, eb, aZ, a0, ec, ed, ee, ef, eg, eh, ei, ej int32
	var c, ek, el, ad, em, k, en, eo, ep, ae, eq, er, es, et, eu, ev int64
	var a1, a2, ew, ex, af, ey, ez, a3, eA, a4, a5, eB, eC, eD, eE, a6 int64
	var eF, eG, ag, eH, eI, a7, a8, eJ, eK, eL, eM, eN, eO, F, a9, eP int64
	var eQ, ah, eR, eS, ba, eT, bb, eU, eV, eW, eX, bc, q, eY, eZ, ai int64
	var bd, aj, e0, e1, ak, be, bf, e2, e3, e4, e5, e6, e7, bg, bh, e8 int64
	var e9, bi, bj, fa, fb, fc, fd, bk, fe, ff, bl, fg, fh, bm, bn, fi int64
	var fj, bo, fk, fl, bp, fm, fn, bq, fo, fp, br, bs, fq, fr, bt, bu int64
	var fs, ft, fu, bv, fv, fw, bw, fx, fy, fz, fA, fB, fC, bx, fD, fE int64
	var fF, fG, fH, by, bz, bA, bB, bC, bD, fI, fJ, fK, fL, bE, bF, fM int64
	var fN, fO, al, bG, G, bH, bI, fP, fQ, bJ, fR, bK, bL, fS, fT, fU int64
	var fV, bM, bN, fW, fX, fY, fZ, f0, f1, bO, bP, f2, f3, f4, f5, bQ int64
	var bR, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bS, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, r, bT, bU, gt, gu, am, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bV, bW, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, bX, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, bY, bZ, hb, b0, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, b1, b2, hl, hm, hn, ho, hp, hq int64
	var b3, hr, an, ao, hs, ht, hu, hv, hw, hx, b4 int64
	var ap, b5, aq, b6, b7, ar, hy, as, b8, b9, ca, cb, at, hz, hA, cc float64
	var cd, ce, cf, au, hB, cg, ch, ci, cj, av, ck, cl, cm, cn, aw, hC float64
	var co, ax, cp, cq, ay, H, cr, az, cs, ct, aA, hD, hE, hF, hG, hH float64
	var hI, hJ, hK, cu, hL, cv, aB, cw, cx, cy, cz, cA, aC, hM, hN, hO float64
	var hP, hQ, hR, hS, hT float64
	cB = m.G0
	b = cB - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cC-(b+2080)) < 131073 {
		goto r
	}
	Fn390(m, b+2080)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	ap = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.I64_extend_i32_u(I) & 255
	b5 = base.F64_convert_i32_u(l1)
	if 1 < uint32((I+-1)&255) {
		goto H
	}
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto s
	}
	as = aq
	k = 7
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k
	en = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = en
	if 1 < uint64(k+-1) {
		goto I
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto u
	}
v:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	hT = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hr
	Fn1867(m, b+4128, b+48, 70616, 1136784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = an
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hv
	Fn1159(m, b+4128, b+32, b+16, b)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
b:
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ej == 0 {
		goto J
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
K:
	m.G0 = b + 4144
	return
a:
	return
w:
	as = float64(0)
	k = 7
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = b5
	em = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	hy = *(*float64)(unsafe.Add(a, uint32(d)+600))
	as = hy
	k = em
	goto t
H:
	if I&255 == 0 {
		goto w
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = el
	J = b + 1440
	ad = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if ad != 1 {
		goto L
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(J)))
	b7 = float64(0)
	s = base.F64_gt(b6, b7) | base.F64_lt(b6, b7)
d:
	if s == 0 {
		goto w
	}
	goto s
L:
	ar = *(*float64)(unsafe.Add(a, uint32(J)))
	if ad&-129 == 67 {
		cE = 0
		cF = *(*int32)(unsafe.Add(a, _consts[0]))
		cG = *(*int32)(unsafe.Add(a, uint32(cF+base.I32_trunc_sat_f64_u(ar))))
		s = base.B2i32(cG != cE)
		goto d
	}
	if ad == 4 {
		s = base.F64_ne(ar, float64(0))
		goto d
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0)
	goto d
u:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = er
	Fn1867(m, b+4128, b+1408, 80112, 1085808)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = es
	hz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = hz
	et = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eu
	Fn1867(m, b+4128, b+1392, 80136, 1085880)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ev
	hA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hA
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a1&4294967167 != 67 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a2+-1) {
		goto M
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto x
	}
	goto b
I:
	if k == 0 {
		goto v
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ep
	K = b + 1424
	ae = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if ae != 1 {
		goto N
	}
	ca = *(*float64)(unsafe.Add(a, uint32(K)))
	cb = float64(0)
	t = base.F64_gt(ca, cb) | base.F64_lt(ca, cb)
e:
	if t == 0 {
		goto v
	}
	goto u
N:
	at = *(*float64)(unsafe.Add(a, uint32(K)))
	if ae&-129 == 67 {
		cH = 0
		cI = *(*int32)(unsafe.Add(a, _consts[0]))
		cJ = *(*int32)(unsafe.Add(a, uint32(cI+base.I32_trunc_sat_f64_u(at))))
		t = base.B2i32(cJ != cH)
		goto e
	}
	if ae == 4 {
		t = base.F64_ne(at, float64(0))
		goto e
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto e
x:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ez
	Fn1867(m, b+4128, b+1360, 80152, 1085952)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hB
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a3
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eA
	Fn1867(m, b+1968, b+1344, 66672, 1255512)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a5
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eE
	Fn1159(m, b+2048, b+1328, b+1312, b+1296)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(a6+-1) {
		goto O
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto f
	}
g:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	Fn267(m, b+4128, l1, b+64)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
M:
	if a2 == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ex
	L = b + 1376
	af = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if af != 1 {
		goto P
	}
	ce = *(*float64)(unsafe.Add(a, uint32(L)))
	cf = float64(0)
	u = base.F64_gt(ce, cf) | base.F64_lt(ce, cf)
h:
	if u == 0 {
		goto b
	}
	goto x
P:
	au = *(*float64)(unsafe.Add(a, uint32(L)))
	if af&-129 == 67 {
		cM = 0
		cN = *(*int32)(unsafe.Add(a, _consts[0]))
		cO = *(*int32)(unsafe.Add(a, uint32(cN+base.I32_trunc_sat_f64_u(au))))
		u = base.B2i32(cO != cM)
		goto h
	}
	if af == 4 {
		u = base.F64_ne(au, float64(0))
		goto h
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto h
f:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eI
	Fn1867(m, b+2032, b+1264, 80152, 1086024)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a8
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eL
	Fn1162(m, b+4128, b+1248, b+1232, b+1216)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eO
	Fn1867(m, b+4128, b+1200, 80168, 1086096)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = F
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	if 1 < uint64(F+-1) {
		goto Q
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto y
	}
z:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ax
	if uint64(q+-1) < 2 {
		H = ax
		bd = q
		goto A
	}
	if q == 0 {
		goto i
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eZ
	P = b + 1120
	ai = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ai != 1 {
		goto R
	}
	cp = *(*float64)(unsafe.Add(a, uint32(P)))
	cq = float64(0)
	x = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
j:
	if x == 0 {
		az = ax
		aj = q
		goto B
	}
S:
	aE = base.I32_wrap_i64(a1)
	if aE < 6 {
		goto C
	}
	if (aE|128)&255 == 195 {
		goto C
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = be
	bf = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bf
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e2
	Fn795(m, b+4128, b+1104, b+1088)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e5
T:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bg
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	Fn740(m, b+1952, b+1072, b+1056)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	hD = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hD
	hE = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hE
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bi
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bj
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fd
	Fn1171(m, b+1888, b+1040, b+1024, b+1008)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if R < 6 {
		goto k
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hF) == 0) != 0 {
		goto k
	}
	if R|128 == 195 {
		goto k
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ff
	bl = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bk
	Fn795(m, b+1872, b+992, b+976)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
U:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	bn = 4680248265000615936
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fj
	Fn740(m, b+1856, b+960, b+944)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if S < 6 {
		goto l
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hG) == 0) != 0 {
		goto l
	}
	if S|128 == 195 {
		goto l
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bo
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fl
	bp = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	Fn795(m, b+1840, b+928, b+912)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
V:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bq
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fp
	br = 4680264757675032576
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bq
	Fn740(m, b+1984, b+896, b+880)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if dh == 0 {
		goto W
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bs
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fr
	bt = 4680246615733174272
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	Fn807(m, b+1824, b+864, b+848, 914141616)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if base.I32_wrap_i64(bu) != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dj = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(hH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(dj)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_add(hI, float64(2))
Z:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if fx == 1 {
		aF = b + 1824
		goto aa
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fz
	Fn489(m, b+1616, b+784)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aF = b + 1616
aa:
	hJ = *(*float64)(unsafe.Add(a, uint32(aF)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if fA == 1 {
		aG = b + 1792
		goto ab
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fC
	Fn489(m, b+1600, b+768)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aG = b + 1600
ab:
	hK = *(*float64)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_sub(hJ, hK)
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bx
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bx
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fF
	Fn529(m, b+4128, b+752, 80184, b+736, 1086240, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cu = float64(0)
	hL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if base.F64_ge(hL, cu) != 0 {
		goto ac
	}
	cv = cu
ad:
	aH = base.B2i32(bu == 1)
	aB = cv
ae:
	cw = float64(0)
	if base.F64_gt(aB, cw)|base.F64_lt(aB, cw) != 1 {
		goto i
	}
	aI = aH
af:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fH
	Fn1867(m, b+4128, b+704, 80472, 1086312)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	Fn1867(m, b+4128, b+688, 80488, 1086384)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bC
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fI
	Fn1162(m, b+4128, b+672, b+656, b+640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fL
	Fn1867(m, b+1936, b+624, 80496, 1086456)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(bE+-1) {
		goto ag
	}
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		G = bF
		goto D
	}
	r = bF
c:
	if base.I32_wrap_i64(r) == 0 {
		goto ah
	}
	bT = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bU
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	Fn941(m, b+4128, b+368, b+352, -222109985, 1086672)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = am
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gv
	aL = base.I32_wrap_i64(am)
	switch aL + -58 {
	case 0, 9:
		goto ai
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto E
	default:
	}
	if aL != 195 {
		goto E
	}
ai:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gz
	Fn1068(m, b+4128, b+336, b+320)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gB
F:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dI != 58 {
		goto aj
	}
	bV = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	Fn1051(m, b+4128, b+240, b+224, -222109985, b+208, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gN
ak:
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hQ
	if base.I32_wrap_i64(bX) == 58 {
		goto al
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gV
am:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g5
	goto g
O:
	if a6 == 0 {
		goto f
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	N = b + 1280
	ag = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ag != 1 {
		goto an
	}
	ci = *(*float64)(unsafe.Add(a, uint32(N)))
	cj = float64(0)
	v = base.F64_gt(ci, cj) | base.F64_lt(ci, cj)
m:
	if v != 0 {
		goto g
	}
	goto f
an:
	av = *(*float64)(unsafe.Add(a, uint32(N)))
	if ag&-129 == 67 {
		cS = 0
		cT = *(*int32)(unsafe.Add(a, _consts[0]))
		cU = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_trunc_sat_f64_u(av))))
		v = base.B2i32(cU != cS)
		goto m
	}
	if ag == 4 {
		v = base.F64_ne(av, float64(0))
		goto m
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto m
i:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	W = aO * 12
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if uint32(dQ) <= uint32(A) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = A + aP
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	dS = 72
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(A)>>4)))) = uint8(dS)
	o = A
ap:
	dU = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aQ + o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aR = o + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+o))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(o)
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g7
	dV = 2
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[2]))))
	X = aS * 12
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(dW) <= uint32(C) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = C + aT
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	dY = 7
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(C)>>4)))) = uint8(dY)
	D = C
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(D)
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = d1 + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(dV)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d0)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	aU = D + 16
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto as
	}
	aW = aV
at:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g9
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	j = l + base.I32_trunc_sat_f64_u(hR)
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hS
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ha)
	d2 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4680384054686646272
	d3 = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(d3)
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	if aX != 0 {
		goto au
	}
	d4 = 0
	d5 = m.G0
	g = d5 - 32
	m.G0 = g
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[57])))
	Y = Fn1828(m, p, p)
	a = m.M
	aY = p << 3
	if aY == d4 {
		goto av
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*int32)(unsafe.Add(a, uint32(Z+Y)+4))
	base.MemoryCopy(m, Z+d7, Z+82224, aY)
av:
	if p < 1 {
		goto aw
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = 82224
	ab = d8
	ac = d9
ax:
	bY = *(*int64)(unsafe.Add(a, uint32(ac+aa)))
	if bY&-8796093022208 != -1618481116086272 {
		aZ = ac
		goto ay
	}
	ea = Fn1837(m, base.I32_wrap_i64(bY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(ea)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bZ
	hb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = hb
	Fn1834(m, Y, ab, g)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = eb
ay:
	a0 = ab + 1
	if p != a0 {
		aa = aa + 8
		ab = a0
		ac = aZ
		goto ax
	}
aw:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(Y)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = he
	Fn721(m, b+4128, b+176, 1055064, b+160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
az:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	Fn222(m, b+4128, l1, b+144, b+128)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	Fn1867(m, b+4128, b+112, 80496, 1088328)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hm
	Fn1179(m, b+4128, b+96, b+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ho
	goto g
ah:
	Fn1758(m, 42, 67216)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1758(m, 42, 67216)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1758(m, 42, 67216)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aj
	if uint64(aj+-1) <= 1 {
		aH = 0
		aB = az
		goto ae
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e1
	Q = b + 720
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ak != 1 {
		goto aB
	}
	cs = *(*float64)(unsafe.Add(a, uint32(Q)))
	ct = float64(0)
	y = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
n:
	if y != 0 {
		aI = 0
		goto af
	}
	goto i
A:
	cr = float64(0)
	if base.F64_gt(H, cr)|base.F64_lt(H, cr) == 1 {
		goto S
	}
	az = H
	aj = bd
	goto B
y:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	Fn1867(m, b+4128, b+1168, 80184, 1086168)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ba
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 0
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bb
	if ba != bb {
		goto aC
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aD = base.F64_gt(hC, float64(0))
aD:
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	co = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = co
	H = co
	bd = bc
	goto A
Q:
	if F == 0 {
		goto z
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eQ
	O = b + 1184
	ah = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ah != 1 {
		goto aE
	}
	cm = *(*float64)(unsafe.Add(a, uint32(O)))
	cn = float64(0)
	w = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
o:
	if w == 0 {
		goto z
	}
	goto y
aE:
	aw = *(*float64)(unsafe.Add(a, uint32(O)))
	if ah&-129 == 67 {
		cY = 0
		cZ = *(*int32)(unsafe.Add(a, _consts[0]))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(aw))))
		w = base.B2i32(c0 != cY)
		goto o
	}
	if ah == 4 {
		w = base.F64_ne(aw, float64(0))
		goto o
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto o
aC:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eX
	c2 = Fn1862(m, b+1152, b+1136)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aD = base.B2i32(c2 == -1)
	goto aD
R:
	ay = *(*float64)(unsafe.Add(a, uint32(P)))
	if ai&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[0]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(ay))))
		x = base.B2i32(c6 != c4)
		goto j
	}
	if ai == 4 {
		x = base.F64_ne(ay, float64(0))
		goto j
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto j
aB:
	aA = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ak&-129 == 67 {
		c7 = 0
		c8 = *(*int32)(unsafe.Add(a, _consts[0]))
		c9 = *(*int32)(unsafe.Add(a, uint32(c8+base.I32_trunc_sat_f64_u(aA))))
		y = base.B2i32(c9 != c7)
		goto n
	}
	if ak == 4 {
		y = base.F64_ne(aA, float64(0))
		goto n
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto n
C:
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e7
	goto T
k:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fh
	goto U
l:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fn
	goto V
aF:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bv
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fw
	bw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	Fn1037(m, b+1792, b+816, b+800)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto Z
X:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ft
	Fn1167(m, b+1808, b+832)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if fu != 1 {
		goto aF
	}
	goto Y
ac:
	cv = float64(1)
	goto ad
D:
	if base.I32_wrap_i64(G) == 0 {
		goto aA
	}
	bH = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bI
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	Fn941(m, b+4128, b+592, b+576, -222109985, 1086528)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bJ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fR
	n = base.I32_wrap_i64(bJ)
	switch n + -58 {
	case 0, 9:
		goto aG
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto G
	default:
	}
	if n != 195 {
		goto G
	}
aG:
	bK = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	Fn1068(m, b+4128, b+560, b+544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fV
aH:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dA != 58 {
		goto aI
	}
	bQ = 4680268056209915904
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bR
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f9
	Fn1051(m, b+4128, b+432, b+416, -222109985, b+400, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gb
aJ:
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = hN
	if base.I32_wrap_i64(bS) == 58 {
		goto aK
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gj
	r = G
	goto c
ag:
	if bE == 0 {
		fM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
		r = fM
		goto c
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fO
	T = b + 608
	al = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if al != 1 {
		goto aL
	}
	cz = *(*float64)(unsafe.Add(a, uint32(T)))
	cA = float64(0)
	z = base.F64_gt(cz, cA) | base.F64_lt(cz, cA)
p:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	if z == 0 {
		r = bG
		goto c
	}
	G = bG
	goto D
aL:
	aC = *(*float64)(unsafe.Add(a, uint32(T)))
	if al&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[0]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aC))))
		z = base.B2i32(dv != dt)
		goto p
	}
	if al == 4 {
		z = base.F64_ne(aC, float64(0))
		goto p
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto p
G:
	if n < 6 {
		goto q
	}
	if n != 7 {
		goto aM
	}
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(hM) == 0 {
		goto q
	}
aM:
	if n|128 == 195 {
		goto q
	}
	bM = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bN
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn795(m, b+4128, b+528, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fZ
aN:
	bO = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bP
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	Fn740(m, b+4128, b+496, b+480)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	goto aH
q:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f1
	goto aN
aI:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gf
	Fn529(m, b+4128, b+464, 80496, b+448, 1086600, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gh
	goto aJ
aK:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gl
	aJ = b + 1616
	h = b + 384
	dD = m.G0
	e = dD - 32
	m.G0 = e
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dE != 58 {
		U = h
		goto aO
	}
	gm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq
	aK = e + 16
	Fn1847(m, aK, e)
	a = m.M
	U = aK
aO:
	gr = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = gs
	m.G0 = e + 32
	r = G
	goto c
E:
	if base.B2i32(am != 1)|(aI^1) == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
		hO = *(*float64)(unsafe.Add(a, uint32(b)+1824))
		hP = *(*float64)(unsafe.Add(a, uint32(b)+1984))
		*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(hO, hP)
		goto F
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gF
	Fn1037(m, b+4128, b+304, b+288)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gH
	goto F
aj:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gR
	Fn529(m, b+4128, b+272, 80496, b+256, 1086744, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gT
	goto ak
al:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gX
	aM = b + 1616
	i = b + 192
	dL = m.G0
	f = dL - 32
	m.G0 = f
	dM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dM != 58 {
		V = i
		goto aP
	}
	gY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g1
	aN = f + 16
	Fn1847(m, aN, f)
	a = m.M
	V = aN
aP:
	g2 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = g3
	m.G0 = f + 32
	goto am
ao:
	dT = Fn1760(m, aP, 72)
	a = m.M
	o = dT
	goto ap
aq:
	dZ = Fn1760(m, aT, 7)
	a = m.M
	D = dZ
	goto ar
as:
	aW = aU
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aX)
	goto az
J:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto K
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cX, b, cY, cZ, A, d, B, aS, c0, aT, aU, V, C, c1, c2, c3 int32
	var c4, D, c5, c6, E, aV, aW, aX, c7, c8, c9, W, da, aY, db, X int32
	var dc, dd, aZ, q, a0, F, de, df, dg, dh, di, dj, G, dk, dl, dm int32
	var dn, do, dp, dq, a1, a2, Y, Z, dr, aa, a3, r, H, ab, ac, ds int32
	var dt, du, a4, a5, dv, dw, dx, dy, dz, ad, dA, dB, dC, I, ae, dD int32
	var dE, dF, J, dG, dH, dI, dJ, dK, a6, af, dL, dM, dN, s, a7, a8 int32
	var a9, ag, dO, ba, bb, dP, dQ, ah, ai, aj, bc, bd, be, bf, ak, K int32
	var bg, bh, bi, al, dR, am, an, dS, dT, dU, dV, dW, dX, t, bj, bk int32
	var bl, ao, dY, ap, aq, dZ, d0, u, bm, bn, bo, ar, d1, bp, bq, d2 int32
	var d3, as, at, au, br, bs, bt, bu, av, v, d4, d5, bv, i, d6, d7 int32
	var d8, bw, d9, ea, eb, ec, bx, ed, by, L, ee, ef, eg, bz, bA, N int32
	var eh, ei, ej, bB, bC, bD, aw, O, ek, el, em, w, P, bE, en, bF int32
	var eo, ax, bG, bH, ep, eq, bI, er, bJ, j, es, et, eu, bK, ev, ew int32
	var bL, ex, bM, Q, ey, ez, eA, eB, eC, eD, eE, ay, az, aA, eF, eG int32
	var eH, eI, eJ, aB, eK, eL, eM, eN int32
	var c, eO, eP, eQ, eR, eS, eT, R, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, aC, e4, e5, bN, e6, e7, e8, bO, e9, bP, fa, fb, bQ, fc int64
	var fd, bR, bS, fe, ff, fg, fh, bT, fi, bU, fj, fk, fl, fm, fn, fo int64
	var k, bV, bW, fp, fq, fr, fs, ft, fu, bX, fv, fw, aD, fx, fy, bY int64
	var fz, fA, bZ, fB, fC, aE, b0, b1, b2, fD, fE, fF, fG, fH, fI, fJ int64
	var b3, b4, b5, fK, fL, fM, fN, fO, fP, fQ, b6, b7, fR, fS, fT, fU int64
	var aF, fV, fW, aG, fX, fY, b8, fZ, f0, b9, f1, f2, ca, f3, f4, f5 int64
	var f6, f7, f8, cb, f9, ga, gb, gc, aH, l, gd, aI, cc, ge, gf, aJ int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var cd, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, ce, cf, cg int64
	var ch, ci, S, cj, h, ck, gZ, g0, g1, cl, n, g2, g3, g4, g5, g6 int64
	var g7, cm, cn, g8, co, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, hl, hm, hn, cp, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, cq, cr, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, cs, ct, hQ, hR, hS, hT, cu, cv, hU, hV, cw, hW, hX int64
	var cx, hY, hZ, cy, h0, h1, cz, e, h2, h3, h4, h5 int64
	var aK, h6, h7, h8, cA, h9, ia, ib, ic, cB, cC, cD, cE, aL, id, cF float64
	var cG, cH, cI, aM, ie, ig, aN, cJ, cK, cL, cM, aO, cN, ih, o, cO float64
	var ii, cP, T, cQ, ij, x, cR, ik, il, cS, aP, aQ, cT, y, z, im float64
	var cU, in, aR, io, ip, U, f, g, p, iq, ir, is, cV, cW, it, iu float64
	_, _ = dg, dn
	cX = m.G0
	b = cX - 4048
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto A
	}
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(cY-(b+1984)) < 131073 {
		goto A
	}
	Fn390(m, b+1984)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
A:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = base.I32_wrap_i64(eO)
	switch A {
	case 0:
		goto V
	default:
	case 7:
		goto W
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = d + l1
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(B)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eP
	h6 = *(*float64)(unsafe.Add(a, uint32(B)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = h6
	aS = b + 1936
	c0 = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[2]))))
	V = aT * 12
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(c1) <= uint32(C) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = C + aU
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	c3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(C)>>4)))) = uint8(c3)
	D = C
Y:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(D)
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = c6 + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(c0)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	aV = D + 16
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto Z
	}
	aX = aW
aa:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eT
	Fn1867(m, b+1888, b+1248, 67200, 1070112)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eZ
	Fn1166(m, b+1904, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e1
	Fn1867(m, b+1968, b+1168, 67952, 1070184)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e3
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aC == 0 {
		goto g
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	W = base.I32_trunc_sat_f64_u(h7)
	if aC != 7 {
		goto ab
	}
	if W == 0 {
		goto g
	}
ab:
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e5
	Fn1867(m, b+4032, b+1152, 67952, 1070256)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bN
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e6
	if base.I32_wrap_i64(bN) == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4607182418800017408
ad:
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e8
	Fn1867(m, b+4032, b+1136, 67952, 1070328)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bO
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e9
	X = base.I32_wrap_i64(bO)
	if X < 6 {
		goto h
	}
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h9) == 0) != 0 {
		goto h
	}
	if X|128 == 195 {
		goto h
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bP
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fb
	bQ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bP
	Fn795(m, b+1920, b+1120, b+1104)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
ae:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ff
	Fn740(m, b+1872, b+1088, b+1072)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fh
af:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bT
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fi
	aZ = 0
	bU = bT & 4294967295
	if bU != 7 {
		G = aZ
		goto i
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	q = base.I32_trunc_sat_f64_u(ia)
	a0 = d + q
	F = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+6)))
	if F == 0 {
		G = q
		goto i
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fk
	de = Fn826(m, b+1056)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		G = q
		goto i
	}
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*int32)(unsafe.Add(a, _consts[58]))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di+F*24)+22)))
	if dj == 0 {
		goto ag
	}
	G = q
i:
	fl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fm
	Fn846(m, b+4032, b+1040)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fo
	ib = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	dl = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ib))))
	a1 = G
	a2 = aZ
	Y = dl
	Z = 65536
ah:
	dr = *(*int32)(unsafe.Add(a, _consts[59]))
	if Y == 0 {
		goto g
	}
	aa = d + W
	a3 = base.I32_wrap_i64(aC)
	r = a2 + d + 4
	H = 0
	ab = d
ai:
	if Z != 65536 {
		goto aj
	}
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ac = d + base.I32_trunc_sat_f64_u(ic)
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ds) <= uint32(H) {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dt) <= uint32(H) {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ab+du)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = k
k:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fq
al:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(d+a1)+6)))
	if Z == dx {
		goto c
	}
	if bU != 7 {
		goto am
	}
	dy = *(*int32)(unsafe.Add(a, _consts[59]))
	if dy == dr {
		goto c
	}
am:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fu
	Fn713(m, b+1568, b+1024, b+1008)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(bX+-1) {
		goto an
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto c
	}
b:
	bz = H + 1
	if Y != bz {
		r = r + 12
		H = bz
		ab = ab + 8
		goto ai
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	ip = *(*float64)(unsafe.Add(a, uint32(l7)))
	bA = base.I32_trunc_sat_f64_u(ip)
	N = d + bA
	eh = *(*int32)(unsafe.Add(a, uint32(N)))
	U = base.F64_add(base.F64_convert_i32_u(eh), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = U
	if base.F64_ne(U, float64(1)) != 0 {
		goto ao
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if ei == 0 {
		goto ap
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gU
	Fn529(m, b+4032, b+112, 69144, b+96, 1070544, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gW
C:
	hC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	Fn1867(m, b+4032, b+80, 68104, 1070688)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hH
	Fn290(m, b+1952, l1, b+64, b+48, b+32)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eE == 0 {
		goto aq
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hL
	ay = b + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < 6 {
		goto D
	}
	if az&2147483519 == 67 {
		goto D
	}
	it = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(az != 7)|base.B2i32(base.I32_trunc_sat_f64_u(it) != 0) != 0 {
		aA = ay
		goto ar
	}
D:
	aA = b
ar:
	hM = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hN
as:
	m.G0 = b + 4048
	return
a:
	return
E:
	if A < 6 {
		goto l
	}
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto l
	}
	if A|128 == 195 {
		goto l
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cs
	ct = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ct
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cs
	Fn795(m, b+1968, b+1456, b+1440)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
at:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cu
	cv = 4679481355640242176
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cu
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hV
	Fn740(m, b+1952, b+1424, b+1408)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if aB < 6 {
		goto m
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iu) == 0) != 0 {
		goto m
	}
	if aB|128 == 195 {
		goto m
	}
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cw
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hX
	cx = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cw
	Fn795(m, b+1936, b+1392, b+1376)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
au:
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h1
	cz = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cy
	Fn740(m, b+1920, b+1360, b+1344)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h3
	Fn471(m, b+1680, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h5
	Fn1756(m, b+1264)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto E
	}
	goto B
V:
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto B
	}
	goto E
X:
	c4 = Fn1760(m, aU, 7)
	a = m.M
	D = c4
	goto Y
Z:
	aX = aV
	goto aa
av:
	Fn1758(m, 42, 67216)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aY = base.I32_trunc_sat_f64_u(h8)
	if aY != 0 {
		goto aw
	}
	cA = float64(0)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = cA
	if aY == 0 {
		goto af
	}
	goto ad
aw:
	cA = float64(1)
	goto ax
h:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fd
	goto ae
ag:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, _consts[58]))
	dq = *(*int32)(unsafe.Add(a, uint32(do+dp+F*24)+8))
	a1 = q
	a2 = dq + 8
	Y = dm
	Z = F
	goto ah
j:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bW
	goto k
aj:
	a5 = 4
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(r+a5))))
	if dv&a5 == 0 {
		goto b
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	if bV == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bV
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dw)
	goto al
ak:
	if k&4398046511104 != 0 {
		a4 = b + 4032
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
c:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fy
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(B)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bY
	id = *(*float64)(unsafe.Add(a, uint32(B)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = id
	if bY != 6 {
		goto ay
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fA
	Fn993(m, b+1552, b+896)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bZ+-1) {
		goto az
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto F
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	fR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fR
	Fn1159(m, b+4032, b+784, b+768, b+752)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
H:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aF
	if 1 < uint64(aF+-1) {
		goto aA
	}
	cJ = float64(0)
	a6 = base.F64_gt(aN, cJ) | base.F64_lt(aN, cJ)
	if a6 != 0 {
		goto I
	}
	if a6 != 0 {
		goto aB
	}
	cK = float64(1)
aC:
	o = cK
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = o
	cO = float64(0)
	if base.F64_gt(o, cO)|base.F64_lt(o, cO) != 0 {
		T = o
		goto aD
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f0
	bg = b + 704
	bh = 69112
	bi = 6
	b9 = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	if b9&-129 == 67 {
		goto aE
	}
	t = 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	cP = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cP
	T = cP
aD:
	cQ = float64(0)
	if base.F64_gt(T, cQ)|base.F64_lt(T, cQ) != 0 {
		x = T
		goto aF
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f2
	bj = b + 688
	bk = 69128
	bl = 8
	ca = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if ca&-129 == 67 {
		goto aG
	}
	u = 0
e:
	x = base.F64_convert_i32_s(u)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = x
	cR = float64(0)
	if base.F64_gt(x, cR)|base.F64_lt(x, cR) != 0 {
		aQ = x
		goto aH
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f8
	bm = b + 672
	bn = 68096
	bo = 3
	cb = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if cb&-129 == 67 {
		goto aI
	}
	v = 0
o:
	if v != 0 {
		goto aJ
	}
	aP = base.F64_convert_i32_u(v)
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = aP
	aQ = aP
aH:
	cT = float64(0)
	if base.F64_gt(aQ, cT)|base.F64_lt(aQ, cT) != 0 {
		goto b
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gc
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if a3 != 72 {
		goto aL
	}
	if aH != 1 {
		goto p
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto J
	}
	i = base.I32_trunc_sat_f64_u(z)
aM:
	if 2147483646 < uint32(i) {
		goto K
	}
	if base.F64_ne(z, base.F64_convert_i32_u(i)) != 0 {
		goto K
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(d6) <= uint32(i) {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(d7) <= uint32(i) {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+d8+i<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto aN
	}
	aJ = 1
	aR = base.F64_reinterpret_i64(l)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = aR
q:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1800)))
	if base.I32_wrap_i64(aH) != 1 {
		goto aO
	}
	bx = base.I32_wrap_i64(cd)
	if bx == 72 {
		goto aP
	}
	if bx != 0 {
		goto aQ
	}
	Fn1758(m, 42, 67216)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if bX == 0 {
		goto b
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fw
	ad = b + 992
	aD = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if aD != 1 {
		goto aR
	}
	cD = *(*float64)(unsafe.Add(a, uint32(ad)))
	cE = float64(0)
	I = base.F64_gt(cD, cE) | base.F64_lt(cD, cE)
r:
	if I == 0 {
		goto b
	}
	goto c
aR:
	aL = *(*float64)(unsafe.Add(a, uint32(ad)))
	if aD&-129 == 67 {
		dA = 0
		dB = *(*int32)(unsafe.Add(a, _consts[0]))
		dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(aL))))
		I = base.B2i32(dC != dA)
		goto r
	}
	if aD == 4 {
		I = base.F64_ne(aL, float64(0))
		goto r
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto r
ay:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b3
	Fn1867(m, b+4032, b+976, 66696, 1255296)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ig
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fQ
	Fn1166(m, b+4032, b+960, b+944, b+928, b+912)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto H
F:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b0
	Fn1867(m, b+4032, b+864, 66696, 1070400)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ie = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = ie
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b2
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fJ
	Fn1166(m, b+4032, b+848, b+832, b+816, b+800)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto H
az:
	if bZ == 0 {
		goto G
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fC
	ae = b + 880
	aE = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aE != 1 {
		goto aS
	}
	cH = *(*float64)(unsafe.Add(a, uint32(ae)))
	cI = float64(0)
	J = base.F64_gt(cH, cI) | base.F64_lt(cH, cI)
s:
	if J == 0 {
		goto G
	}
	goto F
aS:
	aM = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aE&-129 == 67 {
		dD = 0
		dE = *(*int32)(unsafe.Add(a, _consts[0]))
		dF = *(*int32)(unsafe.Add(a, uint32(dE+base.I32_trunc_sat_f64_u(aM))))
		J = base.B2i32(dF != dD)
		goto s
	}
	if aE == 4 {
		J = base.F64_ne(aM, float64(0))
		goto s
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto s
I:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fY
	a7 = b + 720
	a8 = 67952
	a9 = 3
	b8 = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	if b8&-129 == 67 {
		goto aT
	}
	K = 0
t:
	o = base.F64_convert_i32_s(K)
	goto n
aA:
	if aF != 0 {
		goto aU
	}
	o = float64(1)
	goto n
aB:
	cK = float64(0)
	goto aC
aU:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fW
	af = b + 736
	aG = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aG != 1 {
		goto aV
	}
	cL = *(*float64)(unsafe.Add(a, uint32(af)))
	cM = float64(0)
	s = base.F64_gt(cL, cM) | base.F64_lt(cL, cM)
u:
	if s != 0 {
		goto I
	}
	if s != 0 {
		goto aW
	}
	cN = float64(1)
aX:
	o = cN
	goto n
aV:
	aO = *(*float64)(unsafe.Add(a, uint32(af)))
	if aG&-129 == 67 {
		dL = 0
		dM = *(*int32)(unsafe.Add(a, _consts[0]))
		dN = *(*int32)(unsafe.Add(a, uint32(dM+base.I32_trunc_sat_f64_u(aO))))
		s = base.B2i32(dN != dL)
		goto u
	}
	if aG == 4 {
		s = base.F64_ne(aO, float64(0))
		goto u
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0)
	goto u
aW:
	cN = float64(0)
	goto aX
aT:
	ih = *(*float64)(unsafe.Add(a, uint32(a7)))
	ag = base.I32_trunc_sat_f64_u(ih)
	if a8 == ag {
		K = 1
		goto t
	}
	dO = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = ba + ag
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dP != a9 {
		ak = dO
		goto v
	}
	if b8 == 195 {
		goto aY
	}
	dQ = Fn1848(m, a8, ag, a9)
	a = m.M
	K = dQ
	goto t
v:
	K = ak
	goto t
aY:
	ah = bb + 4
	ai = ba + 67956
	aj = 2
aZ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	be = base.B2i32(bc == bd)
	if bc != bd {
		ak = be
		goto v
	}
	bf = 1
	if aj != 0 {
		ah = ah + bf
		ai = ai + bf
		aj = aj + -1
		goto aZ
	}
	ak = be
	goto v
aE:
	ii = *(*float64)(unsafe.Add(a, uint32(bg)))
	al = base.I32_trunc_sat_f64_u(ii)
	if bh == al {
		t = 1
		goto d
	}
	dR = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am + al
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	if dS != bi {
		goto a0
	}
	if b9 == 195 {
		goto a1
	}
	dT = Fn1848(m, bh, al, bi)
	a = m.M
	t = dT
	goto d
a0:
	t = dR
	goto d
a1:
	dU = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	dW = *(*int32)(unsafe.Add(a, uint32(an+6)))
	dX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	t = base.B2i32(dU == dV) & base.B2i32(dW == dX)
	goto d
aG:
	ij = *(*float64)(unsafe.Add(a, uint32(bj)))
	ao = base.I32_trunc_sat_f64_u(ij)
	if bk == ao {
		u = 1
		goto e
	}
	dY = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = ap + ao
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dZ != bl {
		goto a2
	}
	if ca == 195 {
		goto a3
	}
	d0 = Fn1848(m, bk, ao, bl)
	a = m.M
	u = d0
	goto e
a2:
	u = dY
	goto e
a3:
	f3 = *(*int64)(unsafe.Add(a, uint32(aq+4)))
	f4 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[62])))
	f5 = *(*int64)(unsafe.Add(a, uint32(aq+4)))
	f6 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[62])))
	u = base.B2i32(f3 == f4) & base.B2i32(f5 == f6)
	goto e
aJ:
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ga
	Fn1867(m, b+1792, b+656, 68096, 1070472)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	il = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if d5|base.I32_trunc_sat_f64_u(il) != 0 {
		goto a4
	}
	cS = float64(1)
a5:
	aP = cS
	goto aK
aI:
	ik = *(*float64)(unsafe.Add(a, uint32(bm)))
	ar = base.I32_trunc_sat_f64_u(ik)
	if bn == ar {
		v = 1
		goto o
	}
	d1 = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = bp + ar
	d2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if d2 != bo {
		av = d1
		goto w
	}
	if cb == 195 {
		goto a6
	}
	d3 = Fn1848(m, bn, ar, bo)
	a = m.M
	v = d3
	goto o
w:
	v = av
	goto o
a6:
	as = bq + 4
	at = bp + 68100
	au = 2
a7:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bt = base.B2i32(br == bs)
	if br != bs {
		av = bt
		goto w
	}
	bu = 1
	if au != 0 {
		as = as + bu
		at = at + bu
		au = au + -1
		goto a7
	}
	av = bt
	goto w
a4:
	cS = float64(0)
	goto a5
p:
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gu
	Fn1160(m, b+4032, b+608, b+592)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gw
	goto q
aL:
	if a3&-129 != 67 {
		goto p
	}
	if aH != 1 {
		goto p
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gn
	Fn584(m, b+4032, b+640, b+624)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gq
	goto q
J:
	if base.F64_gt(z, float64(0)) != 0 {
		goto a8
	}
	bv = 0
a9:
	i = bv
	goto aM
a8:
	bv = -1
	goto a9
K:
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gj
	Fn1160(m, b+1776, b+576, b+560)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto q
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(W)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ge
	Fn1040(m, b+4032, b+544, i)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	in = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	aJ = gf
	aR = in
	goto L
aN:
	if l&4398046511104 == 0 {
		goto ba
	}
	bw = b + 4032
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	im = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	aI = gd
	cU = im
bb:
	if base.I32_wrap_i64(aI) != 0 {
		aJ = aI
		aR = cU
		goto L
	}
	goto f
ba:
	aI = int64(uint64(l)>>43) & 255
	cU = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto bb
aO:
	if cd == 0 {
		goto av
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gQ
	Fn794(m, b+4032, b+528, b+512, b+496)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
aQ:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gK
	Fn794(m, b+4032, b+416, b+400, b+384)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
aP:
	io = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto M
	}
	L = base.I32_trunc_sat_f64_u(y)
bc:
	if 2147483646 < uint32(L) {
		goto N
	}
	if base.F64_ne(y, base.F64_convert_i32_u(L)) != 0 {
		goto N
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gy
	Fn1834(m, base.I32_trunc_sat_f64_u(io), L, b+432)
	a = m.M
	goto b
M:
	if base.F64_gt(y, float64(0)) != 0 {
		goto bd
	}
	by = 0
be:
	L = by
	goto bc
bd:
	by = -1
	goto be
N:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gE
	Fn794(m, b+4032, b+480, b+464, b+448)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
ap:
	Fn1758(m, 42, 67216)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1758(m, 42, 67216)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if base.F64_gt(U, float64(1)) == 0 {
		goto C
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[2]))))
	aw = bB * 12
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	ek = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	if uint32(ek) <= uint32(O) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3]))) = O + bD
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(O)>>4)))) = uint8(bC)
	w = O
bh:
	P = d + w
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gY
	bE = b + 368
	f = *(*float64)(unsafe.Add(a, uint32(bE)))
	ce = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	cf = ce + -1
	if 3 < uint64(cf) {
		goto x
	}
	switch base.I32_wrap_i64(cf) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bi
	}
	cg = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cg) {
		goto bj
	}
	ch = cg
bk:
	S = ch
O:
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = eq + w
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if S == 0 {
		goto bl
	}
	cj = S
bm:
	*(*int64)(unsafe.Add(a, uint32(bI+ep)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gZ
	Fn892(m, b+1760, b+352, b+336, b+320)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	g = float64(0)
bn:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g1
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g
	p = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = p
	if base.F64_gt(p, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto P
	}
	j = base.I32_trunc_sat_f64_u(p)
bo:
	if 2147483646 < uint32(j) {
		goto Q
	}
	if base.F64_ne(p, base.F64_convert_i32_u(j)) != 0 {
		goto Q
	}
	es = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(es) <= uint32(j) {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(et) <= uint32(j) {
		goto y
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+eu+j<<3)))
	if n == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(n) {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = n
z:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cn
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g8
	if base.I32_wrap_i64(cn) != 0 {
		goto bq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bA)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g9
	Fn1040(m, b+4032, b+272, j)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hb
bq:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hd
br:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bL == 72 {
		goto bs
	}
	if bL != 0 {
		goto bt
	}
	Fn1758(m, 42, 67216)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	em = Fn1760(m, bD, bC)
	a = m.M
	w = em
	goto bh
x:
	S = ce<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto O
bi:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto x
	}
bu:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bv:
	S = base.I64_extend_i32_u(bH) | -2212217395085312
	goto O
bj:
	ch = 9221120237041090560
	goto bk
R:
	en = 0
	bF = Fn1738(m, en, 4)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bF + eo
	ci = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(f, float64(0))
	if uint64(ci) < 4294967296 {
		goto bw
	}
	bG = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bG
	bH = bF
	goto bv
bw:
	bG = 1
	goto bx
bl:
	cj = -2243003720663040
	goto bm
by:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if eA == 0 {
		goto bf
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hz
	Fn529(m, b+4032, b+144, 69144, b+128, 1070616, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hB
	goto C
P:
	if base.F64_gt(p, float64(0)) != 0 {
		goto bz
	}
	bJ = 0
bA:
	j = bJ
	goto bo
bz:
	bJ = -1
	goto bA
y:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cm
	goto z
Q:
	g2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g5
	Fn789(m, b+4032, b+304, b+288)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g7
	goto br
bp:
	if n&4398046511104 != 0 {
		bK = b + 4032
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto z
S:
	cW = base.F64_add(g, float64(1))
	if base.F64_lt(cW, U) != 0 {
		g = cW
		goto bn
	}
	goto by
bt:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ht
	Fn794(m, b+4032, b+192, b+176, b+160)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hv
	goto S
bs:
	iq = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto T
	}
	Q = base.I32_trunc_sat_f64_u(g)
bB:
	if 2147483646 < uint32(Q) {
		goto U
	}
	if base.F64_ne(g, base.F64_convert_i32_u(Q)) != 0 {
		goto U
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hf
	Fn1834(m, base.I32_trunc_sat_f64_u(iq), Q, b+208)
	a = m.M
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	ir = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cp = hg
	cV = ir
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cV
	goto S
T:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bD
	}
	bM = 0
bE:
	Q = bM
	goto bB
bD:
	bM = -1
	goto bE
U:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hm
	Fn794(m, b+4032, b+256, b+240, b+224)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	is = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	cp = hn
	cV = is
	goto bC
aq:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hP
	goto as
l:
	hS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hT
	goto at
m:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hZ
	goto au
}
func Fn454(m *base.Module) {
	a := m.M
	var mg, mh, b, a2, er, es, et, mi, eu, ev, ew, cL, ag, cM, ex, ey int32
	var ez, eA, eB, cN, eC, eD, a3, mj, bq, eE, mk, eF, eG, eH, ah, cO int32
	var cP, eI, eJ, eK, eL, cQ, eM, eN, ai, ml, br, cR, eO, a4, bs, bt int32
	var a5, mm, eP, eQ, mn, eR, mo, cS, eS, mp, cT, bu, a6, eT, eU, a7 int32
	var eV, bv, cU, eW, eX, mq, eY, eZ, e0, mr, ms, mt, e1, bw, cV, e2 int32
	var mu, mv, e3, e4, e5, e6, e7, mw, mx, e8, my, aj, e9, mz, fa, fb int32
	var fc, fd, fe, mA, mB, ff, mC, ak, fg, fh, mD, mE, mF, fi, fj, cW int32
	var mG, fk, fl, fm, fn, fo, mH, mI, fp, mJ, al, fq, fr, mK, mL, mM int32
	var mN, fs, cX, ft, mO, fu, fv, fw, fx, fy, mP, mQ, fz, mR, am, fA int32
	var fB, mS, mT, cY, cZ, c0, mU, mV, mW, mX, mY, mZ, fC, fD, fE, fF int32
	var fG, m0, m1, fH, m2, an, fI, fJ, m3, fK, m4, fL, m5, fM, m6, m7 int32
	var m8, fN, m9, fO, fP, na, nb, nc, nd, fQ, ne, fR, nf, fS, ng, nh int32
	var ni, fT, nj, fU, fV, nk, nl, nm, nn, O, ao, c1, no, ap, fW, fX int32
	var c2, np, fY, fZ, f0, c3, f1, f, nq, nr, c4, c5, ns, nt, f2, f3 int32
	var f4, f5, nu, nv, f6, nw, aq, f7, f8, nx, f9, ny, ga, nz, gb, nA int32
	var nB, nC, gc, nD, gd, ge, nE, nF, nG, nH, gf, nI, gg, nJ, gh, nK int32
	var nL, nM, gi, nN, gj, gk, nO, nP, nQ, nR, nS, gl, bx, c6, gm, gn int32
	var nT, gp, gq, gr, nU, nV, c7, gs, by, c8, gt, gu, nW, gv, gw, gx int32
	var nX, nY, gy, c9, nZ, g, gz, n0, gA, gB, gC, gD, bz, bA, da, gE int32
	var gF, n1, gG, gH, n2, gI, gJ, db, bB, n3, gK, gL, gM, bC, ar, gN int32
	var gO, gP, n4, gQ, gR, n5, dc, gS, gT, gU, gV, n6, n7, gW, dd, de int32
	var gX, as, n8, gY, n9, oa, ob, gZ, oc, od, g0, oe, of, g1, bD, g2 int32
	var og, oh, df, g3, oi, bE, g4, dg, g5, at, dh, oj, au, g6, g7, di int32
	var ok, g8, g9, ha, dj, hb, i, av, dk, ol, aw, hc, hd, dl, om, he int32
	var hf, hg, dm, hh, s, hi, on, bF, hj, dn, bG, hk, oo, op, hl, hm int32
	var hn, ho, hp, oq, or, hq, hr, os, ax, hs, ht, bH, bI, a8, ay, hu int32
	var ot, hv, ou, ov, hw, hx, hy, hz, hA, ow, ox, hB, oy, oz, oA, oB int32
	var oC, do, oD, bJ, oE, hC, hD, hE, hF, hG, oF, oG, hH, oH, az, hI int32
	var w, hJ, oI, bK, oJ, hK, dp, dq, bL, hL, dr, a9, oK, oL, hM, oM int32
	var hN, hO, hP, hQ, hR, oN, oO, hS, oP, aA, hT, hU, oQ, ba, bb, hV int32
	var hW, hX, oR, hY, oS, hZ, oT, oU, oV, h0, oW, h1, h2, oX, oY, oZ int32
	var o0, h3, o1, h4, o2, h5, o3, o4, o5, h6, o6, h7, h8, o7, o8, o9 int32
	var pa, pb, pc, aB, ds, pd, aC, h9, ia, dt, pe, ib, ic, id, du, ie int32
	var bM, aD, dv, pf, aE, ig, ih, dw, pg, ii, ij, ik, dx, il, bN, bO int32
	var aF, dy, ph, aG, im, in, dz, pi, io, ip, iq, dA, ir, D, is, bP int32
	var P, bc, bQ, dB, aH, Q, R, S, aI, aJ, T, U, dC, dD, pj, pk int32
	var pl, pm, pn, po, pp, it, pq, iu, pr, iv, ps, pt, pu, iw, pv, ix int32
	var iy, pw, px, iz, iA, py, iB, pz, iC, pA, pB, pC, iD, pD, iE, iF int32
	var pE, bR, iG, dE, iH, iI, pF, dF, iJ, iK, pG, dG, iL, pH, pI, c int32
	var pJ, pK, pL, bS, iM, pM, pN, pO, pP, dH, pQ, V, aK, aL, aM, aN int32
	var aO, bd, be, iN, pR, bT, dI, bU, bV, bf, aP, aQ, bg, bh, aR, aS int32
	var pS, pT, iO, pU, iP, pV, iQ, pW, pX, pY, iR, pZ, iS, iT, p0, iU int32
	var iV, p1, dJ, iW, p2, iX, p3, dK, iY, p4, p5, d, p6, p7, p8, bW int32
	var iZ, p9, qa, qb, qc, dL, qd, qe, qf, bX, dM, bY, bZ, b0, b1, b2 int32
	var dN, dO, i0, dP, dQ, dR, aT, aU, qg, dS, x, bi, y, z, dT, bj int32
	var A, E, F, B, C, qh, qi, i1, i2, i3, i4, i5, i6, qj, qk, i7 int32
	var ql, i8, b3, qm, qn, qo, qp, qq, qr, qs, i9, qt, ja, qu, jb, qv int32
	var qw, qx, jc, qy, jd, je, qz, jf, qA, qB, qC, jg, dU, jh, qD, dV int32
	var ji, jj, qE, dW, jk, qF, qG, e, qH, qI, qJ, b4, jl, qK, qL, qM int32
	var qN, dX, W, X, aV, Y, Z, aW, aX, jm, qO, b5, bk, bl, jn, qP int32
	var jo, qQ, jp, qR, qS, qT, jq, qU, jr, js, qV, qW, jt, qX, ju, qY int32
	var jv, qZ, q0, q1, jw, q2, jx, jy, q3, q4, q5, q6, jz, q7, jA, q8 int32
	var jB, q9, ra, rb, jC, rc, jD, jE, rd, re, rf, rg, rh, ri, rj, rk int32
	var aY, dY, G, b6, b7, H, aa, ab, I, J, rl, rm, rn, jF, jG, jH int32
	var jI, jJ, ro, rp, jK, jL, rq, dZ, jM, rr, jN, b8, jO, rs, rt, ru int32
	var rv, d0, jP, rw, d1, jQ, jR, K, aZ, L, N, bm, bn, jS, rx, ry int32
	var rz, rA, rB, bo, bp, rC, d2, jT, b9, d3, jU, jV, rD, jW, jX, jY int32
	var rE, jZ, d4, j0, ca, d5, j1, j2, rF, j3, j4, j5, rG, cb, j6, cc int32
	var d6, j7, j8, rH, j9, ka, kb, rI, kc, cd, d7, kd, ke, rJ, kf, kg int32
	var kh, rK, ki, ce, d8, kj, kk, rL, kl, km, kn, rM, ko, cf, d9, kp int32
	var kq, rN, kr, ks, kt, rO, ku, cg, ea, kv, kw, rP, kx, ky, kz, rQ int32
	var kA, ch, eb, kB, kC, rR, kD, kE, kF, rS, kG, ci, ec, kH, kI, rT int32
	var kJ, kK, kL, rU, rV, ed, kM, cj, ee, kN, kO, rW, kP, kQ, kR, rX int32
	var kS, kT, ck, ef, kU, kV, rY, kW, kX, kY, rZ, kZ, cl, eg, k0, k1 int32
	var r0, k2, k3, k4, r1, k5, cm, eh, k6, k7, r2, k8, k9, la, r3, lb int32
	var cn, ei, lc, ld, r4, le, lf, lg, r5 int32
	var r6, co, r7, r8, r9, sa, sb, cp, sc, sd, se, sf, lh, li, j, sg int64
	var sh, si, lj, k, sj, sk, sl, lk, l, sm, sn, so, ll, n, sp, sq int64
	var sr, lm, o, ss, st, su, ln, lo, p, sv, sw, sx, lp, lq, lr, sy int64
	var sz, sA, ls, lt, lu, a0, sB, sC, a1, sD, sE, q, sF, sG, sH, lv int64
	var r, sI, sJ, sK, lw, lx, ly, lz, t, cq, sL, lA, sM, sN, sO, lB int64
	var sP, u, cr, sQ, lC, sR, sS, sT, lD, ac, sU, sV, ad, sW, lE, lF int64
	var v, cs, sX, lG, sY, sZ, s0, lH, ae, s1, s2, af, s3, lI, lJ, h int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var s4, ct, lY, s5, cu, lZ, s6, cv, l0, s7, cw, l1, s8, cx, l2, s9 float64
	var ta, tb, cy, l3, tc, td, te, cz, l4, l5, l6, cA, l7, cB, l8, cC float64
	var l9, tf, cD, ma, tg, th, ti, tj, tk, ej, tl, cE, ek, tm, el, tn float64
	var cF, em, cG, mb, to, mc, cH, en, tp, eo, tq, cI, ep, md, tr, ts float64
	var tt, cJ, me, tu, mf, cK, eq float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mL, m4, m9, ne, nj, ny, nD, nI, nN, n0, n7, oR, oW, o1, o6, pq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pv, py, pD, pU, pZ, qd, qt, qy, qP, qU, qX, q2, q7, rc, rz
	mg = 0
	mh = m.G0
	b = mh - 752
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(a2) < 2 {
		a3 = mg
		goto K
	}
	er = a2 + -1
	es = 3
	et = er & es
	mi = 0
	eu = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(a2+-2) < uint32(es) {
		ey = mi
		ez = 1
		goto bc
	}
	ev = 0
	ew = ev
	cL = ev
	ag = eu + 32
bd:
	r6 = *(*int64)(unsafe.Add(a, uint32(ag+-24)))
	co = 0
	r7 = *(*int64)(unsafe.Add(a, uint32(ag+-16)))
	r8 = *(*int64)(unsafe.Add(a, uint32(ag+-8)))
	r9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	cM = ew + base.B2i32(r6 != co) + base.B2i32(r7 != co) + base.B2i32(r8 != co) + base.B2i32(r9 != co)
	ex = cL + 4
	if er&-4 != ex {
		ew = cM
		cL = ex
		ag = ag + 32
		goto bd
	}
	if et == 0 {
		a3 = cM
		goto K
	}
	ey = cM
	ez = cL + 5
bc:
	eA = ey
	eB = et
	cN = eu + ez<<3
be:
	sa = *(*int64)(unsafe.Add(a, uint32(cN)))
	eC = eA + base.B2i32(sa != 0)
	eD = eB + -1
	if eD != 0 {
		eA = eC
		eB = eD
		cN = cN + 8
		goto be
	}
	a3 = eC
K:
	mj = 0
	bq = *(*int32)(unsafe.Add(a, _consts[65]))
	if bq == mj {
		ai = a3
		goto L
	}
	eE = bq & 3
	mk = 0
	eF = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bq) < 4 {
		eI = a3
		eJ = mk
		goto bf
	}
	eG = a3
	eH = 0
	ah = eF
bg:
	sb = *(*int64)(unsafe.Add(a, uint32(ah)))
	cp = 0
	sc = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	sd = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	se = *(*int64)(unsafe.Add(a, uint32(ah+24)))
	cO = eG + base.B2i32(sb != cp) + base.B2i32(sc != cp) + base.B2i32(sd != cp) + base.B2i32(se != cp)
	cP = eH + 4
	if bq&-4 != cP {
		eG = cO
		eH = cP
		ah = ah + 32
		goto bg
	}
	if eE == 0 {
		ai = cO
		goto L
	}
	eI = cO
	eJ = cP
bf:
	eK = eI
	eL = eE
	cQ = eF + eJ<<3
bh:
	sf = *(*int64)(unsafe.Add(a, uint32(cQ)))
	eM = eK + base.B2i32(sf != 0)
	eN = eL + -1
	if eN != 0 {
		eK = eM
		eL = eN
		cQ = cQ + 8
		goto bh
	}
	ai = eM
L:
	ml = 0
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	base.MemoryCopy(m, b+224, int32(33800064), int32(512))
	if uint32(a2) < 2 {
		a7 = ml
		goto M
	}
	cR = 0
	eO = a2
	a4 = cR
	bs = cR
	bt = 1
	a5 = cR
bi:
	mm = *(*int32)(unsafe.Add(a, _consts[68]))
	eP = mm + bt
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ&6 != 2 {
		cT = eO
		bu = a4
		a6 = bs
		eT = a5
		goto bj
	}
	mn = eQ | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(mn)
	if a4 != a5 {
		cS = bs
		eS = a5
		goto bk
	}
	eR = a5<<1 + 64
	mo = Fn386(m, bs, eR<<2)
	a = m.M
	cS = mo
	eS = eR
bk:
	*(*int32)(unsafe.Add(a, uint32(cS+a4<<2))) = bt
	mp = *(*int32)(unsafe.Add(a, _consts[63]))
	cT = mp
	bu = a4 + 1
	a6 = cS
	eT = eS
bj:
	eU = bt + 1
	if uint32(eU) < uint32(cT) {
		eO = cT
		a4 = bu
		bs = a6
		bt = eU
		a5 = eT
		goto bi
	}
	if bu == 0 {
		a7 = a6
		goto M
	}
	lh = 3
	*(*int64)(unsafe.Add(a, _consts[69])) = lh
	*(*int64)(unsafe.Add(a, _consts[70])) = lh
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(a6)
	m.Host.Op(m, int32(13), int32(2))
	a = m.M
	a7 = a6
M:
	if a7 == 0 {
		goto N
	}
	li = *(*int64)(unsafe.Add(a, uint32(a7+-8)))
	eV = int32(1) << (uint(base.I32_wrap_i64(li)) % 32)
	bv = a7 - eV
	cU = int32(int64(base.I32_wrap_i64(int64(uint64(li)>>5))) + int64(eV))
	if 32768 < uint32(cU+4) {
		goto bl
	}
	eW = 32 - base.I32_clz(cU+3)
	eX = eW & 65535 << 2
	mq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eW)&65535)%64))+-4))) = mq
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[73]))) = bv
bm:
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[74]))
	if mt == ms {
		goto bn
	}
	e1 = 0
	bw = b + 224
bo:
	s4 = *(*float64)(unsafe.Add(a, uint32(bw+8)))
	cV = base.I32_trunc_sat_f64_u(s4)
	e2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	switch e2 + -6 {
	case 0, 1, 4:
		goto bp
	case 2:
		goto O
	default:
	}
d:
	fh = e1 + 1
	mD = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(fh) < uint32(mD) {
		e1 = fh
		bw = bw + 16
		goto bo
	}
bn:
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[75]))
	if mF == mE {
		goto bq
	}
	fi = 0
	fj = fi
	cW = fi
br:
	mG = *(*int32)(unsafe.Add(a, _consts[76]))
	l = *(*int64)(unsafe.Add(a, uint32(mG+cW)))
	if l == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(l) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
Q:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sn
	fl = b + 144
	cv = *(*float64)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if fm != 4 {
		l0 = cv
		goto bt
	}
	if base.F64_lt(cv, float64(2.251799813685248e+15)) != 0 {
		goto R
	}
	l0 = base.F64_add(cv, float64(-2.251799813685248e+15))
bt:
	fn = 1
	fo = base.I32_trunc_sat_f64_s(l0)
	if fo < fn {
		goto R
	}
	mH = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fo) < uint32(mH) {
		fp = fn
		goto bu
	}
R:
	mI = Fn1796(m, cv, fm)
	a = m.M
	fp = mI
bu:
	if fp != 0 {
		goto P
	}
	mJ = m.G0
	al = mJ - 16
	m.G0 = al
	if uint64(l) < 18444492273895866368 {
		goto S
	}
	if l&4398046511104 == 0 {
		goto bv
	}
	Fn1739(m, al, l)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(al)+8))
	ll = so
bw:
	fq = base.I32_wrap_i64(ll)
	if uint32(fq) < 3 {
		goto S
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(al)))
	Fn1770(m, s7, fq)
	a = m.M
S:
	m.G0 = al + 16
P:
	fr = fj + 1
	mK = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(fr) < uint32(mK) {
		fj = fr
		cW = cW + 8
		goto br
	}
bq:
	mL = base.B2i32(uint32(br) <= uint32(ai))
	if uint32(br) <= uint32(ai) {
		goto T
	}
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[65]))
	if mN == mM {
		goto T
	}
	fs = 0
	cX = fs
	ft = fs
bx:
	mO = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int64)(unsafe.Add(a, uint32(mO+cX)))
	if n == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(n) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
V:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sq
	fv = b + 128
	cw = *(*float64)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 4 {
		l1 = cw
		goto bz
	}
	if base.F64_lt(cw, float64(2.251799813685248e+15)) != 0 {
		goto W
	}
	l1 = base.F64_add(cw, float64(-2.251799813685248e+15))
bz:
	fx = 1
	fy = base.I32_trunc_sat_f64_s(l1)
	if fy < fx {
		goto W
	}
	mP = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fy) < uint32(mP) {
		fz = fx
		goto bA
	}
W:
	mQ = Fn1796(m, cw, fw)
	a = m.M
	fz = mQ
bA:
	if fz != 0 {
		goto U
	}
	mR = m.G0
	am = mR - 16
	m.G0 = am
	if uint64(n) < 18444492273895866368 {
		goto X
	}
	if n&4398046511104 == 0 {
		goto bB
	}
	Fn1739(m, am, n)
	a = m.M
	sr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	lm = sr
bC:
	fA = base.I32_wrap_i64(lm)
	if uint32(fA) < 3 {
		goto X
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(am)))
	Fn1770(m, s8, fA)
	a = m.M
X:
	m.G0 = am + 16
U:
	fB = ft + 1
	mS = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(fB) < uint32(mS) {
		cX = cX + 8
		ft = fB
		goto bx
	}
T:
	mT = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(mT) < 2 {
		goto l
	}
	cY = 1
	cZ = 4
	c0 = 8
bD:
	if uint32(br) <= uint32(ai) {
		goto e
	}
	mU = *(*int32)(unsafe.Add(a, _consts[68]))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+cY))))
	if mV != 0 {
		goto bE
	}
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[77]))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+cZ)))
	if mY == mW {
		goto e
	}
bE:
	mZ = *(*int32)(unsafe.Add(a, _consts[64]))
	o = *(*int64)(unsafe.Add(a, uint32(mZ+c0)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
Y:
	ss = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = st
	fD = b + 112
	cx = *(*float64)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if fE != 4 {
		l2 = cx
		goto bG
	}
	if base.F64_lt(cx, float64(2.251799813685248e+15)) != 0 {
		goto Z
	}
	l2 = base.F64_add(cx, float64(-2.251799813685248e+15))
bG:
	fF = 1
	fG = base.I32_trunc_sat_f64_s(l2)
	if fG < fF {
		goto Z
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fG) < uint32(m0) {
		fH = fF
		goto bH
	}
Z:
	m1 = Fn1796(m, cx, fE)
	a = m.M
	fH = m1
bH:
	if fH != 0 {
		goto e
	}
	m2 = m.G0
	an = m2 - 16
	m.G0 = an
	if uint64(o) < 18444492273895866368 {
		goto aa
	}
	if o&4398046511104 == 0 {
		goto bI
	}
	Fn1739(m, an, o)
	a = m.M
	su = *(*int64)(unsafe.Add(a, uint32(an)+8))
	ln = su
bJ:
	fI = base.I32_wrap_i64(ln)
	if uint32(fI) < 3 {
		goto aa
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(an)))
	Fn1770(m, s9, fI)
	a = m.M
aa:
	m.G0 = an + 16
e:
	fJ = cY + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(fJ) < uint32(m3) {
		cY = fJ
		cZ = cZ + 4
		c0 = c0 + 8
		goto bD
	}
l:
	fK = *(*int32)(unsafe.Add(a, _consts[78]))
	if fK < 1 {
		goto bK
	}
	m4 = 0
	fL = fK + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = fL
	m5 = *(*int32)(unsafe.Add(a, _consts[79]))
	fM = m5 + fL<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Fn1772(m, m6, m7)
	a = m.M
	goto l
N:
	goto bm
bl:
	eY = 16
	eZ = 32 - base.I32_clz(int32(uint32(cU+65543)>>(uint(eY)%32))+-1)
	e0 = eZ & 65535 << 2
	mr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eZ)&65535)%64))<<(uint(eY)%32)+-4))) = mr
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[80]))) = bv
	goto N
O:
	mz = *(*int32)(unsafe.Add(a, _consts[66]))
	k = *(*int64)(unsafe.Add(a, uint32(mz+cV<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
ab:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sk
	fb = b + 160
	cu = *(*float64)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if fc != 4 {
		lZ = cu
		goto bM
	}
	if base.F64_lt(cu, float64(2.251799813685248e+15)) != 0 {
		goto ac
	}
	lZ = base.F64_add(cu, float64(-2.251799813685248e+15))
bM:
	fd = 1
	fe = base.I32_trunc_sat_f64_s(lZ)
	if fe < fd {
		goto ac
	}
	mA = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fe) < uint32(mA) {
		ff = fd
		goto bN
	}
ac:
	mB = Fn1796(m, cu, fc)
	a = m.M
	ff = mB
bN:
	if ff != 0 {
		goto d
	}
	mC = m.G0
	ak = mC - 16
	m.G0 = ak
	if uint64(k) < 18444492273895866368 {
		goto ad
	}
	if k&4398046511104 == 0 {
		goto bO
	}
	Fn1739(m, ak, k)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	lk = sl
bP:
	fg = base.I32_wrap_i64(lk)
	if uint32(fg) < 3 {
		goto ad
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(ak)))
	Fn1770(m, s6, fg)
	a = m.M
ad:
	m.G0 = ak + 16
	goto d
bp:
	mu = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(mu) <= uint32(cV) {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, _consts[64]))
	j = *(*int64)(unsafe.Add(a, uint32(mv+cV<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
ae:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sh
	e4 = b + 176
	ct = *(*float64)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if e5 != 4 {
		lY = ct
		goto bR
	}
	if base.F64_lt(ct, float64(2.251799813685248e+15)) != 0 {
		goto af
	}
	lY = base.F64_add(ct, float64(-2.251799813685248e+15))
bR:
	e6 = 1
	e7 = base.I32_trunc_sat_f64_s(lY)
	if e7 < e6 {
		goto af
	}
	mw = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(e7) < uint32(mw) {
		e8 = e6
		goto bS
	}
af:
	mx = Fn1796(m, ct, e5)
	a = m.M
	e8 = mx
bS:
	if e8 != 0 {
		goto m
	}
	my = m.G0
	aj = my - 16
	m.G0 = aj
	if uint64(j) < 18444492273895866368 {
		goto ag
	}
	if j&4398046511104 == 0 {
		goto bT
	}
	Fn1739(m, aj, j)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	lj = si
bU:
	e9 = base.I32_wrap_i64(lj)
	if uint32(e9) < 3 {
		goto ag
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(aj)))
	Fn1770(m, s5, e9)
	a = m.M
ag:
	m.G0 = aj + 16
m:
	if e2 != 8 {
		goto d
	}
	goto O
bQ:
	if j&4398046511104 != 0 {
		e3 = b + 736
		*(*int64)(unsafe.Add(a, uint32(e3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ae
bT:
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	lj = int64(uint64(j)>>43) & 255
	goto bU
bL:
	if k&4398046511104 != 0 {
		fa = b + 736
		*(*int64)(unsafe.Add(a, uint32(fa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
bO:
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	lk = int64(uint64(k)>>43) & 255
	goto bP
bs:
	if l&4398046511104 != 0 {
		fk = b + 736
		*(*int64)(unsafe.Add(a, uint32(fk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto Q
bv:
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	ll = int64(uint64(l)>>43) & 255
	goto bw
by:
	if n&4398046511104 != 0 {
		fu = b + 736
		*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto V
bB:
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	lm = int64(uint64(n)>>43) & 255
	goto bC
bF:
	if o&4398046511104 != 0 {
		fC = b + 736
		*(*int64)(unsafe.Add(a, uint32(fC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto Y
bI:
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ln = int64(uint64(o)>>43) & 255
	goto bJ
bV:
	nb = Fn1817(m)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[81]))
	nd = Fn1810(m, nc)
	a = m.M
	if nb|nd == 0 {
		goto ah
	}
n:
	fQ = *(*int32)(unsafe.Add(a, _consts[78]))
	if fQ < 1 {
		goto bW
	}
	ne = 0
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = fR
	nf = *(*int32)(unsafe.Add(a, _consts[79]))
	fS = nf + fR<<3
	ng = *(*int32)(unsafe.Add(a, uint32(fS)))
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Fn1772(m, ng, nh)
	a = m.M
	goto n
bK:
	m8 = 0
	fN = *(*int32)(unsafe.Add(a, _consts[82]))
	if fN == m8 {
		goto bV
	}
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = fN + -1
	fO = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (fO + 1) & 15
	fP = fO << 4
	ta = *(*float64)(unsafe.Add(a, uint32(fP)+uint32(_consts[84])))
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[85])))
	Fn1773(m, ta, na)
	a = m.M
	goto l
ah:
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	lo = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lo)>>32)) != 0 {
		goto bX
	}
	ao = base.I32_wrap_i64(lo)
	c1 = Fn384(m, ao+16, 4)
	a = m.M
	if c1 != 0 {
		goto bY
	}
bX:
	no = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	f = no
o:
	if uint32(br) <= uint32(ai) {
		goto bZ
	}
	nq = Fn455(m, f)
	a = m.M
	if nq == 0 {
		goto ai
	}
b0:
	nr = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(nr) < 2 {
		goto p
	}
	c4 = 1
	c5 = 8
b1:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f+c4))))
	if ns == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int64)(unsafe.Add(a, uint32(nt+c5)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
aj:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = sw
	cy = *(*float64)(unsafe.Add(a, uint32(b)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f3 != 4 {
		l3 = cy
		goto b3
	}
	if base.F64_lt(cy, float64(2.251799813685248e+15)) != 0 {
		goto ak
	}
	l3 = base.F64_add(cy, float64(-2.251799813685248e+15))
b3:
	f4 = 1
	f5 = base.I32_trunc_sat_f64_s(l3)
	if f5 < f4 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(f5) < uint32(nu) {
		f6 = f4
		goto b4
	}
ak:
	nv = Fn1796(m, cy, f3)
	a = m.M
	f6 = nv
b4:
	if f6 != 0 {
		goto q
	}
	nw = m.G0
	aq = nw - 16
	m.G0 = aq
	if uint64(p) < 18444492273895866368 {
		goto al
	}
	if p&4398046511104 == 0 {
		goto b5
	}
	Fn1739(m, aq, p)
	a = m.M
	sx = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	lp = sx
b6:
	f7 = base.I32_wrap_i64(lp)
	if uint32(f7) < 3 {
		goto al
	}
	tc = *(*float64)(unsafe.Add(a, uint32(aq)))
	Fn1770(m, tc, f7)
	a = m.M
al:
	m.G0 = aq + 16
q:
	f8 = c4 + 1
	nx = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f8) < uint32(nx) {
		c4 = f8
		c5 = c5 + 8
		goto b1
	}
p:
	f9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if f9 < 1 {
		goto b7
	}
	ny = 0
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = ga
	nz = *(*int32)(unsafe.Add(a, _consts[79]))
	gb = nz + ga<<3
	nA = *(*int32)(unsafe.Add(a, uint32(gb)))
	nB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fn1772(m, nA, nB)
	a = m.M
	goto p
b8:
	nl = Fn1817(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[81]))
	nn = Fn1810(m, nm)
	a = m.M
	if nl|nn != 0 {
		goto n
	}
	goto ah
bW:
	ni = 0
	fT = *(*int32)(unsafe.Add(a, _consts[82]))
	if fT == ni {
		goto b8
	}
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = fT + -1
	fU = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (fU + 1) & 15
	fV = fU << 4
	tb = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[84])))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[85])))
	Fn1773(m, tb, nk)
	a = m.M
	goto n
bY:
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = base.I64_extend_i32_u(ao)<<5 | 4
	ap = c1 + 16
	if ao == 0 {
		f = ap
		goto o
	}
	fW = ao & 7
	if fW == 0 {
		f0 = ap
		goto b9
	}
	fX = fW
	c2 = ap
ca:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(np)
	fY = c2 + 1
	fZ = fX + -1
	if fZ != 0 {
		fX = fZ
		c2 = fY
		goto ca
	}
	f0 = fY
b9:
	if uint32(ao) < 8 {
		f = ap
		goto o
	}
	c3 = f0
cb:
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	f1 = c3 + 8
	if f1 != ap+ao {
		c3 = f1
		goto cb
	}
	f = ap
	goto o
am:
	m.G0 = b + 752
	return
bZ:
	gy = O << 2
	c9 = Fn384(m, gy+16, 4)
	a = m.M
	if c9 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(gy)<<5 | 4
	g = c9 + 16
cd:
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -4
	gz = 1
	if O == gz {
		goto r
	}
	n0 = 0
	gA = *(*int32)(unsafe.Add(a, _consts[64]))
	gB = *(*int32)(unsafe.Add(a, _consts[68]))
	if O == 2 {
		bB = gz
		goto ce
	}
	gC = O + -1
	gD = 1
	bz = g + 8
	bA = gA + 16
	da = gD
cf:
	gE = -4
	gF = gB + da
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if n1&2 != 0 {
		gH = gE
		goto cg
	}
	sy = *(*int64)(unsafe.Add(a, uint32(bA+-8)))
	if sy == 0 {
		goto ch
	}
	gG = 0
ci:
	gH = gG
cg:
	*(*int32)(unsafe.Add(a, uint32(bz+-4))) = gH
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gF+1))))
	if n2&2 != 0 {
		gJ = gE
		goto cj
	}
	sz = *(*int64)(unsafe.Add(a, uint32(bA)))
	if sz == 0 {
		goto ck
	}
	gI = 0
cl:
	gJ = gI
cj:
	*(*int32)(unsafe.Add(a, uint32(bz))) = gJ
	db = da + 2
	if 0-gC&-2+db != 1 {
		bz = bz + 8
		bA = bA + 16
		da = db
		goto cf
	}
	if gC&gD == 0 {
		goto r
	}
	bB = db
ce:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gB+bB))))
	if n3&2 != 0 {
		gL = -4
		goto cm
	}
	sA = *(*int64)(unsafe.Add(a, uint32(gA+bB<<3)))
	if sA == 0 {
		goto cn
	}
	gK = 0
co:
	gL = gK
cm:
	*(*int32)(unsafe.Add(a, uint32(g+bB<<2))) = gL
r:
	cz = base.F64_convert_i32_u(O)
	gM = 0
	bC = *(*int32)(unsafe.Add(a, _consts[74]))
	if bC == gM {
		goto b
	}
	if bC == 1 {
		gS = gM
		goto cp
	}
	ar = b + 224
	gN = 0
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 10 < uint32(gO) {
		goto f
	}
	if int32(1)<<(uint(gO)%32)&1216 == 0 {
		goto f
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(ar+8)))
	if base.F64_lt(l4, cz) == 0 {
		goto f
	}
	gP = g + base.I32_trunc_sat_f64_u(l4)<<2
	n4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if n4 != -2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = -4
f:
	gQ = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if 10 < uint32(gQ) {
		goto g
	}
	if int32(1)<<(uint(gQ)%32)&1216 == 0 {
		goto g
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(ar+24)))
	if base.F64_lt(l5, cz) == 0 {
		goto g
	}
	gR = g + base.I32_trunc_sat_f64_u(l5)<<2
	n5 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if n5 != -2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = -4
g:
	dc = gN + 2
	if bC&-2 != dc {
		ar = ar + 32
		gN = dc
		goto cq
	}
	if bC&1 == 0 {
		goto b
	}
	gS = dc
cp:
	gT = b + 224 + gS<<4
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 10 < uint32(gU) {
		goto b
	}
	if int32(1)<<(uint(gU)%32)&1216 == 0 {
		goto b
	}
	l6 = *(*float64)(unsafe.Add(a, uint32(gT)+8))
	if base.F64_lt(l6, cz) == 0 {
		goto b
	}
	gV = g + base.I32_trunc_sat_f64_u(l6)<<2
	n6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if n6 != -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = -4
b:
	*(*float64)(unsafe.Add(a, _consts[71])) = cz
	ls = 3
	*(*int64)(unsafe.Add(a, _consts[69])) = ls
	n7 = 0
	*(*int64)(unsafe.Add(a, _consts[70])) = ls
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(g)
	gW = 2
	m.Host.Op(m, int32(14), gW)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(dd) < uint32(gW) {
		dg = dd
		goto cr
	}
	de = g + 4
	gX = dd
	as = 1
cs:
	n8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if n8 != -3 {
		bE = gX
		goto ct
	}
	gY = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(n9+as<<3))) = 0
	oa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(oa+as))) = uint8(gY)
	ob = *(*int32)(unsafe.Add(a, _consts[77]))
	gZ = ob + as<<2
	oc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if oc == gY {
		goto cu
	}
	od = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[65]))
	if g0 == od {
		goto cv
	}
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[87]))
	g1 = g0
	bD = of
	g2 = oe
cw:
	og = *(*int32)(unsafe.Add(a, uint32(bD)))
	if og != as {
		df = g1
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = -1
	oh = *(*int32)(unsafe.Add(a, _consts[65]))
	df = oh
cx:
	g3 = g2 + 1
	if uint32(g3) < uint32(df) {
		g1 = df
		bD = bD + 4
		g2 = g3
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
cu:
	oi = *(*int32)(unsafe.Add(a, _consts[63]))
	bE = oi
ct:
	g4 = as + 1
	if uint32(g4) < uint32(bE) {
		de = de + 4
		gX = bE
		as = g4
		goto cs
	}
	dg = bE
cr:
	g5 = 4
	lt = base.I64_extend_i32_u(dg+1) * base.I64_extend_i32_u(g5)
	if base.I32_wrap_i64(int64(uint64(lt)>>32)) != 0 {
		goto cy
	}
	at = base.I32_wrap_i64(lt)
	dh = Fn384(m, at+16, 4)
	a = m.M
	if dh != 0 {
		goto cz
	}
cy:
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	i = oj
s:
	lu = base.I64_extend_i32_u(dg) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lu)>>32)) != 0 {
		goto cA
	}
	av = base.I32_wrap_i64(lu)
	dk = Fn384(m, av+16, 4)
	a = m.M
	if dk != 0 {
		goto cB
	}
cA:
	ol = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	s = ol
h:
	hi = Fn455(m, f)
	a = m.M
	on = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(on) < 2 {
		bK = hi
		goto an
	}
	bF = g + g5
	hj = 1
	dn = 8
	bG = hi
cC:
	hk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hk < 1 {
		ax = bG
		goto t
	}
	oo = *(*int32)(unsafe.Add(a, uint32(i+hk<<2)))
	if oo != 0 {
		ax = bG
		goto t
	}
	op = *(*int32)(unsafe.Add(a, _consts[64]))
	a0 = *(*int64)(unsafe.Add(a, uint32(op+dn)))
	if 18444492273895866367 < uint64(a0) {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
ao:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sC
	hm = b + 96
	cA = *(*float64)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if hn != 4 {
		l7 = cA
		goto cE
	}
	if base.F64_lt(cA, float64(2.251799813685248e+15)) != 0 {
		goto ap
	}
	l7 = base.F64_add(cA, float64(-2.251799813685248e+15))
cE:
	ho = 1
	hp = base.I32_trunc_sat_f64_s(l7)
	if hp < ho {
		goto ap
	}
	oq = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(hp) < uint32(oq) {
		hq = ho
		goto cF
	}
ap:
	or = Fn1796(m, cA, hn)
	a = m.M
	hq = or
cF:
	if hq == 0 {
		ax = bG
		goto t
	}
	hr = 1
	os = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i+os<<2))) = hr
	ax = hr
t:
	hs = hj + 1
	ht = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(hs) < uint32(ht) {
		bF = bF + 4
		hj = hs
		dn = dn + 8
		bG = ax
		goto cC
	}
	if uint32(ht) < 2 {
		bK = ax
		goto an
	}
	bH = 4
	bI = 8
	a8 = 1
	ay = ax
cG:
	hu = g + bH
	ot = *(*int32)(unsafe.Add(a, uint32(hu)))
	if ot < -1 {
		w = ay
		goto a
	}
	hv = s + a8
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if ou != 0 {
		w = ay
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, _consts[64]))
	a1 = *(*int64)(unsafe.Add(a, uint32(ov+bI)))
	if 18444492273895866367 < uint64(a1) {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
aq:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sE
	hx = b + 80
	cB = *(*float64)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	if hy != 4 {
		l8 = cB
		goto cI
	}
	if base.F64_lt(cB, float64(2.251799813685248e+15)) != 0 {
		goto ar
	}
	l8 = base.F64_add(cB, float64(-2.251799813685248e+15))
cI:
	hz = 1
	hA = base.I32_trunc_sat_f64_s(l8)
	if hA < hz {
		goto ar
	}
	ow = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(hA) < uint32(ow) {
		hB = hz
		goto cJ
	}
ar:
	ox = Fn1796(m, cB, hy)
	a = m.M
	hB = ox
cJ:
	if hB != 0 {
		goto as
	}
	oy = *(*int32)(unsafe.Add(a, _consts[68]))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+a8))))
	if oz&1 != 0 {
		goto at
	}
	oA = *(*int32)(unsafe.Add(a, _consts[77]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+bH)))
	if oB != 0 {
		goto at
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a8))))
	if oC == 0 {
		w = ay
		goto a
	}
at:
	do = *(*int32)(unsafe.Add(a, uint32(hu)))
	if do == 0 {
		goto as
	}
	if do < 1 {
		w = ay
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i+do<<2)))
	if oD == 0 {
		w = ay
		goto a
	}
as:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(bJ)
	oE = *(*int32)(unsafe.Add(a, _consts[64]))
	q = *(*int64)(unsafe.Add(a, uint32(oE+bI)))
	if q == 0 {
		w = bJ
		goto a
	}
	if 18444492273895866367 < uint64(q) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
au:
	sF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sG
	hD = b + 64
	cC = *(*float64)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if hE != 4 {
		l9 = cC
		goto cL
	}
	if base.F64_lt(cC, float64(2.251799813685248e+15)) != 0 {
		goto av
	}
	l9 = base.F64_add(cC, float64(-2.251799813685248e+15))
cL:
	hF = 1
	hG = base.I32_trunc_sat_f64_s(l9)
	if hG < hF {
		goto av
	}
	oF = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(hG) < uint32(oF) {
		hH = hF
		goto cM
	}
av:
	oG = Fn1796(m, cC, hE)
	a = m.M
	hH = oG
cM:
	if hH != 0 {
		w = bJ
		goto a
	}
	oH = m.G0
	az = oH - 16
	m.G0 = az
	if uint64(q) < 18444492273895866368 {
		goto aw
	}
	if q&4398046511104 == 0 {
		goto cN
	}
	Fn1739(m, az, q)
	a = m.M
	sH = *(*int64)(unsafe.Add(a, uint32(az)+8))
	lv = sH
cO:
	hI = base.I32_wrap_i64(lv)
	if uint32(hI) < 3 {
		goto aw
	}
	tf = *(*float64)(unsafe.Add(a, uint32(az)))
	Fn1770(m, tf, hI)
	a = m.M
aw:
	m.G0 = az + 16
	w = bJ
a:
	hJ = a8 + 1
	oI = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(hJ) < uint32(oI) {
		bH = bH + 4
		bI = bI + 8
		a8 = hJ
		ay = w
		goto cG
	}
	bK = w
an:
	oJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[65]))
	if hK == oJ {
		hW = bK
		goto u
	}
	dp = 0
	dq = dp
	bL = hK
	hL = dp
	dr = dp
	a9 = bK
cP:
	oK = *(*int32)(unsafe.Add(a, _consts[66]))
	r = *(*int64)(unsafe.Add(a, uint32(oK+dq)))
	if r == 0 {
		ba = bL
		bb = a9
		goto v
	}
	oL = *(*int32)(unsafe.Add(a, _consts[87]))
	hM = *(*int32)(unsafe.Add(a, uint32(oL+dr)))
	if hM < 1 {
		ba = bL
		bb = a9
		goto v
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s+hM))))
	if oM == 0 {
		ba = bL
		bb = a9
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
ax:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sJ
	hO = b + 48
	cD = *(*float64)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if hP != 4 {
		ma = cD
		goto cR
	}
	if base.F64_lt(cD, float64(2.251799813685248e+15)) != 0 {
		goto ay
	}
	ma = base.F64_add(cD, float64(-2.251799813685248e+15))
cR:
	hQ = 1
	hR = base.I32_trunc_sat_f64_s(ma)
	if hR < hQ {
		goto ay
	}
	oN = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(hR) < uint32(oN) {
		hS = hQ
		goto cS
	}
ay:
	oO = Fn1796(m, cD, hP)
	a = m.M
	hS = oO
cS:
	if hS != 0 {
		hU = a9
		goto cT
	}
	oP = m.G0
	aA = oP - 16
	m.G0 = aA
	if uint64(r) < 18444492273895866368 {
		goto az
	}
	if r&4398046511104 == 0 {
		goto cU
	}
	Fn1739(m, aA, r)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	lw = sK
cV:
	hT = base.I32_wrap_i64(lw)
	if uint32(hT) < 3 {
		goto az
	}
	tg = *(*float64)(unsafe.Add(a, uint32(aA)))
	Fn1770(m, tg, hT)
	a = m.M
az:
	m.G0 = aA + 16
	hU = 1
cT:
	oQ = *(*int32)(unsafe.Add(a, _consts[65]))
	ba = oQ
	bb = hU
v:
	hV = hL + 1
	if uint32(hV) < uint32(ba) {
		dq = dq + 8
		bL = ba
		hL = hV
		dr = dr + 4
		a9 = bb
		goto cP
	}
	hW = bb
u:
	hX = *(*int32)(unsafe.Add(a, _consts[78]))
	if hX < 1 {
		goto cW
	}
	oR = 0
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = hY
	oS = *(*int32)(unsafe.Add(a, _consts[79]))
	hZ = oS + hY<<3
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Fn1772(m, oT, oU)
	a = m.M
	goto u
ai:
	if f == 0 {
		goto aA
	}
	lq = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	gl = int32(1) << (uint(base.I32_wrap_i64(lq)) % 32)
	bx = f - gl
	c6 = int32(int64(base.I32_wrap_i64(int64(uint64(lq)>>5))) + int64(gl))
	if 32768 < uint32(c6+4) {
		goto cX
	}
	gm = 32 - base.I32_clz(c6+3)
	gn = gm & 65535 << 2
	nT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gm)&65535)%64))+-4))) = nT
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[73]))) = bx
cY:
	nV = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[88]))
	if c7 == nV {
		goto aB
	}
	lr = *(*int64)(unsafe.Add(a, uint32(c7+-8)))
	gs = int32(1) << (uint(base.I32_wrap_i64(lr)) % 32)
	by = c7 - gs
	c8 = int32(int64(base.I32_wrap_i64(int64(uint64(lr)>>5))) + int64(gs))
	if 32768 < uint32(c8+4) {
		goto cZ
	}
	gt = 32 - base.I32_clz(c8+3)
	gu = gt & 65535 << 2
	nW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gt)&65535)%64))+-4))) = nW
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[73]))) = by
c0:
	nY = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = nY
	goto am
b2:
	if p&4398046511104 != 0 {
		f2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(f2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aj
b5:
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	lp = int64(uint64(p)>>43) & 255
	goto b6
c1:
	nF = Fn1817(m)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, _consts[81]))
	nH = Fn1810(m, nG)
	a = m.M
	if nF|nH == 0 {
		goto aC
	}
w:
	gf = *(*int32)(unsafe.Add(a, _consts[78]))
	if gf < 1 {
		goto c2
	}
	nI = 0
	gg = gf + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = gg
	nJ = *(*int32)(unsafe.Add(a, _consts[79]))
	gh = nJ + gg<<3
	nK = *(*int32)(unsafe.Add(a, uint32(gh)))
	nL = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fn1772(m, nK, nL)
	a = m.M
	goto w
b7:
	nC = 0
	gc = *(*int32)(unsafe.Add(a, _consts[82]))
	if gc == nC {
		goto c1
	}
	nD = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = gc + -1
	gd = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (gd + 1) & 15
	ge = gd << 4
	td = *(*float64)(unsafe.Add(a, uint32(ge)+uint32(_consts[84])))
	nE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[85])))
	Fn1773(m, td, nE)
	a = m.M
	goto p
aC:
	nS = Fn455(m, f)
	a = m.M
	if nS != 0 {
		goto b0
	}
	goto ai
c3:
	nP = Fn1817(m)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[81]))
	nR = Fn1810(m, nQ)
	a = m.M
	if nP|nR != 0 {
		goto w
	}
	goto aC
c2:
	nM = 0
	gi = *(*int32)(unsafe.Add(a, _consts[82]))
	if gi == nM {
		goto c3
	}
	nN = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = gi + -1
	gj = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (gj + 1) & 15
	gk = gj << 4
	te = *(*float64)(unsafe.Add(a, uint32(gk)+uint32(_consts[84])))
	nO = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[85])))
	Fn1773(m, te, nO)
	a = m.M
	goto w
aA:
	goto cY
cX:
	gp = 16
	gq = 32 - base.I32_clz(int32(uint32(c6+65543)>>(uint(gp)%32))+-1)
	gr = gq & 65535 << 2
	nU = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gq)&65535)%64))<<(uint(gp)%32)+-4))) = nU
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[80]))) = bx
	goto aA
aB:
	goto c0
cZ:
	gv = 16
	gw = 32 - base.I32_clz(int32(uint32(c8+65543)>>(uint(gv)%32))+-1)
	gx = gw & 65535 << 2
	nX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gw)&65535)%64))<<(uint(gv)%32)+-4))) = nX
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[80]))) = by
	goto aB
cc:
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	g = nZ
	goto cd
ch:
	gG = -2
	goto ci
ck:
	gI = -2
	goto cl
cn:
	gK = -2
	goto co
cz:
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = base.I64_extend_i32_u(at)<<5 | 4
	au = dh + 16
	if at == 0 {
		i = au
		goto s
	}
	g6 = at & 7
	if g6 == 0 {
		ha = au
		goto c4
	}
	g7 = g6
	di = au
c5:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ok)
	g8 = di + 1
	g9 = g7 + -1
	if g9 != 0 {
		g7 = g9
		di = g8
		goto c5
	}
	ha = g8
c4:
	if uint32(at) < 8 {
		i = au
		goto s
	}
	dj = ha
c6:
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	hb = dj + 8
	if hb != au+at {
		dj = hb
		goto c6
	}
	i = au
	goto s
cB:
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = base.I64_extend_i32_u(av)<<5 | 4
	aw = dk + 16
	if av == 0 {
		s = aw
		goto h
	}
	hc = av & 7
	if hc == 0 {
		hg = aw
		goto c7
	}
	hd = hc
	dl = aw
c8:
	om = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(om)
	he = dl + 1
	hf = hd + -1
	if hf != 0 {
		hd = hf
		dl = he
		goto c8
	}
	hg = he
c7:
	if uint32(av) < 8 {
		s = aw
		goto h
	}
	dm = hg
c9:
	*(*int64)(unsafe.Add(a, uint32(dm))) = 0
	hh = dm + 8
	if hh != aw+av {
		dm = hh
		goto c9
	}
	s = aw
	goto h
da:
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[89]))
	lx = base.I64_extend_i32_u(int32(uint32(pc)>>4)+1) * base.I64_extend_i32_u(int32(2))
	if base.I32_wrap_i64(int64(uint64(lx)>>32)) != 0 {
		goto db
	}
	aB = base.I32_wrap_i64(lx)
	ds = Fn384(m, aB+16, 4)
	a = m.M
	if ds != 0 {
		goto dc
	}
db:
	pd = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	bM = pd
x:
	*(*int32)(unsafe.Add(a, _consts[90])) = bM
	ly = base.I64_extend_i32_u(int32(65001)) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ly)>>32)) != 0 {
		goto dd
	}
	aD = base.I32_wrap_i64(ly)
	dv = Fn384(m, aD+16, 4)
	a = m.M
	if dv != 0 {
		goto de
	}
dd:
	pf = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	bN = pf
y:
	*(*int32)(unsafe.Add(a, _consts[91])) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[63]))
	lz = base.I64_extend_i32_u(bO) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(lz)>>32)) != 0 {
		goto df
	}
	aF = base.I32_wrap_i64(lz)
	dy = Fn384(m, aF+16, 4)
	a = m.M
	if dy != 0 {
		goto dg
	}
df:
	ph = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 48
	D = ph
z:
	is = bO<<2 + 4
	if is == 0 {
		goto dh
	}
	base.MemoryFill(m, i, int32(0), is)
dh:
	bP = 0
	if uint32(bO) < 2 {
		dP = bP
		dQ = bP
		dR = bP
		aT = pb
		aU = bP
		goto A
	}
	P = 0
	bc = 4
	bQ = bO
	dB = 8
	aH = 1
	Q = P
	R = P
	S = P
	aI = P
	aJ = P
	T = P
	U = P
di:
	dC = g + bc
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD < -1 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(s+aH))))
	if pj != 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[68]))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+aH))))
	if pl&1 != 0 {
		goto aD
	}
	pm = *(*int32)(unsafe.Add(a, _consts[77]))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+bc)))
	if pn != 0 {
		goto aD
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if po == 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
aD:
	if dD < 1 {
		goto j
	}
	pp = *(*int32)(unsafe.Add(a, uint32(i+dD<<2)))
	if pp == 0 {
		goto j
	}
aE:
	it = *(*int32)(unsafe.Add(a, _consts[78]))
	if it < 1 {
		goto dj
	}
	pq = 0
	iu = it + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = iu
	pr = *(*int32)(unsafe.Add(a, _consts[79]))
	iv = pr + iu<<3
	ps = *(*int32)(unsafe.Add(a, uint32(iv)))
	pt = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Fn1772(m, ps, pt)
	a = m.M
	goto aE
cD:
	if a0&4398046511104 != 0 {
		hl = b + 736
		*(*int64)(unsafe.Add(a, uint32(hl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto ao
cH:
	if a1&4398046511104 != 0 {
		hw = b + 736
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto aq
cK:
	if q&4398046511104 != 0 {
		hC = b + 736
		*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto au
cN:
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	lv = int64(uint64(q)>>43) & 255
	goto cO
cQ:
	if r&4398046511104 != 0 {
		hN = b + 736
		*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto ax
cU:
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	lw = int64(uint64(r)>>43) & 255
	goto cV
dk:
	oY = Fn1817(m)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[81]))
	o0 = Fn1810(m, oZ)
	a = m.M
	if oY|o0 == 0 {
		goto aF
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if h3 < 1 {
		goto dl
	}
	o1 = 0
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = h4
	o2 = *(*int32)(unsafe.Add(a, _consts[79]))
	h5 = o2 + h4<<3
	o3 = *(*int32)(unsafe.Add(a, uint32(h5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Fn1772(m, o3, o4)
	a = m.M
	goto B
cW:
	oV = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[82]))
	if h0 == oV {
		goto dk
	}
	oW = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (h1 + 1) & 15
	h2 = h1 << 4
	th = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[84])))
	oX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[85])))
	Fn1773(m, th, oX)
	a = m.M
	goto u
aF:
	if hW != 0 {
		goto h
	}
	goto da
dm:
	o8 = Fn1817(m)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[81]))
	pa = Fn1810(m, o9)
	a = m.M
	if o8|pa != 0 {
		goto B
	}
	goto aF
dl:
	o5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[82]))
	if h6 == o5 {
		goto dm
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = h6 + -1
	h7 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (h7 + 1) & 15
	h8 = h7 << 4
	ti = *(*float64)(unsafe.Add(a, uint32(h8)+uint32(_consts[84])))
	o7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[85])))
	Fn1773(m, ti, o7)
	a = m.M
	goto B
dc:
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = base.I64_extend_i32_u(aB)<<5 | 4
	aC = ds + 16
	if aB == 0 {
		bM = aC
		goto x
	}
	h9 = aB & 7
	if h9 == 0 {
		id = aC
		goto dn
	}
	ia = h9
	dt = aC
do:
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(pe)
	ib = dt + 1
	ic = ia + -1
	if ic != 0 {
		ia = ic
		dt = ib
		goto do
	}
	id = ib
dn:
	if uint32(aB) < 8 {
		bM = aC
		goto x
	}
	du = id
dp:
	*(*int64)(unsafe.Add(a, uint32(du))) = 0
	ie = du + 8
	if ie != aC+aB {
		du = ie
		goto dp
	}
	bM = aC
	goto x
de:
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = base.I64_extend_i32_u(aD)<<5 | 4
	aE = dv + 16
	if aD == 0 {
		bN = aE
		goto y
	}
	ig = aD & 7
	if ig == 0 {
		ik = aE
		goto dq
	}
	ih = ig
	dw = aE
dr:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(pg)
	ii = dw + 1
	ij = ih + -1
	if ij != 0 {
		ih = ij
		dw = ii
		goto dr
	}
	ik = ii
dq:
	if uint32(aD) < 8 {
		bN = aE
		goto y
	}
	dx = ik
ds:
	*(*int64)(unsafe.Add(a, uint32(dx))) = 0
	il = dx + 8
	if il != aE+aD {
		dx = il
		goto ds
	}
	bN = aE
	goto y
dg:
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = base.I64_extend_i32_u(aF)<<5 | 4
	aG = dy + 16
	if aF == 0 {
		D = aG
		goto z
	}
	im = aF & 7
	if im == 0 {
		iq = aG
		goto dt
	}
	in = im
	dz = aG
du:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(pi)
	io = dz + 1
	ip = in + -1
	if ip != 0 {
		in = ip
		dz = io
		goto du
	}
	iq = io
dt:
	if uint32(aF) < 8 {
		D = aG
		goto z
	}
	dA = iq
dv:
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	ir = dA + 8
	if ir != aG+aF {
		dA = ir
		goto dv
	}
	D = aG
	goto z
A:
	qg = *(*int32)(unsafe.Add(a, _consts[65]))
	if qg != 0 {
		goto dw
	}
	dS = 0
	b5 = dS
	md = float64(0)
	bk = dS
	bl = dS
C:
	jn = *(*int32)(unsafe.Add(a, _consts[78]))
	if jn < 1 {
		goto dx
	}
	qP = 0
	jo = jn + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = jo
	qQ = *(*int32)(unsafe.Add(a, _consts[79]))
	jp = qQ + jo<<3
	qR = *(*int32)(unsafe.Add(a, uint32(jp)))
	qS = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Fn1772(m, qR, qS)
	a = m.M
	goto C
dy:
	if uint32(V) < 2 {
		dP = aK
		dQ = aL
		dR = aM
		aT = aN
		aU = aO
		goto A
	}
	pR = *(*int32)(unsafe.Add(a, _consts[68]))
	bT = 1
	dI = V
	bU = pR
	bV = 8
	bf = aK
	aP = aL
	aQ = aM
	bg = aN
	bh = aO
	aR = bd
	aS = be
dz:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bU+bT))))
	if pS&2 == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
	pT = *(*int32)(unsafe.Add(a, _consts[64]))
	sP = *(*int64)(unsafe.Add(a, uint32(pT+bV)))
	if sP == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
aG:
	iO = *(*int32)(unsafe.Add(a, _consts[78]))
	if iO < 1 {
		goto dA
	}
	pU = 0
	iP = iO + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = iP
	pV = *(*int32)(unsafe.Add(a, _consts[79]))
	iQ = pV + iP<<3
	pW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pX = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Fn1772(m, pW, pX)
	a = m.M
	goto aG
i:
	iN = aH + 1
	if uint32(iN) < uint32(V) {
		bc = bc + 4
		bQ = V
		dB = dB + 8
		aH = iN
		Q = aK
		R = aL
		S = aM
		aI = aN
		aJ = aO
		T = bd
		U = be
		goto di
	}
	goto dy
aH:
	*(*int32)(unsafe.Add(a, uint32(D+bc))) = dE
	if R != U {
		dF = aI
		iJ = U
		goto dB
	}
	iI = U<<1 + 64
	pF = Fn386(m, aI, iI<<2)
	a = m.M
	dF = pF
	iJ = iI
dB:
	*(*int32)(unsafe.Add(a, uint32(dF+R<<2))) = aH
	if S != T {
		dG = aJ
		iL = T
		goto dC
	}
	iK = T<<1 + 64
	pG = Fn386(m, aJ, iK<<2)
	a = m.M
	dG = pG
	iL = iK
dC:
	*(*int32)(unsafe.Add(a, uint32(dG+S<<2))) = dE
	pH = *(*int32)(unsafe.Add(a, _consts[64]))
	t = *(*int64)(unsafe.Add(a, uint32(pH+dB)))
	pI = m.G0
	c = pI - 80
	m.G0 = c
	if uint64(t) < 18444492273895866368 {
		goto dD
	}
	if t&4398046511104 != 0 {
		goto dE
	}
	ej = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ej
	cq = int64(uint64(t)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	sL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = sL
	pJ = Fn1816(m, c)
	a = m.M
	if pJ == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cq
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ej
	cE = ej
	lB = cq
dF:
	if lB != 4 {
		ek = cE
		goto aI
	}
	if base.F64_lt(cE, float64(2.251799813685248e+15)) != 0 {
		bS = 0
		goto dG
	}
	ek = base.F64_add(cE, float64(-2.251799813685248e+15))
aI:
	bS = base.I32_trunc_sat_f64_s(ek)
dG:
	iM = 0
	pM = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bS) < uint32(pM) {
		dH = iM
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(pN) <= uint32(bS) {
		dH = iM
		goto aJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[90]))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO+int32(uint32(bS)>>3)&536870910))))
	dH = pP
aJ:
	Fn451(m, dH)
	a = m.M
dH:
	m.G0 = c + 80
	pQ = *(*int32)(unsafe.Add(a, _consts[63]))
	V = pQ
	aK = iH
	aL = R + 1
	aM = S + 1
	aN = dF
	aO = dG
	bd = iL
	be = iJ
	goto i
j:
	iA = *(*int32)(unsafe.Add(a, _consts[78]))
	if iA < 1 {
		goto dI
	}
	py = 0
	iB = iA + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = iB
	pz = *(*int32)(unsafe.Add(a, _consts[79]))
	iC = pz + iB<<3
	pA = *(*int32)(unsafe.Add(a, uint32(iC)))
	pB = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Fn1772(m, pA, pB)
	a = m.M
	goto j
dJ:
	px = *(*int32)(unsafe.Add(a, uint32(dC)))
	iz = *(*int32)(unsafe.Add(a, uint32(i+px<<2)))
	*(*int32)(unsafe.Add(a, _consts[92])) = iz
	dE = iz
	iH = Q
	goto aH
dj:
	pu = 0
	iw = *(*int32)(unsafe.Add(a, _consts[82]))
	if iw == pu {
		goto dJ
	}
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = iw + -1
	ix = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (ix + 1) & 15
	iy = ix << 4
	tj = *(*float64)(unsafe.Add(a, uint32(iy)+uint32(_consts[84])))
	pw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[85])))
	Fn1773(m, tj, pw)
	a = m.M
	goto aE
dK:
	bR = Q + base.B2i32(uint32(Q) < 65000)
	*(*int32)(unsafe.Add(a, _consts[92])) = bR
	iG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if iG < 1 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i+iG<<2))) = bR
dL:
	dE = bR
	iH = bR
	goto aH
dI:
	pC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[82]))
	if iD == pC {
		goto dK
	}
	pD = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = iD + -1
	iE = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (iE + 1) & 15
	iF = iE << 4
	tk = *(*float64)(unsafe.Add(a, uint32(iF)+uint32(_consts[84])))
	pE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[85])))
	Fn1773(m, tk, pE)
	a = m.M
	goto j
dM:
	Fn1739(m, c+48, t)
	a = m.M
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	tl = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cE = tl
	lB = sO
	goto dF
E:
	Fn1798(m, t)
	a = m.M
	goto dH
dE:
	Fn1739(m, c+64, t)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	pL = Fn1816(m, c+16)
	a = m.M
	if pL != 0 {
		goto dM
	}
	goto E
dD:
	lA = 1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lA
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lA
	pK = Fn1816(m, c+32)
	a = m.M
	if pK == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	ek = base.F64_reinterpret_i64(t)
	goto aI
dN:
	dP = bY
	dQ = bZ
	dR = b0
	aT = b1
	aU = b2
	goto A
D:
	i0 = bT + 1
	if uint32(i0) < uint32(bX) {
		bT = i0
		dI = bX
		bU = dM
		bV = bV + 8
		bf = bY
		aP = bZ
		aQ = b0
		bg = b1
		bh = b2
		aR = dN
		aS = dO
		goto dz
	}
	goto dN
dO:
	iU = bf + base.B2i32(uint32(bf) < 65000)
	*(*int32)(unsafe.Add(a, _consts[92])) = iU
	if aP != aS {
		dJ = bg
		iW = aS
		goto dP
	}
	iV = aS<<1 + 64
	p1 = Fn386(m, bg, iV<<2)
	a = m.M
	dJ = p1
	iW = iV
dP:
	*(*int32)(unsafe.Add(a, uint32(dJ+aP<<2))) = bT
	p2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if aQ != aR {
		dK = bh
		iY = aR
		goto dQ
	}
	iX = aR<<1 + 64
	p3 = Fn386(m, bh, iX<<2)
	a = m.M
	dK = p3
	iY = iX
dQ:
	*(*int32)(unsafe.Add(a, uint32(dK+aQ<<2))) = p2
	p4 = *(*int32)(unsafe.Add(a, _consts[64]))
	u = *(*int64)(unsafe.Add(a, uint32(p4+bV)))
	p5 = m.G0
	d = p5 - 80
	m.G0 = d
	if uint64(u) < 18444492273895866368 {
		goto dR
	}
	if u&4398046511104 != 0 {
		goto dS
	}
	el = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = el
	cr = int64(uint64(u)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cr
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = sQ
	p6 = Fn1816(m, d)
	a = m.M
	if p6 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cr
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = el
	cF = el
	lD = cr
dT:
	if lD != 4 {
		em = cF
		goto aK
	}
	if base.F64_lt(cF, float64(2.251799813685248e+15)) != 0 {
		bW = 0
		goto dU
	}
	em = base.F64_add(cF, float64(-2.251799813685248e+15))
aK:
	bW = base.I32_trunc_sat_f64_s(em)
dU:
	iZ = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bW) < uint32(p9) {
		dL = iZ
		goto aL
	}
	qa = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(qa) <= uint32(bW) {
		dL = iZ
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, _consts[90]))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+int32(uint32(bW)>>3)&536870910))))
	dL = qc
aL:
	Fn451(m, dL)
	a = m.M
dV:
	m.G0 = d + 80
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[63]))
	qf = *(*int32)(unsafe.Add(a, _consts[68]))
	bX = qe
	dM = qf
	bY = iU
	bZ = aP + 1
	b0 = aQ + 1
	b1 = dJ
	b2 = dK
	dN = iY
	dO = iW
	goto D
dA:
	pY = 0
	iR = *(*int32)(unsafe.Add(a, _consts[82]))
	if iR == pY {
		goto dO
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = iR + -1
	iS = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (iS + 1) & 15
	iT = iS << 4
	tm = *(*float64)(unsafe.Add(a, uint32(iT)+uint32(_consts[84])))
	p0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[85])))
	Fn1773(m, tm, p0)
	a = m.M
	goto aG
dW:
	Fn1739(m, d+48, u)
	a = m.M
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	tn = *(*float64)(unsafe.Add(a, uint32(d)+48))
	cF = tn
	lD = sT
	goto dT
F:
	Fn1798(m, u)
	a = m.M
	goto dV
dS:
	Fn1739(m, d+64, u)
	a = m.M
	sR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	p8 = Fn1816(m, d+16)
	a = m.M
	if p8 != 0 {
		goto dW
	}
	goto F
dR:
	lC = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = lC
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = lC
	p7 = Fn1816(m, d+32)
	a = m.M
	if p7 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	em = base.F64_reinterpret_i64(u)
	goto aK
dw:
	x = 0
	bi = x
	y = x
	z = x
	dT = x
	bj = x
	A = dP
	E = x
	F = x
	B = x
	C = x
dX:
	qh = *(*int32)(unsafe.Add(a, _consts[66]))
	ac = *(*int64)(unsafe.Add(a, uint32(qh+bi)))
	if ac == 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, _consts[87]))
	i1 = *(*int32)(unsafe.Add(a, uint32(qi+bj)))
	if -1 < i1 {
		goto dY
	}
	if 18444492273895866367 < uint64(ac) {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
aM:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sV
	i3 = b + 32
	cG = *(*float64)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i4 != 4 {
		mb = cG
		goto d0
	}
	if base.F64_lt(cG, float64(2.251799813685248e+15)) != 0 {
		goto aN
	}
	mb = base.F64_add(cG, float64(-2.251799813685248e+15))
d0:
	i5 = 1
	i6 = base.I32_trunc_sat_f64_s(mb)
	if i6 < i5 {
		goto aN
	}
	qj = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(i6) < uint32(qj) {
		i7 = i5
		goto d1
	}
aN:
	qk = Fn1796(m, cG, i4)
	a = m.M
	i7 = qk
d1:
	if i7 == 0 {
		goto G
	}
	ql = *(*int32)(unsafe.Add(a, _consts[66]))
	ad = *(*int64)(unsafe.Add(a, uint32(ql+bi)))
	if 18444492273895866367 < uint64(ad) {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	en = base.F64_reinterpret_i64(ad)
aO:
	b3 = base.I32_trunc_sat_f64_s(en)
d3:
	qm = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b3) < uint32(qm) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(qn) <= uint32(b3) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qo = *(*int32)(unsafe.Add(a, _consts[90]))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+int32(uint32(b3)>>3)&536870910))))
	if qp != 0 {
		goto G
	}
	W = y
	X = z
	aV = A
	Y = E
	Z = F
	aW = B
	aX = C
c:
	jm = dT + 1
	qO = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(jm) < uint32(qO) {
		bi = bi + 8
		y = W
		z = X
		dT = jm
		bj = bj + 4
		A = aV
		E = Y
		F = Z
		B = aW
		C = aX
		goto dX
	}
	b5 = W
	md = base.F64_convert_i32_u(X)
	bk = Y
	bl = Z
	goto C
G:
	qr = *(*int32)(unsafe.Add(a, _consts[87]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+bj)))
aP:
	i9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if i9 < 1 {
		goto d4
	}
	qt = 0
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = ja
	qu = *(*int32)(unsafe.Add(a, _consts[79]))
	jb = qu + ja<<3
	qv = *(*int32)(unsafe.Add(a, uint32(jb)))
	qw = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Fn1772(m, qv, qw)
	a = m.M
	goto aP
dY:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(s+i1))))
	if qq != 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	goto G
dZ:
	if ac&4398046511104 != 0 {
		i2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(i2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto aM
d2:
	if ad&4398046511104 == 0 {
		goto d5
	}
	i8 = b + 208
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	to = *(*float64)(unsafe.Add(a, uint32(b)+208))
	cH = to
	lF = sW
d6:
	if lF != 4 {
		en = cH
		goto aO
	}
	if base.F64_lt(cH, float64(2.251799813685248e+15)) != 0 {
		b3 = 0
		goto d3
	}
	en = base.F64_add(cH, float64(-2.251799813685248e+15))
	goto aO
d5:
	lE = int64(uint64(ad)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lE
	mc = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = mc
	cH = mc
	lF = lE
	goto d6
d7:
	if -1 < qs {
		goto d8
	}
	jf = A + base.B2i32(uint32(A) < 65000)
	jg = jf
	dU = jf
d9:
	*(*int32)(unsafe.Add(a, _consts[92])) = dU
	if y != C {
		dV = E
		ji = C
		goto ea
	}
	jh = C<<1 + 64
	qD = Fn386(m, E, jh<<2)
	a = m.M
	dV = qD
	ji = jh
ea:
	*(*int32)(unsafe.Add(a, uint32(dV+y<<2))) = dT
	if z != B {
		dW = F
		jk = B
		goto eb
	}
	jj = B<<1 + 64
	qE = Fn386(m, F, jj<<2)
	a = m.M
	dW = qE
	jk = jj
eb:
	*(*int32)(unsafe.Add(a, uint32(dW+z<<2))) = dU
	qF = *(*int32)(unsafe.Add(a, _consts[66]))
	v = *(*int64)(unsafe.Add(a, uint32(qF+bi)))
	qG = m.G0
	e = qG - 80
	m.G0 = e
	if uint64(v) < 18444492273895866368 {
		goto ec
	}
	if v&4398046511104 != 0 {
		goto ed
	}
	eo = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = eo
	cs = int64(uint64(v)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cs
	sX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = sX
	qH = Fn1816(m, e)
	a = m.M
	if qH == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cs
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eo
	cI = eo
	lH = cs
ee:
	if lH != 4 {
		ep = cI
		goto aQ
	}
	if base.F64_lt(cI, float64(2.251799813685248e+15)) != 0 {
		b4 = 0
		goto ef
	}
	ep = base.F64_add(cI, float64(-2.251799813685248e+15))
aQ:
	b4 = base.I32_trunc_sat_f64_s(ep)
ef:
	jl = 0
	qK = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b4) < uint32(qK) {
		dX = jl
		goto aR
	}
	qL = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(qL) <= uint32(b4) {
		dX = jl
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, _consts[90]))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+int32(uint32(b4)>>3)&536870910))))
	dX = qN
aR:
	Fn451(m, dX)
	a = m.M
eg:
	m.G0 = e + 80
	W = y + 1
	X = z + 1
	aV = jg
	Y = dV
	Z = dW
	aW = jk
	aX = ji
	goto c
d4:
	qx = 0
	jc = *(*int32)(unsafe.Add(a, _consts[82]))
	if jc == qx {
		goto d7
	}
	qy = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = jc + -1
	jd = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (jd + 1) & 15
	je = jd << 4
	tp = *(*float64)(unsafe.Add(a, uint32(je)+uint32(_consts[84])))
	qz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[85])))
	Fn1773(m, tp, qz)
	a = m.M
	goto aP
d8:
	qA = *(*int32)(unsafe.Add(a, _consts[87]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+bj)))
	qC = *(*int32)(unsafe.Add(a, uint32(D+qB<<2)))
	jg = A
	dU = qC
	goto d9
eh:
	Fn1739(m, e+48, v)
	a = m.M
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	tq = *(*float64)(unsafe.Add(a, uint32(e)+48))
	cI = tq
	lH = s0
	goto ee
H:
	Fn1798(m, v)
	a = m.M
	goto eg
ed:
	Fn1739(m, e+64, v)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sZ
	qJ = Fn1816(m, e+16)
	a = m.M
	if qJ != 0 {
		goto eh
	}
	goto H
ec:
	lG = 1
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = lG
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lG
	qI = Fn1816(m, e+32)
	a = m.M
	if qI == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	ep = base.F64_reinterpret_i64(v)
	goto aQ
ei:
	qW = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = qW
I:
	jt = *(*int32)(unsafe.Add(a, _consts[78]))
	if jt < 1 {
		goto ej
	}
	qX = 0
	ju = jt + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = ju
	qY = *(*int32)(unsafe.Add(a, _consts[79]))
	jv = qY + ju<<3
	qZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Fn1772(m, qZ, q0)
	a = m.M
	goto I
dx:
	qT = 0
	jq = *(*int32)(unsafe.Add(a, _consts[82]))
	if jq == qT {
		goto ei
	}
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = jq + -1
	jr = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (jr + 1) & 15
	js = jr << 4
	tr = *(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[84])))
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[85])))
	Fn1773(m, tr, qV)
	a = m.M
	goto C
ek:
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1 < uint32(rj) {
		goto el
	}
	rk = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = b5
	bo = ri
	bp = rk
aS:
	rC = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if d2 == rC {
		goto aT
	}
	lK = *(*int64)(unsafe.Add(a, uint32(d2+-8)))
	jT = int32(1) << (uint(base.I32_wrap_i64(lK)) % 32)
	b9 = d2 - jT
	d3 = int32(int64(base.I32_wrap_i64(int64(uint64(lK)>>5))) + int64(jT))
	if 32768 < uint32(d3+4) {
		goto em
	}
	jU = 32 - base.I32_clz(d3+3)
	jV = jU & 65535 << 2
	rD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jU)&65535)%64))+-4))) = rD
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[73]))) = b9
en:
	jZ = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = jZ
	d4 = *(*int32)(unsafe.Add(a, _consts[91]))
	if d4 == jZ {
		goto aU
	}
	lL = *(*int64)(unsafe.Add(a, uint32(d4+-8)))
	j0 = int32(1) << (uint(base.I32_wrap_i64(lL)) % 32)
	ca = d4 - j0
	d5 = int32(int64(base.I32_wrap_i64(int64(uint64(lL)>>5))) + int64(j0))
	if 32768 < uint32(d5+4) {
		goto eo
	}
	j1 = 32 - base.I32_clz(d5+3)
	j2 = j1 & 65535 << 2
	rF = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j1)&65535)%64))+-4))) = rF
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[73]))) = ca
ep:
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = cb
	*(*int32)(unsafe.Add(a, _consts[95])) = cb
	*(*int32)(unsafe.Add(a, _consts[92])) = cb
	if bp == cb {
		goto aV
	}
	lM = *(*int64)(unsafe.Add(a, uint32(bp+-8)))
	j6 = int32(1) << (uint(base.I32_wrap_i64(lM)) % 32)
	cc = bp - j6
	d6 = int32(int64(base.I32_wrap_i64(int64(uint64(lM)>>5))) + int64(j6))
	if 32768 < uint32(d6+4) {
		goto eq
	}
	j7 = 32 - base.I32_clz(d6+3)
	j8 = j7 & 65535 << 2
	rH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j7)&65535)%64))+-4))) = rH
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[73]))) = cc
er:
	if bo == 0 {
		goto aW
	}
	lN = *(*int64)(unsafe.Add(a, uint32(bo+-8)))
	kc = int32(1) << (uint(base.I32_wrap_i64(lN)) % 32)
	cd = bo - kc
	d7 = int32(int64(base.I32_wrap_i64(int64(uint64(lN)>>5))) + int64(kc))
	if 32768 < uint32(d7+4) {
		goto es
	}
	kd = 32 - base.I32_clz(d7+3)
	ke = kd & 65535 << 2
	rJ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kd)&65535)%64))+-4))) = rJ
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[73]))) = cd
et:
	if aT == 0 {
		goto aX
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aT+-8)))
	ki = int32(1) << (uint(base.I32_wrap_i64(lO)) % 32)
	ce = aT - ki
	d8 = int32(int64(base.I32_wrap_i64(int64(uint64(lO)>>5))) + int64(ki))
	if 32768 < uint32(d8+4) {
		goto eu
	}
	kj = 32 - base.I32_clz(d8+3)
	kk = kj & 65535 << 2
	rL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kj)&65535)%64))+-4))) = rL
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[73]))) = ce
ev:
	if aU == 0 {
		goto aY
	}
	lP = *(*int64)(unsafe.Add(a, uint32(aU+-8)))
	ko = int32(1) << (uint(base.I32_wrap_i64(lP)) % 32)
	cf = aU - ko
	d9 = int32(int64(base.I32_wrap_i64(int64(uint64(lP)>>5))) + int64(ko))
	if 32768 < uint32(d9+4) {
		goto ew
	}
	kp = 32 - base.I32_clz(d9+3)
	kq = kp & 65535 << 2
	rN = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kp)&65535)%64))+-4))) = rN
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[73]))) = cf
ex:
	if bk == 0 {
		goto aZ
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(bk+-8)))
	ku = int32(1) << (uint(base.I32_wrap_i64(lQ)) % 32)
	cg = bk - ku
	ea = int32(int64(base.I32_wrap_i64(int64(uint64(lQ)>>5))) + int64(ku))
	if 32768 < uint32(ea+4) {
		goto ey
	}
	kv = 32 - base.I32_clz(ea+3)
	kw = kv & 65535 << 2
	rP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kv)&65535)%64))+-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[73]))) = cg
ez:
	if bl == 0 {
		goto a0
	}
	lR = *(*int64)(unsafe.Add(a, uint32(bl+-8)))
	kA = int32(1) << (uint(base.I32_wrap_i64(lR)) % 32)
	ch = bl - kA
	eb = int32(int64(base.I32_wrap_i64(int64(uint64(lR)>>5))) + int64(kA))
	if 32768 < uint32(eb+4) {
		goto eA
	}
	kB = 32 - base.I32_clz(eb+3)
	kC = kB & 65535 << 2
	rR = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kB)&65535)%64))+-4))) = rR
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[73]))) = ch
eB:
	if f == 0 {
		goto a1
	}
	lS = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	kG = int32(1) << (uint(base.I32_wrap_i64(lS)) % 32)
	ci = f - kG
	ec = int32(int64(base.I32_wrap_i64(int64(uint64(lS)>>5))) + int64(kG))
	if 32768 < uint32(ec+4) {
		goto eC
	}
	kH = 32 - base.I32_clz(ec+3)
	kI = kH & 65535 << 2
	rT = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kH)&65535)%64))+-4))) = rT
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[73]))) = ci
eD:
	rV = 0
	ed = *(*int32)(unsafe.Add(a, _consts[88]))
	if ed == rV {
		goto a2
	}
	lT = *(*int64)(unsafe.Add(a, uint32(ed+-8)))
	kM = int32(1) << (uint(base.I32_wrap_i64(lT)) % 32)
	cj = ed - kM
	ee = int32(int64(base.I32_wrap_i64(int64(uint64(lT)>>5))) + int64(kM))
	if 32768 < uint32(ee+4) {
		goto eE
	}
	kN = 32 - base.I32_clz(ee+3)
	kO = kN & 65535 << 2
	rW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kN)&65535)%64))+-4))) = rW
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[73]))) = cj
eF:
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = kS
	if g == kS {
		goto a3
	}
	lU = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	kT = int32(1) << (uint(base.I32_wrap_i64(lU)) % 32)
	ck = g - kT
	ef = int32(int64(base.I32_wrap_i64(int64(uint64(lU)>>5))) + int64(kT))
	if 32768 < uint32(ef+4) {
		goto eG
	}
	kU = 32 - base.I32_clz(ef+3)
	kV = kU & 65535 << 2
	rY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kU)&65535)%64))+-4))) = rY
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[73]))) = ck
eH:
	if i == 0 {
		goto a4
	}
	lV = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	kZ = int32(1) << (uint(base.I32_wrap_i64(lV)) % 32)
	cl = i - kZ
	eg = int32(int64(base.I32_wrap_i64(int64(uint64(lV)>>5))) + int64(kZ))
	if 32768 < uint32(eg+4) {
		goto eI
	}
	k0 = 32 - base.I32_clz(eg+3)
	k1 = k0 & 65535 << 2
	r0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k0)&65535)%64))+-4))) = r0
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[73]))) = cl
eJ:
	if s == 0 {
		goto a5
	}
	lW = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	k5 = int32(1) << (uint(base.I32_wrap_i64(lW)) % 32)
	cm = s - k5
	eh = int32(int64(base.I32_wrap_i64(int64(uint64(lW)>>5))) + int64(k5))
	if 32768 < uint32(eh+4) {
		goto eK
	}
	k6 = 32 - base.I32_clz(eh+3)
	k7 = k6 & 65535 << 2
	r2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k6)&65535)%64))+-4))) = r2
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[73]))) = cm
eL:
	if D == 0 {
		goto a6
	}
	lX = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	lb = int32(1) << (uint(base.I32_wrap_i64(lX)) % 32)
	cn = D - lb
	ei = int32(int64(base.I32_wrap_i64(int64(uint64(lX)>>5))) + int64(lb))
	if 32768 < uint32(ei+4) {
		goto eM
	}
	lc = 32 - base.I32_clz(ei+3)
	ld = lc & 65535 << 2
	r4 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lc)&65535)%64))+-4))) = r4
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[73]))) = cn
eN:
	base.MemoryCopy(m, int32(33800064), b+224, int32(512))
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	goto am
eO:
	q4 = Fn1817(m)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[81]))
	q6 = Fn1810(m, q5)
	a = m.M
	if q4|q6 == 0 {
		goto a7
	}
J:
	jz = *(*int32)(unsafe.Add(a, _consts[78]))
	if jz < 1 {
		goto eP
	}
	q7 = 0
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = jA
	q8 = *(*int32)(unsafe.Add(a, _consts[79]))
	jB = q8 + jA<<3
	q9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	ra = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	Fn1772(m, q9, ra)
	a = m.M
	goto J
ej:
	q1 = 0
	jw = *(*int32)(unsafe.Add(a, _consts[82]))
	if jw == q1 {
		goto eO
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = jw + -1
	jx = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (jx + 1) & 15
	jy = jx << 4
	ts = *(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[84])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[85])))
	Fn1773(m, ts, q3)
	a = m.M
	goto I
a7:
	rh = Fn455(m, f)
	a = m.M
	if rh != 0 {
		goto I
	}
	goto ek
eQ:
	re = Fn1817(m)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, _consts[81]))
	rg = Fn1810(m, rf)
	a = m.M
	if re|rg != 0 {
		goto J
	}
	goto a7
eP:
	rb = 0
	jC = *(*int32)(unsafe.Add(a, _consts[82]))
	if jC == rb {
		goto eQ
	}
	rc = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = jC + -1
	jD = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (jD + 1) & 15
	jE = jD << 4
	tt = *(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[84])))
	rd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[85])))
	Fn1773(m, tt, rd)
	a = m.M
	goto J
el:
	aY = 0
	dY = g + 4
	G = aY
	b6 = 8
	b7 = 1
	H = aY
	aa = aY
	ab = aY
	I = aY
	J = aY
eR:
	rl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if rl < -1 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(s+b7))))
	if rm != 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, _consts[64]))
	ae = *(*int64)(unsafe.Add(a, uint32(rn+b6)))
	if ae == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if 18444492273895866367 < uint64(ae) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
a8:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s2
	jG = b + 16
	cJ = *(*float64)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	if jH != 4 {
		me = cJ
		goto eT
	}
	if base.F64_lt(cJ, float64(2.251799813685248e+15)) != 0 {
		goto a9
	}
	me = base.F64_add(cJ, float64(-2.251799813685248e+15))
eT:
	jI = 1
	jJ = base.I32_trunc_sat_f64_s(me)
	if jJ < jI {
		goto a9
	}
	ro = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(jJ) < uint32(ro) {
		jK = jI
		goto eU
	}
a9:
	rp = Fn1796(m, cJ, jH)
	a = m.M
	jK = rp
eU:
	if jK == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if G != J {
		dZ = ab
		jM = J
		goto eV
	}
	jL = J<<1 + 64
	rq = Fn386(m, ab, jL<<2)
	a = m.M
	dZ = rq
	jM = jL
eV:
	*(*int32)(unsafe.Add(a, uint32(dZ+G<<2))) = b7
	rr = *(*int32)(unsafe.Add(a, _consts[64]))
	af = *(*int64)(unsafe.Add(a, uint32(rr+b6)))
	if 18444492273895866367 < uint64(af) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	eq = base.F64_reinterpret_i64(af)
ba:
	b8 = base.I32_trunc_sat_f64_s(eq)
eX:
	jO = 0
	rs = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b8) < uint32(rs) {
		d0 = jO
		goto bb
	}
	rt = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(rt) <= uint32(b8) {
		d0 = jO
		goto bb
	}
	ru = *(*int32)(unsafe.Add(a, _consts[90]))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ru+int32(uint32(b8)>>3)&536870910))))
	d0 = rv
bb:
	if H != I {
		d1 = aa
		jQ = I
		goto eY
	}
	jP = I<<1 + 64
	rw = Fn386(m, aa, jP<<2)
	a = m.M
	d1 = rw
	jQ = jP
eY:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(d1+H<<2))) = d0
	K = G + jR
	aZ = H + jR
	L = d1
	N = dZ
	bm = jQ
	bn = jM
k:
	jS = b7 + 1
	rx = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(jS) < uint32(rx) {
		dY = dY + 4
		G = K
		b6 = b6 + 8
		b7 = jS
		H = aZ
		aa = L
		ab = N
		I = bm
		J = bn
		goto eR
	}
	ry = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = K + b5
	if K == ry {
		bo = L
		bp = N
		goto aS
	}
	h = 3
	*(*int64)(unsafe.Add(a, _consts[97])) = h
	*(*int64)(unsafe.Add(a, _consts[98])) = h
	*(*float64)(unsafe.Add(a, _consts[99])) = md
	*(*int64)(unsafe.Add(a, _consts[100])) = h
	*(*int64)(unsafe.Add(a, _consts[101])) = h
	*(*int64)(unsafe.Add(a, _consts[102])) = h
	*(*int64)(unsafe.Add(a, _consts[103])) = h
	*(*int64)(unsafe.Add(a, _consts[104])) = h
	*(*int64)(unsafe.Add(a, _consts[105])) = h
	*(*int64)(unsafe.Add(a, _consts[106])) = h
	*(*int64)(unsafe.Add(a, _consts[107])) = h
	*(*int64)(unsafe.Add(a, _consts[108])) = h
	*(*int64)(unsafe.Add(a, _consts[109])) = h
	*(*int64)(unsafe.Add(a, _consts[69])) = h
	rz = 0
	*(*int64)(unsafe.Add(a, _consts[70])) = h
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, _consts[111])) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, _consts[112])) = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, _consts[113])) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, _consts[114])) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, _consts[115])) = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, _consts[116])) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, _consts[117])) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, _consts[118])) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(N)
	rA = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*float64)(unsafe.Add(a, _consts[119])) = base.F64_convert_i32_u(rA)
	rB = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*float64)(unsafe.Add(a, _consts[121])) = base.F64_convert_i32_u(rB)
	m.Host.Op(m, int32(15), int32(14))
	a = m.M
	bo = L
	bp = N
	goto aS
eS:
	if ae&4398046511104 != 0 {
		jF = b + 736
		*(*int64)(unsafe.Add(a, uint32(jF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto a8
eW:
	if af&4398046511104 == 0 {
		goto eZ
	}
	jN = b + 192
	*(*int64)(unsafe.Add(a, uint32(jN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	tu = *(*float64)(unsafe.Add(a, uint32(b)+192))
	cK = tu
	lJ = s3
e0:
	if lJ != 4 {
		eq = cK
		goto ba
	}
	if base.F64_lt(cK, float64(2.251799813685248e+15)) != 0 {
		b8 = 0
		goto eX
	}
	eq = base.F64_add(cK, float64(-2.251799813685248e+15))
	goto ba
eZ:
	lI = int64(uint64(af)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lI
	mf = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = mf
	cK = mf
	lJ = lI
	goto e0
aT:
	goto en
em:
	jW = 16
	jX = 32 - base.I32_clz(int32(uint32(d3+65543)>>(uint(jW)%32))+-1)
	jY = jX & 65535 << 2
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jX)&65535)%64))<<(uint(jW)%32)+-4))) = rE
	*(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[80]))) = b9
	goto aT
aU:
	goto ep
eo:
	j3 = 16
	j4 = 32 - base.I32_clz(int32(uint32(d5+65543)>>(uint(j3)%32))+-1)
	j5 = j4 & 65535 << 2
	rG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j4)&65535)%64))<<(uint(j3)%32)+-4))) = rG
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[80]))) = ca
	goto aU
aV:
	goto er
eq:
	j9 = 16
	ka = 32 - base.I32_clz(int32(uint32(d6+65543)>>(uint(j9)%32))+-1)
	kb = ka & 65535 << 2
	rI = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ka)&65535)%64))<<(uint(j9)%32)+-4))) = rI
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[80]))) = cc
	goto aV
aW:
	goto et
es:
	kf = 16
	kg = 32 - base.I32_clz(int32(uint32(d7+65543)>>(uint(kf)%32))+-1)
	kh = kg & 65535 << 2
	rK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kg)&65535)%64))<<(uint(kf)%32)+-4))) = rK
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[80]))) = cd
	goto aW
aX:
	goto ev
eu:
	kl = 16
	km = 32 - base.I32_clz(int32(uint32(d8+65543)>>(uint(kl)%32))+-1)
	kn = km & 65535 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(km)&65535)%64))<<(uint(kl)%32)+-4))) = rM
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[80]))) = ce
	goto aX
aY:
	goto ex
ew:
	kr = 16
	ks = 32 - base.I32_clz(int32(uint32(d9+65543)>>(uint(kr)%32))+-1)
	kt = ks & 65535 << 2
	rO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ks)&65535)%64))<<(uint(kr)%32)+-4))) = rO
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[80]))) = cf
	goto aY
aZ:
	goto ez
ey:
	kx = 16
	ky = 32 - base.I32_clz(int32(uint32(ea+65543)>>(uint(kx)%32))+-1)
	kz = ky & 65535 << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ky)&65535)%64))<<(uint(kx)%32)+-4))) = rQ
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[80]))) = cg
	goto aZ
a0:
	goto eB
eA:
	kD = 16
	kE = 32 - base.I32_clz(int32(uint32(eb+65543)>>(uint(kD)%32))+-1)
	kF = kE & 65535 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kE)&65535)%64))<<(uint(kD)%32)+-4))) = rS
	*(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[80]))) = ch
	goto a0
a1:
	goto eD
eC:
	kJ = 16
	kK = 32 - base.I32_clz(int32(uint32(ec+65543)>>(uint(kJ)%32))+-1)
	kL = kK & 65535 << 2
	rU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kK)&65535)%64))<<(uint(kJ)%32)+-4))) = rU
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[80]))) = ci
	goto a1
a2:
	goto eF
eE:
	kP = 16
	kQ = 32 - base.I32_clz(int32(uint32(ee+65543)>>(uint(kP)%32))+-1)
	kR = kQ & 65535 << 2
	rX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kQ)&65535)%64))<<(uint(kP)%32)+-4))) = rX
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[80]))) = cj
	goto a2
a3:
	goto eH
eG:
	kW = 16
	kX = 32 - base.I32_clz(int32(uint32(ef+65543)>>(uint(kW)%32))+-1)
	kY = kX & 65535 << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kX)&65535)%64))<<(uint(kW)%32)+-4))) = rZ
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[80]))) = ck
	goto a3
a4:
	goto eJ
eI:
	k2 = 16
	k3 = 32 - base.I32_clz(int32(uint32(eg+65543)>>(uint(k2)%32))+-1)
	k4 = k3 & 65535 << 2
	r1 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k3)&65535)%64))<<(uint(k2)%32)+-4))) = r1
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[80]))) = cl
	goto a4
a5:
	goto eL
eK:
	k8 = 16
	k9 = 32 - base.I32_clz(int32(uint32(eh+65543)>>(uint(k8)%32))+-1)
	la = k9 & 65535 << 2
	r3 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k9)&65535)%64))<<(uint(k8)%32)+-4))) = r3
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[80]))) = cm
	goto a5
a6:
	goto eN
eM:
	le = 16
	lf = 32 - base.I32_clz(int32(uint32(ei+65543)>>(uint(le)%32))+-1)
	lg = lf & 65535 << 2
	r5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lf)&65535)%64))<<(uint(le)%32)+-4))) = r5
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[80]))) = cn
	goto a6
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, aL, d2, d3, d4, d5, d6, d7, bH, bI, d8, d9, bJ, aM, ea, eb int64
	var bK, bL, aN, bM, aO, bN, bO, af, bP, bQ, bR, ec, ed, ee, bS, aP int64
	var ef, eg, bT, bU, aQ, bV, aR, bW, bX, ag, bY, bZ, b0, eh, b1, b2 int64
	var ei, ej, ek, el, b3, b4, b5, b6, b7, b8, b9, ca, em, en, cb, eo int64
	var ep, eq, er, es, cc, cd, et, eu, ev, ew, ce, o, cf, aS, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, cg, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, ch, eQ, eR, eS, eT, eU, ci, eV, eW, eX, eY, eZ, e0, e1 int64
	var aT, e2, e3, cj, ck, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, cl, aU, fh, fi, cm, cn, aV, co, aW, cp, cq, ah, cr, cs int64
	var ct, fj, fk, fl, cu, aX, fm, fn, cv, cw, aY, cx, aZ, cy, cz, ai int64
	var cA, cB, cC, fo, fp, fq, aj, fr, fs, cD, ft, fu, fv, fw, fx, p int64
	var cE, a0, cF, cG, q, cH, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, cI, cJ int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	var gc, gd, cK, ge, gf, gg, gh, gi, cL, cM, r, cN, cO, gj, gk, gl int64
	var gm, P, cP, gn, gp, gq, gr, gs, cQ, s, cR, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, cS, cT, cU, cV, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, b, j, ha, hb, hc, hd, he, hf, ak, al, am, Q, cW, hg, cX int32
	var cY, cZ, hh, v, R, hi, hj, hk, a1, hl, an, a2, w, hm, hn, ho int32
	var hp, hq, a3, hr, hs, ht, hu, c0, ao, a4, x, hv, hw, hx, hy, hz int32
	var y, S, hA, hB, hC, a5, hD, ap, a6, z, hE, hF, hG, hH, hI, a7 int32
	var hJ, hK, hL, hM, T, c1, aq, ar, c2, c3, U, hN, hO, hP, c4, hQ int32
	var hR, hS, c5, hT, hU, hV, hW, hX, V, A, hY, k, c6, c7, hZ, as int32
	var c8, h0, h1, h2, h3, h4, h5, h6, c9, a8, da, at, a9, h7, h8, h9 int32
	var db, dc, ia, dd, de, au, ib, ic, id, B, df, av, W, ba, ie, ig int32
	var ih, dg, bb, bc, ii, ij, ik, il, bd, im, in, io, ip, be, aw, ax int32
	var t, iq, dh, di, dj, ir, C, X, is, it, iu, bf, iv, ay, bg, D int32
	var iw, ix, iy, iz, iA, bh, iB, iC, iD, iE, dk, az, bi, E, iF, iG int32
	var iH, iI, iJ, F, Y, iK, iL, iM, bj, iN, aA, bk, G, iO, iP, iQ int32
	var iR, iS, bl, iT, iU, iV, iW, Z, dl, aB, aC, dm, dn, aa, bm, iX int32
	var iY, do, dp, bn, dq, iZ, i0, dr, i1, i2, H, ab, bo, i3, i4, e int32
	var i5, ac, I, i6, l, ds, dt, i7, aD, du, aE, dv, bp, aF, dw, dx int32
	var i8, i9, dy, dz, J, g, dA, bq, ja, jb, jc, jd, je, jf, jg, dB int32
	var jh, dC, dD, ji, jj, ad, dE, br, jk, jl, dF, jm, dG, jn, aG, jo int32
	var dH, jp, jq, jr, dI, bs, bt, dJ, bu, bv, aH, dK, dL, bw, aI, u int32
	var bx, K, by, h, dM, bz, js, jt, ju, bA, jv, jw, bB, jx, jy, bC int32
	var jz, jA, jB, bD, jC, aJ, jD, d, jE, dN, dO, L, i, dP, bE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, N, dQ, dR, aK, jP, jQ, f int32
	var jR int32
	var n, jS, jT, dS, dT, dU, jU, jV, jW, jX, jY, dV, dW, dX, bF, jZ float64
	var dY, j0, bG, dZ, d0, j1, j2, j3, j4, j5, ae, j6, j7, j8, O, j9 float64
	var d1, ka float64
	_, _, _, _, _, _, _, _, _, _, _, _ = hj, hr, hu, hB, hJ, hM, it, iB, iE, iL, iT, iW
	c = 0
	g9 = m.G0
	b = g9 - 1536
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_wrap_i64(aL)
	if j&-129 != 67 {
		goto S
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	ha = Fn615(m, l0, b)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	f = ha
b:
	m.G0 = b + 1536
	return f
m:
	Fn1758(m, 42, 37656)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if j != 1 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aL
	if aL != 1 {
		goto U
	}
	dS = n
	dT = n
V:
	dU = base.F64_sub(dT, dS)
	if base.F64_eq(dU, dU) != 0 {
		goto W
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bH
	bI = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	he = Fn614(m, l0, b+16)
	a = m.M
	hf = m.ExcPending
	if hf == 0 {
		f = he
		goto b
	}
a:
	return 0
T:
	switch j + -2 {
	case 0:
		goto X
	default:
	case 5:
		goto Y
	}
C:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b9
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ca
	jU = *(*float64)(unsafe.Add(a, uint32(l1)))
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = em
	V = b + 1136
	A = b + 1120
	hY = m.G0
	k = hY - 32
	m.G0 = k
	cb = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if cb != 1 {
		goto Z
	}
	eo = *(*int64)(unsafe.Add(a, uint32(A)+8))
	jV = *(*float64)(unsafe.Add(a, uint32(V)))
	jW = *(*float64)(unsafe.Add(a, uint32(A)))
	as = base.B2i32(eo == 1) & base.F64_eq(jV, jW)
n:
	m.G0 = k + 32
	if hX != 7 {
		goto g
	}
	if as != 0 {
		goto g
	}
	c8 = base.I32_trunc_sat_f64_u(jU)
	if c8 == 0 {
		goto g
	}
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+c8)+4)))
	if h2&4 == h0 {
		goto g
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cc
	cd = 4675406015791890432
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cd
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cc
	Fn807(m, b+1472, b+1104, b+1088, -1663660735)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ew
	h4 = Fn614(m, l0, b+1072)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	f = h4
	goto b
U:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	Fn489(m, b+1520, b+96)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn489(m, b+1504, b+80)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	jT = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	dS = jT
	dT = jS
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = ak + l0
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(al)))
	cW = Q + 25
	hg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if cW <= hg {
		U = l0
		goto o
	}
	cX = cW << 1
	cY = cX << (uint(am) % 32)
	cZ = int32(int64(cY) + int64(int32(12)))
	if uint32(cZ) < 8193 {
		goto aa
	}
	hh = m.G0
	v = hh - 32
	m.G0 = v
	R = cZ
D:
	hi = *(*int32)(unsafe.Add(a, _consts[6]))
	if hi != 0 {
		goto ab
	}
	Fn1762(m)
	a = m.M
	goto D
o:
	if am == 0 {
		goto ac
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b1
	b2 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	Fn703(m, b+1472, b+64, b+48)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	hO = Fn614(m, U, b+32)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	f = hO
	goto b
h:
	c1 = 2147483647
	if uint32(T) < uint32(c1) {
		goto ad
	}
	aq = c1
ae:
	ar = ak + aq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	c2 = Q << (uint(am&31) % 32)
	if c2 == 0 {
		U = aq
		goto o
	}
	c3 = 12
	base.MemoryCopy(m, ar+c3, al+c3, c2)
	U = aq
	goto o
aa:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(cY)+int64(int32(19))))>>3))+uint32(_consts[122]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<1)+uint32(_consts[2]))))
	a4 = c0 * 12
	x = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	hv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	if uint32(hv) <= uint32(x) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3]))) = x + ao
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[5]))
	hy = 254
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(x)>>4)))) = uint8(hy)
	if ao == hw {
		T = x
		goto h
	}
	base.MemoryFill(m, ak+x, int32(0), ao)
	T = x
	goto h
ag:
	T = a3
	goto h
ah:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = hs
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	ec = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(ec) >> 20)
	ht = *(*int32)(unsafe.Add(a, _consts[124]))
	hu = Fn1732(m, ht, 33561946, v)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = v + 32
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = w + an
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
	ho = -2
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(w)>>4)))) = uint8(ho)
	if an == 0 {
		a3 = w
		goto p
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hq+w, hp, an)
	a3 = w
	goto p
ab:
	hj = 0
	d8 = *(*int64)(unsafe.Add(a, _consts[125]))
	d9 = *(*int64)(unsafe.Add(a, _consts[126]))
	bJ = d8 + d9
	aM = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	ea = *(*int64)(unsafe.Add(a, _consts[128]))
	if ea < 51 {
		aO = aM
		goto aj
	}
	eb = *(*int64)(unsafe.Add(a, _consts[129]))
	bK = eb << 1
	bL = 134217728
	if bK < bL {
		goto ak
	}
	aN = bL
al:
	if aM < aN {
		goto am
	}
	bM = aM
an:
	aO = bM
aj:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bO) < uint64(bN) {
		goto ao
	}
	af = 0
ap:
	bP = 1048576
	if uint64(bP) < uint64(af) {
		goto aq
	}
	bQ = bP
ar:
	if uint64(af) < uint64(aO) {
		goto as
	}
	bR = aO
at:
	if bJ < bR {
		goto au
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, bJ)
	a = m.M
au:
	if uint32(R) < 8193 {
		goto av
	}
	hk = Fn1782(m, R, 0)
	a = m.M
	a3 = hk
	goto p
ak:
	aN = bK
	goto al
am:
	bM = aN
	goto an
ao:
	af = int64(uint64(bN-bO) >> 2)
	goto ap
aq:
	bQ = af
	goto ar
as:
	bR = bQ
	goto at
av:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[122]))))
	hl = Fn1780(m, a1)
	a = m.M
	if hl == 0 {
		goto ah
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[2]))))
	a2 = a1 * 12
	w = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	hm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if uint32(hm) <= uint32(w) {
		R = an
		goto D
	}
	goto ai
af:
	hz = m.G0
	y = hz - 32
	m.G0 = y
	S = ao
E:
	hA = *(*int32)(unsafe.Add(a, _consts[6]))
	if hA != 0 {
		goto aw
	}
	Fn1762(m)
	a = m.M
	goto E
ax:
	T = a7
	goto h
ay:
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = hK
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	eh = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(eh) >> 20)
	hL = *(*int32)(unsafe.Add(a, _consts[124]))
	hM = Fn1732(m, hL, 33561946, y)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = y + 32
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = z + ap
	hF = *(*int32)(unsafe.Add(a, _consts[5]))
	hG = -2
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(z)>>4)))) = uint8(hG)
	if ap == 0 {
		a7 = z
		goto q
	}
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hI+z, hH, ap)
	a7 = z
	goto q
aw:
	hB = 0
	ed = *(*int64)(unsafe.Add(a, _consts[125]))
	ee = *(*int64)(unsafe.Add(a, _consts[126]))
	bS = ed + ee
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	ef = *(*int64)(unsafe.Add(a, _consts[128]))
	if ef < 51 {
		aR = aP
		goto aA
	}
	eg = *(*int64)(unsafe.Add(a, _consts[129]))
	bT = eg << 1
	bU = 134217728
	if bT < bU {
		goto aB
	}
	aQ = bU
aC:
	if aP < aQ {
		goto aD
	}
	bV = aP
aE:
	aR = bV
aA:
	bW = 134217728
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bX) < uint64(bW) {
		goto aF
	}
	ag = 0
aG:
	bY = 1048576
	if uint64(bY) < uint64(ag) {
		goto aH
	}
	bZ = bY
aI:
	if uint64(ag) < uint64(aR) {
		goto aJ
	}
	b0 = aR
aK:
	if bS < b0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, bS)
	a = m.M
aL:
	if uint32(S) < 8193 {
		goto aM
	}
	hC = Fn1782(m, S, 0)
	a = m.M
	a7 = hC
	goto q
aB:
	aQ = bT
	goto aC
aD:
	bV = aQ
	goto aE
aF:
	ag = int64(uint64(bW-bX) >> 2)
	goto aG
aH:
	bZ = ag
	goto aI
aJ:
	b0 = bZ
	goto aK
aM:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[122]))))
	hD = Fn1780(m, a5)
	a = m.M
	if hD == 0 {
		goto ay
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[2]))))
	a6 = a5 * 12
	z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	hE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(hE) <= uint32(z) {
		S = ap
		goto E
	}
	goto az
ad:
	aq = T
	goto ae
ac:
	c4 = ak + U
	hQ = Fn1854(m, c4+Q+12, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4))) = hQ + Q
	f = U
	goto b
X:
	c5 = base.I32_trunc_sat_f64_u(n)
	if c5 != 1 {
		goto aN
	}
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b5
	b6 = 4657953467724201984
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b5
	hT = Fn614(m, l0, b+1168)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	f = hT
	goto b
Y:
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto C
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b3
	b4 = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b3
	hR = Fn614(m, l0, b+1152)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	f = hR
	goto b
aN:
	if c5 != 0 {
		goto C
	}
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b7
	b8 = 4657971059910246400
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b7
	hV = Fn614(m, l0, b+1184)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	f = hV
	goto b
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c7 = base.I32_wrap_i64(cb)
	if c7&-129 != 67 {
		goto aO
	}
	if c6&-129 == 67 {
		ep = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = eq
		er = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k))) = er
		es = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = es
		hZ = Fn1850(m, k+16, k)
		a = m.M
		as = hZ
		goto n
	}
aO:
	if c7 != c6 {
		as = 0
		goto n
	}
	jX = *(*float64)(unsafe.Add(a, uint32(V)))
	jY = *(*float64)(unsafe.Add(a, uint32(A)))
	as = base.B2i32(base.I32_trunc_sat_f64_u(jX) == base.I32_trunc_sat_f64_u(jY))
	goto n
g:
	dV = *(*float64)(unsafe.Add(a, uint32(l6)))
	if l4&(l4+-1) != 0 {
		goto F
	}
	if l4 < 1 {
		goto F
	}
	h6 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = c9 + base.I32_trunc_sat_f64_u(dV)
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	da = base.I32_wrap_i64(ce)
	at = h6
	a9 = c9
aP:
	h7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(h7) <= uint32(at) {
		goto r
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(h8) <= uint32(at) {
		goto r
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	o = *(*int64)(unsafe.Add(a, uint32(a9+h9)))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = o
s:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aS
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ex
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if aS != 1 {
		goto aR
	}
	if ce != 1 {
		goto i
	}
	if base.F64_eq(dX, dW) != 0 {
		goto m
	}
i:
	dd = at + 1
	if l4 != dd {
		at = dd
		a9 = a9 + 8
		goto aP
	}
F:
	bF = base.F64_convert_i32_s(l4)
	if -1 < l4 {
		au = l4
		goto aS
	}
	if base.F64_gt(bF, float64(0)) != 0 {
		goto aT
	}
	de = 0
aU:
	au = de
aS:
	if 2147483646 < uint32(au) {
		goto G
	}
	if base.F64_ne(bF, base.F64_convert_i32_u(au)) != 0 {
		goto G
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eD
	Fn1834(m, base.I32_trunc_sat_f64_u(dV), au, b+976)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eF
aV:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eM
	Fn737(m, b+1520, b+960)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_eq(jZ, float64(0)) != 0 {
		goto aW
	}
	id = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	df = 91
	av = Fn1044(m, l0, 1)
	a = m.M
	W = B + av
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	ie = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if ie == id {
		goto aX
	}
	*(*uint16)(unsafe.Add(a, uint32(W+ba<<1)+12)) = uint16(df)
aY:
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
	ig = *(*int32)(unsafe.Add(a, uint32(B+av)))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eO
	Fn790(m, b+1520, b+336)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_gt(dY, float64(0)) == 0 {
		dq = av
		goto H
	}
	dg = l4 + 1
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	j0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = 0
	bG = float64(0)
	bc = av
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bG
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ch
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	Fn792(m, b+1456, b+320, b+304)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bG
	eV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e1
	Fn518(m, b+1520, b+288, b+272, b+256, b+240)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if eP != 0 {
		goto a0
	}
	if base.I32_trunc_sat_f64_u(j0) == 0 {
		bd = bc
		goto a1
	}
a0:
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e3
	ik = Fn1049(m, bc, dg, b+224)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	bd = ik
a1:
	if base.I32_wrap_i64(aT) != 0 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(dZ) != 0 {
		goto I
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cj
	ck = 4657935875538157568
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	im = Fn614(m, bd, b+128)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	be = im
a2:
	aw = B + be
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aw)))
	iq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if t < iq {
		aa = be
		goto t
	}
	dh = t<<1 + 2
	di = dh << (uint(ax) % 32)
	dj = int32(int64(di) + int64(int32(12)))
	if uint32(dj) < 8193 {
		goto a3
	}
	ir = m.G0
	C = ir - 32
	m.G0 = C
	X = dj
J:
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	if is != 0 {
		goto a4
	}
	Fn1762(m)
	a = m.M
	goto J
r:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cf
	goto s
aQ:
	if o&4398046511104 != 0 {
		db = b + 1520
		*(*int64)(unsafe.Add(a, uint32(db)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(db))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
aR:
	dc = base.I32_wrap_i64(aS)
	if dc&-129 != 67 {
		goto a5
	}
	if da&-129 == 67 {
		goto a6
	}
a5:
	if dc != da {
		goto i
	}
	if base.I32_trunc_sat_f64_u(dX) != base.I32_trunc_sat_f64_u(dW) {
		goto i
	}
	goto m
a6:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eB
	ia = Fn1850(m, b+1056, b+1040)
	a = m.M
	if ia != 0 {
		goto m
	}
	goto i
aT:
	de = -1
	goto aU
G:
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eK
	Fn794(m, b+1472, b+1024, b+1008, b+992)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto aV
aW:
	dr = 123
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn1044(m, l0, 1)
	a = m.M
	ab = i2 + H
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if i3 == i1 {
		goto a7
	}
	*(*uint16)(unsafe.Add(a, uint32(ab+bo<<1)+12)) = uint16(dr)
a8:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo + 1
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aj
	i4 = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i5 = *(*int32)(unsafe.Add(a, uint32(H+e)))
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aj
	ac = b + 944
	I = b + 928
	i6 = m.G0
	l = i6 - 32
	m.G0 = l
	cD = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if cD != 1 {
		goto a9
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I)+8))
	j1 = *(*float64)(unsafe.Add(a, uint32(ac)))
	j2 = *(*float64)(unsafe.Add(a, uint32(I)))
	aD = base.B2i32(ft == 1) & base.F64_eq(j1, j2)
u:
	m.G0 = l + 32
	if aD != 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 72
	j5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	du = base.I32_trunc_sat_f64_u(j5)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(du)
	aE = e + du
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dv < 1 {
		aK = H
		goto v
	}
	bp = e
	aF = 0
	dw = dv
	dx = H
bb:
	if uint32(dw) <= uint32(aF) {
		goto w
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(i8) <= uint32(aF) {
		goto w
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bp+i9)))
	if p == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(p) {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p
x:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a0
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a0
	if base.I32_wrap_i64(a0) != 1 {
		goto bd
	}
	switch j + -67 {
	case 0:
		goto K
	case 1, 2, 3, 4:
		goto be
	case 5:
		goto bf
	default:
	}
	if j == 195 {
		goto K
	}
be:
	fG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fJ
	Fn789(m, b+1520, b+496, b+480)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fL
y:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cJ
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gb
	dB = Fn1045(m, dx, b+464, b+448, b+432, b+416, b+400, l4+1, b+384, b+368)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	dC = aF + 1
	dD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dC < dD {
		bp = bp + 8
		aF = dC
		dw = dD
		dx = dB
		goto bb
	}
	aK = dB
v:
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g8
	jP = Fn1047(m, aK, i5, 125, l4, b+352)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	f = jP
	goto b
aX:
	*(*uint8)(unsafe.Add(a, uint32(W+ba)+12)) = uint8(df)
	goto aY
H:
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	iZ = Fn1047(m, dq, ig, 93, l4, b+112)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	f = iZ
	goto b
bg:
	dq = aa
	goto H
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aT
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e4
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fe
	io = Fn519(m, bd, b+208, b+192, b+176, dg, b+160, b+144)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	be = io
	goto a2
t:
	bm = B + aa
	if ax == 0 {
		goto bh
	}
	iX = 44
	*(*uint16)(unsafe.Add(a, uint32(bm+t<<1)+12)) = uint16(iX)
bi:
	do = 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = t + do
	dp = bb + do
	if dp < bb {
		goto bj
	}
	bn = dp
bk:
	d0 = base.F64_convert_i32_s(bn)
	if base.F64_gt(dY, d0) != 0 {
		bb = bn
		bG = d0
		bc = aa
		goto aZ
	}
	goto bg
j:
	dl = 2147483647
	if uint32(Z) < uint32(dl) {
		goto bl
	}
	aB = dl
bm:
	aC = B + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	dm = t << (uint(ax&31) % 32)
	if dm == 0 {
		aa = aB
		goto t
	}
	dn = 12
	base.MemoryCopy(m, aC+dn, aw+dn, dm)
	aa = aB
	goto t
a3:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(di)+int64(int32(19))))>>3))+uint32(_consts[122]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[2]))))
	bi = dk * 12
	E = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	iF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[4])))
	if uint32(iF) <= uint32(E) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3]))) = E + az
	iG = 0
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	iI = 254
	*(*uint8)(unsafe.Add(a, uint32(iH+int32(uint32(E)>>4)))) = uint8(iI)
	if az == iG {
		Z = E
		goto j
	}
	base.MemoryFill(m, B+E, int32(0), az)
	Z = E
	goto j
bo:
	Z = bh
	goto j
bp:
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = iC
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	fj = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(fj) >> 20)
	iD = *(*int32)(unsafe.Add(a, _consts[124]))
	iE = Fn1732(m, iD, 33561946, C)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = C + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))) = D + ay
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	iy = -2
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(D)>>4)))) = uint8(iy)
	if ay == 0 {
		bh = D
		goto z
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iA+D, iz, ay)
	bh = D
	goto z
a4:
	it = 0
	ff = *(*int64)(unsafe.Add(a, _consts[125]))
	fg = *(*int64)(unsafe.Add(a, _consts[126]))
	cl = ff + fg
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	fh = *(*int64)(unsafe.Add(a, _consts[128]))
	if fh < 51 {
		aW = aU
		goto br
	}
	fi = *(*int64)(unsafe.Add(a, _consts[129]))
	cm = fi << 1
	cn = 134217728
	if cm < cn {
		goto bs
	}
	aV = cn
bt:
	if aU < aV {
		goto bu
	}
	co = aU
bv:
	aW = co
br:
	cp = 134217728
	cq = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(cq) < uint64(cp) {
		goto bw
	}
	ah = 0
bx:
	cr = 1048576
	if uint64(cr) < uint64(ah) {
		goto by
	}
	cs = cr
bz:
	if uint64(ah) < uint64(aW) {
		goto bA
	}
	ct = aW
bB:
	if cl < ct {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, cl)
	a = m.M
bC:
	if uint32(X) < 8193 {
		goto bD
	}
	iu = Fn1782(m, X, 0)
	a = m.M
	bh = iu
	goto z
bs:
	aV = cm
	goto bt
bu:
	co = aV
	goto bv
bw:
	ah = int64(uint64(cp-cq) >> 2)
	goto bx
by:
	cs = ah
	goto bz
bA:
	ct = cs
	goto bB
bD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[122]))))
	iv = Fn1780(m, bf)
	a = m.M
	if iv == 0 {
		goto bp
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[2]))))
	bg = bf * 12
	D = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	iw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	if uint32(iw) <= uint32(D) {
		X = ay
		goto J
	}
	goto bq
bn:
	iJ = m.G0
	F = iJ - 32
	m.G0 = F
	Y = az
L:
	iK = *(*int32)(unsafe.Add(a, _consts[6]))
	if iK != 0 {
		goto bE
	}
	Fn1762(m)
	a = m.M
	goto L
bF:
	Z = bl
	goto j
bG:
	iT = 0
	iU = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(F+16))) = iU
	*(*int32)(unsafe.Add(a, uint32(F))) = Y
	fo = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = int64(uint64(fo) >> 20)
	iV = *(*int32)(unsafe.Add(a, _consts[124]))
	iW = Fn1732(m, iV, 33561946, F)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = F + 32
	goto bF
bH:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3]))) = G + aA
	iP = *(*int32)(unsafe.Add(a, _consts[5]))
	iQ = -2
	*(*uint8)(unsafe.Add(a, uint32(iP+int32(uint32(G)>>4)))) = uint8(iQ)
	if aA == 0 {
		bl = G
		goto A
	}
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iS+G, iR, aA)
	bl = G
	goto A
bE:
	iL = 0
	fk = *(*int64)(unsafe.Add(a, _consts[125]))
	fl = *(*int64)(unsafe.Add(a, _consts[126]))
	cu = fk + fl
	aX = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	fm = *(*int64)(unsafe.Add(a, _consts[128]))
	if fm < 51 {
		aZ = aX
		goto bI
	}
	fn = *(*int64)(unsafe.Add(a, _consts[129]))
	cv = fn << 1
	cw = 134217728
	if cv < cw {
		goto bJ
	}
	aY = cw
bK:
	if aX < aY {
		goto bL
	}
	cx = aX
bM:
	aZ = cx
bI:
	cy = 134217728
	cz = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(cz) < uint64(cy) {
		goto bN
	}
	ai = 0
bO:
	cA = 1048576
	if uint64(cA) < uint64(ai) {
		goto bP
	}
	cB = cA
bQ:
	if uint64(ai) < uint64(aZ) {
		goto bR
	}
	cC = aZ
bS:
	if cu < cC {
		goto bT
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, cu)
	a = m.M
bT:
	if uint32(Y) < 8193 {
		goto bU
	}
	iM = Fn1782(m, Y, 0)
	a = m.M
	bl = iM
	goto A
bJ:
	aY = cv
	goto bK
bL:
	cx = aY
	goto bM
bN:
	ai = int64(uint64(cy-cz) >> 2)
	goto bO
bP:
	cB = ai
	goto bQ
bR:
	cC = cB
	goto bS
bU:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[122]))))
	iN = Fn1780(m, bj)
	a = m.M
	if iN == 0 {
		goto bG
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[2]))))
	bk = bj * 12
	G = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	iO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	if uint32(iO) <= uint32(G) {
		Y = aA
		goto L
	}
	goto bH
bl:
	aB = Z
	goto bm
bh:
	iY = 44
	*(*uint8)(unsafe.Add(a, uint32(bm+t)+12)) = uint8(iY)
	goto bi
bj:
	bn = 2147483647
	goto bk
a7:
	*(*uint8)(unsafe.Add(a, uint32(ab+bo)+12)) = uint8(dr)
	goto a8
ba:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gd
	ji = Fn826(m, b+912)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cK
	ge = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ge
	if base.I32_wrap_i64(cK) != 7 {
		aG = i4
		goto B
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ad = base.I32_trunc_sat_f64_u(j6)
	dE = e + ad
	br = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+6)))
	if br == 0 {
		aG = ad
		goto B
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gg
	jk = Fn826(m, b+896)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if jk != 0 {
		aG = ad
		goto B
	}
	dF = 0
	jm = *(*int32)(unsafe.Add(a, _consts[58]))
	dG = e + jm + br*24
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+22)))
	if jn == dF {
		goto bV
	}
	aG = ad
B:
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gi
	Fn846(m, b+1456, b+880)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	dH = base.I32_trunc_sat_f64_u(j7)
	jp = *(*int32)(unsafe.Add(a, uint32(e+dH)))
	dI = 0
	bs = aG
	bt = jp
	dJ = dH
	bu = 65536
bW:
	if bt == 0 {
		aK = H
		goto v
	}
	bv = base.I32_trunc_sat_f64_u(n)
	aH = 0
	dK = 1
	dL = e + bv
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = 8
	aI = dI
	u = aH
	bx = aH
	K = H
	by = aH
bX:
	if bu != 65536 {
		goto bY
	}
	h = b + 1440
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = dM + dJ
	js = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(js) <= uint32(u) {
		goto bZ
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(u) < uint32(jt) {
		goto b0
	}
bZ:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(h))) = cM
c:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bB == 5 {
		N = K
		goto k
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if ji == 0 {
		goto b1
	}
	if cL == 0 {
		goto M
	}
	if base.B2i32(cL != 7)|base.B2i32(base.I32_trunc_sat_f64_u(j8) != aH)^dK != 0 {
		goto M
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gm
	Fn821(m, b+1520, b+864, b+848)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_eq(j9, float64(0)) != 0 {
		N = K
		goto k
	}
b1:
	if base.B2i32(j != 7)|base.B2i32(bs != bv) != 0 {
		goto d
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(e+bs)+6)))
	if bu != jy {
		goto d
	}
	bC = e + aI
	jz = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if jz != base.I32_trunc_sat_f64_u(O) {
		goto d
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bC+9))))
	if bB != jA {
		goto d
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bC+8))))
	if jB&1 != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+6)))
	if jC != 0 {
		goto b2
	}
	aJ = b + 1520
	jD = m.G0
	d = jD - 48
	m.G0 = d
	jE = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = jE + (by + bD)
	d1 = *(*float64)(unsafe.Add(a, uint32(dN)+8))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+17)))
	if P != 58 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = d1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = P
	cP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cP
	*(*int64)(unsafe.Add(a, uint32(d))) = cP
	Fn1847(m, d+32, d)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = gp
b4:
	m.G0 = d + 48
b5:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gs
b6:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cV
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cV
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	jN = Fn1045(m, K, b+704, b+688, b+672, b+656, b+640, l4+dK, b+624, b+608)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	N = jN
k:
	dQ = 8
	dR = u + 1
	if bt != dR {
		bw = bw + dQ
		aI = aI + 12
		u = dR
		bx = bx + dQ
		K = N
		by = by + 20
		goto bX
	}
	aK = N
	goto v
a9:
	ds = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dt = base.I32_wrap_i64(cD)
	if dt&-129 != 67 {
		goto b7
	}
	if ds&-129 == 67 {
		fu = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(l))) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = fx
		i7 = Fn1850(m, l+16, l)
		a = m.M
		aD = i7
		goto u
	}
b7:
	if dt != ds {
		aD = 0
		goto u
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(ac)))
	j4 = *(*float64)(unsafe.Add(a, uint32(I)))
	aD = base.B2i32(base.I32_trunc_sat_f64_u(j3) == base.I32_trunc_sat_f64_u(j4))
	goto u
w:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cE
	goto x
bc:
	if p&4398046511104 != 0 {
		dy = b + 1520
		*(*int64)(unsafe.Add(a, uint32(dy)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto x
K:
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	Fn584(m, b+1408, b+560, b+544)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto y
bd:
	fM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fP
	Fn789(m, b+1520, b+592, b+576)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fR
	goto y
bf:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto N
	}
	J = base.I32_trunc_sat_f64_u(ae)
b8:
	if 2147483646 < uint32(J) {
		goto O
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(J)) != 0 {
		goto O
	}
	g = b + 1392
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = dA + base.I32_trunc_sat_f64_u(n)
	ja = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(ja) <= uint32(J) {
		goto b9
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(J) < uint32(jb) {
		goto ca
	}
b9:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(g))) = cG
e:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fF
	goto y
N:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto cb
	}
	dz = 0
cc:
	J = dz
	goto b8
cb:
	dz = -1
	goto cc
O:
	fy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fB
	Fn789(m, b+1520, b+528, b+512)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fD
	goto e
ca:
	jc = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	q = *(*int64)(unsafe.Add(a, uint32(dA+jc+J<<3)))
	if q == 0 {
		cH = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cH
		*(*int64)(unsafe.Add(a, uint32(g))) = cH
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn1739(m, g, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
bV:
	jq = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	dI = jq + 8
	bs = ad
	bt = jr
	dJ = dF
	bu = br
	goto bW
bY:
	bA = e + aI
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bA+8))))
	if jv&4 == 0 {
		N = K
		goto k
	}
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(bA+9))))
	if cO == 5 {
		N = K
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cO
	jw = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(jw)
	goto c
b0:
	ju = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	r = *(*int64)(unsafe.Add(a, uint32(dM+ju+u<<3)))
	if r == 0 {
		cN = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cN
		*(*int64)(unsafe.Add(a, uint32(h))) = cN
		goto c
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = r
		goto c
	}
	if r&4398046511104 != 0 {
		Fn1739(m, h, r)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
l:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cS
	goto b6
P:
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gQ
	Fn584(m, b+1392, b+800, b+784)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto l
M:
	Fn1758(m, 42, 37704)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if bB != 1 {
		goto cd
	}
	switch j + -67 {
	case 0:
		goto P
	case 1, 2, 3, 4:
		goto ce
	case 5:
		goto cf
	default:
	}
	if j == 195 {
		goto P
	}
ce:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gE
	Fn789(m, b+1520, b+736, b+720)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gG
	goto l
b2:
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(e+(u+bD+bx&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gq
	ka = *(*float64)(unsafe.Add(a, uint32(e+(bD+(bw+u&-8)))))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ka
	goto b5
b3:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(aJ))) = d1
	goto b4
cd:
	gH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gK
	Fn789(m, b+1520, b+832, b+816)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gM
	goto l
cf:
	if base.F64_gt(O, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	L = base.I32_trunc_sat_f64_u(O)
cg:
	if 2147483646 < uint32(L) {
		goto R
	}
	if base.F64_ne(O, base.F64_convert_i32_u(L)) != 0 {
		goto R
	}
	i = b + 1376
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = dP + bv
	jF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(jF) <= uint32(L) {
		goto ch
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if uint32(L) < uint32(jG) {
		goto ci
	}
ch:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(i))) = cQ
f:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gA
	goto l
Q:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cj
	}
	dO = 0
ck:
	L = dO
	goto cg
cj:
	dO = -1
	goto ck
R:
	gt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gw
	Fn789(m, b+1520, b+768, b+752)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gy
	goto f
ci:
	jH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	s = *(*int64)(unsafe.Add(a, uint32(dP+jH+L<<3)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cR
		*(*int64)(unsafe.Add(a, uint32(i))) = cR
		goto f
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(i))) = s
		goto f
	}
	if s&4398046511104 != 0 {
		Fn1739(m, i, s)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto f
}
func Fn659(m *base.Module) int32 {
	b := m.M
	var cx, a, g, cy, h, i, j, e, d, cz, cA, cB, c, f, k, l int32
	var n, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, o int32
	var p, q, r, s, t, do, u, v, w, x, dp, dq, y, z, A, B int64
	var dr, ds, C, D, E, F, dt, du, G, H, I, J, dv, dw, K, L int64
	var N, O, dx, dy, P, Q, R, S, dz, dA, T, U, V, W, dB, dC int64
	var X, Y, Z, aa, dD, dE, ab, ac, ad, ae, dF, dG, af, ag, ah, ai int64
	var dH, dI, aj, ak, al, am, dJ, dK, an, ao, ap, aq, dL, dM, ar, as int64
	var at, au, dN, dO, av, aw, ax, ay, dP, dQ, az, aA, aB, aC, dR, dS int64
	var aD, aE, aF, aG, dT, dU, aH, aI, aJ, aK, dV, dW, aL, aM, aN, aO int64
	var dX, dY, aP, aQ, aR, aS, dZ, d0, aT, aU, aV, aW, d1, d2, aX, aY int64
	var aZ, a0, d3, d4, a1, a2, a3, a4, d5, d6, a5, a6, a7, a8, d7, d8 int64
	var a9, ba, bb, bc, d9, ea, bd, be, bf, bg, eb, ec, bh, bi, bj, bk int64
	var ed, ee, bl, bm, bn, bo, ef, eg, bp, bq, br, bs, eh, ei, bt, bu int64
	var bv, bw, ej, ek, bx, by, bz, bA, el, em, bB, bC, bD, bE, en, eo int64
	var bF, bG, bH, bI, ep, eq, bJ, bK, bL, bM, er, es, bN, bO, bP, bQ int64
	var et, eu, bR, bS, bT, bU, ev, ew, bV, bW, bX, bY, ex, ey, bZ, b0 int64
	var b1, b2, ez, eA, b3, b4, b5, b6, eB, eC, b7, b8, b9, ca, eD, eE int64
	var cb, cc, cd, ce, eF, eG, cf, cg, ch, ci, eH, eI, cj, ck, cl, cm int64
	var eJ, eK, cn, co, cp, cq, eL, eM, cr, cs, ct, cu, eN, eO, cv, cw int64
	var eP, eQ, eR, eS int64
	cx = m.G0
	a = cx - 3696
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[130]))
	if g != 0 {
		o = g
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[131])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[2]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3])))
	cz = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	if uint32(cz) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[3]))) = d + j
	cA = *(*int32)(unsafe.Add(b, _consts[5]))
	*(*uint8)(unsafe.Add(b, uint32(cA+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = cy + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	cC = 0
	*(*int32)(unsafe.Add(b, _consts[130])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	p = 4673927172652531712
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = p
	q = 4613303445314885481
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = t
	do = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	Fn646(m, a+3632, a+2192, a+2176, a+2160, cC)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	u = 4673929371675787264
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = v
	w = 4612367379483415830
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = x
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dq
	Fn646(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	y = 4673931570699042816
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = z
	A = 4604418534313441775
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ds
	Fn646(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	C = 4673933769722298368
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = D
	E = 4601495173785380110
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	Fn646(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	G = 4673938167768809472
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = H
	I = 4609176140021203710
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = J
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dw
	Fn646(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 4673942565815320576
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = L
	N = 4614256656552045848
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = O
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dy
	Fn646(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = 4673944764838576128
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Q
	R = 4604544271217802189
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = S
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dA
	Fn646(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = 4673949162885087232
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = U
	V = 4609047870845172685
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dC
	Fn646(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = 4673953560931598336
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	Z = 4678220765558996992
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aa
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dE
	Fn646(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 4673955759954853888
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ac
	ad = 4678231760675274752
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ae
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dG
	Fn646(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 4673957958978109440
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ag
	ah = 4678228462140391424
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ai
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dI
	Fn646(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = 4673960158001364992
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ak
	al = 4678229561652019200
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = am
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dK
	Fn646(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = 4673964556047876096
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ao
	ap = 4678221865070624768
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aq
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dM
	Fn646(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = 4673968954094387200
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = as
	at = 4678230661163646976
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	Fn646(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	av = 4673973352140898304
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 4678241656279924736
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ay
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dQ
	Fn646(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = 4673975551164153856
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aA
	aB = 4678215268000858112
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	Fn646(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = 4673977750187409408
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	aF = 4678239457256669184
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dU
	Fn646(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = 4673979949210664960
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	aJ = 4678218566535741440
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aK
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dW
	Fn646(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = 4673982148233920512
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = 4678243855303180288
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dY
	Fn646(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aP = 4673984347257176064
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aQ
	aR = 4678240556768296960
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d0
	Fn646(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aT = 4673986546280431616
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aU
	aV = 4678219666047369216
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aW
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d2
	Fn646(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = 4673988745303687168
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aY
	aZ = 4678244954814808064
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a0
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d4
	Fn646(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a1 = 4673990944326942720
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	a3 = 4678210869954347008
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d6
	Fn646(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = 4673995342373453824
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a6
	a7 = 4678208670931091456
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a8
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d8
	Fn646(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 4673999740419964928
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = 4678214168489230336
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bc
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ea
	Fn646(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = 4674004138466476032
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = 4678209770442719232
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bg
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ec
	Fn646(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bh = 4674006337489731584
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bi
	bj = 4678207571419463680
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bk
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ee
	Fn646(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 4674008536512987136
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bm
	bn = 4678211969465974784
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bo
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eg
	Fn646(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bp = 4674010735536242688
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bq
	br = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bs
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ei
	Fn646(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = 4674015133582753792
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	bv = 4678235059210158080
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bv
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bw
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ek
	Fn646(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = 4674017332606009344
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	bz = 4678206471907835904
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bz
	bA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bA
	el = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = em
	Fn646(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bB = 4674019531629264896
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bC
	bD = 4678224064093880320
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bD
	bE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bE
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eo
	Fn646(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bF = 4674023929675776000
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bG
	bH = 4678216367512485888
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eq
	Fn646(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bJ = 4674026128699031552
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bK
	bL = 4678237258233413632
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bL
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bM
	er = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = es
	Fn646(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = 4674030526745542656
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = 4678246054326435840
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	et = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eu
	Fn646(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bR = 4674034924792053760
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bS
	bT = 4678238357745041408
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ew
	Fn646(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = 4674037123815309312
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bW
	bX = 4678217467024113664
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bY
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ey
	Fn646(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bZ = 4674041521861820416
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	b1 = 4678225163605508096
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b2
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eA
	Fn646(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = 4674045919908331520
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	b5 = 4678222964582252544
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn646(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b7 = 4674050317954842624
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b8
	b9 = 4678227362628763648
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b9
	ca = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ca
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eE
	Fn646(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cb = 4674052516978098176
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cb
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cc
	cd = 4678236158721785856
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cd
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eG
	Fn646(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cf = 4674056915024609280
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	ch = 4678226263117135872
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ch
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ci
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eI
	Fn646(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cj = 4674076706233909248
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ck
	cl = 4678242755791552512
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cl
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cm
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	Fn646(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cn = 4674081104280420352
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 4678232860186902528
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cp
	cq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cq
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eM
	Fn646(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cr = 4674083303303675904
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cs
	ct = 4678233959698530304
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ct
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cu
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eO
	Fn646(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cv = 4674085502326931456
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cw
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	eR = *(*int64)(unsafe.Add(b, _consts[132]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, _consts[133]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn646(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[130]))
	o = dn
b:
	m.G0 = a + 3696
	return o
c:
	cB = Fn1760(m, j, i)
	b = m.M
	c = cB
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, gl, ch, gm, o, g, gn, gp, ci, al, a6, cj, w, am, a7 int32
	var ck, cl, cm, cn, a8, co, a9, J, cp, cq, cr, cs, an, ba, K, ct int32
	var cu, cv, bb, bc, cw, cx, cy, cz, cA, gq, gr, gs, gt, cB, ao, gu int32
	var ap, aq, cC, cD, cE, L, bd, cF, cG, be, bf, cH, cI, cJ, cK, cL int32
	var bg, gv, ar, gw, gx, gy, gz, c, as, bh, cM, x, bi, cN, cO, cP int32
	var cQ, bj, cR, bk, N, cS, cT, cU, cV, at, bl, O, cW, cX, cY, bm int32
	var bn, cZ, c0, c1, c2, c3, gA, gB, gC, gD, gE, gF, au, bo, c4, y int32
	var av, bp, c5, c6, c7, c8, bq, c9, br, P, da, db, dc, dd, aw, bs int32
	var Q, de, df, dg, bt, bu, dh, di, dj, dk, dl, bv, ax, dm, dn, gG int32
	var do, ay, bw, gH, dp, bx, dq, dr, R, ds, dt, p, du, h, z, az int32
	var gI, by, S, dv, dw, dx, dy, aA, dz, gJ, gK, dA, dB, T, bz, gL int32
	var dC, gM, dD, dE, gN, dF, aB, gO, bA, bB, aC, dG, dH, gP, aD, bC int32
	var aE, gQ, dI, U, dJ, dK, gR, dL, dM, gS, dN, bD, gT, gU, dO, bE int32
	var dP, dQ, V, dR, gV, gW, bF, bG, bH, gX, dS, gY, A, gZ, dT, g0 int32
	var g1, aF, dU, g2, g3, dV, dW, dX, dY, dZ, aG, g4, bI, bJ, g5, d0 int32
	var d1, g6, d2, d3, g7, d4, d5, g8, d6, d7, d8, bK, aH, d9, ea, g9 int32
	var eb, aI, bL, ha, ec, bM, ed, ee, W, ef, eg, q, eh, B, aJ, hb int32
	var bN, X, ei, ej, ek, el, aK, em, hc, hd, en, eo, Y, bO, he, ep int32
	var hf, eq, er, hg, es, aL, hh, bP, bQ, aM, et, eu, hi, aN, bR, aO int32
	var hj, ev, Z, ew, ex, hk, ey, ez, hl, eA, bS, hm, hn, eB, bT, eC int32
	var eD, aa, eE, ho, hp, bU, bV, bW, hq, eF, hr, C, hs, eG, ht, hu int32
	var aP, eH, hv, hw, eI, eJ, eK, eL, eM, aQ, hx, bX, bY, hy, eN, eO int32
	var hz, eP, eQ, hA, eR, eS, hB, eT, eU, d, bZ, hC, hD, hE, b0, aR int32
	var eV, eW, hF, eX, aS, b1, hG, eY, b2, eZ, e0, ab, e1, e2, r, i int32
	var D, aT, hH, b3, ac, e3, e4, e5, e6, aU, e7, hI, hJ, e8, e9, ad int32
	var b4, hK, fa, hL, fb, fc, hM, fd, aV, hN, b5, b6, aW, fe, ff, hO int32
	var aX, b7, aY, hP, fg, ae, fh, fi, hQ, fj, fk, hR, fl, b8, hS, hT int32
	var fm, b9, fn, fo, af, fp, hU, hV, ca, cb, cc, hW, fq, hX, E, hY int32
	var fr, fs, ft, hZ, h0, aZ, fu, h1, h2, fv, fw, fx, fy, fz, fA, a0 int32
	var h3, cd, ce, h4, fB, fC, h5, fD, fE, h6, fF, fG, h7, f int32
	var a1, h8, a2, fH, fI, h9, fJ, fK, k, a3, ia, s, fL, a4, F, j float64
	var fM, fN, l, fO, fP, ib, fQ, n, ic, ag, G, fR, id, ah, H, fS float64
	var fT, fU, ie, ai, I, fV, e float64
	var aj, fW, fX, ig, ih, ak, ii, ij, ik, il, im, in, a5, io, ip, iq int64
	var ir, t, is, it, iu, cf, iv, iw, cg, ix, fY, iy, iz, iA, iB, fZ int64
	var u, f0, iC, iD, f1, f2, f3, f4, iE, iF, f5, f6, iG, iH, iI, iJ int64
	var f7, v, f8, iK, iL, iM, iN, f9, ga, iO, iP, gb, iQ, iR, gc, iS int64
	var iT, iU, iV, gd, ge, iW, iX, gf, iY, iZ, i0, gg, i1, i2, i3, i4 int64
	var gh, gi, i5, i6, gj, i7, i8 int64
	gk = m.G0
	b = gk - 704
	m.G0 = b
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aj) != 7 {
		a2 = a1
		ak = aj
		goto u
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		a2 = a1
		ak = aj
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	fW = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	ig = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn795(m, b+656, b+592, b+576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto e
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+664))
	a2 = h8
	ak = ih
u:
	ch = base.I32_wrap_i64(ak)
	if ch != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
v:
	im = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 0 {
		goto w
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(fH)
	if a5 != 7 {
		goto T
	}
	if o == 0 {
		goto w
	}
T:
	g = base.I32_wrap_i64(a5)
	if g == 7 {
		goto U
	}
	if g != 33 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn533(m, b+624, b+432, b+416)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto e
	}
	fI = float64(1)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(h9) != 0 {
		goto W
	}
	fJ = float64(0)
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if gp != 0 {
		goto Y
	}
	fK = fJ
Z:
	e = fK
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
e:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	if ch&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ij
		goto v
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	Fn694(m, b+672, b+560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto e
	}
	goto v
p:
	if o == 0 {
		f = ci
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	D = i + o
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if aT != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fH
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = hH * 20
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = b3 + ac
	if al != 5 {
		goto ab
	}
	if b3 < 1 {
		goto k
	}
	e4 = base.I32_trunc_sat_f64_u(k)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto ac
	}
	e6 = e5
ad:
	aU = ac
ae:
	e7 = i + aU
	hI = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if hI != e6 {
		goto af
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if hJ&255 == 5 {
		E = aU
		goto g
	}
af:
	e8 = aU + 20
	if e8 < e3 {
		aU = e8
		goto ae
	}
k:
	f = 0
d:
	if f != 0 {
		goto ag
	}
	fV = float64(0)
ah:
	e = fV
	goto c
l:
	e1 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	e2 = (int32(uint32(e1)>>13) ^ e1) * -1028477379
	r = int32(uint32(e2)>>16) ^ e2
	goto p
ai:
	b0 = a7 + w
	if a7 < 4 {
		aS = w
		b1 = 374761393
		goto aj
	}
	aR = w
	eV = 374761393
ak:
	eW = aR + 4
	hF = *(*int32)(unsafe.Add(a, uint32(am+4+aR)))
	eX = base.I32_rotl(hF*-1028477379+eV, int32(17)) * 668265263
	if aR+8 <= b0 {
		aR = eW
		eV = eX
		goto ak
	}
	aS = eW
	b1 = eX
aj:
	if b0 == aS {
		b2 = b1
		goto al
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am+aS)+4))
	eY = -1
	b2 = base.I32_rotl(hG&int32(int64(eY<<(uint((b0-aS)<<3)%32))^int64(eY))*-1028477379+b1, int32(17)) * 668265263
al:
	eZ = (int32(uint32(b2)>>15) ^ b2) * -2048144777
	e0 = (int32(uint32(eZ)>>13) ^ eZ) * -1028477379
	r = int32(uint32(e0)>>16) ^ e0
	goto p
V:
	if 11 < uint32(g+-80) {
		goto am
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if is&4294967167 != 67 {
		goto f
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	Fn1071(m, b+688, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cf) != 1 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	if cf == 1 {
		s = a3
		goto an
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn489(m, b+688, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto e
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = ia
an:
	fL = float64(0)
	if base.F64_gt(s, fL) == 0 {
		goto x
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto x
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto ao
	}
x:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = fL
		goto c
	}
ao:
	a4 = float64(0)
	gt = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cB + o
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(cB+(gu-ap)+-4)))
	if aq < gt {
		j = a4
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cC {
		bf = cC
		goto y
	}
	if 83 <= uint32(g) {
		goto ap
	}
	L = 1
q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < bd {
		goto aq
	}
	if aq < ap {
		j = a4
		goto m
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(L)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto z
	}
	be = base.I32_trunc_sat_f64_s(F)
ar:
	if be < 0 {
		j = a4
		goto m
	}
	bf = be
y:
	j = base.F64_convert_i32_u(bf)
m:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
as:
	e = base.F64_convert_i32_u(base.F64_ge(a3, float64(0)) & base.F64_lt(a3, base.F64_convert_i32_s(cJ)))
	goto c
w:
	Fn1758(m, 42, 5480)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = 0
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	al = base.I32_wrap_i64(t)
	if al == 5 {
		r = ci
		goto p
	}
	a6 = base.I32_trunc_sat_f64_u(k)
	cj = 2147483647
	if uint32(a6) < uint32(cj) {
		goto at
	}
	w = cj
au:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*int32)(unsafe.Add(a, uint32(am+a6)))
	if al != 67 {
		goto ai
	}
	ck = 1
	cl = a7 << (uint(ck) % 32)
	if ck <= cl {
		goto av
	}
	ab = 374761393
	goto l
W:
	fJ = fI
	goto X
Y:
	fK = fI
	goto Z
at:
	w = a6
	goto au
av:
	cm = cl + w
	cn = 0
	a8 = cn
	co = cn
	a9 = 374761393
	J = w + 2
aw:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(am+J+2))))
	cq = int32(int64(cp&255<<(uint(a8)%32)) | int64(co))
	cr = a8 + 8
	if cr != 32 {
		an = cr
		ba = cq
		K = a9
		goto ax
	}
	cs = 0
	an = cs
	ba = cs
	K = base.I32_rotl(cq*-1028477379+a9, int32(17)) * 668265263
ax:
	ct = int32(uint32(cp) >> 8)
	if ct == 0 {
		bb = an
		bc = ba
		goto ay
	}
	cu = int32(int64(ct<<(uint(an)%32)) | int64(ba))
	cv = an + 8
	if cv == 32 {
		goto az
	}
	bb = cv
	bc = cu
ay:
	if cm <= J {
		goto aA
	}
	cy = bb
	cz = bc
	cA = K
aB:
	a8 = cy
	co = cz
	a9 = cA
	J = J + 2
	goto aw
aA:
	if bb == 0 {
		ab = K
		goto l
	}
	ab = base.I32_rotl(bc*-1028477379+K, int32(17)) * 668265263
	goto l
az:
	cw = base.I32_rotl(cu*-1028477379+K, int32(17)) * 668265263
	cx = 0
	if J < cm {
		cy = cx
		cz = cx
		cA = cw
		goto aB
	}
	ab = cw
	goto l
a:
	fT = float64(0)
	bZ = d + o
	hC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(hC) <= uint32(ar) {
		e = fT
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(hD) <= uint32(ar) {
		e = fT
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+hE+ar<<3)))
	if i0 != 0 {
		goto aC
	}
	fU = float64(0)
aD:
	e = fU
	goto c
h:
	e = float64(1)
	goto c
r:
	eh = base.I32_trunc_sat_f64_u(fN)
	if eh == 0 {
		d = c
		goto a
	}
	B = c + eh
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fN
	hb = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = hb * 20
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = bN + X
	if as != 5 {
		goto aF
	}
	if bN < 1 {
		d = c
		goto a
	}
	ej = base.I32_trunc_sat_f64_u(l)
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto aG
	}
	el = ek
aH:
	aK = X
aI:
	em = c + aK
	hc = *(*int32)(unsafe.Add(a, uint32(em+4)))
	if hc != el {
		goto aJ
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(em+18))))
	if hd&255 == 5 {
		C = aK
		goto i
	}
aJ:
	en = aK + 20
	if ei <= en {
		d = c
		goto a
	}
	aK = en
	goto aI
n:
	ef = (int32(uint32(W)>>15) ^ W) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	q = int32(uint32(eg)>>16) ^ eg
	goto r
aK:
	bK = bi + x
	if bi < 4 {
		aI = x
		bL = 374761393
		goto aL
	}
	aH = x
	d9 = 374761393
aM:
	ea = aH + 4
	g9 = *(*int32)(unsafe.Add(a, uint32(c+4+aH)))
	eb = base.I32_rotl(g9*-1028477379+d9, int32(17)) * 668265263
	if aH+8 <= bK {
		aH = ea
		d9 = eb
		goto aM
	}
	aI = ea
	bL = eb
aL:
	if bK == aI {
		bM = bL
		goto aN
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+aI)+4))
	ec = -1
	bM = base.I32_rotl(ha&int32(int64(ec<<(uint((bK-aI)<<3)%32))^int64(ec))*-1028477379+bL, int32(17)) * 668265263
aN:
	ed = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	ee = (int32(uint32(ed)>>13) ^ ed) * -1028477379
	q = int32(uint32(ee)>>16) ^ ee
	goto r
f:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn797(m, b+688, b+128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(f7) != 7 {
		goto b
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	au = base.I32_wrap_i64(v)
	if au == 5 {
		p = 0
		goto B
	}
	bo = base.I32_trunc_sat_f64_u(n)
	c4 = 2147483647
	if uint32(bo) < uint32(c4) {
		goto aO
	}
	y = c4
aP:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(av+bo)))
	if au != 67 {
		goto aQ
	}
	c5 = 1
	c6 = bp << (uint(c5) % 32)
	if c5 <= c6 {
		goto aR
	}
	R = 374761393
s:
	ds = (int32(uint32(R)>>15) ^ R) * -2048144777
	dt = (int32(uint32(ds)>>13) ^ ds) * -1028477379
	p = int32(uint32(dt)>>16) ^ dt
B:
	du = base.I32_trunc_sat_f64_u(fQ)
	if du == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	z = h + du
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if az != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fQ
	gI = *(*int32)(unsafe.Add(a, uint32(z)))
	by = gI * 20
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = by + S
	if au != 5 {
		goto aT
	}
	if by < 1 {
		goto b
	}
	dw = base.I32_trunc_sat_f64_u(n)
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aU
	}
	dy = dx
aV:
	aA = S
aW:
	dz = h + aA
	gJ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if gJ != dy {
		goto aX
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dz+18))))
	if gK&255 == 5 {
		A = aA
		goto j
	}
aX:
	dA = aA + 20
	if dA < dv {
		aA = dA
		goto aW
	}
b:
	e = float64(0)
	goto c
am:
	switch g + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto aY
	default:
	}
	if g == 36 {
		goto C
	}
	if g != 195 {
		goto f
	}
C:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+o)))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	bg = Fn609(m, b+400)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if bg == -1 {
		goto aZ
	}
	if bg < cL {
		goto a0
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
o:
	fP = float64(1)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gE != 0 {
		e = fP
		goto c
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		e = fP
		goto c
	}
	goto f
ap:
	if !(85 <= uint32(g)) {
		L = 2
		goto q
	}
	if !(87 <= uint32(g)) {
		L = 4
		goto q
	}
	if g == 90 {
		goto a1
	}
	cD = 8
a2:
	if g == 89 {
		goto a3
	}
	cE = cD
a4:
	L = cE
	goto q
a1:
	cD = 4
	goto a2
a3:
	cE = 2
	goto a4
z:
	if base.F64_lt(F, float64(0)) != 0 {
		goto a5
	}
	cF = 2147483647
a6:
	if base.F64_ne(F, F) != 0 {
		goto a7
	}
	cG = cF
a8:
	be = cG
	goto ar
aq:
	if bd*L+ap <= aq {
		bf = bd
		goto y
	}
	j = a4
	goto m
a5:
	cF = -2147483648
	goto a6
a7:
	cG = 0
	goto a8
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto a9
	}
	cH = 2147483647
ba:
	if base.F64_ne(j, j) != 0 {
		goto bb
	}
	cI = cH
bc:
	cJ = cI
	goto as
a9:
	cH = -2147483648
	goto ba
bb:
	cI = 0
	goto bc
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(o)
	fO = base.F64_convert_i32_s(bg)
	if g != 195 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	iF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	Fn584(m, b+608, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	goto o
aZ:
	if base.I32_wrap_i64(cg) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = fM
	gA = *(*int32)(unsafe.Add(a, uint32(cK+base.I32_trunc_sat_f64_u(fM))))
	if gA != 6 {
		goto t
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	f1 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	gB = Fn1850(m, b+320, b+304)
	a = m.M
	if gB == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cL)
	goto o
aY:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	ar = Fn609(m, b+288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	if ar == -1 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iB
	Fn797(m, b+688, b+272)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto e
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(fZ) != 7 {
		gy = *(*int32)(unsafe.Add(a, _consts[0]))
		d = gy
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	gz = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	as = base.I32_wrap_i64(u)
	if as == 5 {
		q = gz
		goto r
	}
	bh = base.I32_trunc_sat_f64_u(l)
	cM = 2147483647
	if uint32(bh) < uint32(cM) {
		goto be
	}
	x = cM
bf:
	bi = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if as != 67 {
		goto aK
	}
	cN = 1
	cO = bi << (uint(cN) % 32)
	if cN <= cO {
		goto bg
	}
	W = 374761393
	goto n
be:
	x = bh
	goto bf
bg:
	cP = cO + x
	cQ = 0
	bj = cQ
	cR = cQ
	bk = 374761393
	N = x + 2
bh:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N+2))))
	cT = int32(int64(cS&255<<(uint(bj)%32)) | int64(cR))
	cU = bj + 8
	if cU != 32 {
		at = cU
		bl = cT
		O = bk
		goto bi
	}
	cV = 0
	at = cV
	bl = cV
	O = base.I32_rotl(cT*-1028477379+bk, int32(17)) * 668265263
bi:
	cW = int32(uint32(cS) >> 8)
	if cW == 0 {
		bm = at
		bn = bl
		goto bj
	}
	cX = int32(int64(cW<<(uint(at)%32)) | int64(bl))
	cY = at + 8
	if cY == 32 {
		goto bk
	}
	bm = cY
	bn = cX
bj:
	if cP <= N {
		goto bl
	}
	c1 = bm
	c2 = bn
	c3 = O
bm:
	bj = c1
	cR = c2
	bk = c3
	N = N + 2
	goto bh
bl:
	if bm == 0 {
		W = O
		goto n
	}
	W = base.I32_rotl(bn*-1028477379+O, int32(17)) * 668265263
	goto n
bk:
	cZ = base.I32_rotl(cX*-1028477379+O, int32(17)) * 668265263
	c0 = 0
	if N < cP {
		c1 = c0
		c2 = c0
		c3 = cZ
		goto bm
	}
	W = cZ
	goto n
t:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	goto o
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	iH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iH
	Fn584(m, b+608, b+384, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	goto o
aO:
	y = bo
	goto aP
aQ:
	bv = bp + y
	if bp < 4 {
		ay = y
		bw = 374761393
		goto bn
	}
	ax = y
	dm = 374761393
bo:
	dn = ax + 4
	gG = *(*int32)(unsafe.Add(a, uint32(av+4+ax)))
	do = base.I32_rotl(gG*-1028477379+dm, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dn
		dm = do
		goto bo
	}
	ay = dn
	bw = do
bn:
	if bv == ay {
		bx = bw
		goto bp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(av+ay)+4))
	dp = -1
	bx = base.I32_rotl(gH&int32(int64(dp<<(uint((bv-ay)<<3)%32))^int64(dp))*-1028477379+bw, int32(17)) * 668265263
bp:
	dq = (int32(uint32(bx)>>15) ^ bx) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	p = int32(uint32(dr)>>16) ^ dr
	goto B
aR:
	c7 = c6 + y
	c8 = 0
	bq = c8
	c9 = c8
	br = 374761393
	P = y + 2
bq:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(av+P+2))))
	db = int32(int64(da&255<<(uint(bq)%32)) | int64(c9))
	dc = bq + 8
	if dc != 32 {
		aw = dc
		bs = db
		Q = br
		goto br
	}
	dd = 0
	aw = dd
	bs = dd
	Q = base.I32_rotl(db*-1028477379+br, int32(17)) * 668265263
br:
	de = int32(uint32(da) >> 8)
	if de == 0 {
		bt = aw
		bu = bs
		goto bs
	}
	df = int32(int64(de<<(uint(aw)%32)) | int64(bs))
	dg = aw + 8
	if dg == 32 {
		goto bt
	}
	bt = dg
	bu = df
bs:
	if c7 <= P {
		goto bu
	}
	dj = bt
	dk = bu
	dl = Q
bv:
	bq = dj
	c9 = dk
	br = dl
	P = P + 2
	goto bq
bu:
	if bt == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bu*-1028477379+Q, int32(17)) * 668265263
	goto s
bt:
	dh = base.I32_rotl(df*-1028477379+Q, int32(17)) * 668265263
	di = 0
	if P < c7 {
		dj = di
		dk = di
		dl = dh
		goto bv
	}
	R = dh
	goto s
D:
	if d8 != 0 {
		goto h
	}
	goto b
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bw
	}
	d6 = 2147483647
bx:
	if base.F64_ne(G, G) != 0 {
		goto by
	}
	d7 = d6
bz:
	d8 = d7
	goto D
aS:
	if au != 5 {
		goto bA
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dT == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[58]))
	g1 = *(*int32)(unsafe.Add(a, uint32(h+g0+az*24)+8))
	aF = g1 + h + 17
	dU = dT
bB:
	g2 = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if g2 != base.I32_trunc_sat_f64_u(n) {
		goto bC
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g3&255 == 5 {
		goto h
	}
bC:
	dV = dU + -1
	if dV == 0 {
		goto b
	}
	aF = aF + 12
	dU = dV
	goto bB
j:
	if A == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-gZ), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d8 = base.I32_trunc_sat_f64_s(G)
	goto D
aT:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dB&8 != 0 {
		goto bD
	}
	if by < 1 {
		goto b
	}
	T = S
bE:
	bz = h + T
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gL != p {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if dC == base.I32_trunc_sat_f64_u(n) {
		A = T
		goto j
	}
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	iK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	gM = Fn1850(m, b+32, b+16)
	a = m.M
	if gM != 0 {
		A = T
		goto j
	}
bF:
	dD = T + 20
	if dD < dv {
		T = dD
		goto bE
	}
	goto b
aU:
	dy = dw
	goto aV
bD:
	if dB&32 == 0 {
		goto bG
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	dE = b + 688
	gN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	ic = *(*float64)(unsafe.Add(a, uint32(b+80)))
	aB = dF + base.I32_trunc_sat_f64_u(ic)
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bA = dF + gO
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	aC = bB & 31
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dH = int32(1) << (uint(bB) % 32)
	if dH < 16 {
		aD = gN
		goto F
	}
	if 15 < uint32(aC) {
		goto bH
	}
	ag = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
bI:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ag)
F:
	bC = int32(int64(bA) + int64(int32(20)<<(uint(bB)%32)))
	if aD == 0 {
		goto bJ
	}
	base.MemoryFill(m, bC, int32(0), aD)
bJ:
	if dG < 1 {
		goto bK
	}
	aE = 0
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA+aE*20)))
	dI = gQ
bM:
	U = dI & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if dH < 32769 {
		goto bN
	}
	dJ = 2
	dK = bC + int32(uint32(U)>>(uint(dJ)%32))*20 + U<<(uint(dJ)%32)&12
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gR != 0 {
		goto H
	}
	dL = aE + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = dL
bO:
	if bD != dG {
		aE = bD
		goto bL
	}
bK:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(dE))) = f9
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = f9
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	gU = gT & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(gU)
bG:
	dO = h + S
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	dP = int32(int64(dO) + int64(int32(20)<<(uint(bE)%32)))
	dQ = p
bP:
	V = dQ & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bE)%32) < 32769 {
		goto bQ
	}
	dR = 2
	gV = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(V)>>(uint(dR)%32))*20+V<<(uint(dR)%32)&12)))
	bF = gV
bR:
	if bF == 0 {
		goto b
	}
	bG = S + -20 + bF*20
	bH = h + bG
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gX != p {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dS == base.I32_trunc_sat_f64_u(n) {
		A = bG
		goto j
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	iO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	gY = Fn1850(m, b+64, b+48)
	a = m.M
	if gY != 0 {
		A = bG
		goto j
	}
bS:
	dQ = V + 1
	goto bP
G:
	gP = Fn1747(m, ag)
	a = m.M
	aD = gP
	goto F
bH:
	ag = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto bI
bT:
	dN = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dN)
	bD = dN
	goto bO
H:
	dI = U + 1
	goto bM
bN:
	dM = bC + U>>3*20 + U<<1&14
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if gS == 0 {
		goto bT
	}
	goto H
bQ:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(dP+V>>3*20+V<<1&14))))
	bF = gW
	goto bR
bA:
	if az == 1 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[58]))
	dX = az * 24
	dY = dW + dX
	dZ = h + dY
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(aG) {
		goto bU
	}
	if aG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bI = h + g4 + 8
	bJ = 0
bV:
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g5 == p {
		goto bW
	}
	d0 = bJ + 1
	if aG != d0 {
		bI = bI + 12
		bJ = d0
		goto bV
	}
	goto b
I:
	fR = float64(1)
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d3+dX)+8))
	d4 = h + g7 + d2*12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == base.I32_trunc_sat_f64_u(n) {
		e = fR
		goto c
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	g8 = Fn1850(m, b+112, b+96)
	a = m.M
	if g8 == 0 {
		goto b
	}
	e = fR
	goto c
bW:
	d2 = bJ + 1
	d3 = dW
	goto I
bU:
	d1 = Fn942(m, dY, aG, p)
	a = m.M
	if d1 == 0 {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[58]))
	d2 = d1
	d3 = g6
	goto I
bw:
	d6 = -2147483648
	goto bx
by:
	d7 = 0
	goto bz
J:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bX
	}
	eT = 2147483647
bY:
	if base.F64_ne(H, H) != 0 {
		goto bZ
	}
	eU = eT
b0:
	if eU == 0 {
		d = c
		goto a
	}
	goto h
aE:
	if as != 5 {
		goto b1
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eG == 0 {
		d = c
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[58]))
	hu = *(*int32)(unsafe.Add(a, uint32(c+ht+aJ*24)+8))
	aP = hu + c + 17
	eH = eG
b2:
	hv = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if hv != base.I32_trunc_sat_f64_u(l) {
		goto b3
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if hw&255 == 5 {
		goto h
	}
b3:
	eI = eH + -1
	if eI == 0 {
		d = c
		goto a
	}
	aP = aP + 12
	eH = eI
	goto b2
i:
	if C == 0 {
		d = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-hs), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_s(H) == 0 {
		d = c
		goto a
	}
	goto h
aF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eo&8 != 0 {
		goto b4
	}
	if bN < 1 {
		d = c
		goto a
	}
	Y = X
b5:
	bO = c + Y
	he = *(*int32)(unsafe.Add(a, uint32(bO)))
	if he != q {
		goto b6
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if ep == base.I32_trunc_sat_f64_u(l) {
		C = Y
		goto i
	}
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ep)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gc
	iS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	hf = Fn1850(m, b+176, b+160)
	a = m.M
	if hf != 0 {
		C = Y
		goto i
	}
b6:
	eq = Y + 20
	if ei <= eq {
		d = c
		goto a
	}
	Y = eq
	goto b5
aG:
	el = ej
	goto aH
b4:
	if eo&32 == 0 {
		goto b7
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iV
	er = b + 688
	hg = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aL = es + base.I32_trunc_sat_f64_u(id)
	hh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bP = es + hh
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aM = bQ & 31
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	eu = int32(1) << (uint(bQ) % 32)
	if eu < 16 {
		aN = hg
		goto K
	}
	if 15 < uint32(aM) {
		goto b8
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
b9:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aN = base.I32_trunc_sat_f64_s(ah)
K:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aN == 0 {
		goto ca
	}
	base.MemoryFill(m, bR, int32(0), aN)
ca:
	if et < 1 {
		goto cb
	}
	aO = 0
cc:
	hj = *(*int32)(unsafe.Add(a, uint32(bP+aO*20)))
	ev = hj
cd:
	Z = ev & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eu < 32769 {
		goto ce
	}
	ew = 2
	ex = bR + int32(uint32(Z)>>(uint(ew)%32))*20 + Z<<(uint(ew)%32)&12
	hk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if hk != 0 {
		goto M
	}
	ey = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bS = ey
cf:
	if bS != et {
		aO = bS
		goto cc
	}
cb:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(er))) = gd
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = gd
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	hn = hm & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(hn)
b7:
	eB = c + X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bT)%32)))
	eD = q
cg:
	aa = eD & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto ch
	}
	eE = 2
	ho = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(aa)>>(uint(eE)%32))*20+aa<<(uint(eE)%32)&12)))
	bU = ho
ci:
	if bU == 0 {
		d = c
		goto a
	}
	bV = X + -20 + bU*20
	bW = c + bV
	hq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hq != q {
		goto cj
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eF == base.I32_trunc_sat_f64_u(l) {
		C = bV
		goto i
	}
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	iW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	hr = Fn1850(m, b+208, b+192)
	a = m.M
	if hr != 0 {
		C = bV
		goto i
	}
cj:
	eD = aa + 1
	goto cg
L:
	hi = Fn1747(m, ah)
	a = m.M
	aN = hi
	goto K
b8:
	ah = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto b9
ck:
	eA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bS = eA
	goto cf
M:
	ev = Z + 1
	goto cd
ce:
	ez = bR + Z>>3*20 + Z<<1&14
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if hl == 0 {
		goto ck
	}
	goto M
ch:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(eC+aa>>3*20+aa<<1&14))))
	bU = hp
	goto ci
b1:
	if aJ == 1 {
		d = c
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[58]))
	eK = aJ * 24
	eL = eJ + eK
	eM = c + eL
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aQ) {
		goto cl
	}
	if aQ == 0 {
		d = c
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bX = c + hx + 8
	bY = 0
cm:
	hy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hy == q {
		goto cn
	}
	eN = bY + 1
	if aQ == eN {
		d = c
		goto a
	}
	bX = bX + 12
	bY = eN
	goto cm
N:
	fS = float64(1)
	hA = *(*int32)(unsafe.Add(a, uint32(c+eQ+eK)+8))
	eR = c + hA + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(l) {
		e = fS
		goto c
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iZ
	hB = Fn1850(m, b+256, b+240)
	a = m.M
	if hB == 0 {
		d = c
		goto a
	}
	e = fS
	goto c
cn:
	eP = bY + 1
	eQ = eJ
	goto N
cl:
	eO = Fn942(m, eL, aQ, q)
	a = m.M
	if eO == 0 {
		d = c
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[58]))
	eP = eO
	eQ = hz
	goto N
bX:
	eT = -2147483648
	goto bY
bZ:
	eU = 0
	goto b0
aC:
	fU = float64(1)
	goto aD
aa:
	if al != 5 {
		goto co
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if ft != 0 {
		goto cp
	}
	f = 0
	goto d
g:
	if E != 0 {
		goto cq
	}
	f = 0
	goto d
ab:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if e9&8 != 0 {
		goto cr
	}
	if b3 < 1 {
		goto k
	}
	ad = ac
cs:
	b4 = i + ad
	hK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hK != r {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if fa == base.I32_trunc_sat_f64_u(k) {
		E = ad
		goto g
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	hL = Fn1850(m, b+464, b+448)
	a = m.M
	if hL != 0 {
		E = ad
		goto g
	}
ct:
	fb = ad + 20
	if fb < e3 {
		ad = fb
		goto cs
	}
	goto k
ac:
	e6 = e4
	goto ad
cr:
	if e9&32 == 0 {
		goto cu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	fc = b + 688
	hM = 0
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	ie = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aV = fd + base.I32_trunc_sat_f64_u(ie)
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b5 = fd + hN
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+19)))
	aW = b6 & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	ff = int32(1) << (uint(b6) % 32)
	if ff < 16 {
		aX = hM
		goto O
	}
	if 15 < uint32(aW) {
		goto cv
	}
	ai = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
cw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aX = base.I32_trunc_sat_f64_s(ai)
O:
	b7 = int32(int64(b5) + int64(int32(20)<<(uint(b6)%32)))
	if aX == 0 {
		goto cx
	}
	base.MemoryFill(m, b7, int32(0), aX)
cx:
	if fe < 1 {
		goto cy
	}
	aY = 0
cz:
	hP = *(*int32)(unsafe.Add(a, uint32(b5+aY*20)))
	fg = hP
cA:
	ae = fg & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cB
	}
	fh = 2
	fi = b7 + int32(uint32(ae)>>(uint(fh)%32))*20 + ae<<(uint(fh)%32)&12
	hQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hQ != 0 {
		goto Q
	}
	fj = aY + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	b8 = fj
cC:
	if b8 != fe {
		aY = b8
		goto cz
	}
cy:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = gh
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = gh
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	hT = hS & 223
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(hT)
cu:
	fm = i + ac
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+19)))
	fn = int32(int64(fm) + int64(int32(20)<<(uint(b9)%32)))
	fo = r
cD:
	af = fo & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b9)%32) < 32769 {
		goto cE
	}
	fp = 2
	hU = *(*int32)(unsafe.Add(a, uint32(fn+int32(uint32(af)>>(uint(fp)%32))*20+af<<(uint(fp)%32)&12)))
	ca = hU
cF:
	if ca == 0 {
		goto k
	}
	cb = ac + -20 + ca*20
	cc = i + cb
	hW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hW != r {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if fq == base.I32_trunc_sat_f64_u(k) {
		E = cb
		goto g
	}
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	hX = Fn1850(m, b+496, b+480)
	a = m.M
	if hX != 0 {
		E = cb
		goto g
	}
cG:
	fo = af + 1
	goto cD
P:
	hO = Fn1747(m, ai)
	a = m.M
	aX = hO
	goto O
cv:
	ai = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto cw
cH:
	fl = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	b8 = fl
	goto cC
Q:
	fg = ae + 1
	goto cA
cB:
	fk = b7 + ae>>3*20 + ae<<1&14
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if hR == 0 {
		goto cH
	}
	goto Q
cE:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fn+af>>3*20+af<<1&14))))
	ca = hV
	goto cF
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(E-hY), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto cI
	}
	if base.F64_lt(I, float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(I)
		goto d
	}
cI:
	if base.F64_lt(I, float64(0)) != 0 {
		goto cJ
	}
	fr = 2147483647
cK:
	if base.F64_ne(I, I) != 0 {
		goto cL
	}
	fs = fr
cM:
	f = fs
	goto d
cJ:
	fr = -2147483648
	goto cK
cL:
	fs = 0
	goto cM
co:
	if aT != 1 {
		goto cN
	}
	f = 0
	goto d
cp:
	hZ = *(*int32)(unsafe.Add(a, _consts[58]))
	h0 = *(*int32)(unsafe.Add(a, uint32(i+hZ+aT*24)+8))
	aZ = h0 + i + 17
	fu = ft
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(aZ+-5)))
	if h1 != base.I32_trunc_sat_f64_u(k) {
		goto cP
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if h2&255 == 5 {
		goto cQ
	}
cP:
	fv = fu + -1
	if fv != 0 {
		aZ = aZ + 12
		fu = fv
		goto cO
	}
	f = 0
	goto d
cQ:
	f = 1
	goto d
cN:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[58]))
	fy = aT * 24
	fz = fx + fy
	fA = i + fz
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if 11 < uint32(a0) {
		goto cR
	}
	if a0 == 0 {
		f = fw
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	cd = i + h3 + 8
	ce = 0
cS:
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h4 == r {
		goto cT
	}
	fB = ce + 1
	if a0 != fB {
		cd = cd + 12
		ce = fB
		goto cS
	}
	f = 0
	goto d
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(i+fE+fy)+8))
	fF = i + h6 + fD*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != base.I32_trunc_sat_f64_u(k) {
		goto cU
	}
	f = 1
	goto d
cT:
	fD = ce + 1
	fE = fx
	goto R
cR:
	fC = Fn942(m, fz, a0, r)
	a = m.M
	if fC == 0 {
		f = fw
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[58]))
	fD = fC
	fE = h5
	goto R
cU:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	h7 = Fn1850(m, b+544, b+528)
	a = m.M
	f = base.B2i32(h7 != 0)
	goto d
ag:
	fV = float64(1)
	goto ah
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, cH, gE, gF, an, cI, gG, gH, cJ, cK, gI, gJ, gK, ao, cL, gL int64
	var gM, gN, gO, gP, ap, bk, p, cM, gQ, gR, cN, gS, gT, cO, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, bl, bm, cP, cQ, cR, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, cS, cT, cU int64
	var cV, cW, aq, cX, cY, hk, hl, hm, cZ, c0, c1, c2, c3, ar, c4, c5 int64
	var hn, c6, c7, ho, hp, as, c8, c9, hq, hr, hs, ht, at, da, db, hu int64
	var hv, dc, au, dd, de, hw, hx, hy, hz, hA, hB, df, dg, dh, di, hC int64
	var dj, dk, hD, hE, hF, hG, hH, hI, dl, dm, hJ, hK, hL, hM, hN, hO int64
	var av, hP, dn, hQ, hR, hS, hT, do, dp, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, dq, bn, h2, h3, dr, ds, bo, dt, bp, du, dv, aw, dw, dx, dy int64
	var h4, h5, h6, dz, bq, h7, h8, dA, dB, br, dC, bs, dD, dE, ax, dF int64
	var dG, dH, h9, ia, ib, ic, id, ie, ig, dI, ih, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, dJ, bt, is, it, dK, dL, bu, dM, bv, dN, dO int64
	var ay, dP, dQ, dR, iu, iv, iw, dS, bw, ix, iy, dT, dU, bx, dV, by int64
	var dW, dX, az, dY, dZ, d0, iz int64
	var iA, c, iB, d1, d2, bz, aA, iC, iD, iE, iF, R, iG, d3, aB, d4 int32
	var e, d5, d6, d7, bA, aC, iH, iI, iJ, S, h, d8, d9, ea, iK, iL int32
	var v, iM, aD, bB, eb, w, bC, ec, ed, ee, ef, bD, eg, bE, T, eh int32
	var ei, ej, ek, aE, bF, U, el, em, en, bG, bH, eo, ep, eq, er, es int32
	var bI, aF, et, eu, iN, ev, aG, bJ, iO, ew, bK, ex, ey, V, ez, eA int32
	var q, aH, bL, bM, x, eB, eC, eD, eE, aI, eF, iP, iQ, eG, eH, W int32
	var bN, iR, eI, iS, eJ, bO, bP, aJ, eK, eL, eM, aK, bQ, aL, iT, eN int32
	var X, eO, eP, iU, eQ, eR, iV, eS, bR, iW, iX, eT, bS, eU, eV, Y int32
	var eW, iY, iZ, bT, bU, bV, i0, eX, i1, y, i2, eY, i3, i4, aM, eZ int32
	var i5, i6, e0, e1, e2, e3, e4, aN, i7, bW, bX, i8, e5, e6, i9, e7 int32
	var e8, ja, e9, fa, jb, fb, fc, fd, jc, jd, bY, bZ, Z, b0, b1, r int32
	var f, s, d, b, je, jf, jg, jh, b2, ji, jj, fe, aO, ff, fg, b3 int32
	var aP, jk, jl, jm, aa, ab, fh, jn, fi, jo, b4, fj, fk, jp, jq, fl int32
	var jr, fm, fn, b5, aQ, js, jt, ju, ac, ad, fo, jv, fp, jw, b6, fq int32
	var fr, jx, jy, fs, jz, jA, ft, jB, jC, jD, jE, fu, fv, aR, fw, jF int32
	var aS, aT, ae, fx, fy, af, b7, fz, fA, b8, fB, fC, fD, b9, jG, fE int32
	var fF, fG, ca, aU, jH, jI, jJ, aV, cb, fH, fI, fJ, jK, jL, fK, z int32
	var jM, jN, jO, ag, aW, fL, jP, aX, aY, fM, aZ, cc, fN, fO, cd, fP int32
	var fQ, fR, ce, fS, fT, a0, fU, jQ, A, ah, jR, jS, jT, cf, jU, a1 int32
	var cg, B, jV, jW, jX, jY, jZ, ch, j0, j1, j2, j3, fV, a2, ci, C int32
	var j4, j5, j6, j7, j8, D, ai, j9, ka, kb, cj, kc, a3, ck, E, kd int32
	var ke, kf, kg, kh, cl, ki, kj, kk, kl, aj, fW, cm, cn, fX, km, kn int32
	var ko, fY, fZ, a4, co, F, kp, kq, kr, ks, kt, ku, f0, cp, f1, cq int32
	var f2, f3, f4, f5, cr, a5, kv, kw, kx, ky, a6, kz, f6, a7, f7, kA int32
	var kB, cs, a8, a9, kC, ba, ct, f8, f9, ga, gb, bb, kD, G, ak, kE int32
	var kF, kG, cu, kH, bc, cv, H, kI, kJ, kK, kL, kM, cw, kN, kO, kP int32
	var kQ, gc, bd, cx, I, kR, kS, kT, kU, kV, J, al, kW, kX, kY, cy int32
	var kZ, be, cz, K, k0, k1, k2, k3, k4, cA, k5, k6, k7, k8, am, gd int32
	var ge, cB, gf, gg, gh, gi int32
	var gj, k9, gk, gl, gm, gn, cC, la, gp, gq, bf, i, t, L, gr, cD float64
	var gs, lb, lc, N, cE, gt, gu, bg, n, o, ld, bh, O, j, le, bi float64
	var lf, lg, gv, gw, gx, bj, P, k, u, l, gy, gz, gA, cF, gB, Q float64
	var gC, cG, gD float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jc, jS, j0, j3, ka, ki, kl, kF, kN, kQ, kX, k5, k8
	g = 0
	iA = m.G0
	c = iA - 1136
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+976)) = g
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cH == 6 {
		r = l0
		f = l1
		s = l2
		d = l3
		b = c
		cQ = g
		gs = float64(0)
		cR = cH
		goto ab
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = gF
	Fn737(m, c+1120, c+768)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	gj = float64(0)
	an = 0
	k9 = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.F64_eq(k9, gj) != 0 {
		bY = l0
		bZ = l1
		Z = l2
		b0 = l3
		b1 = c
		bl = an
		cD = gj
		bm = an
		goto u
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<1)+uint32(_consts[2]))))
	bz = d1 * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	iC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	if uint32(iC) <= uint32(aA) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3]))) = aA + d2
	iD = *(*int32)(unsafe.Add(a, _consts[5]))
	iE = 72
	*(*uint8)(unsafe.Add(a, uint32(iD+int32(uint32(aA)>>4)))) = uint8(iE)
	R = aA
ad:
	iG = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = d3 + R
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	d4 = R + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, d3+d4, int32(0), int32(32))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d6 = 7
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[2]))))
	bA = d5 * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	iH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[4])))
	if uint32(iH) <= uint32(aC) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3]))) = aC + d7
	iI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(iI+int32(uint32(aC)>>4)))) = uint8(d6)
	S = aC
af:
	h = e + S
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	d8 = S + 16
	d9 = 2147483647
	if uint32(d8) < uint32(d9) {
		goto ag
	}
	ea = d9
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ea
	cI = 7
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = cI
	gk = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(c)+1072)) = gk
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = cI
	*(*float64)(unsafe.Add(a, uint32(c)+1056)) = gk
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = gH
	Fn790(m, c+1120, c+752)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	gl = float64(0)
	gm = base.F64_convert_i32_u(R)
	cJ = 72
	gn = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.F64_gt(gn, gl) == 0 {
		bY = l0
		bZ = l1
		Z = l2
		b0 = l3
		b1 = c
		bl = cJ
		cD = gm
		bm = an
		goto u
	}
	cC = gl
ai:
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = cK
	*(*float64)(unsafe.Add(a, uint32(c)+1056)) = cC
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(c)+1056))
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = gK
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = cK
	Fn792(m, c+1120, c+736, c+720)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = ao
	la = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	gp = float64(0)
	cL = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	v = base.I32_wrap_i64(cL)
	if 66 < v {
		goto aj
	}
	if uint32(v+-35) < 2 {
		goto e
	}
	if v == 1 {
		goto e
	}
	bf = gp
	bk = ao
v:
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto c
	}
	i = bf
	p = bk
ak:
	aD = base.I32_wrap_i64(p)
	if aD == 5 {
		q = 0
		goto w
	}
	bB = base.I32_trunc_sat_f64_u(i)
	eb = 2147483647
	if uint32(bB) < uint32(eb) {
		goto al
	}
	w = eb
am:
	bC = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	if aD != 67 {
		goto an
	}
	ec = 1
	ed = bC << (uint(ec) % 32)
	if ec <= ed {
		goto ao
	}
	V = 374761393
j:
	ez = (int32(uint32(V)>>15) ^ V) * -2048144777
	eA = (int32(uint32(ez)>>13) ^ ez) * -1028477379
	q = int32(uint32(eA)>>16) ^ eA
w:
	if S == 0 {
		goto b
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if aH != 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	bM = bL * 20
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eB = bM + x
	if aD != 5 {
		goto aq
	}
	if bM < 1 {
		goto b
	}
	eC = base.I32_trunc_sat_f64_u(i)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto ar
	}
	eE = eD
as:
	aI = x
at:
	eF = e + aI
	iP = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	if iP != eE {
		goto au
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eF+18))))
	if iQ&255 == 5 {
		y = aI
		goto d
	}
au:
	eG = aI + 20
	if eG < eB {
		aI = eG
		goto at
	}
b:
	gW = *(*int64)(unsafe.Add(a, uint32(c)+1080))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(c)+1072))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(c)+1040))
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(c)+1048))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = gZ
	jc = Fn502(m, c+592, c+576, q, 14)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+1040))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+1048))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = g1
	Fn1842(m, c+1120, R, c+560)
	a = m.M
c:
	gr = base.F64_add(cC, float64(1))
	if base.F64_lt(gr, gn) != 0 {
		cC = gr
		goto ai
	}
	bY = l0
	bZ = l1
	Z = l2
	b0 = l3
	b1 = c
	bl = cJ
	cD = gm
	bm = an
u:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(Z))) = cP
	r = bY
	f = bZ
	s = Z
	d = b0
	b = b1
	cQ = bl
	gs = cD
	cR = bm
ab:
	je = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch je + -35 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
x:
	hf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	b2 = base.I32_wrap_i64(hf)
	if b2 != 1 {
		goto ax
	}
	ji = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ji != 1 {
		goto ay
	}
	lb = *(*float64)(unsafe.Add(a, uint32(d)))
	N = lb
az:
	cE = float64(0)
	if base.F64_gt(N, cE)|base.F64_lt(N, cE) != 1 {
		bg = cE
		goto k
	}
	if base.F64_ne(base.F64_abs(N), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aA
	}
	bg = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bg
	fe = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ff = 72
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	b3 = aO * 12
	aP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	jk = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[4])))
	if uint32(jk) <= uint32(aP) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3]))) = aP + fg
	jl = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jl+int32(uint32(aP)>>4)))) = uint8(ff)
	aa = aP
aC:
	ab = fe + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hj
	fh = b + 352
	n = *(*float64)(unsafe.Add(a, uint32(fh)))
	cS = *(*int64)(unsafe.Add(a, uint32(fh)+8))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto l
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aD
	}
	cU = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cU) {
		goto aE
	}
	cV = cU
aF:
	aq = cV
y:
	jp = 0
	jq = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = jq + aa
	*(*int32)(unsafe.Add(a, uint32(fl))) = 1
	if aq == 0 {
		goto aG
	}
	cX = aq
aH:
	*(*int64)(unsafe.Add(a, uint32(fl+jp)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = 4621819117588971520
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aa)
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	hk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hk
	Fn605(m, b+1024, b+336)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	fm = 72
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	b5 = aO * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
	js = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	if uint32(js) <= uint32(aQ) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3]))) = aQ + fn
	jt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jt+int32(uint32(aQ)>>4)))) = uint8(fm)
	ac = aQ
aJ:
	ad = fe + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hm
	fo = b + 320
	o = *(*float64)(unsafe.Add(a, uint32(fo)))
	cZ = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto m
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aK
	}
	c1 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(c1) {
		goto aL
	}
	c2 = c1
aM:
	ar = c2
z:
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = jy + ac
	*(*int32)(unsafe.Add(a, uint32(fs))) = 1
	if ar == 0 {
		goto aN
	}
	c4 = ar
aO:
	*(*int64)(unsafe.Add(a, uint32(fs+jx)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ac)
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	hn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hn
	Fn604(m, b+1008, b+304)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c6
	c7 = 4675353239233757184
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hp
	Fn903(m, d, b+288, b+272)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
A:
	ld = *(*float64)(unsafe.Add(a, uint32(d)))
	fu = base.I32_trunc_sat_f64_u(ld)
	df = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if df != 0 {
		goto aP
	}
	if fu == 0 {
		goto B
	}
aP:
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = fv + fu
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fw != -1 {
		b9 = fw
		goto C
	}
	bh = float64(0)
	jF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(fv+(jF-aS)+-4)))
	if aT < 0 {
		j = bh
		goto f
	}
	ae = base.I32_wrap_i64(df)
	if 83 <= ae {
		goto aQ
	}
	af = 1
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if -1 < b7 {
		goto aR
	}
	if aT < aS {
		j = bh
		goto f
	}
	O = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aT-aS), base.F64_convert_i32_u(af)))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto D
	}
	b8 = base.I32_trunc_sat_f64_s(O)
aS:
	if b8 < 0 {
		j = bh
		goto f
	}
	fB = b8
aT:
	j = base.F64_convert_i32_u(fB)
f:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto E
	}
	b9 = base.I32_trunc_sat_f64_s(j)
C:
	if b9 != 0 {
		goto B
	}
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(d))) = dg
B:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dh
	if base.I32_wrap_i64(cR) != 0 {
		goto aU
	}
	le = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.I32_trunc_sat_f64_u(le) == 0 {
		goto aV
	}
aU:
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	fF = 7
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<1)+uint32(_consts[2]))))
	ca = fE * 12
	aU = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
	jH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[4])))
	if uint32(jH) <= uint32(aU) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3]))) = aU + fG
	jI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(aU)>>4)))) = uint8(fF)
	aV = aU
aX:
	cb = jG + aV
	*(*int64)(unsafe.Add(a, uint32(cb))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	fH = aV + 16
	fI = 2147483647
	if uint32(fH) < uint32(fI) {
		goto aY
	}
	fJ = fI
aZ:
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aV)
	di = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = di
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hC
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dj
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dk
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dj
	hF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hG
	Fn794(m, b+1120, b+256, b+240, b+224)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hI
aV:
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dl
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dm
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	hL = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	Fn518(m, b+1120, b+208, b+192, b+176, b+160)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = av
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(f))) = hP
	bi = *(*float64)(unsafe.Add(a, uint32(f)))
	fK = base.I32_trunc_sat_f64_u(bi)
	z = base.I32_wrap_i64(av)
	if z != 0 {
		goto F
	}
	if fK != 0 {
		goto F
	}
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(r))) = dn
o:
	m.G0 = b + 1136
	return
a:
	return
ac:
	iF = Fn1760(m, d2, 72)
	a = m.M
	R = iF
	goto ad
ae:
	iJ = Fn1760(m, d7, d6)
	a = m.M
	S = iJ
	goto af
ag:
	ea = d8
	goto ah
e:
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cL
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = la
	if v&-129 != 67 {
		goto a0
	}
	gL = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+1104)) = gM
a1:
	gP = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = gP
	ap = *(*int64)(unsafe.Add(a, uint32(c)+1112))
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = ap
	gq = *(*float64)(unsafe.Add(a, uint32(c)+1040))
	if base.I32_wrap_i64(ap) != 0 {
		i = gq
		p = ap
		goto ak
	}
	bf = gq
	bk = ap
	goto v
aj:
	if v == 195 {
		goto e
	}
	if v != 67 {
		bf = gp
		bk = ao
		goto v
	}
	goto e
a0:
	gN = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = gO
	Fn694(m, c+1104, c+704)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto a1
al:
	w = bB
	goto am
an:
	bI = bC + w
	if bC < 4 {
		aG = w
		bJ = 374761393
		goto a2
	}
	aF = w
	et = 374761393
a3:
	eu = aF + 4
	iN = *(*int32)(unsafe.Add(a, uint32(e+4+aF)))
	ev = base.I32_rotl(iN*-1028477379+et, int32(17)) * 668265263
	if aF+8 <= bI {
		aF = eu
		et = ev
		goto a3
	}
	aG = eu
	bJ = ev
a2:
	if bI == aG {
		bK = bJ
		goto a4
	}
	iO = *(*int32)(unsafe.Add(a, uint32(e+aG)+4))
	ew = -1
	bK = base.I32_rotl(iO&int32(int64(ew<<(uint((bI-aG)<<3)%32))^int64(ew))*-1028477379+bJ, int32(17)) * 668265263
a4:
	ex = (int32(uint32(bK)>>15) ^ bK) * -2048144777
	ey = (int32(uint32(ex)>>13) ^ ex) * -1028477379
	q = int32(uint32(ey)>>16) ^ ey
	goto w
ao:
	ee = ed + w
	ef = 0
	bD = ef
	eg = ef
	bE = 374761393
	T = w + 2
a5:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(e+T+2))))
	ei = int32(int64(eh&255<<(uint(bD)%32)) | int64(eg))
	ej = bD + 8
	if ej != 32 {
		aE = ej
		bF = ei
		U = bE
		goto a6
	}
	ek = 0
	aE = ek
	bF = ek
	U = base.I32_rotl(ei*-1028477379+bE, int32(17)) * 668265263
a6:
	el = int32(uint32(eh) >> 8)
	if el == 0 {
		bG = aE
		bH = bF
		goto a7
	}
	em = int32(int64(el<<(uint(aE)%32)) | int64(bF))
	en = aE + 8
	if en == 32 {
		goto a8
	}
	bG = en
	bH = em
a7:
	if ee <= T {
		goto a9
	}
	eq = bG
	er = bH
	es = U
ba:
	bD = eq
	eg = er
	bE = es
	T = T + 2
	goto a5
a9:
	if bG == 0 {
		V = U
		goto j
	}
	V = base.I32_rotl(bH*-1028477379+U, int32(17)) * 668265263
	goto j
a8:
	eo = base.I32_rotl(em*-1028477379+U, int32(17)) * 668265263
	ep = 0
	if T < ee {
		eq = ep
		er = ep
		es = eo
		goto ba
	}
	V = eo
	goto j
G:
	if fd != 0 {
		goto c
	}
	goto b
H:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bb
	}
	fb = 2147483647
bc:
	if base.F64_ne(L, L) != 0 {
		goto bd
	}
	fc = fb
be:
	fd = fc
	goto G
ap:
	if aD != 5 {
		goto bf
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if eY == 0 {
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, _consts[58]))
	i4 = *(*int32)(unsafe.Add(a, uint32(e+i3+aH*24)+8))
	aM = e + 17 + i4
	eZ = eY
bg:
	i5 = *(*int32)(unsafe.Add(a, uint32(aM+-5)))
	if i5 != base.I32_trunc_sat_f64_u(i) {
		goto bh
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if i6&255 == 5 {
		goto c
	}
bh:
	e0 = eZ + -1
	if e0 == 0 {
		goto b
	}
	aM = aM + 12
	eZ = e0
	goto bg
d:
	if y == 0 {
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-i2), float64(20)), float64(1))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto H
	}
	fd = base.I32_trunc_sat_f64_s(L)
	goto G
aq:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if eH&8 != 0 {
		goto bi
	}
	if bM < 1 {
		goto b
	}
	W = x
bj:
	bN = e + W
	iR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if iR != q {
		goto bk
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if eI == base.I32_trunc_sat_f64_u(i) {
		y = W
		goto d
	}
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(bN+18))))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(eI)
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = cM
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cM
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = gR
	iS = Fn1850(m, c+624, c+608)
	a = m.M
	if iS != 0 {
		y = W
		goto d
	}
bk:
	eJ = W + 20
	if eJ < eB {
		W = eJ
		goto bj
	}
	goto b
ar:
	eE = eC
	goto as
bi:
	if eH&32 == 0 {
		goto bl
	}
	bO = e + x
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+19)))
	aJ = bP & 31
	eK = int32(1) << (uint(bP) % 32)
	if eK < 16 {
		aK = 0
		goto I
	}
	if 15 < uint32(aJ) {
		goto bm
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(aJ) % 32))
bn:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aK = base.I32_trunc_sat_f64_s(t)
I:
	bQ = int32(int64(bO) + int64(int32(20)<<(uint(bP)%32)))
	if aK == 0 {
		goto bo
	}
	base.MemoryFill(m, bQ, int32(0), aK)
bo:
	if bL < 1 {
		goto bp
	}
	aL = 0
bq:
	iT = *(*int32)(unsafe.Add(a, uint32(bO+aL*20)))
	eN = iT
br:
	X = eN & int32(int64(int32(2)<<(uint(aJ)%32))+int64(int32(-1)))
	if eK < 32769 {
		goto bs
	}
	eO = 2
	eP = bQ + int32(uint32(X)>>(uint(eO)%32))*20 + X<<(uint(eO)%32)&12
	iU = *(*int32)(unsafe.Add(a, uint32(eP)))
	if iU != 0 {
		goto K
	}
	eQ = aL + 1
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	bR = eQ
bt:
	if bR != bL {
		aL = bR
		goto bq
	}
bp:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	iX = iW & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(iX)
bl:
	eT = e + x
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+19)))
	eU = int32(int64(eT) + int64(int32(20)<<(uint(bS)%32)))
	eV = q
bu:
	Y = eV & int32(int64(int32(2)<<(uint(bS)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bS)%32) < 32769 {
		goto bv
	}
	eW = 2
	iY = *(*int32)(unsafe.Add(a, uint32(eU+int32(uint32(Y)>>(uint(eW)%32))*20+Y<<(uint(eW)%32)&12)))
	bT = iY
bw:
	if bT == 0 {
		goto b
	}
	bU = x + -20 + bT*20
	bV = e + bU
	i0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if i0 != q {
		goto bx
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if eX == base.I32_trunc_sat_f64_u(i) {
		y = bU
		goto d
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+18)))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cN
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cN
	gS = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = gT
	i1 = Fn1850(m, c+656, c+640)
	a = m.M
	if i1 != 0 {
		y = bU
		goto d
	}
bx:
	eV = Y + 1
	goto bu
J:
	if base.F64_lt(t, float64(0)) != 0 {
		goto by
	}
	eL = 2147483647
bz:
	if base.F64_ne(t, t) != 0 {
		goto bA
	}
	eM = eL
bB:
	aK = eM
	goto I
bm:
	t = base.F64_convert_i32_s(int32(10) << (uint(aJ) % 32))
	goto bn
by:
	eL = -2147483648
	goto bz
bA:
	eM = 0
	goto bB
bC:
	eS = aL + 1
	*(*uint16)(unsafe.Add(a, uint32(eR))) = uint16(eS)
	bR = eS
	goto bt
K:
	eN = X + 1
	goto br
bs:
	eR = bQ + X>>3*20 + X<<1&14
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if iV == 0 {
		goto bC
	}
	goto K
bv:
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(eU+Y>>3*20+Y<<1&14))))
	bT = iZ
	goto bw
bf:
	if aH == 1 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[58]))
	e2 = aH * 24
	e3 = e1 + e2
	e4 = e + e3
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e4)+6)))
	if 11 < uint32(aN) {
		goto bD
	}
	if aN == 0 {
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	bW = e + i7 + 8
	bX = 0
bE:
	i8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if i8 == q {
		goto bF
	}
	e5 = bX + 1
	if aN != e5 {
		bW = bW + 12
		bX = e5
		goto bE
	}
	goto b
L:
	ja = *(*int32)(unsafe.Add(a, uint32(e+e8+e2)+8))
	e9 = e + ja + e7*12
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa == base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(e9+5))))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cO
	gU = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = gV
	jb = Fn1850(m, c+688, c+672)
	a = m.M
	if jb == 0 {
		goto b
	}
	goto c
bF:
	e7 = bX + 1
	e8 = e1
	goto L
bD:
	e6 = Fn942(m, e3, aN, q)
	a = m.M
	if e6 == 0 {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[58]))
	e7 = e6
	e8 = i9
	goto L
bb:
	fb = -2147483648
	goto bc
bd:
	fc = 0
	goto be
aw:
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if g8&4294967167 != 67 {
		goto bG
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ha
bH:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(d))) = he
	goto x
av:
	jf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jf != 1 {
		goto bI
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g3
bJ:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(d))) = g7
	goto x
bI:
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g5
	Fn477(m, b+1120, b+528)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto bJ
bG:
	hb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hc
	Fn694(m, b+1120, b+544)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto bH
ax:
	if b2&-129 != 67 {
		goto bK
	}
	ft = b2 & 255
	switch ft + -67 {
	case 0:
		goto bL
	case 1, 2, 3, 4:
		goto bM
	case 5:
		goto bN
	default:
	}
	if ft == 195 {
		goto bO
	}
bM:
	Fn1758(m, 42, 37264)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	hg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hh
	Fn477(m, b+1120, b+368)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	lc = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	N = lc
	goto az
aA:
	gt = float64(0)
	gu = base.F64_trunc(N)
	if base.F64_eq(gu, gt) != 0 {
		bg = gt
		goto k
	}
	bg = gu
	goto k
aB:
	jm = Fn1760(m, fg, ff)
	a = m.M
	aa = jm
	goto aC
l:
	aq = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
aD:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bP
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto l
	}
bP:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	fk = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bQ:
	aq = base.I64_extend_i32_u(fk) | -2212217395085312
	goto y
aE:
	cV = 9221120237041090560
	goto aF
M:
	jn = 0
	fi = Fn1738(m, jn, 4)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = fi + jo
	cW = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(b4))) = base.F64_lt(n, float64(0))
	if uint64(cW) < 4294967296 {
		goto bR
	}
	fj = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = fj
	fk = fi
	goto bQ
bR:
	fj = 1
	goto bS
aG:
	cX = -2243003720663040
	goto aH
aI:
	ju = Fn1760(m, fn, fm)
	a = m.M
	ac = ju
	goto aJ
m:
	ar = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
aK:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto m
	}
bT:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	fr = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bU:
	ar = base.I64_extend_i32_u(fr) | -2212217395085312
	goto z
aL:
	c2 = 9221120237041090560
	goto aM
N:
	jv = 0
	fp = Fn1738(m, jv, 4)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = fp + jw
	c3 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.F64_lt(o, float64(0))
	if uint64(c3) < 4294967296 {
		goto bV
	}
	fq = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = fq
	fr = fp
	goto bU
bV:
	fq = 1
	goto bW
aN:
	c4 = -2243003720663040
	goto aO
p:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(d))) = hB
	goto A
bO:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dd
	de = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = au
	hw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hw
	Fn1000(m, b+1120, b+512, b+496, b+480)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hz
	goto p
bK:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(d))) = dc
	goto A
bL:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = da
	db = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	hu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	Fn632(m, b+1056, b+416, b+400, b+384)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto p
bN:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = as
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c8
	c9 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	hq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hq
	Fn990(m, b+1120, b+464, b+448, b+432)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ht
	goto p
aQ:
	if !(85 <= uint32(ae)) {
		af = 2
		goto n
	}
	if !(87 <= uint32(ae)) {
		af = 4
		goto n
	}
	if ae == 90 {
		goto bX
	}
	fx = 8
bY:
	if ae == 89 {
		goto bZ
	}
	fy = fx
b0:
	af = fy
	goto n
bX:
	fx = 4
	goto bY
bZ:
	fy = 2
	goto b0
D:
	if base.F64_lt(O, float64(0)) != 0 {
		goto b1
	}
	fz = 2147483647
b2:
	if base.F64_ne(O, O) != 0 {
		goto b3
	}
	fA = fz
b4:
	b8 = fA
	goto aS
aR:
	if b7*af+aS <= aT {
		fB = b7
		goto aT
	}
	j = bh
	goto f
b1:
	fz = -2147483648
	goto b2
b3:
	fA = 0
	goto b4
E:
	if base.F64_lt(j, float64(0)) != 0 {
		goto b5
	}
	fC = 2147483647
b6:
	if base.F64_ne(j, j) != 0 {
		goto b7
	}
	fD = fC
b8:
	b9 = fD
	goto C
b5:
	fC = -2147483648
	goto b6
b7:
	fD = 0
	goto b8
aW:
	jJ = Fn1760(m, fG, fF)
	a = m.M
	aV = jJ
	goto aX
aY:
	fJ = fH
	goto aZ
F:
	if z != 1 {
		goto b9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	if av != 1 {
		goto ca
	}
	gv = bi
	gw = bi
cb:
	gx = base.F64_sub(gw, gv)
	if base.F64_ne(gx, gx) != 0 {
		goto cc
	}
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = do
	dp = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dp
	hU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hU
	Fn703(m, b+1120, b+16, b)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hX
cd:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(r))) = hZ
	goto o
b9:
	if z&-129 != 67 {
		goto ce
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = ag + fK
	fL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fL != -1 {
		ce = fL
		goto O
	}
	bj = float64(0)
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ag+(jP-aX)+-4)))
	if aY < 0 {
		k = bj
		goto g
	}
	if 83 <= uint32(z) {
		goto cf
	}
	aZ = 1
P:
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if -1 < cc {
		goto cg
	}
	if aY < aX {
		k = bj
		goto g
	}
	P = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aY-aX), base.F64_convert_i32_u(aZ)))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cd = base.I32_trunc_sat_f64_s(P)
ch:
	if cd < 0 {
		k = bj
		goto g
	}
	fP = cd
ci:
	k = base.F64_convert_i32_u(fP)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto R
	}
	ce = base.I32_trunc_sat_f64_s(k)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	u = base.F64_add(base.F64_convert_i32_s(ce), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = u
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto S
	}
	a0 = base.I32_trunc_sat_f64_s(u)
cj:
	fU = a0 + 12
	if uint32(fU) < 8193 {
		goto ck
	}
	jQ = m.G0
	A = jQ - 32
	m.G0 = A
	ah = fU
T:
	jR = *(*int32)(unsafe.Add(a, _consts[6]))
	if jR != 0 {
		goto cl
	}
	Fn1762(m)
	a = m.M
	goto T
ca:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hR
	Fn489(m, b+1120, b+48)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hT
	lf = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Fn489(m, b+1104, b+32)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	gv = lg
	gw = lf
	goto cb
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4657935875538157568
	goto cd
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	a9 = a8 + cs
	kC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	l = base.F64_convert_i32_s(ba)
	gy = base.F64_mul(l, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = gy
	ct = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	gz = base.F64_abs(l)
	if base.F64_lt(gy, base.F64_convert_i32_s(kC)) == 0 {
		cB = cs
		goto V
	}
	if base.F64_lt(gz, float64(9.223372036854776e+18)) != 0 {
		f9 = ba
		goto cm
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		f8 = 0
		goto cn
	}
	gA = float64(4.294967296e+09)
	cF = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), gA)), l)
	if base.F64_lt(cF, float64(0)) != 0 {
		goto co
	}
	gB = cF
cp:
	f8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gB))
cn:
	f9 = f8
cm:
	Q = base.F64_add(base.F64_convert_i32_s(f9<<(uint(ct)%32)), float64(6))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bb = base.I32_trunc_sat_f64_s(Q)
cq:
	if uint32(bb) < 8193 {
		goto cr
	}
	kD = m.G0
	G = kD - 32
	m.G0 = G
	ak = bb
X:
	kE = *(*int32)(unsafe.Add(a, _consts[6]))
	if kE != 0 {
		goto cs
	}
	Fn1762(m)
	a = m.M
	goto X
ce:
	ko = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(fZ<<1)+uint32(_consts[2]))))
	co = fZ * 12
	F = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3])))
	kp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[4])))
	if uint32(kp) <= uint32(F) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))) = F + a4
	kq = *(*int32)(unsafe.Add(a, _consts[5]))
	kr = -2
	*(*uint8)(unsafe.Add(a, uint32(kq+int32(uint32(F)>>4)))) = uint8(kr)
	if a4 == 0 {
		f0 = F
		goto Y
	}
	ks = 0
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kt+F, ks, a4)
	cp = F
cu:
	f1 = 2147483647
	if uint32(cp) < uint32(f1) {
		goto cv
	}
	cq = f1
cw:
	f2 = fY + cq
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f2))) = 2147483648000
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = gs
	ic = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ig
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(f4<<1)+uint32(_consts[2]))))
	cr = f4 * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	kv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	if uint32(kv) <= uint32(a5) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3]))) = a5 + f5
	kw = *(*int32)(unsafe.Add(a, _consts[5]))
	kx = 72
	*(*uint8)(unsafe.Add(a, uint32(kw+int32(uint32(a5)>>4)))) = uint8(kx)
	a6 = a5
cy:
	kz = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = f6 + a6
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = kz
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 4
	f7 = a6 + 16
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(a7))) = f3
	base.MemoryFill(m, f6+f7, int32(0), int32(32))
	dI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dI
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a6)
	ih = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(s)))
	il = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ij
	in = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	kA = Fn519(m, cq, b+144, b+128, b+112, 0, b+96, b+80)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	cs = kA
	a8 = fY
	goto U
cf:
	if !(85 <= uint32(z)) {
		aZ = 2
		goto P
	}
	if uint32(z) < 87 {
		goto cz
	}
	fM = 8
cA:
	aZ = fM
	goto P
cz:
	fM = 4
	goto cA
Q:
	if base.F64_lt(P, float64(0)) != 0 {
		goto cB
	}
	fN = 2147483647
cC:
	if base.F64_ne(P, P) != 0 {
		goto cD
	}
	fO = fN
cE:
	cd = fO
	goto ch
cg:
	if cc*aZ+aX <= aY {
		fP = cc
		goto ci
	}
	k = bj
	goto g
cB:
	fN = -2147483648
	goto cC
cD:
	fO = 0
	goto cE
R:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cF
	}
	fQ = 2147483647
cG:
	if base.F64_ne(k, k) != 0 {
		goto cH
	}
	fR = fQ
cI:
	ce = fR
	goto O
cF:
	fQ = -2147483648
	goto cG
cH:
	fR = 0
	goto cI
S:
	if base.F64_lt(u, float64(0)) != 0 {
		goto cJ
	}
	fS = 2147483647
cK:
	if base.F64_ne(u, u) != 0 {
		goto cL
	}
	fT = fS
cM:
	a0 = fT
	goto cj
cJ:
	fS = -2147483648
	goto cK
cL:
	fT = 0
	goto cM
h:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto cN
	}
	cm = fW
cO:
	cn = ag + cm
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cn))) = fX
	ia = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ib
	km = Fn615(m, cm, b+64)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	cs = km
	a8 = ag
	goto U
ck:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0+19)>>3))+uint32(_consts[122]))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[2]))))
	ci = fV * 12
	C = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[4])))
	if uint32(j4) <= uint32(C) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))) = C + a2
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[5]))
	j7 = 254
	*(*uint8)(unsafe.Add(a, uint32(j6+int32(uint32(C)>>4)))) = uint8(j7)
	if a2 == j5 {
		aj = C
		goto h
	}
	base.MemoryFill(m, ag+C, int32(0), a2)
	aj = C
	goto h
cQ:
	aj = ch
	goto h
cR:
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = j1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	h4 = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(h4) >> 20)
	j2 = *(*int32)(unsafe.Add(a, _consts[124]))
	j3 = Fn1732(m, j2, 33561946, A)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = A + 32
	goto cQ
cS:
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[3]))) = B + a1
	jW = *(*int32)(unsafe.Add(a, _consts[5]))
	jX = -2
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(B)>>4)))) = uint8(jX)
	if a1 == 0 {
		ch = B
		goto q
	}
	jY = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jZ+B, jY, a1)
	ch = B
	goto q
cl:
	jS = 0
	h0 = *(*int64)(unsafe.Add(a, _consts[125]))
	h1 = *(*int64)(unsafe.Add(a, _consts[126]))
	dq = h0 + h1
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	h2 = *(*int64)(unsafe.Add(a, _consts[128]))
	if h2 < 51 {
		bp = bn
		goto cT
	}
	h3 = *(*int64)(unsafe.Add(a, _consts[129]))
	dr = h3 << 1
	ds = 134217728
	if dr < ds {
		goto cU
	}
	bo = ds
cV:
	if bn < bo {
		goto cW
	}
	dt = bn
cX:
	bp = dt
cT:
	du = 134217728
	dv = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(dv) < uint64(du) {
		goto cY
	}
	aw = 0
cZ:
	dw = 1048576
	if uint64(dw) < uint64(aw) {
		goto c0
	}
	dx = dw
c1:
	if uint64(aw) < uint64(bp) {
		goto c2
	}
	dy = bp
c3:
	if dq < dy {
		goto c4
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, dq)
	a = m.M
c4:
	if uint32(ah) < 8193 {
		goto c5
	}
	jT = Fn1782(m, ah, 0)
	a = m.M
	ch = jT
	goto q
cU:
	bo = dr
	goto cV
cW:
	dt = bo
	goto cX
cY:
	aw = int64(uint64(du-dv) >> 2)
	goto cZ
c0:
	dx = aw
	goto c1
c2:
	dy = dx
	goto c3
c5:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[122]))))
	jU = Fn1780(m, cf)
	a = m.M
	if jU == 0 {
		goto cR
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[2]))))
	cg = cf * 12
	B = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[3])))
	jV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[4])))
	if uint32(jV) <= uint32(B) {
		ah = a1
		goto T
	}
	goto cS
cP:
	j8 = m.G0
	D = j8 - 32
	m.G0 = D
	ai = a2
Z:
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if j9 != 0 {
		goto c6
	}
	Fn1762(m)
	a = m.M
	goto Z
c7:
	aj = cl
	goto h
c8:
	ki = 0
	kj = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = kj
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	h9 = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(h9) >> 20)
	kk = *(*int32)(unsafe.Add(a, _consts[124]))
	kl = Fn1732(m, kk, 33561946, D)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = D + 32
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[3]))) = E + a3
	ke = *(*int32)(unsafe.Add(a, _consts[5]))
	kf = -2
	*(*uint8)(unsafe.Add(a, uint32(ke+int32(uint32(E)>>4)))) = uint8(kf)
	if a3 == 0 {
		cl = E
		goto r
	}
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kh+E, kg, a3)
	cl = E
	goto r
c6:
	ka = 0
	h5 = *(*int64)(unsafe.Add(a, _consts[125]))
	h6 = *(*int64)(unsafe.Add(a, _consts[126]))
	dz = h5 + h6
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	h7 = *(*int64)(unsafe.Add(a, _consts[128]))
	if h7 < 51 {
		bs = bq
		goto da
	}
	h8 = *(*int64)(unsafe.Add(a, _consts[129]))
	dA = h8 << 1
	dB = 134217728
	if dA < dB {
		goto db
	}
	br = dB
dc:
	if bq < br {
		goto dd
	}
	dC = bq
de:
	bs = dC
da:
	dD = 134217728
	dE = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(dE) < uint64(dD) {
		goto df
	}
	ax = 0
dg:
	dF = 1048576
	if uint64(dF) < uint64(ax) {
		goto dh
	}
	dG = dF
di:
	if uint64(ax) < uint64(bs) {
		goto dj
	}
	dH = bs
dk:
	if dz < dH {
		goto dl
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, dz)
	a = m.M
dl:
	if uint32(ai) < 8193 {
		goto dm
	}
	kb = Fn1782(m, ai, 0)
	a = m.M
	cl = kb
	goto r
db:
	br = dA
	goto dc
dd:
	dC = br
	goto de
df:
	ax = int64(uint64(dD-dE) >> 2)
	goto dg
dh:
	dG = ax
	goto di
dj:
	dH = dG
	goto dk
dm:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[122]))))
	kc = Fn1780(m, cj)
	a = m.M
	if kc == 0 {
		goto c8
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[2]))))
	ck = cj * 12
	E = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[3])))
	kd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[4])))
	if uint32(kd) <= uint32(E) {
		ai = a3
		goto Z
	}
	goto c9
cN:
	cm = aj
	goto cO
Y:
	cp = f0
	goto cu
ct:
	ku = Fn1760(m, a4, ko)
	a = m.M
	f0 = ku
	goto Y
cv:
	cq = cp
	goto cw
cx:
	ky = Fn1760(m, f5, 72)
	a = m.M
	a6 = ky
	goto cy
V:
	if base.F64_lt(gz, float64(9.223372036854776e+18)) != 0 {
		gg = ba
		goto dn
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		gf = 0
		goto do
	}
	gC = float64(4.294967296e+09)
	cG = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), gC)), l)
	if base.F64_lt(cG, float64(0)) != 0 {
		goto dp
	}
	gD = cG
dq:
	gf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gD))
do:
	gg = gf
dn:
	gh = a8 + cB
	gi = gg << (uint(ct) % 32)
	if gi == 0 {
		goto dr
	}
	base.MemoryCopy(m, gh+4, a9+12, gi)
dr:
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_s(cB)
	*(*int32)(unsafe.Add(a, uint32(gh))) = ba
	if ct == 0 {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 67
	goto o
co:
	gB = base.F64_add(cF, gA)
	goto cp
W:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto dt
	}
	ga = 2147483647
du:
	if base.F64_ne(Q, Q) != 0 {
		goto dv
	}
	gb = ga
dw:
	bb = gb
	goto cq
dt:
	ga = -2147483648
	goto du
dv:
	gb = 0
	goto dw
i:
	gd = 2147483647
	if uint32(am) < uint32(gd) {
		goto dx
	}
	ge = gd
dy:
	cB = ge
	goto V
cr:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+7)>>3))+uint32(_consts[122]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(gc<<1)+uint32(_consts[2]))))
	cx = gc * 12
	I = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3])))
	kR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[4])))
	if uint32(kR) <= uint32(I) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[3]))) = I + bd
	kS = 0
	kT = *(*int32)(unsafe.Add(a, _consts[5]))
	kU = 254
	*(*uint8)(unsafe.Add(a, uint32(kT+int32(uint32(I)>>4)))) = uint8(kU)
	if bd == kS {
		am = I
		goto i
	}
	base.MemoryFill(m, a8+I, int32(0), bd)
	am = I
	goto i
dA:
	am = cw
	goto i
dB:
	kN = 0
	kO = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = kO
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	iu = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iu) >> 20)
	kP = *(*int32)(unsafe.Add(a, _consts[124]))
	kQ = Fn1732(m, kP, 33561946, G)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = G + 32
	goto dA
dC:
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3]))) = H + bc
	kJ = *(*int32)(unsafe.Add(a, _consts[5]))
	kK = -2
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(H)>>4)))) = uint8(kK)
	if bc == 0 {
		cw = H
		goto s
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kM+H, kL, bc)
	cw = H
	goto s
cs:
	kF = 0
	iq = *(*int64)(unsafe.Add(a, _consts[125]))
	ir = *(*int64)(unsafe.Add(a, _consts[126]))
	dJ = iq + ir
	bt = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	is = *(*int64)(unsafe.Add(a, _consts[128]))
	if is < 51 {
		bv = bt
		goto dD
	}
	it = *(*int64)(unsafe.Add(a, _consts[129]))
	dK = it << 1
	dL = 134217728
	if dK < dL {
		goto dE
	}
	bu = dL
dF:
	if bt < bu {
		goto dG
	}
	dM = bt
dH:
	bv = dM
dD:
	dN = 134217728
	dO = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(dO) < uint64(dN) {
		goto dI
	}
	ay = 0
dJ:
	dP = 1048576
	if uint64(dP) < uint64(ay) {
		goto dK
	}
	dQ = dP
dL:
	if uint64(ay) < uint64(bv) {
		goto dM
	}
	dR = bv
dN:
	if dJ < dR {
		goto dO
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, dJ)
	a = m.M
dO:
	if uint32(ak) < 8193 {
		goto dP
	}
	kG = Fn1782(m, ak, 0)
	a = m.M
	cw = kG
	goto s
dE:
	bu = dK
	goto dF
dG:
	dM = bu
	goto dH
dI:
	ay = int64(uint64(dN-dO) >> 2)
	goto dJ
dK:
	dQ = ay
	goto dL
dM:
	dR = dQ
	goto dN
dP:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[122]))))
	kH = Fn1780(m, cu)
	a = m.M
	if kH == 0 {
		goto dB
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[2]))))
	cv = cu * 12
	H = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	kI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[4])))
	if uint32(kI) <= uint32(H) {
		ak = bc
		goto X
	}
	goto dC
dz:
	kV = m.G0
	J = kV - 32
	m.G0 = J
	al = bd
aa:
	kW = *(*int32)(unsafe.Add(a, _consts[6]))
	if kW != 0 {
		goto dQ
	}
	Fn1762(m)
	a = m.M
	goto aa
dR:
	am = cA
	goto i
dS:
	k5 = 0
	k6 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = k6
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	iz = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(iz) >> 20)
	k7 = *(*int32)(unsafe.Add(a, _consts[124]))
	k8 = Fn1732(m, k7, 33561946, J)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = J + 32
	goto dR
dT:
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3]))) = K + be
	k1 = *(*int32)(unsafe.Add(a, _consts[5]))
	k2 = -2
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(K)>>4)))) = uint8(k2)
	if be == 0 {
		cA = K
		goto t
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, k4+K, k3, be)
	cA = K
	goto t
dQ:
	kX = 0
	iv = *(*int64)(unsafe.Add(a, _consts[125]))
	iw = *(*int64)(unsafe.Add(a, _consts[126]))
	dS = iv + iw
	bw = int64(*(*uint32)(unsafe.Add(a, _consts[127])))
	ix = *(*int64)(unsafe.Add(a, _consts[128]))
	if ix < 51 {
		by = bw
		goto dU
	}
	iy = *(*int64)(unsafe.Add(a, _consts[129]))
	dT = iy << 1
	dU = 134217728
	if dT < dU {
		goto dV
	}
	bx = dU
dW:
	if bw < bx {
		goto dX
	}
	dV = bw
dY:
	by = dV
dU:
	dW = 134217728
	dX = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(dX) < uint64(dW) {
		goto dZ
	}
	az = 0
d0:
	dY = 1048576
	if uint64(dY) < uint64(az) {
		goto d1
	}
	dZ = dY
d2:
	if uint64(az) < uint64(by) {
		goto d3
	}
	d0 = by
d4:
	if dS < d0 {
		goto d5
	}
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	Fn1781(m, dS)
	a = m.M
d5:
	if uint32(al) < 8193 {
		goto d6
	}
	kY = Fn1782(m, al, 0)
	a = m.M
	cA = kY
	goto t
dV:
	bx = dT
	goto dW
dX:
	dV = bx
	goto dY
dZ:
	az = int64(uint64(dW-dX) >> 2)
	goto d0
d1:
	dZ = az
	goto d2
d3:
	d0 = dZ
	goto d4
d6:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[122]))))
	kZ = Fn1780(m, cy)
	a = m.M
	if kZ == 0 {
		goto dS
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[2]))))
	cz = cy * 12
	K = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	if uint32(k0) <= uint32(K) {
		al = be
		goto aa
	}
	goto dT
dx:
	ge = am
	goto dy
dp:
	gD = base.F64_add(cG, gC)
	goto dq
ds:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	goto o
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn518(m, b+176, b+160, b+144, b+128, b+112)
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
	aw = Fn615(m, w, b+80)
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
	bf = Fn1760(m, aA, 0)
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
	bp = Fn1760(m, aI, 0)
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
	aO = Fn519(m, aN, b+64, b+48, b+32, l6, b+16, b)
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
	bA = Fn1760(m, aS, 0)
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
	a3 = Fn1760(m, am, 0)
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
	au = Fn614(m, as, b+96)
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(al)+int64(int32(19))))>>3))+uint32(_consts[122]))))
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
	a8 = Fn1760(m, t, 0)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(az)+int64(int32(19))))>>3))+uint32(_consts[122]))))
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
	bk = Fn1760(m, y, 0)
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aH)+int64(int32(19))))>>3))+uint32(_consts[122]))))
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
	bu = Fn1760(m, C, 0)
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aR)+int64(int32(19))))>>3))+uint32(_consts[122]))))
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
	bF = Fn1760(m, H, 0)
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
func Fn1127(m *base.Module) {
	return
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, i, u, q, v, r, d, w, x, j, y, c, z int32
	var s, e, A, t, B, f, b, g, h, C, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
e:
	if q != 0 {
		k = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(r-d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	return x
a:
	return k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i + u
	q = 0
	goto e
f:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if y < j {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	c = 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+c+-1))))
	if z == 10 {
		goto h
	}
	s = c + -1
	if l1+s != 0 {
		c = s
		goto g
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, g, f, b)
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + b
	k = h + b
	goto a
h:
	e = l1 + c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	if uint32(t) < uint32(e) {
		k = t
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = e + l0
	b = 0 - c
	g = B
	h = e
	goto b
}

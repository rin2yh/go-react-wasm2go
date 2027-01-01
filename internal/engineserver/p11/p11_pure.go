package p11

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p10"
	"math"
	"unsafe"
)

func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var di, b, dj, dk, K, aH, aI, L, r, dl, dm, dn, do, e, dp, s int32
	var aJ, aK, dq, aL, dr, aM, aN, ds, d, dt, aO, du, aP, aQ, dv, dw int32
	var dx, aR, dy, aS, aT, dz, dA, dB, aU, aV, dC, dD, dE, aW, dF, dG int32
	var dH, dI, dJ, dK, dL, N, dM, dN, dO, t, dP, o, l, dQ, i, aX int32
	var aY, dR, u, O, dS, dT, dU, v, dV, dW, dX, dY, dZ, aZ, d0, P int32
	var d1, d2, d3, w, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var a0, eg, eh, ei, a1, ej, Q, ek, el, em, x, en, eo, ep, eq, er int32
	var a2, es, et, eu, ev, ew, a3, R, ex, ey, ez, y, eA, eB, eC, eD int32
	var eE, eF, a4, eG, a5, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, S int32
	var eR, eS, eT, z, p, n, eU, j, a6, a7, eV, A, eW, eX, eY, eZ int32
	var e0, e1, a8, a9, e2, ba, e3, e4, e5, e6, e7, e8, e9, bb, fa, fb int32
	var fc, T, U, V, fd, fe, ff, fg, fh, fi, fj, fk, fl, W, fm, fn int32
	var fo, B, fp, bc, bd, be, X, C, fq, fr, fs, q, D, bf, ft, bg int32
	var fu, Y, bh, bi, fv, fw, bj, fx, fy, fz, fA, fB, fC, fD, bk, fE int32
	var fF, fG, Z, fH, fI, fJ, E, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var bl, fT, bm, fU, fV, fW, fX, bn, fY, fZ, f0, aa, f1, f2, f3, F int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bo, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, bp, gr, ab, gs, gt, gu, G, gv, gw int32
	var gx int32
	var c, bq, br, gy, gz, bs, gA, gB, gC, gD, bt, bu, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, ac, bv, bw, gO, gP, bx, gQ, gR, gS, by int64
	var bz, gT, gU, bA, gV, gW, ad, bB, bC, gX, gY, ae, gZ, g0, bD, g1 int64
	var bE, bF, g2, g3, bG, g4, g5, g6, g7, g8, bH, g9, ha, af, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, ag, hp, hq, hr int64
	var ah, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, f, bI, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, bJ, h3, h4, h5, ai, h6, h7, h8 int64
	var aj, h9, ia, ib, ic, id, ie, ig, bK, ih, ii, ij, ik, il, im, in int64
	var io, ip, bL, iq, ir, is, bM, it, iu, iv, iw, ix, ak, iy, iz, iA int64
	var al, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, bN, g, bO, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, bP, i6, i7, i8, i9, ja, jb, bQ, jc, jd, je, jf, jg int64
	var jh, ji, jj, bR, jk, jl, jm, jn, jo, bS, bT, jp, jq, bU, jr, bV int64
	var js, jt, am, bW, bX, ju, jv, bY, jw, jx, jy, jz, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, an, jR, bZ int64
	var jS, jT, jU, jV, jW, b0, b1, jX, jY, jZ, j0, k, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, b2, kj int64
	var kk, b3, kl, km, kn, ko, kp, kq, b4, b5, kr, ks, kt, ku, kv, kw int64
	var kx, ky, kz, kA, H, b6, kB, kC, ao, kD, kE, b7, kF, kG, kH, b8 int64
	var b9, ca, cb, cc, I, cd, ce, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, kW, kX, kY, cf, kZ, k0, k1, k2, k3, k4, cg int64
	var k5, k6, k7, k8, k9, la, lb, lc, ap, ch, ld, le, ci, lf, lg, lh int64
	var li, lj, lk, cj, ll, lm, ln, lo, lp, lq, aq, lr, ls, lt, ar, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, J, ck, cl, lG, lH int64
	var lI, lJ, lK, cm, cn, lL, lM, as, co, lN, lO, cp, lP, lQ, lR, lS int64
	var lT, lU, cq, lV, lW, lX, lY, lZ, l8, at, l9, ma, mb, au, mc, md int64
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, cr, mo, mp, mq, mr, ms int64
	var mt, cs, mu, mv, mw, mx, my, mz, mA, mB, mC, ct, mD, mE, mF, mG int64
	var cu, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, av, mT, mU int64
	var mV, aw, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, cv int64
	var m6, m7, cw, cx, m8, m9, na, nb, cy, cz, cA, cB, ax, nc, nd, ne float64
	var nf, ng, cC, cD, cE, cF, ay, nh, ni, cG, cH, cI, cJ, az, nj, nk float64
	var cK, cL, cM, cN, aA, nl, nm, nn, no, cO, cP, cQ, cR, aB, np, nq float64
	var nr, cS, cT, cU, cV, aC, ns, nt, nu, nv, nw, nx, cW, cX, cY, cZ float64
	var aD, h, ny, nz, c0, nA, c1, nB, c2, c3, c4, c5, c6, aE, nC, nD float64
	var c7, nE, c8, nF, c9, da, db, dc, dd, aF, nG, nH, nI, nJ, de, df float64
	var dg, dh, aG float64
	di = m.G0
	b = di - 7280
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dj-(b+3136)) < 131073 {
		goto E
	}
	Fn474(m, b+3136)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[2]))))
	L = aH * 12
	r = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(dl) <= uint32(r) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = r + aI
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = 37
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(r)>>4)))) = uint8(dn)
	e = r
Y:
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dp+e))) = l2
	s = e + 32
	aJ = 0
Z:
	aK = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = dq + s
	*(*uint8)(unsafe.Add(a, uint32(aL+-16))) = uint8(aK)
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(aL+-24))) = bq
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = dr + s
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(aM+-8))) = bq
	aN = aJ + 2
	if 2 != aN {
		s = s + 32
		aJ = aN
		goto Z
	}
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ds+e)+4)) = 2
	d = K + e
	m6 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = m6
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(br)
	if uint32(base.I32_wrap_i64(br)) < 3 {
		goto i
	}
	dt = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	if aO == dt {
		goto i
	}
	if uint32(e) < uint32(aO) {
		goto aa
	}
	du = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = int32(uint32(e) >> 5)
	aQ = du + aP&134217472 + aP&224
	gy = *(*int64)(unsafe.Add(a, uint32(aQ)))
	gz = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	if gy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(gz^-1) == 0 {
		goto i
	}
aa:
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(dv+int32(uint32(e)>>9)))) = uint8(dw)
i:
	m7 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = m7
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(bs)
	if uint32(base.I32_wrap_i64(bs)) < 3 {
		goto j
	}
	dx = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR == dx {
		goto j
	}
	if uint32(e) < uint32(aR) {
		goto ab
	}
	dy = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = int32(uint32(e) >> 5)
	aT = dy + aS&134217472 + aS&224
	gA = *(*int64)(unsafe.Add(a, uint32(aT)))
	gB = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	if gA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(gB^-1) == 0 {
		goto j
	}
ab:
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(e)>>9)))) = uint8(dA)
j:
	gC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gD
	Fn2110(m, b+3120, b+2608, 100816, 1205064)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l5)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bu != 1 {
		goto ac
	}
	if bt != 1 {
		goto f
	}
	if base.F64_ne(cw, cx) != 0 {
		goto f
	}
d:
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gg == 0 {
		goto ad
	}
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
g:
	m.G0 = b + 7280
	return
a:
	return
X:
	do = Fn2003(m, aI, 37)
	a = m.M
	e = do
	goto Y
F:
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gx == 0 {
		goto ae
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m5
	goto g
b:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = m3
	goto F
k:
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	mH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mM
	Fn280(m, b+5232, gn, b+112, b+96, b+80)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mO
	Fn2110(m, b+3008, b+64, 73776, 1206792)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	nI = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	bp = base.B2i32(mP != 1) | base.F64_ne(nI, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(bp)
	if bp != 1 {
		goto af
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mR
	Fn2110(m, b+2976, b+48, 73776, 1206864)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.B2i32(mS != 1) | base.F64_ne(nJ, float64(13)))
af:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = av
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mT
	if 1 < uint64(av+-1) {
		goto ag
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto G
	}
	goto b
ah:
	Fn2001(m, 42, 72808)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2001(m, 42, 72808)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2001(m, 42, 73624)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2001(m, 42, 72808)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2001(m, 42, 72808)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2001(m, 42, 72808)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gJ
	Fn2110(m, b+3088, b+2560, 89512, 1205136)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gN
	Fn2110(m, b+5232, b+2544, 89536, 1205208)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ac
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ac
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	aW = base.I32_trunc_sat_f64_u(m8)
	bw = ac & 4294967295
	if bw != 7 {
		goto am
	}
	if aW == 0 {
		goto an
	}
am:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gP
	Fn2110(m, b+5232, b+2528, 73776, 1205280)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bx
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gQ
	if bx != 1 {
		goto d
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_ne(m9, float64(3)) != 0 {
		goto d
	}
an:
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gS
	Fn2110(m, b+5232, b+2512, 101312, 1205352)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bz
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bz
	Fn268(m, b+3056, dH, b+2496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	gT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gU
	Fn277(m, b+3040, dJ, b+2480)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3112)))
	if bA != 7 {
		goto I
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(na) != 0 {
		goto I
	}
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gW
	Fn2110(m, b+5232, b+1408, 101184, 1205424)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bB
	if base.I32_wrap_i64(ad) != 7 {
		goto J
	}
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(nb) != 0 {
		goto J
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bC+-1) {
		goto ao
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto l
	}
m:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bH+-1) {
		goto ap
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto K
	}
	goto k
ac:
	aU = base.I32_wrap_i64(bt)
	aV = base.I32_wrap_i64(bu)
	if aV&-129 != 67 {
		goto aq
	}
	if aU&-129 == 67 {
		goto ar
	}
aq:
	if aV != aU {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cw) != base.I32_trunc_sat_f64_u(cx) {
		goto f
	}
	goto d
ar:
	gE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gH
	dC = Fn2093(m, b+2592, b+2576)
	a = m.M
	if dC != 0 {
		goto d
	}
	goto f
c:
	lL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lM
	Fn2110(m, b+5232, b+864, 88680, 1211904)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = as
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = co
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l5))) = co
	if base.I32_wrap_i64(as) == 7 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4607182418800017408
at:
	lN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lO
	Fn2110(m, b+5232, b+848, 88688, 1211976)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cp
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lP
	if base.I32_wrap_i64(cp) != 1 {
		goto au
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lR
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(nE, float64(-1))
	lU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lU
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cq
	if base.I32_wrap_i64(cq) == 0 {
		goto ai
	}
	lV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lY
	Fn727(m, b+5232, b+816, 88688, b+800, 1212048, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	c8 = float64(0)
	nF = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.F64_eq(nF, c8) != 0 {
		goto aw
	}
	c9 = c8
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c9
ay:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = at
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = l9
	if 1 < uint64(at+-1) {
		goto az
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto L
	}
n:
	mm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mn
	Fn2110(m, b+5232, b+688, 88832, 1212120)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cr
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mo
	if base.I32_wrap_i64(cr) != 1 {
		goto aA
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mq
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_add(nG, float64(-1))
	mt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = mt
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cs
	if base.I32_wrap_i64(cs) == 0 {
		goto ah
	}
	mu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mx
	Fn727(m, b+5232, b+656, 88832, b+640, 1212192, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mB
	Fn2110(m, b+5232, b+624, 88832, 1212264)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mC
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bo = base.B2i32(ct == 1) & base.F64_eq(nH, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(bo)
	if bo != 1 {
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	mD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mE
	Fn288(m, b+5232, ge, b+608)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto d
e:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kY
	Fn2110(m, b+5232, b+1728, 88688, 1211400)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cf
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kZ
	if base.I32_wrap_i64(cf) != 1 {
		goto aC
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k1
aD:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = k4
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_add(ny, float64(-1))
	if base.I32_wrap_i64(cg) == 0 {
		goto ak
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k8
	Fn727(m, b+5232, b+1696, 88688, b+1680, 1211472, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lc
	Fn2110(m, b+5232, b+1664, 88680, 1211544)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ch
	if base.I32_wrap_i64(ap) == 7 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4607182418800017408
aF:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = le
	Fn2110(m, b+5232, b+1648, 88688, 1211616)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ci
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lf
	if base.I32_wrap_i64(ci) != 1 {
		goto aG
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lh
aH:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lk
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	nA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(nA, float64(-1))
	if base.I32_wrap_i64(cj) == 0 {
		goto aj
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lo
	Fn727(m, b+5232, b+1616, 88688, b+1600, 1211688, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	c1 = float64(0)
	nB = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.F64_eq(nB, c1) != 0 {
		goto aI
	}
	c2 = c1
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c2
aK:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lr
	if 1 < uint64(aq+-1) {
		goto aL
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto M
	}
o:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lF
	Fn2110(m, b+5232, b+1488, 89480, 1211760)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = J
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ck
	if J == 0 {
		goto H
	}
	if J != 7 {
		goto aM
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(nC) == 0 {
		goto H
	}
aM:
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = Fn1981(m, fR, 6)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = bl + fT
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bm))) = fS + 304
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bl)
	cl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cl
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lI
	Fn1324(m, b+5232, b+1472, b+1456)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lK
	Fn2110(m, b+5232, b+1440, 89480, 1211832)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	Fn1322(m, b+5232, b+1424)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto c
h:
	if bA == 0 {
		goto al
	}
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b2
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kk
	b3 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b2
	Fn727(m, b+3024, b+2032, 73776, b+2016, 1211112, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	kl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kq
	Fn280(m, b+5232, fh, b+2000, b+1984, b+1968)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = b5
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b4
	Fn727(m, b+5232, b+1952, 89712, b+1936, 1211184, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ky
	Fn166(m, b+5232, b+1920, b+1904)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kA
	Fn2110(m, b+5232, b+1888, 88544, 1211256)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = H
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = H
	if 1 < uint64(H+-1) {
		goto aN
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto N
	}
	goto e
O:
	Fn2001(m, 42, 73624)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn2001(m, 42, 72808)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2001(m, 42, 72808)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	jn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jo
	Fn2110(m, b+5232, b+2464, 88856, 1210752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bS
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jq
	Fn2110(m, b+5232, b+2448, 73776, 1210824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bU
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jr
	if bU != 1 {
		goto aQ
	}
	nr = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.F64_eq(nr, float64(4)) != 0 {
		goto e
	}
aQ:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bV+-1) {
		goto aR
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto p
	}
	goto h
J:
	h0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h1
	Fn2110(m, b+5232, b+1392, 73776, 1209960)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = h2
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	nj = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	a1 = base.B2i32(bJ != 1) | base.F64_ne(nj, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(a1)
	if a1 != 1 {
		goto aS
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h4
	Fn2110(m, b+3008, b+1376, 73776, 1210032)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(base.B2i32(h5 != 1) | base.F64_ne(nk, float64(13)))
aS:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ai
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h6
	if 1 < uint64(ai+-1) {
		goto aT
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto P
	}
	goto c
aU:
	hy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hz
	Fn2110(m, b+3024, b+528, 88856, 1206936)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	hA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hF
	Fn280(m, b+5232, d7, b+512, b+496, b+480)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hK
	Fn273(m, b+5232, d9, b+464, b+448, b+432, b+416)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hR
	Fn2110(m, b+2992, b+400, 88680, 1209888)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[12]))
	ee = Fn1981(m, ec, 6)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = ee + ef
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a0))) = ed + 310
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	hU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hZ
	Fn286(m, b+3088, b+384, eg, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto F
l:
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g0
	Fn2110(m, b+5232, b+576, 88856, 1205496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bD
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g1
	if base.I32_wrap_i64(bD) != 7 {
		goto aV
	}
	nc = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(nc) == 0 {
		goto m
	}
aV:
	bE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g3
	o = b + 560
	l = b + 544
	dQ = m.G0
	i = dQ - 32
	m.G0 = i
	bG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if bG != 1 {
		goto aW
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	nd = *(*float64)(unsafe.Add(a, uint32(o)))
	ne = *(*float64)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(g4 == 1) & base.F64_eq(nd, ne)
q:
	m.G0 = i + 32
	if u == 0 {
		goto aU
	}
	goto m
ao:
	if bC == 0 {
		goto l
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gY
	N = b + 592
	ae = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ae != 1 {
		goto aX
	}
	cA = *(*float64)(unsafe.Add(a, uint32(N)))
	cB = float64(0)
	t = base.F64_gt(cA, cB) | base.F64_lt(cA, cB)
r:
	if t != 0 {
		goto m
	}
	goto l
aX:
	ax = *(*float64)(unsafe.Add(a, uint32(N)))
	if ae&-129 == 67 {
		dM = 0
		dN = *(*int32)(unsafe.Add(a, _consts[0]))
		dO = *(*int32)(unsafe.Add(a, uint32(dN+base.I32_trunc_sat_f64_u(ax))))
		t = base.B2i32(dO != dM)
		goto r
	}
	if ae == 4 {
		t = base.F64_ne(ax, float64(0))
		goto r
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(ax) != 0)
	goto r
aW:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = base.I32_wrap_i64(bG)
	if aY&-129 != 67 {
		goto aY
	}
	if aX&-129 == 67 {
		g5 = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = g6
		g7 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(i))) = g7
		g8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = g8
		dR = Fn2093(m, i+16, i)
		a = m.M
		u = dR
		goto q
	}
aY:
	if aY != aX {
		u = 0
		goto q
	}
	nf = *(*float64)(unsafe.Add(a, uint32(o)))
	ng = *(*float64)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(base.I32_trunc_sat_f64_u(nf) == base.I32_trunc_sat_f64_u(ng))
	goto q
K:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	hb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hc
	Fn257(m, l5, dV, b+256)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	hd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hi
	Fn280(m, b+5232, dX, b+240, b+224, b+208)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hk
	Fn2110(m, b+3008, b+192, 73776, 1205784)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	nh = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	aZ = base.B2i32(hl != 1) | base.F64_ne(nh, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(aZ)
	if aZ != 1 {
		goto aZ
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hn
	Fn2110(m, b+2976, b+176, 73776, 1205856)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	ni = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.B2i32(ho != 1) | base.F64_ne(ni, float64(13)))
aZ:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ag
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hp
	if 1 < uint64(ag+-1) {
		goto a0
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto Q
	}
	goto b
ap:
	if bH == 0 {
		goto k
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ha
	O = b + 272
	af = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if af != 1 {
		goto a1
	}
	cE = *(*float64)(unsafe.Add(a, uint32(O)))
	cF = float64(0)
	v = base.F64_gt(cE, cF) | base.F64_lt(cE, cF)
s:
	if v == 0 {
		goto k
	}
	goto K
a1:
	ay = *(*float64)(unsafe.Add(a, uint32(O)))
	if af&-129 == 67 {
		dS = 0
		dT = *(*int32)(unsafe.Add(a, _consts[0]))
		dU = *(*int32)(unsafe.Add(a, uint32(dT+base.I32_trunc_sat_f64_u(ay))))
		v = base.B2i32(dU != dS)
		goto s
	}
	if af == 4 {
		v = base.F64_ne(ay, float64(0))
		goto s
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto s
Q:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	hs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hv
	Fn304(m, b+5232, d4, b+144, b+128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hx
	goto b
a0:
	if ag == 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hr
	P = b + 160
	ah = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ah != 1 {
		goto a2
	}
	cI = *(*float64)(unsafe.Add(a, uint32(P)))
	cJ = float64(0)
	w = base.F64_gt(cI, cJ) | base.F64_lt(cI, cJ)
t:
	if w == 0 {
		goto b
	}
	goto Q
a2:
	az = *(*float64)(unsafe.Add(a, uint32(P)))
	if ah&-129 == 67 {
		d1 = 0
		d2 = *(*int32)(unsafe.Add(a, _consts[0]))
		d3 = *(*int32)(unsafe.Add(a, uint32(d2+base.I32_trunc_sat_f64_u(az))))
		w = base.B2i32(d3 != d1)
		goto t
	}
	if ah == 4 {
		w = base.F64_ne(az, float64(0))
		goto t
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto t
P:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ia
	Fn2110(m, b+2992, b+1344, 88688, 1210104)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if eo != 1 {
		goto a3
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ic
a4:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ig
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	nl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_add(nl, float64(-1))
	if base.I32_wrap_i64(bK) == 0 {
		goto aP
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ik
	Fn727(m, b+2928, b+1312, 88688, b+1296, 1210176, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = im
	Fn2110(m, b+2976, b+1280, 88688, 1210248)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 2
	in = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	nm = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a2 = base.B2i32(in == 1) & base.F64_eq(nm, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(a2)
	if a2 != 1 {
		goto a5
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ip
	Fn2110(m, b+5232, b+1264, 101504, 1210320)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bL
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iq
	if base.I32_wrap_i64(bL) != 72 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	nn = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	et = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(nn))))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(et)
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 0
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bM
	it = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if it != bM {
		goto a8
	}
	no = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	a3 = base.F64_gt(no, float64(0))
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(a3)
a5:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ak
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iy
	if 1 < uint64(ak+-1) {
		goto ba
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto R
	}
u:
	i4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i5
	Fn2110(m, b+5232, b+960, 88016, 1210536)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bP
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = i6
	if base.I32_wrap_i64(bP) != 1 {
		goto bb
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i8
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	np = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_add(np, float64(-1))
	jb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jb
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bQ
	if base.I32_wrap_i64(bQ) == 0 {
		goto aO
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jf
	Fn727(m, b+5232, b+928, 88016, b+912, 1210608, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jj
	Fn2110(m, b+5232, b+896, 88016, 1210680)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bR
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jk
	if bR != 1 {
		goto c
	}
	nq = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_ne(nq, float64(0)) != 0 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	jl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jm
	Fn287(m, b+2880, eN, b+880)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto c
aT:
	if ai == 0 {
		goto c
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h8
	Q = b + 1360
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if aj != 1 {
		goto bd
	}
	cM = *(*float64)(unsafe.Add(a, uint32(Q)))
	cN = float64(0)
	x = base.F64_gt(cM, cN) | base.F64_lt(cM, cN)
v:
	if x == 0 {
		goto c
	}
	goto P
bd:
	aA = *(*float64)(unsafe.Add(a, uint32(Q)))
	if aj&-129 == 67 {
		ek = 0
		el = *(*int32)(unsafe.Add(a, _consts[0]))
		em = *(*int32)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(aA))))
		x = base.B2i32(em != ek)
		goto v
	}
	if aj == 4 {
		x = base.F64_ne(aA, float64(0))
		goto v
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto v
a3:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ie
	Fn749(m, b+5232, b+1328)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto a4
a6:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = is
	Fn1308(m, b+2912, b+1248)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto a7
a8:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ix
	ev = Fn2105(m, b+1232, b+1216)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	a3 = base.B2i32(ev == -1)
	goto a9
R:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	iB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l7)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iE
	Fn280(m, b+5232, eA, b+1184, b+1168, b+1152)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iM
	Fn2110(m, b+2896, b+1136, 101504, 1210392)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iQ
	Fn2110(m, b+2864, b+1120, 101256, 1210464)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = Fn1981(m, eE, 6)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = a4 + eG
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a5))) = eF + 299
	bN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(a4)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g
	bO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	iS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i1
	Fn270(m, b+5232, b+1104, eH, b+1088, b+1072, b+1056, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = i3
	goto u
ba:
	if ak == 0 {
		goto u
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iA
	R = b + 1200
	al = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if al != 1 {
		goto be
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(R)))
	cR = float64(0)
	y = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
w:
	if y == 0 {
		goto u
	}
	goto R
be:
	aB = *(*float64)(unsafe.Add(a, uint32(R)))
	if al&-129 == 67 {
		ex = 0
		ey = *(*int32)(unsafe.Add(a, _consts[0]))
		ez = *(*int32)(unsafe.Add(a, uint32(ey+base.I32_trunc_sat_f64_u(aB))))
		y = base.B2i32(ez != ex)
		goto w
	}
	if al == 4 {
		y = base.F64_ne(aB, float64(0))
		goto w
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto w
bb:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ja
	Fn749(m, b+5232, b+944)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bc
p:
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bW
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jv
	p = b + 2416
	n = b + 2400
	eU = m.G0
	j = eU - 32
	m.G0 = j
	bY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if bY != 1 {
		goto bf
	}
	jw = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ns = *(*float64)(unsafe.Add(a, uint32(p)))
	nt = *(*float64)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(jw == 1) & base.F64_eq(ns, nt)
x:
	m.G0 = j + 32
	if A != 0 {
		goto h
	}
	if bw != 7 {
		goto bg
	}
	if aW == 0 {
		goto h
	}
bg:
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	jB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jG
	Fn280(m, b+5232, eW, b+2384, b+2368, b+2352)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	jH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jM = *(*int64)(unsafe.Add(a, uint32(l5)))
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jL
	Fn273(m, b+5232, eY, b+2336, b+2320, b+2304, b+2288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jQ
	Fn2110(m, b+3024, b+2272, 89480, 1210896)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = an
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jR
	if an == 0 {
		goto O
	}
	if an != 7 {
		goto bh
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(nw) == 0 {
		goto O
	}
bh:
	e1 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = Fn1981(m, e1, 6)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = a9 + e2
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8 + 303
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(a9)
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bZ
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jU
	Fn1324(m, b+5232, b+2256, b+2240)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jW
	Fn2110(m, b+5232, b+2224, 89480, 1210968)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b0
	Fn1322(m, b+5232, b+2208)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jY
	Fn2110(m, b+5232, b+2192, 88680, 1211040)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = j0
	e7 = 0
	e8 = Fn1981(m, e7, 6)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = e8 + e9
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8 + 310
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = k
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = k
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k
	j3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ka
	Fn286(m, b+2912, b+2176, fa, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fc == 0 {
		goto bi
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ke
	T = b + 2064
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U < 6 {
		goto S
	}
	if U&2147483519 == 67 {
		goto S
	}
	nx = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nx) != 0) != 0 {
		V = T
		goto bj
	}
S:
	V = b + 2048
bj:
	kf = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	goto g
aR:
	if bV == 0 {
		goto p
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jt
	S = b + 2432
	am = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if am != 1 {
		goto bk
	}
	cU = *(*float64)(unsafe.Add(a, uint32(S)))
	cV = float64(0)
	z = base.F64_gt(cU, cV) | base.F64_lt(cU, cV)
y:
	if z != 0 {
		goto h
	}
	goto p
bk:
	aC = *(*float64)(unsafe.Add(a, uint32(S)))
	if am&-129 == 67 {
		eR = 0
		eS = *(*int32)(unsafe.Add(a, _consts[0]))
		eT = *(*int32)(unsafe.Add(a, uint32(eS+base.I32_trunc_sat_f64_u(aC))))
		z = base.B2i32(eT != eR)
		goto y
	}
	if am == 4 {
		z = base.F64_ne(aC, float64(0))
		goto y
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto y
bf:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = base.I32_wrap_i64(bY)
	if a7&-129 != 67 {
		goto bl
	}
	if a6&-129 == 67 {
		jx = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = jx
		jy = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jy
		jz = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jz
		jA = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jA
		eV = Fn2093(m, j+16, j)
		a = m.M
		A = eV
		goto x
	}
bl:
	if a7 != a6 {
		A = 0
		goto x
	}
	nu = *(*float64)(unsafe.Add(a, uint32(p)))
	nv = *(*float64)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(nu) == base.I32_trunc_sat_f64_u(nv))
	goto x
bi:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ki
	goto g
N:
	kD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kE
	Fn2110(m, b+5232, b+1856, 89816, 1211328)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b7
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kF
	if base.I32_wrap_i64(b7) != 72 {
		goto bm
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bd = 72
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	X = bc * 12
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(fq) <= uint32(C) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = C + be
	fr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(C)>>4)))) = uint8(bd)
	q = C
bo:
	D = K + q
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kH
	bf = b + 1776
	h = *(*float64)(unsafe.Add(a, uint32(bf)))
	b8 = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto z
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bp
	}
	ca = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ca) {
		goto bq
	}
	cb = ca
br:
	I = cb
T:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = fw + q
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1
	if I == 0 {
		goto bs
	}
	cd = I
bt:
	*(*int64)(unsafe.Add(a, uint32(bj+fv)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(q)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ce
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kK
	Fn669(m, b+5232, b+1760, b+1744)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kM
	goto e
aN:
	if H == 0 {
		goto e
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kC
	W = b + 1872
	ao = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ao != 1 {
		goto bu
	}
	cY = *(*float64)(unsafe.Add(a, uint32(W)))
	cZ = float64(0)
	B = base.F64_gt(cY, cZ) | base.F64_lt(cY, cZ)
A:
	if B == 0 {
		goto e
	}
	goto N
bu:
	aD = *(*float64)(unsafe.Add(a, uint32(W)))
	if ao&-129 == 67 {
		fm = 0
		fn = *(*int32)(unsafe.Add(a, _consts[0]))
		fo = *(*int32)(unsafe.Add(a, uint32(fn+base.I32_trunc_sat_f64_u(aD))))
		B = base.B2i32(fo != fm)
		goto A
	}
	if ao == 4 {
		B = base.F64_ne(aD, float64(0))
		goto A
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto A
bm:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kO
	Fn2110(m, b+2816, b+1840, 108584, 1266984)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kU
	Fn1300(m, b+5232, b+1824, b+1808, b+1792)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kW
	goto e
bn:
	fs = Fn2003(m, be, bd)
	a = m.M
	q = fs
	goto bo
z:
	I = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto T
bp:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto z
	}
bv:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bi = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bw:
	I = base.I64_extend_i32_u(bi) | -2212217395085312
	goto T
bq:
	cb = 9221120237041090560
	goto br
U:
	ft = 0
	bg = Fn1981(m, ft, 4)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bg + fu
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(h, float64(0))
	if uint64(cc) < 4294967296 {
		goto bx
	}
	bh = 2
by:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bh
	bi = bg
	goto bw
bx:
	bh = 1
	goto by
bs:
	cd = -2243003720663040
	goto bt
aC:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k3
	Fn749(m, b+5232, b+1712)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bk = base.I32_trunc_sat_f64_u(nz)
	if bk != 0 {
		goto bz
	}
	c0 = float64(0)
bA:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c0
	if bk == 0 {
		goto aK
	}
	goto aF
bz:
	c0 = float64(1)
	goto bA
aG:
	li = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lj
	Fn749(m, b+5232, b+1632)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto aH
aI:
	c2 = float64(1)
	goto aJ
M:
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5232) {
		goto V
	}
	fL = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fL-(b+5232)) < 131073 {
		goto V
	}
	Fn474(m, b+5232)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
V:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lv
	Fn2110(m, b+5216, b+1568, 4208, 1111176)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lx
	Fn2110(m, b+5200, b+1552, 88744, 1111248)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lD
	Fn422(m, b+5184, fK, b+1536, b+1520, b+1504)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto o
aL:
	if aq == 0 {
		goto o
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lt
	Z = b + 1584
	ar = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if ar != 1 {
		goto bB
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(Z)))
	c6 = float64(0)
	E = base.F64_gt(c5, c6) | base.F64_lt(c5, c6)
B:
	if E == 0 {
		goto o
	}
	goto M
bB:
	aE = *(*float64)(unsafe.Add(a, uint32(Z)))
	if ar&-129 == 67 {
		fH = 0
		fI = *(*int32)(unsafe.Add(a, _consts[0]))
		fJ = *(*int32)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(aE))))
		E = base.B2i32(fJ != fH)
		goto B
	}
	if ar == 4 {
		E = base.F64_ne(aE, float64(0))
		goto B
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto B
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	nD = *(*float64)(unsafe.Add(a, uint32(l5)))
	bn = base.I32_trunc_sat_f64_u(nD)
	if bn != 0 {
		goto bC
	}
	c7 = float64(0)
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = c7
	if bn == 0 {
		goto ay
	}
	goto at
bC:
	c7 = float64(1)
	goto bD
au:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lT
	Fn749(m, b+5232, b+832)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto av
aw:
	c9 = float64(1)
	goto ax
L:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5232) {
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(f5-(b+5232)) < 131073 {
		goto W
	}
	Fn474(m, b+5232)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
W:
	mc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = md
	Fn2110(m, b+5216, b+768, 4208, 1111176)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mf
	Fn2110(m, b+5200, b+752, 88744, 1111248)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ml
	Fn422(m, b+5184, f4, b+736, b+720, b+704)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto n
az:
	if at == 0 {
		goto n
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mb
	aa = b + 784
	au = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if au != 1 {
		goto bE
	}
	dc = *(*float64)(unsafe.Add(a, uint32(aa)))
	dd = float64(0)
	F = base.F64_gt(dc, dd) | base.F64_lt(dc, dd)
C:
	if F == 0 {
		goto n
	}
	goto L
bE:
	aF = *(*float64)(unsafe.Add(a, uint32(aa)))
	if au&-129 == 67 {
		f1 = 0
		f2 = *(*int32)(unsafe.Add(a, _consts[0]))
		f3 = *(*int32)(unsafe.Add(a, uint32(f2+base.I32_trunc_sat_f64_u(aF))))
		F = base.B2i32(f3 != f1)
		goto C
	}
	if au == 4 {
		F = base.F64_ne(aF, float64(0))
		goto C
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto C
aA:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ms
	Fn749(m, b+5232, b+672)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto aB
ad:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto g
G:
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	mW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mZ
	Fn304(m, b+5232, gv, b+16, b)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = m1
	goto b
ag:
	if av == 0 {
		goto b
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mV
	ab = b + 32
	aw = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if aw != 1 {
		goto bF
	}
	dg = *(*float64)(unsafe.Add(a, uint32(ab)))
	dh = float64(0)
	G = base.F64_gt(dg, dh) | base.F64_lt(dg, dh)
D:
	if G == 0 {
		goto b
	}
	goto G
bF:
	aG = *(*float64)(unsafe.Add(a, uint32(ab)))
	if aw&-129 == 67 {
		gs = 0
		gt = *(*int32)(unsafe.Add(a, _consts[0]))
		gu = *(*int32)(unsafe.Add(a, uint32(gt+base.I32_trunc_sat_f64_u(aG))))
		G = base.B2i32(gu != gs)
		goto D
	}
	if aw == 4 {
		G = base.F64_ne(aG, float64(0))
		goto D
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto D
ae:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto g
}
func Fn478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, ed, b, n, bw, d, e, f, c, bx, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, R, by, bz, aO, au, en, eo, ep, ah, eq, S, av, bA int32
	var er, bB, es, aP, bC, bD, et, eu, bE, ev, ew, bF, bG, aQ, aw, ex int32
	var ey, ez, ai, ax, bH, eA, bI, eB, aR, bJ, bK, eC, eD, bL, eE, eF int32
	var bM, bN, aS, ay, eG, eH, eI, aj, az, bO, eJ, bP, eK, aT, bQ, bR int32
	var eL, eM, bS, eN, eO, eP, eQ, bT, eR, bU, eS, eT, bV, eU, bW, eV int32
	var eW, bX, eX, bY, eY, eZ, e0, e1, e2, e3, aU, bZ, e4, e5, b0, e6 int32
	var aV, b1, b2, e7, e8, e9, fa, fb, fc, b3, b4, fd, fe, b5, aW, aX int32
	var ak, b6, ff, fg, b7, fh, b8, fi, b9, ca, cb, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aY, cc, ft, fu, cd, fv, aZ, ce, cf, fw, fx int32
	var fy, fz, fA, cg, aA, aB, fB, k, fC, fD, fE, fF, ch, ci, a0, aC int32
	var fG, fH, fI, al, aD, cj, fJ, ck, fK, a1, cl, cm, fL, fM, cn, fN int32
	var a2, F, T, co, a3, fO, fP, fQ, cp, fR, fS, fT, fU, am, fV, fW int32
	var fX, fY, o, cq, aE, cr, cs, a4, ct, U, r, cu, fZ, f0, cv, f1 int32
	var a5, V, G, f2, f3, f4, cw, f5, f6, f7, f8, W, f9, cx, cy, g int32
	var ga, gb, gc, gd, an, X, ge, z, cz, cA, gf, aF, gg, gh, A, gi int32
	var ao, aG, cB, a6, gj, gk, gl, a7, a8, a9, gm, gn, cC, cD, aH, cE int32
	var Y, s, j, cF, gp, gq, cG, gr, ap, gs, ba, Z, H, cH, bb, gt int32
	var gu, gv, cI, gw, gx, gy, gz, l, aq, cJ, aa, gA, gB, i, cK, bc int32
	var gC, gD, gE, cL, cM, cN, cO, bd, gF, be, bf, gG, gH, ar, bg, ab int32
	var I, cP, bh, gI, gJ, gK, cQ, gL, gM, gN, gO, as, gP, bi, cR, cS int32
	var ac, ad, ae, af, gQ, gR, bj, bk, bl, bm, gS, gT, gU, cT, cU, bn int32
	var cV, cW, gV, bo, gW, gX, gY, gZ, g0, g1 int32
	var h, g2, g3, cX, g4, g5, g6, g7, g8, g9, ha, cY, hb, hc, hd, he int64
	var cZ, c0, c1, c2, c3, aI, c4, B, c5, hf, hg, hh, hi, hj, hk, hl int64
	var hm, hn, ho, c6, c7, c8, c9, da, aJ, db, C, dc, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, dd, de, df, dg, dh, aK, di, D, dj, hz int64
	var hA, hB, hC, hD, hE, dk, dl, dm, dn, do, bp, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, bq, hN, hO, hP, hQ, hR, hS, hT, dp, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, dq, dr, ds, dt, du, br, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, dv int64
	var dw, dx, dy, dz, aL, dA, E, dB, io, ip, iq, J, ir, is, it, iu int64
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, dC, dD, iH, dE int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, dF, dG, iR, iS, K, dH, dI int64
	var iT, dJ, iU, aM, dK, iV, iW, L, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, dL, dM, jd, dN, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, dO, dP, jr, js, dQ, jt, ju int64
	var jv, jw, jx, dR, dS, jy, N, dT, dU, jz, dV, jA, jB, jC, aN, jD int64
	var O, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, dW, dX, jU, dY, jV, jW, jX, jY, jZ, j0, j1, dZ, P, d0, d1 int64
	var j2, j3, j4, j5, j6, d2, j7, j8, j9, ka, kb, kc, kd, ke, Q, kf int64
	var bs, d3, kg, kh, bt, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, kM, kN, kO, d4 int64
	var d5, kP, d6, t, kQ, u, kR, v, kS, kT, d7, kU, w, kV, d8, kW float64
	var kX, kY, d9, kZ, x, k0, p, k1, k2, k3, y, k4, k5, k6, at, k7 float64
	var k8, k9, la, lb, ea, q, lc, ld, le, lf, eb, bu, lg, lh, ec, li float64
	var bv float64
	_, _, _, _, _, _, _, _, _ = e7, fe, ff, fk, fw, fB, fW, gs, gQ
	ag = 0
	ed = m.G0
	b = ed - 23056
	m.G0 = b
	n = 33030144
	bw = -1
	d = ag
	e = ag
	f = ag
	c = ag
	bx = ag
ar:
	if bw == 1 {
		cb = bx
		goto D
	}
	if uint32(n) <= uint32(b+2560) {
		goto E
	}
	ee = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ee-(b+2560)) < 131073 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+2560)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
E:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g3
	eh = *(*int32)(unsafe.Add(a, _consts[22]))
	if eh != 0 {
		d5 = float64(62328)
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	ei = Fn954(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	d5 = base.F64_convert_i32_u(ei)
as:
	cX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cX
	Fn809(m, b+2312, b+1392, b+1376)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	if base.F64_eq(kP, float64(0)) != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	g7 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ha
	Fn1298(m, b+2280, b+1360, b+1344)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2280))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_wrap_i64(cY) != 0 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto av
	}
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*float64)(unsafe.Add(a, uint32(l0))) = d6
f:
	m.G0 = b + 23056
	return
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if g1 != 2 {
		goto ay
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kO
	goto f
a:
	gU = int32(m.ExcTag)
	kM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gU == 0 {
		goto az
	}
	m.ExcPending = 1
aA:
	return
D:
	if cb != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hQ = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hQ
	hR = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hT
	Fn1298(m, b+2008, b+976, b+960)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d8
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dp
	if base.I32_wrap_i64(dp) != 0 {
		goto aC
	}
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto aD
	}
aC:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fl + -1
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = kW
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bj = d
	bk = e
	bl = f
	bm = c
F:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[25])) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[26])) = kJ
	gS = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if gS != 1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bm
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kL
	Fn1999(m, b+240)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto aw
at:
	bq = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bq
	hN = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hN
	if bq == 0 {
		goto aE
	}
	if bq != 7 {
		goto G
	}
	kV = *(*float64)(unsafe.Add(a, _consts[26]))
	if base.I32_trunc_sat_f64_u(kV) != 0 {
		goto G
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn473(m, b+2024)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, _consts[25])) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, _consts[26])) = hP
G:
	fc = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[27]))
	b4 = b3 + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = fc
	fd = *(*int32)(unsafe.Add(a, _consts[28]))
	if b3 < fd {
		b8 = b4
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	fe = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[27]))
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	if b5 <= aW {
		b6 = aW
		goto aF
	}
	aX = aW
aG:
	if aX != 0 {
		goto aH
	}
	ak = 8
aI:
	if ak < b5 {
		aX = ak
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ak
	b6 = ak
aF:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[29]))
	b7 = Fn470(m, fg, b6*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = b7
	if b7 != 0 {
		goto aJ
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hc
	Fn2110(m, b+2528, b+1328, 320, 1050688)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	R = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	by = 72
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	aO = R * 12
	au = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	en = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(en) <= uint32(au) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = au + bz
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(au)>>4)))) = uint8(by)
	ah = au
aL:
	eq = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	av = S + ah
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ah + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = he
	bA = b + 1312
	t = *(*float64)(unsafe.Add(a, uint32(bA)))
	cZ = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	c0 = cZ + -1
	if 3 < uint64(c0) {
		goto g
	}
	switch base.I32_wrap_i64(c0) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aM
	}
	c1 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(c1) {
		goto aN
	}
	c2 = c1
aO:
	aI = c2
I:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = eu + ah
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1
	if aI == 0 {
		goto aP
	}
	c4 = aI
aQ:
	*(*int64)(unsafe.Add(a, uint32(bE+et)+16)) = c4
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = B
	c5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	Fn759(m, b+2264, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2272)))
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hk
	Fn2110(m, b+2200, b+1232, 344, 1050760)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	bF = 72
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	aQ = R * 12
	aw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if uint32(ex) <= uint32(aw) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3]))) = aw + bG
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(aw)>>4)))) = uint8(bF)
	ai = aw
aS:
	ax = S + ai
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ai + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ho
	bH = b + 1216
	u = *(*float64)(unsafe.Add(a, uint32(bH)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto h
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aT
	}
	c8 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(c8) {
		goto aU
	}
	c9 = c8
aV:
	aJ = c9
J:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = eD + ai
	*(*int32)(unsafe.Add(a, uint32(bL))) = 1
	if aJ == 0 {
		goto aW
	}
	db = aJ
aX:
	*(*int64)(unsafe.Add(a, uint32(bL+eC)+16)) = db
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = C
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dc
	Fn759(m, b+2184, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2192)))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hu
	Fn2110(m, b+2120, b+1136, 69456, 1050832)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	aS = R * 12
	ay = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	eG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[4])))
	if uint32(eG) <= uint32(ay) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3]))) = ay + bN
	eH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(ay)>>4)))) = uint8(bM)
	aj = ay
aZ:
	az = S + aj
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aj + 16
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hy
	bO = b + 1120
	v = *(*float64)(unsafe.Add(a, uint32(bO)))
	dd = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto i
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto a0
	}
	df = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(df) {
		goto a1
	}
	dg = df
a2:
	aK = dg
K:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = eM + aj
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if aK == 0 {
		goto a3
	}
	di = aK
a4:
	*(*int64)(unsafe.Add(a, uint32(bS+eL)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = D
	dj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2056)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dj
	Fn759(m, b+2104, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2112)))
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2104))
	if uint32(n) <= uint32(b+4608) {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eO-(b+4608)) < 131073 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+4608)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
L:
	eQ = 4
	bT = S + base.I32_trunc_sat_f64_u(kQ)
	eR = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, _consts[30])) = eR
	if hi == 195 {
		goto a5
	}
	bU = 5
a6:
	*(*int32)(unsafe.Add(a, _consts[31])) = bU
	*(*float64)(unsafe.Add(a, _consts[32])) = base.F64_convert_i32_u(bT + 4)
	if uint32(n) <= uint32(b+6656) {
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eS-(b+6656)) < 131073 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+6656)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
M:
	bV = S + base.I32_trunc_sat_f64_u(kR)
	eU = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, _consts[33])) = eU
	if hs == 195 {
		goto a7
	}
	bW = 5
a8:
	*(*int32)(unsafe.Add(a, _consts[34])) = bW
	*(*float64)(unsafe.Add(a, _consts[35])) = base.F64_convert_i32_u(bV + 4)
	if uint32(n) <= uint32(b+8704) {
		goto N
	}
	eV = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eV-(b+8704)) < 131073 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+8704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
N:
	bX = S + base.I32_trunc_sat_f64_u(kS)
	eX = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, _consts[36])) = eX
	if hC == 195 {
		goto a9
	}
	bY = 5
ba:
	*(*int32)(unsafe.Add(a, _consts[37])) = bY
	*(*float64)(unsafe.Add(a, _consts[38])) = base.F64_convert_i32_u(bX + 4)
	kT = *(*float64)(unsafe.Add(a, _consts[39]))
	if uint32(n) <= uint32(b+10752) {
		goto O
	}
	eY = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eY-(b+10752)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+10752)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kT), int32(3))
	a = m.M
	if uint32(n) <= uint32(b+12800) {
		goto P
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(e0-(b+12800)) < 131073 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+12800)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	d7 = *(*float64)(unsafe.Add(a, _consts[32]))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = d7
	kU = *(*float64)(unsafe.Add(a, _consts[40]))
	if uint32(n) <= uint32(b+14848) {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(e2-(b+14848)) < 131073 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+14848)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hE
	aU = base.I32_trunc_sat_f64_u(d7)
	bZ = b + 1040
	e4 = base.I32_trunc_sat_f64_u(kU)
	Fn2126(m, aU)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(bZ)))
	dk = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto j
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bb
	}
	dm = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(dm) {
		goto bc
	}
	dn = dm
bd:
	bp = dn
R:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e8+aU<<3))) = bp
	e9 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*uint8)(unsafe.Add(a, uint32(e9+aU))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hF = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hF
	hG = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hI = *(*int64)(unsafe.Add(a, uint32(l1)))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hH
	Fn1305(m, b+2040, b+1024, b+1008, b+992)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
	goto f
aK:
	ep = Fn2003(m, bz, by)
	a = m.M
	ah = ep
	goto aL
g:
	aI = cZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto I
aM:
	if base.F64_ge(t, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto g
	}
be:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bD = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bf:
	aI = base.I64_extend_i32_u(bD) | -2212217395085312
	goto I
aN:
	c2 = 9221120237041090560
	goto aO
S:
	er = 0
	bB = Fn1981(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = bB + es
	c3 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(t, float64(0))
	if uint64(c3) < 4294967296 {
		goto bg
	}
	bC = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bC
	bD = bB
	goto bf
bg:
	bC = 1
	goto bh
aP:
	c4 = -2243003720663040
	goto aQ
aR:
	ez = Fn2003(m, bG, bF)
	a = m.M
	ai = ez
	goto aS
h:
	aJ = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto J
aT:
	if base.F64_ge(u, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto h
	}
bi:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bK = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
bj:
	aJ = base.I64_extend_i32_u(bK) | -2212217395085312
	goto J
aU:
	c9 = 9221120237041090560
	goto aV
T:
	eA = 0
	bI = Fn1981(m, eA, 4)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = bI + eB
	da = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(u, float64(0))
	if uint64(da) < 4294967296 {
		goto bk
	}
	bJ = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bJ
	bK = bI
	goto bj
bk:
	bJ = 1
	goto bl
aW:
	db = -2243003720663040
	goto aX
aY:
	eI = Fn2003(m, bN, bM)
	a = m.M
	aj = eI
	goto aZ
i:
	aK = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto K
a0:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto i
	}
bm:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
bn:
	aK = base.I64_extend_i32_u(bR) | -2212217395085312
	goto K
a1:
	dg = 9221120237041090560
	goto a2
U:
	eJ = 0
	bP = Fn1981(m, eJ, 4)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = bP + eK
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(v, float64(0))
	if uint64(dh) < 4294967296 {
		goto bo
	}
	bQ = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bQ
	bR = bP
	goto bn
bo:
	bQ = 1
	goto bp
a3:
	di = -2243003720663040
	goto a4
a5:
	bU = eQ
	goto a6
a7:
	bW = 4
	goto a8
a9:
	bY = 4
	goto ba
j:
	bp = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto R
bb:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto j
	}
bq:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
br:
	bp = base.I64_extend_i32_u(b2) | -2212217395085312
	goto R
bc:
	dn = 9221120237041090560
	goto bd
V:
	e5 = 0
	b0 = Fn1981(m, e5, 4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = b0 + e6
	do = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(w, float64(0))
	if uint64(do) < 4294967296 {
		goto bs
	}
	b1 = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b1
	b2 = b0
	goto br
bs:
	b1 = 1
	goto bt
H:
	fi = *(*int32)(unsafe.Add(a, _consts[29]))
	b9 = fi + b8*164 + -164
	ca = b + 1412
	if ca == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = 0
	goto D
aJ:
	fh = *(*int32)(unsafe.Add(a, _consts[27]))
	b8 = fh
	goto H
aH:
	ak = aX << 1
	goto aI
bu:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gR + -1
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	bj = ac
	bk = ad
	bl = ae
	bm = af
	goto F
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iS
	Fn1033(m, b+2544, b+848)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cq = base.I32_trunc_sat_f64_u(k5)
	aE = o + cq
	cr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cr < 1 {
		g = f
		goto bw
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cs = base.I32_trunc_sat_f64_u(k6)
	a4 = o + cs
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 0
	r = f
	cu = cr
bx:
	if uint32(cu) <= uint32(U) {
		goto k
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(fZ) <= uint32(U) {
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	K = *(*int64)(unsafe.Add(a, uint32(o+f0+U<<3)))
	if K == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(K) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = K
l:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dI
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iT
	if base.I32_wrap_i64(dI) != 0 {
		goto bz
	}
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = base.F64_convert_i32_u(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dJ
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iU
	Fn1095(m, b+2424, b+832, U)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
bz:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aM
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dK
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aM
	if ct != 72 {
		goto bA
	}
	if aM != 1 {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	if base.F64_gt(at, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(at, float64(4.294967296e+09)) == 0 {
		goto W
	}
	V = r
	G = base.I32_trunc_sat_f64_u(at)
bB:
	if 2147483646 < uint32(G) {
		goto X
	}
	if base.F64_ne(at, base.F64_convert_i32_u(G)) != 0 {
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(f2) <= uint32(G) {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(f3) <= uint32(G) {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	L = *(*int64)(unsafe.Add(a, uint32(o+f4+G<<3)))
	if L == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(L) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = L
o:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dM
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jd
	if base.I32_wrap_i64(dM) != 0 {
		goto bD
	}
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dN
	je = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = je
	Fn1095(m, b+1768, b+720, G)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jg
bD:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ji
	W = V
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jo
	Fn479(m, b+1704, b+704, b+688, b+672)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cx = U + 1
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cx < cy {
		U = cx
		r = W
		cu = cy
		goto bx
	}
	g = W
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jq
	Fn795(m, b+2328, b+656)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	gb = Fn975(m)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	if gd != 7 {
		goto bE
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2328))
	if gb == base.I32_trunc_sat_f64_u(k7) {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
bE:
	dO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dO
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dO
	an = b + 640
	X = b + 624
	ge = m.G0
	z = ge - 32
	m.G0 = z
	dQ = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if dQ != 1 {
		goto bF
	}
	jt = *(*int64)(unsafe.Add(a, uint32(X)+8))
	k8 = *(*float64)(unsafe.Add(a, uint32(an)))
	k9 = *(*float64)(unsafe.Add(a, uint32(X)))
	aF = base.B2i32(jt == 1) & base.F64_eq(k8, k9)
q:
	m.G0 = z + 32
	if aF != 0 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	gg = 0
	gh = m.G0
	A = gh - 32
	m.G0 = A
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[43])))
	aG = Fn2071(m, ao, ao)
	a = m.M
	cB = ao << 3
	if cB == gg {
		goto bG
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	gj = *(*int32)(unsafe.Add(a, uint32(a6+aG)+4))
	base.MemoryCopy(m, a6+gj, a6+69488, cB)
bG:
	if ao < 1 {
		goto bH
	}
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = 69488
	a8 = gk
	a9 = gl
bI:
	dR = *(*int64)(unsafe.Add(a, uint32(a9+a7)))
	if dR&-8796093022208 != -1618481116086272 {
		cC = a9
		goto bJ
	}
	gm = Fn2080(m, base.I32_wrap_i64(dR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(gm)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dS
	jy = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = jy
	Fn2077(m, aG, a8, A)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = gn
bJ:
	cD = a8 + 1
	if ao != cD {
		a7 = a7 + 8
		a8 = cD
		a9 = cC
		goto bI
	}
bH:
	m.G0 = A + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 72
	ea = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ea
	aH = o + aG
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE < 1 {
		ac = d
		ad = e
		ae = g
		af = c
		goto b
	}
	Y = 0
	s = d
	j = e
	cF = cE
bK:
	if uint32(cF) <= uint32(Y) {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(gp) <= uint32(Y) {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = *(*int64)(unsafe.Add(a, uint32(o+gq+Y<<3)))
	if N == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(N) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = N
s:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dU
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jz
	if base.I32_wrap_i64(dU) != 0 {
		goto bM
	}
	dV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dV
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jA
	Fn1095(m, b+1656, b+608, Y)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jC
bM:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aN
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jD
	q = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = base.B2i32(ap != 72)
	if ap != 72 {
		goto bN
	}
	if aN != 1 {
		goto t
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	Z = s
	H = base.I32_trunc_sat_f64_u(q)
bO:
	if 2147483646 < uint32(H) {
		goto Z
	}
	if base.F64_ne(q, base.F64_convert_i32_u(H)) != 0 {
		goto Z
	}
	lc = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = base.I32_trunc_sat_f64_u(lc)
	bb = o + cH
	gt = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(gt) <= uint32(H) {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(gu) <= uint32(H) {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	O = *(*int64)(unsafe.Add(a, uint32(o+gv+H<<3)))
	if O == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(O) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = O
v:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dX
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jU
	if base.I32_wrap_i64(dX) != 0 {
		goto bQ
	}
	dY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dY
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jV
	Fn1095(m, b+1608, b+496, H)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jX
bQ:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jZ
	l = Z
	aq = 1
w:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+2416))
	if cJ != 33 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j1
	aa = b + 1544
	gA = 0
	gB = m.G0
	i = gB - 48
	m.G0 = i
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	ld = *(*float64)(unsafe.Add(a, uint32(b+480)))
	bc = cK + base.I32_trunc_sat_f64_u(ld)
	gC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if gC == gA {
		goto bS
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if gD != 0 {
		goto bT
	}
bS:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dZ
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dZ
c:
	d1 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d1
	j2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j2
	cL = base.I32_wrap_i64(d1)
	if cL == 33 {
		goto bU
	}
	if cL != 6 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665131079630323712
aa:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j6
	cM = b + 464
	cN = 69528
	cO = 8
	d2 = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	if d2&-129 == 67 {
		goto bW
	}
	ar = 0
d:
	bu = base.F64_convert_i32_s(ar)
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2392)) = bu
	if base.F64_eq(bu, float64(0)) != 0 {
		bi = j
		goto bY
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ke
	if ap != 72 {
		goto bZ
	}
	if aq == 0 {
		goto ab
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	ab = j
	I = base.I32_trunc_sat_f64_u(q)
b0:
	if 2147483646 < uint32(I) {
		goto ad
	}
	if base.F64_ne(q, base.F64_convert_i32_u(I)) != 0 {
		goto ad
	}
	lg = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = base.I32_trunc_sat_f64_u(lg)
	bh = o + cP
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(gI) <= uint32(I) {
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(gJ) <= uint32(I) {
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(o+gK+I<<3)))
	if Q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(Q) {
		goto b1
	}
	bv = base.F64_reinterpret_i64(Q)
	bt = 1
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+2344)) = bv
	as = ab
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kF
	Fn479(m, b+1432, b+336, b+320, b+304)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bi = as
bY:
	cR = Y + 1
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cR < cS {
		Y = cR
		s = l
		j = bi
		cF = cS
		goto bK
	}
	ac = l
	ad = bi
	ae = g
	af = c
	goto b
aB:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fX + -1
	dF = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 1
	bj = d
	bk = e
	bl = f
	bm = c
	goto F
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hW
	Fn894(m, b+1992, b+944)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	if base.F64_eq(kX, float64(0)) != 0 {
		goto b2
	}
	hX = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hY
b3:
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if uint32(n) <= uint32(b+16896) {
		goto af
	}
	fn = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fn-(b+16896)) < 131073 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+16896)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(kY), int32(0))
	a = m.M
	if uint32(n) <= uint32(b+18944) {
		goto ag
	}
	fp = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fp-(b+18944)) < 131073 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+18944)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 1
	d9 = *(*float64)(unsafe.Add(a, _consts[32]))
	*(*float64)(unsafe.Add(a, uint32(b)+2440)) = d9
	kZ = *(*float64)(unsafe.Add(a, _consts[40]))
	if uint32(n) <= uint32(b+20992) {
		goto ah
	}
	fr = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fr-(b+20992)) < 131073 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	Fn474(m, b+20992)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h2
	aY = base.I32_trunc_sat_f64_u(d9)
	cc = b + 928
	ft = base.I32_trunc_sat_f64_u(kZ)
	Fn2126(m, aY)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(cc)))
	dq = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto y
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto b4
	}
	ds = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ds) {
		goto b5
	}
	dt = ds
b6:
	br = dt
ai:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(fx+aY<<3))) = br
	fy = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*uint8)(unsafe.Add(a, uint32(fy+aY))) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	h3 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h3
	h4 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h5
	Fn1305(m, b+1976, b+912, b+896, b+880)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ia
	Fn894(m, b+1960, b+864)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	if base.F64_eq(k0, float64(0)) != 0 {
		goto bv
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fB = base.B2i32(aB != 72)
	k = c
	p = float64(0)
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = p
	if aB != 72 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	k1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	fC = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(k1))))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(fC)
b9:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if id != 1 {
		goto aj
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if ie != 1 {
		goto aj
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_lt(k2, k3) != 0 {
		goto ak
	}
	ac = d
	ad = e
	ae = f
	af = k
	goto b
b2:
	hZ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hZ
	h0 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h0
	goto b3
y:
	br = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ai
b4:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto y
	}
ca:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	cf = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
cb:
	br = base.I64_extend_i32_u(cf) | -2212217395085312
	goto ai
b5:
	dt = 9221120237041090560
	goto b6
al:
	fu = 0
	cd = Fn1981(m, fu, 4)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = cd + fv
	du = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(x, float64(0))
	if uint64(du) < 4294967296 {
		goto cc
	}
	ce = 2
cd:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ce
	cf = cd
	goto cb
cc:
	ce = 1
	goto cd
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	ib = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ic
	Fn1308(m, b+2528, b+288)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto b9
ak:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	ch = 72
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[2]))))
	a0 = cg * 12
	aC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	fG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	if uint32(fG) <= uint32(aC) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3]))) = aC + ci
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(aC)>>4)))) = uint8(ch)
	al = aC
cf:
	aD = aA + al
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = al + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	im = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	cj = b + 224
	y = *(*float64)(unsafe.Add(a, uint32(cj)))
	dv = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	dw = dv + -1
	if 3 < uint64(dw) {
		goto z
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto cg
	}
	dx = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(dx) {
		goto ch
	}
	dy = dx
ci:
	aL = dy
am:
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = fM + al
	*(*int32)(unsafe.Add(a, uint32(cn))) = 1
	if aL == 0 {
		goto cj
	}
	dA = aL
ck:
	*(*int64)(unsafe.Add(a, uint32(cn+fL)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = E
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	io = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
	Fn759(m, b+2392, b+208, b+192, b+176, b+160)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2376)) = p
	if aB != 72 {
		goto cl
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto an
	}
	F = base.I32_trunc_sat_f64_u(p)
	T = k
cm:
	if 2147483646 < uint32(F) {
		goto ao
	}
	if base.F64_ne(p, base.F64_convert_i32_u(F)) != 0 {
		goto ao
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = base.I32_trunc_sat_f64_u(k4)
	a3 = aA + co
	fO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fO) <= uint32(F) {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(fP) <= uint32(F) {
		goto A
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	J = *(*int64)(unsafe.Add(a, uint32(aA+fQ+F<<3)))
	if J == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(J) {
		goto cn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
B:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dD
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iH
	if base.I32_wrap_i64(dD) != 0 {
		goto co
	}
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(co)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iI
	Fn1095(m, b+2344, b+48, F)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
co:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iK
	am = T
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iQ
	Fn479(m, b+1832, b+32, b+16, b)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k = am
	p = base.F64_add(p, float64(1))
	goto b7
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ij
	fE = Fn2105(m, b+272, b+256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != -1 {
		ac = d
		ad = e
		ae = f
		af = k
		goto b
	}
	goto ak
ce:
	fI = Fn2003(m, ci, ch)
	a = m.M
	al = fI
	goto cf
z:
	aL = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto am
cg:
	if base.F64_ge(y, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto z
	}
cp:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
cq:
	aL = base.I64_extend_i32_u(cm) | -2212217395085312
	goto am
ch:
	dy = 9221120237041090560
	goto ci
ap:
	fJ = 0
	ck = Fn1981(m, fJ, 4)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = ck + fK
	dz = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(y, float64(0))
	if uint64(dz) < 4294967296 {
		goto cr
	}
	cl = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cl
	cm = ck
	goto cq
cr:
	cl = 1
	goto cs
cj:
	dA = -2243003720663040
	goto ck
A:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dC
	goto B
cl:
	if aB&-129 != 67 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	iv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	Fn697(m, b+1864, b+112, b+96)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iA
	am = k
	goto C
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	if base.F64_gt(p, float64(0)) != 0 {
		goto cu
	}
	a2 = 0
cv:
	F = a2
	T = a2
	goto cm
cu:
	a2 = -1
	goto cv
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = T
	ir = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iu
	Fn1301(m, b+2360, b+80, b+64)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	am = T
	goto C
cn:
	if J&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = T
		cp = b + 1896
		*(*int64)(unsafe.Add(a, uint32(cp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto B
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = k
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iE
	Fn1301(m, b+1848, b+144, b+128)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iG
	am = k
	goto C
k:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dH
	goto l
by:
	if K&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
		cv = b + 1816
		*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto l
n:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dL
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	i7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ja
	Fn1301(m, b+1720, b+784, b+768)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jc
	W = r
	goto p
bA:
	if ct&-129 != 67 {
		goto m
	}
	if aM != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	i1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i4
	Fn697(m, b+1736, b+816, b+800)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i6
	W = r
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	if base.F64_gt(at, float64(0)) != 0 {
		goto cw
	}
	a5 = 0
cx:
	V = a5
	G = a5
	goto bB
cw:
	a5 = -1
	goto cx
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	iX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i0
	Fn1301(m, b+2376, b+752, b+736)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	W = V
	goto p
bC:
	if L&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
		cw = b + 1784
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto o
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cA = base.I32_wrap_i64(dQ)
	if cA&-129 != 67 {
		goto cy
	}
	if cz&-129 == 67 {
		ju = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = ju
		jv = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(z))) = jw
		jx = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = jx
		gf = Fn2093(m, z+16, z)
		a = m.M
		aF = gf
		goto q
	}
cy:
	if cA != cz {
		aF = 0
		goto q
	}
	la = *(*float64)(unsafe.Add(a, uint32(an)))
	lb = *(*float64)(unsafe.Add(a, uint32(X)))
	aF = base.B2i32(base.I32_trunc_sat_f64_u(la) == base.I32_trunc_sat_f64_u(lb))
	goto q
r:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dT
	goto s
bL:
	if N&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
		cG = b + 1672
		*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto s
u:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dW
	goto v
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jR
	Fn1301(m, b+1560, b+560, b+544)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jT
	l = s
	aq = base.B2i32(aN == 1)
	goto w
bN:
	if ap&-129 != 67 {
		goto t
	}
	if aN != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jL
	Fn697(m, b+1576, b+592, b+576)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jN
	l = s
	aq = 1
	goto w
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cz
	}
	ba = 0
cA:
	Z = ba
	H = ba
	goto bO
cz:
	ba = -1
	goto cA
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jH
	Fn1301(m, b+2408, b+528, b+512)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	l = Z
	aq = 1
	goto w
bP:
	if O&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
		cI = b + 1624
		*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto v
bR:
	if cJ == 6 {
		goto cB
	}
	eb = float64(0)
cC:
	bu = eb
	goto bX
bT:
	gE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	P = *(*int64)(unsafe.Add(a, uint32(cK+gE)))
	if P == 0 {
		d0 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = d0
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = d0
		goto c
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = P
		goto c
	}
	if P&4398046511104 != 0 {
		Fn1982(m, i+32, P)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto c
bV:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4665148671816368128
	goto aa
bU:
	j3 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j4
	Fn1045(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 195
	le = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(le))
	goto aa
bW:
	lf = *(*float64)(unsafe.Add(a, uint32(cM)))
	bd = base.I32_trunc_sat_f64_u(lf)
	if cN == bd {
		ar = 1
		goto d
	}
	gF = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = be + bd
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gG != cO {
		goto cD
	}
	if d2 == 195 {
		goto cE
	}
	gH = Fn2091(m, cN, bd, cO)
	a = m.M
	ar = gH
	goto d
cD:
	ar = gF
	goto d
cE:
	j7 = *(*int64)(unsafe.Add(a, uint32(bf+4)))
	j8 = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[50])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bf+4)))
	ka = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[50])))
	ar = base.B2i32(j7 == j8) & base.B2i32(j9 == ka)
	goto d
cB:
	eb = float64(1)
	goto cC
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	ku = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kx
	Fn1301(m, b+1448, b+416, b+400)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kz
	as = j
	goto x
bZ:
	if base.B2i32(ap&-129 == 67)&aq != 1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	ko = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kr
	Fn697(m, b+1464, b+448, b+432)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kt
	as = j
	goto x
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	if base.F64_gt(q, float64(0)) != 0 {
		goto cF
	}
	bg = 0
cG:
	ab = bg
	I = bg
	goto b0
cF:
	bg = -1
	goto cG
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kl
	Fn1301(m, b+1480, b+384, b+368)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kn
	as = ab
	goto x
e:
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = base.F64_convert_i32_u(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kg
	Fn1095(m, b+1512, b+352, I)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	li = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	bv = li
	bt = kh
	goto ae
b1:
	if Q&4398046511104 == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	cQ = b + 1528
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	lh = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	ec = lh
	bs = kf
cI:
	if base.I32_wrap_i64(bs) != 0 {
		bv = ec
		bt = bs
		goto ae
	}
	goto e
cH:
	ec = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	bs = int64(uint64(Q)>>43) & 255
	goto cI
az:
	cT = int32(kM)
	m.G0 = b
	cU = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = b + 1412
	cW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cW == 0 {
		goto aq
	}
	if cV == 0 {
		goto aq
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gV == cV {
		goto cJ
	}
	bo = 0
cK:
	if bo != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		gX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		bw = bo
		d = gY
		e = gZ
		f = gX
		c = gW
		bx = cU
		goto ar
	}
	Fn23(m, bn, cU)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	bo = cW
	goto cK
ay:
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int64)(unsafe.Add(a, uint32(l0))) = d4
	goto f
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, l, n, o, p, q, r, s, t, u, d, v, e, w int32
	var x, y, z int32
	var A, B, C, D, E, f, g, F, G, h, i, j int64
	var H, I, J float64
	_ = r
	k = m.G0
	b = k - 4192
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+96) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+96)) < 131073 {
		goto b
	}
	Fn474(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn480(m, b+2144, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2144) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(p-(b+2144)) < 131073 {
		goto c
	}
	Fn474(m, b+2144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[32])) = H
	*(*int64)(unsafe.Add(a, _consts[31])) = 6
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.B2i32(33030144 <= uint32(b+2144))
	if 33030144 <= uint32(b+2144) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(s-(b+2144)) < 131073 {
		goto d
	}
	Fn474(m, b+2144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	d = u + base.I32_trunc_sat_f64_u(I)
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[33])) = v
	if E == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	*(*float64)(unsafe.Add(a, _consts[35])) = base.F64_convert_i32_u(d + 4)
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn481(m, b+2144, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, _consts[51]))
	if 33030144 <= uint32(b+2144) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(x-(b+2144)) < 131073 {
		goto e
	}
	Fn474(m, b+2144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(3))
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn482(m, b+2144, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 4192
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, l, e, ah, ai, c, w, n, aj, ak, al, x, y int32
	var z, A, o, am, p, q, an, ao, ap, aq, ar, as, g, B, C, at int32
	var au, r, av, aw, ax, h, ay, D, az, E, F, s, i, aA, aB, aC int32
	var aD, j, aE, aF, k, G, H, I, aG, aH, aI int32
	var f, J, aJ, aK, K, d, L, N, aL, aM, aN, aO, aP, O, P, Q int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, R, aY, aZ, t, a0, a1, S, T int64
	var U, V, a2, a3, a4, a5, W, X, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, u, Y, Z, aa, ab, ac, ad, v float64
	ae = m.G0
	b = ae - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(af-(b+384)) < 131073 {
		goto g
	}
	Fn474(m, b+384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if J != 7 {
		goto j
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto a
	}
j:
	l = base.I32_wrap_i64(J)
	if l != 33 {
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	e = b + 320
	ah = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(b+224)))
	n = w + base.I32_trunc_sat_f64_u(bd)
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj == ah {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ak != 0 {
		goto m
	}
l:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
c:
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	x = base.I32_wrap_i64(N)
	if x == 33 {
		goto n
	}
	if x != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	y = b + 208
	z = 7664
	A = 6
	O = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if O&-129 == 67 {
		goto p
	}
	g = 0
d:
	u = base.F64_convert_i32_s(g)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	if base.F64_eq(u, float64(0)) != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, _consts[52]))
	Z = *(*float64)(unsafe.Add(a, _consts[53]))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q != 1 {
		goto r
	}
	if P != 1 {
		goto e
	}
	if base.F64_eq(Y, Z) != 0 {
		goto a
	}
e:
	aU = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	Fn1304(m, b+304, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(R+-1) {
		goto s
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto a
	}
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn478(m, b+368, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	D = b + 352
	az = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	s = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(aA) <= uint32(i) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = i + F
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(i)>>4)))) = uint8(aC)
	j = i
u:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(j)
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aF + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	G = j + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto v
	}
	I = H
w:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = 4682478624337559552
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn671(m, b+288, b+96, b+80, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn681(m, b+256, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	W = 4682478624337559552
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1332(m, l0, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
x:
	m.G0 = b + 2432
	return
b:
	return
a:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto x
k:
	u = base.F64_convert_i32_u(base.B2i32(2 < uint32(l&-5)) & base.B2i32(l&-129 != 67))
	goto q
m:
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(w+al)))
	if d == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1982(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
n:
	aM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	be = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(be))
	goto h
p:
	bf = *(*float64)(unsafe.Add(a, uint32(y)))
	o = base.I32_trunc_sat_f64_u(bf)
	if z == o {
		g = 1
		goto d
	}
	am = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + o
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an != A {
		goto y
	}
	if O == 195 {
		goto z
	}
	ao = Fn2091(m, z, o, A)
	a = m.M
	g = ao
	goto d
y:
	g = am
	goto d
z:
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	ar = *(*int32)(unsafe.Add(a, uint32(q+6)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	g = base.B2i32(ap == aq) & base.B2i32(ar == as)
	goto d
r:
	B = base.I32_wrap_i64(P)
	C = base.I32_wrap_i64(Q)
	if C&-129 != 67 {
		goto A
	}
	if B&-129 == 67 {
		goto B
	}
A:
	if C != B {
		goto e
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto e
	}
	goto a
B:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	at = Fn2093(m, b+192, b+176)
	a = m.M
	if at != 0 {
		goto a
	}
	goto e
s:
	if R == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	r = b + 128
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto C
	}
	ac = *(*float64)(unsafe.Add(a, uint32(r)))
	ad = float64(0)
	h = base.F64_gt(ac, ad) | base.F64_lt(ac, ad)
f:
	if h != 0 {
		goto a
	}
	goto i
C:
	v = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[0]))
		ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(v))))
		h = base.B2i32(ax != av)
		goto f
	}
	if t == 4 {
		h = base.F64_ne(v, float64(0))
		goto f
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto f
t:
	aD = Fn2003(m, F, 7)
	a = m.M
	j = aD
	goto u
v:
	I = G
	goto w
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, d, aU, dD, je, jf, dE, jg, jh, dF, ji, jj, jk, jl, dG, jm int64
	var jn, jo, jp, ak, dH, jq, jr, js, dI, dJ, jt, ju, jv, jw, dK, dL int64
	var jx, jy, dM, jz, jA, dN, jB, jC, jD, jE, al, dO, jF, jG, jH, dP int64
	var dQ, dR, jI, jJ, am, jK, jL, jM, jN, dS, dT, jO, jP, jQ, jR, dU int64
	var dV, jS, jT, jU, jV, jW, jX, jY, B, dW, dX, jZ, j0, an, j1, j2 int64
	var j3, j4, j5, j6, j7, dY, j8, j9, aV, ka, kb, kc, dZ, C, d0, kd int64
	var ke, kf, kg, d1, kh, ki, kj, kk, kl, km, kn, d2, ko, kp, kq, d3 int64
	var D, d4, kr, ks, d5, kt, ku, kv, kw, kx, ky, kz, d6, d7, kA, kB int64
	var d8, kC, kD, d9, ea, eb, kE, kF, ec, ed, kG, kH, ee, kI, kJ, ef int64
	var eg, eh, kK, kL, kM, kN, aW, kO, v, ei, kP, kQ, kR, kS, ej, ek int64
	var kT, kU, el, kV, kW, em, kX, kY, kZ, k0, k1, en, k2, k3, bU, eo int64
	var k4, k5, k6, k7, k8, k9, la, bV, lb, lc, ep, ao, eq, er, ld, le int64
	var es, lf, lg, bW, lh, li, lj, et, E, eu, ev, lk, ll, lm, ln, lo int64
	var lp, lq, ew, ex, lr, ls, lt, bX, lu, ey, ez, lv, lw, eA, eB, lx int64
	var ly, eC, lz, lA, eD, eE, eF, eG, lB, lC, lD, lE, lF, lG, lH, lI int64
	var lJ, bY, lK, bZ, w, eH, lL, lM, lN, lO, eI, eJ, lP, lQ, eK, lR int64
	var lS, eL, lT, lU, lV, lW, lX, eM, lY, lZ, b0, l3, l4, l5, b1, l6 int64
	var l7, l8, l9, ma, mb, eN, eO, mc, md, me, mf, mg, mh, mi, mj, eP int64
	var mk, ml, mm, mn, ap, eQ, mo, mp, mq, mr, ms, mt, mu, mv, aq, mw int64
	var mx, my int64
	var mz, b, aX, k, e, r, eR, Q, c, b2, eS, eT, eU, eV, eW, b3 int32
	var b4, ar, eX, eY, eZ, e0, b5, aY, as, e1, e2, e3, b6, b7, e4, e5 int32
	var e6, e7, e8, b8, aZ, e9, fa, mA, fb, a0, b9, mB, fc, F, fd, fe int32
	var l, s, ff, ca, at, fg, fh, au, cb, mC, fi, mD, fj, cc, cd, a1 int32
	var fk, fl, fm, a2, ce, a3, mE, fn, av, fo, fp, mF, fq, fr, mG, fs int32
	var cf, mH, mI, ft, cg, fu, fv, aw, fw, mJ, mK, ch, ci, cj, mL, fx int32
	var mM, ax, mN, fy, fz, fA, fB, a4, mO, ck, cl, mP, fC, fD, mQ, a5 int32
	var fE, mR, fF, fG, mS, fH, fI, cm, cn, G, a6, fJ, fK, fL, co, mT int32
	var mU, mV, mW, mX, mY, fM, fN, fO, mZ, m0, fP, fQ, fR, m1, cp, m2 int32
	var ay, fS, a7, fT, m3, fU, az, cq, m4, fV, m5, fW, fX, m6, fY, a8 int32
	var m7, cr, cs, a9, fZ, f0, m8, ba, ct, bb, m9, f1, aA, f2, f3, na int32
	var f4, f5, nb, f6, cu, nc, nd, f7, cv, f8, f9, aB, ga, ne, nf, cw int32
	var cx, cy, ng, gb, nh, aC, ni, gc, gd, ge, gf, bc, nj, cz, cA, nk int32
	var gg, gh, nl, bd, gi, nm, gj, gk, nn, gl, gm, cB, cC, H, no, np int32
	var be, gn, cD, cE, nq, nr, ns, nt, nu, nv, gp, gq, gr, nw, nx, h int32
	var ny, gs, nz, gt, gu, nA, nB, nC, nD, nE, nF, nG, gv, nH, nI, nJ int32
	var gw, nK, nL, nM, nN, nO, nP, gx, nQ, nR, nS, nT, cF, R, nU, bf int32
	var bg, gy, gz, gA, aD, cG, gB, gC, cH, cI, gD, gE, gF, gG, gH, S int32
	var t, gI, cJ, nV, nW, nX, nY, gJ, bh, gK, gL, nZ, gM, bi, n0, bj int32
	var bk, gN, aE, gO, gP, aF, cK, n1, cL, cM, n2, gQ, gR, n3, n4, n5 int32
	var I, n6, cN, T, n7, n8, n9, gS, U, oa, ob, oc, gT, od, oe, V int32
	var bl, of, o, og, oh, oi, oj, ok, ol, gU, gV, cO, om, on, oo, op int32
	var oq, or, gW, cP, gX, W, bm, cQ, gY, gZ, g0, g1, g2, cR, aG, cS int32
	var g3, g4, g5, g6, cT, bn, aH, g7, g8, g9, cU, cV, ha, hb, hc, hd int32
	var he, cW, bo, hf, hg, os, hh, bp, cX, ot, hi, cY, hj, hk, aI, hl int32
	var hm, i, cZ, hn, n, X, bq, ou, c0, aJ, ho, hp, hq, hr, br, hs int32
	var ov, ow, ht, hu, aK, c1, ox, hv, oy, hw, hx, oz, hy, bs, oA, c2 int32
	var c3, bt, hz, hA, oB, bu, c4, bv, oC, hB, aL, hC, hD, oD, hE, hF int32
	var oE, hG, c5, oF, oG, hH, c6, hI, hJ, aM, hK, oH, oI, c7, c8, c9 int32
	var oJ, hL, oK, Y, oL, hM, oM, oN, oO, bw, da, oP, oQ, hN, hO, hP int32
	var hQ, hR, bx, oR, db, dc, oS, hS, hT, oT, hU, by, oU, hV, hW, oV int32
	var hX, hY, dd, hZ, oW, oX, oY, oZ, h0, o0, o1, o2, o3, h1, o4, o5 int32
	var o6, o7, h2, o8, o9, pa, f, bz, J, pb, de, df, pc, pd, pe, h3 int32
	var Z, u, h4, dg, pf, pg, ph, pi, pj, aa, bA, pk, p, pl, pm, pn int32
	var po, pp, h5, h6, dh, pq, pr, ps, pt, pu, h7, h8, pv, pw, di, ab int32
	var bB, px, dj, aN, h9, ia, ib, ic, bC, id, py, pz, ie, ig, aO, dk int32
	var pA, ih, pB, ii, ij, pC, ik, bD, pD, dl, dm, bE, il, im, pE, bF int32
	var dn, bG, pF, in, aP, io, ip, pG, iq, ir, pH, is, do, pI, pJ, it int32
	var dp, iu, iv, aQ, iw, pK, pL, dq, dr, ds, pM, ix, pN, ac, pO, iy int32
	var pP, pQ, pR, bH, dt, pS, pT, iz, iA, iB, iC, iD, bI, pU, du, dv int32
	var pV, iE, iF, pW, iG, bJ, pX, iH, iI, pY, iJ, iK, dw, iL, pZ, p0 int32
	var p1, iM, p2, p3, iN, p4, p5, p6, iO, p7, x, K, ad, bK, iP, dx int32
	var dy, p8, p9, qa, qb, qc, qd, iQ, iR, iS, qe, qf, j, qg, iT, qh int32
	var iU, iV, qi int32
	var bL, L, N, ae, qj, iW, qk, iX, ql, aR, af, iY, qm, bM, qn, bN float64
	var qo, iZ, bO, qp, bP, g, qq, O, bQ, ag, q, i0, bR, qr, bS, y float64
	var dz, qs, i1, qt, i2, i3, i4, qu, i5, z, qv, aS, ah, qw, qx, qy float64
	var qz, i6, i7, ai, dA, qA, i8, qB, i9, qC, ja, jb, qD, qE, qF, dB float64
	var A, qG, aT, aj, qH, qI, qJ, jc, dC, qK, jd, qL, qM, bT float64
	P = 0
	mz = m.G0
	b = mz - 1728
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = P
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = base.I32_wrap_i64(d)
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(bL)
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(aU)
	if e != 7 {
		goto j
	}
	if k == 0 {
		goto j
	}
	if aX&-129 != 67 {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(L)
	eR = 2147483647
	if uint32(r) < uint32(eR) {
		goto aR
	}
	Q = eR
aS:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(c+r)))
	if aX != 67 {
		goto aT
	}
	eS = 1
	eT = b2 << (uint(eS) % 32)
	if eS <= eT {
		goto aU
	}
	F = 374761393
k:
	fd = (int32(uint32(F)>>15) ^ F) * -2048144777
	fe = (int32(uint32(fd)>>13) ^ fd) * -1028477379
	l = int32(uint32(fe)>>16) ^ fe
	s = c + k
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	switch ff {
	case 0:
		goto aV
	case 1:
		goto e
	default:
	}
	fy = *(*int32)(unsafe.Add(a, _consts[58]))
	fz = ff * 24
	fA = fy + fz
	fB = c + fA
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(fB)+6)))
	if 11 < uint32(a4) {
		goto aW
	}
	if a4 == 0 {
		goto e
	}
	mO = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	ck = 0
	cl = c + mO + 8
aX:
	mP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if mP == l {
		goto aY
	}
	fC = ck + 1
	if a4 == fC {
		goto e
	}
	ck = fC
	cl = cl + 12
	goto aX
b:
	m.G0 = b + 1728
	return
j:
	if e == 9 {
		goto aZ
	}
	if e != 33 {
		goto a0
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aX != 7 {
		am = d
		bN = bM
		goto L
	}
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		am = d
		bN = bM
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	dQ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dR
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jI
	Fn660(m, b+1680, b+1184, b+1168)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	qn = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	am = jJ
	bN = qn
L:
	gv = base.I32_wrap_i64(am)
	if gv != 5 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bN
M:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dT
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dS
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jR
	Fn661(m, l0, b+1136, b+1120, b+1104)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto b
aR:
	Q = r
	goto aS
aT:
	b8 = Q + b2
	if b2 < 4 {
		a0 = Q
		b9 = 374761393
		goto a2
	}
	aZ = Q
	e9 = 374761393
a3:
	fa = aZ + 4
	mA = *(*int32)(unsafe.Add(a, uint32(c+4+aZ)))
	fb = base.I32_rotl(mA*-1028477379+e9, int32(17)) * 668265263
	if aZ+8 <= b8 {
		aZ = fa
		e9 = fb
		goto a3
	}
	a0 = fa
	b9 = fb
a2:
	if b8 == a0 {
		F = b9
		goto k
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c+a0)+4))
	fc = -1
	F = base.I32_rotl(mB&int32(int64(fc<<(uint((b8-a0)<<3)%32))^int64(fc))*-1028477379+b9, int32(17)) * 668265263
	goto k
aU:
	eU = eT + Q
	eV = 0
	eW = eV
	b3 = eV
	b4 = 374761393
	ar = Q + 2
a4:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar+2))))
	eY = int32(int64(eX&255<<(uint(b3)%32)) | int64(eW))
	eZ = b3 + 8
	if eZ != 32 {
		b5 = eY
		aY = eZ
		as = b4
		goto a5
	}
	e0 = 0
	b5 = e0
	aY = e0
	as = base.I32_rotl(eY*-1028477379+b4, int32(17)) * 668265263
a5:
	e1 = int32(uint32(eX) >> 8)
	if e1 == 0 {
		b6 = b5
		b7 = aY
		goto a6
	}
	e2 = int32(int64(e1<<(uint(aY)%32)) | int64(b5))
	e3 = aY + 8
	if e3 == 32 {
		goto a7
	}
	b6 = e2
	b7 = e3
a6:
	if eU <= ar {
		goto a8
	}
	e6 = b6
	e7 = b7
	e8 = as
a9:
	eW = e6
	b3 = e7
	b4 = e8
	ar = ar + 2
	goto a4
a8:
	if b7 == 0 {
		F = as
		goto k
	}
	F = base.I32_rotl(b6*-1028477379+as, int32(17)) * 668265263
	goto k
a7:
	e4 = base.I32_rotl(e2*-1028477379+as, int32(17)) * 668265263
	e5 = 0
	if ar < eU {
		e6 = e5
		e7 = e5
		e8 = e4
		goto a9
	}
	F = e4
	goto k
e:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if fR != 7 {
		goto ba
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if m1 != 0 {
		goto j
	}
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
	goto b
z:
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jl
	G = cn + -1
	qj = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a6 = c + base.I32_trunc_sat_f64_u(qj)
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+6)))
	if fJ != 0 {
		goto bb
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fL = G * 20
	co = c + fK + fL
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(co+16))))
	if mT&1 == 0 {
		goto bc
	}
	fM = fK
	fN = fL + 8
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 6
	fO = *(*int32)(unsafe.Add(a, uint32(c+fN+fM)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(fO)
	if fO != 0 {
		goto be
	}
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto b
N:
	if cm == 0 {
		goto e
	}
	cn = cm
	goto z
O:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bf
	}
	fH = 2147483647
bg:
	if base.F64_ne(ae, ae) != 0 {
		goto bh
	}
	fI = fH
bi:
	cm = fI
	goto N
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if fg&8 != 0 {
		goto bj
	}
	fh = ca * 20
	if fh < 1 {
		goto e
	}
	au = at
bk:
	cb = c + au
	mC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if mC != l {
		goto bl
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if fi == r {
		ax = au
		goto o
	}
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(cb+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(fi)
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dD
	je = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jf
	mD = Fn2093(m, b+1472, b+1456)
	a = m.M
	if mD != 0 {
		ax = au
		goto o
	}
bl:
	fj = au + 20
	if fj < fh+at {
		au = fj
		goto bk
	}
	goto e
o:
	if ax == 0 {
		goto e
	}
	mN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ae = base.F64_add(base.F64_div(base.F64_convert_i32_s(ax-mN), float64(20)), float64(1))
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto O
	}
	cm = base.I32_trunc_sat_f64_s(ae)
	goto N
bj:
	if fg&32 == 0 {
		goto bm
	}
	cc = c + at
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+19)))
	a1 = cd & 31
	fk = int32(1) << (uint(cd) % 32)
	if fk < 16 {
		a2 = 0
		goto P
	}
	if 15 < uint32(a1) {
		goto bn
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(a1) % 32))
bo:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	a2 = base.I32_trunc_sat_f64_s(N)
P:
	ce = int32(int64(cc) + int64(int32(20)<<(uint(cd)%32)))
	if a2 == 0 {
		goto bp
	}
	base.MemoryFill(m, ce, int32(0), a2)
bp:
	if ca < 1 {
		goto bq
	}
	a3 = 0
br:
	mE = *(*int32)(unsafe.Add(a, uint32(cc+a3*20)))
	fn = mE
bs:
	av = fn & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if fk < 32769 {
		goto bt
	}
	fo = 2
	fp = ce + int32(uint32(av)>>(uint(fo)%32))*20 + av<<(uint(fo)%32)&12
	mF = *(*int32)(unsafe.Add(a, uint32(fp)))
	if mF != 0 {
		goto R
	}
	fq = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	cf = fq
bu:
	if cf != ca {
		a3 = cf
		goto br
	}
bq:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	mI = mH & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(mI)
bm:
	ft = c + at
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+19)))
	fu = int32(int64(ft) + int64(int32(20)<<(uint(cg)%32)))
	fv = l
bv:
	aw = fv & int32(int64(int32(2)<<(uint(cg)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cg)%32) < 32769 {
		goto bw
	}
	fw = 2
	mJ = *(*int32)(unsafe.Add(a, uint32(fu+int32(uint32(aw)>>(uint(fw)%32))*20+aw<<(uint(fw)%32)&12)))
	ch = mJ
bx:
	if ch == 0 {
		goto e
	}
	ci = at + -20 + ch*20
	cj = c + ci
	mL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if mL != l {
		goto by
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if fx == r {
		ax = ci
		goto o
	}
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(cj)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(fx)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dE
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jh
	mM = Fn2093(m, b+1504, b+1488)
	a = m.M
	if mM != 0 {
		ax = ci
		goto o
	}
by:
	fv = aw + 1
	goto bv
Q:
	if base.F64_lt(N, float64(0)) != 0 {
		goto bz
	}
	fl = 2147483647
bA:
	if base.F64_ne(N, N) != 0 {
		goto bB
	}
	fm = fl
bC:
	a2 = fm
	goto P
bn:
	N = base.F64_convert_i32_s(int32(10) << (uint(a1) % 32))
	goto bo
bz:
	fl = -2147483648
	goto bA
bB:
	fm = 0
	goto bC
bD:
	fs = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(fr))) = uint16(fs)
	cf = fs
	goto bu
R:
	fn = av + 1
	goto bs
bt:
	fr = ce + av>>3*20 + av<<1&14
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if mG == 0 {
		goto bD
	}
	goto R
bw:
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(fu+aw>>3*20+aw<<1&14))))
	ch = mK
	goto bx
S:
	mR = *(*int32)(unsafe.Add(a, uint32(c+fE+fz)+8))
	fF = c + mR + a5*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG == r {
		cn = a5
		goto z
	}
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dF
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jj
	mS = Fn2093(m, b+1440, b+1424)
	a = m.M
	if mS == 0 {
		goto e
	}
	cn = a5
	goto z
aY:
	a5 = ck + 1
	fE = fy
	goto S
aW:
	fD = Fn1188(m, fA, a4, l)
	a = m.M
	if fD == 0 {
		goto e
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[58]))
	a5 = fD
	fE = mQ
	goto S
bf:
	fH = -2147483648
	goto bg
bh:
	fI = 0
	goto bi
bE:
	m0 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fP = c + m0
	fQ = G << 3
	js = int64(*(*uint8)(unsafe.Add(a, uint32(fP+G+fQ&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = js
	qk = *(*float64)(unsafe.Add(a, uint32(fP+fQ+G&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = qk
	goto b
bc:
	iW = *(*float64)(unsafe.Add(a, uint32(co)+8))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(co)+17)))
	if ak != 58 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ak
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dH
	Fn2090(m, b+1712, b+1376)
	a = m.M
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jr
	goto b
bb:
	mU = 0
	mV = *(*int32)(unsafe.Add(a, _consts[58]))
	mW = *(*int32)(unsafe.Add(a, uint32(c+mV+fJ*24)+8))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(c+mW+G*12+16))))
	if mX&1 == mU {
		goto bE
	}
	mY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fM = mY
	fN = G<<3 + G&-8 + 8
	goto bd
be:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jp
	Fn1311(m, l0, b+1408, b+1392)
	a = m.M
	mZ = m.ExcPending
	if mZ == 0 {
		goto b
	}
a:
	return
bF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*float64)(unsafe.Add(a, uint32(l0))) = iW
	goto b
ba:
	if l == 212292208 {
		goto j
	}
	if fR != 0 {
		goto j
	}
	cp = Fn975(m)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 7
	iX = base.F64_convert_i32_u(cp)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = iX
	if cp == 0 {
		goto f
	}
	ay = c + cp
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+6)))
	switch fS {
	case 0:
		goto bG
	case 1:
		goto f
	default:
	}
	gc = *(*int32)(unsafe.Add(a, _consts[58]))
	gd = fS * 24
	ge = gc + gd
	gf = c + ge
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(gf)+6)))
	if 11 < uint32(bc) {
		goto bH
	}
	if bc == 0 {
		goto f
	}
	nj = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	cz = 0
	cA = c + nj + 8
bI:
	nk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if nk == l {
		goto bJ
	}
	gg = cz + 1
	if bc != gg {
		cz = gg
		cA = cA + 12
		goto bI
	}
f:
	nA = Fn975(m)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c+nA)+5)))
	nD = Fn975(m)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if nC == 0 {
		goto bK
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c+nD)+8))
	if nF != 0 {
		goto j
	}
bK:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
A:
	H = cC + -1
	no = Fn975(m)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	be = c + no
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(be)+6)))
	if gn != 0 {
		goto bL
	}
	cD = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cE = H * 20
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c+cD+cE+16))))
	if nq&1 == 0 {
		goto bM
	}
	gp = cD
	gq = cE + 8
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 6
	gr = *(*int32)(unsafe.Add(a, uint32(c+gq+gp)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(gr)
	if gr != 0 {
		goto bO
	}
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	*(*int64)(unsafe.Add(a, uint32(l0))) = dN
	goto b
T:
	if cB == 0 {
		goto f
	}
	cC = cB
	goto A
U:
	if base.F64_lt(af, float64(0)) != 0 {
		goto bP
	}
	gl = 2147483647
bQ:
	if base.F64_ne(af, af) != 0 {
		goto bR
	}
	gm = gl
bS:
	cB = gm
	goto T
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = iX
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if fT&8 != 0 {
		goto bT
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	fU = m3 * 20
	if fU < 1 {
		goto f
	}
	az = a7
bU:
	cq = c + az
	m4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if m4 != l {
		goto bV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	if fV == r {
		aC = az
		goto p
	}
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(cq+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(fV)
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dJ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ju
	m5 = Fn2093(m, b+1312, b+1296)
	a = m.M
	if m5 != 0 {
		aC = az
		goto p
	}
bV:
	fW = az + 20
	if fW < fU+a7 {
		az = fW
		goto bU
	}
	goto f
p:
	if aC == 0 {
		goto f
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	af = base.F64_add(base.F64_div(base.F64_convert_i32_s(aC-ni), float64(20)), float64(1))
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto U
	}
	cB = base.I32_trunc_sat_f64_s(af)
	goto T
bT:
	if fT&32 == 0 {
		goto bW
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jw
	fX = b + 1712
	m6 = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	ql = *(*float64)(unsafe.Add(a, uint32(b+1360)))
	a8 = fY + base.I32_trunc_sat_f64_u(ql)
	m7 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	cr = fY + m7
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+19)))
	a9 = cs & 31
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	f0 = int32(1) << (uint(cs) % 32)
	if f0 < 16 {
		ba = m6
		goto V
	}
	if 15 < uint32(a9) {
		goto bX
	}
	aR = base.F64_convert_i32_u(int32(5) << (uint(a9) % 32))
bY:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto W
	}
	ba = base.I32_trunc_sat_f64_s(aR)
V:
	ct = int32(int64(cr) + int64(int32(20)<<(uint(cs)%32)))
	if ba == 0 {
		goto bZ
	}
	base.MemoryFill(m, ct, int32(0), ba)
bZ:
	if fZ < 1 {
		goto b0
	}
	bb = 0
b1:
	m9 = *(*int32)(unsafe.Add(a, uint32(cr+bb*20)))
	f1 = m9
b2:
	aA = f1 & int32(int64(int32(2)<<(uint(a9)%32))+int64(int32(-1)))
	if f0 < 32769 {
		goto b3
	}
	f2 = 2
	f3 = ct + int32(uint32(aA)>>(uint(f2)%32))*20 + aA<<(uint(f2)%32)&12
	na = *(*int32)(unsafe.Add(a, uint32(f3)))
	if na != 0 {
		goto X
	}
	f4 = bb + 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	cu = f4
b4:
	if cu != fZ {
		bb = cu
		goto b1
	}
b0:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(fX))) = dK
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = dK
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	nd = nc & 223
	*(*uint8)(unsafe.Add(a, uint32(a8)+4)) = uint8(nd)
bW:
	f7 = c + a7
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+19)))
	f8 = int32(int64(f7) + int64(int32(20)<<(uint(cv)%32)))
	f9 = l
b5:
	aB = f9 & int32(int64(int32(2)<<(uint(cv)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cv)%32) < 32769 {
		goto b6
	}
	ga = 2
	ne = *(*int32)(unsafe.Add(a, uint32(f8+int32(uint32(aB)>>(uint(ga)%32))*20+aB<<(uint(ga)%32)&12)))
	cw = ne
b7:
	if cw == 0 {
		goto f
	}
	cx = a7 + -20 + cw*20
	cy = c + cx
	ng = *(*int32)(unsafe.Add(a, uint32(cy)))
	if ng != l {
		goto b8
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if gb == r {
		aC = cx
		goto p
	}
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(cy)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(gb)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dL
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jy
	nh = Fn2093(m, b+1344, b+1328)
	a = m.M
	if nh != 0 {
		aC = cx
		goto p
	}
b8:
	f9 = aB + 1
	goto b5
W:
	m8 = Fn1990(m, aR)
	a = m.M
	ba = m8
	goto V
bX:
	aR = base.F64_convert_i32_s(int32(10) << (uint(a9) % 32))
	goto bY
b9:
	f6 = bb + 1
	*(*uint16)(unsafe.Add(a, uint32(f5))) = uint16(f6)
	cu = f6
	goto b4
X:
	f1 = aA + 1
	goto b2
b3:
	f5 = ct + aA>>3*20 + aA<<1&14
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(f5))))
	if nb == 0 {
		goto b9
	}
	goto X
b6:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(f8+aB>>3*20+aB<<1&14))))
	cw = nf
	goto b7
Y:
	nm = *(*int32)(unsafe.Add(a, uint32(c+gi+gd)+8))
	gj = c + nm + bd*12
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if gk == r {
		cC = bd
		goto A
	}
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(gj+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(gk)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dM
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jA
	nn = Fn2093(m, b+1280, b+1264)
	a = m.M
	if nn == 0 {
		goto f
	}
	cC = bd
	goto A
bJ:
	bd = cz + 1
	gi = gc
	goto Y
bH:
	gh = Fn1188(m, ge, bc, l)
	a = m.M
	if gh == 0 {
		goto f
	}
	nl = *(*int32)(unsafe.Add(a, _consts[58]))
	bd = gh
	gi = nl
	goto Y
bP:
	gl = -2147483648
	goto bQ
bR:
	gm = 0
	goto bS
ca:
	nz = *(*int32)(unsafe.Add(a, uint32(be)+12))
	gt = c + nz
	gu = H << 3
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(gt+H+gu&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jH
	qm = *(*float64)(unsafe.Add(a, uint32(gt+gu+H&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = qm
	goto b
bM:
	nx = m.G0
	h = nx - 48
	m.G0 = h
	ny = *(*int32)(unsafe.Add(a, _consts[0]))
	gs = ny + (cD + cE)
	iY = *(*float64)(unsafe.Add(a, uint32(gs)+8))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(gs)+17)))
	if al != 58 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = al
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = iY
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = al
	dO = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(h))) = dO
	Fn2090(m, h+32, h)
	a = m.M
	jF = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
cc:
	m.G0 = h + 48
	goto b
bL:
	nr = 0
	ns = *(*int32)(unsafe.Add(a, _consts[58]))
	nt = *(*int32)(unsafe.Add(a, uint32(c+ns+gn*24)+8))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c+nt+H*12+16))))
	if nu&1 == nr {
		goto ca
	}
	nv = *(*int32)(unsafe.Add(a, uint32(be)+12))
	gp = nv
	gq = H<<3 + H&-8 + 8
	goto bN
bO:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jE
	Fn1311(m, l0, b+1248, b+1232)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto b
cb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*float64)(unsafe.Add(a, uint32(l0))) = iY
	goto cc
Z:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = my
	goto b
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aq
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mw
	goto Z
r:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	qM = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	aq = mv
	bT = qM
	goto q
aa:
	mr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mu
	Fn697(m, b+1712, b+80, b+64)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto r
g:
	gW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gW == 5 {
		i = 0
		goto ab
	}
	qu = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = base.I32_trunc_sat_f64_u(qu)
	gX = 2147483647
	if uint32(cP) < uint32(gX) {
		goto cd
	}
	W = gX
ce:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(bm+cP)))
	if gW != 67 {
		goto cf
	}
	gY = 1
	gZ = cQ << (uint(gY) % 32)
	if gY <= gZ {
		goto cg
	}
	aI = 374761393
B:
	hl = (int32(uint32(aI)>>15) ^ aI) * -2048144777
	hm = (int32(uint32(hl)>>13) ^ hl) * -1028477379
	i = int32(uint32(hm)>>16) ^ hm
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = B
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kN
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aW
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if base.I32_wrap_i64(B) != 7 {
		goto c
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	hn = base.I32_trunc_sat_f64_u(i5)
	if hn == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	X = n + hn
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if bq != 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = i5
	ou = *(*int32)(unsafe.Add(a, uint32(X)))
	c0 = ou * 20
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ho = c0 + aJ
	if base.I32_wrap_i64(v) != 5 {
		goto ci
	}
	if c0 < 1 {
		goto c
	}
	hp = base.I32_trunc_sat_f64_u(z)
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cj
	}
	hr = hq
ck:
	br = aJ
cl:
	hs = n + br
	ov = *(*int32)(unsafe.Add(a, uint32(hs+4)))
	if ov != hr {
		goto cm
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(hs+18))))
	if ow&255 == 5 {
		Y = br
		goto l
	}
cm:
	ht = br + 20
	if ht < ho {
		br = ht
		goto cl
	}
c:
	if cZ != 7 {
		goto cn
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = em
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kX
	hZ = base.I32_wrap_i64(em)
	if hZ == 7 {
		goto ac
	}
	if hZ != 33 {
		goto co
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kZ
	Fn664(m, b+1696, b+672)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
ad:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k3
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bU
	if base.I32_wrap_i64(bU) != 0 {
		ao = bU
		goto ae
	}
	o1 = Fn975(m)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(o1)
	ao = 7
ae:
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if ao != 7 {
		goto af
	}
	if base.I32_trunc_sat_f64_u(i7) != 0 {
		goto af
	}
cp:
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto b
cq:
	Fn2001(m, 42, 2872)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aX != 7 {
		an = d
		bP = bO
		goto ah
	}
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		an = d
		bP = bO
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	dW = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dW
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dX
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jZ
	Fn660(m, b+1680, b+1056, b+1040)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	qp = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	an = j0
	bP = qp
ah:
	gx = base.I32_wrap_i64(an)
	if gx != 5 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bP
ai:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = j6
	if 11 < uint32(e+-80) {
		goto cs
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j7&4294967167 == 67 {
		goto ct
	}
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dY
cu:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ka
	if base.I32_wrap_i64(aV) != 1 {
		goto g
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aV
	if aV == 1 {
		O = g
		goto cv
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kc
	Fn782(m, b+1712, b+112)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	qq = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	O = qq
cv:
	if base.F64_gt(O, float64(0)) == 0 {
		goto aj
	}
	if base.F64_le(O, float64(2.147483647e+09)) == 0 {
		goto aj
	}
	if base.F64_eq(O, base.F64_trunc(O)) != 0 {
		goto cw
	}
aj:
	if base.F64_ne(base.F64_sub(O, base.F64_trunc(O)), float64(0)) != 0 {
		goto C
	}
cw:
	bQ = float64(0)
	nT = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cF + k
	nU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(cF+(nU-bf)+-4)))
	if bg < nT {
		q = bQ
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	if -1 < gy {
		cI = gy
		goto ak
	}
	if 83 <= uint32(e) {
		goto cx
	}
	aD = 1
D:
	cG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if -1 < cG {
		goto cy
	}
	if bg < bf {
		q = bQ
		goto s
	}
	ag = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bg-bf), base.F64_convert_i32_u(aD)))
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto al
	}
	cH = base.I32_trunc_sat_f64_s(ag)
cz:
	if cH < 0 {
		q = bQ
		goto s
	}
	cI = cH
ak:
	q = base.F64_convert_i32_u(cI)
s:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto am
	}
	gF = base.I32_trunc_sat_f64_s(q)
cA:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, base.F64_convert_i32_s(gF)) == 0 {
		goto C
	}
	gG = e & 255
	switch gG + -67 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto cB
	case 5:
		goto cC
	case 14:
		goto cD
	default:
	}
	if gG == 195 {
		goto aa
	}
cB:
	kk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b))) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kn
	Fn656(m, b+1712, b+16, b)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto r
an:
	qo = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	iZ = qo
	B = jY
	goto ag
cE:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jX
	Fn581(m, b+1696, b+1088)
	a = m.M
	goto an
E:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jV
	Fn662(m, b+1696, b+1072)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto an
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bL
	goto E
a0:
	if e != 7 {
		goto cF
	}
	if k != 0 {
		iZ = bL
		B = aU
		goto ag
	}
	Fn2001(m, 42, 2872)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if d&4294967167 != 67 {
		goto F
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[0]))
	gw = nJ + k
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+20)))
	if nK&255 != 0 {
		goto F
	}
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dU
	dV = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dV
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dU
	nL = Fn2093(m, b+1216, b+1200)
	a = m.M
	if nL == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nM = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(nM)
	goto b
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bN
	if gv&-129 == 67 {
		jK = *(*int64)(unsafe.Add(a, uint32(b)+1720))
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jK
		jL = *(*int64)(unsafe.Add(a, uint32(b)+1712))
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jL
		goto M
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jN
	Fn575(m, b+1696, b+1152)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	goto M
cF:
	if e == 0 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bL
	if uint32(e+-38) < 11 {
		goto E
	}
	switch e + -6 {
	case 0, 3:
		goto E
	default:
		goto cE
	}
cr:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bP
	if gx&-129 == 67 {
		j1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j1
		j2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j2
		goto ai
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j4
	Fn575(m, b+1696, b+1024)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto ai
cs:
	switch e + -67 {
	case 0:
		goto G
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto cG
	default:
	}
	if e == 36 {
		goto G
	}
	if e == 195 {
		goto G
	}
	goto g
ct:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j9
	Fn615(m, b+1712, b+832)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto cu
C:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d2
	goto Z
cx:
	if !(85 <= uint32(e)) {
		aD = 2
		goto D
	}
	if !(87 <= uint32(e)) {
		aD = 4
		goto D
	}
	if e == 90 {
		goto cH
	}
	gz = 8
cI:
	if e == 89 {
		goto cJ
	}
	gA = gz
cK:
	aD = gA
	goto D
cH:
	gz = 4
	goto cI
cJ:
	gA = 2
	goto cK
al:
	if base.F64_lt(ag, float64(0)) != 0 {
		goto cL
	}
	gB = 2147483647
cM:
	if base.F64_ne(ag, ag) != 0 {
		goto cN
	}
	gC = gB
cO:
	cH = gC
	goto cz
cy:
	if cG*aD+bf <= bg {
		cI = cG
		goto ak
	}
	q = bQ
	goto s
cL:
	gB = -2147483648
	goto cM
cN:
	gC = 0
	goto cO
am:
	if base.F64_lt(q, float64(0)) != 0 {
		goto cP
	}
	gD = 2147483647
cQ:
	if base.F64_ne(q, q) != 0 {
		goto cR
	}
	gE = gD
cS:
	gF = gE
	goto cA
cP:
	gD = -2147483648
	goto cQ
cR:
	gE = 0
	goto cS
cD:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	bh = base.I32_trunc_sat_f64_u(g)
cT:
	d1 = 0
	i0 = float64(0)
	if base.F64_ne(g, base.F64_convert_i32_u(bh)) != 0 {
		aq = d1
		bT = i0
		goto q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(R)))
	if gK != -1 {
		gR = gK
		goto cU
	}
	kh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ki
	gL = b + 96
	bR = float64(0)
	nZ = 0
	gM = *(*int32)(unsafe.Add(a, _consts[0]))
	qr = *(*float64)(unsafe.Add(a, uint32(gL)))
	bi = gM + base.I32_trunc_sat_f64_u(qr)
	n0 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(gM+(n0-bj)+-4)))
	if bk < nZ {
		y = bR
		goto t
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if -1 < gN {
		cM = gN
		goto ap
	}
	kj = *(*int64)(unsafe.Add(a, uint32(gL)+8))
	aE = base.I32_wrap_i64(kj)
	if 83 <= aE {
		goto cV
	}
	aF = 1
H:
	cK = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if -1 < cK {
		goto cW
	}
	if bk < bj {
		y = bR
		goto t
	}
	bS = base.F64_floor(base.F64_div(base.F64_convert_i32_s(bk-bj), base.F64_convert_i32_u(aF)))
	if base.F64_gt(bS, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(bS, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	cL = base.I32_trunc_sat_f64_s(bS)
cX:
	if cL < 0 {
		y = bR
		goto t
	}
	cM = cL
ap:
	y = base.F64_convert_i32_u(cM)
t:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	gQ = base.I32_trunc_sat_f64_s(y)
cY:
	gR = gQ
cU:
	if uint32(gR) <= uint32(bh) {
		aq = d1
		bT = i0
		goto q
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+n3+bh)+4)))
	aq = 1
	bT = base.F64_convert_i32_u(n4)
	goto q
cC:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto as
	}
	S = base.I32_trunc_sat_f64_u(g)
cZ:
	if 2147483646 < uint32(S) {
		goto at
	}
	if base.F64_ne(g, base.F64_convert_i32_u(S)) != 0 {
		goto at
	}
	t = b + 1712
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = gI + k
	nV = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if uint32(nV) <= uint32(S) {
		goto c0
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if uint32(S) < uint32(nW) {
		goto c1
	}
c0:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(t))) = dZ
u:
	goto r
as:
	if base.F64_gt(g, float64(0)) != 0 {
		goto c2
	}
	gH = 0
c3:
	S = gH
	goto cZ
c2:
	gH = -1
	goto c3
at:
	kd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kg
	Fn656(m, b+1712, b+48, b+32)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto r
c1:
	nX = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	C = *(*int64)(unsafe.Add(a, uint32(gI+nX+S<<3)))
	if C == 0 {
		d0 = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = d0
		*(*int64)(unsafe.Add(a, uint32(t))) = d0
		goto u
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = C
		goto u
	}
	if C&4398046511104 != 0 {
		Fn1982(m, t, C)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
ao:
	if base.F64_gt(g, float64(0)) != 0 {
		goto c4
	}
	gJ = 0
c5:
	bh = gJ
	goto cT
c4:
	gJ = -1
	goto c5
cV:
	if !(85 <= uint32(aE)) {
		aF = 2
		goto H
	}
	if !(87 <= uint32(aE)) {
		aF = 4
		goto H
	}
	if aE == 90 {
		goto c6
	}
	gO = 8
c7:
	if aE == 89 {
		goto c8
	}
	gP = gO
c9:
	aF = gP
	goto H
c6:
	gO = 4
	goto c7
c8:
	gP = 2
	goto c9
aq:
	n1 = Fn1990(m, bS)
	a = m.M
	cL = n1
	goto cX
cW:
	if cK*aF+bj <= bk {
		cM = cK
		goto ap
	}
	y = bR
	goto t
ar:
	n2 = Fn1990(m, y)
	a = m.M
	gQ = n2
	goto cY
G:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU+k)))
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kD
	cO = Fn802(m, b+1008)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if cO == -1 {
		goto da
	}
	if cO < gV {
		goto db
	}
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d9
v:
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if base.I32_wrap_i64(eh) != 0 {
		goto dc
	}
	if base.I32_trunc_sat_f64_u(i4) == 0 {
		goto g
	}
dc:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	*(*float64)(unsafe.Add(a, uint32(l0))) = i4
	goto b
cG:
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kp
	I = Fn802(m, b+896)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	if I == -1 {
		goto dd
	}
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	T = cN + k
	n7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(n7) <= uint32(I) {
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(n8) <= uint32(I) {
		goto g
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kq = *(*int64)(unsafe.Add(a, uint32(cN+n9+I<<3)))
	if kq == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(k)
	dz = base.F64_convert_i32_s(I)
	if -1 < I {
		U = I
		goto de
	}
	if base.F64_gt(dz, float64(0)) != 0 {
		goto df
	}
	gS = 0
dg:
	U = gS
de:
	if 2147483646 < uint32(U) {
		goto au
	}
	if base.F64_ne(dz, base.F64_convert_i32_u(U)) != 0 {
		goto au
	}
	oa = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(oa) <= uint32(U) {
		goto dh
	}
	ob = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(U) < uint32(ob) {
		goto di
	}
dh:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d3
w:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ks
dj:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kx
	goto b
dd:
	oe = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if oe != 195 {
		goto g
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kz
	V = b + 1712
	bl = b + 848
	of = m.G0
	o = of - 48
	m.G0 = o
	og = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if og == 195 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
av:
	m.G0 = o + 48
	qt = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_eq(qt, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ok = *(*int32)(unsafe.Add(a, _consts[0]))
	ol = *(*int32)(unsafe.Add(a, uint32(ok+k)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ol)
	goto b
df:
	gS = -1
	goto dg
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dz
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d5
	kt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d5
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kv
	Fn656(m, b+1552, b+880, b+864)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto dj
di:
	oc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cN+oc+U<<3)))
	if D == 0 {
		d4 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d4
		*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d4
		goto w
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1712)) = D
		goto w
	}
	if D&4398046511104 != 0 {
		gT = b + 1712
		*(*int64)(unsafe.Add(a, uint32(gT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(gT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto w
dk:
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	qs = *(*float64)(unsafe.Add(a, uint32(bl)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh+base.I32_trunc_sat_f64_u(qs))))
	if oi != 6 {
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(V))) = 0
		goto av
	}
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = d6
	d7 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = d7
	kA = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = kB
	*(*int64)(unsafe.Add(a, uint32(o))) = d7
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = d6
	oj = Fn2093(m, o+16, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	if oj != 0 {
		goto dl
	}
	i1 = float64(0)
dm:
	*(*float64)(unsafe.Add(a, uint32(V))) = i1
	goto av
dl:
	i1 = float64(1)
	goto dm
da:
	if base.I32_wrap_i64(d8) != 195 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = i2
	op = *(*int32)(unsafe.Add(a, uint32(gU+base.I32_trunc_sat_f64_u(i2))))
	if op != 6 {
		goto I
	}
	ee = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ee
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kJ
	ef = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ee
	oq = Fn2093(m, b+928, b+912)
	a = m.M
	if oq == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gV)
	goto v
db:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(k)
	i3 = base.F64_convert_i32_s(cO)
	if e != 195 {
		goto dn
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = i3
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ea
	eb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eb
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eb
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kF
	Fn697(m, b+1696, b+960, b+944)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto v
dn:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = i3
	ec = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ec
	ed = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ed
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ed
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kH
	Fn697(m, b+1696, b+992, b+976)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	goto v
I:
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eg
	goto v
cd:
	W = cP
	goto ce
cf:
	cW = W + cQ
	if cQ < 4 {
		bp = W
		cX = 374761393
		goto do
	}
	bo = W
	hf = 374761393
dp:
	hg = bo + 4
	os = *(*int32)(unsafe.Add(a, uint32(bm+4+bo)))
	hh = base.I32_rotl(os*-1028477379+hf, int32(17)) * 668265263
	if bo+8 <= cW {
		bo = hg
		hf = hh
		goto dp
	}
	bp = hg
	cX = hh
do:
	if cW == bp {
		cY = cX
		goto dq
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bm+bp)+4))
	hi = -1
	cY = base.I32_rotl(ot&int32(int64(hi<<(uint((cW-bp)<<3)%32))^int64(hi))*-1028477379+cX, int32(17)) * 668265263
dq:
	hj = (int32(uint32(cY)>>15) ^ cY) * -2048144777
	hk = (int32(uint32(hj)>>13) ^ hj) * -1028477379
	i = int32(uint32(hk)>>16) ^ hk
	goto ab
cg:
	g0 = gZ + W
	g1 = 0
	g2 = g1
	cR = g1
	aG = W + 2
	cS = 374761393
dr:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(bm+aG+2))))
	g4 = int32(int64(g3&255<<(uint(cR)%32)) | int64(g2))
	g5 = cR + 8
	if g5 != 32 {
		cT = g4
		bn = g5
		aH = cS
		goto ds
	}
	g6 = 0
	cT = g6
	bn = g6
	aH = base.I32_rotl(g4*-1028477379+cS, int32(17)) * 668265263
ds:
	g7 = int32(uint32(g3) >> 8)
	if g7 == 0 {
		cU = cT
		cV = bn
		goto dt
	}
	g8 = int32(int64(g7<<(uint(bn)%32)) | int64(cT))
	g9 = bn + 8
	if g9 == 32 {
		goto du
	}
	cU = g8
	cV = g9
dt:
	if g0 <= aG {
		goto dv
	}
	hc = cU
	hd = cV
	he = aH
dw:
	g2 = hc
	cR = hd
	aG = aG + 2
	cS = he
	goto dr
dv:
	if cV == 0 {
		aI = aH
		goto B
	}
	aI = base.I32_rotl(cU*-1028477379+aH, int32(17)) * 668265263
	goto B
du:
	ha = base.I32_rotl(g8*-1028477379+aH, int32(17)) * 668265263
	hb = 0
	if aG < g0 {
		hc = hb
		hd = hb
		he = ha
		goto dw
	}
	aI = ha
	goto B
i:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mj
	K = x + -1
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	qK = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bK = ad + base.I32_trunc_sat_f64_u(qK)
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+6)))
	if iP != 0 {
		goto dx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	dy = K * 20
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+dx+dy+16))))
	if p8&1 == 0 {
		goto dy
	}
	iQ = dy + 8
	iR = dx
dz:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 6
	iS = *(*int32)(unsafe.Add(a, uint32(ad+iQ+iR)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(iS)
	if iS != 0 {
		goto dA
	}
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(l0))) = eP
	goto b
dB:
	x = da + 1
	goto i
aw:
	if dd != 0 {
		x = dd
		goto i
	}
	goto c
ax:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto dC
	}
	hX = 2147483647
dD:
	if base.F64_ne(ah, ah) != 0 {
		goto dE
	}
	hY = hX
dF:
	dd = hY
	goto aw
ch:
	if base.I32_wrap_i64(v) != 5 {
		goto dG
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if hM == 0 {
		goto c
	}
	oM = 0
	oN = *(*int32)(unsafe.Add(a, _consts[58]))
	oO = *(*int32)(unsafe.Add(a, uint32(n+oN+bq*24)+8))
	bw = oO + n + 17
	da = oM
dH:
	oP = *(*int32)(unsafe.Add(a, uint32(bw+-5)))
	if oP != base.I32_trunc_sat_f64_u(z) {
		goto dI
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if oQ&255 == 5 {
		goto dB
	}
dI:
	hN = da + 1
	if hM != hN {
		bw = bw + 12
		da = hN
		goto dH
	}
	goto c
l:
	if Y == 0 {
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ah = base.F64_add(base.F64_div(base.F64_convert_i32_s(Y-oL), float64(20)), float64(1))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	dd = base.I32_trunc_sat_f64_s(ah)
	goto aw
ci:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hu&8 != 0 {
		goto dJ
	}
	if c0 < 1 {
		goto c
	}
	aK = aJ
dK:
	c1 = n + aK
	ox = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ox != i {
		goto dL
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	if hv == base.I32_trunc_sat_f64_u(z) {
		Y = aK
		goto l
	}
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(c1+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(hv)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ei
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kQ
	oy = Fn2093(m, b+736, b+720)
	a = m.M
	if oy != 0 {
		Y = aK
		goto l
	}
dL:
	hw = aK + 20
	if hw < ho {
		aK = hw
		goto dK
	}
	goto c
cj:
	hr = hp
	goto ck
dJ:
	if hu&32 == 0 {
		goto dM
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kS
	hx = b + 1712
	oz = 0
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	qv = *(*float64)(unsafe.Add(a, uint32(b+784)))
	bs = hy + base.I32_trunc_sat_f64_u(qv)
	oA = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	c2 = hy + oA
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+19)))
	bt = c3 & 31
	hz = *(*int32)(unsafe.Add(a, uint32(bs)))
	hA = int32(1) << (uint(c3) % 32)
	if hA < 16 {
		bu = oz
		goto ay
	}
	if 15 < uint32(bt) {
		goto dN
	}
	aS = base.F64_convert_i32_u(int32(5) << (uint(bt) % 32))
dO:
	if base.F64_gt(aS, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(aS, float64(2.147483648e+09)) == 0 {
		goto az
	}
	bu = base.I32_trunc_sat_f64_s(aS)
ay:
	c4 = int32(int64(c2) + int64(int32(20)<<(uint(c3)%32)))
	if bu == 0 {
		goto dP
	}
	base.MemoryFill(m, c4, int32(0), bu)
dP:
	if hz < 1 {
		goto dQ
	}
	bv = 0
dR:
	oC = *(*int32)(unsafe.Add(a, uint32(c2+bv*20)))
	hB = oC
dS:
	aL = hB & int32(int64(int32(2)<<(uint(bt)%32))+int64(int32(-1)))
	if hA < 32769 {
		goto dT
	}
	hC = 2
	hD = c4 + int32(uint32(aL)>>(uint(hC)%32))*20 + aL<<(uint(hC)%32)&12
	oD = *(*int32)(unsafe.Add(a, uint32(hD)))
	if oD != 0 {
		goto aA
	}
	hE = bv + 1
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	c5 = hE
dU:
	if c5 != hz {
		bv = c5
		goto dR
	}
dQ:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(hx))) = ej
	*(*int64)(unsafe.Add(a, uint32(hx)+8)) = ej
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	oG = oF & 223
	*(*uint8)(unsafe.Add(a, uint32(bs)+4)) = uint8(oG)
dM:
	hH = n + aJ
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+19)))
	hI = int32(int64(hH) + int64(int32(20)<<(uint(c6)%32)))
	hJ = i
dV:
	aM = hJ & int32(int64(int32(2)<<(uint(c6)%32))+int64(int32(-1)))
	if int32(1)<<(uint(c6)%32) < 32769 {
		goto dW
	}
	hK = 2
	oH = *(*int32)(unsafe.Add(a, uint32(hI+int32(uint32(aM)>>(uint(hK)%32))*20+aM<<(uint(hK)%32)&12)))
	c7 = oH
dX:
	if c7 == 0 {
		goto c
	}
	c8 = aJ + -20 + c7*20
	c9 = n + c8
	oJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if oJ != i {
		goto dY
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if hL == base.I32_trunc_sat_f64_u(z) {
		Y = c8
		goto l
	}
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(c9)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(hL)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ek
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kU
	oK = Fn2093(m, b+768, b+752)
	a = m.M
	if oK != 0 {
		Y = c8
		goto l
	}
dY:
	hJ = aM + 1
	goto dV
az:
	oB = Fn1990(m, aS)
	a = m.M
	bu = oB
	goto ay
dN:
	aS = base.F64_convert_i32_s(int32(10) << (uint(bt) % 32))
	goto dO
dZ:
	hG = bv + 1
	*(*uint16)(unsafe.Add(a, uint32(hF))) = uint16(hG)
	c5 = hG
	goto dU
aA:
	hB = aL + 1
	goto dS
dT:
	hF = c4 + aL>>3*20 + aL<<1&14
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(hF))))
	if oE == 0 {
		goto dZ
	}
	goto aA
dW:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(hI+aM>>3*20+aM<<1&14))))
	c7 = oI
	goto dX
dG:
	if bq == 1 {
		goto c
	}
	hO = *(*int32)(unsafe.Add(a, _consts[58]))
	hP = bq * 24
	hQ = hO + hP
	hR = n + hQ
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(hR)+6)))
	if 11 < uint32(bx) {
		goto d0
	}
	if bx == 0 {
		goto c
	}
	oR = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	db = n + oR + 8
	dc = 0
d1:
	oS = *(*int32)(unsafe.Add(a, uint32(db)))
	if oS == i {
		goto d2
	}
	hS = dc + 1
	if bx != hS {
		db = db + 12
		dc = hS
		goto d1
	}
	goto c
aB:
	oU = *(*int32)(unsafe.Add(a, uint32(n+hU+hP)+8))
	hV = n + oU + by*12
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if hW == base.I32_trunc_sat_f64_u(z) {
		x = by
		goto i
	}
	el = int64(*(*uint8)(unsafe.Add(a, uint32(hV+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(hW)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = el
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kW
	oV = Fn2093(m, b+816, b+800)
	a = m.M
	if oV == 0 {
		goto c
	}
	x = by
	goto i
d2:
	hU = hO
	by = dc + 1
	goto aB
d0:
	hT = Fn1188(m, hQ, bx, i)
	a = m.M
	if hT == 0 {
		goto c
	}
	oT = *(*int32)(unsafe.Add(a, _consts[58]))
	hU = oT
	by = hT
	goto aB
dC:
	hX = -2147483648
	goto dD
dE:
	hY = 0
	goto dF
af:
	if i != 212292208 {
		goto aC
	}
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = er
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = le
	es = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = er
	pa = Fn2093(m, b+640, b+624)
	a = m.M
	if pa == 0 {
		goto aC
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lg
	goto b
cn:
	if B == 0 {
		goto d3
	}
	if B != 7 {
		goto aD
	}
	qx = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(qx) != 0 {
		goto aD
	}
d3:
	Fn1039(m, b+1664, cZ)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
d4:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if ep == 0 {
		goto cp
	}
	ao = ep
	goto ae
ac:
	oZ = *(*int32)(unsafe.Add(a, _consts[0]))
	qw = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	h0 = oZ + base.I32_trunc_sat_f64_u(qw)
	k2 = int64(*(*uint8)(unsafe.Add(a, uint32(h0)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k2
	o0 = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(o0)
	goto ad
co:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k1
	Fn662(m, b+1712, b+656)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if oY == 7 {
		goto ac
	}
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = en
	goto ad
aD:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eo
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k4
	h1 = base.I32_wrap_i64(eo)
	if h1 == 7 {
		goto aE
	}
	if h1 != 33 {
		goto d5
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k6
	Fn664(m, b+1696, b+704)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	qy = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bV = k7
	i6 = qy
d6:
	if base.I32_wrap_i64(bV) == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = i6
d7:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lc
	goto d4
aF:
	Fn1039(m, b+1712, cZ)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto d7
aE:
	o7 = *(*int32)(unsafe.Add(a, _consts[0]))
	qz = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	h2 = o7 + base.I32_trunc_sat_f64_u(qz)
	la = int64(*(*uint8)(unsafe.Add(a, uint32(h2)+5)))
	o8 = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	bV = la
	i6 = base.F64_convert_i32_s(o8)
	goto d6
d5:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k9
	Fn662(m, b+1712, b+688)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if o6 != 7 {
		goto aF
	}
	goto aE
aC:
	if base.I32_wrap_i64(ao) == 33 {
		goto d8
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = ao
	ai = i7
d9:
	bz = base.I32_wrap_i64(bW)
	if bz == 7 {
		bZ = bW
		dB = ai
		goto aG
	}
	if bz == 36 {
		goto ea
	}
	if bz != 72 {
		goto h
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = li
	J = Fn802(m, b+464)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if J == -1 {
		goto eb
	}
	de = base.I32_trunc_sat_f64_u(ai)
	df = f + de
	pc = *(*int32)(unsafe.Add(a, uint32(df)))
	if uint32(pc) <= uint32(J) {
		goto h
	}
	pd = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if uint32(pd) <= uint32(J) {
		goto h
	}
	pe = *(*int32)(unsafe.Add(a, uint32(df)+4))
	lj = *(*int64)(unsafe.Add(a, uint32(f+pe+J<<3)))
	if lj == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(de)
	dA = base.F64_convert_i32_s(J)
	if -1 < J {
		Z = J
		goto ec
	}
	if base.F64_gt(dA, float64(0)) != 0 {
		goto ed
	}
	h3 = 0
ee:
	Z = h3
ec:
	if 2147483646 < uint32(Z) {
		goto aH
	}
	if base.F64_ne(dA, base.F64_convert_i32_u(Z)) != 0 {
		goto aH
	}
	u = b + 1632
	h4 = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = h4 + de
	pf = *(*int32)(unsafe.Add(a, uint32(dg)))
	if uint32(pf) <= uint32(Z) {
		goto ef
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if uint32(Z) < uint32(pg) {
		goto eg
	}
ef:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(u))) = et
m:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto b
d8:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mh
	Fn661(m, l0, b+160, b+144, b+128)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	goto b
eh:
	x = dt + 1
	goto i
J:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(l0))) = eO
	goto b
aG:
	di = base.I32_trunc_sat_f64_u(dB)
	if bZ != 7 {
		goto ei
	}
	if di == 0 {
		goto J
	}
ei:
	if di == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	A = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ab = f + di
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if bB != 0 {
		goto ej
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = dB
	px = *(*int32)(unsafe.Add(a, uint32(ab)))
	dj = px * 20
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	h9 = dj + aN
	if base.I32_wrap_i64(w) != 5 {
		goto ek
	}
	if dj < 1 {
		goto d
	}
	ia = base.I32_trunc_sat_f64_u(A)
	ib = 2147483647
	if uint32(ia) < uint32(ib) {
		goto el
	}
	ic = ib
em:
	bC = aN
en:
	id = f + bC
	py = *(*int32)(unsafe.Add(a, uint32(id+4)))
	if py != ic {
		goto eo
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(id+18))))
	if pz&255 == 5 {
		ac = bC
		goto n
	}
eo:
	ie = bC + 20
	if ie < h9 {
		bC = ie
		goto en
	}
d:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eL
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lT
	iL = base.I32_wrap_i64(eL)
	if iL == 7 {
		goto aI
	}
	if iL != 33 {
		goto ep
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lV
	Fn664(m, b+1696, b+240)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
aJ:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b0
	if base.I32_wrap_i64(b0) != 0 {
		b1 = b0
		goto eq
	}
	Fn1039(m, b+1712, bz)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l4
	qI = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	iN = base.I32_trunc_sat_f64_u(ai)
	if base.I32_trunc_sat_f64_u(qI) == iN {
		goto er
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	b1 = l5
eq:
	if base.I32_wrap_i64(b1) == 33 {
		goto es
	}
	qJ = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	eN = b1
	dC = qJ
	iO = base.I32_trunc_sat_f64_u(ai)
et:
	if iO != base.I32_trunc_sat_f64_u(dC) {
		bW = eN
		ai = dC
		goto d9
	}
	goto J
h:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lJ
	Fn662(m, b+1712, b+400)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bY
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lK
	if bY == 0 {
		goto J
	}
	qF = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bZ = bY
	dB = qF
	goto aG
ea:
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1672)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	qC = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 0
	h5 = base.I32_trunc_sat_f64_u(qC)
	h6 = *(*int32)(unsafe.Add(a, uint32(f+h5)))
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	dh = Fn802(m, b+608)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if dh == -1 {
		goto eu
	}
	if h6 <= dh {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(h5)
	ja = base.F64_convert_i32_s(dh)
	if lt != 195 {
		goto ev
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = ja
	ey = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ey
	ez = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ez
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ez
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lw
	Fn697(m, b+1600, b+560, b+544)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
K:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eF
	jb = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if eG != 1 {
		goto ew
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if lB != 1 {
		goto y
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_eq(jb, qD) != 0 {
		goto h
	}
y:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lH
	goto b
eb:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if pj != 195 {
		goto h
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lq
	aa = b + 1712
	bA = b + 416
	pk = m.G0
	p = pk - 48
	m.G0 = p
	pl = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if pl == 195 {
		goto ex
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
aK:
	m.G0 = p + 48
	qB = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_eq(qB, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	pp = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ai))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(pp)
	goto b
ed:
	h3 = -1
	goto ee
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dA
	ev = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ev
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ev
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lm
	Fn656(m, b+1632, b+448, b+432)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	goto m
eg:
	ph = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	E = *(*int64)(unsafe.Add(a, uint32(h4+ph+Z<<3)))
	if E == 0 {
		eu = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = eu
		*(*int64)(unsafe.Add(a, uint32(u))) = eu
		goto m
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = E
		goto m
	}
	if E&4398046511104 != 0 {
		Fn1982(m, u, E)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
ex:
	pm = *(*int32)(unsafe.Add(a, _consts[0]))
	qA = *(*float64)(unsafe.Add(a, uint32(bA)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+base.I32_trunc_sat_f64_u(qA))))
	if pn != 6 {
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(aa))) = 0
		goto aK
	}
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = ew
	ex = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ex
	lr = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ls
	*(*int64)(unsafe.Add(a, uint32(p))) = ex
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ew
	po = Fn2093(m, p+16, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	if po != 0 {
		goto ey
	}
	i8 = float64(0)
ez:
	*(*float64)(unsafe.Add(a, uint32(aa))) = i8
	goto aK
ey:
	i8 = float64(1)
	goto ez
x:
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eE
	goto K
eu:
	if base.I32_wrap_i64(bX) != 195 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = i9
	pt = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i9))))
	if pt != 6 {
		goto x
	}
	eC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eC
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lA
	eD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eC
	pu = Fn2093(m, b+528, b+512)
	a = m.M
	if pu == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(h6)
	goto K
ev:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = ja
	eA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eA
	eB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eB
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eB
	ly = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ly
	Fn697(m, b+1600, b+592, b+576)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	goto K
ew:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	h8 = base.I32_wrap_i64(eG)
	if h8&-129 != 67 {
		goto eA
	}
	if h7&-129 == 67 {
		goto eB
	}
eA:
	if h8 != h7 {
		goto y
	}
	qE = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(jb) != base.I32_trunc_sat_f64_u(qE) {
		goto y
	}
	goto h
eB:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lF
	pv = Fn2093(m, b+496, b+480)
	a = m.M
	if pv != 0 {
		goto h
	}
	goto y
aL:
	if dw != 0 {
		x = dw
		goto i
	}
	goto d
aM:
	if base.F64_lt(aj, float64(0)) != 0 {
		goto eC
	}
	iJ = 2147483647
eD:
	if base.F64_ne(aj, aj) != 0 {
		goto eE
	}
	iK = iJ
eF:
	dw = iK
	goto aL
ej:
	if base.I32_wrap_i64(w) != 5 {
		goto eG
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if iy == 0 {
		goto d
	}
	pP = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[58]))
	pR = *(*int32)(unsafe.Add(a, uint32(f+pQ+bB*24)+8))
	bH = f + 17 + pR
	dt = pP
eH:
	pS = *(*int32)(unsafe.Add(a, uint32(bH+-5)))
	if pS != base.I32_trunc_sat_f64_u(A) {
		goto eI
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if pT&255 == 5 {
		goto eh
	}
eI:
	iz = dt + 1
	if iy != iz {
		bH = bH + 12
		dt = iz
		goto eH
	}
	goto d
n:
	if ac == 0 {
		goto d
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aj = base.F64_add(base.F64_div(base.F64_convert_i32_s(ac-pO), float64(20)), float64(1))
	if base.F64_gt(aj, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aj, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	dw = base.I32_trunc_sat_f64_s(aj)
	goto aL
ek:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if ig&8 != 0 {
		goto eJ
	}
	if dj < 1 {
		goto d
	}
	aO = aN
eK:
	dk = f + aO
	pA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if pA != i {
		goto eL
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	if ih == base.I32_trunc_sat_f64_u(A) {
		ac = aO
		goto n
	}
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(dk+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(ih)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eH
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lM
	pB = Fn2093(m, b+304, b+288)
	a = m.M
	if pB != 0 {
		ac = aO
		goto n
	}
eL:
	ii = aO + 20
	if ii < h9 {
		aO = ii
		goto eK
	}
	goto d
el:
	ic = ia
	goto em
eJ:
	if ig&32 == 0 {
		goto eM
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lO
	ij = b + 1712
	pC = 0
	ik = *(*int32)(unsafe.Add(a, _consts[0]))
	qG = *(*float64)(unsafe.Add(a, uint32(b+352)))
	bD = ik + base.I32_trunc_sat_f64_u(qG)
	pD = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	dl = ik + pD
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+19)))
	bE = dm & 31
	il = *(*int32)(unsafe.Add(a, uint32(bD)))
	im = int32(1) << (uint(dm) % 32)
	if im < 16 {
		bF = pC
		goto aN
	}
	if 15 < uint32(bE) {
		goto eN
	}
	aT = base.F64_convert_i32_u(int32(5) << (uint(bE) % 32))
eO:
	if base.F64_gt(aT, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aT, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	bF = base.I32_trunc_sat_f64_s(aT)
aN:
	dn = int32(int64(dl) + int64(int32(20)<<(uint(dm)%32)))
	if bF == 0 {
		goto eP
	}
	base.MemoryFill(m, dn, int32(0), bF)
eP:
	if il < 1 {
		goto eQ
	}
	bG = 0
eR:
	pF = *(*int32)(unsafe.Add(a, uint32(dl+bG*20)))
	in = pF
eS:
	aP = in & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if im < 32769 {
		goto eT
	}
	io = 2
	ip = dn + int32(uint32(aP)>>(uint(io)%32))*20 + aP<<(uint(io)%32)&12
	pG = *(*int32)(unsafe.Add(a, uint32(ip)))
	if pG != 0 {
		goto aP
	}
	iq = bG + 1
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	do = iq
eU:
	if do != il {
		bG = do
		goto eR
	}
eQ:
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(ij))) = eI
	*(*int64)(unsafe.Add(a, uint32(ij)+8)) = eI
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	pJ = pI & 223
	*(*uint8)(unsafe.Add(a, uint32(bD)+4)) = uint8(pJ)
eM:
	it = f + aN
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(it)+19)))
	iu = int32(int64(it) + int64(int32(20)<<(uint(dp)%32)))
	iv = i
eV:
	aQ = iv & int32(int64(int32(2)<<(uint(dp)%32))+int64(int32(-1)))
	if int32(1)<<(uint(dp)%32) < 32769 {
		goto eW
	}
	iw = 2
	pK = *(*int32)(unsafe.Add(a, uint32(iu+int32(uint32(aQ)>>(uint(iw)%32))*20+aQ<<(uint(iw)%32)&12)))
	dq = pK
eX:
	if dq == 0 {
		goto d
	}
	dr = aN + -20 + dq*20
	ds = f + dr
	pM = *(*int32)(unsafe.Add(a, uint32(ds)))
	if pM != i {
		goto eY
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if ix == base.I32_trunc_sat_f64_u(A) {
		ac = dr
		goto n
	}
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(ds)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(ix)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eJ
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lQ
	pN = Fn2093(m, b+336, b+320)
	a = m.M
	if pN != 0 {
		ac = dr
		goto n
	}
eY:
	iv = aQ + 1
	goto eV
aO:
	pE = Fn1990(m, aT)
	a = m.M
	bF = pE
	goto aN
eN:
	aT = base.F64_convert_i32_s(int32(10) << (uint(bE) % 32))
	goto eO
eZ:
	is = bG + 1
	*(*uint16)(unsafe.Add(a, uint32(ir))) = uint16(is)
	do = is
	goto eU
aP:
	in = aP + 1
	goto eS
eT:
	ir = dn + aP>>3*20 + aP<<1&14
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	if pH == 0 {
		goto eZ
	}
	goto aP
eW:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(iu+aQ>>3*20+aQ<<1&14))))
	dq = pL
	goto eX
eG:
	if bB == 1 {
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, _consts[58]))
	iB = bB * 24
	iC = iA + iB
	iD = f + iC
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(iD)+6)))
	if 11 < uint32(bI) {
		goto e0
	}
	if bI == 0 {
		goto d
	}
	pU = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	du = f + pU + 8
	dv = 0
e1:
	pV = *(*int32)(unsafe.Add(a, uint32(du)))
	if pV == i {
		goto e2
	}
	iE = dv + 1
	if bI != iE {
		du = du + 12
		dv = iE
		goto e1
	}
	goto d
aQ:
	pX = *(*int32)(unsafe.Add(a, uint32(f+iG+iB)+8))
	iH = f + pX + bJ*12
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	if iI == base.I32_trunc_sat_f64_u(A) {
		x = bJ
		goto i
	}
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(iH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_s(iI)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eK
	lR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lS
	pY = Fn2093(m, b+384, b+368)
	a = m.M
	if pY == 0 {
		goto d
	}
	x = bJ
	goto i
e2:
	iG = iA
	bJ = dv + 1
	goto aQ
e0:
	iF = Fn1188(m, iC, bI, i)
	a = m.M
	if iF == 0 {
		goto d
	}
	pW = *(*int32)(unsafe.Add(a, _consts[58]))
	iG = pW
	bJ = iF
	goto aQ
eC:
	iJ = -2147483648
	goto eD
eE:
	iK = 0
	goto eF
aI:
	qH = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	iM = f + base.I32_trunc_sat_f64_u(qH)
	lY = int64(*(*uint8)(unsafe.Add(a, uint32(iM)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lY
	p2 = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(p2)
	goto aJ
ep:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lX
	Fn662(m, b+1712, b+224)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if p1 == 7 {
		goto aI
	}
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eM
	goto aJ
er:
	p5 = Fn975(m)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 7
	jc = base.F64_convert_i32_u(p5)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = jc
	eN = 7
	dC = jc
	iO = iN
	goto et
es:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mb
	Fn661(m, l0, b+208, b+192, b+176)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto b
e3:
	qh = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	iU = ad + qh
	iV = K << 3
	mq = int64(*(*uint8)(unsafe.Add(a, uint32(iU+K+iV&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mq
	qL = *(*float64)(unsafe.Add(a, uint32(iU+iV+K&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = qL
	goto b
dy:
	qf = m.G0
	j = qf - 48
	m.G0 = j
	qg = *(*int32)(unsafe.Add(a, _consts[0]))
	iT = qg + (dx + dy)
	jd = *(*float64)(unsafe.Add(a, uint32(iT)+8))
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(iT)+17)))
	if ap != 58 {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ap
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = jd
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ap
	eQ = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eQ
	*(*int64)(unsafe.Add(a, uint32(j))) = eQ
	Fn2090(m, j+32, j)
	a = m.M
	mo = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mp
e5:
	m.G0 = j + 48
	goto b
dx:
	p9 = 0
	qa = *(*int32)(unsafe.Add(a, _consts[58]))
	qb = *(*int32)(unsafe.Add(a, uint32(ad+qa+iP*24)+8))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(ad+qb+K*12+16))))
	if qc&1 == p9 {
		goto e3
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	iQ = K<<3 + K&-8 + 8
	iR = qd
	goto dz
dA:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mn
	Fn1311(m, l0, b+272, b+256)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto b
e4:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*float64)(unsafe.Add(a, uint32(l0))) = jd
	goto e5
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, d, dt, jh, ji, du, jj, jk, dv, jl, jm, jn, jo, jp, jq, bF int64
	var jr, js, jt, ju, dw, dx, jv, jw, Z, jx, jy, jz, jA, dy, dz, jB int64
	var jC, jD, jE, jF, jG, jH, jI, bG, jJ, dA, dB, jK, jL, aa, jM, jN int64
	var jO, jP, bH, jQ, dC, jR, jS, dD, jT, jU, jV, jW, jX, jY, jZ, dE int64
	var dF, j0, j1, j2, j3, r, j4, j5, dG, j6, j7, J, bI, dH, dI, j8 int64
	var j9, ab, ka, kb, kc, kd, ke, kf, bJ, kg, dJ, dK, dL, kh, ki, dM int64
	var kj, kk, dN, dO, aI, bK, dP, z, dQ, kl, km, dR, dS, dT, dU, kn int64
	var ko, kp, kq, kr, k, ks, kt, dV, ku, kv, kw, kx, dW, dX, ky, kz int64
	var dY, kA, kB, kC, dZ, d0, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var d1, kN, kO, d2, kP, kQ, bL, kR, kS, aJ, kT, kU, d3, bM, kV, kW int64
	var d4, kX, kY, kZ, k0, k1, d5, d6, d7, d8, k2, k3, k4, k5, d9, g int64
	var ea, k6, k7, k8, k9, eb, ec, la, lb, ed, lc, ld, ee, le, lf, lg int64
	var lh, li, ef, lj, lk, ll, eg, lm, ln, lo, lp, lq, lr, ls, bN, lt int64
	var lu, lv, lw, lx, eh, ei, ly, lz, aK, lA, lB, lC, lD, lE, lF, lG int64
	var lH, ej, lI, lJ, lK, lL, lM, lN, lO, bO, ac, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l4, l5, ek, el, em, en, l6, l7, l8, l9 int64
	var eo, ep, ma, mb, eq, mc, md, er, me, mf, mg, mh, mi, es, mj, mk int64
	var bP, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, bQ, mx, bR int64
	var my, mz, et, mA, mB, mC, mD, mE, mF, mG, mH, eu, mI, mJ, ev, mK int64
	var mL, bS, mM, mN, mO, mP, mQ, mR, mS, mT, bT, mU, mV, mW, mX int64
	var mY, b, aL, s, w, K, ew, L, f, bU, ex, ey, ez, eA, eB, bV int32
	var bW, ad, eC, eD, eE, eF, bX, aM, ae, eG, eH, eI, bY, bZ, eJ, eK int32
	var eL, eM, eN, b0, aN, eO, eP, mZ, eQ, aO, b1, m0, eR, D, eS, eT int32
	var af, E, eU, b2, ag, eV, eW, ah, b3, m1, eX, m2, eY, b4, b5, aP int32
	var eZ, e0, e1, aQ, b6, aR, m3, e2, ai, e3, e4, m4, e5, e6, m5, e7 int32
	var b7, m6, m7, e8, b8, e9, fa, aj, fb, m8, m9, b9, ca, cb, na, fc int32
	var nb, ak, nc, fd, fe, ff, fg, aS, nd, cc, cd, ne, fh, fi, nf, aT int32
	var fj, ng, fk, fl, nh, fm, fn, ce, cf, ni, fo, cg, fp, nj, fq, al int32
	var nk, t, fr, fs, nl, ft, fu, fv, nm, fw, fx, nn, fy, fz, no, np int32
	var nq, fA, nr, ns, ch, nt, nu, nv, ci, nw, nx, fB, ny, nz, nA, nB int32
	var fC, nC, nD, nE, fD, nF, nG, nH, nI, fE, nJ, nK, nL, fF, fG, fH int32
	var nM, cj, nN, fI, nO, ck, fJ, cl, nP, nQ, nR, nS, nT, nU, fK, nV int32
	var fL, nW, nX, nY, nZ, x, cm, cn, fM, N, aU, fN, fO, fP, fQ, fR int32
	var co, cp, am, fS, fT, fU, fV, cq, aV, an, fW, fX, fY, cr, cs, fZ int32
	var f0, f1, f2, f3, ct, aW, f4, f5, n0, f6, aX, cu, n1, f7, F, f8 int32
	var f9, ao, aY, n2, n3, A, e, l, u, n4, G, aZ, n5, cv, ap, ga int32
	var gb, gc, gd, a0, ge, n6, n7, gf, gg, aq, cw, n8, gh, n9, gi, gj int32
	var oa, gk, a1, ob, cx, cy, a2, gl, gm, oc, a3, cz, a4, od, gn, ar int32
	var gp, gq, oe, gr, gs, of, gt, cA, og, oh, gu, cB, gv, gw, as, gx int32
	var oi, oj, cC, cD, cE, ok, gy, ol, O, om, gz, gA, gB, on, oo, gC int32
	var a5, op, oq, gD, gE, gF, gG, gH, gI, a6, or, cF, cG, os, gJ, gK int32
	var ot, gL, gM, ou, gN, gO, gP, ov, p, ow, ox, cH, oy, oz, oA, oB int32
	var cI, oC, oD, oE, gQ, oF, cJ, oG, oH, oI, a7, oJ, oK, oL, gR, n int32
	var gS, gT, gU, gV, gW, oM, a8, gX, oN, gY, at, P, oO, B, gZ, g0 int32
	var oP, a9, oQ, g1, oR, cK, g2, g3, oS, oT, g4, oU, g5, g6, oV, oW int32
	var oX, g7, g8, oY, cL, oZ, o0, o1, cM, o2, o3, g9, o4, o5, o6, ha int32
	var h, H, c, Q, ba, o7, cN, au, hb, hc, hd, he, bb, hf, o8, o9 int32
	var hg, hh, av, cO, pa, hi, pb, hj, hk, pc, hl, bc, pd, cP, cQ, bd int32
	var hm, hn, pe, be, cR, bf, pf, ho, aw, hp, hq, pg, hr, hs, ph, ht int32
	var cS, pi, pj, hu, cT, hv, hw, ax, hx, pk, pl, cU, cV, cW, pm, hy int32
	var pn, R, po, hz, pp, pq, pr, bg, cX, ps, pt, hA, hB, hC, hD, hE int32
	var bh, pu, cY, cZ, pv, hF, hG, pw, bi, hH, px, hI, hJ, py, hK, hL int32
	var c0, hM, pz, pA, pB, hN, pC, hO, pD, pE, pF, hP, pG, pH, hQ, c1 int32
	var hR, pI, bj, pJ, hS, bk, hT, hU, pK, hV, ay, hW, pL, hX, hY, pM int32
	var pN, pO, c2, hZ, pP, pQ, S, h0, h1, c3, T, bl, pR, c4, az, h2 int32
	var bm, h3, pS, pT, h4, h5, aA, c5, pU, h6, pV, h7, h8, pW, h9, bn int32
	var pX, c6, c7, bo, ia, ib, pY, bp, c8, bq, pZ, ic, aB, id, ie, p0 int32
	var ig, ih, p1, ii, c9, p2, p3, ij, da, ik, il, aC, im, p4, p5, db int32
	var dc, dd, p6, in, p7, U, p8, io, p9, qa, qb, br, de, qc, qd, ip int32
	var iq, ir, is, it, bs, qe, df, dg, qf, iu, iv, qg, bt, iw, qh, ix int32
	var iy, qi, iz, iA, dh, iB, qj, qk, ql, iC, qm, iD, qn, qo, iE, iF int32
	var di, aD, qp, iG, bu, iH, iI, qq, iJ, iK, qr, iL, iM, qs, iN, qt int32
	var dj, qu, qv, qw, bv, qx, qy, qz, qA, qB, aE, v, iO, iP, qC, iQ int32
	var iR, iS, qD, iT, iU, qE, iV, iW, qF, qG, qH, iX, qI, qJ, dk, qK int32
	var qL, qM, dl, qN, qO, iY, qP, qQ, qR, qS, qT, qU int32
	var qV, bw, I, V, qW, qX, iZ, bx, qY, by, qZ, bz, q0, bA, o, dm float64
	var bB, q1, bC, i0, q2, dn, i1, i2, C, i, q3, aF, W, q4, i3, i4 float64
	var i5, i6, do, q5, bD, q6, q7, q8, q9, ra, y, i7, j, rb, aG, X float64
	var rc, rd, re, i8, dp, rf, i9, dq, rg, ja, dr, rh, aH, Y, ri, jb float64
	var rj, jc, jd, je, jf, ds, rk, bE, rl, jg float64
	q = 0
	mY = m.G0
	b = mY - 1776
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = q
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = base.I32_wrap_i64(d)
	qV = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(qV)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 7 {
		goto b
	}
	if s == 0 {
		goto b
	}
	if aL&-129 != 67 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = base.I32_trunc_sat_f64_u(bw)
	ew = 2147483647
	if uint32(K) < uint32(ew) {
		goto aL
	}
	L = ew
aM:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(f+K)))
	if aL != 67 {
		goto aN
	}
	ex = 1
	ey = bU << (uint(ex) % 32)
	if ex <= ey {
		goto aO
	}
	D = 374761393
m:
	eS = (int32(uint32(D)>>15) ^ D) * -2048144777
	eT = (int32(uint32(eS)>>13) ^ eS) * -1028477379
	af = int32(uint32(eT)>>16) ^ eT
	E = f + s
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	switch eU {
	case 0:
		goto aP
	case 1:
		goto b
	default:
	}
	fd = *(*int32)(unsafe.Add(a, _consts[58]))
	fe = eU * 24
	ff = fd + fe
	fg = f + ff
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(fg)+6)))
	if 11 < uint32(aS) {
		goto aQ
	}
	if aS == 0 {
		goto b
	}
	nd = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	cc = 0
	cd = f + nd + 8
aR:
	ne = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ne == af {
		goto aS
	}
	fh = cc + 1
	if aS == fh {
		goto b
	}
	cc = fh
	cd = cd + 12
	goto aR
aT:
	Fn2001(m, 42, 3360)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn2001(m, 42, 3672)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2001(m, 42, 3632)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1776
	return
b:
	if w != 33 {
		goto aW
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aL != 7 {
		Z = d
		by = bx
		goto H
	}
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		Z = d
		by = bx
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	dw = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dx
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jv
	Fn660(m, b+1728, b+96, b+80)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	qY = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	Z = jw
	by = qY
H:
	fC = base.I32_wrap_i64(Z)
	if fC != 5 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = by
I:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dz
	jB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	jD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jG
	Fn665(m, b+1760, b+48, b+32, b+16, b)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_eq(qZ, float64(0)) != 0 {
		goto aY
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jI
	goto c
aL:
	L = K
	goto aM
aN:
	b0 = L + bU
	if bU < 4 {
		aO = L
		b1 = 374761393
		goto aZ
	}
	aN = L
	eO = 374761393
a0:
	eP = aN + 4
	mZ = *(*int32)(unsafe.Add(a, uint32(f+4+aN)))
	eQ = base.I32_rotl(mZ*-1028477379+eO, int32(17)) * 668265263
	if aN+8 <= b0 {
		aN = eP
		eO = eQ
		goto a0
	}
	aO = eP
	b1 = eQ
aZ:
	if b0 == aO {
		D = b1
		goto m
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(f+aO)+4))
	eR = -1
	D = base.I32_rotl(m0&int32(int64(eR<<(uint((b0-aO)<<3)%32))^int64(eR))*-1028477379+b1, int32(17)) * 668265263
	goto m
aO:
	ez = ey + L
	eA = 0
	eB = eA
	bV = eA
	bW = 374761393
	ad = L + 2
a1:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f+ad+2))))
	eD = int32(int64(eC&255<<(uint(bV)%32)) | int64(eB))
	eE = bV + 8
	if eE != 32 {
		bX = eD
		aM = eE
		ae = bW
		goto a2
	}
	eF = 0
	bX = eF
	aM = eF
	ae = base.I32_rotl(eD*-1028477379+bW, int32(17)) * 668265263
a2:
	eG = int32(uint32(eC) >> 8)
	if eG == 0 {
		bY = bX
		bZ = aM
		goto a3
	}
	eH = int32(int64(eG<<(uint(aM)%32)) | int64(bX))
	eI = aM + 8
	if eI == 32 {
		goto a4
	}
	bY = eH
	bZ = eI
a3:
	if ez <= ad {
		goto a5
	}
	eL = bY
	eM = bZ
	eN = ae
a6:
	eB = eL
	bV = eM
	bW = eN
	ad = ad + 2
	goto a1
a5:
	if bZ == 0 {
		D = ae
		goto m
	}
	D = base.I32_rotl(bY*-1028477379+ae, int32(17)) * 668265263
	goto m
a4:
	eJ = base.I32_rotl(eH*-1028477379+ae, int32(17)) * 668265263
	eK = 0
	if ad < ez {
		eL = eK
		eM = eK
		eN = eJ
		goto a6
	}
	D = eJ
	goto m
v:
	jn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jo
	ni = *(*int32)(unsafe.Add(a, _consts[58]))
	qW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	fo = f + base.I32_trunc_sat_f64_u(qW)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(fo)+6)))
	if cg != 0 {
		goto a7
	}
	fp = fo + 12
a8:
	nj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if cg != 0 {
		goto a9
	}
	fq = 20
ba:
	al = cf + -1
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f+nj+fq*al+16))))
	if nk&9 != 8 {
		goto b
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jq
	qX = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	t = base.I32_trunc_sat_f64_u(qX)
	fr = f + t
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(fr)+6)))
	if nl != 0 {
		goto bb
	}
	ft = f + fs + al*20
	*(*uint8)(unsafe.Add(a, uint32(ft)+17)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(ft)+8)) = iZ
bc:
	if uint32(base.I32_wrap_i64(bF)) < 3 {
		goto i
	}
	if t == 0 {
		goto i
	}
	nm = 0
	fw = *(*int32)(unsafe.Add(a, _consts[6]))
	if fw == nm {
		goto i
	}
	fx = int32(uint32(t) >> 4)
	if uint32(t) < uint32(fw) {
		goto bd
	}
	nn = *(*int32)(unsafe.Add(a, _consts[8]))
	fy = int32(uint32(t) >> 5)
	fz = nn + fy&134217472 + fy&224
	jr = *(*int64)(unsafe.Add(a, uint32(fz)))
	js = *(*int64)(unsafe.Add(a, uint32(fz)+16))
	if jr&(int64(1)<<(uint(base.I64_extend_i32_u(fx))%64))&(js^-1) == 0 {
		goto be
	}
bd:
	no = *(*int32)(unsafe.Add(a, _consts[7]))
	np = 1
	*(*uint8)(unsafe.Add(a, uint32(no+int32(uint32(t)>>9)))) = uint8(np)
be:
	nq = *(*int32)(unsafe.Add(a, _consts[5]))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(nq+fx))))
	if fA == 7 {
		goto i
	}
	if fA == 246 {
		goto i
	}
	nr = 7
	ns = *(*int32)(unsafe.Add(a, _consts[59]))
	ch = int32(uint32(t) >> 13)
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns+ch))))
	switch nt + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
i:
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ju
	goto c
J:
	if ce == 0 {
		goto b
	}
	cf = ce
	goto v
K:
	if base.F64_lt(V, float64(0)) != 0 {
		goto bh
	}
	fm = 2147483647
bi:
	if base.F64_ne(V, V) != 0 {
		goto bj
	}
	fn = fm
bk:
	ce = fn
	goto J
aP:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eV&8 != 0 {
		goto bl
	}
	eW = b2 * 20
	if eW < 1 {
		goto b
	}
	ah = ag
bm:
	b3 = f + ah
	m1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if m1 != af {
		goto bn
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	if eX == K {
		ak = ah
		goto s
	}
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(b3+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(eX)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dt
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ji
	m2 = Fn2093(m, b+1536, b+1520)
	a = m.M
	if m2 != 0 {
		ak = ah
		goto s
	}
bn:
	eY = ah + 20
	if eY < eW+ag {
		ah = eY
		goto bm
	}
	goto b
s:
	if ak == 0 {
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(ak-nc), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ce = base.I32_trunc_sat_f64_s(V)
	goto J
bl:
	if eV&32 == 0 {
		goto bo
	}
	b4 = f + ag
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+19)))
	aP = b5 & 31
	eZ = int32(1) << (uint(b5) % 32)
	if eZ < 16 {
		aQ = 0
		goto L
	}
	if 15 < uint32(aP) {
		goto bp
	}
	I = base.F64_convert_i32_u(int32(5) << (uint(aP) % 32))
bq:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto M
	}
	aQ = base.I32_trunc_sat_f64_s(I)
L:
	b6 = int32(int64(b4) + int64(int32(20)<<(uint(b5)%32)))
	if aQ == 0 {
		goto br
	}
	base.MemoryFill(m, b6, int32(0), aQ)
br:
	if b2 < 1 {
		goto bs
	}
	aR = 0
bt:
	m3 = *(*int32)(unsafe.Add(a, uint32(b4+aR*20)))
	e2 = m3
bu:
	ai = e2 & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if eZ < 32769 {
		goto bv
	}
	e3 = 2
	e4 = b6 + int32(uint32(ai)>>(uint(e3)%32))*20 + ai<<(uint(e3)%32)&12
	m4 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if m4 != 0 {
		goto N
	}
	e5 = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	b7 = e5
bw:
	if b7 != b2 {
		aR = b7
		goto bt
	}
bs:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	m7 = m6 & 223
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(m7)
bo:
	e8 = f + ag
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+19)))
	e9 = int32(int64(e8) + int64(int32(20)<<(uint(b8)%32)))
	fa = af
bx:
	aj = fa & int32(int64(int32(2)<<(uint(b8)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b8)%32) < 32769 {
		goto by
	}
	fb = 2
	m8 = *(*int32)(unsafe.Add(a, uint32(e9+int32(uint32(aj)>>(uint(fb)%32))*20+aj<<(uint(fb)%32)&12)))
	b9 = m8
bz:
	if b9 == 0 {
		goto b
	}
	ca = ag + -20 + b9*20
	cb = f + ca
	na = *(*int32)(unsafe.Add(a, uint32(cb)))
	if na != af {
		goto bA
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if fc == K {
		ak = ca
		goto s
	}
	du = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(fc)
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = du
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jk
	nb = Fn2093(m, b+1568, b+1552)
	a = m.M
	if nb != 0 {
		ak = ca
		goto s
	}
bA:
	fa = aj + 1
	goto bx
M:
	if base.F64_lt(I, float64(0)) != 0 {
		goto bB
	}
	e0 = 2147483647
bC:
	if base.F64_ne(I, I) != 0 {
		goto bD
	}
	e1 = e0
bE:
	aQ = e1
	goto L
bp:
	I = base.F64_convert_i32_s(int32(10) << (uint(aP) % 32))
	goto bq
bB:
	e0 = -2147483648
	goto bC
bD:
	e1 = 0
	goto bE
bF:
	e7 = aR + 1
	*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(e7)
	b7 = e7
	goto bw
N:
	e2 = ai + 1
	goto bu
bv:
	e6 = b6 + ai>>3*20 + ai<<1&14
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if m5 == 0 {
		goto bF
	}
	goto N
by:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+aj>>3*20+aj<<1&14))))
	b9 = m9
	goto bz
O:
	ng = *(*int32)(unsafe.Add(a, uint32(f+fj+fe)+8))
	fk = f + ng + aT*12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl == K {
		cf = aT
		goto v
	}
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(fk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(fl)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dv
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jm
	nh = Fn2093(m, b+1504, b+1488)
	a = m.M
	if nh == 0 {
		goto b
	}
	cf = aT
	goto v
aS:
	aT = cc + 1
	fj = fd
	goto O
aQ:
	fi = Fn1188(m, ff, aS, af)
	a = m.M
	if fi == 0 {
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, _consts[58]))
	aT = fi
	fj = nf
	goto O
bh:
	fm = -2147483648
	goto bi
bj:
	fn = 0
	goto bk
a7:
	fp = f + ni + cg*24 + 8
	goto a8
a9:
	fq = 12
	goto ba
bb:
	fu = f + fs
	fv = al << 3
	*(*float64)(unsafe.Add(a, uint32(fu+fv+al&-8+8))) = iZ
	*(*uint8)(unsafe.Add(a, uint32(fu+al+fv&-64))) = uint8(bF)
	goto bc
P:
	nA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(nA+int32(uint32(t)>>4)))) = uint8(nr)
	goto i
bg:
	if t&8191 != 0 {
		goto i
	}
	goto P
bf:
	nu = 0
	nv = *(*int32)(unsafe.Add(a, _consts[60]))
	ci = nv + ch*12
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	if nw&8 == nu {
		fB = ch
		goto bG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fB = nx
bG:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	nz = base.I32_rem_u_s(t-fB<<13, ny)
	if nz == 0 {
		goto P
	}
	goto i
k:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = c + cj
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if ba != 0 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dm
	o7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cN = o7 * 20
	au = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hb = cN + au
	if H == 0 {
		goto bI
	}
	if cN < 1 {
		goto e
	}
	hc = base.I32_trunc_sat_f64_u(j)
	hd = 2147483647
	if uint32(hc) < uint32(hd) {
		goto bJ
	}
	he = hd
bK:
	bb = au
bL:
	hf = c + bb
	o8 = *(*int32)(unsafe.Add(a, uint32(hf+4)))
	if o8 != he {
		goto bM
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(hf+18))))
	if o9&255 == 5 {
		R = bb
		goto n
	}
bM:
	hg = bb + 20
	if hg < hb {
		bb = hg
		goto bL
	}
e:
	if w != 7 {
		goto bN
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ee
	le = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = le
	hM = base.I32_wrap_i64(ee)
	if hM == 7 {
		goto Q
	}
	if hM != 33 {
		goto bO
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lg
	Fn664(m, b+1744, b+624)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
R:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ll
bP:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lw
	if h == 212292208 {
		goto bQ
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bO = lx
bR:
	if bO == 0 {
		goto l
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	c2 = base.I32_trunc_sat_f64_u(i9)
	ac = bO
	dq = i9
S:
	if ac != 7 {
		goto bS
	}
	if c2 == 0 {
		goto l
	}
bS:
	hZ = base.I32_wrap_i64(ac)
	if hZ == 7 {
		ek = ac
		ja = dq
		goto T
	}
	if hZ != 33 {
		goto bT
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lW
	Fn665(m, b+1760, b+528, b+512, b+496, b+480)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lY
	goto c
U:
	g = d9
	j = i7
	h = ha
	H = 1
	goto k
o:
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kt
	u = Fn802(m, b+1104)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	G = e + cj
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if aZ != 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dm
	n5 = *(*int32)(unsafe.Add(a, uint32(G)))
	cv = n5 * 20
	ap = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ga = cv + ap
	if A == 0 {
		goto bV
	}
	if cv < 1 {
		goto t
	}
	gb = base.I32_trunc_sat_f64_u(i)
	gc = 2147483647
	if uint32(gb) < uint32(gc) {
		goto bW
	}
	gd = gc
bX:
	a0 = ap
bY:
	ge = e + a0
	n6 = *(*int32)(unsafe.Add(a, uint32(ge+4)))
	if n6 != gd {
		goto bZ
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(ge+18))))
	if n7&255 == 5 {
		O = a0
		goto p
	}
bZ:
	gf = a0 + 20
	if gf < ga {
		a0 = gf
		goto bY
	}
t:
	p = 0
f:
	if u != -1 {
		goto b0
	}
	g = k
	j = i
	h = l
	H = A
	goto k
V:
	cn = base.I32_trunc_sat_f64_u(C)
	fM = 2147483647
	if uint32(cn) < uint32(fM) {
		goto b1
	}
	N = fM
b2:
	aU = *(*int32)(unsafe.Add(a, uint32(x+cn)))
	if cm != 67 {
		goto b3
	}
	fN = 1
	fO = aU << (uint(fN) % 32)
	if fN <= fO {
		goto b4
	}
	F = 374761393
q:
	f8 = (int32(uint32(F)>>15) ^ F) * -2048144777
	f9 = (int32(uint32(f8)>>13) ^ f8) * -1028477379
	ao = int32(uint32(f9)>>16) ^ f9
	if w == 72 {
		goto b5
	}
	g = z
	j = C
	h = ao
	H = 0
	goto k
W:
	d9 = dP
	i7 = i2
	ha = 0
	goto U
b6:
	Fn2001(m, 42, 2984)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2001(m, 42, 51152)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bG
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jJ
	if base.I32_wrap_i64(bG) == 7 {
		J = d
		bI = bG
		goto X
	}
	if 11 < uint32(w+-80) {
		goto b7
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aL != 7 {
		aa = d
		bA = bz
		goto Y
	}
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		aa = d
		bA = bz
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	dA = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dA
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dB
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jK
	Fn660(m, b+1728, b+1440, b+1424)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	q0 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	aa = jL
	bA = q0
Y:
	fD = base.I32_wrap_i64(aa)
	if fD != 5 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bA
Z:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bH
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jQ
	if bH&4294967167 == 67 {
		goto b9
	}
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dC
ca:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dD
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jT
	if base.I32_wrap_i64(dD) != 1 {
		r = bH
		goto g
	}
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	jV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jU
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jZ
	Fn731(m, l0, b+1360, b+1344, b+1328)
	a = m.M
	nH = m.ExcPending
	if nH == 0 {
		goto c
	}
a:
	return
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = by
	if fC&-129 == 67 {
		jx = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jx
		jy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jy
		goto I
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	Fn575(m, b+1744, b+64)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto I
X:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	cj = base.I32_trunc_sat_f64_u(dm)
	if cj == 0 {
		goto b6
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_wrap_i64(J) != 7 {
		ab = J
		bC = bB
		goto aa
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		ab = J
		bC = bB
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	dH = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dI
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j8
	Fn660(m, b+1728, b+1312, b+1296)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	q1 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	ab = j9
	bC = q1
aa:
	fI = base.I32_wrap_i64(ab)
	if fI != 5 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bC
ab:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kf
	if w != 36 {
		goto cc
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*int32)(unsafe.Add(a, uint32(ck+s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bJ
	kg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kg
	cl = Fn802(m, b+1264)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if cl == -1 {
		goto cd
	}
	if cl < fJ {
		goto ce
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dJ
w:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if nT != 0 {
		goto cf
	}
	q2 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(q2) == 0 {
		goto cg
	}
cf:
	Fn2001(m, 42, 3016)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j5
	Fn662(m, b+1680, b+1376)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if base.I32_wrap_i64(dG) == 7 {
		J = r
		bI = dG
		goto X
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j7
	goto c
b7:
	if w != 9 {
		r = d
		goto g
	}
	if d&4294967167 != 67 {
		r = d
		goto g
	}
	nI = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = nI + s
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+20)))
	if nJ&255 != 0 {
		r = d
		goto g
	}
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dE
	dF = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dF
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dE
	nK = Fn2093(m, b+1472, b+1456)
	a = m.M
	if nK == 0 {
		r = d
		goto g
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nL != 1 {
		r = d
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		r = d
		goto g
	}
	if base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		r = d
		goto g
	}
	if base.F64_lt(o, float64(-2.147483648e+09)) != 0 {
		r = d
		goto g
	}
	if base.F64_ne(o, float64(0)) != 0 {
		goto ch
	}
	if base.F64_lt(base.F64_div(float64(1), o), float64(0)) != 0 {
		r = d
		goto g
	}
ch:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	fH = base.I32_trunc_sat_f64_s(o)
ci:
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = fH
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j3
	goto c
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bA
	if fD&-129 == 67 {
		jM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jM
		jN = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jN
		goto Z
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jP
	Fn575(m, b+1744, b+1408)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto Z
b9:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jS
	Fn615(m, b+1760, b+1392)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto ca
ac:
	if base.F64_lt(o, float64(0)) != 0 {
		goto cj
	}
	fF = 2147483647
ck:
	if base.F64_ne(o, o) != 0 {
		goto cl
	}
	fG = fF
cm:
	fH = fG
	goto ci
cj:
	fF = -2147483648
	goto ck
cl:
	fG = 0
	goto cm
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bC
	if fI&-129 == 67 {
		ka = *(*int64)(unsafe.Add(a, uint32(b)+1768))
		*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ka
		kb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
		*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kb
		goto ab
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kd
	Fn575(m, b+1744, b+1280)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto ab
cn:
	if w != 72 {
		dP = aI
		i2 = dn
		goto W
	}
	nW = 0
	nX = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aI
	A = 1
	i = dn
	e = nX
	l = nW
	goto o
cg:
	i1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fL = base.I32_wrap_i64(bK)
	if fL != 5 {
		z = bK
		C = i1
		x = ck
		cm = fL
		goto V
	}
	dP = bK
	i2 = i1
	goto W
cc:
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fK = base.I32_wrap_i64(aI)
	if fK == 5 {
		goto cn
	}
	nV = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aI
	C = dn
	x = nV
	cm = fK
	goto V
cd:
	if base.I32_wrap_i64(bJ) != 195 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = i0
	nR = *(*int32)(unsafe.Add(a, uint32(ck+base.I32_trunc_sat_f64_u(i0))))
	if nR != 6 {
		goto x
	}
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dM
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kk
	dN = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dM
	nS = Fn2093(m, b+1216, b+1200)
	a = m.M
	if nS == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(fJ)
	goto w
ce:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(cl)
	dK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dL
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ki
	Fn697(m, b+1632, b+1248, b+1232)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto w
x:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dO
	goto w
b1:
	N = cn
	goto b2
b3:
	ct = N + aU
	if aU < 4 {
		aX = N
		cu = 374761393
		goto co
	}
	aW = N
	f4 = 374761393
cp:
	f5 = aW + 4
	n0 = *(*int32)(unsafe.Add(a, uint32(x+4+aW)))
	f6 = base.I32_rotl(n0*-1028477379+f4, int32(17)) * 668265263
	if aW+8 <= ct {
		aW = f5
		f4 = f6
		goto cp
	}
	aX = f5
	cu = f6
co:
	if ct == aX {
		F = cu
		goto q
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(x+aX)+4))
	f7 = -1
	F = base.I32_rotl(n1&int32(int64(f7<<(uint((ct-aX)<<3)%32))^int64(f7))*-1028477379+cu, int32(17)) * 668265263
	goto q
b4:
	fP = fO + N
	fQ = 0
	fR = fQ
	co = fQ
	cp = 374761393
	am = N + 2
cq:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(x+am+2))))
	fT = int32(int64(fS&255<<(uint(co)%32)) | int64(fR))
	fU = co + 8
	if fU != 32 {
		cq = fT
		aV = fU
		an = cp
		goto cr
	}
	fV = 0
	cq = fV
	aV = fV
	an = base.I32_rotl(fT*-1028477379+cp, int32(17)) * 668265263
cr:
	fW = int32(uint32(fS) >> 8)
	if fW == 0 {
		cr = cq
		cs = aV
		goto cs
	}
	fX = int32(int64(fW<<(uint(aV)%32)) | int64(cq))
	fY = aV + 8
	if fY == 32 {
		goto ct
	}
	cr = fX
	cs = fY
cs:
	if fP <= am {
		goto cu
	}
	f1 = cr
	f2 = cs
	f3 = an
cv:
	fR = f1
	co = f2
	cp = f3
	am = am + 2
	goto cq
cu:
	if cs == 0 {
		F = an
		goto q
	}
	F = base.I32_rotl(cr*-1028477379+an, int32(17)) * 668265263
	goto q
ct:
	fZ = base.I32_rotl(fX*-1028477379+an, int32(17)) * 668265263
	f0 = 0
	if am < fP {
		f1 = f0
		f2 = f0
		f3 = fZ
		goto cv
	}
	F = fZ
	goto q
b5:
	aY = 0
	if cm != 195 {
		k = z
		A = aY
		i = C
		e = x
		l = ao
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = z
	if base.I32_wrap_i64(z) != 195 {
		k = z
		A = aY
		i = C
		e = x
		l = ao
		goto o
	}
	if aU != 6 {
		k = z
		A = aY
		i = C
		e = x
		l = ao
		goto o
	}
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dQ
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = km
	dR = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dQ
	n2 = Fn2093(m, b+1184, b+1168)
	a = m.M
	if n2 == 0 {
		k = z
		A = aY
		i = C
		e = x
		l = ao
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(s)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dS
	dT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dT
	dU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dS
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ko
	Fn709(m, b+1760, b+1152, b+1136, b+1120)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kr
	goto c
bU:
	if A == 0 {
		goto cw
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gB != 0 {
		goto cx
	}
	p = 0
	goto f
p:
	if O != 0 {
		goto cy
	}
	p = 0
	goto f
bV:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if gg&8 != 0 {
		goto cz
	}
	if cv < 1 {
		goto t
	}
	aq = ap
cA:
	cw = e + aq
	n8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if n8 != l {
		goto cB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	if gh == base.I32_trunc_sat_f64_u(i) {
		O = aq
		goto p
	}
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(cw+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(gh)
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dV
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kv
	n9 = Fn2093(m, b+1008, b+992)
	a = m.M
	if n9 != 0 {
		O = aq
		goto p
	}
cB:
	gi = aq + 20
	if gi < ga {
		aq = gi
		goto cA
	}
	goto t
bW:
	gd = gb
	goto bX
cz:
	if gg&32 == 0 {
		goto cC
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kx
	gj = b + 1760
	oa = 0
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	q3 = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	a1 = gk + base.I32_trunc_sat_f64_u(q3)
	ob = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	cx = gk + ob
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+19)))
	a2 = cy & 31
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	gm = int32(1) << (uint(cy) % 32)
	if gm < 16 {
		a3 = oa
		goto ad
	}
	if 15 < uint32(a2) {
		goto cD
	}
	aF = base.F64_convert_i32_u(int32(5) << (uint(a2) % 32))
cE:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	a3 = base.I32_trunc_sat_f64_s(aF)
ad:
	cz = int32(int64(cx) + int64(int32(20)<<(uint(cy)%32)))
	if a3 == 0 {
		goto cF
	}
	base.MemoryFill(m, cz, int32(0), a3)
cF:
	if gl < 1 {
		goto cG
	}
	a4 = 0
cH:
	od = *(*int32)(unsafe.Add(a, uint32(cx+a4*20)))
	gn = od
cI:
	ar = gn & int32(int64(int32(2)<<(uint(a2)%32))+int64(int32(-1)))
	if gm < 32769 {
		goto cJ
	}
	gp = 2
	gq = cz + int32(uint32(ar)>>(uint(gp)%32))*20 + ar<<(uint(gp)%32)&12
	oe = *(*int32)(unsafe.Add(a, uint32(gq)))
	if oe != 0 {
		goto af
	}
	gr = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	cA = gr
cK:
	if cA != gl {
		a4 = cA
		goto cH
	}
cG:
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(gj))) = dW
	*(*int64)(unsafe.Add(a, uint32(gj)+8)) = dW
	og = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	oh = og & 223
	*(*uint8)(unsafe.Add(a, uint32(a1)+4)) = uint8(oh)
cC:
	gu = e + ap
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+19)))
	gv = int32(int64(gu) + int64(int32(20)<<(uint(cB)%32)))
	gw = l
cL:
	as = gw & int32(int64(int32(2)<<(uint(cB)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cB)%32) < 32769 {
		goto cM
	}
	gx = 2
	oi = *(*int32)(unsafe.Add(a, uint32(gv+int32(uint32(as)>>(uint(gx)%32))*20+as<<(uint(gx)%32)&12)))
	cC = oi
cN:
	if cC == 0 {
		goto t
	}
	cD = ap + -20 + cC*20
	cE = e + cD
	ok = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ok != l {
		goto cO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if gy == base.I32_trunc_sat_f64_u(i) {
		O = cD
		goto p
	}
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(cE)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(gy)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dX
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kz
	ol = Fn2093(m, b+1040, b+1024)
	a = m.M
	if ol != 0 {
		O = cD
		goto p
	}
cO:
	gw = as + 1
	goto cL
ae:
	oc = Fn1990(m, aF)
	a = m.M
	a3 = oc
	goto ad
cD:
	aF = base.F64_convert_i32_s(int32(10) << (uint(a2) % 32))
	goto cE
cP:
	gt = a4 + 1
	*(*uint16)(unsafe.Add(a, uint32(gs))) = uint16(gt)
	cA = gt
	goto cK
af:
	gn = ar + 1
	goto cI
cJ:
	gs = cz + ar>>3*20 + ar<<1&14
	of = int32(*(*uint16)(unsafe.Add(a, uint32(gs))))
	if of == 0 {
		goto cP
	}
	goto af
cM:
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(gv+as>>3*20+as<<1&14))))
	cC = oj
	goto cN
cy:
	om = *(*int32)(unsafe.Add(a, uint32(G)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-om), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto cQ
	}
	if base.F64_lt(W, float64(2.147483648e+09)) != 0 {
		p = base.I32_trunc_sat_f64_s(W)
		goto f
	}
cQ:
	if base.F64_lt(W, float64(0)) != 0 {
		goto cR
	}
	gz = 2147483647
cS:
	if base.F64_ne(W, W) != 0 {
		goto cT
	}
	gA = gz
cU:
	p = gA
	goto f
cR:
	gz = -2147483648
	goto cS
cT:
	gA = 0
	goto cU
cw:
	if aZ != 1 {
		goto cV
	}
	p = 0
	goto f
cx:
	on = *(*int32)(unsafe.Add(a, _consts[58]))
	oo = *(*int32)(unsafe.Add(a, uint32(e+on+aZ*24)+8))
	gC = gB
	a5 = oo + e + 17
cW:
	op = *(*int32)(unsafe.Add(a, uint32(a5+-5)))
	if op != base.I32_trunc_sat_f64_u(i) {
		goto cX
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if oq&255 == 5 {
		d9 = k
		i7 = i
		ha = l
		goto U
	}
cX:
	gD = gC + -1
	if gD != 0 {
		gC = gD
		a5 = a5 + 12
		goto cW
	}
	p = 0
	goto f
cV:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[58]))
	gG = aZ * 24
	gH = gF + gG
	gI = e + gH
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(gI)+6)))
	if 11 < uint32(a6) {
		goto cY
	}
	if a6 == 0 {
		p = gE
		goto f
	}
	or = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	cF = 0
	cG = e + or + 8
cZ:
	os = *(*int32)(unsafe.Add(a, uint32(cG)))
	if os == l {
		goto c0
	}
	gJ = cF + 1
	if a6 != gJ {
		cF = gJ
		cG = cG + 12
		goto cZ
	}
	p = 0
	goto f
ag:
	ou = *(*int32)(unsafe.Add(a, uint32(e+gL+gG)+8))
	gN = e + ou + gM*12
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if gO != base.I32_trunc_sat_f64_u(i) {
		goto c1
	}
	g = k
	j = i
	h = l
	H = 0
	goto k
c0:
	gL = gF
	gM = cF + 1
	goto ag
cY:
	gK = Fn1188(m, gH, a6, l)
	a = m.M
	if gK == 0 {
		p = gE
		goto f
	}
	ot = *(*int32)(unsafe.Add(a, _consts[58]))
	gL = ot
	gM = gK
	goto ag
c1:
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(gN+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(gO)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dY
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kB
	gP = 0
	ov = Fn2093(m, b+1088, b+1072)
	a = m.M
	if ov != 0 {
		g = k
		j = i
		h = l
		H = gP
		goto k
	}
	p = gP
	goto f
b0:
	if p != 0 {
		g = k
		j = i
		h = l
		H = A
		goto k
	}
	ow = *(*int32)(unsafe.Add(a, _consts[61]))
	if ow != 0 {
		goto c2
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ox&255 == 0 {
		goto ah
	}
c2:
	cH = e + s
	oy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(oy) <= uint32(u) {
		goto ai
	}
	oz = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if uint32(oz) <= uint32(u) {
		goto ai
	}
	oA = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	kC = *(*int64)(unsafe.Add(a, uint32(e+oA+u<<3)))
	if kC != 0 {
		goto ah
	}
ai:
	dZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dZ
	d0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d0
	kD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kH
	Fn812(m, b+1760, b+976, b+960, l, b+944, b+928)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.F64_eq(q4, float64(0)) == 0 {
		kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kJ
		kK = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = kK
		goto c
	}
ah:
	cI = e + s
	oC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(oC) <= uint32(u) {
		goto aj
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(oD) <= uint32(u) {
		goto aj
	}
	oE = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	kL = *(*int64)(unsafe.Add(a, uint32(e+oE+u<<3)))
	if kL != 0 {
		goto ak
	}
aj:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kM
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d1
	gQ = base.I32_wrap_i64(d1)
	if gQ == 7 {
		goto al
	}
	if gQ != 33 {
		goto c3
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kO
	Fn791(m, b+1760, b+912)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(d2+-1) {
		goto c4
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	i4 = float64(0)
	bD = base.F64_convert_i32_u(base.F64_gt(i3, i4) | base.F64_lt(i3, i4) ^ 1)
y:
	if base.F64_ne(bD, float64(0)) != 0 {
		goto c5
	}
ak:
	gR = 2147483647
	if uint32(s) < uint32(gR) {
		goto c6
	}
	n = gR
c7:
	gS = u + 1
	gT = Fn2076(m, n, gS)
	a = m.M
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto c8
	}
	gV = gU
c9:
	gW = e + n
	oM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if u < oM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = gS
da:
	a8 = gV + u<<3
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gX = base.I32_wrap_i64(aJ)
	if gX != 1 {
		goto z
	}
	if aJ == 1 {
		gY = l3
		goto db
	}
	kT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kU
	Fn782(m, b+1760, b+864)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	gY = b + 1760
db:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d3
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	q6 = *(*float64)(unsafe.Add(a, uint32(gY)))
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bM
	at = b + 848
	P = b + 832
	oO = m.G0
	B = oO - 32
	m.G0 = B
	d4 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if d4 != bM {
		goto dc
	}
	kX = *(*int64)(unsafe.Add(a, uint32(P)+8))
	q7 = *(*float64)(unsafe.Add(a, uint32(at)))
	q8 = *(*float64)(unsafe.Add(a, uint32(P)))
	a9 = base.B2i32(kX == 1) & base.F64_eq(q7, q8)
A:
	m.G0 = B + 32
	if base.F64_ne(base.F64_div(float64(1), q6), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto z
	}
	if a9 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = -2243003720663040
B:
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto c
c5:
	Fn2001(m, 42, 3360)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	q5 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(q5))+4)))
	bD = base.F64_convert_i32_u(oL & 1)
	goto y
c3:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kS
	Fn662(m, b+1744, b+880)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if oK != 7 {
		goto ak
	}
	goto al
c4:
	if base.B2i32(d2 == 0) != 0 {
		bD = base.F64_convert_i32_u(int32(1))
		goto y
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kQ
	cJ = b + 896
	bL = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	if bL != 1 {
		goto dd
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(cJ)))
	i6 = float64(0)
	a7 = base.F64_gt(i5, i6) | base.F64_lt(i5, i6)
C:
	bD = base.F64_convert_i32_u(base.B2i32(a7 == 0))
	goto y
dd:
	do = *(*float64)(unsafe.Add(a, uint32(cJ)))
	if bL&-129 == 67 {
		oG = 0
		oH = *(*int32)(unsafe.Add(a, _consts[0]))
		oI = *(*int32)(unsafe.Add(a, uint32(oH+base.I32_trunc_sat_f64_u(do))))
		a7 = base.B2i32(oI != oG)
		goto C
	}
	if bL == 4 {
		a7 = base.F64_ne(do, float64(0))
		goto C
	}
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(do) != 0)
	goto C
c6:
	n = s
	goto c7
c8:
	gV = gT
	goto c9
z:
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	d5 = aJ + -1
	if 3 < uint64(d5) {
		goto D
	}
	switch base.I32_wrap_i64(d5) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto de
	}
	d6 = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(d6) {
		goto df
	}
	d7 = d6
dg:
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = d7
	goto B
dc:
	gZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g0 = base.I32_wrap_i64(d4)
	if g0&-129 != 67 {
		goto dh
	}
	if gZ&-129 == 67 {
		kY = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = kY
		kZ = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = kZ
		k0 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(B))) = k0
		k1 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = k1
		oP = Fn2093(m, B+16, B)
		a = m.M
		a9 = oP
		goto A
	}
dh:
	if g0 != gZ {
		a9 = 0
		goto A
	}
	q9 = *(*float64)(unsafe.Add(a, uint32(at)))
	ra = *(*float64)(unsafe.Add(a, uint32(P)))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(q9) == base.I32_trunc_sat_f64_u(ra))
	goto A
am:
	oS = 72
	if n == 0 {
		goto j
	}
	oT = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if g4 == oT {
		goto j
	}
	if uint32(n) < uint32(g4) {
		goto di
	}
	oU = *(*int32)(unsafe.Add(a, _consts[8]))
	g5 = int32(uint32(n) >> 5)
	g6 = oU + g5&134217472 + g5&224
	k2 = *(*int64)(unsafe.Add(a, uint32(g6)))
	k3 = *(*int64)(unsafe.Add(a, uint32(g6)+16))
	if k2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(k3^-1) == 0 {
		goto dj
	}
di:
	oV = *(*int32)(unsafe.Add(a, _consts[7]))
	oW = 1
	*(*uint8)(unsafe.Add(a, uint32(oV+int32(uint32(n)>>9)))) = uint8(oW)
dj:
	oX = *(*int32)(unsafe.Add(a, _consts[5]))
	g7 = oX + int32(uint32(n)>>4)
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if g8 == 72 {
		goto j
	}
	if g8 == 246 {
		goto j
	}
	oY = *(*int32)(unsafe.Add(a, _consts[59]))
	cL = int32(uint32(n) >> 13)
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(oY+cL))))
	switch oZ + -1 {
	case 0:
		goto dk
	case 1:
		goto dl
	default:
	}
j:
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	if uint32(gX) < 3 {
		goto B
	}
	goto am
de:
	if base.F64_ge(y, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto D
	}
dm:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	g3 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
dn:
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = base.I64_extend_i32_u(g3) | -2212217395085312
	goto am
df:
	d7 = 9221120237041090560
	goto dg
an:
	oQ = 0
	g1 = Fn1981(m, oQ, 4)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = g1 + oR
	d8 = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(cK))) = base.F64_lt(y, float64(0))
	if uint64(d8) < 4294967296 {
		goto do
	}
	g2 = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = g2
	g3 = g1
	goto dn
do:
	g2 = 1
	goto dp
ao:
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(oS)
	goto j
dl:
	if n&8191 != 0 {
		goto j
	}
	goto ao
dk:
	o0 = 0
	o1 = *(*int32)(unsafe.Add(a, _consts[60]))
	cM = o1 + cL*12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+2)))
	if o2&8 == o0 {
		g9 = cL
		goto dq
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	g9 = o3
dq:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	o5 = base.I32_rem_u_s(n-g9<<13, o4)
	if o5 == 0 {
		goto ao
	}
	goto j
ap:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mT
	rl = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	v = base.I32_trunc_sat_f64_u(rl)
	iO = c + v
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jg = *(*float64)(unsafe.Add(a, uint32(l3)))
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(iO)+6)))
	if qC != 0 {
		goto dr
	}
	iQ = c + iP + aE*20
	*(*uint8)(unsafe.Add(a, uint32(iQ)+17)) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(iQ)+8)) = jg
ds:
	if uint32(base.I32_wrap_i64(bT)) < 3 {
		goto h
	}
	if v == 0 {
		goto h
	}
	qD = 0
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	if iT == qD {
		goto h
	}
	iU = int32(uint32(v) >> 4)
	if uint32(v) < uint32(iT) {
		goto dt
	}
	qE = *(*int32)(unsafe.Add(a, _consts[8]))
	iV = int32(uint32(v) >> 5)
	iW = qE + iV&134217472 + iV&224
	mU = *(*int64)(unsafe.Add(a, uint32(iW)))
	mV = *(*int64)(unsafe.Add(a, uint32(iW)+16))
	if mU&(int64(1)<<(uint(base.I64_extend_i32_u(iU))%64))&(mV^-1) == 0 {
		goto du
	}
dt:
	qF = *(*int32)(unsafe.Add(a, _consts[7]))
	qG = 1
	*(*uint8)(unsafe.Add(a, uint32(qF+int32(uint32(v)>>9)))) = uint8(qG)
du:
	qH = *(*int32)(unsafe.Add(a, _consts[5]))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(qH+iU))))
	if iX == 7 {
		goto h
	}
	if iX == 246 {
		goto h
	}
	qI = 7
	qJ = *(*int32)(unsafe.Add(a, _consts[59]))
	dk = int32(uint32(v) >> 13)
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(qJ+dk))))
	switch qK + -1 {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
	}
h:
	mW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mX
	goto c
l:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mH
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eu
	iN = base.I32_wrap_i64(eu)
	if iN == 7 {
		goto aq
	}
	if iN != 33 {
		goto dx
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mJ
	Fn791(m, b+1760, b+176)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(ev+-1) {
		goto dy
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	jd = float64(0)
	bE = base.F64_convert_i32_u(base.F64_gt(jc, jd) | base.F64_lt(jc, jd) ^ 1)
E:
	if base.F64_ne(bE, float64(0)) != 0 {
		goto aT
	}
dz:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mR
	qA = Fn719(m, b+128, b+112, h, 14)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	aE = qA
	goto ap
u:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lH
	pJ = *(*int32)(unsafe.Add(a, _consts[58]))
	rf = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	hS = c + base.I32_trunc_sat_f64_u(rf)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(hS)+6)))
	hT = hS + 12
	if bk != 0 {
		goto dA
	}
	hU = hT
dB:
	pK = *(*int32)(unsafe.Add(a, uint32(hU)))
	if bk != 0 {
		goto dC
	}
	hV = 20
dD:
	ay = bj + -1
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c+pK+hV*ay+16))))
	if hW&1 == 0 {
		goto dE
	}
	pL = *(*int32)(unsafe.Add(a, uint32(hT)))
	if bk != 0 {
		goto dF
	}
	hX = ay*20 + 8
dG:
	hY = *(*int32)(unsafe.Add(a, uint32(c+hX+pL)+4))
	if hY == 0 {
		goto dH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(hY)
	ej = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ej
	lI = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lM
	Fn1300(m, b+1760, b+704, b+688, b+672)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lO
	goto c
dI:
	bj = cX + 1
	goto u
ar:
	if c0 != 0 {
		bj = c0
		goto u
	}
	goto e
as:
	if base.F64_lt(X, float64(0)) != 0 {
		goto dJ
	}
	hK = 2147483647
dK:
	if base.F64_ne(X, X) != 0 {
		goto dL
	}
	hL = hK
dM:
	c0 = hL
	goto ar
bH:
	if H == 0 {
		goto dN
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if hz == 0 {
		goto e
	}
	pp = 0
	pq = *(*int32)(unsafe.Add(a, _consts[58]))
	pr = *(*int32)(unsafe.Add(a, uint32(c+pq+ba*24)+8))
	bg = pr + c + 17
	cX = pp
dO:
	ps = *(*int32)(unsafe.Add(a, uint32(bg+-5)))
	if ps != base.I32_trunc_sat_f64_u(j) {
		goto dP
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if pt&255 == 5 {
		goto dI
	}
dP:
	hA = cX + 1
	if hz != hA {
		bg = bg + 12
		cX = hA
		goto dO
	}
	goto e
n:
	if R == 0 {
		goto e
	}
	po = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	X = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-po), float64(20)), float64(1))
	if base.F64_gt(X, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(X, float64(2.147483648e+09)) == 0 {
		goto as
	}
	c0 = base.I32_trunc_sat_f64_s(X)
	goto ar
bI:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hh&8 != 0 {
		goto dQ
	}
	if cN < 1 {
		goto e
	}
	av = au
dR:
	cO = c + av
	pa = *(*int32)(unsafe.Add(a, uint32(cO)))
	if pa != h {
		goto dS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if hi == base.I32_trunc_sat_f64_u(j) {
		R = av
		goto n
	}
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(cO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(hi)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ea
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k7
	pb = Fn2093(m, b+736, b+720)
	a = m.M
	if pb != 0 {
		R = av
		goto n
	}
dS:
	hj = av + 20
	if hj < hb {
		av = hj
		goto dR
	}
	goto e
bJ:
	he = hc
	goto bK
dQ:
	if hh&32 == 0 {
		goto dT
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k9
	hk = b + 1760
	pc = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	rb = *(*float64)(unsafe.Add(a, uint32(b+784)))
	bc = hl + base.I32_trunc_sat_f64_u(rb)
	pd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cP = hl + pd
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+19)))
	bd = cQ & 31
	hm = *(*int32)(unsafe.Add(a, uint32(bc)))
	hn = int32(1) << (uint(cQ) % 32)
	if hn < 16 {
		be = pc
		goto at
	}
	if 15 < uint32(bd) {
		goto dU
	}
	aG = base.F64_convert_i32_u(int32(5) << (uint(bd) % 32))
dV:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto au
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto au
	}
	be = base.I32_trunc_sat_f64_s(aG)
at:
	cR = int32(int64(cP) + int64(int32(20)<<(uint(cQ)%32)))
	if be == 0 {
		goto dW
	}
	base.MemoryFill(m, cR, int32(0), be)
dW:
	if hm < 1 {
		goto dX
	}
	bf = 0
dY:
	pf = *(*int32)(unsafe.Add(a, uint32(cP+bf*20)))
	ho = pf
dZ:
	aw = ho & int32(int64(int32(2)<<(uint(bd)%32))+int64(int32(-1)))
	if hn < 32769 {
		goto d0
	}
	hp = 2
	hq = cR + int32(uint32(aw)>>(uint(hp)%32))*20 + aw<<(uint(hp)%32)&12
	pg = *(*int32)(unsafe.Add(a, uint32(hq)))
	if pg != 0 {
		goto av
	}
	hr = bf + 1
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	cS = hr
d1:
	if cS != hm {
		bf = cS
		goto dY
	}
dX:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(hk))) = eb
	*(*int64)(unsafe.Add(a, uint32(hk)+8)) = eb
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	pj = pi & 223
	*(*uint8)(unsafe.Add(a, uint32(bc)+4)) = uint8(pj)
dT:
	hu = c + au
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+19)))
	hv = int32(int64(hu) + int64(int32(20)<<(uint(cT)%32)))
	hw = h
d2:
	ax = hw & int32(int64(int32(2)<<(uint(cT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cT)%32) < 32769 {
		goto d3
	}
	hx = 2
	pk = *(*int32)(unsafe.Add(a, uint32(hv+int32(uint32(ax)>>(uint(hx)%32))*20+ax<<(uint(hx)%32)&12)))
	cU = pk
d4:
	if cU == 0 {
		goto e
	}
	cV = au + -20 + cU*20
	cW = c + cV
	pm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if pm != h {
		goto d5
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if hy == base.I32_trunc_sat_f64_u(j) {
		R = cV
		goto n
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(cW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(hy)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ec
	la = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lb
	pn = Fn2093(m, b+768, b+752)
	a = m.M
	if pn != 0 {
		R = cV
		goto n
	}
d5:
	hw = ax + 1
	goto d2
au:
	pe = Fn1990(m, aG)
	a = m.M
	be = pe
	goto at
dU:
	aG = base.F64_convert_i32_s(int32(10) << (uint(bd) % 32))
	goto dV
d6:
	ht = bf + 1
	*(*uint16)(unsafe.Add(a, uint32(hs))) = uint16(ht)
	cS = ht
	goto d1
av:
	ho = aw + 1
	goto dZ
d0:
	hs = cR + aw>>3*20 + aw<<1&14
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	if ph == 0 {
		goto d6
	}
	goto av
d3:
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(hv+ax>>3*20+ax<<1&14))))
	cU = pl
	goto d4
dN:
	if ba == 1 {
		goto e
	}
	hB = *(*int32)(unsafe.Add(a, _consts[58]))
	hC = ba * 24
	hD = hB + hC
	hE = c + hD
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(hE)+6)))
	if 11 < uint32(bh) {
		goto d7
	}
	if bh == 0 {
		goto e
	}
	pu = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	cY = c + pu + 8
	cZ = 0
d8:
	pv = *(*int32)(unsafe.Add(a, uint32(cY)))
	if pv == h {
		goto d9
	}
	hF = cZ + 1
	if bh != hF {
		cY = cY + 12
		cZ = hF
		goto d8
	}
	goto e
aw:
	px = *(*int32)(unsafe.Add(a, uint32(c+hH+hC)+8))
	hI = c + px + bi*12
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	if hJ == base.I32_trunc_sat_f64_u(j) {
		bj = bi
		goto u
	}
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(hI+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(hJ)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ed
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ld
	py = Fn2093(m, b+816, b+800)
	a = m.M
	if py == 0 {
		goto e
	}
	bj = bi
	goto u
d9:
	bi = cZ + 1
	hH = hB
	goto aw
d7:
	hG = Fn1188(m, hD, bh, h)
	a = m.M
	if hG == 0 {
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, _consts[58]))
	bi = hG
	hH = pw
	goto aw
dJ:
	hK = -2147483648
	goto dK
dL:
	hL = 0
	goto dM
bN:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eg
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lm
	hO = base.I32_wrap_i64(eg)
	if hO == 7 {
		goto ax
	}
	if hO != 33 {
		goto ea
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lo
	Fn664(m, b+1744, b+656)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	rd = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	bN = lp
	i8 = rd
eb:
	if base.I32_wrap_i64(bN) == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = i8
ec:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lu
	goto bP
Q:
	rc = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	hN = c + base.I32_trunc_sat_f64_u(rc)
	lj = int64(*(*uint8)(unsafe.Add(a, uint32(hN)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lj
	pC = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(pC)
	goto R
bO:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = li
	Fn662(m, b+1760, b+608)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if pB == 7 {
		goto Q
	}
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ef
	goto R
ay:
	Fn1039(m, b+1760, w)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	goto ec
ax:
	re = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	hP = c + base.I32_trunc_sat_f64_u(re)
	ls = int64(*(*uint8)(unsafe.Add(a, uint32(hP)+5)))
	pG = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	bN = ls
	i8 = base.F64_convert_i32_s(pG)
	goto eb
ea:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lr
	Fn662(m, b+1760, b+640)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if pF != 7 {
		goto ay
	}
	goto ax
bQ:
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eh
	ei = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ei
	ly = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eh
	hQ = Fn2093(m, b+592, b+576)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if base.I32_wrap_i64(aK) != 7 {
		goto ed
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	c1 = base.I32_trunc_sat_f64_u(dp)
	if c1 == 0 {
		c2 = c1
		ac = aK
		dq = dp
		goto S
	}
	if hQ == 0 {
		c2 = c1
		ac = aK
		dq = dp
		goto S
	}
ee:
	hR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hR < 6 {
		goto az
	}
	if hR&-129 == 67 {
		goto az
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lD
	Fn666(m, b+1760, b+560, b+544)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
az:
	lE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lF
	goto c
ed:
	if hQ == 0 {
		bO = aK
		goto bR
	}
	goto ee
ef:
	Fn2001(m, 42, 3016)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn2001(m, 42, 3632)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	if hW&8 == 0 {
		goto ef
	}
	aE = ay
	goto ap
dA:
	hU = c + pJ + bk*24 + 8
	goto dB
dC:
	hV = 12
	goto dD
dF:
	hX = ay<<3 + ay&-8 + 8
	goto dG
T:
	S = base.I32_trunc_sat_f64_u(j)
	h0 = 2147483647
	if uint32(S) < uint32(h0) {
		goto eg
	}
	h1 = h0
eh:
	el = g & 4294967295
	em = ek
	dr = ja
ei:
	c3 = base.I32_trunc_sat_f64_u(dr)
	if c3 == 0 {
		goto d
	}
	T = c + c3
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if bl != 0 {
		goto ej
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = em
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = dr
	pR = *(*int32)(unsafe.Add(a, uint32(T)))
	c4 = pR * 20
	az = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h2 = c4 + az
	if el != 5 {
		goto ek
	}
	if c4 < 1 {
		goto d
	}
	bm = az
el:
	h3 = c + bm
	pS = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	if pS != h1 {
		goto em
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(h3+18))))
	if pT&255 == 5 {
		U = bm
		goto r
	}
em:
	h4 = bm + 20
	if h4 < h2 {
		bm = h4
		goto el
	}
d:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = er
	me = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = me
	iB = base.I32_wrap_i64(er)
	if iB == 7 {
		goto aA
	}
	if iB != 33 {
		goto en
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mg
	Fn664(m, b+1744, b+288)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
aB:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mk
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bP
	iD = base.I32_wrap_i64(bP)
	if iD == 7 {
		bR = bP
		goto aC
	}
	if iD != 33 {
		goto eo
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ms
	Fn665(m, b+1760, b+256, b+240, b+224, b+208)
	a = m.M
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
	goto c
bT:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l4
	Fn662(m, b+1648, b+464)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	rg = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ek = l5
	ja = rg
	goto T
eg:
	h1 = S
	goto eh
aD:
	my = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mz
	qp = *(*int32)(unsafe.Add(a, _consts[58]))
	rj = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	iG = c + base.I32_trunc_sat_f64_u(rj)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(iG)+6)))
	iH = iG + 12
	if bu != 0 {
		goto ep
	}
	iI = iH
eq:
	qq = *(*int32)(unsafe.Add(a, uint32(iI)))
	if bu != 0 {
		goto er
	}
	iJ = 20
es:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c+qq+iJ*aD+16))))
	if iK&1 == 0 {
		goto et
	}
	qr = *(*int32)(unsafe.Add(a, uint32(iH)))
	if bu != 0 {
		goto eu
	}
	iL = aD*20 + 8
ev:
	iM = *(*int32)(unsafe.Add(a, uint32(c+iL+qr)+4))
	if iM == 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(iM)
	et = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	mA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mE
	Fn1300(m, b+1760, b+336, b+320, b+304)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
	goto c
F:
	aD = di + -1
	goto aD
aE:
	if dh != 0 {
		di = dh
		goto F
	}
	goto d
aF:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ew
	}
	iz = 2147483647
ex:
	if base.F64_ne(Y, Y) != 0 {
		goto ey
	}
	iA = iz
ez:
	dh = iA
	goto aE
ej:
	if el != 5 {
		goto eA
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if io == 0 {
		goto d
	}
	p9 = 0
	qa = *(*int32)(unsafe.Add(a, _consts[58]))
	qb = *(*int32)(unsafe.Add(a, uint32(c+qa+bl*24)+8))
	br = c + 17 + qb
	de = p9
eB:
	qc = *(*int32)(unsafe.Add(a, uint32(br+-5)))
	if qc != S {
		goto eC
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if qd&255 == 5 {
		aD = de
		goto aD
	}
eC:
	ip = de + 1
	if io != ip {
		br = br + 12
		de = ip
		goto eB
	}
	goto d
r:
	if U == 0 {
		goto d
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Y = base.F64_add(base.F64_div(base.F64_convert_i32_s(U-p8), float64(20)), float64(1))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	dh = base.I32_trunc_sat_f64_s(Y)
	goto aE
ek:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if h5&8 != 0 {
		goto eD
	}
	if c4 < 1 {
		goto d
	}
	aA = az
eE:
	c5 = c + aA
	pU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pU != h {
		goto eF
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	if h6 == S {
		U = aA
		goto r
	}
	en = int64(*(*uint8)(unsafe.Add(a, uint32(c5+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(h6)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = en
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l7
	pV = Fn2093(m, b+368, b+352)
	a = m.M
	if pV != 0 {
		U = aA
		goto r
	}
eF:
	h7 = aA + 20
	if h7 < h2 {
		aA = h7
		goto eE
	}
	goto d
eD:
	if h5&32 == 0 {
		goto eG
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l9
	h8 = b + 1760
	pW = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	rh = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bn = h9 + base.I32_trunc_sat_f64_u(rh)
	pX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	c6 = h9 + pX
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+19)))
	bo = c7 & 31
	ia = *(*int32)(unsafe.Add(a, uint32(bn)))
	ib = int32(1) << (uint(c7) % 32)
	if ib < 16 {
		bp = pW
		goto aG
	}
	if 15 < uint32(bo) {
		goto eH
	}
	aH = base.F64_convert_i32_u(int32(5) << (uint(bo) % 32))
eI:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	bp = base.I32_trunc_sat_f64_s(aH)
aG:
	c8 = int32(int64(c6) + int64(int32(20)<<(uint(c7)%32)))
	if bp == 0 {
		goto eJ
	}
	base.MemoryFill(m, c8, int32(0), bp)
eJ:
	if ia < 1 {
		goto eK
	}
	bq = 0
eL:
	pZ = *(*int32)(unsafe.Add(a, uint32(c6+bq*20)))
	ic = pZ
eM:
	aB = ic & int32(int64(int32(2)<<(uint(bo)%32))+int64(int32(-1)))
	if ib < 32769 {
		goto eN
	}
	id = 2
	ie = c8 + int32(uint32(aB)>>(uint(id)%32))*20 + aB<<(uint(id)%32)&12
	p0 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if p0 != 0 {
		goto aI
	}
	ig = bq + 1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	c9 = ig
eO:
	if c9 != ia {
		bq = c9
		goto eL
	}
eK:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(h8))) = eo
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = eo
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	p3 = p2 & 223
	*(*uint8)(unsafe.Add(a, uint32(bn)+4)) = uint8(p3)
eG:
	ij = c + az
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+19)))
	ik = int32(int64(ij) + int64(int32(20)<<(uint(da)%32)))
	il = h
eP:
	aC = il & int32(int64(int32(2)<<(uint(da)%32))+int64(int32(-1)))
	if int32(1)<<(uint(da)%32) < 32769 {
		goto eQ
	}
	im = 2
	p4 = *(*int32)(unsafe.Add(a, uint32(ik+int32(uint32(aC)>>(uint(im)%32))*20+aC<<(uint(im)%32)&12)))
	db = p4
eR:
	if db == 0 {
		goto d
	}
	dc = az + -20 + db*20
	dd = c + dc
	p6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if p6 != h {
		goto eS
	}
	in = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if in == S {
		U = dc
		goto r
	}
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(dd)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(in)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ep
	ma = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mb
	p7 = Fn2093(m, b+400, b+384)
	a = m.M
	if p7 != 0 {
		U = dc
		goto r
	}
eS:
	il = aC + 1
	goto eP
aH:
	pY = Fn1990(m, aH)
	a = m.M
	bp = pY
	goto aG
eH:
	aH = base.F64_convert_i32_s(int32(10) << (uint(bo) % 32))
	goto eI
eT:
	ii = bq + 1
	*(*uint16)(unsafe.Add(a, uint32(ih))) = uint16(ii)
	c9 = ii
	goto eO
aI:
	ic = aB + 1
	goto eM
eN:
	ih = c8 + aB>>3*20 + aB<<1&14
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(ih))))
	if p1 == 0 {
		goto eT
	}
	goto aI
eQ:
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(ik+aC>>3*20+aC<<1&14))))
	db = p5
	goto eR
eA:
	if bl == 1 {
		goto d
	}
	iq = *(*int32)(unsafe.Add(a, _consts[58]))
	ir = bl * 24
	is = iq + ir
	it = c + is
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(it)+6)))
	if 11 < uint32(bs) {
		goto eU
	}
	if bs == 0 {
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, uint32(it)+8))
	df = c + qe + 8
	dg = 0
eV:
	qf = *(*int32)(unsafe.Add(a, uint32(df)))
	if qf == h {
		goto eW
	}
	iu = dg + 1
	if bs != iu {
		df = df + 12
		dg = iu
		goto eV
	}
	goto d
aJ:
	qh = *(*int32)(unsafe.Add(a, uint32(c+iw+ir)+8))
	ix = c + qh + bt*12
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if iy == S {
		di = bt
		goto F
	}
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(ix+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_s(iy)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eq
	mc = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = md
	qi = Fn2093(m, b+448, b+432)
	a = m.M
	if qi == 0 {
		goto d
	}
	di = bt
	goto F
eW:
	bt = dg + 1
	iw = iq
	goto aJ
eU:
	iv = Fn1188(m, is, bs, h)
	a = m.M
	if iv == 0 {
		goto d
	}
	qg = *(*int32)(unsafe.Add(a, _consts[58]))
	bt = iv
	iw = qg
	goto aJ
ew:
	iz = -2147483648
	goto ex
ey:
	iA = 0
	goto ez
aA:
	ri = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	iC = c + base.I32_trunc_sat_f64_u(ri)
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(iC)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mj
	qm = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_s(qm)
	goto aB
en:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mi
	Fn662(m, b+1760, b+272)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if ql == 7 {
		goto aA
	}
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = es
	goto aB
aC:
	jb = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	iE = base.I32_trunc_sat_f64_u(jb)
	if iE == c3 {
		goto l
	}
	iF = 0
	if base.B2i32(bR == 7)&base.B2i32(iE == iF) == iF {
		em = bR
		dr = jb
		goto ei
	}
	goto l
eo:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mw
	Fn662(m, b+1760, b+192)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bQ
	mx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mx
	if bQ == 0 {
		goto l
	}
	bR = bQ
	goto aC
et:
	if iK&8 == 0 {
		goto aU
	}
	goto l
ep:
	iI = c + qp + bu*24 + 8
	goto eq
er:
	iJ = 12
	goto es
eu:
	iL = aD<<3 + aD&-8 + 8
	goto ev
aq:
	rk = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rk))+4)))
	bE = base.F64_convert_i32_u(qz & 1)
	goto E
dx:
	mM = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mN
	Fn662(m, b+1744, b+144)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if qy != 7 {
		goto dz
	}
	goto aq
dy:
	if base.B2i32(ev == 0) != 0 {
		bE = base.F64_convert_i32_u(int32(1))
		goto E
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mL
	dj = b + 160
	bS = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	if bS != 1 {
		goto eX
	}
	je = *(*float64)(unsafe.Add(a, uint32(dj)))
	jf = float64(0)
	bv = base.F64_gt(je, jf) | base.F64_lt(je, jf)
G:
	bE = base.F64_convert_i32_u(base.B2i32(bv == 0))
	goto E
eX:
	ds = *(*float64)(unsafe.Add(a, uint32(dj)))
	if bS&-129 == 67 {
		qu = 0
		qv = *(*int32)(unsafe.Add(a, _consts[0]))
		qw = *(*int32)(unsafe.Add(a, uint32(qv+base.I32_trunc_sat_f64_u(ds))))
		bv = base.B2i32(qw != qu)
		goto G
	}
	if bS == 4 {
		bv = base.F64_ne(ds, float64(0))
		goto G
	}
	bv = base.B2i32(base.I32_trunc_sat_f64_u(ds) != 0)
	goto G
dr:
	iR = c + iP
	iS = aE << 3
	*(*float64)(unsafe.Add(a, uint32(iR+iS+aE&-8+8))) = jg
	*(*uint8)(unsafe.Add(a, uint32(iR+aE+iS&-64))) = uint8(bT)
	goto ds
aK:
	qR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(qR+int32(uint32(v)>>4)))) = uint8(qI)
	goto h
dw:
	if v&8191 != 0 {
		goto h
	}
	goto aK
dv:
	qL = 0
	qM = *(*int32)(unsafe.Add(a, _consts[60]))
	dl = qM + dk*12
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+2)))
	if qN&8 == qL {
		iY = dk
		goto eY
	}
	qO = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	iY = qO
eY:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	qQ = base.I32_rem_u_s(v-iY<<13, qP)
	if qQ == 0 {
		goto aK
	}
	goto h
	goto h
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ga, k, gb, co, nq, nr, cp, gc, bo, gd, cq, ns, nt, ge, gf, gg int64
	var gh, gi, gj, gk, gl, cr, nu, nv, gm, gn, gp, bp, nw, nx, dK, ny int64
	var nz, gq, cs, bq, dL, gr, gs, gt, l, gu int64
	var nA, b, dM, gv, gw, br, dN, dO, gx, gy, t, v, gz, X, gA, Y int32
	var s, Z, D, dP, bs, d, c, f, g, e, i, j, u, ct, nB, nC int32
	var gB, gC, gD, nD, gE, cu, nE, nF, gF, gG, cv, gH, nG, gI, nH, nI int32
	var bt, bu, ah, gJ, gK, ar, nJ, gL, gM, cw, dQ, nK, gN, gO, P, dR int32
	var cx, dS, nL, gP, dT, dU, nM, gQ, cy, gR, nN, gS, cz, nO, gT, A int32
	var gU, dV, aS, nP, nQ, gV, gW, cA, nR, dW, gX, cB, nS, nT, gY, gZ int32
	var dX, nU, nV, g0, aT, nW, nX, g1, g2, I, cC, g3, g4, g5, g6, g7 int32
	var J, E, g8, dY, dZ, d0, d1, g9, nY, nZ, d2, d3, ha, n0, hb, n1 int32
	var hc, hd, he, hf, hg, hh, hi, hj, n2, n3, hk, hl, hm, cD, n4, n5 int32
	var n6, hn, n7, ho, hp, n8, hq, d4, hr, d5, n9, hs, as, oa, ht, cE int32
	var d6, aU, ob, oc, od, oe, of, og, oh, bv, hu, d7, hv, oi, hw, hx int32
	var hy, hz, hA, oj, ok, ol, om, on, hB, d8, oo, hC, d9, hD, ea, op int32
	var hE, at, oq, hF, cF, eb, aV, or, os, ot, ou, ov, ow, ox, bw, hG int32
	var ec, hH, oy, hI, hJ, hK, hL, hM, oz, hN, oA, oB, hO, hP, hQ, cG int32
	var oC, oD, cH, ed, hR, oE, hS, oF, hT, ee, hU, ef, oG, hV, au, oH int32
	var hW, cI, eg, aW, oI, oJ, oK, oL, oM, oN, oO, bx, hX, eh, hY, oP int32
	var hZ, h0, h1, h2, h3, oQ, ei, oR, oS, h4, oT, oU, h5, h6, h7, by int32
	var ej, oV, h8, ek, h9, el, oW, ia, av, oX, ib, cJ, em, aX, oY, oZ int32
	var o0, o1, o2, o3, o4, bz, ic, en, id, o5, ie, ig, ih, ii, ij, o6 int32
	var ik, o7, o8, il, im, in, cK, io, ip, iq, ir, o9, is, eo, it, ep int32
	var pa, iu, aw, pb, iv, cL, eq, aY, pc, pd, pe, pf, pg, ph, pi, bA int32
	var iw, er, ix, pj, iy, iz, iA, iB, iC, iD, pk, iE, es, iF, et, pl int32
	var iG, ax, pm, iH, cM, eu, aZ, pn, po, pp, pq, pr, ps, pt, bB, iI int32
	var ev, iJ, pu, iK, iL, iM, iN, iO, pv, cN, iP, bC, a0, cO, iQ, pw int32
	var iR, px, iS, ew, iT, ex, py, iU, ay, pz, iV, cP, ey, a1, pA, pB int32
	var pC, pD, pE, pF, pG, bD, iW, ez, iX, pH, iY, iZ, i0, i1, pI, bE int32
	var eA, pJ, i2, pK, i3, eB, i4, eC, pL, i5, az, pM, i6, cQ, eD, a2 int32
	var pN, pO, pP, pQ, pR, pS, pT, bF, i7, eE, i8, pU, i9, ja, jb, jc int32
	var pV, eF, jd, je, pW, pX, bG, bH, ai, jf, jg, eG, jh, ji, cR, jj int32
	var jk, pY, cS, jl, eH, jm, jn, jo, cT, cU, jp, pZ, jq, bI, jr, eI int32
	var aA, bJ, bK, bL, p0, p1, js, jt, K, cV, ju, jv, jw, jx, jy, L int32
	var aj, eJ, eK, eL, jz, p2, p3, eM, eN, p4, jA, a3, bM, bN, eO, bO int32
	var p5, bP, bQ, ak, jB, cW, eP, jC, jD, aB, eQ, eR, p6, jE, a4, jF int32
	var p7, jG, cX, p8, jH, aC, jI, eS, bR, bS, a5, eT, p9, qa, jJ, jK int32
	var al, cY, jL, cZ, jM, jN, eU, qb, jO, jP, bT, a6, jQ, bU, c0, eV int32
	var jR, jS, jT, qc, qd, jU, jV, eW, eX, jW, qe, qf, jX, jY, eY, jZ int32
	var c1, eZ, j0, e0, j1, j2, qg, qh, j3, qi, qj, j4, j5, Q, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, qk, ql, kg, kh, R, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, qm, ks, qn, qo, a7, qp, kt, qq, qr int32
	var ku, kv, kw, e1, e2, a8, kx, ky, qs, e3, qt, c2, c3, kz, kA, kB int32
	var kC, e4, c4, kD, kE, kF, qu, qv, kG, c5, kH, kI, kJ, e5, kK, kL int32
	var qw, kM, qx, qy, qz, qA, qB, kN, qC, qD, kO, kP, kQ, bV, kR, qE int32
	var e6, aD, kS, c6, bW, a9, kT, kU, ba, bb, kV, qF, qG, kW, kX, aE int32
	var qH, qI, kY, kZ, aF, e7, k0, k1, k2, x, bX, k3, k4, y, bY, qJ int32
	var e8, qK, k5, qL, k6, k7, k8, k9, la, lb, lc, ld, qM, le, e9, fa int32
	var lf, fb, fc, qN, c7, fd, qO, qP, lg, lh, c8, li, fe, qQ, ff, qR int32
	var qS, bZ, qT, fg, qU, lj, qV, lk, ll, lm, ln, lo, lp, lq, lr, qW int32
	var ls, fh, fi, lt, fj, fk, qX, c9, fl, qY, qZ, lu, lv, da, lw, fm int32
	var q0, fn, q1, q2, b0, lx, ly, lz, lA, db, dc, dd, de, fo, lB, fp int32
	var lC, q3, q4, lD, lE, lF, b1, am, an, ao, df, fq, lG, lH, q5, q6 int32
	var lI, lJ, lK, b2, dg, lL, lM, fr, fs, dh, lN, di, ap, aa, bc, q7 int32
	var q8, lO, lP, b3, q9, ra, b4, b5, ft, lQ, ab, ac, ad, fu, dj, lR int32
	var lS, rb, rc, lT, lU, lV, b6, h, q, p, r, bd, be, bf, aq, lW int32
	var lX, lY, w, dk, fv, lZ, dl, l9, ma, mb, fw, dm, mc, md, me, rd int32
	var re, fx, bg, ae, fy, mf, fz, b7, mg, rf, rg, bh, dn, fA, fB, rh int32
	var fC, bi, ri, mh, b8, do, rj, fD, S, fE, mi, dp, mj, mk, ml, fF int32
	var dq, mm, mn, fG, fH, F, fI, rk, mo, rl, mp, mq, rm, mr, rn, aG int32
	var fJ, ms, dr, mt, mu, mv, fK, ds, mw, mx, my, ro, fL, bj, rp, rq int32
	var rr, fM, mz, dt, mA, mB, mC, fN, du, mD, mE, mF, rs, rt, fO, mG int32
	var dv, mH, mI, mJ, fP, dw, mK, mL, dx, mM, mN, mO, ru, mP, fQ, mQ int32
	var fR, rv, mR, aH, rw, mS, dy, fS, bk, rx, ry, rz, rA, rB, rC, rD int32
	var b9, mT, fT, mU, rE, mV, mW, mX, mY, mZ, rF, rG, dz int32
	var dA, rH, n, rI, T, rJ, N, aI, dB, bl, rK, rL, rM, B, rN, fU float64
	var fV, dC, ca, rO, U, rP, O, rQ, dD, bm, rR, cb, m0, rS, cc, m1 float64
	var rT, rU, cd, m2, rV, rW, ce, m3, rX, rY, cf, m4, rZ, cg, m5, r0 float64
	var ch, m6, r1, ci, m7, r2, aJ, dE, bn, m8, fW, C, fX, r3, r4, V float64
	var m9, r5, G, r6, H, na, r7, aK, fY, fZ, f0, nb, f1, aL, aM, f2 float64
	var cj, r8, aN, f3, f4, f5, nc, f6, aO, aP, f7, ck, cl, r9, dF, sa float64
	var sb, nd, af, ne, sc, sd, aQ, aR, se, nf, ng, sf, nh, sg, ni, nj float64
	var sh, nk, dG, cm, f8, si, nl, dH, ag, f9, sj, nm, dI, sk, sl, z float64
	var W, dJ, sm, o, nn, sn, so, sp, sq, no, sr, ss, st, cn, np, su float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nH, nJ, nK, oi, oy, oP, o5, pj, pu, pH, pU, pW, pY, p5, qb, qt
	_, _, _, _, _, _, _ = qK, qL, qN, qU, qV, qX, rE
	ga = 0
	nA = m.G0
	b = nA - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	dM = l5 & 144
	if dM != 0 {
		goto a4
	}
	dA = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dA
	rH = *(*float64)(unsafe.Add(a, _consts[62]))
	gv = base.I32_trunc_sat_f64_u(rH)
	gw = 2147483647
	if uint32(gv) < uint32(gw) {
		goto a6
	}
	br = gw
a7:
	dN = l6 << 3
	dO = br + dN
	gx = l7 << 2
	gy = dO + gx
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if l6 < 1 {
		goto K
	}
	if dN == 0 {
		goto K
	}
	base.MemoryFill(m, t+br, int32(255), dN)
K:
	v = base.I32_trunc_sat_f64_s(dA)
	gz = t + l0
	X = t + br
	gA = 6
	Y = t + dO
	s = t + l1
	Z = s + 4
	D = t + gy
	dP = D + gx
	bs = 0
	d = bs
	c = l8
	n = dA
	k = 1
	f = bs
	g = bs
	e = bs
	i = bs
a:
	j = gz + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 8 < uint32(u) {
		goto a8
	}
	switch u + -1 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	if uint32(u) < 7 {
		goto bb
	}
	nH = base.B2i32(u != 7)
	if u != 7 {
		aI = float64(0)
		goto bc
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aI = base.F64_convert_i32_u(nI)
bc:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ar = base.I32_trunc_sat_f64_s(aI)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	nJ = base.B2i32(u == 7)
	if u == 7 {
		goto be
	}
	dB = float64(38)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dB
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	nq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = nr
	Fn2103(m, b+208, b+16, b)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bl, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(bl, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cw = base.I32_trunc_sat_f64_s(bl)
bg:
	dQ = l0 + gA + f
	nK = base.B2i32(bt == 65535)
	if ah != 0 {
		goto N
	}
	if u != 7 {
		goto O
	}
	rK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rK, float64(0)) != 0 {
		goto O
	}
	if ar&-1024 == 55296 {
		goto N
	}
O:
	gN = c + bt
	if gN < l2 {
		goto bh
	}
	gO = l2
bi:
	if bt == 65535 {
		goto bj
	}
	P = gO
bk:
	rL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto bl
	}
	if u == 7 {
		goto bm
	}
	if P <= c {
		A = c
		goto c
	}
	dR = Z + c<<1
	cx = c
bn:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if 255 < uint32(dS) {
		A = cx
		goto c
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(dS)>>3)))))
	if int32(uint32(nL)>>(uint(dS&7)%32))&1 == 0 {
		A = cx
		goto c
	}
	gP = cx + 1
	if P != gP {
		dR = dR + 2
		cx = gP
		goto bn
	}
v:
	A = P
c:
	gU = A - c
	if gU < bu {
		goto bo
	}
	dV = c + bu
bp:
	ab = gU
	ac = A
	W = base.F64_convert_i32_s(dV)
	ad = dV
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	fu = ab
	dj = ac
	dJ = W
	lR = ad
bq:
	if bu <= fu {
		goto br
	}
	h = d
	o = dJ
	l = 1
	q = g
	p = e
	r = i
b:
	if p != 0 {
		goto bs
	}
	dz = -1
w:
	m.G0 = b + 224
	return dz
a4:
	dA = float64(0)
	goto a5
a6:
	br = gv
	goto a7
bt:
	dz = -1
	goto w
N:
	if bt == 65535 {
		goto bu
	}
	dg = bt
bv:
	if dg != 0 {
		goto bw
	}
	fu = 0
	dj = c
	dJ = dB
	lR = c
	goto bq
a8:
	if 19 < uint32(u) {
		goto bx
	}
	switch u + -11 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	default:
	}
	if 10 < base.I32_extend8_s(u) {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	pW = base.B2i32(u != 9)
	if u != 9 {
		aJ = float64(0)
		goto bH
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aJ = base.F64_convert_i32_u(pX)
bH:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	eG = base.I32_trunc_sat_f64_s(aJ)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if u == 9 {
		goto bJ
	}
	dE = float64(6)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dE
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	nu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nv
	Fn2103(m, b+208, b+80, b+64)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bn, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(bn, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cR = base.I32_trunc_sat_f64_s(bn)
bL:
	jj = f + l0
	jk = jj + 8
	pY = base.B2i32(bG == 65535)
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto R
	}
	if base.F64_ne(fW, float64(0)) != 0 {
		goto R
	}
	if base.F64_eq(m8, float64(0)) != 0 {
		goto bM
	}
R:
	if bG == 65535 {
		goto bN
	}
	cS = bG
bO:
	if cS != 0 {
		goto bP
	}
	df = c
	f9 = dE
	fq = 0
	lG = c
bQ:
	if bH <= fq {
		goto bR
	}
	h = d
	o = f9
	l = 1
	q = g
	p = e
	r = i
	goto b
ba:
	cu = c - g
	if cu < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cu {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rJ, float64(0)) != 0 {
		goto bS
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(s+cu<<1)+4)))
	N = base.F64_convert_i32_u(nE)
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto S
	}
	cv = base.I32_trunc_sat_f64_s(N)
bU:
	gb = 1
	if 255 < cv {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	gH = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j+cv>>3+gH))))
	if int32(uint32(nG)>>(uint(cv&7)%32))&gH == 0 {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto bV
	}
	gI = 1
bW:
	c = gI + c
	n = N
	k = 1
	f = f + 33
	goto a
a9:
	ct = c - g
	if ct < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= ct {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rI, float64(0)) != 0 {
		goto bX
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(s+ct<<1)+4)))
	T = base.F64_convert_i32_u(nB)
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto T
	}
	gD = base.I32_trunc_sat_f64_s(T)
bZ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gD == nD {
		goto b0
	}
	h = d
	o = T
	l = 1
	q = g
	p = e
	r = i
	goto b
bX:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+ct)+4)))
	T = base.F64_convert_i32_u(nC)
	goto bY
T:
	if base.F64_lt(T, float64(0)) != 0 {
		goto b1
	}
	gB = 2147483647
b2:
	if base.F64_ne(T, T) != 0 {
		goto b3
	}
	gC = gB
b4:
	gD = gC
	goto bZ
b1:
	gB = -2147483648
	goto b2
b3:
	gC = 0
	goto b4
b0:
	if g != 0 {
		goto b5
	}
	gE = 1
b6:
	c = gE + c
	n = T
	k = 1
	f = f + 2
	goto a
b5:
	gE = -1
	goto b6
bS:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+cu)+4)))
	N = base.F64_convert_i32_u(nF)
	goto bT
S:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b7
	}
	gF = 2147483647
b8:
	if base.F64_ne(N, N) != 0 {
		goto b9
	}
	gG = gF
ca:
	cv = gG
	goto bU
b7:
	gF = -2147483648
	goto b8
b9:
	gG = 0
	goto ca
bV:
	gI = -1
	goto bW
bb:
	switch u + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	if 1 < uint32((u+-5)&255) {
		goto cd
	}
	aT = c - g
	if aT < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aT {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto ce
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<1)+4)))
	O = base.F64_convert_i32_u(nW)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_s(O)
cg:
	cC = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rQ, float64(0)) != 0 {
		J = I
		E = cC
		goto g
	}
	if g != 0 {
		goto x
	}
	if uint32(I+-56320) < 4294966272 {
		goto x
	}
	if l2 <= aT+1 {
		goto x
	}
	g3 = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<(uint(g3)%32)+6))))
	if g4&64512 != 56320 {
		J = I
		E = g3
		goto g
	}
	g7 = I<<10 + g4 + -56613888
ch:
	J = g7
	E = 2
g:
	if u == 5 {
		goto ci
	}
	if g != 0 {
		goto cj
	}
	g8 = E
ck:
	hf = g8
	dD = float64(1)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nt
	hg = hf + c
	Fn2103(m, b+208, b+48, b+32)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bm, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bm, float64(2.147483648e+09)) == 0 {
		goto V
	}
	c = hg
	n = dD
	k = 1
	f = base.I32_trunc_sat_f64_s(bm)
	goto a
L:
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cm
	}
	gJ = 2147483647
cn:
	if base.F64_ne(aI, aI) != 0 {
		goto co
	}
	gK = gJ
cp:
	ar = gK
	goto bd
cm:
	gJ = -2147483648
	goto cn
co:
	gK = 0
	goto cp
be:
	dB = float64(8)
	goto bf
M:
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cq
	}
	gL = 2147483647
cr:
	if base.F64_ne(bl, bl) != 0 {
		goto cs
	}
	gM = gL
ct:
	cw = gM
	goto bg
cq:
	gL = -2147483648
	goto cr
cs:
	gM = 0
	goto ct
bh:
	gO = gN
	goto bi
bj:
	P = l2
	goto bk
bl:
	if u == 7 {
		goto cu
	}
	if P <= c {
		A = c
		goto c
	}
	cy = c
cv:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cy))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(gR)>>3)))))
	if int32(uint32(nN)>>(uint(gR&7)%32))&1 == 0 {
		A = cy
		goto c
	}
	gS = cy + 1
	if P != gS {
		cy = gS
		goto cv
	}
	goto v
bm:
	if P <= c {
		A = c
		goto c
	}
	dT = Z + c<<1
	dU = c
cw:
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ar != nM {
		A = dU
		goto c
	}
	gQ = dU + 1
	if P != gQ {
		dT = dT + 2
		dU = gQ
		goto cw
	}
	goto v
cu:
	if 255 < ar {
		A = c
		goto c
	}
	if P <= c {
		A = c
		goto c
	}
	cz = c
cx:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cz))))
	if ar != nO {
		A = cz
		goto c
	}
	gT = cz + 1
	if P != gT {
		cz = gT
		goto cx
	}
	goto v
bo:
	dV = A
	goto bp
cc:
	cB = c - g
	if cB < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rO, float64(0)) != 0 {
		goto cy
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(s+cB<<1)+4)))
	U = base.F64_convert_i32_u(nS)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = U
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dX = base.I32_trunc_sat_f64_s(U)
cA:
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dX == nU {
		goto X
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if dX == nV {
		goto X
	}
	h = d
	o = U
	l = 1
	q = g
	p = e
	r = i
	goto b
cb:
	aS = c - g
	if aS < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aS {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rM, float64(0)) != 0 {
		goto cB
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1)+4)))
	B = base.F64_convert_i32_u(nP)
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	cA = base.I32_trunc_sat_f64_s(B)
cD:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cA == nR {
		goto cE
	}
	h = d
	o = B
	l = 1
	q = g
	p = e
	r = i
	goto b
cB:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aS)+4)))
	B = base.F64_convert_i32_u(nQ)
	goto cC
Y:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cF
	}
	gV = 2147483647
cG:
	if base.F64_ne(B, B) != 0 {
		goto cH
	}
	gW = gV
cI:
	cA = gW
	goto cD
cF:
	gV = -2147483648
	goto cG
cH:
	gW = 0
	goto cI
cE:
	cp = 1
	if uint32(cA) < 55296 {
		ca = B
		bo = cp
		goto k
	}
	rN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rN, float64(0)) != 0 {
		ca = B
		bo = cp
		goto k
	}
	if 56319 < uint32(cA) {
		ca = B
		bo = cp
		goto k
	}
	if l2 <= aS+1 {
		ca = B
		bo = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1+6))))
	if 56319 < uint32(dW) {
		goto cJ
	}
	fU = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fU
	if uint32(dW) < 56320 {
		dC = fU
		goto cL
	}
	if uint32(dW) < 57344 {
		goto cM
	}
	fV = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fV
	dC = fV
cL:
	gc = 2
	if base.F64_ne(dC, float64(0)) != 0 {
		h = d
		o = dC
		l = gc
		q = g
		p = e
		r = i
		goto b
	}
	ca = dC
	bo = gc
k:
	if g != 0 {
		goto cO
	}
	gX = 1
cP:
	c = gX + c
	n = ca
	k = bo
	f = f + 3
	goto a
cJ:
	fU = float64(1)
	goto cK
cM:
	fV = float64(1)
	goto cN
cO:
	gX = -1
	goto cP
cy:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(s+cB)+4)))
	U = base.F64_convert_i32_u(nT)
	goto cz
W:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cQ
	}
	gY = 2147483647
cR:
	if base.F64_ne(U, U) != 0 {
		goto cS
	}
	gZ = gY
cT:
	dX = gZ
	goto cA
cQ:
	gY = -2147483648
	goto cR
cS:
	gZ = 0
	goto cT
X:
	if g != 0 {
		goto cU
	}
	g0 = 1
cV:
	c = g0 + c
	n = U
	k = 1
	f = f + 5
	goto a
cU:
	g0 = -1
	goto cV
cd:
	if u != 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	dz = c
	goto w
ce:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(s+aT)+4)))
	O = base.F64_convert_i32_u(nX)
	goto cf
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cW
	}
	g1 = 2147483647
cX:
	if base.F64_ne(O, O) != 0 {
		goto cY
	}
	g2 = g1
cZ:
	I = g2
	goto cg
cW:
	g1 = -2147483648
	goto cX
cY:
	g2 = 0
	goto cZ
x:
	if c == g {
		J = I
		E = cC
		goto g
	}
	if g == 0 {
		J = I
		E = cC
		goto g
	}
	if uint32(I+-57344) < 4294966272 {
		J = I
		E = cC
		goto g
	}
	g5 = 1
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<(uint(g5)%32)+2))))
	if g6&64512 != 55296 {
		J = I
		E = g5
		goto g
	}
	g7 = I + g6<<10 + -56613888
	goto ch
ci:
	if J < 256 {
		goto c0
	}
	gd = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dY == 0 {
		h = d
		o = O
		l = gd
		q = g
		p = e
		r = i
		goto b
	}
	dZ = dY + -1
	d0 = 0
c1:
	d1 = (dZ + d0) >> 1
	g9 = j + 35 + d1<<3
	nY = *(*int32)(unsafe.Add(a, uint32(g9)))
	if nY <= J {
		goto c2
	}
	d2 = d1 + -1
	d3 = d0
c3:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto c1
	}
	h = d
	o = O
	l = gd
	q = g
	p = e
	r = i
	goto b
cj:
	g8 = 0 - E
	goto ck
Z:
	hf = hd
	dD = base.F64_convert_i32_u(he<<3 + 35)
	goto cl
c4:
	if g != 0 {
		goto c5
	}
	hc = E
c6:
	hd = hc
	he = dY
	goto Z
c0:
	ha = 3
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+J>>(uint(ha)%32)+ha))))
	if int32(uint32(n0)>>(uint(J&7)%32))&1 != 0 {
		goto c7
	}
	h = d
	o = O
	l = 1
	q = g
	p = e
	r = i
	goto b
c2:
	nZ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if J <= nZ {
		goto c4
	}
	d2 = dZ
	d3 = d1 + 1
	goto c3
c7:
	if g != 0 {
		goto c8
	}
	hb = E
c9:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hd = hb
	he = n1
	goto Z
c8:
	hb = 0 - E
	goto c9
c5:
	hc = 0 - E
	goto c6
V:
	if base.F64_lt(bm, float64(0)) != 0 {
		goto da
	}
	hh = 2147483647
db:
	if base.F64_ne(bm, bm) != 0 {
		goto dc
	}
	hi = hh
dd:
	c = hg
	n = dD
	k = 1
	f = hi
	goto a
da:
	hh = -2147483648
	goto db
dc:
	hi = 0
	goto dd
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	df = am
	f9 = ag
	fq = an
	lG = ao
	goto bQ
aa:
	am = c
	ag = dE
	an = jl
	ao = c
	goto f
bx:
	if u != 32 {
		goto de
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	p5 = base.B2i32(bO == 65535)
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto df
	}
	if base.F64_eq(fX, float64(0)) != 0 {
		goto dg
	}
df:
	jB = 0
	if bO == 65535 {
		goto dh
	}
	cW = bO
di:
	if cW != 0 {
		goto dj
	}
	de = c
	f8 = n
	fo = jB
	dL = k
	lB = c
dk:
	if fo < bQ {
		h = d
		o = f8
		l = dL
		q = g
		p = e
		r = i
		goto b
	}
	fp = f + 8
	if fo <= bQ {
		c = de
		n = f8
		k = dL
		f = fp
		goto a
	}
	lC = e + 1
	q3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if lC*20 <= q3 {
		goto dl
	}
	Fn862(m, b+208, e)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto d
	}
dl:
	si = *(*float64)(unsafe.Add(a, _consts[65]))
	lD = e*20 + base.I32_trunc_sat_f64_u(si)
	lE = 2147483647
	if uint32(lD) < uint32(lE) {
		goto dm
	}
	lF = lE
dn:
	b1 = t + lF
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fp
	nl = float64(0)
	if base.F64_ne(fX, nl) != 0 {
		goto do
	}
	dH = nl
dp:
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dH
	c = de
	n = dH
	k = gr
	f = fp
	e = lC
	goto a
bG:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if uint32(iP) <= uint32(cN) {
		je = d
		goto dq
	}
	bC = d
	a0 = X + cN<<3
	cO = cN << 1
	iQ = iP - cN
dr:
	pw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if pw != -1 {
		goto ds
	}
	bE = bC
dt:
	eA = a0 + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pJ != -1 {
		goto du
	}
	eF = bE
dv:
	jd = iQ + -1
	if jd != 0 {
		bC = eF
		a0 = a0 + 8
		cO = cO + 2
		iQ = jd
		goto dr
	}
	je = eF
dq:
	d = je
	f = f + 5
	goto a
bC:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iD = d + 1
	pk = *(*int32)(unsafe.Add(a, _consts[66]))
	if iD<<3 <= pk {
		goto dw
	}
	iE = b + 208
	es = d << 3
	iF = es + 8
	et = *(*int32)(unsafe.Add(a, _consts[66]))
	if iF <= et {
		goto dx
	}
	if et != 0 {
		goto dy
	}
	cg = float64(4096)
dz:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	iG = base.I32_trunc_sat_f64_s(cg)
dA:
	ax = iG
dB:
	if ax < iF {
		ax = ax << 1
		goto dB
	}
	if uint32(ax) < 8193 {
		goto dC
	}
	pm = Fn2003(m, ax, 0)
	a = m.M
	bB = pm
y:
	iI = 2147483647
	if uint32(bB) < uint32(iI) {
		goto dD
	}
	ev = iI
dE:
	m5 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m5, float64(0)) != 0 {
		goto ac
	}
	if es == 0 {
		goto ac
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iJ+ev, iJ+base.I32_trunc_sat_f64_u(m5), es)
ac:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	pu = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ev)
	*(*int32)(unsafe.Add(a, _consts[66])) = ax
dx:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(iE))) = gj
dw:
	r0 = *(*float64)(unsafe.Add(a, _consts[67]))
	iK = d<<3 + base.I32_trunc_sat_f64_u(r0)
	iL = 2147483647
	if uint32(iK) < uint32(iL) {
		goto dF
	}
	iM = iL
dG:
	iN = t + iM
	*(*int32)(unsafe.Add(a, uint32(iN))) = iC | 65536
	iO = Y + iC<<2
	pv = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = pv
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	d = iD
	f = f + 3
	goto a
bE:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ip = Y + io<<2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = d + 1
	o9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if ir<<3 <= o9 {
		goto dH
	}
	is = b + 208
	eo = d << 3
	it = eo + 8
	ep = *(*int32)(unsafe.Add(a, _consts[66]))
	if it <= ep {
		goto dI
	}
	if ep != 0 {
		goto dJ
	}
	cf = float64(4096)
dK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	iu = base.I32_trunc_sat_f64_s(cf)
dL:
	aw = iu
dM:
	if aw < it {
		aw = aw << 1
		goto dM
	}
	if uint32(aw) < 8193 {
		goto dN
	}
	pb = Fn2003(m, aw, 0)
	a = m.M
	bA = pb
z:
	iw = 2147483647
	if uint32(bA) < uint32(iw) {
		goto dO
	}
	er = iw
dP:
	m4 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m4, float64(0)) != 0 {
		goto ae
	}
	if eo == 0 {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ix+er, ix+base.I32_trunc_sat_f64_u(m4), eo)
ae:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	pj = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(er)
	*(*int32)(unsafe.Add(a, _consts[66])) = aw
dI:
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(is))) = gi
dH:
	rZ = *(*float64)(unsafe.Add(a, _consts[67]))
	iy = d<<3 + base.I32_trunc_sat_f64_u(rZ)
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dQ
	}
	iA = iz
dR:
	iB = t + iA
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iB))) = io | 65536
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq + 1
	d = ir
	f = f + 3
	goto a
bD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ed = cH << 2
	hR = *(*int32)(unsafe.Add(a, uint32(Y+ed)))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if oE <= hR {
		goto dS
	}
	hS = d + 1
	oF = *(*int32)(unsafe.Add(a, _consts[66]))
	if hS<<3 <= oF {
		goto dT
	}
	hT = b + 208
	ee = d << 3
	hU = ee + 8
	ef = *(*int32)(unsafe.Add(a, _consts[66]))
	if hU <= ef {
		goto dU
	}
	if ef != 0 {
		goto dV
	}
	cd = float64(4096)
dW:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto af
	}
	hV = base.I32_trunc_sat_f64_s(cd)
dX:
	au = hV
dY:
	if au < hU {
		au = au << 1
		goto dY
	}
	if uint32(au) < 8193 {
		goto dZ
	}
	oH = Fn2003(m, au, 0)
	a = m.M
	bx = oH
A:
	hX = 2147483647
	if uint32(bx) < uint32(hX) {
		goto d0
	}
	eh = hX
d1:
	m2 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto ag
	}
	if ee == 0 {
		goto ag
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hY+eh, hY+base.I32_trunc_sat_f64_u(m2), ee)
ag:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	oP = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, _consts[66])) = au
dU:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(hT))) = gg
dT:
	rV = *(*float64)(unsafe.Add(a, _consts[67]))
	hZ = d<<3 + base.I32_trunc_sat_f64_u(rV)
	h0 = 2147483647
	if uint32(hZ) < uint32(h0) {
		goto d2
	}
	h1 = h0
d3:
	h2 = t + h1
	*(*int32)(unsafe.Add(a, uint32(h2))) = cH | 131072
	h3 = D + ed
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(h3))) = c
	d = hS
	f = f + 12
	goto a
bA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	d8 = d + 1
	oo = *(*int32)(unsafe.Add(a, _consts[66]))
	if d8<<3 <= oo {
		goto d4
	}
	hC = b + 208
	d9 = d << 3
	hD = d9 + 8
	ea = *(*int32)(unsafe.Add(a, _consts[66]))
	if hD <= ea {
		goto d5
	}
	if ea != 0 {
		goto d6
	}
	cc = float64(4096)
d7:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	hE = base.I32_trunc_sat_f64_s(cc)
d8:
	at = hE
d9:
	if at < hD {
		at = at << 1
		goto d9
	}
	if uint32(at) < 8193 {
		goto ea
	}
	oq = Fn2003(m, at, 0)
	a = m.M
	bw = oq
B:
	hG = 2147483647
	if uint32(bw) < uint32(hG) {
		goto eb
	}
	ec = hG
ec:
	m1 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m1, float64(0)) != 0 {
		goto ai
	}
	if d9 == 0 {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hH+ec, hH+base.I32_trunc_sat_f64_u(m1), d9)
ai:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	oy = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ec)
	*(*int32)(unsafe.Add(a, _consts[66])) = at
d5:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(hC))) = gf
d4:
	rT = *(*float64)(unsafe.Add(a, _consts[67]))
	hI = d<<3 + base.I32_trunc_sat_f64_u(rT)
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto ed
	}
	hK = hJ
ee:
	hL = t + hK
	*(*int32)(unsafe.Add(a, uint32(hL))) = hB | 131072
	hM = D + hB<<2
	oz = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(hM))) = c
	hN = e + 1
	oA = *(*int32)(unsafe.Add(a, _consts[64]))
	if hN*20 <= oA {
		goto ef
	}
	Fn862(m, b+208, e)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto d
	}
ef:
	rU = *(*float64)(unsafe.Add(a, _consts[65]))
	hO = e*20 + base.I32_trunc_sat_f64_u(rU)
	hP = 2147483647
	if uint32(hO) < uint32(hP) {
		goto eg
	}
	hQ = hP
eh:
	cG = t + hQ
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(j)+7))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = oC
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = d8
	oD = *(*int32)(unsafe.Add(a, uint32(j)+3))
	d = d8
	f = oD
	e = hN
	goto a
bB:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	om = *(*int32)(unsafe.Add(a, uint32(D+ol<<2)))
	if c == om {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = on
	goto a
bz:
	ok = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = ok
	goto a
bF:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hn = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ho = n6<<(uint(hn)%32) + n7
	hp = d + hn
	n8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if hp<<3 <= n8 {
		goto ei
	}
	hq = b + 208
	d4 = d << 3
	hr = d4 + 8
	d5 = *(*int32)(unsafe.Add(a, _consts[66]))
	if hr <= d5 {
		goto ej
	}
	if d5 != 0 {
		goto ek
	}
	cb = float64(4096)
el:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	hs = base.I32_trunc_sat_f64_s(cb)
em:
	as = hs
en:
	if as < hr {
		as = as << 1
		goto en
	}
	if uint32(as) < 8193 {
		goto eo
	}
	oa = Fn2003(m, as, 0)
	a = m.M
	bv = oa
C:
	hu = 2147483647
	if uint32(bv) < uint32(hu) {
		goto ep
	}
	d7 = hu
eq:
	m0 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m0, float64(0)) != 0 {
		goto ak
	}
	if d4 == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, hv+d7, hv+base.I32_trunc_sat_f64_u(m0), d4)
ak:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	oi = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(d7)
	*(*int32)(unsafe.Add(a, _consts[66])) = as
ej:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(hq))) = ge
ei:
	rS = *(*float64)(unsafe.Add(a, _consts[67]))
	hw = d<<3 + base.I32_trunc_sat_f64_u(rS)
	hx = 2147483647
	if uint32(hw) < uint32(hx) {
		goto er
	}
	hy = hx
es:
	hz = t + hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = ho
	hA = X + ho<<2
	oj = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = oj
	*(*int32)(unsafe.Add(a, uint32(hA))) = c
	d = hp
	f = f + 4
	goto a
by:
	hj = e + 1
	n2 = *(*int32)(unsafe.Add(a, _consts[64]))
	if hj*20 <= n2 {
		goto et
	}
	Fn862(m, b+208, e)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto d
	}
et:
	rR = *(*float64)(unsafe.Add(a, _consts[65]))
	hk = e*20 + base.I32_trunc_sat_f64_u(rR)
	hl = 2147483647
	if uint32(hk) < uint32(hl) {
		goto eu
	}
	hm = hl
ev:
	cD = t + hm
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+5))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = n4
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = n5
	e = hj
	goto a
d:
	return 0
eu:
	hm = hk
	goto ev
aj:
	n9 = Fn1990(m, cb)
	a = m.M
	hs = n9
	goto em
ek:
	cb = base.F64_convert_i32_s(d5)
	goto el
eo:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[69]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<1)+uint32(_consts[2]))))
	d6 = ht * 12
	aU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[3])))
	ob = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[4])))
	if uint32(ob) <= uint32(aU) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[3]))) = aU + cE
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[5]))
	oe = 254
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(aU)>>4)))) = uint8(oe)
	if cE == oc {
		bv = aU
		goto C
	}
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, og+aU, of, cE)
	bv = aU
	goto C
ew:
	oh = Fn2003(m, cE, 0)
	a = m.M
	bv = oh
	goto C
ep:
	d7 = bv
	goto eq
er:
	hy = hw
	goto es
ah:
	op = Fn1990(m, cc)
	a = m.M
	hE = op
	goto d8
d6:
	cc = base.F64_convert_i32_s(ea)
	goto d7
ea:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[69]))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(hF<<1)+uint32(_consts[2]))))
	eb = hF * 12
	aV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[3])))
	or = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[4])))
	if uint32(or) <= uint32(aV) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[3]))) = aV + cF
	os = 0
	ot = *(*int32)(unsafe.Add(a, _consts[5]))
	ou = 254
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(aV)>>4)))) = uint8(ou)
	if cF == os {
		bw = aV
		goto B
	}
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ow+aV, ov, cF)
	bw = aV
	goto B
ex:
	ox = Fn2003(m, cF, 0)
	a = m.M
	bw = ox
	goto B
eb:
	ec = bw
	goto ec
ed:
	hK = hI
	goto ee
eg:
	hQ = hO
	goto eh
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if uint32(oR) <= uint32(hR) {
		f = ei
		goto a
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if oS&255 == 0 {
		goto ey
	}
	h4 = e + 1
	oT = *(*int32)(unsafe.Add(a, _consts[64]))
	if h4*20 <= oT {
		goto ez
	}
	Fn862(m, b+208, e)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto d
	}
ez:
	rW = *(*float64)(unsafe.Add(a, _consts[65]))
	h5 = e*20 + base.I32_trunc_sat_f64_u(rW)
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto eA
	}
	h7 = h6
eB:
	by = t + h7
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	f = ei
	e = h4
	goto a
af:
	oG = Fn1990(m, cd)
	a = m.M
	hV = oG
	goto dX
dV:
	cd = base.F64_convert_i32_s(ef)
	goto dW
dZ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[69]))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[2]))))
	eg = hW * 12
	aW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3])))
	oI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[4])))
	if uint32(oI) <= uint32(aW) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[3]))) = aW + cI
	oJ = 0
	oK = *(*int32)(unsafe.Add(a, _consts[5]))
	oL = 254
	*(*uint8)(unsafe.Add(a, uint32(oK+int32(uint32(aW)>>4)))) = uint8(oL)
	if cI == oJ {
		bx = aW
		goto A
	}
	oM = 0
	oN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oN+aW, oM, cI)
	bx = aW
	goto A
eC:
	oO = Fn2003(m, cI, 0)
	a = m.M
	bx = oO
	goto A
d0:
	eh = bx
	goto d1
d2:
	h1 = hZ
	goto d3
ey:
	ej = d + 1
	oV = *(*int32)(unsafe.Add(a, _consts[66]))
	if ej<<3 <= oV {
		goto eD
	}
	h8 = b + 208
	ek = d << 3
	h9 = ek + 8
	el = *(*int32)(unsafe.Add(a, _consts[66]))
	if h9 <= el {
		goto eE
	}
	if el != 0 {
		goto eF
	}
	ce = float64(4096)
eG:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ia = base.I32_trunc_sat_f64_s(ce)
eH:
	av = ia
eI:
	if av < h9 {
		av = av << 1
		goto eI
	}
	if uint32(av) < 8193 {
		goto eJ
	}
	oX = Fn2003(m, av, 0)
	a = m.M
	bz = oX
D:
	ic = 2147483647
	if uint32(bz) < uint32(ic) {
		goto eK
	}
	en = ic
eL:
	m3 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto am
	}
	if ek == 0 {
		goto am
	}
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, id+en, id+base.I32_trunc_sat_f64_u(m3), ek)
am:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	o5 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, _consts[66])) = av
eE:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(h8))) = gh
eD:
	rX = *(*float64)(unsafe.Add(a, _consts[67]))
	ie = d<<3 + base.I32_trunc_sat_f64_u(rX)
	ig = 2147483647
	if uint32(ie) < uint32(ig) {
		goto eM
	}
	ih = ig
eN:
	ii = t + ih
	*(*int32)(unsafe.Add(a, uint32(ii))) = cH | 131072
	ij = D + ed
	o6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(ij))) = c
	ik = e + 1
	o7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if ik*20 <= o7 {
		goto eO
	}
	Fn862(m, b+208, e)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto d
	}
eO:
	rY = *(*float64)(unsafe.Add(a, _consts[65]))
	il = e*20 + base.I32_trunc_sat_f64_u(rY)
	im = 2147483647
	if uint32(il) < uint32(im) {
		goto eP
	}
	in = im
eQ:
	cK = t + in
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	d = ej
	f = f + 12
	e = ik
	goto a
eA:
	h7 = h5
	goto eB
al:
	oW = Fn1990(m, ce)
	a = m.M
	ia = oW
	goto eH
eF:
	ce = base.F64_convert_i32_s(el)
	goto eG
eJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[69]))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1)+uint32(_consts[2]))))
	em = ib * 12
	aX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[3])))
	oY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[4])))
	if uint32(oY) <= uint32(aX) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[3]))) = aX + cJ
	oZ = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[5]))
	o1 = 254
	*(*uint8)(unsafe.Add(a, uint32(o0+int32(uint32(aX)>>4)))) = uint8(o1)
	if cJ == oZ {
		bz = aX
		goto D
	}
	o2 = 0
	o3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, o3+aX, o2, cJ)
	bz = aX
	goto D
eR:
	o4 = Fn2003(m, cJ, 0)
	a = m.M
	bz = o4
	goto D
eK:
	en = bz
	goto eL
eM:
	ih = ie
	goto eN
eP:
	in = il
	goto eQ
ad:
	pa = Fn1990(m, cf)
	a = m.M
	iu = pa
	goto dL
dJ:
	cf = base.F64_convert_i32_s(ep)
	goto dK
dN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[69]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1)+uint32(_consts[2]))))
	eq = iv * 12
	aY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3])))
	pc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[4])))
	if uint32(pc) <= uint32(aY) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3]))) = aY + cL
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[5]))
	pf = 254
	*(*uint8)(unsafe.Add(a, uint32(pe+int32(uint32(aY)>>4)))) = uint8(pf)
	if cL == pd {
		bA = aY
		goto z
	}
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ph+aY, pg, cL)
	bA = aY
	goto z
eS:
	pi = Fn2003(m, cL, 0)
	a = m.M
	bA = pi
	goto z
dO:
	er = bA
	goto dP
dQ:
	iA = iy
	goto dR
ab:
	pl = Fn1990(m, cg)
	a = m.M
	iG = pl
	goto dA
dy:
	cg = base.F64_convert_i32_s(et)
	goto dz
dC:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[69]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[2]))))
	eu = iH * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[3])))
	pn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[4])))
	if uint32(pn) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[3]))) = aZ + cM
	po = 0
	pp = *(*int32)(unsafe.Add(a, _consts[5]))
	pq = 254
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aZ)>>4)))) = uint8(pq)
	if cM == po {
		bB = aZ
		goto y
	}
	pr = 0
	ps = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ps+aZ, pr, cM)
	bB = aZ
	goto y
eT:
	pt = Fn2003(m, cM, 0)
	a = m.M
	bB = pt
	goto y
dD:
	ev = bB
	goto dE
dF:
	iM = iK
	goto dG
ds:
	iR = bC + 1
	px = *(*int32)(unsafe.Add(a, _consts[66]))
	if iR<<3 <= px {
		goto eU
	}
	iS = b + 208
	ew = bC << 3
	iT = ew + 8
	ex = *(*int32)(unsafe.Add(a, _consts[66]))
	if iT <= ex {
		goto eV
	}
	if ex != 0 {
		goto eW
	}
	ch = float64(4096)
eX:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto an
	}
	iU = base.I32_trunc_sat_f64_s(ch)
eY:
	ay = iU
eZ:
	if ay < iT {
		ay = ay << 1
		goto eZ
	}
	if uint32(ay) < 8193 {
		goto e0
	}
	pz = Fn2003(m, ay, 0)
	a = m.M
	bD = pz
E:
	iW = 2147483647
	if uint32(bD) < uint32(iW) {
		goto e1
	}
	ez = iW
e2:
	m6 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m6, float64(0)) != 0 {
		goto ao
	}
	if ew == 0 {
		goto ao
	}
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, iX+ez, iX+base.I32_trunc_sat_f64_u(m6), ew)
ao:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	pH = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ez)
	*(*int32)(unsafe.Add(a, _consts[66])) = ay
eV:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(iS))) = gk
eU:
	r1 = *(*float64)(unsafe.Add(a, _consts[67]))
	iY = bC<<3 + base.I32_trunc_sat_f64_u(r1)
	iZ = 2147483647
	if uint32(iY) < uint32(iZ) {
		goto e3
	}
	i0 = iZ
e4:
	i1 = t + i0
	*(*int32)(unsafe.Add(a, uint32(i1))) = cO
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = pI
	*(*int32)(unsafe.Add(a, uint32(a0))) = -1
	bE = iR
	goto dt
an:
	py = Fn1990(m, ch)
	a = m.M
	iU = py
	goto eY
eW:
	ch = base.F64_convert_i32_s(ex)
	goto eX
e0:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+7)>>3))+uint32(_consts[69]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(iV<<1)+uint32(_consts[2]))))
	ey = iV * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[3])))
	pA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[4])))
	if uint32(pA) <= uint32(a1) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[3]))) = a1 + cP
	pB = 0
	pC = *(*int32)(unsafe.Add(a, _consts[5]))
	pD = 254
	*(*uint8)(unsafe.Add(a, uint32(pC+int32(uint32(a1)>>4)))) = uint8(pD)
	if cP == pB {
		bD = a1
		goto E
	}
	pE = 0
	pF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pF+a1, pE, cP)
	bD = a1
	goto E
e5:
	pG = Fn2003(m, cP, 0)
	a = m.M
	bD = pG
	goto E
e1:
	ez = bD
	goto e2
e3:
	i0 = iY
	goto e4
du:
	i2 = bE + 1
	pK = *(*int32)(unsafe.Add(a, _consts[66]))
	if i2<<3 <= pK {
		goto e6
	}
	i3 = b + 208
	eB = bE << 3
	i4 = eB + 8
	eC = *(*int32)(unsafe.Add(a, _consts[66]))
	if i4 <= eC {
		goto e7
	}
	if eC != 0 {
		goto e8
	}
	ci = float64(4096)
e9:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	i5 = base.I32_trunc_sat_f64_s(ci)
fa:
	az = i5
fb:
	if az < i4 {
		az = az << 1
		goto fb
	}
	if uint32(az) < 8193 {
		goto fc
	}
	pM = Fn2003(m, az, 0)
	a = m.M
	bF = pM
F:
	i7 = 2147483647
	if uint32(bF) < uint32(i7) {
		goto fd
	}
	eE = i7
fe:
	m7 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto aq
	}
	if eB == 0 {
		goto aq
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, i8+eE, i8+base.I32_trunc_sat_f64_u(m7), eB)
aq:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	pU = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(eE)
	*(*int32)(unsafe.Add(a, _consts[66])) = az
e7:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(i3))) = gl
e6:
	r2 = *(*float64)(unsafe.Add(a, _consts[67]))
	i9 = bE<<3 + base.I32_trunc_sat_f64_u(r2)
	ja = 2147483647
	if uint32(i9) < uint32(ja) {
		goto ff
	}
	jb = ja
fg:
	jc = t + jb
	*(*int32)(unsafe.Add(a, uint32(jc))) = cO + 1
	pV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	eF = i2
	goto dv
ap:
	pL = Fn1990(m, ci)
	a = m.M
	i5 = pL
	goto fa
e8:
	ci = base.F64_convert_i32_s(eC)
	goto e9
fc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+7)>>3))+uint32(_consts[69]))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[2]))))
	eD = i6 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[3])))
	pN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[4])))
	if uint32(pN) <= uint32(a2) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[3]))) = a2 + cQ
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[5]))
	pQ = 254
	*(*uint8)(unsafe.Add(a, uint32(pP+int32(uint32(a2)>>4)))) = uint8(pQ)
	if cQ == pO {
		bF = a2
		goto F
	}
	pR = 0
	pS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, pS+a2, pR, cQ)
	bF = a2
	goto F
fh:
	pT = Fn2003(m, cQ, 0)
	a = m.M
	bF = pT
	goto F
fd:
	eE = bF
	goto fe
ff:
	jb = i9
	goto fg
P:
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto fi
	}
	jf = 2147483647
fj:
	if base.F64_ne(aJ, aJ) != 0 {
		goto fk
	}
	jg = jf
fl:
	eG = jg
	goto bI
fi:
	jf = -2147483648
	goto fj
fk:
	jg = 0
	goto fl
bJ:
	dE = base.F64_convert_i32_s(eG<<3 + 40)
	goto bK
Q:
	if base.F64_lt(bn, float64(0)) != 0 {
		goto fm
	}
	jh = 2147483647
fn:
	if base.F64_ne(bn, bn) != 0 {
		goto fo
	}
	ji = jh
fp:
	cR = ji
	goto bL
fm:
	jh = -2147483648
	goto fn
fo:
	ji = 0
	goto fp
fq:
	aA = c
	bJ = eH
	bK = 0
	bL = c
fr:
	if base.F64_eq(m8, float64(0)) != 0 {
		goto fs
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<1)+4)))
	C = base.F64_convert_i32_u(p0)
ft:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	K = base.I32_trunc_sat_f64_s(C)
fu:
	cV = 1
	if base.F64_eq(fW, float64(0)) != 0 {
		L = K
		aj = cV
		goto h
	}
	if ai != 0 {
		goto G
	}
	if uint32(K+-56320) < 4294966272 {
		goto G
	}
	if l2 <= bJ+1 {
		goto G
	}
	ju = 1
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA<<(uint(ju)%32)+6))))
	if jv&64512 != 56320 {
		L = K
		aj = ju
		goto h
	}
	jy = K<<10 + jv + -56613888
fv:
	L = jy
	aj = 2
h:
	if u != 9 {
		goto H
	}
	if L < 256 {
		goto fw
	}
	if jm < 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	eJ = 0
	eK = jm
fx:
	eL = int32(uint32(eK+eJ) >> 1)
	jz = t + jj + 40 + eL<<3
	p2 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if p2 <= L {
		goto fy
	}
	eM = eJ
	eN = eL + -1
fz:
	if eM <= eN {
		eJ = eM
		eK = eN
		goto fx
	}
	am = aA
	ag = C
	an = bK
	ao = bL
	goto f
bM:
	jn = c + bG
	if jn < l2 {
		goto fA
	}
	jo = l2
fB:
	if bG == 65535 {
		goto fC
	}
	cT = jo
fD:
	if u != 9 {
		goto fE
	}
	if cT <= c {
		bI = c
		goto as
	}
	cU = c
fF:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cU))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+int32(uint32(jp)>>3)))))
	if int32(uint32(pZ)>>(uint(jp&7)%32))&1 == 0 {
		bI = cU
		goto as
	}
	jq = cU + 1
	if cT != jq {
		cU = jq
		goto fF
	}
fE:
	bI = cT
as:
	jr = bI - c
	if jr < bH {
		goto fG
	}
	eI = c + bH
fH:
	am = bI
	ag = base.F64_convert_i32_s(eI)
	an = jr
	ao = eI
	goto f
bP:
	jl = 0
	eH = c - ai
	if eH < jl {
		goto aa
	}
	if l2 <= eH {
		goto aa
	}
	jm = eG + -1
	goto fq
bN:
	cS = 2147483647
	goto bO
fA:
	jo = jn
	goto fB
fC:
	cT = l2
	goto fD
fG:
	eI = bI
	goto fH
fI:
	am = a3
	ag = C
	an = cS
	ao = bN
	goto f
fs:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ)+4)))
	C = base.F64_convert_i32_u(p1)
	goto ft
ar:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fJ
	}
	js = 2147483647
fK:
	if base.F64_ne(C, C) != 0 {
		goto fL
	}
	jt = js
fM:
	K = jt
	goto fu
fJ:
	js = -2147483648
	goto fK
fL:
	jt = 0
	goto fM
G:
	if aA == ai {
		L = K
		aj = cV
		goto h
	}
	if ai == 0 {
		L = K
		aj = cV
		goto h
	}
	if uint32(K+-57344) < 4294966272 {
		L = K
		aj = cV
		goto h
	}
	jw = 1
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<(uint(jw)%32)+2))))
	if jx&64512 != 55296 {
		L = K
		aj = jw
		goto h
	}
	jy = K + jx<<10 + -56613888
	goto fv
H:
	if ai != 0 {
		goto fN
	}
	jA = aj
fO:
	a3 = jA + aA
	bM = bK + 1
	if bM == bH {
		goto fP
	}
	bN = bL
fQ:
	if bM == cS {
		goto fI
	}
	eO = a3 - ai
	if eO < 0 {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	if l2 <= eO {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	aA = a3
	bJ = eO
	bK = bM
	bL = bN
	goto fr
fw:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+L>>3))))
	if int32(uint32(p4)>>(uint(L&7)%32))&1 == 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	goto H
fy:
	p3 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if L <= p3 {
		goto H
	}
	eM = eL + 1
	eN = eK
	goto fz
fN:
	jA = 0 - aj
	goto fO
fP:
	bN = a3
	goto fQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cm
	de = db
	f8 = cm
	fo = dc
	dL = bq
	lB = dd
	goto dk
at:
	db = c
	cm = n
	dc = jB
	bq = k
	dd = c
	goto l
de:
	switch u + -22 {
	case 0, 12:
		goto fR
	default:
	}
	eX = u + -20
	if 19 < uint32(eX) {
		goto au
	}
	jW = int32(1) << (uint(eX) % 32)
	if jW&786435 != 0 {
		goto fS
	}
	if jW&32776 == 0 {
		goto au
	}
	if c != l2 {
		goto fT
	}
	c = l2
	f = f + 1
	goto a
av:
	db = jR
	cm = m9
	dc = jS
	bq = 1
	dd = jT
	goto l
fU:
	bR = c
	bS = eP
	a5 = 1
	eT = c
fV:
	if base.F64_eq(r3, float64(0)) != 0 {
		goto fW
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bS<<1)+4)))
	V = base.F64_convert_i32_u(p9)
fX:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_s(V)
fY:
	cY = 1
	if base.F64_eq(fX, float64(0)) != 0 {
		bT = al
		a6 = cY
		goto m
	}
	if base.B2i32(ak != 0)|base.B2i32(uint32(al+-56320) < 4294966272) != 0 {
		goto ax
	}
	if l2 <= bS+1 {
		goto ax
	}
	jL = bR
	cZ = 56320
	jM = 6
fZ:
	jN = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s+jL<<(uint(jN)%32)+jM))))
	qb = base.B2i32(eU&64512 == cZ)
	if eU&64512 == cZ {
		goto f0
	}
	jO = jN
f1:
	if eU&64512 == cZ {
		goto f2
	}
	jP = al
f3:
	bT = jP
	a6 = jO
m:
	if bT == bP {
		goto f4
	}
	if ak != 0 {
		goto f5
	}
	jQ = a6
f6:
	bU = jQ + bR
	if bQ == a5 {
		goto f7
	}
	c0 = eT
f8:
	gm = 1
	if cW == a5 {
		goto f9
	}
	eV = bU - ak
	if eV < 0 {
		goto ay
	}
	if l2 <= eV {
		goto ay
	}
	bR = bU
	bS = eV
	a5 = a5 + 1
	eT = c0
	goto fV
dg:
	jC = c + bO
	if jC < l2 {
		goto ga
	}
	jD = l2
gb:
	if bO == 65535 {
		goto gc
	}
	aB = jD
gd:
	r4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r4, float64(0)) != 0 {
		goto ge
	}
	if aB <= c {
		aC = c
		goto n
	}
	eQ = c
	eR = Z + c<<1
gf:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if p6 == bP {
		aC = eQ
		goto n
	}
	jE = eQ + 1
	if aB != jE {
		eQ = jE
		eR = eR + 2
		goto gf
	}
az:
	aC = aB
n:
	jI = aC - c
	if jI < bQ {
		goto gg
	}
	eS = c + bQ
gh:
	jR = aC
	m9 = base.F64_convert_i32_s(eS)
	jS = jI
	jT = eS
	goto av
dj:
	eP = c - ak
	if eP < 0 {
		goto at
	}
	if l2 <= eP {
		goto at
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto fU
dh:
	cW = 2147483647
	goto di
ga:
	jD = jC
	goto gb
gc:
	aB = l2
	goto gd
ge:
	if 255 < uint32(bP) {
		goto az
	}
	a4 = c
gi:
	jF = a4 + 4
	if aB < jF {
		goto gj
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	jG = p7 ^ bP*16843009
	if (jG^-1)&(jG+-16843009)&-2139062144 == 0 {
		a4 = jF
		goto gi
	}
gj:
	if aB <= a4 {
		aC = a4
		goto n
	}
	cX = a4
gk:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cX))))
	if bP == p8 {
		aC = cX
		goto n
	}
	jH = cX + 1
	if jH < aB {
		cX = jH
		goto gk
	}
	goto az
gg:
	eS = aC
	goto gh
f4:
	jR = bR
	m9 = V
	jS = a5 + -1
	jT = eT
	goto av
ay:
	db = bU
	cm = V
	dc = a5 + 0
	bq = gm
	dd = c0
	goto l
f9:
	db = bU
	cm = V
	dc = cW
	bq = gm
	dd = c0
	goto l
fW:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(s+bS)+4)))
	V = base.F64_convert_i32_u(qa)
	goto fX
aw:
	if base.F64_lt(V, float64(0)) != 0 {
		goto gl
	}
	jJ = 2147483647
gm:
	if base.F64_ne(V, V) != 0 {
		goto gn
	}
	jK = jJ
gp:
	al = jK
	goto fY
gl:
	jJ = -2147483648
	goto gm
gn:
	jK = 0
	goto gp
ax:
	if bR == ak {
		bT = al
		a6 = cY
		goto m
	}
	if ak == 0 {
		bT = al
		a6 = cY
		goto m
	}
	if uint32(al+-57344) < 4294966272 {
		bT = al
		a6 = cY
		goto m
	}
	jL = bS
	cZ = 55296
	jM = 2
	goto fZ
f0:
	jO = 2
	goto f1
f2:
	jP = 65536
	goto f3
f5:
	jQ = 0 - a6
	goto f6
f7:
	c0 = bU
	goto f8
o:
	n = dG
	k = 1
	f = f + 1
	goto a
fR:
	if c == 0 {
		c = 0
		f = f + 1
		goto a
	}
	if u != 34 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r5, float64(0)) != 0 {
		goto gq
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	G = base.F64_convert_i32_u(qc)
gr:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	eW = base.I32_trunc_sat_f64_s(G)
gs:
	gn = 1
	switch eW + -10 {
	case 0, 3:
		dG = G
		goto o
	case 1, 2:
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if 2 <= uint32(eW+-8232) {
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	}
	dG = G
	goto o
gq:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	G = base.F64_convert_i32_u(qd)
	goto gr
aA:
	if base.F64_lt(G, float64(0)) != 0 {
		goto gt
	}
	jU = 2147483647
gu:
	if base.F64_ne(G, G) != 0 {
		goto gv
	}
	jV = jU
gw:
	eW = jV
	goto gs
gt:
	jU = -2147483648
	goto gu
gv:
	jV = 0
	goto gw
aB:
	if e6 == 0 {
		f = aD
		goto a
	}
	kS = X + e6<<3
	c6 = *(*int32)(unsafe.Add(a, uint32(kS+-8)))
	if c6 == -1 {
		f = aD
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(kS+-4)))
	if bW == -1 {
		f = aD
		goto a
	}
	if bW <= c6 {
		f = aD
		goto a
	}
	a9 = bW - c6
	if g != 0 {
		goto gx
	}
	if l2 < a9+c {
		goto gy
	}
	nd = float64(0)
gz:
	af = nd
gA:
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	ne = float64(0)
	if base.F64_gt(af, ne)|base.F64_lt(af, ne) != 0 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	sc = *(*float64)(unsafe.Add(a, uint32(l4)))
	sd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto gB
	}
	kT = 0
gC:
	kU = c - kT
	ba = c6
	bb = kU
gD:
	kV = base.F64_eq(sd, float64(0))
	if kV != 0 {
		goto gE
	}
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<1)+4)))
	aQ = base.F64_convert_i32_u(qF)
gF:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	aE = base.I32_trunc_sat_f64_s(aQ)
gG:
	if kV != 0 {
		goto gH
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<1)+4)))
	aR = base.F64_convert_i32_u(qH)
gI:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	aF = base.I32_trunc_sat_f64_s(aR)
gJ:
	e7 = 1
	k0 = base.F64_eq(sc, float64(0))
	if k0 == 0 {
		goto gK
	}
	x = aE
	bX = 1
p:
	if k0 != 0 {
		y = aF
		bY = e7
		goto q
	}
	if uint32(aF+-56320) < 4294966272 {
		y = aF
		bY = e7
		goto q
	}
	if l2 <= bb+1 {
		y = aF
		bY = e7
		goto q
	}
	k3 = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<(uint(k3)%32)+6))))
	if k4&64512 != 56320 {
		y = aF
		bY = k3
		goto q
	}
	y = aF<<10 + k4 + -56613888
	bY = 2
q:
	if uint32(u) < 38 {
		lx = y
		ly = x
		goto gL
	}
	qJ = m.G0
	e8 = qJ - 16
	m.G0 = e8
	Fn879(m, e8, v)
	a = m.M
	qK = base.B2i32(v == 2)
	if v == 2 {
		goto gM
	}
	k5 = 33741416
gN:
	qL = base.B2i32(v == 1)
	if v == 1 {
		goto gO
	}
	k6 = k5
gP:
	if v != 0 {
		goto gQ
	}
	k7 = 33741368
gR:
	se = *(*float64)(unsafe.Add(a, uint32(k7)))
	k8 = base.I32_trunc_sat_f64_u(se)
	if v == 2 {
		goto gS
	}
	k9 = 33742296
gT:
	if v == 1 {
		goto gU
	}
	la = k9
gV:
	if v != 0 {
		goto gW
	}
	lb = 33742284
gX:
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = lc + -1
	if ld < 1 {
		goto gY
	}
	qM = 0
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = qM
	fa = ld
gZ:
	lf = 1
	fb = int32(uint32(fa+e9+lf) >> (uint(lf) % 32))
	fc = *(*int32)(unsafe.Add(a, uint32(le+k8+fb<<4)))
	qN = base.B2i32(x < fc)
	if x < fc {
		goto g0
	}
	c7 = fb
g1:
	if x < fc {
		goto g2
	}
	fd = fa
g3:
	if c7 < fd {
		e9 = c7
		fa = fd
		goto gZ
	}
	lg = c7 << 4
	lh = le
g4:
	c8 = lh + k8 + lg
	li = *(*int32)(unsafe.Add(a, uint32(c8)))
	if x < li {
		bZ = x
		goto r
	}
	fe = x - li
	nf = base.F64_convert_i32_s(fe)
	qQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ng = base.F64_convert_i32_s(ff)
	if fe < 1 {
		goto aE
	}
	if ff < 1 {
		goto aE
	}
	qR = base.I32_rem_u_s(fe, ff)
	nh = base.F64_convert_i32_u(qR)
g5:
	if base.F64_ne(nh, float64(0)) != 0 {
		bZ = x
		goto r
	}
	if base.F64_ge(base.F64_div(nf, ng), base.F64_convert_i32_s(qQ)) != 0 {
		bZ = x
		goto r
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bZ = qS + x
r:
	m.G0 = e8 + 16
	qT = m.G0
	fg = qT - 16
	m.G0 = fg
	Fn879(m, fg, v)
	a = m.M
	qU = base.B2i32(v == 2)
	if v == 2 {
		goto g6
	}
	lj = 33741416
g7:
	qV = base.B2i32(v == 1)
	if v == 1 {
		goto g8
	}
	lk = lj
g9:
	if v != 0 {
		goto ha
	}
	ll = 33741368
hb:
	sg = *(*float64)(unsafe.Add(a, uint32(ll)))
	lm = base.I32_trunc_sat_f64_u(sg)
	if v == 2 {
		goto hc
	}
	ln = 33742296
hd:
	if v == 1 {
		goto he
	}
	lo = ln
hf:
	if v != 0 {
		goto hg
	}
	lp = 33742284
hh:
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = lq + -1
	if lr < 1 {
		goto hi
	}
	qW = 0
	ls = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = qW
	fi = lr
hj:
	lt = 1
	fj = int32(uint32(fi+fh+lt) >> (uint(lt) % 32))
	fk = *(*int32)(unsafe.Add(a, uint32(ls+lm+fj<<4)))
	qX = base.B2i32(y < fk)
	if y < fk {
		goto hk
	}
	c9 = fj
hl:
	if y < fk {
		goto hm
	}
	fl = fi
hn:
	if c9 < fl {
		fh = c9
		fi = fl
		goto hj
	}
	lu = c9 << 4
	lv = ls
ho:
	da = lv + lm + lu
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if y < lw {
		b0 = y
		goto s
	}
	fm = y - lw
	ni = base.F64_convert_i32_s(fm)
	q0 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nj = base.F64_convert_i32_s(fn)
	if fm < 1 {
		goto aF
	}
	if fn < 1 {
		goto aF
	}
	q1 = base.I32_rem_u_s(fm, fn)
	nk = base.F64_convert_i32_u(q1)
hp:
	if base.F64_ne(nk, float64(0)) != 0 {
		b0 = y
		goto s
	}
	if base.F64_ge(base.F64_div(ni, nj), base.F64_convert_i32_s(q0)) != 0 {
		b0 = y
		goto s
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	b0 = q2 + y
s:
	m.G0 = fg + 16
	lx = b0
	ly = bZ
gL:
	if ly != lx {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	lz = bY + bb
	lA = bX + ba
	if lA < bW {
		ba = lA
		bb = lz
		goto gD
	}
	if lz != kU+a9 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto hq
	}
	c = a9 + c
	n = af
	k = 2
	f = aD
	g = 0
	goto a
au:
	switch u + -24 {
	case 0, 1, 12, 13:
		goto hr
	case 2:
		goto hs
	case 3:
		goto ht
	default:
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	case 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	}
fS:
	jZ = f + 3
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	switch eX {
	case 0, 18:
		e6 = c1
		aD = jZ
		goto aB
	default:
	}
	eZ = jZ + c1<<1
	if c1 == 0 {
		f = eZ
		goto a
	}
	j0 = c1
	e0 = j + 3
hx:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	j2 = X + j1<<3
	qg = *(*int32)(unsafe.Add(a, uint32(j2+-8)))
	if qg == -1 {
		goto aG
	}
	qh = *(*int32)(unsafe.Add(a, uint32(j2+-4)))
	if qh == -1 {
		goto aG
	}
	e6 = j1
	aD = eZ
	goto aB
fT:
	if u != 35 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r6, float64(0)) != 0 {
		goto hy
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	H = base.F64_convert_i32_u(qe)
hz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	eY = base.I32_trunc_sat_f64_s(H)
hA:
	gp = 1
	switch eY + -10 {
	case 0, 3:
		dG = H
		goto o
	case 1, 2:
		h = d
		o = H
		l = gp
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if uint32(eY+-8232) < 2 {
		dG = H
		goto o
	}
	h = d
	o = H
	l = gp
	q = g
	p = e
	r = i
	goto b
hy:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	H = base.F64_convert_i32_u(qf)
	goto hz
aH:
	if base.F64_lt(H, float64(0)) != 0 {
		goto hB
	}
	jX = 2147483647
hC:
	if base.F64_ne(H, H) != 0 {
		goto hD
	}
	jY = jX
hE:
	eY = jY
	goto hA
hB:
	jX = -2147483648
	goto hC
hD:
	jY = 0
	goto hE
aG:
	j3 = j0 + -1
	if j3 == 0 {
		f = eZ
		goto a
	}
	j0 = j3
	e0 = e0 + 2
	goto hx
hw:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kN = e + 1
	qC = *(*int32)(unsafe.Add(a, _consts[64]))
	if kN*20 <= qC {
		goto hF
	}
	Fn862(m, b+208, e)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto d
	}
hF:
	sb = *(*float64)(unsafe.Add(a, _consts[65]))
	kO = e*20 + base.I32_trunc_sat_f64_u(sb)
	kP = 2147483647
	if uint32(kO) < uint32(kP) {
		goto hG
	}
	kQ = kP
hH:
	bV = t + kQ
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = qB
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c
	kR = 7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = f + kR
	*(*int32)(unsafe.Add(a, uint32(bV))) = kR
	qE = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = qE
	e = kN
	goto a
hv:
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kM = qw << 2
	qx = *(*int32)(unsafe.Add(a, uint32(D+kM)))
	if c != qx {
		goto hI
	}
	qy = *(*int32)(unsafe.Add(a, uint32(Y+kM)))
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if qz < qy {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
hI:
	qA = *(*int32)(unsafe.Add(a, uint32(j)+5))
	f = qA
	goto a
hu:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+1))
	if g != 0 {
		goto hJ
	}
	c5 = 0
	kH = c + 1
	if l2 <= kH {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	if kI&64512 != 55296 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+kH<<1)+4)))
	if uint32((kJ+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	if kJ+kI<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
ht:
	e2 = i + -1
	a8 = dP + e2*24
	kx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if qs == 0 {
		goto hK
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d <= e3 {
		kF = d
		goto hL
	}
	qt = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	sa = *(*float64)(unsafe.Add(a, _consts[67]))
	c3 = base.I32_trunc_sat_f64_u(sa) + d<<3 + -8
	kz = d
hM:
	kA = 2147483647
	if uint32(c3) < uint32(kA) {
		goto hN
	}
	kB = kA
hO:
	kC = c2 + kB
	e4 = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 65535 < c4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(c2+br+c4<<2))) = e4
aI:
	kE = kz + -1
	if e3 < kE {
		c3 = c3 + -8
		kz = kE
		goto hM
	}
	kF = e3
hL:
	h = kF
	o = n
	l = k
	q = ky
	p = kx
	r = e2
	goto b
hs:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	qo = *(*int32)(unsafe.Add(a, uint32(j)+3))
	a7 = dP + i*24
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = qp
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = qo
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	kt = e + 1
	qq = *(*int32)(unsafe.Add(a, _consts[64]))
	if kt*20 <= qq {
		goto hQ
	}
	Fn862(m, b+208, e)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto d
	}
hQ:
	r9 = *(*float64)(unsafe.Add(a, _consts[65]))
	ku = e*20 + base.I32_trunc_sat_f64_u(r9)
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto hR
	}
	kw = kv
hS:
	e1 = t + kw
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e1))) = 3
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	if qn&255 != 0 {
		goto hT
	}
	dF = float64(0)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dF
	n = dF
	k = gq
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dF)
	e = kt
	i = i + 1
	goto a
hr:
	na = float64(0)
	if c < 1 {
		cj = na
		goto t
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto hV
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	aK = base.F64_convert_i32_u(qi)
hW:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	Q = base.I32_trunc_sat_f64_s(aK)
hX:
	if Q < 97 {
		goto hY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(Q) < 123 {
		goto hZ
	}
	fY = float64(0)
h0:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fY
	j7 = 0
	nb = fY
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(Q) < 58 {
		goto h2
	}
	f1 = float64(0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f1
	aL = f1
	j8 = j7
	aM = nb
h4:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	kb = base.I32_trunc_sat_f64_s(aM)
h5:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	ke = base.I32_trunc_sat_f64_s(aL)
h6:
	kf = kb | (j8 | base.B2i32(Q == 95)) | ke
	f2 = base.F64_convert_i32_s(kf)
	if dM == 0 {
		cj = f2
		goto t
	}
	if kf != 0 {
		cj = f2
		goto t
	}
	if uint32(u) < 36 {
		cj = f2
		goto t
	}
	cj = base.F64_convert_i32_u(base.B2i32(Q == 383) | base.B2i32(Q == 8490))
t:
	if l2 <= c {
		ck = na
		goto u
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r8, float64(0)) != 0 {
		goto h7
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	aN = base.F64_convert_i32_u(qk)
h8:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	R = base.I32_trunc_sat_f64_s(aN)
h9:
	if R < 97 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(R) < 123 {
		goto ib
	}
	f3 = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f3
	kj = 0
	nc = f3
id:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(R) < 58 {
		goto ie
	}
	f6 = float64(0)
ig:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f6
	kk = kj
	aO = f6
	aP = nc
ih:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	kn = base.I32_trunc_sat_f64_s(aP)
ii:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	kq = base.I32_trunc_sat_f64_s(aO)
ij:
	kr = kn | (kk | base.B2i32(R == 95)) | kq
	f7 = base.F64_convert_i32_s(kr)
	if dM == 0 {
		ck = f7
		goto u
	}
	if kr != 0 {
		ck = f7
		goto u
	}
	if uint32(u) < 36 {
		ck = f7
		goto u
	}
	ck = base.F64_convert_i32_u(base.B2i32(R == 383) | base.B2i32(R == 8490))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ck
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	nw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	qm = Fn2106(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	if qm&-3 != 0 {
		goto ik
	}
	cl = float64(1)
il:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(u == 24) | base.B2i32(u == 36))
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	ny = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nz
	ks = Fn2106(m, b+112, b+96)
	a = m.M
	if ks != 2 {
		goto im
	}
	h = d
	o = cl
	l = 2
	q = g
	p = e
	r = i
	goto b
hV:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	aK = base.F64_convert_i32_u(qj)
	goto hW
aJ:
	if base.F64_lt(aK, float64(0)) != 0 {
		goto in
	}
	j4 = 2147483647
io:
	if base.F64_ne(aK, aK) != 0 {
		goto ip
	}
	j5 = j4
iq:
	Q = j5
	goto hX
in:
	j4 = -2147483648
	goto io
ip:
	j5 = 0
	goto iq
hY:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	fZ = float64(0)
	if 47 < Q {
		goto ir
	}
	f0 = fZ
is:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f0
	j6 = base.B2i32(uint32(Q+-65) < 26)
	if Q < 48 {
		aL = f0
		j8 = j6
		aM = fZ
		goto h4
	}
	j7 = j6
	nb = fZ
	goto h1
hZ:
	fY = float64(1)
	goto h0
ir:
	f0 = float64(1)
	goto is
h2:
	f1 = float64(1)
	goto h3
aK:
	if base.F64_lt(aM, float64(0)) != 0 {
		goto it
	}
	j9 = 2147483647
iu:
	if base.F64_ne(aM, aM) != 0 {
		goto iv
	}
	ka = j9
iw:
	kb = ka
	goto h5
it:
	j9 = -2147483648
	goto iu
iv:
	ka = 0
	goto iw
aL:
	if base.F64_lt(aL, float64(0)) != 0 {
		goto ix
	}
	kc = 2147483647
iy:
	if base.F64_ne(aL, aL) != 0 {
		goto iz
	}
	kd = kc
iA:
	ke = kd
	goto h6
ix:
	kc = -2147483648
	goto iy
iz:
	kd = 0
	goto iA
h7:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	aN = base.F64_convert_i32_u(ql)
	goto h8
aM:
	if base.F64_lt(aN, float64(0)) != 0 {
		goto iB
	}
	kg = 2147483647
iC:
	if base.F64_ne(aN, aN) != 0 {
		goto iD
	}
	kh = kg
iE:
	R = kh
	goto h9
iB:
	kg = -2147483648
	goto iC
iD:
	kh = 0
	goto iE
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	f4 = float64(0)
	if 47 < R {
		goto iF
	}
	f5 = f4
iG:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f5
	ki = base.B2i32(uint32(R+-65) < 26)
	if R < 48 {
		kk = ki
		aO = f5
		aP = f4
		goto ih
	}
	kj = ki
	nc = f4
	goto id
ib:
	f3 = float64(1)
	goto ic
iF:
	f5 = float64(1)
	goto iG
ie:
	f6 = float64(1)
	goto ig
aN:
	if base.F64_lt(aP, float64(0)) != 0 {
		goto iH
	}
	kl = 2147483647
iI:
	if base.F64_ne(aP, aP) != 0 {
		goto iJ
	}
	km = kl
iK:
	kn = km
	goto ii
iH:
	kl = -2147483648
	goto iI
iJ:
	km = 0
	goto iK
aO:
	if base.F64_lt(aO, float64(0)) != 0 {
		goto iL
	}
	ko = 2147483647
iM:
	if base.F64_ne(aO, aO) != 0 {
		goto iN
	}
	kp = ko
iO:
	kq = kp
	goto ij
iL:
	ko = -2147483648
	goto iM
iN:
	kp = 0
	goto iO
ik:
	cl = float64(0)
	goto il
im:
	if ks == 0 {
		h = d
		o = cl
		l = 2
		q = g
		p = e
		r = i
		goto b
	}
	n = cl
	k = 2
	f = f + 1
	goto a
hR:
	kw = ku
	goto hS
hT:
	dF = float64(1)
	goto hU
hK:
	qu = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = qv
	f = qu
	g = ky
	e = kx
	i = e2
	goto a
hN:
	kB = c3
	goto hO
hP:
	kD = c4 << 2
	if !(131071 < uint32(c4)) {
		*(*int32)(unsafe.Add(a, uint32(c2+dO+kD)+uint32(_consts[70]))) = e4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c2+gy+kD)+uint32(_consts[71]))) = e4
	goto aI
hJ:
	e5 = c + -2
	if e5 < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s+e5<<1)+4)))
	if kK&64512 != 55296 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	if uint32((kL+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if kL+kK<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	c = e5
	f = f + 5
	goto a
hG:
	kQ = kO
	goto hH
gx:
	af = base.F64_convert_i32_u(int32(uint32(c-a9) >> 31))
	goto gA
gy:
	nd = float64(1)
	goto gz
gB:
	kT = a9
	goto gC
gE:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba)+4)))
	aQ = base.F64_convert_i32_u(qG)
	goto gF
aC:
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto iP
	}
	kW = 2147483647
iQ:
	if base.F64_ne(aQ, aQ) != 0 {
		goto iR
	}
	kX = kW
iS:
	aE = kX
	goto gG
iP:
	kW = -2147483648
	goto iQ
iR:
	kX = 0
	goto iS
gH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb)+4)))
	aR = base.F64_convert_i32_u(qI)
	goto gI
aD:
	if base.F64_lt(aR, float64(0)) != 0 {
		goto iT
	}
	kY = 2147483647
iU:
	if base.F64_ne(aR, aR) != 0 {
		goto iV
	}
	kZ = kY
iW:
	aF = kZ
	goto gJ
iT:
	kY = -2147483648
	goto iU
iV:
	kZ = 0
	goto iW
gK:
	if !(4294966272 <= uint32(aE+-56320)) {
		x = aE
		bX = 1
		goto p
	}
	if !(ba+1 < bW) {
		x = aE
		bX = 1
		goto p
	}
	k1 = 1
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<(uint(k1)%32)+6))))
	if k2&64512 != 56320 {
		x = aE
		bX = k1
		goto p
	}
	x = aE<<10 + k2 + -56613888
	bX = 2
	goto p
gM:
	k5 = 33741400
	goto gN
gO:
	k6 = 33741384
	goto gP
gQ:
	k7 = k6
	goto gR
gY:
	if lc == 0 {
		bZ = x
		goto r
	}
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[0]))
	lg = qO
	lh = qP
	goto g4
gS:
	k9 = 33742292
	goto gT
gU:
	la = 33742288
	goto gV
gW:
	lb = la
	goto gX
g0:
	c7 = e9
	goto g1
g2:
	fd = fb + -1
	goto g3
aE:
	sf = Fn2146(m, nf, ng)
	a = m.M
	nh = sf
	goto g5
g6:
	lj = 33741400
	goto g7
g8:
	lk = 33741384
	goto g9
ha:
	ll = lk
	goto hb
hi:
	if lq == 0 {
		b0 = y
		goto s
	}
	qY = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[0]))
	lu = qY
	lv = qZ
	goto ho
hc:
	ln = 33742292
	goto hd
he:
	lo = 33742288
	goto hf
hg:
	lp = lo
	goto hh
hk:
	c9 = fh
	goto hl
hm:
	fl = fj + -1
	goto hn
aF:
	sh = Fn2146(m, ni, nj)
	a = m.M
	nk = sh
	goto hp
hq:
	c = c - a9
	n = af
	k = 2
	f = aD
	goto a
dm:
	lF = lD
	goto dn
do:
	dH = float64(4)
	goto dp
bR:
	if fq <= bH {
		c = df
		n = f9
		k = 1
		f = cR
		goto a
	}
	lH = e + 1
	q5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if lH*20 <= q5 {
		goto iX
	}
	Fn862(m, b+208, e)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto d
	}
iX:
	sj = *(*float64)(unsafe.Add(a, _consts[65]))
	lI = e*20 + base.I32_trunc_sat_f64_u(sj)
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto iY
	}
	lK = lJ
iZ:
	b2 = t + lK
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cR
	nm = float64(0)
	if base.F64_ne(fW, nm) != 0 {
		goto i0
	}
	dI = nm
i1:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
	gs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dI
	c = df
	n = dI
	k = gs
	f = cR
	e = lH
	goto a
iY:
	lK = lI
	goto iZ
i0:
	dI = float64(4)
	goto i1
bw:
	lL = 0
	lM = c - ah
	if lM < lL {
		goto aP
	}
	if l2 <= lM {
		goto aP
	}
	sk = *(*float64)(unsafe.Add(a, uint32(l4)))
	sl = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = 1
	fs = -1
	if ah != 0 {
		goto i2
	}
	dh = fr
i3:
	lN = 0
	di = s + gA + (c<<(uint(fr)%32) - ah<<(uint(fr)%32))
	ap = lN
	aa = c
	bc = c
i4:
	if base.F64_eq(sl, float64(0)) != 0 {
		goto i5
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(di+-2))))
	z = base.F64_convert_i32_u(q7)
i6:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	b3 = base.I32_trunc_sat_f64_s(z)
i7:
	if u != 7 {
		goto i8
	}
	if b3 == ar {
		goto i9
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
bu:
	dg = 2147483647
	goto bv
aP:
	ab = lL
	ac = c
	W = dB
	ad = c
	goto e
i2:
	dh = fs
	goto i3
ja:
	ab = dg
	ac = b4
	W = z
	ad = b5
	goto e
i5:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(s-ah+aa+4))))
	z = base.F64_convert_i32_u(q8)
	goto i6
aQ:
	if base.F64_lt(z, float64(0)) != 0 {
		goto jb
	}
	lO = 2147483647
jc:
	if base.F64_ne(z, z) != 0 {
		goto jd
	}
	lP = lO
je:
	b3 = lP
	goto i7
jb:
	lO = -2147483648
	goto jc
jd:
	lP = 0
	goto je
I:
	b4 = aa + dh
	if bu+fs == ap {
		goto jf
	}
	b5 = bc
jg:
	if dg+fs == ap {
		goto ja
	}
	ft = ap + 1
	lQ = dh - ah + aa
	if lQ < 0 {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	if l2 <= lQ {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	di = di + dh<<1
	ap = ft
	aa = b4
	bc = b5
	goto i4
i8:
	if b3 <= 255 {
		goto jh
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
i9:
	if base.F64_eq(sk, float64(0))|base.B2i32(uint32(ar+-56320) < 4294966272)|base.B2i32(l2 <= lN-ah+aa+1) != 0 {
		goto I
	}
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if q9&64512 != 56320 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jh:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+b3>>3))))
	if int32(uint32(ra)>>(uint(b3&7)%32))&1 != 0 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jf:
	b5 = b4
	goto jg
br:
	gt = 1
	if fu <= bu {
		c = dj
		n = dJ
		k = gt
		f = cw
		goto a
	}
	lS = e + 1
	rb = *(*int32)(unsafe.Add(a, _consts[64]))
	if lS*20 <= rb {
		goto ji
	}
	Fn862(m, b+208, e)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto d
	}
ji:
	sm = *(*float64)(unsafe.Add(a, _consts[65]))
	lT = e*20 + base.I32_trunc_sat_f64_u(sm)
	lU = 2147483647
	if uint32(lT) < uint32(lU) {
		goto jj
	}
	lV = lU
jk:
	b6 = t + lV
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(b6))) = ah + 1
	c = dj
	n = dJ
	k = gt
	f = cw
	e = lS
	goto a
jj:
	lV = lT
	goto jk
bs:
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	sn = *(*float64)(unsafe.Add(a, uint32(l4)))
	so = *(*float64)(unsafe.Add(a, _consts[65]))
	bd = q
	be = r
	bf = p
aR:
	aq = bf + -1
	lW = aq*20 + base.I32_trunc_sat_f64_u(so)
	lX = 2147483647
	if uint32(lW) < uint32(lX) {
		goto jl
	}
	lY = lX
jm:
	w = t + lY
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk != 0 {
		goto jn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fv {
		me = h
		goto jo
	}
	sp = *(*float64)(unsafe.Add(a, _consts[67]))
	lZ = h
	dl = base.I32_trunc_sat_f64_u(sp) + h<<3 + -8
jp:
	l9 = 2147483647
	if uint32(dl) < uint32(l9) {
		goto jq
	}
	ma = l9
jr:
	mb = t + ma
	fw = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 65535 < dm {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(X+dm<<2))) = fw
aS:
	md = lZ + -1
	if fv < md {
		lZ = md
		dl = dl + -8
		goto jp
	}
	me = fv
jo:
	rd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	re = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = me
	c = re
	n = o
	k = l
	f = rd
	g = bd
	e = aq
	i = be
	goto a
jn:
	fx = dk & 3
	if 1 < uint32(fx+-1) {
		goto jt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg == ae {
		goto aT
	}
	fy = 1
	mf = base.B2i32(fx == fy)
	if fx != fy {
		fG = fy
		fH = mf
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = gz + fz
ju:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mg == 18 {
		goto jv
	}
	switch mg + -1 {
	case 0:
		goto jw
	case 1:
		goto jx
	default:
	}
	fG = -1
	fH = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = bg + fG
	no = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = no
	if dk&4 == 0 {
		aG = F
		goto j
	}
	if base.F64_eq(nn, float64(0)) != 0 {
		aG = F
		goto j
	}
	if fH == 0 {
		goto jy
	}
	fI = F + -1
	if fI < 0 {
		aG = F
		goto j
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(s+F<<1)+4)))
	if uint32((rk+8192)&65535) < 64512 {
		goto jz
	}
	mo = fI
jA:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<1)+4)))
	if rl&64512 != 55296 {
		goto jB
	}
	mp = mo
jC:
	aG = mp
j:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fJ {
		my = h
		goto jD
	}
	sr = *(*float64)(unsafe.Add(a, _consts[67]))
	ms = h
	dr = base.I32_trunc_sat_f64_u(sr) + h<<3 + -8
jE:
	mt = 2147483647
	if uint32(dr) < uint32(mt) {
		goto jF
	}
	mu = mt
jG:
	mv = t + mu
	fK = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 65535 < ds {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(X+ds<<2))) = fK
aV:
	mx = ms + -1
	if fJ < mx {
		ms = mx
		dr = dr + -8
		goto jE
	}
	my = fJ
jD:
	ro = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = my
	c = aG
	n = no
	k = 1
	f = ro
	g = bd
	e = bf
	i = be
	goto a
jl:
	lY = lW
	goto jm
jq:
	ma = dl
	goto jr
js:
	mc = dm << 2
	if !(131071 < uint32(dm)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mc)+uint32(_consts[70]))) = fw
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D+mc)+uint32(_consts[71]))) = fw
	goto aS
aT:
	if aq != 0 {
		bf = aq
		goto aR
	}
	goto bt
jt:
	if dk != 3 {
		goto jI
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = dP + fL*24
	rp = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if rp == 0 {
		goto jJ
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(bj)))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h <= fM {
		mF = h
		goto jK
	}
	ss = *(*float64)(unsafe.Add(a, _consts[67]))
	mz = h
	dt = base.I32_trunc_sat_f64_u(ss) + h<<3 + -8
jL:
	mA = 2147483647
	if uint32(dt) < uint32(mA) {
		goto jM
	}
	mB = mA
jN:
	mC = t + mB
	fN = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	du = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 65535 < du {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(X+du<<2))) = fN
aW:
	mE = mz + -1
	if fM < mE {
		mz = mE
		dt = dt + -8
		goto jL
	}
	mF = fM
jK:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	d = mF
	c = rr
	n = o
	k = l
	f = rs
	g = rq
	e = aq
	i = fL
	goto a
aX:
	if base.F64_eq(sn, float64(0)) != 0 {
		goto aY
	}
	if bh&64512 != 56320 {
		goto aY
	}
	fG = -1
	fH = mf
	goto aU
jx:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(b7+1))))
	bh = rg
	goto aX
jw:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(b7+1))))
	bh = rf
	goto aX
jv:
	b7 = b7 + 4
	goto ju
aY:
	dn = bg + -1
	if base.F64_eq(nn, float64(0)) != 0 {
		goto jP
	}
	if dn < ae {
		S = dn
		goto i
	}
	fA = s + 2 + bg<<1
	fB = dn
jQ:
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if bh == rh {
		S = fB
		goto i
	}
	fC = fB + -1
	if ae <= fC {
		fA = fA + -2
		fB = fC
		goto jQ
	}
	S = fC
i:
	if S < ae {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	fE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fE {
		d = h
		c = S
		n = o
		k = l
		f = fz
		g = bd
		e = bf
		i = be
		goto a
	}
	sq = *(*float64)(unsafe.Add(a, _consts[67]))
	mi = h
	dp = base.I32_trunc_sat_f64_u(sq) + h<<3 + -8
jR:
	mj = 2147483647
	if uint32(dp) < uint32(mj) {
		goto jS
	}
	mk = mj
jT:
	ml = t + mk
	fF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 65535 < dq {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(X+dq<<2))) = fF
aZ:
	mn = mi + -1
	if fE < mn {
		mi = mn
		dp = dp + -8
		goto jR
	}
	d = fE
	c = S
	n = o
	k = l
	f = fz
	g = bd
	e = bf
	i = be
	goto a
jP:
	if !(uint32(bh) < 256) {
		S = ae + -1
		goto i
	}
	if bg+-4 < ae {
		b8 = dn
		goto a0
	}
	bi = bg
jV:
	ri = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	mh = ri ^ bh*16843009
	if (mh^-1)&(mh+-16843009)&-2139062144 != 0 {
		goto jW
	}
	if ae <= bi+-8 {
		bi = bi + -4
		goto jV
	}
	b8 = bi + -5
a0:
	if b8 < ae {
		S = b8
		goto i
	}
	do = b8
jX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+do))))
	if bh == rj {
		S = do
		goto i
	}
	fD = do + -1
	if ae <= fD {
		do = fD
		goto jX
	}
	S = fD
	goto i
jW:
	b8 = bi + -1
	goto a0
jS:
	mk = dp
	goto jT
jU:
	mm = dq << 2
	if !(131071 < uint32(dq)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mm)+uint32(_consts[70]))) = fF
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D+mm)+uint32(_consts[71]))) = fF
	goto aZ
jy:
	if l2 <= F {
		aG = F
		goto j
	}
	mq = s + F<<1
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(mq+2))))
	mr = 64512
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+4)))
	aG = F + base.B2i32(rm&mr == 55296)&base.B2i32(rn&mr == 56320)
	goto j
jz:
	mo = F
	goto jA
jB:
	mp = F
	goto jC
jF:
	mu = dr
	goto jG
jH:
	mw = ds << 2
	if !(131071 < uint32(ds)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mw)+uint32(_consts[70]))) = fK
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D+mw)+uint32(_consts[71]))) = fK
	goto aV
jI:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if fO < h {
		goto jY
	}
	dx = h
jZ:
	mM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mO = dx + 1
	ru = *(*int32)(unsafe.Add(a, _consts[66]))
	if mO<<3 <= ru {
		goto j0
	}
	mP = b + 208
	fQ = dx << 3
	mQ = fQ + 8
	fR = *(*int32)(unsafe.Add(a, _consts[66]))
	if mQ <= fR {
		goto j1
	}
	if fR != 0 {
		goto j2
	}
	cn = float64(4096)
j3:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a1
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a1
	}
	mR = base.I32_trunc_sat_f64_s(cn)
j4:
	aH = mR
j5:
	if aH < mQ {
		aH = aH << 1
		goto j5
	}
	if uint32(aH) < 8193 {
		goto j6
	}
	rw = Fn2003(m, aH, 0)
	a = m.M
	b9 = rw
J:
	mT = 2147483647
	if uint32(b9) < uint32(mT) {
		goto j7
	}
	fT = mT
j8:
	np = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(np, float64(0)) != 0 {
		goto a2
	}
	if fQ == 0 {
		goto a2
	}
	mU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, mU+fT, mU+base.I32_trunc_sat_f64_u(np), fQ)
a2:
	*(*int64)(unsafe.Add(a, _consts[68])) = 195
	rE = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[66])) = aH
j1:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(mP)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(mP))) = gu
j0:
	su = *(*float64)(unsafe.Add(a, _consts[67]))
	mV = dx<<3 + base.I32_trunc_sat_f64_u(su)
	mW = 2147483647
	if uint32(mV) < uint32(mW) {
		goto j9
	}
	mX = mW
ka:
	mY = t + mX
	*(*int32)(unsafe.Add(a, uint32(mY))) = mM + 131072
	mZ = D + mM<<2
	rF = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = rF
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mN
	rG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = mO
	c = mN
	n = o
	k = l
	f = rG
	g = bd
	e = aq
	i = be
	goto a
jJ:
	rt = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aq != 0 {
		bd = rt
		be = fL
		bf = aq
		goto aR
	}
	dz = -1
	goto w
jM:
	mB = dt
	goto jN
jO:
	mD = du << 2
	if !(131071 < uint32(du)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mD)+uint32(_consts[70]))) = fN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D+mD)+uint32(_consts[71]))) = fN
	goto aW
jY:
	st = *(*float64)(unsafe.Add(a, _consts[67]))
	mG = h
	dv = base.I32_trunc_sat_f64_u(st) + h<<3 + -8
kb:
	mH = 2147483647
	if uint32(dv) < uint32(mH) {
		goto kc
	}
	mI = mH
kd:
	mJ = t + mI
	fP = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 65535 < dw {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(X+dw<<2))) = fP
a3:
	mL = mG + -1
	if fO < mL {
		mG = mL
		dv = dv + -8
		goto kb
	}
	dx = fO
	goto jZ
kc:
	mI = dv
	goto kd
ke:
	mK = dw << 2
	if !(131071 < uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mK)+uint32(_consts[70]))) = fP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D+mK)+uint32(_consts[71]))) = fP
	goto a3
a1:
	rv = Fn1990(m, cn)
	a = m.M
	mR = rv
	goto j4
j2:
	cn = base.F64_convert_i32_s(fR)
	goto j3
j6:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+7)>>3))+uint32(_consts[69]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(mS<<1)+uint32(_consts[2]))))
	fS = mS * 12
	bk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3])))
	rx = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[4])))
	if uint32(rx) <= uint32(bk) {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3]))) = bk + dy
	ry = 0
	rz = *(*int32)(unsafe.Add(a, _consts[5]))
	rA = 254
	*(*uint8)(unsafe.Add(a, uint32(rz+int32(uint32(bk)>>4)))) = uint8(rA)
	if dy == ry {
		b9 = bk
		goto J
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, rC+bk, rB, dy)
	b9 = bk
	goto J
kf:
	rD = Fn2003(m, dy, 0)
	a = m.M
	b9 = rD
	goto J
j7:
	fT = b9
	goto j8
j9:
	mX = mV
	goto ka
}
func Fn1973(m *base.Module) {
	return
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, by, z, c, l, av, e, d, A, aw, bz, bA, ax, bB, ay, R int32
	var bC, bD, bE, r, bF, bG, bH, az, s, bI, bJ, bK, aA, t, bL, bM int32
	var bN, aB, u, bO, bP, bQ, aC, v, bR, bS, bT, aD, w, bU, bV, bW int32
	var aE, aF, g, f, aG, S, bX, T, B, U, V, b, aH, aI, aJ, bY int32
	var n, x, bZ, b0, b1, W, b2, C, X, h, b3, b4, b5, aK, aL, aM int32
	var b6, b7, D, b8, b9, ca, cb, aN, aO, Y, E, cc, cd, ce, o, y int32
	var cf, cg, ch, Z, ci, F, aa, i, cj, ck, cl, aP, aQ, aR, cm, cn int32
	var G, co, cp, cq, cr, j, p, aS, ab, aT, ac, H, I, J, cs, aU int32
	var ct, aV, cu, cv, ad, ae, aW, af, ag, aX, cw, aY, aZ, a0, cx, cy int32
	var ah, a1, a2, q, k, a3, a4, a5, ai, a6, aj, K, L, N, cz, a7 int32
	var cA, a8, cB, cC, ak, al, a9, ba, am, an, bb, cD, bc, cE int32
	var cF, cG float64
	var cH, cI, ao, bd, O, cJ, cK, be, ap, cL, cM, bf, bg, aq, bh, ar int64
	var bi, bj, P, bk, bl, bm, cN, cO, cP, bn, as, cQ, cR, bo, bp, at int64
	var bq, au, br, bs, Q, bt, bu, bv, cS, bw int64
	_, _, _, _, _, _, _ = b0, b8, cb, cg, co, cr, cx
	bx = 0
	by = m.G0
	z = by - 16
	m.G0 = z
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(cF)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(cG)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if e != 0 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
q:
	m.G0 = z + 16
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(av+c)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = 67
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.B2i32(ao == bd) | base.B2i32(O == bd)
	aw = 0
	bz = *(*int32)(unsafe.Add(a, _consts[72]))
	if bz == aw {
		ay = bx
		R = aw
		goto r
	}
	bA = 0
	ax = 8
	bB = *(*int32)(unsafe.Add(a, _consts[73]))
	if bB == c {
		g = ax
		f = bA
		goto a
	}
	ay = 1
	R = ax
r:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[74]))
	if bD == bC {
		r = ay
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[75]))
	if bE == c {
		goto t
	}
	r = R
s:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[76]))
	if bG == bF {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, _consts[77]))
	if bH == c {
		goto v
	}
	s = r
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[78]))
	if bJ == bI {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[79]))
	if bK != c {
		t = s
		goto h
	}
	g = s
	f = 3
a:
	aG = 0
	S = e + d
	bX = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[72])))
	if uint32(bX) < uint32(S) {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	if base.B2i32(ao == 195)&base.B2i32(O == 67) != 0 {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	q = c
y:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = k + q + 4
	if A != 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, a3+d, k+l+4, e)
A:
	bw = 195
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cE+q))) = e + d
	goto q
f:
	if A != 0 {
		goto C
	}
	b = 195
D:
	aH = T<<1 + 16
	aI = aH << (uint(A) % 32)
	aJ = int32(int64(aI) + int64(int32(4)))
	if uint32(aJ) < 8193 {
		goto E
	}
	bY = m.G0
	n = bY - 32
	m.G0 = n
	x = aJ
i:
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bZ != 0 {
		goto F
	}
	Fn2005(m)
	a = m.M
	goto i
t:
	g = R
	f = 1
	goto a
u:
	if r == 8 {
		goto G
	}
	az = r
H:
	s = az
	goto w
v:
	g = r
	f = 2
	goto a
G:
	az = 2
	goto H
h:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[80]))
	if bM == bL {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	if bN != c {
		u = t
		goto j
	}
	g = t
	f = 4
	goto a
x:
	if s == 8 {
		goto J
	}
	aA = s
K:
	t = aA
	goto h
J:
	aA = 3
	goto K
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[82]))
	if bP == bO {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if bQ != c {
		v = u
		goto k
	}
	g = u
	f = 5
	goto a
I:
	if t == 8 {
		goto M
	}
	aB = t
N:
	u = aB
	goto j
M:
	aB = 4
	goto N
k:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[84]))
	if bS == bR {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, _consts[85]))
	if bT != c {
		w = v
		goto l
	}
	g = v
	f = 6
	goto a
L:
	if u == 8 {
		goto P
	}
	aC = u
Q:
	v = aC
	goto k
P:
	aC = 5
	goto Q
l:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[86]))
	if bV == bU {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	if bW != c {
		aF = w
		goto m
	}
	g = w
	f = 7
	goto a
O:
	if v == 8 {
		goto S
	}
	aD = v
T:
	w = aD
	goto l
S:
	aD = 6
	goto T
m:
	T = e + d
	B = aF
	U = 8
	V = 1
	goto f
R:
	if w == 8 {
		goto U
	}
	aE = w
V:
	aF = aE
	goto m
U:
	aE = 7
	goto V
C:
	b = 67
	goto D
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao != 195 {
		goto n
	}
	if O != 67 {
		goto n
	}
	if d == 0 {
		goto b
	}
	aS = d & 3
	if uint32(d) < 4 {
		ae = 0
		goto W
	}
	ab = j
	aT = 0
	ac = c
X:
	H = p + ab
	I = 4
	J = p + ac
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(cs)
	aU = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+aU))) = uint16(ct)
	aV = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J+aU))))
	*(*uint16)(unsafe.Add(a, uint32(H+aV))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(cv)
	ad = aT + I
	if d&-4 != ad {
		ab = ab + aV
		aT = ad
		ac = ac + I
		goto X
	}
	if aS == 0 {
		goto b
	}
	ae = ad
W:
	aW = 4
	af = ae + c + p + aW
	ag = j + ae<<1 + p + aW
	aX = aS
Y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cw)
	aY = aX + -1
	if aY != 0 {
		af = af + 1
		ag = ag + 2
		aX = aY
		goto Y
	}
b:
	if V == 0 {
		a1 = U
		goto Z
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[88]))
	if B == 8 {
		goto aa
	}
	ah = B
ab:
	*(*int32)(unsafe.Add(a, _consts[88])) = ah
	a1 = ah
Z:
	a2 = a1 << 2
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72]))) = aH
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73]))) = j
	q = j
	goto y
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aI)+int64(int32(11))))>>3))+uint32(_consts[69]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[2]))))
	Y = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if uint32(cc) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(b)
	j = E
	goto g
ad:
	j = D
	goto g
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cN = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cN) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[91]))
	cb = Fn1975(m, ca, 33561946, n)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = n + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = h + C
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == 250 {
		goto ag
	}
	aK = b4
ah:
	if uint32(b) < 196 {
		goto ai
	}
	aL = aK
aj:
	if b != 0 {
		goto ak
	}
	aM = -2
al:
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(h)>>4)))) = uint8(aM)
	if b != 0 {
		D = h
		goto c
	}
	if C == 0 {
		D = h
		goto c
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b7+h, b6, C)
	D = h
	goto c
F:
	b0 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[92]))
	cK = *(*int64)(unsafe.Add(a, _consts[93]))
	be = cJ + cK
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	cL = *(*int64)(unsafe.Add(a, _consts[95]))
	if cL < 51 {
		ar = ap
		goto am
	}
	cM = *(*int64)(unsafe.Add(a, _consts[96]))
	bf = cM << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aq = bg
ao:
	if ap < aq {
		goto ap
	}
	bh = ap
aq:
	ar = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	P = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(P) {
		goto at
	}
	bl = bk
au:
	if uint64(P) < uint64(ar) {
		goto av
	}
	bm = ar
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn2024(m, be)
	a = m.M
ax:
	if uint32(x) < 8193 {
		goto ay
	}
	b1 = Fn2025(m, x, b)
	a = m.M
	D = b1
	goto c
an:
	aq = bf
	goto ao
ap:
	bh = aq
	goto aq
ar:
	P = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = P
	goto au
av:
	bm = bl
	goto aw
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[69]))))
	b2 = Fn2023(m, W)
	a = m.M
	if b2 == 0 {
		goto ae
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	X = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(b3) <= uint32(h) {
		x = C
		goto i
	}
	goto af
ag:
	aK = b
	goto ah
ai:
	aL = b
	goto aj
ak:
	aM = aL
	goto al
ac:
	ce = m.G0
	o = ce - 32
	m.G0 = o
	y = aO
o:
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	if cf != 0 {
		goto az
	}
	Fn2005(m)
	a = m.M
	goto o
aA:
	j = G
	goto g
aB:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	cS = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cS) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[91]))
	cr = Fn1975(m, cq, 33561946, o)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = i + F
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == 250 {
		goto aD
	}
	aP = ck
aE:
	if uint32(b) < 196 {
		goto aF
	}
	aQ = aP
aG:
	if b != 0 {
		goto aH
	}
	aR = -2
aI:
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(i)>>4)))) = uint8(aR)
	if b != 0 {
		G = i
		goto d
	}
	if F == 0 {
		G = i
		goto d
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cn+i, cm, F)
	G = i
	goto d
az:
	cg = 0
	cO = *(*int64)(unsafe.Add(a, _consts[92]))
	cP = *(*int64)(unsafe.Add(a, _consts[93]))
	bn = cO + cP
	as = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	cQ = *(*int64)(unsafe.Add(a, _consts[95]))
	if cQ < 51 {
		au = as
		goto aJ
	}
	cR = *(*int64)(unsafe.Add(a, _consts[96]))
	bo = cR << 1
	bp = 134217728
	if bo < bp {
		goto aK
	}
	at = bp
aL:
	if as < at {
		goto aM
	}
	bq = as
aN:
	au = bq
aJ:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bs) < uint64(br) {
		goto aO
	}
	Q = 0
aP:
	bt = 1048576
	if uint64(bt) < uint64(Q) {
		goto aQ
	}
	bu = bt
aR:
	if uint64(Q) < uint64(au) {
		goto aS
	}
	bv = au
aT:
	if bn < bv {
		goto aU
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn2024(m, bn)
	a = m.M
aU:
	if uint32(y) < 8193 {
		goto aV
	}
	ch = Fn2025(m, y, b)
	a = m.M
	G = ch
	goto d
aK:
	at = bo
	goto aL
aM:
	bq = at
	goto aN
aO:
	Q = int64(uint64(br-bs) >> 2)
	goto aP
aQ:
	bu = Q
	goto aR
aS:
	bv = bu
	goto aT
aV:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[69]))))
	ci = Fn2023(m, Z)
	a = m.M
	if ci == 0 {
		goto aB
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[2]))))
	aa = Z * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(cj) <= uint32(i) {
		y = F
		goto o
	}
	goto aC
aD:
	aP = b
	goto aE
aF:
	aQ = b
	goto aG
aH:
	aR = aQ
	goto aI
n:
	aZ = d << (uint(A) % 32)
	if aZ == 0 {
		goto b
	}
	a0 = 4
	base.MemoryCopy(m, p+j+a0, p+c+a0, aZ)
	goto b
aa:
	ah = cy
	goto ab
z:
	if O != 67 {
		goto aW
	}
	a4 = e << 1
	if a4 == 0 {
		goto e
	}
	base.MemoryCopy(m, a3+d<<1, k+l+4, a4)
e:
	bw = 67
	goto B
aW:
	a5 = e & 3
	if uint32(e) < 4 {
		al = 0
		goto aX
	}
	ai = q + d<<1
	a6 = 0
	aj = l
aY:
	K = k + ai
	L = 4
	N = k + aj
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	*(*uint16)(unsafe.Add(a, uint32(K+L))) = uint16(cz)
	a7 = 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+a7))) = uint16(cA)
	a8 = 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N+a7))))
	*(*uint16)(unsafe.Add(a, uint32(K+a8))) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(cC)
	ak = a6 + L
	if e&-4 != ak {
		ai = ai + a8
		a6 = ak
		aj = aj + L
		goto aY
	}
	if a5 == 0 {
		goto e
	}
	al = ak
aX:
	a9 = 1
	ba = 4
	am = q + al<<(uint(a9)%32) + d<<(uint(a9)%32) + k + ba
	an = al + l + k + ba
	bb = a5
aZ:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cD)
	bc = bb + -1
	if bc != 0 {
		am = am + 2
		an = an + 1
		bb = bc
		goto aZ
	}
	goto e
	goto e
}

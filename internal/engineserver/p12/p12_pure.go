package p12

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p11"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dm, b, dn, do, r, aJ, aK, L, s, dp, dq, dr, ds, e, dt, t int32
	var aL, aM, du, aN, dv, aO, aP, dw, d, dx, aQ, dy, aR, aS, dz, dA int32
	var dB, aT, dC, aU, aV, dD, dE, dF, aW, aX, dG, dH, dI, aY, dJ, dK int32
	var dL, dM, dN, dO, dP, N, dQ, dR, dS, u, dT, o, l, dU, i, aZ int32
	var a0, dV, v, O, dW, dX, dY, w, dZ, d0, d1, d2, d3, a1, d4, P int32
	var d5, d6, d7, x, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var a2, ek, el, em, a3, en, Q, eo, ep, eq, y, er, es, et, eu, ev int32
	var a4, ew, ex, ey, ez, eA, a5, R, eB, eC, eD, z, eE, eF, eG, eH int32
	var eI, eJ, a6, eK, a7, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, S int32
	var eV, eW, eX, A, p, n, eY, j, a8, a9, eZ, B, e0, e1, e2, e3 int32
	var e4, e5, ba, bb, e6, bc, e7, e8, e9, fa, fb, fc, fd, bd, fe, ff int32
	var fg, T, U, V, fh, fi, fj, fk, fl, fm, fn, fo, fp, W, fq, fr int32
	var fs, C, ft, fu, fv, fw, be, bf, bg, X, D, fx, fy, fz, q, E int32
	var bh, fA, bi, fB, Y, bj, bk, fC, fD, bl, fE, fF, fG, fH, fI, fJ int32
	var fK, bm, fL, fM, fN, Z, fO, fP, fQ, F, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, bn, f0, bo, f1, f2, f3, f4, bp, f5, f6, f7, aa, f8 int32
	var f9, ga, G, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, bq, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, br, gy, ab, gz, gA, gB int32
	var H, gC, gD, gE int32
	var c, bs, bt, gF, gG, bu, gH, gI, gJ, gK, bv, bw, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, gT, gU, ac, bx, by, gV, gW, bz, gX, gY, gZ, bA int64
	var bB, g0, g1, bC, g2, g3, ad, bD, bE, g4, g5, ae, g6, g7, bF, g8 int64
	var bG, bH, g9, ha, bI, hb, hc, hd, he, hf, bJ, hg, hh, af, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, ag, hw, hx, hy int64
	var ah, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, f, bK, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, bL, ia, ib, ic, ai, id, ie, ig int64
	var aj, ih, ii, ij, ik, il, im, in, bM, io, ip, iq, ir, is, it, iu int64
	var iv, iw, bN, ix, iy, iz, bO, iA, iB, iC, iD, iE, ak, iF, iG, iH int64
	var al, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, bP, g, bQ, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, bR, jd, je, jf, jg, jh, ji, bS, jj, jk, jl, jm, jn int64
	var jo, jp, jq, bT, jr, js, jt, ju, jv, bU, bV, jw, jx, bW, jy, bX int64
	var jz, jA, am, bY, bZ, jB, jC, b0, jD, jE, jF, jG, jH, jI, jJ, jK int64
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, an, jY, b1 int64
	var jZ, j0, j1, j2, j3, b2, b3, j4, j5, j6, j7, j8, j9, k, ka, kb int64
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr int64
	var b4, ks, kt, b5, ku, kv, kw, kx, ky, kz, b6, b7, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, kJ, I, b8, kK, kL, ao, kM, kN, b9, kO, ca int64
	var cb, ap, aq, kP, kQ, kR, kS, kT, kU, cc, cd, ce, cf, cg, J, ch int64
	var ci, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, cj, le, lf, lg, lh, li, lj, ck, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ar, cl, ls, lt, cm, lu, lv, lw, lx, ly, lz, cn int64
	var lA, lB, lC, lD, lE, lF, as, lG, lH, lI, at, lJ, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, lT, lU, K, co, cp, lV, lW, lX, lY, lZ, cq int64
	var cr, l8, l9, au, cs, ma, mb, ct, mc, md, me, mf, mg, mh, cu, mi int64
	var mj, mk, ml, mm, mn, av, mo, mp, mq, aw, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, cv, mD, mE, mF, mG, mH, mI, cw, mJ, mK int64
	var mL, mM, mN, mO, mP, mQ, mR, cx, mS, mT, mU, mV, cy, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, ax, m8, m9, na, ay, nb, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, cz int64
	var nl, nm, cA, cB, nn, no, np, nq, cC, cD, cE, cF, az, nr, ns, nt float64
	var nu, nv, cG, cH, cI, cJ, aA, nw, nx, cK, cL, cM, cN, aB, ny, nz float64
	var cO, cP, cQ, cR, aC, nA, nB, nC, nD, cS, cT, cU, cV, aD, nE, nF float64
	var nG, cW, cX, cY, cZ, aE, nH, nI, nJ, nK, nL, nM, c0, c1, c2, c3 float64
	var aF, nN, h, nO, nP, c4, nQ, c5, nR, c6, c7, c8, c9, da, aG, nS float64
	var nT, db, nU, dc, nV, dd, de, df, dg, dh, aH, nW, nX, nY, nZ, di float64
	var dj, dk, dl, aI float64
	dm = m.G0
	b = dm - 7344
	m.G0 = b
	if 33030144 <= uint32(b+3200) {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(dn-(b+3200)) < 131073 {
		goto E
	}
	Fn390(m, b+3200)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
E:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	L = aJ * 12
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(dp) <= uint32(s) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = s + aK
	dq = *(*int32)(unsafe.Add(a, _consts[5]))
	dr = 37
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(s)>>4)))) = uint8(dr)
	e = s
Y:
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dt+e))) = l2
	t = e + 32
	aL = 0
Z:
	aM = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = du + t
	*(*uint8)(unsafe.Add(a, uint32(aN+-16))) = uint8(aM)
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(aN+-24))) = bs
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = dv + t
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(aO+-8))) = bs
	aP = aL + 2
	if 2 != aP {
		t = t + 32
		aL = aP
		goto Z
	}
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dw+e)+4)) = 2
	d = r + e
	nl = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = nl
	bt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bt)
	if uint32(base.I32_wrap_i64(bt)) < 3 {
		goto i
	}
	dx = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aQ == dx {
		goto i
	}
	if uint32(e) < uint32(aQ) {
		goto aa
	}
	dy = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = int32(uint32(e) >> 5)
	aS = dy + aR&134217472 + aR&224
	gF = *(*int64)(unsafe.Add(a, uint32(aS)))
	gG = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if gF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(gG^-1) == 0 {
		goto i
	}
aa:
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(e)>>9)))) = uint8(dA)
i:
	nm = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = nm
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(bu)
	if uint32(base.I32_wrap_i64(bu)) < 3 {
		goto j
	}
	dB = 0
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT == dB {
		goto j
	}
	if uint32(e) < uint32(aT) {
		goto ab
	}
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = int32(uint32(e) >> 5)
	aV = dC + aU&134217472 + aU&224
	gH = *(*int64)(unsafe.Add(a, uint32(aV)))
	gI = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	if gH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(gI^-1) == 0 {
		goto j
	}
ab:
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(e)>>9)))) = uint8(dE)
j:
	gJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gK
	Fn1867(m, b+3184, b+2672, 93784, 1219728)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l5)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bw != 1 {
		goto ac
	}
	if bv != 1 {
		goto f
	}
	if base.F64_ne(cA, cB) != 0 {
		goto f
	}
d:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gn == 0 {
		goto ad
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mV
g:
	m.G0 = b + 7344
	return
a:
	return
X:
	ds = Fn1760(m, aK, 37)
	a = m.M
	e = ds
	goto Y
F:
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gE == 0 {
		goto ae
	}
	nj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nk
	goto g
b:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ni
	goto F
k:
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	mW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m1
	Fn209(m, b+5296, gv, b+112, b+96, b+80)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m3
	Fn1867(m, b+3072, b+64, 68192, 1221312)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	nY = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	br = base.B2i32(m4 != 1) | base.F64_ne(nY, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(br)
	if br != 1 {
		goto af
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m6
	Fn1867(m, b+3040, b+48, 68192, 1221384)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(base.B2i32(m7 != 1) | base.F64_ne(nZ, float64(13)))
af:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ax
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = m8
	if 1 < uint64(ax+-1) {
		goto ag
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto G
	}
	goto b
ah:
	Fn1758(m, 42, 67216)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn1758(m, 42, 67216)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn1758(m, 42, 68032)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn1758(m, 42, 67216)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1758(m, 42, 67216)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn1758(m, 42, 67216)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gQ
	Fn1867(m, b+3152, b+2624, 83856, 1219800)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gU
	Fn1867(m, b+5296, b+2608, 83880, 1219872)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ac
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aY = base.I32_trunc_sat_f64_u(nn)
	by = ac & 4294967295
	if by != 7 {
		goto am
	}
	if aY == 0 {
		goto an
	}
am:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gW
	Fn1867(m, b+5296, b+2592, 68192, 1219944)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bz
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gX
	if bz != 1 {
		goto d
	}
	no = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_ne(no, float64(3)) != 0 {
		goto d
	}
an:
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gZ
	Fn1867(m, b+5296, b+2576, 94112, 1220016)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bB
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bB
	Fn193(m, b+3120, dL, b+2560)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	g0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g1
	Fn23(m, b+3104, dN, b+2544)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3176)))
	if bC != 7 {
		goto I
	}
	np = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(np) != 0 {
		goto I
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g3
	Fn1867(m, b+5296, b+1408, 93984, 1220088)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bD
	if base.I32_wrap_i64(ad) != 7 {
		goto J
	}
	nq = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(nq) != 0 {
		goto J
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(bE+-1) {
		goto ao
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		goto l
	}
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(bJ+-1) {
		goto ap
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto K
	}
	goto k
ac:
	aW = base.I32_wrap_i64(bv)
	aX = base.I32_wrap_i64(bw)
	if aX&-129 != 67 {
		goto aq
	}
	if aW&-129 == 67 {
		goto ar
	}
aq:
	if aX != aW {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cA) != base.I32_trunc_sat_f64_u(cB) {
		goto f
	}
	goto d
ar:
	gL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gO
	dG = Fn1850(m, b+2656, b+2640)
	a = m.M
	if dG != 0 {
		goto d
	}
	goto f
c:
	l8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l9
	Fn1867(m, b+5296, b+864, 83040, 1226496)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = au
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cs
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l5))) = cs
	if base.I32_wrap_i64(au) == 7 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4607182418800017408
at:
	ma = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mb
	Fn1867(m, b+5296, b+848, 83048, 1226568)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ct
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mc
	if base.I32_wrap_i64(ct) != 1 {
		goto au
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = me
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(nU, float64(-1))
	mh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mh
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cu
	if base.I32_wrap_i64(cu) == 0 {
		goto ai
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ml
	Fn529(m, b+5296, b+816, 83048, b+800, 1226640, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	dc = float64(0)
	nV = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_eq(nV, dc) != 0 {
		goto aw
	}
	dd = dc
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dd
ay:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = av
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mo
	if 1 < uint64(av+-1) {
		goto az
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto L
	}
n:
	mB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mC
	Fn1867(m, b+5296, b+688, 83192, 1226712)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cv
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mD
	if base.I32_wrap_i64(cv) != 1 {
		goto aA
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mF
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(nW, float64(-1))
	mI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mI
	cw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cw
	if base.I32_wrap_i64(cw) == 0 {
		goto ah
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mM
	Fn529(m, b+5296, b+656, 83192, b+640, 1226784, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mQ
	Fn1867(m, b+5296, b+624, 83192, 1226856)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mR
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	nX = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	bq = base.B2i32(cx == 1) & base.F64_eq(nX, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(bq)
	if bq != 1 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	mS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mT
	Fn282(m, b+5296, gl, b+608)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto d
e:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ld
	Fn1867(m, b+5296, b+1728, 83048, 1225992)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cj
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = le
	if base.I32_wrap_i64(cj) != 1 {
		goto aC
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lg
aD:
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_add(nO, float64(-1))
	if base.I32_wrap_i64(ck) == 0 {
		goto ak
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ln
	Fn529(m, b+5296, b+1696, 83048, b+1680, 1226064, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lr
	Fn1867(m, b+5296, b+1664, 83040, 1226136)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ar
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cl
	if base.I32_wrap_i64(ar) == 7 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4607182418800017408
aF:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lt
	Fn1867(m, b+5296, b+1648, 83048, 1226208)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cm
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lu
	if base.I32_wrap_i64(cm) != 1 {
		goto aG
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lw
aH:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lz
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_add(nQ, float64(-1))
	if base.I32_wrap_i64(cn) == 0 {
		goto aj
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lD
	Fn529(m, b+5296, b+1616, 83048, b+1600, 1226280, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	c5 = float64(0)
	nR = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_eq(nR, c5) != 0 {
		goto aI
	}
	c6 = c5
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = c6
aK:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = as
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lG
	if 1 < uint64(as+-1) {
		goto aL
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto M
	}
o:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lU
	Fn1867(m, b+5296, b+1488, 83824, 1226352)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = K
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = co
	if K == 0 {
		goto H
	}
	if K != 7 {
		goto aM
	}
	nS = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(nS) == 0 {
		goto H
	}
aM:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[12]))
	bn = Fn1738(m, fY, 6)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = bn + f0
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ + 284
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(bn)
	cp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cp
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lX
	Fn1183(m, b+5296, b+1472, b+1456)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lZ
	Fn1867(m, b+5296, b+1440, 83824, 1226424)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cq
	Fn1181(m, b+5296, b+1424)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto c
h:
	if bC == 0 {
		goto al
	}
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b4
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kt
	b5 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b4
	Fn529(m, b+3088, b+2096, 68192, b+2080, 1225632, 1)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	ku = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kz
	Fn209(m, b+5296, fl, b+2064, b+2048, b+2032)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b7
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b6
	Fn529(m, b+5296, b+2016, 84080, b+2000, 1225704, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kH
	Fn352(m, b+5296, b+1984, b+1968)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kJ
	Fn1867(m, b+5296, b+1952, 82856, 1225776)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = I
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = I
	if 1 < uint64(I+-1) {
		goto aN
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto N
	}
	goto e
O:
	Fn1758(m, 42, 68032)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn1758(m, 42, 67216)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn1758(m, 42, 67216)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ju = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jv
	Fn1867(m, b+5296, b+2528, 83216, 1225272)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bU
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jx
	Fn1867(m, b+5296, b+2512, 68192, 1225344)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bW
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jy
	if bW != 1 {
		goto aQ
	}
	nG = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(nG, float64(4)) != 0 {
		goto e
	}
aQ:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(bX+-1) {
		goto aR
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) != 1 {
		goto p
	}
	goto h
J:
	h7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h8
	Fn1867(m, b+5296, b+1392, 68192, 1224480)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = h9
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	a3 = base.B2i32(bL != 1) | base.F64_ne(ny, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(a3)
	if a3 != 1 {
		goto aS
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ib
	Fn1867(m, b+3072, b+1376, 68192, 1224552)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.B2i32(ic != 1) | base.F64_ne(nz, float64(13)))
aS:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ai
	id = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = id
	if 1 < uint64(ai+-1) {
		goto aT
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto P
	}
	goto c
aU:
	hF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hG
	Fn1867(m, b+3088, b+528, 83216, 1221456)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	hH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hM
	Fn209(m, b+5296, eb, b+512, b+496, b+480)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	hN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hS = *(*int64)(unsafe.Add(a, uint32(l5)))
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hR
	Fn107(m, b+5296, ed, b+464, b+448, b+432, b+416)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hY
	Fn1867(m, b+3056, b+400, 83040, 1224408)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[12]))
	ei = Fn1738(m, eg, 6)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = ei + ej
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a2))) = eh + 289
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	h1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h6
	Fn28(m, b+3152, b+384, ek, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto F
l:
	g6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g7
	Fn1867(m, b+5296, b+576, 83216, 1220160)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bF
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g8
	if base.I32_wrap_i64(bF) != 7 {
		goto aV
	}
	nr = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.I32_trunc_sat_f64_u(nr) == 0 {
		goto m
	}
aV:
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bG
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ha
	o = b + 560
	l = b + 544
	dU = m.G0
	i = dU - 32
	m.G0 = i
	bI = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if bI != 1 {
		goto aW
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ns = *(*float64)(unsafe.Add(a, uint32(o)))
	nt = *(*float64)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(hb == 1) & base.F64_eq(ns, nt)
q:
	m.G0 = i + 32
	if v == 0 {
		goto aU
	}
	goto m
ao:
	if bE == 0 {
		goto l
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g5
	N = b + 592
	ae = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ae != 1 {
		goto aX
	}
	cE = *(*float64)(unsafe.Add(a, uint32(N)))
	cF = float64(0)
	u = base.F64_gt(cE, cF) | base.F64_lt(cE, cF)
r:
	if u != 0 {
		goto m
	}
	goto l
aX:
	az = *(*float64)(unsafe.Add(a, uint32(N)))
	if ae&-129 == 67 {
		dQ = 0
		dR = *(*int32)(unsafe.Add(a, _consts[0]))
		dS = *(*int32)(unsafe.Add(a, uint32(dR+base.I32_trunc_sat_f64_u(az))))
		u = base.B2i32(dS != dQ)
		goto r
	}
	if ae == 4 {
		u = base.F64_ne(az, float64(0))
		goto r
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto r
aW:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = base.I32_wrap_i64(bI)
	if a0&-129 != 67 {
		goto aY
	}
	if aZ&-129 == 67 {
		hc = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(i))) = he
		hf = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = hf
		dV = Fn1850(m, i+16, i)
		a = m.M
		v = dV
		goto q
	}
aY:
	if a0 != aZ {
		v = 0
		goto q
	}
	nu = *(*float64)(unsafe.Add(a, uint32(o)))
	nv = *(*float64)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(base.I32_trunc_sat_f64_u(nu) == base.I32_trunc_sat_f64_u(nv))
	goto q
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	hi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hj
	Fn231(m, l5, dZ, b+256)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	hk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hp
	Fn209(m, b+5296, d1, b+240, b+224, b+208)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hr
	Fn1867(m, b+3072, b+192, 68192, 1220448)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	a1 = base.B2i32(hs != 1) | base.F64_ne(nw, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(a1)
	if a1 != 1 {
		goto aZ
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hu
	Fn1867(m, b+3040, b+176, 68192, 1220520)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(base.B2i32(hv != 1) | base.F64_ne(nx, float64(13)))
aZ:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ag
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hw
	if 1 < uint64(ag+-1) {
		goto a0
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto Q
	}
	goto b
ap:
	if bJ == 0 {
		goto k
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hh
	O = b + 272
	af = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if af != 1 {
		goto a1
	}
	cI = *(*float64)(unsafe.Add(a, uint32(O)))
	cJ = float64(0)
	w = base.F64_gt(cI, cJ) | base.F64_lt(cI, cJ)
s:
	if w == 0 {
		goto k
	}
	goto K
a1:
	aA = *(*float64)(unsafe.Add(a, uint32(O)))
	if af&-129 == 67 {
		dW = 0
		dX = *(*int32)(unsafe.Add(a, _consts[0]))
		dY = *(*int32)(unsafe.Add(a, uint32(dX+base.I32_trunc_sat_f64_u(aA))))
		w = base.B2i32(dY != dW)
		goto s
	}
	if af == 4 {
		w = base.F64_ne(aA, float64(0))
		goto s
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto s
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	hz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hC
	Fn247(m, b+5296, d8, b+144, b+128)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hE
	goto b
a0:
	if ag == 0 {
		goto b
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	P = b + 160
	ah = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ah != 1 {
		goto a2
	}
	cM = *(*float64)(unsafe.Add(a, uint32(P)))
	cN = float64(0)
	x = base.F64_gt(cM, cN) | base.F64_lt(cM, cN)
t:
	if x == 0 {
		goto b
	}
	goto Q
a2:
	aB = *(*float64)(unsafe.Add(a, uint32(P)))
	if ah&-129 == 67 {
		d5 = 0
		d6 = *(*int32)(unsafe.Add(a, _consts[0]))
		d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(aB))))
		x = base.B2i32(d7 != d5)
		goto t
	}
	if ah == 4 {
		x = base.F64_ne(aB, float64(0))
		goto t
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto t
P:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ii
	Fn1867(m, b+3056, b+1344, 83048, 1224624)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if es != 1 {
		goto a3
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ik
a4:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = in
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	nA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_add(nA, float64(-1))
	if base.I32_wrap_i64(bM) == 0 {
		goto aP
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ir
	Fn529(m, b+2992, b+1312, 83048, b+1296, 1224696, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = it
	Fn1867(m, b+3040, b+1280, 83048, 1224768)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	a4 = base.B2i32(iu == 1) & base.F64_eq(nB, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(a4)
	if a4 != 1 {
		goto a5
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iw
	Fn1867(m, b+5296, b+1264, 94304, 1224840)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bN
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ix
	if base.I32_wrap_i64(bN) != 72 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	nC = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ex = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(nC))))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(ex)
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 0
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bO
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if iA != bO {
		goto a8
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	a5 = base.F64_gt(nD, float64(0))
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(a5)
a5:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ak
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = iF
	if 1 < uint64(ak+-1) {
		goto ba
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto R
	}
u:
	jb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jc
	Fn1867(m, b+5296, b+960, 82296, 1225056)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bR
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jd
	if base.I32_wrap_i64(bR) != 1 {
		goto bb
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jf
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_add(nE, float64(-1))
	ji = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ji
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bS
	if base.I32_wrap_i64(bS) == 0 {
		goto aO
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jm
	Fn529(m, b+5296, b+928, 82296, b+912, 1225128, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jq
	Fn1867(m, b+5296, b+896, 82296, 1225200)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bT
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jr
	if bT != 1 {
		goto c
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.F64_ne(nF, float64(0)) != 0 {
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	js = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jt
	Fn29(m, b+2944, eR, b+880)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto c
aT:
	if ai == 0 {
		goto c
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ig
	Q = b + 1360
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if aj != 1 {
		goto bd
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(Q)))
	cR = float64(0)
	y = base.F64_gt(cQ, cR) | base.F64_lt(cQ, cR)
v:
	if y == 0 {
		goto c
	}
	goto P
bd:
	aC = *(*float64)(unsafe.Add(a, uint32(Q)))
	if aj&-129 == 67 {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[0]))
		eq = *(*int32)(unsafe.Add(a, uint32(ep+base.I32_trunc_sat_f64_u(aC))))
		y = base.B2i32(eq != eo)
		goto v
	}
	if aj == 4 {
		y = base.F64_ne(aC, float64(0))
		goto v
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto v
a3:
	il = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = im
	Fn477(m, b+5296, b+1328)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto a4
a6:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iz
	Fn1167(m, b+2976, b+1248)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto a7
a8:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iE
	ez = Fn1862(m, b+1232, b+1216)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	a5 = base.B2i32(ez == -1)
	goto a9
R:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	iI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l7)))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iL
	Fn209(m, b+5296, eE, b+1184, b+1168, b+1152)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iT
	Fn1867(m, b+2960, b+1136, 94304, 1224912)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iX
	Fn1867(m, b+2928, b+1120, 94056, 1224984)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = Fn1738(m, eI, 6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = a6 + eK
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a7))) = eJ + 279
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(a6)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g
	bQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	iZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i8
	Fn242(m, b+5296, b+1104, eL, b+1088, b+1072, b+1056, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ja
	goto u
ba:
	if ak == 0 {
		goto u
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iH
	R = b + 1200
	al = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if al != 1 {
		goto be
	}
	cU = *(*float64)(unsafe.Add(a, uint32(R)))
	cV = float64(0)
	z = base.F64_gt(cU, cV) | base.F64_lt(cU, cV)
w:
	if z == 0 {
		goto u
	}
	goto R
be:
	aD = *(*float64)(unsafe.Add(a, uint32(R)))
	if al&-129 == 67 {
		eB = 0
		eC = *(*int32)(unsafe.Add(a, _consts[0]))
		eD = *(*int32)(unsafe.Add(a, uint32(eC+base.I32_trunc_sat_f64_u(aD))))
		z = base.B2i32(eD != eB)
		goto w
	}
	if al == 4 {
		z = base.F64_ne(aD, float64(0))
		goto w
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto w
bb:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jh
	Fn477(m, b+5296, b+944)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bc
p:
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jC
	p = b + 2480
	n = b + 2464
	eY = m.G0
	j = eY - 32
	m.G0 = j
	b0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if b0 != 1 {
		goto bf
	}
	jD = *(*int64)(unsafe.Add(a, uint32(n)+8))
	nH = *(*float64)(unsafe.Add(a, uint32(p)))
	nI = *(*float64)(unsafe.Add(a, uint32(n)))
	B = base.B2i32(jD == 1) & base.F64_eq(nH, nI)
x:
	m.G0 = j + 32
	if B != 0 {
		goto h
	}
	if by != 7 {
		goto bg
	}
	if aY == 0 {
		goto h
	}
bg:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	jI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jN
	Fn209(m, b+5296, e0, b+2448, b+2432, b+2416)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	jO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(l5)))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jS
	Fn107(m, b+5296, e2, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jX
	Fn1867(m, b+3088, b+2336, 83824, 1225416)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = an
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jY
	if an == 0 {
		goto O
	}
	if an != 7 {
		goto bh
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(nL) == 0 {
		goto O
	}
bh:
	e5 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	bb = Fn1738(m, e5, 6)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = bb + e6
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bc))) = ba + 283
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(bb)
	b1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b1
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j1
	Fn1183(m, b+5296, b+2320, b+2304)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j3
	Fn1867(m, b+5296, b+2288, 83824, 1225488)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b2
	Fn1181(m, b+5296, b+2272)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j7
	Fn1867(m, b+5296, b+2256, 83040, 1225560)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j9
	fb = 0
	fc = Fn1738(m, fb, 6)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = fc + fd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bd))) = ba + 289
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = k
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k
	kc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kj
	Fn28(m, b+2976, b+2240, fe, b+2224, b+2208, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg == 0 {
		goto bi
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kn
	T = b + 2128
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U < 6 {
		goto S
	}
	if U&2147483519 == 67 {
		goto S
	}
	nM = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(nM) != 0) != 0 {
		V = T
		goto bj
	}
S:
	V = b + 2112
bj:
	ko = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kp
	goto g
aR:
	if bX == 0 {
		goto p
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jA
	S = b + 2496
	am = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if am != 1 {
		goto bk
	}
	cY = *(*float64)(unsafe.Add(a, uint32(S)))
	cZ = float64(0)
	A = base.F64_gt(cY, cZ) | base.F64_lt(cY, cZ)
y:
	if A != 0 {
		goto h
	}
	goto p
bk:
	aE = *(*float64)(unsafe.Add(a, uint32(S)))
	if am&-129 == 67 {
		eV = 0
		eW = *(*int32)(unsafe.Add(a, _consts[0]))
		eX = *(*int32)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(aE))))
		A = base.B2i32(eX != eV)
		goto y
	}
	if am == 4 {
		A = base.F64_ne(aE, float64(0))
		goto y
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto y
bf:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = base.I32_wrap_i64(b0)
	if a9&-129 != 67 {
		goto bl
	}
	if a8&-129 == 67 {
		jE = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = jE
		jF = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = jF
		jG = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(j))) = jG
		jH = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = jH
		eZ = Fn1850(m, j+16, j)
		a = m.M
		B = eZ
		goto x
	}
bl:
	if a9 != a8 {
		B = 0
		goto x
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(p)))
	nK = *(*float64)(unsafe.Add(a, uint32(n)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(nJ) == base.I32_trunc_sat_f64_u(nK))
	goto x
bi:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kr
	goto g
N:
	kM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kN
	Fn1867(m, b+5296, b+1920, 84304, 1225848)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b9
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kO
	if base.I32_wrap_i64(b9) != 72 {
		goto bm
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	fu = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(nN))+12))
	if fu == 0 {
		goto bn
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ca
	Fn1867(m, b+5296, b+1840, 68168, 1225920)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ap
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kS
	Fn1159(m, b+3008, b+1824, b+1808, b+1792)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
bo:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = k1
	goto e
aN:
	if I == 0 {
		goto e
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kL
	W = b + 1936
	ao = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if ao != 1 {
		goto bp
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(W)))
	c3 = float64(0)
	C = base.F64_gt(c2, c3) | base.F64_lt(c2, c3)
z:
	if C == 0 {
		goto e
	}
	goto N
bp:
	aF = *(*float64)(unsafe.Add(a, uint32(W)))
	if ao&-129 == 67 {
		fq = 0
		fr = *(*int32)(unsafe.Add(a, _consts[0]))
		fs = *(*int32)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(aF))))
		C = base.B2i32(fs != fq)
		goto z
	}
	if ao == 4 {
		C = base.F64_ne(aF, float64(0))
		goto z
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto z
bm:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k3
	Fn1867(m, b+2880, b+1904, 68168, 1282656)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k9
	Fn1159(m, b+5296, b+1888, b+1872, b+1856)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = lb
	goto e
bn:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	X = be * 12
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	fx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(fx) <= uint32(D) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = D + bg
	fy = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(D)>>4)))) = uint8(bf)
	q = D
br:
	E = r + q
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kU
	bh = b + 1776
	h = *(*float64)(unsafe.Add(a, uint32(bh)))
	cc = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto A
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bs
	}
	ce = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ce) {
		goto bt
	}
	cf = ce
bu:
	J = cf
T:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = fD + q
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if J == 0 {
		goto bv
	}
	ch = J
bw:
	*(*int64)(unsafe.Add(a, uint32(bl+fC)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(q)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ci
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kX
	Fn804(m, b+5296, b+1760, b+1744)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kZ
	goto bo
bq:
	fz = Fn1760(m, bg, bf)
	a = m.M
	q = fz
	goto br
A:
	J = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto T
bs:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto A
	}
bx:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
by:
	J = base.I64_extend_i32_u(bk) | -2212217395085312
	goto T
bt:
	cf = 9221120237041090560
	goto bu
U:
	fA = 0
	bi = Fn1738(m, fA, 4)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bi + fB
	cg = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(h, float64(0))
	if uint64(cg) < 4294967296 {
		goto bz
	}
	bj = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bj
	bk = bi
	goto by
bz:
	bj = 1
	goto bA
bv:
	ch = -2243003720663040
	goto bw
aC:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = li
	Fn477(m, b+5296, b+1712)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	bm = base.I32_trunc_sat_f64_u(nP)
	if bm != 0 {
		goto bB
	}
	c4 = float64(0)
bC:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = c4
	if bm == 0 {
		goto aK
	}
	goto aF
bB:
	c4 = float64(1)
	goto bC
aG:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ly
	Fn477(m, b+5296, b+1632)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto aH
aI:
	c6 = float64(1)
	goto aJ
M:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5296) {
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fS-(b+5296)) < 131073 {
		goto V
	}
	Fn390(m, b+5296)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
V:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lK
	Fn1867(m, b+5280, b+1568, 4208, 1110720)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lM
	Fn1867(m, b+5264, b+1552, 83104, 1110792)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lS
	Fn58(m, b+5248, fR, b+1536, b+1520, b+1504)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto o
aL:
	if as == 0 {
		goto o
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lI
	Z = b + 1584
	at = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if at != 1 {
		goto bD
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(Z)))
	da = float64(0)
	F = base.F64_gt(c9, da) | base.F64_lt(c9, da)
B:
	if F == 0 {
		goto o
	}
	goto M
bD:
	aG = *(*float64)(unsafe.Add(a, uint32(Z)))
	if at&-129 == 67 {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[0]))
		fQ = *(*int32)(unsafe.Add(a, uint32(fP+base.I32_trunc_sat_f64_u(aG))))
		F = base.B2i32(fQ != fO)
		goto B
	}
	if at == 4 {
		F = base.F64_ne(aG, float64(0))
		goto B
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0)
	goto B
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	nT = *(*float64)(unsafe.Add(a, uint32(l5)))
	bp = base.I32_trunc_sat_f64_u(nT)
	if bp != 0 {
		goto bE
	}
	db = float64(0)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = db
	if bp == 0 {
		goto ay
	}
	goto at
bE:
	db = float64(1)
	goto bF
au:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mg
	Fn477(m, b+5296, b+832)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto av
aw:
	dd = float64(1)
	goto ax
L:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5296) {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(gc-(b+5296)) < 131073 {
		goto W
	}
	Fn390(m, b+5296)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
W:
	mr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ms
	Fn1867(m, b+5280, b+768, 4208, 1110720)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mu
	Fn1867(m, b+5264, b+752, 83104, 1110792)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mA
	Fn58(m, b+5248, gb, b+736, b+720, b+704)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto n
az:
	if av == 0 {
		goto n
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mq
	aa = b + 784
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if aw != 1 {
		goto bG
	}
	dg = *(*float64)(unsafe.Add(a, uint32(aa)))
	dh = float64(0)
	G = base.F64_gt(dg, dh) | base.F64_lt(dg, dh)
C:
	if G == 0 {
		goto n
	}
	goto L
bG:
	aH = *(*float64)(unsafe.Add(a, uint32(aa)))
	if aw&-129 == 67 {
		f8 = 0
		f9 = *(*int32)(unsafe.Add(a, _consts[0]))
		ga = *(*int32)(unsafe.Add(a, uint32(f9+base.I32_trunc_sat_f64_u(aH))))
		G = base.B2i32(ga != f8)
		goto C
	}
	if aw == 4 {
		G = base.F64_ne(aH, float64(0))
		goto C
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto C
aA:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mH
	Fn477(m, b+5296, b+672)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto aB
ad:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto g
G:
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	nb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ne
	Fn247(m, b+5296, gC, b+16, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ng
	goto b
ag:
	if ax == 0 {
		goto b
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = na
	ab = b + 32
	ay = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if ay != 1 {
		goto bH
	}
	dk = *(*float64)(unsafe.Add(a, uint32(ab)))
	dl = float64(0)
	H = base.F64_gt(dk, dl) | base.F64_lt(dk, dl)
D:
	if H == 0 {
		goto b
	}
	goto G
bH:
	aI = *(*float64)(unsafe.Add(a, uint32(ab)))
	if ay&-129 == 67 {
		gz = 0
		gA = *(*int32)(unsafe.Add(a, _consts[0]))
		gB = *(*int32)(unsafe.Add(a, uint32(gA+base.I32_trunc_sat_f64_u(aI))))
		H = base.B2i32(gB != gz)
		goto D
	}
	if ay == 4 {
		H = base.F64_ne(aI, float64(0))
		goto D
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto D
ae:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto g
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, I, J, z, p, bp, bq, br, bs, l, bt, K, q, L, bu, bv int32
	var bw, bx, N, O, A, r, by, bz, bA, bB, f, P, bC, s, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, Q, bN, bO, bP, bQ, B, bR, bS int32
	var bT, bU, R, S, T, C, t, bV, bW, bX, n, u, U, bY, V, bZ int32
	var D, W, X, b0, b1, Y, b2, b3, b4, b5, Z, aa, ab, E, v, b6 int32
	var b7, b8, o, w, ac, b9, ad, ca, F, ae, af, cb, cc, ag, cd, ce int32
	var cf int32
	var c, ah, ai, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aj, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, G, ak, cB, cC, H, al, cD int64
	var cE, am, an, cF, cG, ao, ap, cH, cI, aq, ar, cJ, cK, cL, cM, as int64
	var at, cN, cO, cP, cQ, cR, cS, au, av, cT, cU, cV, cW, aw, ax, cX int64
	var cY, ay, az, cZ, c0, c1, c2, aA, aB, c3, c4, c5, c6, i, c7, c8 int64
	var c9, da, db, dc, dd, de, aC, aD, df, dg, dh, di, dj, dk, dl, dm int64
	var aE, aF, aG, aH, dn, do, dp, dq, aI, aJ, aK, aL, aM, aN, aO, x int64
	var aP, j, aQ, aR, aS, dr, aT, aU, d, ds, dt, aV, aW, aX, aY, aZ int64
	var a0, a1, y, a2, k, a3, a4, a5, du, a6, a7, e, dv, dw int64
	var a8, dx, dy, dz, g, h float64
	a9 = m.G0
	b = a9 - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ba-(b+1632)) < 131073 {
		goto d
	}
	Fn390(m, b+1632)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bc == 0 {
		goto j
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ah
	ai = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	Fn529(m, b+1616, b+1008, 68192, b+992, 1107768, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	Fn1867(m, b+1600, b+976, 82888, 1107840)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bf != 1 {
		goto k
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cn
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_add(a8, float64(1))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cq
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	if base.I32_wrap_i64(aj) == 0 {
		goto m
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cu
	Fn529(m, b+1472, b+944, 82888, b+928, 1107912, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a8
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bi == 0 {
		goto n
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	Fn529(m, b+1568, b+912, 83904, b+896, 1107984, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	Fn1867(m, b+1472, b+880, 83928, 1108056)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ak
	if base.I32_wrap_i64(G) != 7 {
		goto o
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto p
	}
o:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cC
	Fn1867(m, b+1472, b+864, 83944, 1108128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = H
	al = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = al
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	if base.I32_wrap_i64(H) != 7 {
		goto q
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto r
	}
q:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cE
	Fn1867(m, b+1472, b+848, 83968, 1108200)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = am
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	z = I * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	if uint32(bp) <= uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = p + J
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(p)>>4)))) = uint8(br)
	l = p
t:
	bt = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	q = K + l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	L = l + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(bo+l))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(l)
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cG
	Fn1867(m, b+1472, b+832, 83984, 1108272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	Fn1157(m, b+1520, b+816, b+800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bw != 0 {
		goto e
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(dz) != 0 {
		goto e
	}
	bx = 6
	N = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[2]))))
	A = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(by) <= uint32(r) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = r + O
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = 72
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(r)>>4)))) = uint8(bA)
	f = r
v:
	P = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bC + f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	Fn1160(m, b+1168, b+672, b+656)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	Fn1834(m, f, 0, b+640)
	a = m.M
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	at = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	Fn1160(m, b+1136, b+624, b+608)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cQ
	Fn1834(m, f, 1, b+592)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	Fn1834(m, f, 2, b+576)
	a = m.M
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	Fn1834(m, f, 3, b+560)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cU
	Fn1834(m, f, 4, b+544)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	Fn1867(m, b+1472, b+528, 83904, 1108344)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	Fn1834(m, f, 5, b+512)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(f)
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cY
	Fn1867(m, b+1472, b+496, 83984, 1108416)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c2
	Fn1164(m, b+1472, b+480, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	Fn1160(m, b+1472, b+432, b+416)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c6
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[12]))
	bL = Fn1738(m, bJ, 6)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bL + bM
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK + 307
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	Fn106(m, b+1472, b+400, l1, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	B = l4
w:
	dp = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
	m.G0 = b + 3680
	return
a:
	return
r:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[2]))))
	E = aa * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(b6) <= uint32(v) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = v + ab
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(v)>>4)))) = uint8(Z)
	o = v
y:
	w = b5 + o
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aV = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	ac = b + 304
	h = *(*float64)(unsafe.Add(a, uint32(ac)))
	aX = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto b
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto z
	}
	aZ = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aZ) {
		goto A
	}
	a0 = aZ
B:
	y = a0
f:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = cc + o
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if y == 0 {
		goto C
	}
	a2 = y
D:
	*(*int64)(unsafe.Add(a, uint32(ag+cb)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = k
	a3 = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(o)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	Fn214(m, b+1472, b+288, b+272, b+256, b+240)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a7
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	Fn471(m, b+1232, b+224, b+208, b+192, b+176)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	Fn1756(m, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	R = 72
	S = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	C = S * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(bV) <= uint32(t) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = t + T
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(t)>>4)))) = uint8(R)
	n = t
F:
	u = bU + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aI = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	U = b + 144
	g = *(*float64)(unsafe.Add(a, uint32(U)))
	aK = *(*int64)(unsafe.Add(a, uint32(U)+8))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto c
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	aM = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aM) {
		goto H
	}
	aN = aM
I:
	x = aN
g:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = b1 + n
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if x == 0 {
		goto J
	}
	aP = x
K:
	*(*int64)(unsafe.Add(a, uint32(Y+b0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j
	aQ = 4647257418609197056
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(n)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	Fn214(m, b+1472, b+128, b+112, b+96, b+80)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aU
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn471(m, b+1376, b+64, b+48, b+32, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	Fn1756(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1758(m, 42, 67216)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1758(m, 42, 67216)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1758(m, 42, 67216)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	Fn477(m, b+1472, b+960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto l
s:
	bs = Fn1760(m, J, 72)
	a = m.M
	l = bs
	goto t
e:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	aD = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aD
	df = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	Fn1162(m, b+1472, b+784, b+768, b+752)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	Fn1867(m, b+1472, b+736, 83904, 1108776)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aF
	aG = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	Fn1162(m, b+1472, b+720, b+704, b+688)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = b + 1520
	goto w
u:
	bB = Fn1760(m, O, 72)
	a = m.M
	f = bB
	goto v
E:
	bX = Fn1760(m, T, R)
	a = m.M
	n = bX
	goto F
c:
	x = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
G:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
M:
	x = base.I64_extend_i32_u(X) | -2212217395085312
	goto g
H:
	aN = 9221120237041090560
	goto I
h:
	bY = 0
	V = Fn1738(m, bY, 4)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	D = V + bZ
	aO = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(aO) < 4294967296 {
		goto N
	}
	W = 2
O:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	X = V
	goto M
N:
	W = 1
	goto O
J:
	aP = -2243003720663040
	goto K
x:
	b8 = Fn1760(m, ab, Z)
	a = m.M
	o = b8
	goto y
b:
	y = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto f
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
P:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
Q:
	y = base.I64_extend_i32_u(af) | -2212217395085312
	goto f
A:
	a0 = 9221120237041090560
	goto B
i:
	b9 = 0
	ad = Fn1738(m, b9, 4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ad + ca
	a1 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(h, float64(0))
	if uint64(a1) < 4294967296 {
		goto R
	}
	ae = 2
S:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	af = ad
	goto Q
R:
	ae = 1
	goto S
C:
	a2 = -2243003720663040
	goto D
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f4, b, f5, f6, f7, f8, e, d, aB, f9, ga, gb, bn, bo, bp, aC int32
	var T, gc, gd, ge, K, U, bq, gf, br, gg, aD, bs, bt, gh, gi, bu int32
	var gj, gk, gl, gm, gn, aE, gp, gq, gr, gs, gt, gu, gv, bv, bw, bx int32
	var aF, V, gw, gx, gy, L, W, by, gz, bz, gA, aG, bA, bB, gB, gC int32
	var bC, gD, gE, gF, gG, gH, gI, bD, bE, bF, aH, X, gJ, gK, gL, Y int32
	var Z, gM, gN, gO, gP, gQ, bG, gR, bH, bI, gS, gT, gU, gV, gW, bJ int32
	var bK, bL, aI, aa, gX, gY, gZ, N, ab, bM, g0, bN, g1, aJ, bO, bP int32
	var g2, g3, bQ, g4, g5, g6, g7, g8, g9, ha, hb, aK, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, bR, bS, bT, aL, ac, hl, hm, hn, O, ad, bU int32
	var ho, bV, hp, aM, bW, bX, hq, hr, bY, hs, ht, hu, aN, hv, hw, hx int32
	var hy, hz, bZ, b0, b1, aO, ae, hA, hB, hC, af, ag, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, b2, b3, b4, aP, ah, hL, hM, hN, P, ai, b5, hO int32
	var b6, hP, aQ, b7, b8, hQ, hR, b9, hS, hT, hU, ca, Q, cb, aj, hV int32
	var hW, hX, hY, hZ, h0, ak, h1, h2, h3, h4, h5, h6, h7, cc, aR, al int32
	var aS, h8, cd, aT, s, t, aU, h9, ia, ib, ce, ic, id, ie, ig, ih int32
	var aV, ii, ij, ik, am, cf, cg, aW, il, im, in, an, io, ip, iq, ir int32
	var is, aX, it, iu, iv, ao, aY, iw, ix, iy, iz, iA, D, iB, g, ch int32
	var ci, iC, aZ, iD, cj, ck, cl, v, cm, a0, iE, iF, iG, cn, iH, iI int32
	var iJ, iK, w, h, iL, iM, iN, co, iO, iP, iQ, cp, iR, iS, iT, cq int32
	var iU, iV, iW, cr, iX, iY, iZ, cs, i0, i1, i2, ct, i3, i4, i5, cu int32
	var i6, i7, i8, cv, cw, cx, a1, ap, i9, ja, jb, aq, ar, jc, jd, je int32
	var jf, jg, cy, jh, cz, cA, ji, jj, jk, jl, jm, jn, cB, cC, cD, a2 int32
	var as, jo, jp, jq, E, at, cE, jr, cF, js, a3, cG, cH, jt, ju, cI int32
	var cJ, jv, cK, jw, a4, cL, cM, jx, cN, jy, jz, jA int32
	var c, jB, jC, jD, jE, jF, jG, cO, cP, cQ, cR, cS, jH, jI, jJ, jK int64
	var jL, jM, cT, cU, cV, cW, cX, au, cY, cZ, jN, jO, jP, jQ, jR, c0 int64
	var c1, c2, c3, c4, jS, jT, jU, jV, jW, jX, jY, c5, jZ, c6, j0, j1 int64
	var c7, j2, j3, c8, c9, j4, j5, da, db, dc, dd, de, df, dg, j6, j7 int64
	var j8, j9, ka, kb, dh, di, dj, dk, dl, av, dm, dn, kc, kd, ke, kf int64
	var do, dp, dq, dr, kg, kh, ki, kj, ds, dt, du, dv, dw, kk, kl, km int64
	var kn, dx, ko, kp, kq, kr, ks, kt, ku, dy, dz, kv, kw, kx, ky, kz int64
	var kA, kB, kC, dA, dB, dC, dD, dE, kD, kE, kF, kG, kH, kI, dF, dG int64
	var dH, dI, dJ, aw, dK, dL, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, dM int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, dN, dO, k5 int64
	var k6, dP, dQ, dR, k7, dS, dT, k8, k9, la, lb, lc, ld, dU, dV, le int64
	var lf, lg, lh, li, lj, lk, ll, dW, dX, dY, a5, a6, lm, ln, lo, lp int64
	var lq, lr, ls, lt, dZ, d0, d1, d2, d3, ax, d4, d5, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, d6, d7, lD, lE, lF, lG, lH, lI, d8, d9, lJ int64
	var lK, lL, lM, lN, lO, ea, eb, lP, lQ, ec, ed, ee, a7, a8, ef, eg int64
	var lR, lS, lT, lU, eh, lV, lW, lX, lY, lZ, l5, l6, l7, l8, ei, ej int64
	var ek, el, l9, ma, mb, mc, md, me, mf, mg, em, en, eo, a9, ba, mh int64
	var mi, mj, mk, ml, mm, mn, mo, ep, eq, er, es, et, ay, eu, ev, mp int64
	var mq, mr, ms, mt, mu, mv, mw, mx, ew, ex, my, mz, mA, mB, mC, mD int64
	var ey, mE, ez, mF, mG, mH, mI, mJ, mK, mL, mM, F, G, x, eA, eB int64
	var mN, mO, mP, mQ, mR, mS, eC, mT, mU, bb, mV, mW, eD, mX, mY, eE int64
	var mZ, m0, bc, eF, eG, eH, eI, m1, m2, m3, m4, m5, m6, m7, m8, eJ int64
	var eK, m9, na, nb, nc, nd, ne, eL, eM, nf, ng, nh, ni, nj, nk, nl int64
	var nm, eN, eO, nn, no, bd, np, nq, R, eP, nr, ns, nt, nu, nv, nw int64
	var y, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL int64
	var nM, nN, eQ, eR, nO, eS, nP, nQ, nR, nS, nT, nU, nV, be, nW, H int64
	var eT, nX, nY, eU, eV, nZ, n0, eW, eX, n1, n2, eY, eZ, n3, n4, e0 int64
	var e1, n5, n6, e2, e3, n7, n8, e4, bf, e5, n9, oa, ob, oc, od, j int64
	var z, A, e6, e7, e8, bg, bh, e9, fa, oe, of, og, oh, fb, oi, oj int64
	var ok, ol, om, on, oo, op, oq, fc, fd, fe, ff, or, os, ot, ou, ov int64
	var ow, fg, fh, ox, oy, oz, oA, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var az, fr, fs, ft, fu, fv, fw, fx, fy, aA, fz, u, fA, fB, fC, oB int64
	var fD, fE, i, oC, oD int64
	var oE, f, oF, bi, oG, oH, k, oI, oJ, fF, l, oK, fG, oL, oM, n float64
	var oN, oO, fH, o, oP, fI, bj, p, oQ, fJ, fK, fL, fM, I, J, fN float64
	var fO, fP, fQ, bk, oR, fR, fS, fT, fU, bl, fV, fW, fX, fY, fZ, bm float64
	var oS, oT, oU, f0, oV, S, oW, oX, oY, oZ, B, C, f1, f2, f3, q float64
	var r float64
	_, _ = hX, h4
	f4 = m.G0
	b = f4 - 5728
	m.G0 = b
	if 33030144 <= uint32(b+3680) {
		goto A
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(f5-(b+3680)) < 131073 {
		goto A
	}
	Fn390(m, b+3680)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
A:
	c = 0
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
	jB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jC
	Fn1867(m, b+3312, b+2656, 82576, 1132464)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if jD != 1 {
		goto Y
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.F64_eq(oE, float64(2)) != 0 {
		goto f
	}
Y:
	jE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jF
	Fn1867(m, b+3312, b+2640, 82576, 1132536)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	oF = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aB) & 255
	if jG != 1 {
		goto B
	}
	if base.F64_ne(oF, float64(3)) != 0 {
		goto B
	}
	if aB&255 != 72 {
		goto Z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bi))+12))
	if f9 == 0 {
		goto aa
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cO
	Fn1867(m, b+3584, b+2560, 68168, 1132608)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = f
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cR
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	oG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cQ
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cS
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jJ
	Fn1159(m, b+3616, b+2544, b+2528, b+2512)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
ab:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jR
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = f
	jV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jW
	Fn1867(m, b+3600, b+2448, 67200, 1132680)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jY
	Fn1867(m, b+3312, b+2432, 80928, 1132752)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c5
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jZ
	aE = base.I32_wrap_i64(c5)
	if aE < 6 {
		goto j
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oJ) == 0) != 0 {
		goto j
	}
	if aE|128 == 195 {
		goto j
	}
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c6
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = j1
	c7 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c6
	Fn795(m, b+3568, b+2416, b+2400)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
ad:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c9
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j5
	Fn740(m, b+3312, b+2384, b+2368)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = db
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = db
	Fn227(m, l4, gr, b+2352)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dc
	fF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = fF
	if dc != 72 {
		goto ae
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fF))+12))
	if gt == 0 {
		goto af
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dd
	Fn1867(m, b+3472, b+2272, 68168, 1132824)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = df
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j9
	Fn1159(m, b+3312, b+2256, b+2240, b+2224)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
ag:
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kf
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = oK
ah:
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ds
	fG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = fG
	if ds != 72 {
		goto ai
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fG))+12))
	if gG == 0 {
		goto aj
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dt
	Fn1867(m, b+3424, b+2096, 68168, 1132896)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dv
	dw = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dv
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = kn
	Fn1159(m, b+3456, b+2080, b+2064, b+2048)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
ak:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ks
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = f
	gP = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(gP)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4680994283640061952
	gQ = 0
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	if bG == gQ {
		goto f
	}
	if uint32(l1) < uint32(bG) {
		goto am
	}
	gR = *(*int32)(unsafe.Add(a, _consts[8]))
	bH = int32(uint32(l1) >> 5)
	bI = gR + bH&134217472 + bH&224
	kB = *(*int64)(unsafe.Add(a, uint32(bI)))
	kC = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	if kB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(kC^-1) == 0 {
		goto f
	}
am:
	gS = *(*int32)(unsafe.Add(a, _consts[7]))
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(l1)>>9)))) = uint8(gT)
f:
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jm == 0 {
		goto an
	}
	oz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oA
ao:
	m.G0 = b + 5728
	return
a:
	return
C:
	fj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fV
	cB = 72
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[2]))))
	a2 = cC * 12
	as = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	jo = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if uint32(jo) <= uint32(as) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = as + cD
	jp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jp+int32(uint32(as)>>4)))) = uint8(cB)
	E = as
aq:
	at = e + E
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	fk = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fk
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fk
	cE = b + 528
	q = *(*float64)(unsafe.Add(a, uint32(cE)))
	fm = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	fn = fm + -1
	if 3 < uint64(fn) {
		goto k
	}
	switch base.I32_wrap_i64(fn) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ar
	}
	fo = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fo) {
		goto as
	}
	fp = fo
at:
	az = fp
D:
	jt = 0
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = ju + E
	*(*int32)(unsafe.Add(a, uint32(cI))) = 1
	if az == 0 {
		goto au
	}
	fr = az
av:
	*(*int64)(unsafe.Add(a, uint32(cI+jt)+16)) = fr
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fs
	ft = 4680269155721543680
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fs
	cJ = b + 512
	r = *(*float64)(unsafe.Add(a, uint32(cJ)))
	fu = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	fv = fu + -1
	if 3 < uint64(fv) {
		goto l
	}
	switch base.I32_wrap_i64(fv) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aw
	}
	fw = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(fw) {
		goto ax
	}
	fx = fw
ay:
	aA = fx
E:
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = jx + E
	*(*int32)(unsafe.Add(a, uint32(cN))) = 2
	if aA == 0 {
		goto az
	}
	fz = aA
aA:
	*(*int64)(unsafe.Add(a, uint32(cN+8)+16)) = fz
	*(*int32)(unsafe.Add(a, uint32(at))) = 2
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = u
	fA = 4645726898423332864
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fA
	fB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fB
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(E)
	fC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fC
	oB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oB
	Fn214(m, b+3312, b+496, b+480, b+464, b+448)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	Fn471(m, b+2784, b+432, b+416, b+400, b+384)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oD
	Fn1756(m, b+368)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1758(m, 42, 67216)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if aB&255 != 72 {
		goto aC
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bi))+12))
	if gU == 0 {
		goto aD
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dA
	Fn1867(m, b+3584, b+1936, 68168, 1132968)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = f
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dD
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	oL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kF
	Fn1159(m, b+3616, b+1920, b+1904, b+1888)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
aE:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kP
aF:
	kX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kY
	Fn1867(m, b+3664, b+1824, 67200, 1133040)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = k0
	Fn1867(m, b+3648, b+1808, 91072, 1133112)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k4
	Fn1867(m, b+3312, b+1792, 67200, 1133184)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = k6
	Fn1867(m, b+3312, b+1776, 67200, 1133256)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dP
	Fn1867(m, b+3312, b+1760, 80928, 1133328)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dR
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = k7
	aK = base.I32_wrap_i64(dR)
	if aK < 6 {
		goto m
	}
	oO = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.B2i32(aK == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oO) == 0) != 0 {
		goto m
	}
	if aK|128 == 195 {
		goto m
	}
	dS = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dT
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dT
	Fn795(m, b+3312, b+1744, b+1728)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lb
aG:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dU
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dU
	le = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lf
	Fn740(m, b+3600, b+1712, b+1696)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lh
	Fn216(m, b+3376, he, b+1680)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	li = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lj
	Fn227(m, b+3312, hg, b+1664)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dW
	fH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = fH
	if dW != 72 {
		goto aH
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fH))+12))
	if hi == 0 {
		goto aI
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dX
	Fn1867(m, b+3312, b+1584, 68168, 1133400)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a5
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lp
	Fn1159(m, b+3312, b+1568, b+1552, b+1536)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lr
aJ:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lA
aK:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if aN < 6 {
		goto n
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oP) == 0) != 0 {
		goto n
	}
	if aN|128 == 195 {
		goto n
	}
	d8 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d9
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d9
	Fn795(m, b+3312, b+1472, b+1456)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lM
aL:
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ea
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ea
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lQ
	Fn740(m, b+3408, b+1440, b+1424)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ec
	fI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = fI
	if ec != 72 {
		goto aM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fI))+12))
	if hx == 0 {
		goto aN
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ed
	Fn1867(m, b+3312, b+1344, 68168, 1133472)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = a7
	ef = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ef
	eg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a7
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lS
	Fn1159(m, b+3312, b+1328, b+1312, b+1296)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lU
aO:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = l6
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	md = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = me
	Fn227(m, b+3312, hG, b+1248)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	em = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = em
	bj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bj
	if em != 72 {
		goto aQ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bj))+12))
	if hI == 0 {
		goto aR
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = en
	Fn1867(m, b+3312, b+1168, 68168, 1133544)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a9
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mk
	Fn1159(m, b+3312, b+1152, b+1136, b+1120)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mm
aS:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mv
aT:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ey
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mE
	ca = 0
	ez = ey & 4294967295
	if ez != 7 {
		ak = ca
		goto o
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	Q = base.I32_trunc_sat_f64_u(oQ)
	cb = e + Q
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+6)))
	if aj == 0 {
		ak = Q
		goto o
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mG
	hV = Fn826(m, b+1056)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV != 0 {
		ak = Q
		goto o
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*int32)(unsafe.Add(a, _consts[20]))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hY+hZ+aj*24)+22)))
	if h0 == 0 {
		goto aU
	}
	ak = Q
o:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mI
	Fn846(m, b+3312, b+1040)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mK
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	h2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fJ))))
	cc = ca
	fK = fJ
	aR = ak
	al = 65536
	aS = h2
aV:
	h8 = *(*int32)(unsafe.Add(a, _consts[21]))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if aS == 0 {
		f1 = fL
		f2 = fM
		goto aW
	}
	cd = e + aR
	aT = e + base.I32_trunc_sat_f64_u(fK)
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	I = fL
	F = mM
	s = cc + e + 9
	J = fM
	G = mL
	t = 0
	aU = e
aX:
	if al != 65536 {
		goto aY
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(h9) <= uint32(t) {
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(ia) <= uint32(t) {
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	x = *(*int64)(unsafe.Add(a, uint32(aU+ib)))
	if x == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(x) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = x
q:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mO
a0:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+6)))
	if al == ie {
		goto g
	}
	if ez != 7 {
		goto a1
	}
	ig = *(*int32)(unsafe.Add(a, _consts[21]))
	if ig == h8 {
		goto g
	}
a1:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mS
	Fn713(m, b+3024, b+1024, b+1008)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(eC+-1) {
		goto a2
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto g
	}
	B = I
	z = F
	C = J
	A = G
e:
	cu = t + 1
	if aS != cu {
		I = B
		F = z
		s = s + 12
		J = C
		G = A
		t = cu
		aU = aU + 8
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = z
	f1 = B
	f2 = C
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = f1
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = f2
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = e6
	f3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = f3
	if e6 != 72 {
		goto a3
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(f3))+12))
	if i6 == 0 {
		goto a4
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	Fn1867(m, b+3312, b+112, 68168, 1133976)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bg
	e9 = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e9
	fa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = of
	Fn1159(m, b+3312, b+96, b+80, b+64)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = oh
a5:
	on = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = oo
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	jf = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(jf)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4680994283640061952
	jg = 0
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	if cy == jg {
		goto F
	}
	if uint32(l1) < uint32(cy) {
		goto a7
	}
	jh = *(*int32)(unsafe.Add(a, _consts[8]))
	cz = int32(uint32(l1) >> 5)
	cA = jh + cz&134217472 + cz&224
	ov = *(*int64)(unsafe.Add(a, uint32(cA)))
	ow = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if ov&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ow^-1) == 0 {
		goto F
	}
a7:
	ji = *(*int32)(unsafe.Add(a, _consts[7]))
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(ji+int32(uint32(l1)>>9)))) = uint8(jj)
F:
	jk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jk == 0 {
		goto aB
	}
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fg
	fh = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fh
	ox = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	oy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ox
	Fn529(m, b+3312, b+16, 82576, b, 1134048, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto f
Z:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c0
	Fn1867(m, b+3552, b+2624, 68168, 1269912)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	oI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c2
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c4
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jU
	Fn1159(m, b+3632, b+2608, b+2592, b+2576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto ac
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = f
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = jK
	oH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = oH
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bo = 72
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[2]))))
	aC = bn * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	gc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	if uint32(gc) <= uint32(T) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3]))) = T + bp
	gd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(T)>>4)))) = uint8(bo)
	K = T
a9:
	U = e + K
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jM
	bq = b + 2496
	k = *(*float64)(unsafe.Add(a, uint32(bq)))
	cT = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	cU = cT + -1
	if 3 < uint64(cU) {
		goto r
	}
	switch base.I32_wrap_i64(cU) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ba
	}
	cV = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cV) {
		goto bb
	}
	cW = cV
bc:
	au = cW
G:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = gi + K
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	if au == 0 {
		goto bd
	}
	cY = au
be:
	*(*int64)(unsafe.Add(a, uint32(bu+gh)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(K)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cZ
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jP
	Fn804(m, b+3616, b+2480, b+2464)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto ab
a8:
	ge = Fn1760(m, bp, bo)
	a = m.M
	K = ge
	goto a9
r:
	au = cT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto G
ba:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto r
	}
bf:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	bt = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bg:
	au = base.I64_extend_i32_u(bt) | -2212217395085312
	goto G
bb:
	cW = 9221120237041090560
	goto bc
H:
	gf = 0
	br = Fn1738(m, gf, 4)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = br + gg
	cX = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(k, float64(0))
	if uint64(cX) < 4294967296 {
		goto bh
	}
	bs = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bs
	bt = br
	goto bg
bh:
	bs = 1
	goto bi
bd:
	cY = -2243003720663040
	goto be
j:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = j3
	goto ad
ae:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = do
	Fn1867(m, b+3440, b+2336, 68168, 1269984)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dr
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kj
	Fn1159(m, b+3504, b+2320, b+2304, b+2288)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto ah
af:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[2]))))
	aF = bv * 12
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	gw = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	if uint32(gw) <= uint32(V) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3]))) = V + bx
	gx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(V)>>4)))) = uint8(bw)
	L = V
bk:
	W = e + L
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	ka = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kb
	by = b + 2208
	l = *(*float64)(unsafe.Add(a, uint32(by)))
	dh = *(*int64)(unsafe.Add(a, uint32(by)+8))
	di = dh + -1
	if 3 < uint64(di) {
		goto s
	}
	switch base.I32_wrap_i64(di) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bl
	}
	dj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dj) {
		goto bm
	}
	dk = dj
bn:
	av = dk
I:
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = gC + L
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1
	if av == 0 {
		goto bo
	}
	dm = av
bp:
	*(*int64)(unsafe.Add(a, uint32(bC+gB)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(L)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dn
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ke
	Fn804(m, b+3312, b+2192, b+2176)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto ag
bj:
	gy = Fn1760(m, bx, bw)
	a = m.M
	L = gy
	goto bk
s:
	av = dh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
bl:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto s
	}
bq:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
br:
	av = base.I64_extend_i32_u(bB) | -2212217395085312
	goto I
bm:
	dk = 9221120237041090560
	goto bn
J:
	gz = 0
	bz = Fn1738(m, gz, 4)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = bz + gA
	dl = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(l, float64(0))
	if uint64(dl) < 4294967296 {
		goto bs
	}
	bA = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bA
	bB = bz
	goto br
bs:
	bA = 1
	goto bt
bo:
	dm = -2243003720663040
	goto bp
ai:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ku
	Fn1867(m, b+3344, b+2160, 68168, 1270056)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dy = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dy
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dz
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ky
	Fn1159(m, b+3312, b+2144, b+2128, b+2112)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kA
	goto al
aj:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[2]))))
	aH = bD * 12
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	if uint32(gJ) <= uint32(X) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3]))) = X + bF
	gK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(X)>>4)))) = uint8(bE)
	Y = X
bv:
	Z = e + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = -536561674347600
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(Y)
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dx
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kq
	Fn804(m, b+3456, b+2032, b+2016)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto ak
bu:
	gL = Fn1760(m, bF, bE)
	a = m.M
	Y = gL
	goto bv
aC:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kR
	Fn1867(m, b+3344, b+2000, 68168, 1270128)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	oN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = oN
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dM
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dM
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kW
	Fn1159(m, b+3632, b+1984, b+1968, b+1952)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto aF
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = f
	kG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = kG
	oM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = oM
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bK = 72
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[2]))))
	aI = bJ * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	gX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if uint32(gX) <= uint32(aa) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3]))) = aa + bL
	gY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(aa)>>4)))) = uint8(bK)
	N = aa
bx:
	ab = e + N
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kI
	bM = b + 1872
	n = *(*float64)(unsafe.Add(a, uint32(bM)))
	dF = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto t
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto by
	}
	dH = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dH) {
		goto bz
	}
	dI = dH
bA:
	aw = dI
K:
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = g3 + N
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	if aw == 0 {
		goto bB
	}
	dK = aw
bC:
	*(*int64)(unsafe.Add(a, uint32(bQ+g2)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(N)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dL
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kL
	Fn804(m, b+3312, b+1856, b+1840)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kN
	goto aE
bw:
	gZ = Fn1760(m, bL, bK)
	a = m.M
	N = gZ
	goto bx
t:
	aw = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto K
by:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto t
	}
bD:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bE:
	aw = base.I64_extend_i32_u(bP) | -2212217395085312
	goto K
bz:
	dI = 9221120237041090560
	goto bA
L:
	g0 = 0
	bN = Fn1738(m, g0, 4)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = bN + g1
	dJ = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(n, float64(0))
	if uint64(dJ) < 4294967296 {
		goto bF
	}
	bO = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bO
	bP = bN
	goto bE
bF:
	bO = 1
	goto bG
bB:
	dK = -2243003720663040
	goto bC
m:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ld
	goto aG
aH:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lC
	Fn1867(m, b+3312, b+1648, 68168, 1270200)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d6
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lG
	Fn1159(m, b+3312, b+1632, b+1616, b+1600)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lI
	goto aK
aI:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bS = 72
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[2]))))
	aL = bR * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	hl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	if uint32(hl) <= uint32(ac) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3]))) = ac + bT
	hm = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hm+int32(uint32(ac)>>4)))) = uint8(bS)
	O = ac
bI:
	ad = e + O
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lt
	bU = b + 1520
	o = *(*float64)(unsafe.Add(a, uint32(bU)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	d0 = dZ + -1
	if 3 < uint64(d0) {
		goto u
	}
	switch base.I32_wrap_i64(d0) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto bJ
	}
	d1 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(d1) {
		goto bK
	}
	d2 = d1
bL:
	ax = d2
M:
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = hr + O
	*(*int32)(unsafe.Add(a, uint32(bY))) = 1
	if ax == 0 {
		goto bM
	}
	d4 = ax
bN:
	*(*int64)(unsafe.Add(a, uint32(bY+hq)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(O)
	d5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d5
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lw
	Fn804(m, b+3312, b+1504, b+1488)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ly
	goto aJ
bH:
	hn = Fn1760(m, bT, bS)
	a = m.M
	O = hn
	goto bI
u:
	ax = dZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto M
bJ:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto u
	}
bO:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bX = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bP:
	ax = base.I64_extend_i32_u(bX) | -2212217395085312
	goto M
bK:
	d2 = 9221120237041090560
	goto bL
N:
	ho = 0
	bV = Fn1738(m, ho, 4)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = bV + hp
	d3 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(o, float64(0))
	if uint64(d3) < 4294967296 {
		goto bQ
	}
	bW = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bW
	bX = bV
	goto bP
bQ:
	bW = 1
	goto bR
bM:
	d4 = -2243003720663040
	goto bN
n:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lO
	goto aL
aM:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l8
	Fn1867(m, b+3312, b+1408, 68168, 1270272)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ej
	ek = 4674799085373358080
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ek
	el = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ei
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ma
	Fn1159(m, b+3312, b+1392, b+1376, b+1360)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mc
	goto aP
aN:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	b0 = 72
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[2]))))
	aO = bZ * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	hA = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(hA) <= uint32(ae) {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = ae + b1
	hB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(ae)>>4)))) = uint8(b0)
	af = ae
bT:
	ag = e + af
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = -536561674321464
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(af)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eh
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lX
	Fn804(m, b+3312, b+1280, b+1264)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lZ
	goto aO
bS:
	hC = Fn1760(m, b1, b0)
	a = m.M
	af = hC
	goto bT
aQ:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mx
	Fn1867(m, b+3312, b+1232, 68168, 1270344)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ew
	my = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mB
	Fn1159(m, b+3312, b+1216, b+1200, b+1184)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mD
	goto aT
aR:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	b3 = 72
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[2]))))
	aP = b2 * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(hL) <= uint32(ah) {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = ah + b4
	hM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(ah)>>4)))) = uint8(b3)
	P = ah
bV:
	ai = e + P
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mo
	b5 = b + 1104
	p = *(*float64)(unsafe.Add(a, uint32(b5)))
	ep = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	eq = ep + -1
	if 3 < uint64(eq) {
		goto v
	}
	switch base.I32_wrap_i64(eq) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bW
	}
	er = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(er) {
		goto bX
	}
	es = er
bY:
	ay = es
O:
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = hR + P
	*(*int32)(unsafe.Add(a, uint32(b9))) = 1
	if ay == 0 {
		goto bZ
	}
	eu = ay
b0:
	*(*int64)(unsafe.Add(a, uint32(b9+hQ)+16)) = eu
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(P)
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ev
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mr
	Fn804(m, b+3312, b+1088, b+1072)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mt
	goto aS
bU:
	hN = Fn1760(m, b4, b3)
	a = m.M
	P = hN
	goto bV
v:
	ay = ep<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto O
bW:
	if base.F64_ge(p, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto v
	}
b1:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	b8 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
b2:
	ay = base.I64_extend_i32_u(b8) | -2212217395085312
	goto O
bX:
	es = 9221120237041090560
	goto bY
P:
	hO = 0
	b6 = Fn1738(m, hO, 4)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = b6 + hP
	et = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(p, float64(0))
	if uint64(et) < 4294967296 {
		goto b3
	}
	b7 = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b7
	b8 = b6
	goto b2
b3:
	b7 = 1
	goto b4
bZ:
	eu = -2243003720663040
	goto b0
aU:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[0]))
	h6 = *(*int32)(unsafe.Add(a, _consts[20]))
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+h6+aj*24)+8))
	cc = h7 + 8
	fK = bj
	aR = Q
	al = aj
	aS = h3
	goto aV
p:
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eB
	goto q
aY:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if ic&4 == 0 {
		B = I
		z = F
		C = J
		A = G
		goto e
	}
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	if eA == 5 {
		B = I
		z = F
		C = J
		A = G
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = eA
	id = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(id)
	goto a0
aZ:
	if x&4398046511104 != 0 {
		ce = b + 3312
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto q
g:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mW
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = e + cf
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(cg)+32)))
	oR = *(*float64)(unsafe.Add(a, uint32(cg)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eD
	if eD != 6 {
		goto b5
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mY
	Fn993(m, b+3008, b+896)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(eE+-1) {
		goto b6
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto Q
	}
R:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eL
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ni
	Fn1159(m, b+3312, b+784, b+768, b+752)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nk
b7:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = nm
b8:
	fV = base.F64_convert_i32_u(cf)
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if 1 < uint64(eN+-1) {
		goto b9
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	fX = float64(0)
	if base.F64_gt(fW, fX)|base.F64_lt(fW, fX) == 1 {
		goto S
	}
	j = 37
c:
	B = fV
	z = 37
	C = f
	A = j
	goto e
a2:
	if eC == 0 {
		B = I
		z = F
		C = J
		A = G
		goto e
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mU
	aV = b + 992
	bb = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bb != 1 {
		goto ca
	}
	fP = *(*float64)(unsafe.Add(a, uint32(aV)))
	fQ = float64(0)
	am = base.F64_gt(fP, fQ) | base.F64_lt(fP, fQ)
w:
	if am == 0 {
		B = I
		z = F
		C = J
		A = G
		goto e
	}
	goto g
ca:
	bk = *(*float64)(unsafe.Add(a, uint32(aV)))
	if bb&-129 == 67 {
		ii = 0
		ij = *(*int32)(unsafe.Add(a, _consts[0]))
		ik = *(*int32)(unsafe.Add(a, uint32(ij+base.I32_trunc_sat_f64_u(bk))))
		am = base.B2i32(ik != ii)
		goto w
	}
	if bb == 4 {
		am = base.F64_ne(bk, float64(0))
		goto w
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0)
	goto w
b5:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = m8
	Fn1867(m, b+3312, b+976, 66696, 1270416)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eJ
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ne
	Fn1166(m, b+3568, b+960, b+944, b+928, b+912)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto b8
Q:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eF
	Fn1867(m, b+3520, b+864, 66696, 1133616)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eH
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = m6
	Fn1166(m, b+3552, b+848, b+832, b+816, b+800)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto b7
b6:
	if eE == 0 {
		goto R
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = m0
	aW = b + 880
	bc = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if bc != 1 {
		goto cb
	}
	fT = *(*float64)(unsafe.Add(a, uint32(aW)))
	fU = float64(0)
	an = base.F64_gt(fT, fU) | base.F64_lt(fT, fU)
x:
	if an == 0 {
		goto R
	}
	goto Q
cb:
	bl = *(*float64)(unsafe.Add(a, uint32(aW)))
	if bc&-129 == 67 {
		il = 0
		im = *(*int32)(unsafe.Add(a, _consts[0]))
		in = *(*int32)(unsafe.Add(a, uint32(im+base.I32_trunc_sat_f64_u(bl))))
		an = base.B2i32(in != il)
		goto x
	}
	if bc == 4 {
		an = base.F64_ne(bl, float64(0))
		goto x
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto x
S:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if aY == 72 {
		goto cc
	}
	if aY != 7 {
		goto cd
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if aR != base.I32_trunc_sat_f64_u(oS) {
		goto d
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+6)))
	if al != iw {
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(s+-5)))
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if ix != base.I32_trunc_sat_f64_u(oT) {
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iy != iz {
		goto d
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if iA&1 != 0 {
		goto d
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nq
	D = b + 3312
	iB = m.G0
	g = iB - 48
	m.G0 = g
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	oU = *(*float64)(unsafe.Add(a, uint32(b+672)))
	ci = ch + base.I32_trunc_sat_f64_u(oU)
	iC = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aZ = ch + iC
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+6)))
	if iD != 0 {
		goto ce
	}
	cj = aZ + t*20
	f0 = *(*float64)(unsafe.Add(a, uint32(cj)+8))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(cj)+17)))
	if R != 58 {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = f0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = R
	eP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eP
	*(*int64)(unsafe.Add(a, uint32(g))) = eP
	Fn1847(m, g+32, g)
	a = m.M
	nr = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(D))) = ns
T:
	m.G0 = g + 48
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nv
cg:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = be
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nW
	H = 37
	if be == 0 {
		j = H
		goto c
	}
	if be != 7 {
		goto ch
	}
	oX = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if base.I32_trunc_sat_f64_u(oX) == 0 {
		j = H
		goto c
	}
ch:
	w = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if w|128 != 195 {
		goto b
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	h = e + base.I32_trunc_sat_f64_u(oY)
	iL = *(*int32)(unsafe.Add(a, uint32(h)))
	switch iL + -3 {
	case 0:
		goto ci
	case 1:
		goto cj
	default:
	case 5:
		goto ck
	case 7:
		goto cl
	case 12:
		goto cm
	case 20:
		goto cn
	}
b:
	bf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = f
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	oZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = e5
	i4 = *(*int32)(unsafe.Add(a, uint32(d)))
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e5
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = od
	Fn229(m, b+3312, i4, b+224, b+208, b+192)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	j = bf
	goto c
b9:
	eO = 37
	if eN == 0 {
		j = eO
		goto c
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = no
	aX = b + 736
	bd = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bd != 1 {
		goto co
	}
	fY = *(*float64)(unsafe.Add(a, uint32(aX)))
	fZ = float64(0)
	ao = base.F64_gt(fY, fZ) | base.F64_lt(fY, fZ)
y:
	if ao == 0 {
		j = eO
		goto c
	}
	goto S
co:
	bm = *(*float64)(unsafe.Add(a, uint32(aX)))
	if bd&-129 == 67 {
		it = 0
		iu = *(*int32)(unsafe.Add(a, _consts[0]))
		iv = *(*int32)(unsafe.Add(a, uint32(iu+base.I32_trunc_sat_f64_u(bm))))
		ao = base.B2i32(iv != it)
		goto y
	}
	if bd == 4 {
		ao = base.F64_ne(bm, float64(0))
		goto y
	}
	ao = base.B2i32(base.I32_trunc_sat_f64_u(bm) != 0)
	goto y
h:
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nV
	goto cg
i:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eR
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nO
	if base.I32_wrap_i64(eR) != 0 {
		goto cp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(cm)
	eS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	nP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nP
	Fn1040(m, b+3312, b+688, v)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = nR
cp:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nT
	goto h
z:
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eQ
	goto i
d:
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nL
	Fn1160(m, b+3312, b+656, b+640)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nN
	goto h
cd:
	if aY&-129 != 67 {
		goto d
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if nB != 1 {
		goto d
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nF
	Fn584(m, b+3312, b+624, b+608)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nH
	goto h
cc:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if nw != 1 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto U
	}
	v = base.I32_trunc_sat_f64_u(S)
cq:
	if 2147483646 < uint32(v) {
		goto V
	}
	if base.F64_ne(S, base.F64_convert_i32_u(v)) != 0 {
		goto V
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	cm = base.I32_trunc_sat_f64_u(oW)
	a0 = e + cm
	iE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(iE) <= uint32(v) {
		goto z
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(iF) <= uint32(v) {
		goto z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+iG+v<<3)))
	if y == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(y) {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = y
	goto i
ce:
	ck = t << 3
	nt = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+t+ck&-64))))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = nt
	oV = *(*float64)(unsafe.Add(a, uint32(aZ+ck+t&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(D))) = oV
	goto T
cf:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(D))) = f0
	goto T
U:
	if base.F64_gt(S, float64(0)) != 0 {
		goto cs
	}
	cl = 0
ct:
	v = cl
	goto cq
cs:
	cl = -1
	goto ct
V:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nA
	Fn1160(m, b+3536, b+720, b+704)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto h
cr:
	if y&4398046511104 != 0 {
		cn = b + 3312
		*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto i
cn:
	if w != 195 {
		goto cu
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ct = i1
cv:
	if ct != 100 {
		goto b
	}
	e3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e3
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n8
	e4 = 4680269705477357568
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e3
	i3 = Fn1850(m, b+592, b+576)
	a = m.M
	if i3 != 0 {
		goto C
	}
	goto b
ck:
	if w != 195 {
		goto cw
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cs = iY
cx:
	if cs != 99 {
		goto b
	}
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e1
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n6
	e2 = 4679487952710008832
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e1
	i0 = Fn1850(m, b+560, b+544)
	a = m.M
	if i0 == 0 {
		goto b
	}
	goto C
cm:
	if w != 195 {
		goto cy
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cr = iV
cz:
	if cr != 100 {
		goto b
	}
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eZ
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n4
	e0 = 4680994833395875840
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eZ
	iX = Fn1850(m, b+352, b+336)
	a = m.M
	if iX == 0 {
		goto b
	}
	j = H
	goto c
cl:
	if w != 195 {
		goto cA
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cq = iS
cB:
	if cq != 112 {
		goto b
	}
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eX
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n2
	eY = 4679636936535572480
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eX
	iU = Fn1850(m, b+320, b+304)
	a = m.M
	if iU == 0 {
		goto b
	}
	j = H
	goto c
ci:
	if w != 195 {
		goto cC
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	cp = iP
cD:
	if cp != 114 {
		goto b
	}
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eV
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n0
	eW = 4680385154198274048
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eV
	iR = Fn1850(m, b+288, b+272)
	a = m.M
	if iR == 0 {
		goto b
	}
	j = H
	goto c
cj:
	if w != 195 {
		goto cE
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	co = iM
cF:
	if co != 104 {
		goto b
	}
	eT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eT
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nY
	eU = 4680297743023865856
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eT
	iO = Fn1850(m, b+256, b+240)
	a = m.M
	if iO == 0 {
		goto b
	}
	j = H
	goto c
cE:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	co = iN
	goto cF
cC:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cp = iQ
	goto cD
cA:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cq = iT
	goto cB
cy:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cr = iW
	goto cz
cw:
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cs = iZ
	goto cx
cu:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ct = i2
	goto cv
a3:
	op = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oq
	Fn1867(m, b+3312, b+176, 68168, 1270776)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = fd
	fe = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fe
	ff = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fc
	or = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = os
	Fn1159(m, b+3312, b+160, b+144, b+128)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ou
	goto a6
a4:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cw = 72
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[2]))))
	a1 = cv * 12
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	if uint32(i9) <= uint32(ap) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3]))) = ap + cx
	ja = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(ap)>>4)))) = uint8(cw)
	aq = ap
cH:
	ar = e + aq
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = -536561674347600
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq + 16
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(aq)
	fb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fb
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ok
	Fn804(m, b+3312, b+48, b+32)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = om
	goto a5
cG:
	jb = Fn1760(m, cx, cw)
	a = m.M
	aq = jb
	goto cH
an:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto ao
ap:
	jq = Fn1760(m, cD, cB)
	a = m.M
	E = jq
	goto aq
k:
	az = fm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto D
ar:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cI
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
cI:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	cH = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cJ:
	az = base.I64_extend_i32_u(cH) | -2212217395085312
	goto D
as:
	fp = 9221120237041090560
	goto at
W:
	jr = 0
	cF = Fn1738(m, jr, 4)
	a = m.M
	js = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = cF + js
	fq = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(q, float64(0))
	if uint64(fq) < 4294967296 {
		goto cK
	}
	cG = 2
cL:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cG
	cH = cF
	goto cJ
cK:
	cG = 1
	goto cL
au:
	fr = -2243003720663040
	goto av
l:
	aA = fu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto E
aw:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cM
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto l
	}
cM:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cN:
	aA = base.I64_extend_i32_u(cM) | -2212217395085312
	goto E
ax:
	fx = 9221120237041090560
	goto ay
X:
	jv = 0
	cK = Fn1738(m, jv, 4)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = cK + jw
	fy = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(r, float64(0))
	if uint64(fy) < 4294967296 {
		goto cO
	}
	cL = 2
cP:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cL
	cM = cK
	goto cN
cO:
	cL = 1
	goto cP
az:
	fz = -2243003720663040
	goto aA
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, eF, b, bW, e, f, bX, eG, eH, eI, bY, bZ, eJ, eK, b0, aO int32
	var aP, I, b1, eL, eM, b2, eN, b3, eO, b4, b5, b6, eP, eQ, aQ, eR int32
	var eS, eT, W, eU, aR, eV, eW, eX, X, eY, eZ, e0, e1, e2, aS, e3 int32
	var e4, e5, Y, p, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, aT, fm, fn, fo, Z, fp, q, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, r, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, aU int32
	var fZ, f0, f1, aa, s, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, aV, gi, gj, gk, ab, gl, t, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, u, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, aW int32
	var gV, gW, gX, ac, gY, gZ, g0, ad, ae, l, n, g1, g2, g3, g4, aX int32
	var g5, g6, g7, af, g8, g9, ha, hb, g, c, hc, hd, he, hf, aY, hg int32
	var hh, hi, ag, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, b7 int32
	var hv, b8, b9, aZ, ah, hw, hx, hy, hz, ai, hA, hB, aj, ca, cb, cc int32
	var i, hC, cd, hD, hE, v, hF, J, a0, ce, a1, hG, hH, hI, a2, a3 int32
	var a4, hJ, hK, cf, cg, hL, hM, hN, hO, hP, hQ, hR, hS, hT, ch, hU int32
	var ci, hV, hW, hX, hY, cj, hZ, a5, K, ak, h0, h1, h2, h3, h, w int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var a6, il, im, in, al, io, x, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, y, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ck, cl int32
	var a7, am, i1, i2, i3, i4, H, cm, i5, an, i6, i7, cn, i8, a8, ao int32
	var ap, i9, ja, jb, jc, aq, ar, jd, je, jf, jg, co, jh, cp, cq, a9 int32
	var as, ji, jj, jk, jl, at, jm, jn, au, cr, cs, ct, jo, j, k, jp int32
	var z, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, ba, jG, jH, jI, av, A, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, cu, jZ, cv, cw, bb, aw, j0, j1, j2 int32
	var j3, ax, j4, j5, ay, cx, cy, cz, cA, az, j6, cB, j7, j8, B, j9 int32
	var L, bc, cC, bd, ka, kb, kc, be, bf, bg, kd, ke, cD, cE, kf, kg int32
	var cF, kh, cG, cH, bh, aA, ki, kj, kk, kl, aB, km, kn, aC, cI, cJ int32
	var cK, ko, kp, cL, cM, bi, cN, cO, kq, bj, kr, ks, kt, ku, kv int32
	var d, kw, kx, cP, cQ, aD, cR, ky, kz, bk, kA, kB, aE, cS, kC, kD int64
	var bl, cT, cU, kE, kF, kG, kH, kI, kJ, cV, cW, kK, kL, bm, kM, kN int64
	var kO, bn, C, kP, kQ, bo, cX, cY, kR, kS, cZ, c0, kT, kU, kV, kW int64
	var kX, aF, N, kY, kZ, bp, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int64
	var la, c1, lb, lc, ld, aG, c2, le, lf, bq, D, lg, lh, br, c3, c4 int64
	var li, lj, lk, ll, c5, c6, lm, ln, lo, lp, lq, aH, O, lr, ls, bs int64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, c7, lG, c8 int64
	var lH, lI, bt, lJ, lK, c9, da, lL, lM, lN, lO, db, lP, dc, lQ, lR int64
	var lS, lT, lU, lV, dd, lW, lX, bu, lY, lZ, de, df, l4, l5, l6, l7 int64
	var l8, l9, dg, ma, dh, mb, mc, md, me, mf, mg, bv, mh, mi, mj, bw int64
	var mk, ml, bx, by, bz, bA, di, dj, mm, mn, bB, bC, dk, dl, mo, mp int64
	var dm, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE int64
	var dn, mF, mG, mH, mI, mJ, do, dp, mK, dq, mL, mM, mN, dr, ds, mO int64
	var mP, mQ, mR, dt, du, mS, mT, bD, mU, mV, dv, mW, dw, dx, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, dy, m5, m6, m7, m8, m9, na, nb, dz, dA int64
	var dB, nc, nd, dC, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, E, nA, nB, bE, dD, dE int64
	var nC, nD, nE, dF, dG, nF, nG, nH, P, Q, nI, nJ, nK, nL, nM, nN int64
	var nO, nP, nQ, nR, bF, nS, nT, dH, dI, bG, nU, nV, nW, nX, nY, nZ int64
	var n0, n1, n2, dJ, dK, n3, n4, dL, dM, n5, dN, n6, n7, n8, n9, oa int64
	var ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq int64
	var or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, oK, oL, oM, oN, dO, dP, oO, oP, oQ, oR, o, oS, oT int64
	var bH, oU, oV, oW, oX, oY, oZ, dQ, dR, o0, dS, o1, o2, o3, aI, o4 int64
	var o5, o6, o7, o8, o9, dT, dU, aJ, pa, pb, pc, dV int64
	var dW, dX, dY, dZ, bI, d0, d1, d2, d3, bJ, d4, d5, d6, d7, bK, R float64
	var d8, d9, ea, eb, bL, bM, aK, pd, pe, ec, ed, ee, ef, bN, S, eg float64
	var eh, ei, ej, bO, bP, aL, pf, pg, ek, el, em, en, bQ, ph, eo, ep float64
	var eq, er, bR, pi, es, et, eu, ev, bS, pj, pk, pl, pm, pn, ew, po float64
	var pp, pq, pr, ps, pt, pu, pv, pw, T, G, ex, ey, ez, bT, px, py float64
	var U, aM, pz, pA, pB, bU, eA, V, pC, eB, F, eC, eD, bV, eE, pD float64
	_, _, _, _, _, _ = eI, eK, eL, jf, jp, ku
	aN = 0
	eF = m.G0
	b = eF - 5808
	m.G0 = b
	bW = -1
	e = aN
	f = aN
	bX = aN
ac:
	if bW == 1 {
		b6 = bX
		goto E
	}
	if 33030144 <= uint32(b+3680) {
		goto F
	}
	eG = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(eG-(b+3680)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	Fn390(m, b+3680)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
F:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	eI = 0
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	eJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if bY < eJ {
		b3 = bZ
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	eK = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	if b0 <= aO {
		b1 = aO
		goto ad
	}
	aP = aO
ae:
	if aP != 0 {
		goto af
	}
	I = 8
ag:
	if I < b0 {
		aP = I
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = I
	b1 = I
ad:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[26]))
	b2 = Fn386(m, eM, b1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = b2
	if b2 != 0 {
		goto ah
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	m.G0 = b + 5808
	return
ai:
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = kv + -1
	goto H
b:
	goto ai
a:
	kp = int32(m.ExcTag)
	pc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kp == 0 {
		goto aj
	}
	m.ExcPending = 1
ak:
	return
E:
	if b6 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kx
	Fn1867(m, b+3648, b+2008, 80136, 1097976)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cQ
	Fn1867(m, b+3232, b+1992, 83240, 1098048)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aD
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	if 1 < uint64(aD+-1) {
		goto am
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto I
	}
	goto b
G:
	eO = *(*int32)(unsafe.Add(a, _consts[26]))
	b4 = eO + b3*164 + -164
	b5 = b + 2076
	if b5 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = 0
	goto E
ah:
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	b3 = eN
	goto G
af:
	I = aP << 1
	goto ag
an:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	o = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	jp = base.B2i32(o&-129 != 67)
	if o&-129 != 67 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	z = base.I32_trunc_sat_f64_u(F)
	jq = *(*int32)(unsafe.Add(a, _consts[27]))
	if jq != z {
		goto ap
	}
	jr = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = jr
ap:
	js = *(*int32)(unsafe.Add(a, _consts[29]))
	if js != z {
		goto aq
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = jt
aq:
	ju = *(*int32)(unsafe.Add(a, _consts[31]))
	if ju != z {
		goto ar
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jv
ar:
	jw = *(*int32)(unsafe.Add(a, _consts[33]))
	if jw != z {
		goto as
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = jx
as:
	jy = *(*int32)(unsafe.Add(a, _consts[35]))
	if jy != z {
		goto at
	}
	jz = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = jz
at:
	jA = *(*int32)(unsafe.Add(a, _consts[37]))
	if jA != z {
		goto au
	}
	jB = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jB
au:
	jC = *(*int32)(unsafe.Add(a, _consts[39]))
	if jC != z {
		goto av
	}
	jD = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = jD
av:
	jE = *(*int32)(unsafe.Add(a, _consts[41]))
	if jE != z {
		goto aw
	}
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = jF
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = F
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oT
	ba = b + 136
	bH = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if bH != 1 {
		goto ay
	}
	eC = *(*float64)(unsafe.Add(a, uint32(ba)))
	eD = float64(0)
	av = base.F64_gt(eC, eD) | base.F64_lt(eC, eD)
i:
	if av == 0 {
		goto j
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = oV
	if o&-129 != 67 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	A = base.I32_trunc_sat_f64_u(F)
	jJ = *(*int32)(unsafe.Add(a, _consts[27]))
	if jJ != A {
		goto az
	}
	jK = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = jK
az:
	jL = *(*int32)(unsafe.Add(a, _consts[29]))
	if jL != A {
		goto aA
	}
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = jM
aA:
	jN = *(*int32)(unsafe.Add(a, _consts[31]))
	if jN != A {
		goto aB
	}
	jO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jO
aB:
	jP = *(*int32)(unsafe.Add(a, _consts[33]))
	if jP != A {
		goto aC
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = jQ
aC:
	jR = *(*int32)(unsafe.Add(a, _consts[35]))
	if jR != A {
		goto aD
	}
	jS = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = jS
aD:
	jT = *(*int32)(unsafe.Add(a, _consts[37]))
	if jT != A {
		goto aE
	}
	jU = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = jU
aE:
	jV = *(*int32)(unsafe.Add(a, _consts[39]))
	if jV != A {
		goto aF
	}
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = jW
aF:
	jX = *(*int32)(unsafe.Add(a, _consts[41]))
	if jX != A {
		goto k
	}
	jY = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = jY
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	cu = b + 2224
	jZ = 2
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[2]))))
	bb = cv * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if uint32(j0) <= uint32(aw) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[3]))) = aw + cw
	j1 = *(*int32)(unsafe.Add(a, _consts[5]))
	j2 = 7
	*(*uint8)(unsafe.Add(a, uint32(j1+int32(uint32(aw)>>4)))) = uint8(j2)
	ax = aw
aH:
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cu))) = base.F64_convert_i32_u(ax)
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = j5 + ax
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(jZ)
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(j4)
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 65536
	cx = ax + 16
	cy = 2147483647
	if uint32(cx) < uint32(cy) {
		goto aI
	}
	cz = cy
aJ:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cz
	oY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = oZ
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	pD = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	az = cA + base.I32_trunc_sat_f64_u(pD)
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = F
	j6 = 1
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(j6)
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[45])))
	if cB != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	j7 = 0
	j8 = m.G0
	B = j8 - 32
	m.G0 = B
	j9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[46])))
	bc = Fn1828(m, L, L)
	a = m.M
	cC = L << 3
	if cC == j7 {
		goto aL
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	ka = *(*int32)(unsafe.Add(a, uint32(bd+bc)+4))
	base.MemoryCopy(m, bd+ka, bd+83640, cC)
aL:
	if L < 1 {
		goto aM
	}
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[0]))
	be = 83640
	bf = kb
	bg = kc
aN:
	dQ = *(*int64)(unsafe.Add(a, uint32(bg+be)))
	if dQ&-8796093022208 != -1618481116086272 {
		cD = bg
		goto aO
	}
	kd = Fn1837(m, base.I32_wrap_i64(dQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = base.F64_convert_i32_u(kd)
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dR
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dR
	o0 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = o0
	Fn1834(m, bc, bf, B)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = ke
aO:
	cE = bf + 1
	if L != cE {
		be = be + 8
		bf = cE
		bg = cD
		goto aN
	}
aM:
	m.G0 = B + 32
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dS
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dS
	Fn721(m, b+2192, b+120, 1055208, b+104)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
aP:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o7
	Fn1159(m, b+2176, b+88, b+72, b+56)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto b
al:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = jg + -1
	oK = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = oK
	oL = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	co = b + 2096
	jh = 2
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[2]))))
	a9 = cp * 12
	as = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	ji = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	if uint32(ji) <= uint32(as) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3]))) = as + cq
	jj = *(*int32)(unsafe.Add(a, _consts[5]))
	jk = 7
	*(*uint8)(unsafe.Add(a, uint32(jj+int32(uint32(as)>>4)))) = uint8(jk)
	at = as
aR:
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_convert_i32_u(at)
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	au = jn + at
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(jh)
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(jm)
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = 65536
	cr = at + 16
	cs = 2147483647
	if uint32(cr) < uint32(cs) {
		goto aS
	}
	ct = cs
aT:
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ct
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	oO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dO
	Fn209(m, b+2080, l1, b+2056, b+2040, b+2024)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kB
	Fn1867(m, b+3216, b+1960, 80168, 1098120)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aE
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aE
	if 1 < uint64(aE+-1) {
		goto aU
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) == 1 {
		goto J
	}
	goto b
am:
	if aD == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kz
	aQ = b + 1976
	bk = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if bk != 1 {
		goto aV
	}
	dY = *(*float64)(unsafe.Add(a, uint32(aQ)))
	dZ = float64(0)
	W = base.F64_gt(dY, dZ) | base.F64_lt(dY, dZ)
l:
	if W == 0 {
		goto b
	}
	goto I
aV:
	bI = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if bk&-129 == 67 {
		eR = 0
		eS = *(*int32)(unsafe.Add(a, _consts[0]))
		eT = *(*int32)(unsafe.Add(a, uint32(eS+base.I32_trunc_sat_f64_u(bI))))
		W = base.B2i32(eT != eR)
		goto l
	}
	if bk == 4 {
		W = base.F64_ne(bI, float64(0))
		goto l
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(bI) != 0)
	goto l
J:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if eY != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	Fn1758(m, 42, 67216)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
aU:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kD
	aR = b + 1944
	bl = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bl != 1 {
		goto aX
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(aR)))
	d3 = float64(0)
	X = base.F64_gt(d2, d3) | base.F64_lt(d2, d3)
m:
	if X == 0 {
		goto b
	}
	goto J
aX:
	bJ = *(*float64)(unsafe.Add(a, uint32(aR)))
	if bl&-129 == 67 {
		eV = 0
		eW = *(*int32)(unsafe.Add(a, _consts[0]))
		eX = *(*int32)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(bJ))))
		X = base.B2i32(eX != eV)
		goto m
	}
	if bl == 4 {
		X = base.F64_ne(bJ, float64(0))
		goto m
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bJ) != 0)
	goto m
aW:
	cT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cT
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cT
	Fn529(m, b+3200, b+1928, 80168, b+1912, 1098192, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kJ
	Fn1867(m, b+3168, b+1896, 80496, 1098264)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kL
	Fn1867(m, b+3152, b+1880, 82504, 1098336)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bm
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kM
	if 1 < uint64(bm+-1) {
		goto aY
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto K
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ld
	Fn1867(m, b+3056, b+1688, 82520, 1098480)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aG
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aG
	if 1 < uint64(aG+-1) {
		goto aZ
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto L
	}
f:
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(c8+-1) {
		goto a0
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		goto n
	}
	j = e
	k = f
	goto c
K:
	R = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	C = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if C&-129 != 67 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	p = base.I32_trunc_sat_f64_u(R)
	e6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e6 != p {
		goto a1
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = e7
a1:
	e8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e8 != p {
		goto a2
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = e9
a2:
	fa = *(*int32)(unsafe.Add(a, _consts[31]))
	if fa != p {
		goto a3
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = fb
a3:
	fc = *(*int32)(unsafe.Add(a, _consts[33]))
	if fc != p {
		goto a4
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = fd
a4:
	fe = *(*int32)(unsafe.Add(a, _consts[35]))
	if fe != p {
		goto a5
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = ff
a5:
	fg = *(*int32)(unsafe.Add(a, _consts[37]))
	if fg != p {
		goto a6
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fh
a6:
	fi = *(*int32)(unsafe.Add(a, _consts[39]))
	if fi != p {
		goto a7
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = fj
a7:
	fk = *(*int32)(unsafe.Add(a, _consts[41]))
	if fk != p {
		goto M
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = fl
M:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = C
	if 1 < uint64(C+-1) {
		goto a8
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto N
	}
	N = C
	aK = R
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kZ
	Fn1867(m, b+3088, b+1768, 82504, 1098408)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bp
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k0
	if N&4294967167 != 67 {
		goto a9
	}
	if bp&4294967167 != 67 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k4
	Fn1843(m, b+3536, b+1720, b+1704)
	a = m.M
O:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c1
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lb
	if c1&-129 != 67 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	pe = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	r = base.I32_trunc_sat_f64_u(pe)
	fI = *(*int32)(unsafe.Add(a, _consts[27]))
	if fI != r {
		goto ba
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = fJ
ba:
	fK = *(*int32)(unsafe.Add(a, _consts[29]))
	if fK != r {
		goto bb
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = fL
bb:
	fM = *(*int32)(unsafe.Add(a, _consts[31]))
	if fM != r {
		goto bc
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = fN
bc:
	fO = *(*int32)(unsafe.Add(a, _consts[33]))
	if fO != r {
		goto bd
	}
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = fP
bd:
	fQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if fQ != r {
		goto be
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = fR
be:
	fS = *(*int32)(unsafe.Add(a, _consts[37]))
	if fS != r {
		goto bf
	}
	fT = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fT
bf:
	fU = *(*int32)(unsafe.Add(a, _consts[39]))
	if fU != r {
		goto bg
	}
	fV = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = fV
bg:
	fW = *(*int32)(unsafe.Add(a, _consts[41]))
	if fW != r {
		goto bh
	}
	fX = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = fX
bh:
	goto e
aY:
	if bm == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kO
	aS = b + 1864
	bn = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if bn != 1 {
		goto bi
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(aS)))
	d7 = float64(0)
	Y = base.F64_gt(d6, d7) | base.F64_lt(d6, d7)
q:
	if Y == 0 {
		goto e
	}
	goto K
bi:
	bK = *(*float64)(unsafe.Add(a, uint32(aS)))
	if bn&-129 == 67 {
		e3 = 0
		e4 = *(*int32)(unsafe.Add(a, _consts[0]))
		e5 = *(*int32)(unsafe.Add(a, uint32(e4+base.I32_trunc_sat_f64_u(bK))))
		Y = base.B2i32(e5 != e3)
		goto q
	}
	if bn == 4 {
		Y = base.F64_ne(bK, float64(0))
		goto q
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0)
	goto q
N:
	if C&4294967167 != 67 {
		goto bj
	}
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cX
	cY = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cX
	Fn1843(m, b+3552, b+1800, b+1784)
	a = m.M
bk:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kX
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aF
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if aF&-129 != 67 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	q = base.I32_trunc_sat_f64_u(bM)
	fq = *(*int32)(unsafe.Add(a, _consts[27]))
	if fq != q {
		goto bl
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = fr
bl:
	fs = *(*int32)(unsafe.Add(a, _consts[29]))
	if fs != q {
		goto bm
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ft
bm:
	fu = *(*int32)(unsafe.Add(a, _consts[31]))
	if fu != q {
		goto bn
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = fv
bn:
	fw = *(*int32)(unsafe.Add(a, _consts[33]))
	if fw != q {
		goto bo
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = fx
bo:
	fy = *(*int32)(unsafe.Add(a, _consts[35]))
	if fy != q {
		goto bp
	}
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = fz
bp:
	fA = *(*int32)(unsafe.Add(a, _consts[37]))
	if fA != q {
		goto bq
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fB
bq:
	fC = *(*int32)(unsafe.Add(a, _consts[39]))
	if fC != q {
		goto br
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = fD
br:
	fE = *(*int32)(unsafe.Add(a, _consts[41]))
	if fE != q {
		goto P
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = fF
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bM
	N = aF
	aK = bM
	goto o
a8:
	if C == 0 {
		N = C
		aK = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kQ
	aT = b + 1848
	bo = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bo != 1 {
		goto bs
	}
	ea = *(*float64)(unsafe.Add(a, uint32(aT)))
	eb = float64(0)
	Z = base.F64_gt(ea, eb) | base.F64_lt(ea, eb)
r:
	if Z == 0 {
		N = C
		aK = R
		goto o
	}
	goto N
bs:
	bL = *(*float64)(unsafe.Add(a, uint32(aT)))
	if bo&-129 == 67 {
		fm = 0
		fn = *(*int32)(unsafe.Add(a, _consts[0]))
		fo = *(*int32)(unsafe.Add(a, uint32(fn+base.I32_trunc_sat_f64_u(bL))))
		Z = base.B2i32(fo != fm)
		goto r
	}
	if bo == 4 {
		Z = base.F64_ne(bL, float64(0))
		goto r
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0)
	goto r
bj:
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cZ
	c0 = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cZ
	Fn845(m, b+3120, b+1832, b+1816)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kW
	goto bk
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = k8
	Fn845(m, b+3072, b+1752, b+1736)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = la
	goto O
a9:
	if N != 1 {
		goto p
	}
	if bp != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	pd = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_add(aK, pd)
	goto O
L:
	S = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	D = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if D&-129 != 67 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	s = base.I32_trunc_sat_f64_u(S)
	f2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if f2 != s {
		goto bt
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = f3
bt:
	f4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if f4 != s {
		goto bu
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = f5
bu:
	f6 = *(*int32)(unsafe.Add(a, _consts[31]))
	if f6 != s {
		goto bv
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = f7
bv:
	f8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if f8 != s {
		goto bw
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = f9
bw:
	ga = *(*int32)(unsafe.Add(a, _consts[35]))
	if ga != s {
		goto bx
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = gb
bx:
	gc = *(*int32)(unsafe.Add(a, _consts[37]))
	if gc != s {
		goto by
	}
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gd
by:
	ge = *(*int32)(unsafe.Add(a, _consts[39]))
	if ge != s {
		goto bz
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = gf
bz:
	gg = *(*int32)(unsafe.Add(a, _consts[41]))
	if gg != s {
		goto Q
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = gh
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = D
	if 1 < uint64(D+-1) {
		goto bA
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto R
	}
	O = D
	aL = S
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ls
	Fn1867(m, b+2976, b+1576, 82520, 1098552)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bs
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lt
	if O&4294967167 != 67 {
		goto bB
	}
	if bs&4294967167 != 67 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lx
	Fn1843(m, b+2960, b+1528, b+1512)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lz
S:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c7
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lG
	if c7&-129 != 67 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	pg = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	u = base.I32_trunc_sat_f64_u(pg)
	gF = *(*int32)(unsafe.Add(a, _consts[27]))
	if gF != u {
		goto bC
	}
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = gG
bC:
	gH = *(*int32)(unsafe.Add(a, _consts[29]))
	if gH != u {
		goto bD
	}
	gI = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = gI
bD:
	gJ = *(*int32)(unsafe.Add(a, _consts[31]))
	if gJ != u {
		goto bE
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = gK
bE:
	gL = *(*int32)(unsafe.Add(a, _consts[33]))
	if gL != u {
		goto bF
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = gM
bF:
	gN = *(*int32)(unsafe.Add(a, _consts[35]))
	if gN != u {
		goto bG
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = gO
bG:
	gP = *(*int32)(unsafe.Add(a, _consts[37]))
	if gP != u {
		goto bH
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gQ
bH:
	gR = *(*int32)(unsafe.Add(a, _consts[39]))
	if gR != u {
		goto bI
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = gS
bI:
	gT = *(*int32)(unsafe.Add(a, _consts[41]))
	if gT != u {
		goto bJ
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = gU
bJ:
	goto f
aZ:
	if aG == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	le = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lf
	aU = b + 1672
	bq = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if bq != 1 {
		goto bK
	}
	ee = *(*float64)(unsafe.Add(a, uint32(aU)))
	ef = float64(0)
	aa = base.F64_gt(ee, ef) | base.F64_lt(ee, ef)
u:
	if aa == 0 {
		goto f
	}
	goto L
bK:
	bN = *(*float64)(unsafe.Add(a, uint32(aU)))
	if bq&-129 == 67 {
		fZ = 0
		f0 = *(*int32)(unsafe.Add(a, _consts[0]))
		f1 = *(*int32)(unsafe.Add(a, uint32(f0+base.I32_trunc_sat_f64_u(bN))))
		aa = base.B2i32(f1 != fZ)
		goto u
	}
	if bq == 4 {
		aa = base.F64_ne(bN, float64(0))
		goto u
	}
	aa = base.B2i32(base.I32_trunc_sat_f64_u(bN) != 0)
	goto u
R:
	if D&4294967167 != 67 {
		goto bL
	}
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c3
	c4 = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	li = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c3
	Fn1843(m, b+3040, b+1608, b+1592)
	a = m.M
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ll
bM:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lq
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aH
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if aH&-129 != 67 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	t = base.I32_trunc_sat_f64_u(bP)
	gm = *(*int32)(unsafe.Add(a, _consts[27]))
	if gm != t {
		goto bN
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = gn
bN:
	gp = *(*int32)(unsafe.Add(a, _consts[29]))
	if gp != t {
		goto bO
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = gq
bO:
	gr = *(*int32)(unsafe.Add(a, _consts[31]))
	if gr != t {
		goto bP
	}
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = gs
bP:
	gt = *(*int32)(unsafe.Add(a, _consts[33]))
	if gt != t {
		goto bQ
	}
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = gu
bQ:
	gv = *(*int32)(unsafe.Add(a, _consts[35]))
	if gv != t {
		goto bR
	}
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = gw
bR:
	gx = *(*int32)(unsafe.Add(a, _consts[37]))
	if gx != t {
		goto bS
	}
	gy = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gy
bS:
	gz = *(*int32)(unsafe.Add(a, _consts[39]))
	if gz != t {
		goto bT
	}
	gA = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = gA
bT:
	gB = *(*int32)(unsafe.Add(a, _consts[41]))
	if gB != t {
		goto T
	}
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = gC
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = bP
	O = aH
	aL = bP
	goto s
bA:
	if D == 0 {
		O = D
		aL = S
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lh
	aV = b + 1656
	br = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if br != 1 {
		goto bU
	}
	ei = *(*float64)(unsafe.Add(a, uint32(aV)))
	ej = float64(0)
	ab = base.F64_gt(ei, ej) | base.F64_lt(ei, ej)
v:
	if ab == 0 {
		O = D
		aL = S
		goto s
	}
	goto R
bU:
	bO = *(*float64)(unsafe.Add(a, uint32(aV)))
	if br&-129 == 67 {
		gi = 0
		gj = *(*int32)(unsafe.Add(a, _consts[0]))
		gk = *(*int32)(unsafe.Add(a, uint32(gj+base.I32_trunc_sat_f64_u(bO))))
		ab = base.B2i32(gk != gi)
		goto v
	}
	if br == 4 {
		ab = base.F64_ne(bO, float64(0))
		goto v
	}
	ab = base.B2i32(base.I32_trunc_sat_f64_u(bO) != 0)
	goto v
bL:
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c5
	c6 = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c5
	Fn845(m, b+3008, b+1640, b+1624)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lp
	goto bM
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lD
	Fn845(m, b+2944, b+1560, b+1544)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lF
	goto S
bB:
	if O != 1 {
		goto t
	}
	if bs != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
	pf = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_add(aL, pf)
	goto S
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lK
	Fn1867(m, b+2928, b+1480, 82544, 1098624)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = da
	Fn1182(m, b+3520, b+1464)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lM
	Fn1168(m, b+3504, b+1448)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = ad + l1
	l = e
	n = f
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lO
	Fn1867(m, b+2912, b+1432, 80184, 1098696)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = db
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 0
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = dc
	if db != dc {
		goto bW
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_gt(ph, float64(0)) == 0 {
		j = l
		k = n
		goto c
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lV
	Fn1867(m, b+3584, b+1384, 4384, 1098768)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(dd+-1) {
		goto bY
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		j = l
		k = n
		goto c
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lZ
	Fn1867(m, b+2896, b+1352, 4392, 1098840)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = df
	Fn1867(m, b+3568, b+1336, 82560, 1098912)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l5
	Fn1182(m, b+3488, b+1320)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l7
	Fn1168(m, b+3472, b+1304)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	g = l
	c = n
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l9
	Fn1867(m, b+2880, b+1288, 80184, 1098984)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dg
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 0
	dh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dh
	if dg != dh {
		goto b0
	}
	pi = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.F64_gt(pi, float64(0)) != 0 {
		goto V
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = oH
	Fn1168(m, b+2240, b+1208)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = oJ
	l = g
	n = c
	goto bV
a0:
	if c8 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = f
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lI
	aW = b + 1496
	bt = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if bt != 1 {
		goto b1
	}
	em = *(*float64)(unsafe.Add(a, uint32(aW)))
	en = float64(0)
	ac = base.F64_gt(em, en) | base.F64_lt(em, en)
x:
	if ac != 0 {
		j = e
		k = f
		goto c
	}
	goto n
b1:
	bQ = *(*float64)(unsafe.Add(a, uint32(aW)))
	if bt&-129 == 67 {
		gV = 0
		gW = *(*int32)(unsafe.Add(a, _consts[0]))
		gX = *(*int32)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(bQ))))
		ac = base.B2i32(gX != gV)
		goto x
	}
	if bt == 4 {
		ac = base.F64_ne(bQ, float64(0))
		goto x
	}
	ac = base.B2i32(base.I32_trunc_sat_f64_u(bQ) != 0)
	goto x
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lT
	g2 = Fn1862(m, b+1416, b+1400)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != -1 {
		j = l
		k = n
		goto c
	}
	goto bX
bY:
	if dd == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = n
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lX
	aX = b + 1368
	bu = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bu != 1 {
		goto b2
	}
	eq = *(*float64)(unsafe.Add(a, uint32(aX)))
	er = float64(0)
	af = base.F64_gt(eq, er) | base.F64_lt(eq, er)
y:
	if af != 0 {
		j = l
		k = n
		goto c
	}
	goto U
b2:
	bR = *(*float64)(unsafe.Add(a, uint32(aX)))
	if bu&-129 == 67 {
		g5 = 0
		g6 = *(*int32)(unsafe.Add(a, _consts[0]))
		g7 = *(*int32)(unsafe.Add(a, uint32(g6+base.I32_trunc_sat_f64_u(bR))))
		af = base.B2i32(g7 != g5)
		goto y
	}
	if bu == 4 {
		af = base.F64_ne(bR, float64(0))
		goto y
	}
	af = base.B2i32(base.I32_trunc_sat_f64_u(bR) != 0)
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mg
	Fn1867(m, b+2864, b+1240, 4384, 1099056)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bv
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mh
	if 1 < uint64(bv+-1) {
		goto b3
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto w
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ml
	Fn1867(m, b+2848, b+1192, 4392, 1099128)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = by
	Fn1867(m, b+2832, b+1176, 67200, 1099200)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	Fn1867(m, b+2816, b+1160, 80928, 1099272)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mn
	Fn1867(m, b+2800, b+1144, 67200, 1099344)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	Fn1867(m, b+2784, b+1128, 80928, 1099488)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mp
	Fn1867(m, b+2768, b+1112, 71168, 1099560)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dm
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	pj = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ms
	Fn1867(m, b+3376, b+1096, 71256, 1099632)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	pk = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mv
	Fn1867(m, b+2752, b+1080, 71384, 1099704)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	pl = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = my
	Fn1867(m, b+3360, b+1064, 68104, 1099776)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	pm = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mB
	Fn1867(m, b+3344, b+1048, 71272, 1099848)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	pn = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mE
	Fn1867(m, b+2736, b+1032, 71536, 1099920)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dn
	ew = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mG
	Fn1867(m, b+3312, b+1016, 71592, 1099992)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	b7 = b + 3280
	hv = 7
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[2]))))
	aZ = b8 * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	hw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	if uint32(hw) <= uint32(ah) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3]))) = ah + b9
	hx = *(*int32)(unsafe.Add(a, _consts[5]))
	hy = 7
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(ah)>>4)))) = uint8(hy)
	ai = ah
b5:
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_convert_i32_u(ai)
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = hB + ai
	*(*uint16)(unsafe.Add(a, uint32(aj)+2)) = uint16(hv)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(hA)
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = 65536
	ca = ai + 16
	cb = 2147483647
	if uint32(ca) < uint32(cb) {
		goto b6
	}
	cc = cb
b7:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cc
	po = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	i = ad + base.I32_trunc_sat_f64_u(po)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = pk
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dm)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = pj
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = pl
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(mt)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = pm
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(mw)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = pn
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(mz)
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = ew
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(mC)
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(dn)
	pp = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(i)+72)) = pp
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*uint8)(unsafe.Add(a, uint32(i)+22)) = uint8(mJ)
	hC = 7
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(hC)
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	if cd != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	hD = 0
	hE = m.G0
	v = hE - 32
	m.G0 = v
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[55])))
	a0 = Fn1828(m, J, J)
	a = m.M
	ce = J << 3
	if ce == hD {
		goto b9
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	hG = *(*int32)(unsafe.Add(a, uint32(a1+a0)+4))
	base.MemoryCopy(m, a1+hG, a1+83560, ce)
b9:
	if J < 1 {
		goto ca
	}
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = 83560
	a3 = hH
	a4 = hI
cb:
	do = *(*int64)(unsafe.Add(a, uint32(a4+a2)))
	if do&-8796093022208 != -1618481116086272 {
		cf = a4
		goto cc
	}
	hJ = Fn1837(m, base.I32_wrap_i64(do))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(hJ)
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dp
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dp
	mK = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = mK
	Fn1834(m, a0, a3, v)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = hK
cc:
	cg = a3 + 1
	if J != cg {
		a2 = a2 + 8
		a3 = cg
		a4 = cf
		goto cb
	}
ca:
	m.G0 = v + 32
	dq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dq
	Fn721(m, b+2704, b+1000, 1055136, b+984)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
cd:
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dr
	ds = 4679635837023944704
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dr
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mR
	Fn270(m, b+3392, l1, b+968, b+952, b+936)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	if hN != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto d
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = me
	hd = Fn1862(m, b+1272, b+1256)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd != -1 {
		goto w
	}
	goto V
b3:
	if bv == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mj
	aY = b + 1224
	bw = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	if bw != 1 {
		goto cf
	}
	eu = *(*float64)(unsafe.Add(a, uint32(aY)))
	ev = float64(0)
	ag = base.F64_gt(eu, ev) | base.F64_lt(eu, ev)
z:
	if ag != 0 {
		goto w
	}
	goto W
cf:
	bS = *(*float64)(unsafe.Add(a, uint32(aY)))
	if bw&-129 == 67 {
		hg = 0
		hh = *(*int32)(unsafe.Add(a, _consts[0]))
		hi = *(*int32)(unsafe.Add(a, uint32(hh+base.I32_trunc_sat_f64_u(bS))))
		ag = base.B2i32(hi != hg)
		goto z
	}
	if bw == 4 {
		ag = base.F64_ne(bS, float64(0))
		goto z
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(bS) != 0)
	goto z
b4:
	hz = Fn1760(m, b9, 7)
	a = m.M
	ai = hz
	goto b5
b6:
	cc = ca
	goto b7
b8:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(cd)
	goto cd
ce:
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dt
	du = 4680246615733174272
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dt
	Fn807(m, b+3296, b+920, b+904, 914141616)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if base.I32_wrap_i64(bD) != 72 {
		goto cg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	pq = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	hQ = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(pq))))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(hQ)
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	pr = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_add(pr, float64(2))
ci:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if mZ != 1 {
		goto cj
	}
	ch = b + 3296
ck:
	ps = *(*float64)(unsafe.Add(a, uint32(ch)))
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if m2 != 1 {
		goto cl
	}
	ci = b + 3248
cm:
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	pt = *(*float64)(unsafe.Add(a, uint32(ci)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_sub(ps, pt)
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dy
	Fn529(m, b+2624, b+808, 80184, b+792, 1100064, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = m9
	pu = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.F64_ge(pu, float64(0)) == 0 {
		j = g
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	na = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nb
	Fn1867(m, b+2560, b+776, 80472, 1100136)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dA
	Fn1867(m, b+2544, b+760, 71296, 1100208)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dB
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nc
	nd = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nd
	pv = *(*float64)(unsafe.Add(a, uint32(ae)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = pv
	dC = dB & 4294967295
	hY = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if hY != 1 {
		goto cn
	}
	cj = base.I32_wrap_i64(dC)
	if cj == 72 {
		goto co
	}
	if cj != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto d
cq:
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dw
	dx = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dw
	Fn1037(m, b+3248, b+872, b+856)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto ci
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mV
	Fn1167(m, b+2656, b+888)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dv
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mW
	if dv != 1 {
		goto cq
	}
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = m1
	Fn489(m, b+2592, b+840)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ch = b + 2592
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = m4
	Fn489(m, b+2576, b+824)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ci = b + 2576
	goto cm
g:
	G = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	E = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if E&-129 != 67 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	w = base.I32_trunc_sat_f64_u(G)
	h4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if h4 != w {
		goto cs
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = h5
cs:
	h6 = *(*int32)(unsafe.Add(a, _consts[29]))
	if h6 != w {
		goto ct
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = h7
ct:
	h8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if h8 != w {
		goto cu
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = h9
cu:
	ia = *(*int32)(unsafe.Add(a, _consts[33]))
	if ia != w {
		goto cv
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ib
cv:
	ic = *(*int32)(unsafe.Add(a, _consts[35]))
	if ic != w {
		goto cw
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = id
cw:
	ie = *(*int32)(unsafe.Add(a, _consts[37]))
	if ie != w {
		goto cx
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = ig
cx:
	ih = *(*int32)(unsafe.Add(a, _consts[39]))
	if ih != w {
		goto cy
	}
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = ii
cy:
	ij = *(*int32)(unsafe.Add(a, _consts[41]))
	if ij != w {
		goto cz
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ik
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = G
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nB
	a6 = b + 584
	bE = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if bE != 1 {
		goto cB
	}
	ey = *(*float64)(unsafe.Add(a, uint32(a6)))
	ez = float64(0)
	al = base.F64_gt(ey, ez) | base.F64_lt(ey, ez)
A:
	if al == 0 {
		Q = E
		aM = G
		goto B
	}
cC:
	if E&4294967167 != 67 {
		goto cD
	}
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dD
	dE = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	Fn1843(m, b+2480, b+536, b+520)
	a = m.M
	nE = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	px = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	P = nE
	U = px
cE:
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = P
	if P&-129 != 67 {
		Q = P
		aM = U
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	x = base.I32_trunc_sat_f64_u(U)
	ip = *(*int32)(unsafe.Add(a, _consts[27]))
	if ip != x {
		goto cF
	}
	iq = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = iq
cF:
	ir = *(*int32)(unsafe.Add(a, _consts[29]))
	if ir != x {
		goto cG
	}
	is = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = is
cG:
	it = *(*int32)(unsafe.Add(a, _consts[31]))
	if it != x {
		goto cH
	}
	iu = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iu
cH:
	iv = *(*int32)(unsafe.Add(a, _consts[33]))
	if iv != x {
		goto cI
	}
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = iw
cI:
	ix = *(*int32)(unsafe.Add(a, _consts[35]))
	if ix != x {
		goto cJ
	}
	iy = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = iy
cJ:
	iz = *(*int32)(unsafe.Add(a, _consts[37]))
	if iz != x {
		goto cK
	}
	iA = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iA
cK:
	iB = *(*int32)(unsafe.Add(a, _consts[39]))
	if iB != x {
		goto cL
	}
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = iC
cL:
	iD = *(*int32)(unsafe.Add(a, _consts[41]))
	if iD != x {
		goto cM
	}
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = iE
cM:
	Q = P
	aM = U
B:
	if Q&4294967167 != 67 {
		goto cN
	}
	if bD&4294967167 != 67 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nL
	Fn1843(m, b+2416, b+472, b+456)
	a = m.M
	nM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	pz = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bF = nM
	bU = pz
cO:
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bF
	if bF&-129 != 67 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	y = base.I32_trunc_sat_f64_u(bU)
	iG = *(*int32)(unsafe.Add(a, _consts[27]))
	if iG != y {
		goto cP
	}
	iH = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = iH
cP:
	iI = *(*int32)(unsafe.Add(a, _consts[29]))
	if iI != y {
		goto cQ
	}
	iJ = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = iJ
cQ:
	iK = *(*int32)(unsafe.Add(a, _consts[31]))
	if iK != y {
		goto cR
	}
	iL = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iL
cR:
	iM = *(*int32)(unsafe.Add(a, _consts[33]))
	if iM != y {
		goto cS
	}
	iN = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = iN
cS:
	iO = *(*int32)(unsafe.Add(a, _consts[35]))
	if iO != y {
		goto cT
	}
	iP = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = iP
cT:
	iQ = *(*int32)(unsafe.Add(a, _consts[37]))
	if iQ != y {
		goto cU
	}
	iR = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iR
cU:
	iS = *(*int32)(unsafe.Add(a, _consts[39]))
	if iS != y {
		goto cV
	}
	iT = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = iT
cV:
	iU = *(*int32)(unsafe.Add(a, _consts[41]))
	if iU != y {
		goto C
	}
	iV = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = iV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nT
	Fn1867(m, b+2384, b+440, 80472, 1100280)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	Fn1867(m, b+2368, b+424, 71296, 1100352)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bG
	eA = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	V = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	nU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3432)))
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nW
	Fn1867(m, b+2352, b+408, 71168, 1100424)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if nX&4294967167 == 67 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nZ
	Fn1867(m, b+3328, b+392, 71256, 1100496)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if n0&4294967167 != 67 {
		goto cX
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	i0 = 2
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<1)+uint32(_consts[2]))))
	a7 = ck * 12
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3])))
	i1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	if uint32(i1) <= uint32(am) {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[3]))) = am + cl
	i2 = *(*int32)(unsafe.Add(a, _consts[5]))
	i3 = 72
	*(*uint8)(unsafe.Add(a, uint32(i2+int32(uint32(am)>>4)))) = uint8(i3)
	H = am
cZ:
	cm = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	an = i5 + H
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = i0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n2
	Fn1867(m, b+2336, b+376, 71168, 1100568)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dK
	Fn1834(m, H, 0, b+360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n4
	Fn1867(m, b+2320, b+344, 71256, 1100640)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	Fn1834(m, H, 1, b+328)
	a = m.M
	eB = base.F64_convert_i32_u(H)
	dN = 72
c0:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = eB
	if nU != 1 {
		goto c1
	}
	cn = base.I32_wrap_i64(bG)
	if cn == 72 {
		goto c2
	}
	if cn != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto d
cn:
	if dC != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto d
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nr
	Fn794(m, b+2512, b+632, b+616, b+600)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h = g
	goto g
co:
	pw = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	T = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if base.F64_gt(T, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(T, float64(4.294967296e+09)) == 0 {
		goto X
	}
	K = g
	ak = base.I32_trunc_sat_f64_u(T)
c5:
	if 2147483646 < uint32(ak) {
		goto Y
	}
	if base.F64_ne(T, base.F64_convert_i32_u(ak)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nf
	Fn1834(m, base.I32_trunc_sat_f64_u(pw), ak, b+648)
	a = m.M
	h = K
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	if base.F64_gt(T, float64(0)) != 0 {
		goto c6
	}
	a5 = 0
c7:
	K = a5
	ak = a5
	goto c5
c6:
	a5 = -1
	goto c7
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = K
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nl
	Fn794(m, b+2528, b+696, b+680, b+664)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h = K
	goto g
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nx
	Fn794(m, b+2496, b+744, b+728, b+712)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nz
	h = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nQ
	Fn845(m, b+2400, b+504, b+488)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	pB = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bF = nR
	bU = pB
	goto cO
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = E
	if 1 < uint64(E+-1) {
		goto c8
	}
	ex = float64(0)
	if base.F64_gt(G, ex)|base.F64_lt(G, ex) == 1 {
		goto cC
	}
	Q = E
	aM = G
	goto B
c8:
	if E == 0 {
		goto h
	}
	goto cA
cB:
	bT = *(*float64)(unsafe.Add(a, uint32(a6)))
	if bE&-129 == 67 {
		il = 0
		im = *(*int32)(unsafe.Add(a, _consts[0]))
		in = *(*int32)(unsafe.Add(a, uint32(im+base.I32_trunc_sat_f64_u(bT))))
		al = base.B2i32(in != il)
		goto A
	}
	if bE == 4 {
		al = base.F64_ne(bT, float64(0))
		goto A
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(bT) != 0)
	goto A
cD:
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dF
	dG = 4679435176151875584
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	Fn845(m, b+2448, b+568, b+552)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	py = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	P = nH
	U = py
	goto cE
cN:
	if Q != 1 {
		goto h
	}
	if bD != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	pA = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_add(aM, pA)
	goto C
cX:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(l1)
	n5 = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+416)))
	pC = *(*float64)(unsafe.Add(a, uint32(ae)+408))
	eB = pC
	dN = n5
	goto c0
cY:
	i4 = Fn1760(m, cl, 72)
	a = m.M
	H = i4
	goto cZ
D:
	oA = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oD
	Fn1168(m, b+2256, b+152)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = oF
	g = h
	c = aq
	goto bZ
c1:
	if base.I32_wrap_i64(bG) != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	Fn1758(m, 42, 67216)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto d
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = op
	Fn794(m, b+2288, b+200, b+184, b+168)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = or
	aq = c
	ar = b + 3296
	goto D
c2:
	if base.F64_gt(V, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	ao = c
	ap = base.I32_trunc_sat_f64_u(V)
da:
	if 2147483646 < uint32(ap) {
		goto aa
	}
	if base.F64_ne(V, base.F64_convert_i32_u(ap)) != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ao
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n7
	Fn1834(m, base.I32_trunc_sat_f64_u(eA), ap, b+216)
	a = m.M
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = n9
db:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = oj
	aq = ao
	ar = b + 3296
	goto D
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	if base.F64_gt(V, float64(0)) != 0 {
		goto dc
	}
	a8 = 0
dd:
	ao = a8
	ap = a8
	goto da
dc:
	a8 = -1
	goto dd
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = of
	Fn794(m, b+2304, b+264, b+248, b+232)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oh
	goto db
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = h
	os = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ox
	Fn794(m, b+2272, b+312, b+296, b+280)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oz
	aq = c
	ar = b + 3280
	goto D
aQ:
	jl = Fn1760(m, cq, 7)
	a = m.M
	at = jl
	goto aR
aS:
	ct = cr
	goto aT
j:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	cF = b + 2144
	kh = 2
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[2]))))
	bh = cG * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	ki = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	if uint32(ki) <= uint32(aA) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3]))) = aA + cH
	kj = *(*int32)(unsafe.Add(a, _consts[5]))
	kk = 7
	*(*uint8)(unsafe.Add(a, uint32(kj+int32(uint32(aA)>>4)))) = uint8(kk)
	aB = aA
df:
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cF))) = base.F64_convert_i32_u(aB)
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = kn + aB
	*(*uint16)(unsafe.Add(a, uint32(aC)+2)) = uint16(kh)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(km)
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = 65536
	cI = aB + 16
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto dg
	}
	cK = cJ
dh:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cK
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dU
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	Fn1159(m, b+2128, b+40, b+24, b+8)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto b
di:
	eE = float64(0)
	if base.F64_gt(F, eE)|base.F64_lt(F, eE) != 1 {
		goto j
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = oX
	goto k
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = o
	if uint64(o+-1) < 2 {
		goto di
	}
	if o == 0 {
		goto j
	}
	goto ax
ay:
	bV = *(*float64)(unsafe.Add(a, uint32(ba)))
	if bH&-129 == 67 {
		jG = 0
		jH = *(*int32)(unsafe.Add(a, _consts[0]))
		jI = *(*int32)(unsafe.Add(a, uint32(jH+base.I32_trunc_sat_f64_u(bV))))
		av = base.B2i32(jI != jG)
		goto i
	}
	if bH == 4 {
		av = base.F64_ne(bV, float64(0))
		goto i
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(bV) != 0)
	goto i
aG:
	j3 = Fn1760(m, cw, 7)
	a = m.M
	ax = j3
	goto aH
aI:
	cz = cx
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(cB)
	goto aP
de:
	kl = Fn1760(m, cH, 7)
	a = m.M
	aB = kl
	goto df
dg:
	cK = cI
	goto dh
aj:
	cL = int32(pc)
	m.G0 = b
	cM = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = b + 2076
	cO = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cO == 0 {
		goto ab
	}
	if cN == 0 {
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if kq == cN {
		goto dj
	}
	bj = 0
dk:
	if bj != 0 {
		kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		bW = bj
		e = kr
		f = ks
		bX = cM
		goto ac
	}
	Fn22(m, bi, cM)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	bj = cO
	goto dk
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d7, b, d8, d9, ea, eb, o, ec, ed, ee, an, ef, eg, eh, G, ei int32
	var h, aZ, ej, ek, a0, el, em, a1, en, a2, a3, a4, ao, H, eo, ep int32
	var eq, A, I, a5, er, a6, es, ap, a7, a8, et, eu, a9, ev, ew, ex int32
	var ey, ba, bb, bc, aq, J, ez, eA, eB, K, L, eC, bd, eD, eE, eF int32
	var eG, eH, be, bf, bg, ar, N, eI, eJ, eK, B, O, bh, eL, bi, eM int32
	var as, bj, bk, eN, eO, bl, eP, eQ, eR, eS, bm, bn, bo, at, P, eT int32
	var eU, eV, Q, R, eW, eX, bp, bq, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e, br, p, g, e7, e8, e9, fa, fb, au, fc, fd, bs, q, fe int32
	var ff, fg, fh, fi, fj, fk, fl, bt, r, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, bu, fx, fy, fz, fA, fB, bv, bw, av, S, fC, fD int32
	var fE, C, T, bx, fF, by, fG, aw, bz, bA, fH, fI, bB, fJ, fK, fL int32
	var fM, bC, bD, ax, U, fN, fO, fP, V, W, fQ, fR, fS, fT, fU, fV int32
	var bE, s, t, fW, fX, fY, fZ, f0, f1, f2, f3, bF, u, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, bG, v, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, bH, bI, ay, X, gm, gn, gp, D, Y, bJ, gq, bK, gr, az, bL int32
	var bM, gs, gt, bN, gu, gv, gw, gx, bO, bP, aA, Z, gy, gz, gA, aa int32
	var ab, gB, gC, gD, ac, gE, bQ, gF, bR, bS, gG, gH, gI, bT, gJ, gK int32
	var gL, bU, gM, gN, gO, gP, bV, bW, aB, ad, gQ, gR, gS, E, ae, bX int32
	var gT, bY, gU, aC, bZ, b0, gV, gW, b1, gX, gY, gZ, g0, b2, b3, aD int32
	var af, g1, g2, g3, ag, ah, g4, g5 int32
	var c, g6, g7, b4, g8, g9, b5, ha, hb, aE, hc, hd, aF, F, he, hf int64
	var hg, hh, hi, hj, b6, hk, hl, hm, hn, ho, hp, hq, b7, hr, hs, ht int64
	var b8, b9, ca, cb, cc, ai, cd, ce, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, aG, aH, cf, cg, hF, hG, hH, hI, ch, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, ci, cj, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, ck, cl, cm, cn, co, aj, cp, cq, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, aI, aJ, cr, cs, ik, il int64
	var im, in, ct, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, cu int64
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, cv, cw, cx, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, i8, cy, cz, cA, i9, ja, jb, jc, jd, je, jf int64
	var cB, jg, jh, ji, jj, jk, jl, jm, cC, cD, w, jn, aK, cE, jo, jp int64
	var aL, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, x, jO, jP, jQ, jR, jS, jT int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var cF, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int64
	var kp, cG, cH, cI, kq, kr, ks, kt, ku, kv, kw, kx, ky, cJ, cK, cL int64
	var kz, kA, kB, cM, cN, kC, kD, kE, kF, kG, kH, cO, kI, kJ, kK, kL int64
	var kM, kN, kO, cP, cQ, cR, cS, cT, ak, cU, cV, kP, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, kZ, aM, aN, cW, cX, k0, k1, k2, k3, cY, k4 int64
	var k5, k6, k7, k8, k9, la, lb, lc, cZ, ld, le, lf, lg, c0, c1, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, c2, c3, c4, lr, ls, lt, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, c5, c6, y int64
	var lI, aO, c7, lJ, lK, aP, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf int64
	var z, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int64
	var mv, mw, mx, my, mz, mA, mB, c8, mC, mD, mE, mF, c9, da, mG, mH int64
	var mI, mJ, mK, mL, db, dc, mM, dd, mN, mO, mP, mQ, mR, mS, mT, de int64
	var df, dg, dh, di, al, dj, dk, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, aQ, aR, dl, dm, m5, m6, m7, m8, dn, m9, na, nb, nc, nd int64
	var ne, nf, ng, nh, ni, nj, do, dp, dq, nk, nl, nm, nn, no, dr, np int64
	var nq, ds, nr, dt, du, ns, nt, dv, dw, dx, dy, dz, dA, dB, nu, dC int64
	var nv, dD, dE, nw, nx, dF, dG, dH, dI, dJ, ny, dK, dL, nz, dM, nA int64
	var nB, nC, nD, nE, dN, dO, dP, dQ, dR, am, dS, dT, nF, nG, nH, nI int64
	var nJ, nK, nL, nM, nN, nO, nP, aS, aT, dU, dV, nQ, nR, nS, nT, dW int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, dX int64
	var dY, aU, dZ, aV, d0, d1, d2, aW, n3, n4, n5, i, n6, j, n7, n8 float64
	var n9, oa, ob, d3, d, oc, od, oe, d4, of, aX, og, oh, oi, k, oj float64
	var ok, d5, f, ol, om, on, oo, d6, op, aY, oq, l, or, os, ot, ou float64
	var ov, n, ow float64
	_, _, _, _ = e7, e8, fW, fX
	d7 = m.G0
	b = d7 - 5504
	m.G0 = b
	if 33030144 <= uint32(b+3440) {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(d8-(b+3440)) < 131073 {
		goto t
	}
	Fn390(m, b+3440)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
t:
	c = 0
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
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g7
	Fn1867(m, b+5488, b+2672, 82592, 1127712)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b4
	dY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = dY
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g9
	Fn1867(m, b+5488, b+2656, 82608, 1127784)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = b5
	aU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = aU
	o = base.I32_wrap_i64(b5)
	if o != 72 {
		goto V
	}
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+base.I32_trunc_sat_f64_u(aU))))
	aV = base.F64_convert_i32_u(ed)
W:
	d0 = float64(0)
	if base.F64_gt(aV, d0)|base.F64_lt(aV, d0) == 1 {
		goto u
	}
b:
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g5 == 0 {
		goto X
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n2
Y:
	m.G0 = b + 5504
	return
a:
	return
u:
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if F != 72 {
		goto Z
	}
	ei = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	n3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = h + base.I32_trunc_sat_f64_u(n3)
	ej = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if ej == ei {
		goto aa
	}
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hh
	Fn1867(m, b+3344, b+2320, 68168, 1127856)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(l1)
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hj
	a0 = h + l1
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+480)))
	n4 = *(*float64)(unsafe.Add(a, uint32(a0)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b6
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hk
	Fn1867(m, b+3280, b+2304, 82624, 1127928)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hn
	Fn1159(m, b+3376, b+2288, b+2272, b+2256)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
ab:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = hA
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if ew == 0 {
		goto ac
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hE
	Fn1867(m, b+5488, b+2176, 68168, 1128072)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aG
	cf = 4680636392605220864
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aG
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hF
	Fn1159(m, b+5488, b+2160, b+2144, b+2128)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hI
ad:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = hP
	n6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = h + base.I32_trunc_sat_f64_u(n6)
	eD = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if eD == 0 {
		goto ae
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hT
	Fn1867(m, b+5488, b+2080, 68168, 1128144)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ci
	hU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hV
	Fn1867(m, b+3312, b+2064, 71312, 1128216)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hY
	Fn1159(m, b+5488, b+2048, b+2032, b+2016)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = h3
af:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ie
	eQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if eQ == 0 {
		goto ag
	}
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ij
	Fn1867(m, b+5488, b+1936, 68168, 1128360)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aI
	cr = 4680417589791293440
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aI
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ik
	Fn1159(m, b+5488, b+1920, b+1904, b+1888)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = in
ah:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = iu
	e = h
ai:
	br = base.I32_trunc_sat_f64_u(aU)
	p = e + br
	g = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	d3 = base.F64_convert_i32_u(br)
	e7 = base.B2i32(o != 72)
	e8 = base.B2i32(o&-129 != 67)
	d = float64(0)
v:
	if o != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(e9)
	au = b + 3376
w:
	oc = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(d, base.F64_add(oc, float64(-1))) == 0 {
		goto ak
	}
	if F != 72 {
		goto al
	}
	od = *(*float64)(unsafe.Add(a, uint32(l3)))
	fc = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(od))+12))
	if fc == 0 {
		goto am
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jm
	Fn1867(m, b+5488, b+1648, 68168, 1128432)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cC
	if o != 72 {
		goto an
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	q = base.I32_trunc_sat_f64_u(d)
ao:
	if 2147483646 < uint32(q) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(fe) <= uint32(q) {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ff) <= uint32(q) {
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int64)(unsafe.Add(a, uint32(e+fg+q<<3)))
	if w == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(w) {
		goto ap
	}
	aX = base.F64_reinterpret_i64(w)
	aL = 1
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = aX
i:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jI
	Fn1159(m, b+5488, b+1520, b+1504, b+1488)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jN
aq:
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nL
	ow = *(*float64)(unsafe.Add(a, uint32(l3)))
	gY = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ow))+12))
	if gY == 0 {
		goto ar
	}
	nM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nP
	Fn1867(m, b+5488, b+1312, 68168, 1128504)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aS
	dU = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dU
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aS
	nQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nQ
	Fn1159(m, b+5488, b+1296, b+1280, b+1264)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = nT
as:
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = n0
	d = base.F64_add(d, float64(1))
	goto v
at:
	if aE == 0 {
		goto b
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hd
	an = b + 2624
	aF = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aF != 1 {
		goto au
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(an)))
	d2 = float64(0)
	G = base.F64_gt(d1, d2) | base.F64_lt(d1, d2)
j:
	if G == 0 {
		goto b
	}
	goto u
V:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hb
	Fn1167(m, b+5488, b+2640)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dZ
	if 1 < uint64(aE+-1) {
		goto at
	}
	aV = dZ
	goto W
au:
	aW = *(*float64)(unsafe.Add(a, uint32(an)))
	if aF&-129 == 67 {
		ef = 0
		eg = *(*int32)(unsafe.Add(a, _consts[0]))
		eh = *(*int32)(unsafe.Add(a, uint32(eg+base.I32_trunc_sat_f64_u(aW))))
		G = base.B2i32(eh != ef)
		goto j
	}
	if aF == 4 {
		G = base.F64_ne(aW, float64(0))
		goto j
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aW) != 0)
	goto j
Z:
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iy
	Fn1867(m, b+5488, b+2608, 68168, 1267608)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(l1)
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = bp + l1
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+480)))
	n8 = *(*float64)(unsafe.Add(a, uint32(bq)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = iz
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cu
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iA
	Fn1867(m, b+3200, b+2592, 82624, 1267680)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iD
	Fn1159(m, b+3392, b+2576, b+2560, b+2544)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iK
	Fn1867(m, b+5488, b+2528, 68168, 1267752)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = n9
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cw
	cx = 4680636392605220864
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cv
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iM
	Fn1159(m, b+5488, b+2512, b+2496, b+2480)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iT
	Fn1867(m, b+5488, b+2464, 68168, 1267824)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = iU
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = oa
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iW
	Fn1867(m, b+3232, b+2448, 71312, 1267896)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iZ
	Fn1159(m, b+5488, b+2432, b+2416, b+2400)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i8
	Fn1867(m, b+5488, b+2384, 68168, 1267968)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = ob
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cz
	cA = 4680417589791293440
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cy
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ja
	Fn1159(m, b+5488, b+2368, b+2352, b+2336)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jd
	e = bp
	goto ai
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(l1)
	a1 = h + l1
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+480)))
	n5 = *(*float64)(unsafe.Add(a, uint32(a1)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b7
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hr
	Fn1867(m, b+3328, b+2240, 82624, 1128000)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	a3 = 72
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[2]))))
	ao = a2 * 12
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	eo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	if uint32(eo) <= uint32(H) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3]))) = H + a4
	ep = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(H)>>4)))) = uint8(a3)
	A = H
aw:
	I = h + A
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ht
	a5 = b + 2224
	i = *(*float64)(unsafe.Add(a, uint32(a5)))
	b8 = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto k
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ax
	}
	ca = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ca) {
		goto ay
	}
	cb = ca
az:
	ai = cb
A:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = eu + A
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	if ai == 0 {
		goto aA
	}
	cd = ai
aB:
	*(*int64)(unsafe.Add(a, uint32(a9+et)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(A)
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hu
	Fn804(m, b+5488, b+2208, b+2192)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hy
	goto ab
av:
	eq = Fn1760(m, a4, a3)
	a = m.M
	A = eq
	goto aw
k:
	ai = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto A
ax:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto k
	}
aC:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aD:
	ai = base.I64_extend_i32_u(a8) | -2212217395085312
	goto A
ay:
	cb = 9221120237041090560
	goto az
B:
	er = 0
	a6 = Fn1738(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = a6 + es
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(i, float64(0))
	if uint64(cc) < 4294967296 {
		goto aE
	}
	a7 = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a7
	a8 = a6
	goto aD
aE:
	a7 = 1
	goto aF
aA:
	cd = -2243003720663040
	goto aB
ac:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bb = 72
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[2]))))
	aq = ba * 12
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	ez = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	if uint32(ez) <= uint32(J) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3]))) = J + bc
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(J)>>4)))) = uint8(bb)
	K = J
aH:
	L = h + K
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = -536561674268832
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(K)
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hJ
	Fn804(m, b+5488, b+2112, b+2096)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hN
	goto ad
aG:
	eB = Fn1760(m, bc, bb)
	a = m.M
	K = eB
	goto aH
ae:
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h5
	Fn1867(m, b+3360, b+2000, 71312, 1128288)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	ar = be * 12
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	eI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	if uint32(eI) <= uint32(N) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3]))) = N + bg
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(N)>>4)))) = uint8(bf)
	B = N
aJ:
	O = h + B
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h7
	bh = b + 1984
	j = *(*float64)(unsafe.Add(a, uint32(bh)))
	ck = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto l
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aK
	}
	cm = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(cm) {
		goto aL
	}
	cn = cm
aM:
	aj = cn
C:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = eO + B
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if aj == 0 {
		goto aN
	}
	cp = aj
aO:
	*(*int64)(unsafe.Add(a, uint32(bl+eN)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(B)
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h8
	Fn804(m, b+5488, b+1968, b+1952)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ic
	goto af
aI:
	eK = Fn1760(m, bg, bf)
	a = m.M
	B = eK
	goto aJ
l:
	aj = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto C
aK:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto l
	}
aP:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aQ:
	aj = base.I64_extend_i32_u(bk) | -2212217395085312
	goto C
aL:
	cn = 9221120237041090560
	goto aM
D:
	eL = 0
	bi = Fn1738(m, eL, 4)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bi + eM
	co = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(j, float64(0))
	if uint64(co) < 4294967296 {
		goto aR
	}
	bj = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bj
	bk = bi
	goto aQ
aR:
	bj = 1
	goto aS
aN:
	cp = -2243003720663040
	goto aO
ag:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bn = 72
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[2]))))
	at = bm * 12
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	if uint32(eT) <= uint32(P) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3]))) = P + bo
	eU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(P)>>4)))) = uint8(bn)
	Q = P
aU:
	R = h + Q
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = -536561674272016
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(Q)
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = io
	Fn804(m, b+5488, b+1872, b+1856)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = is
	goto ah
aT:
	eV = Fn1760(m, bo, bn)
	a = m.M
	Q = eV
	goto aU
aj:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jf
	Fn1167(m, b+5488, b+1840)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cB
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jg
	if cB == 1 {
		au = b + 3376
		goto w
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ji
	Fn489(m, b+5488, b+1824)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	au = b + 5488
	goto w
d:
	bV = 72
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	aB = g * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	if uint32(gQ) <= uint32(ad) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3]))) = ad + bW
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(ad)>>4)))) = uint8(bV)
	E = ad
aW:
	ae = e + E
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nE
	bX = b + 1360
	n = *(*float64)(unsafe.Add(a, uint32(bX)))
	dN = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto m
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aX
	}
	dP = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dP) {
		goto aY
	}
	dQ = dP
aZ:
	am = dQ
E:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = gW + E
	*(*int32)(unsafe.Add(a, uint32(b1))) = 1
	if am == 0 {
		goto a0
	}
	dS = am
a1:
	*(*int64)(unsafe.Add(a, uint32(b1+gV)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	dT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dT
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(E)
	nF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nG = *(*int64)(unsafe.Add(a, uint32(l3)))
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = nF
	Fn804(m, b+5488, b+1344, b+1328)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nJ
	goto aq
e:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dL
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nz
	if base.I32_wrap_i64(dL) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d3
	dM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dM
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nA
	Fn1040(m, b+3296, b+1376, r)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
a2:
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nC
	goto d
n:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = dK
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = d
	if F != 72 {
		goto a3
	}
	oi = *(*float64)(unsafe.Add(a, uint32(l3)))
	bu = e + base.I32_trunc_sat_f64_u(oi)
	fx = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if fx == 0 {
		goto a4
	}
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ky
	Fn1867(m, b+5488, b+1056, 68168, 1128576)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = d
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cL
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kB
	Fn1160(m, b+5488, b+1040, b+1024)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cN
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kE
	Fn1159(m, b+5488, b+1008, b+992, b+976)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = kH
a5:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kV
	fK = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if fK == 0 {
		goto a6
	}
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kZ
	Fn1867(m, b+5488, b+880, 68168, 1128648)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aM
	cW = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k0
	Fn1159(m, b+5488, b+864, b+848, b+832)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = k3
F:
	bE = base.I32_trunc_sat_f64_u(dY)
	s = e + bE
	d5 = base.F64_convert_i32_u(bE)
	t = base.I32_wrap_i64(b4)
	fW = base.B2i32(t != 72)
	fX = base.B2i32(t&-129 != 67)
	f = float64(0)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = f
	if t != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(fY)
a8:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if ly != 1 {
		goto H
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if lz != 1 {
		goto H
	}
	ol = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	om = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	if base.F64_lt(ol, om) != 0 {
		goto I
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(l1)
	if F != 72 {
		goto ba
	}
	or = *(*float64)(unsafe.Add(a, uint32(l3)))
	gv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(or))+12))
	if gv == 0 {
		goto bb
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m4
	Fn1867(m, b+5488, b+672, 68168, 1128792)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aQ
	dl = 4680419788814548992
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dl
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	m5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	m6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m5
	Fn1159(m, b+5488, b+656, b+640, b+624)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = m8
bc:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = nf
bd:
	ac = e + l1
	ot = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(ac)+488)) = ot
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(ac)+496)) = uint8(dr)
	if uint32(base.I32_wrap_i64(dr)) < 3 {
		goto o
	}
	gE = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bQ == gE {
		goto o
	}
	if uint32(l1) < uint32(bQ) {
		goto be
	}
	gF = *(*int32)(unsafe.Add(a, _consts[8]))
	bR = int32(uint32(l1) >> 5)
	bS = gF + bR&134217472 + bR&224
	np = *(*int64)(unsafe.Add(a, uint32(bS)))
	nq = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	if np&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nq^-1) == 0 {
		goto o
	}
be:
	gG = *(*int32)(unsafe.Add(a, _consts[7]))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(l1)>>9)))) = uint8(gH)
o:
	gI = 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+512)) = uint8(gI)
	*(*int64)(unsafe.Add(a, uint32(ac)+504)) = 4607182418800017408
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ds
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nr
	bT = base.I32_wrap_i64(ds)
	if bT == 72 {
		goto bf
	}
	if bT == 0 {
		goto bg
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dt
	du = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = du
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	Fn529(m, b+5488, b+528, 304, b+512, 1128864, 1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dv
bh:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dC
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nv
	bU = base.I32_wrap_i64(dC)
	if bU == 72 {
		goto bi
	}
	if bU == 0 {
		goto bj
	}
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dD
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dE
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dE
	Fn529(m, b+5488, b+448, 304, b+432, 1128936, 1)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto b
al:
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j9
	Fn1867(m, b+5488, b+1808, 68168, 1268040)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = d
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cF
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ka
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = og
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kd
	Fn1160(m, b+3216, b+1792, b+1776)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kh = *(*int64)(unsafe.Add(a, uint32(l3)))
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kg
	Fn1159(m, b+5488, b+1760, b+1744, b+1728)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kp
	Fn1867(m, b+5488, b+1712, 68168, 1268112)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = oh
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cH
	cI = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kr
	Fn1159(m, b+5488, b+1696, b+1680, b+1664)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ku
	d = base.F64_add(d, float64(1))
	goto v
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = d
	if o != 72 {
		goto bk
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto J
	}
	r = base.I32_trunc_sat_f64_u(d)
bl:
	if 2147483646 < uint32(r) {
		goto K
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto K
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(fm) <= uint32(r) {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(fn) <= uint32(r) {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+fo+r<<3)))
	if x == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(x) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = x
	goto e
an:
	if o&-129 != 67 {
		goto bn
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jx
	Fn584(m, b+5488, b+1600, b+1584)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jz
	goto i
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bo
	}
	bs = 0
bp:
	q = bs
	goto ao
bo:
	bs = -1
	goto bp
y:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jt
	Fn1160(m, b+3264, b+1568, b+1552)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = d3
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cE
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jo
	Fn1040(m, b+5488, b+1536, q)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	aX = of
	aL = jp
	goto z
ap:
	if w&4398046511104 == 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	d4 = oe
	aK = jn
br:
	if base.I32_wrap_i64(aK) != 0 {
		aX = d4
		aL = aK
		goto z
	}
	goto c
bq:
	d4 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	aK = int64(uint64(w)>>43) & 255
	goto br
bn:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jD
	Fn1160(m, b+5488, b+1632, b+1616)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jF
	goto i
bk:
	if o&-129 != 67 {
		goto bs
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jX
	Fn584(m, b+5488, b+1440, b+1424)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jZ
	goto d
J:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bt
	}
	bt = 0
bu:
	r = bt
	goto bl
bt:
	bt = -1
	goto bu
K:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jR
	Fn1160(m, b+5488, b+1408, b+1392)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jT
	goto d
bm:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto e
bs:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j3
	Fn1160(m, b+5488, b+1472, b+1456)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j5
	goto d
a3:
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lc
	Fn1867(m, b+5488, b+1216, 68168, 1268184)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = d
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cZ
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ld
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cZ
	le = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lg
	Fn1160(m, b+5488, b+1200, b+1184)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c1
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lj
	Fn1159(m, b+5488, b+1168, b+1152, b+1136)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lq
	Fn1867(m, b+5488, b+1120, 68168, 1268256)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = ok
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c3
	c4 = 4680419239058735104
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c2
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ls
	Fn1159(m, b+5488, b+1104, b+1088, b+1072)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto F
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = d
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cO
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cO
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kK
	Fn1160(m, b+5488, b+960, b+944)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kM
	bv = 72
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	av = g * 12
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	fC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	if uint32(fC) <= uint32(S) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3]))) = S + bw
	fD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(S)>>4)))) = uint8(bv)
	C = S
bw:
	T = e + C
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kO
	bx = b + 928
	k = *(*float64)(unsafe.Add(a, uint32(bx)))
	cP = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto p
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bx
	}
	cR = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cR) {
		goto by
	}
	cS = cR
bz:
	ak = cS
L:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = fI + C
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1
	if ak == 0 {
		goto bA
	}
	cU = ak
bB:
	*(*int64)(unsafe.Add(a, uint32(bB+fH)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(C)
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kP
	Fn804(m, b+5488, b+912, b+896)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = kT
	goto a5
bv:
	fE = Fn1760(m, bw, bv)
	a = m.M
	C = fE
	goto bw
p:
	ak = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto L
bx:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto p
	}
bC:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bA = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bD:
	ak = base.I64_extend_i32_u(bA) | -2212217395085312
	goto L
by:
	cS = 9221120237041090560
	goto bz
M:
	fF = 0
	by = Fn1738(m, fF, 4)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = by + fG
	cT = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(k, float64(0))
	if uint64(cT) < 4294967296 {
		goto bE
	}
	bz = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bz
	bA = by
	goto bD
bE:
	bz = 1
	goto bF
bA:
	cU = -2243003720663040
	goto bB
a6:
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	ax = g * 12
	U = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	fN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	if uint32(fN) <= uint32(U) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3]))) = U + bD
	fO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fO+int32(uint32(U)>>4)))) = uint8(bC)
	V = U
bH:
	W = e + V
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = -536561674271992
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(V)
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k4
	Fn804(m, b+5488, b+816, b+800)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = k8
	goto F
bG:
	fP = Fn1760(m, bD, bC)
	a = m.M
	V = fP
	goto bH
a7:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lv
	Fn1167(m, b+5488, b+784)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lx
	goto a8
I:
	if F != 72 {
		goto bI
	}
	on = *(*float64)(unsafe.Add(a, uint32(l3)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(on))+12))
	if f2 == 0 {
		goto bJ
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lH
	Fn1867(m, b+5488, b+320, 68168, 1128720)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c5
	if t != 72 {
		goto bK
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto N
	}
	u = base.I32_trunc_sat_f64_u(f)
bL:
	if 2147483646 < uint32(u) {
		goto O
	}
	if base.F64_ne(f, base.F64_convert_i32_u(u)) != 0 {
		goto O
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(f4) <= uint32(u) {
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(f5) <= uint32(u) {
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+f6+u<<3)))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto bM
	}
	aY = base.F64_reinterpret_i64(y)
	aP = 1
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = aY
q:
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ma
	Fn1159(m, b+5488, b+192, b+176, b+160)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mf
bN:
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = m0
	f = base.F64_add(f, float64(1))
	goto G
H:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lD
	f0 = Fn1862(m, b+768, b+752)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != -1 {
		goto a9
	}
	goto I
g:
	bH = 72
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	ay = g * 12
	X = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	gm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	if uint32(gm) <= uint32(X) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3]))) = X + bI
	gn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gn+int32(uint32(X)>>4)))) = uint8(bH)
	D = X
bP:
	Y = e + D
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mT
	bJ = b + 32
	l = *(*float64)(unsafe.Add(a, uint32(bJ)))
	de = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	df = de + -1
	if 3 < uint64(df) {
		goto r
	}
	switch base.I32_wrap_i64(df) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bQ
	}
	dg = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dg) {
		goto bR
	}
	dh = dg
bS:
	al = dh
Q:
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = gt + D
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1
	if al == 0 {
		goto bT
	}
	dj = al
bU:
	*(*int64)(unsafe.Add(a, uint32(bN+gs)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	dk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dk
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(D)
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mV = *(*int64)(unsafe.Add(a, uint32(l3)))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b))) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mU
	Fn804(m, b+5488, b+16, b)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mY
	goto bN
h:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dc
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mM
	if base.I32_wrap_i64(dc) != 0 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = d5
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mN
	Fn1040(m, b+5488, b+48, v)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mP
bV:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mR
	goto g
s:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = db
	goto h
bI:
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mB
	Fn1867(m, b+5488, b+416, 68168, 1268328)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = f
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c8
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = mC
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c8
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mF
	Fn1160(m, b+5488, b+400, b+384)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = da
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mI
	Fn1159(m, b+5488, b+368, b+352, b+336)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mL
	f = base.F64_add(f, float64(1))
	goto G
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = f
	if t != 72 {
		goto bW
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto R
	}
	v = base.I32_trunc_sat_f64_u(f)
bX:
	if 2147483646 < uint32(v) {
		goto S
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(gc) <= uint32(v) {
		goto s
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(gd) <= uint32(v) {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(s)+4))
	z = *(*int64)(unsafe.Add(a, uint32(e+ge+v<<3)))
	if z == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(z) {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = z
	goto h
bK:
	if t&-129 != 67 {
		goto bZ
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lU
	Fn584(m, b+5488, b+272, b+256)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lW
	goto q
N:
	if base.F64_gt(f, float64(0)) != 0 {
		goto b0
	}
	bF = 0
b1:
	u = bF
	goto bL
b0:
	bF = -1
	goto b1
O:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lO
	Fn1160(m, b+5488, b+240, b+224)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lQ
	goto q
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = d5
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lJ
	Fn1040(m, b+5488, b+208, u)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	aY = op
	aP = lK
	goto P
bM:
	if y&4398046511104 == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	d6 = oo
	aO = lI
b3:
	if base.I32_wrap_i64(aO) != 0 {
		aY = d6
		aP = aO
		goto P
	}
	goto f
b2:
	d6 = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	aO = int64(uint64(y)>>43) & 255
	goto b3
bZ:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l5
	Fn1160(m, b+5488, b+304, b+288)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = l7
	goto q
bW:
	if t&-129 != 67 {
		goto b4
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mp
	Fn584(m, b+5488, b+112, b+96)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mr
	goto g
R:
	if base.F64_gt(f, float64(0)) != 0 {
		goto b5
	}
	bG = 0
b6:
	v = bG
	goto bX
b5:
	bG = -1
	goto b6
S:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mj
	Fn1160(m, b+5488, b+80, b+64)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ml
	goto g
bY:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto h
b4:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mv
	Fn1160(m, b+5488, b+144, b+128)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mx
	goto g
bO:
	gp = Fn1760(m, bI, bH)
	a = m.M
	D = gp
	goto bP
r:
	al = de<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto Q
bQ:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
b7:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
b8:
	al = base.I64_extend_i32_u(bM) | -2212217395085312
	goto Q
bR:
	dh = 9221120237041090560
	goto bS
T:
	gq = 0
	bK = Fn1738(m, gq, 4)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bK + gr
	di = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(l, float64(0))
	if uint64(di) < 4294967296 {
		goto b9
	}
	bL = 2
ca:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bL
	bM = bK
	goto b8
b9:
	bL = 1
	goto ca
bT:
	dj = -2243003720663040
	goto bU
ba:
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nj
	Fn1867(m, b+5488, b+736, 68168, 1268400)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = os
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dp
	dq = 4680419788814548992
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = do
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nl
	Fn1159(m, b+5488, b+720, b+704, b+688)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = no
	goto bd
bb:
	bO = 72
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	aA = g * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	if uint32(gy) <= uint32(Z) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3]))) = Z + bP
	gz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(Z)>>4)))) = uint8(bO)
	aa = Z
cc:
	ab = e + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = -536561674271984
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aa)
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	na = *(*int64)(unsafe.Add(a, uint32(l3)))
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = m9
	Fn804(m, b+5488, b+608, b+592)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nd
	goto bc
cb:
	gA = Fn1760(m, bP, bO)
	a = m.M
	aa = gA
	goto cc
bg:
	Fn1758(m, 42, 67216)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	ou = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ou))
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dx
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dy
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dz
	dA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dA
	dB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dB
	nu = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nu
	Fn610(m, b+5488, b+576, b+560, b+544)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = 0
	goto bh
bj:
	Fn1758(m, 42, 67216)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	ov = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ov))
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dF
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dG
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dH
	dI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dI
	dJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dJ
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ny
	Fn610(m, b+5488, b+496, b+480, b+464)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto b
aV:
	gS = Fn1760(m, bW, bV)
	a = m.M
	E = gS
	goto aW
m:
	am = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto E
aX:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
cd:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	b0 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ce:
	am = base.I64_extend_i32_u(b0) | -2212217395085312
	goto E
aY:
	dQ = 9221120237041090560
	goto aZ
U:
	gT = 0
	bY = Fn1738(m, gT, 4)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bY + gU
	dR = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(dR) < 4294967296 {
		goto cf
	}
	bZ = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bZ
	b0 = bY
	goto ce
cf:
	bZ = 1
	goto cg
a0:
	dS = -2243003720663040
	goto a1
ar:
	b2 = 72
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
	aD = g * 12
	af = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	if uint32(g1) <= uint32(af) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3]))) = af + b3
	g2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(af)>>4)))) = uint8(b2)
	ag = af
ci:
	ah = e + ag
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = -536561674281192
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	dW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dW
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(ag)
	nU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nV = *(*int64)(unsafe.Add(a, uint32(l3)))
	nW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nU
	Fn804(m, b+5488, b+1248, b+1232)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = nY
	goto as
ch:
	g3 = Fn1760(m, b3, b2)
	a = m.M
	ag = g3
	goto ci
X:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
	goto Y
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fj, b, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, bf, bg, fu, fv int32
	var fw, fx, bh, bi, bj, ap, G, fy, fz, fA, t, H, bk, fB, bl, fC int32
	var aq, bm, bn, fD, fE, bo, fF, fG, fH, fI, fJ, fK, fL, ar, bp, fM int32
	var fN, fO, fP, fQ, bq, br, bs, as, I, fR, fS, fT, u, J, bt, fU int32
	var bu, fV, at, bv, bw, fW, fX, bx, fY, fZ, f0, f1, by, bz, bA, au int32
	var K, f2, f3, f4, v, L, bB, f5, bC, f6, av, bD, bE, f7, f8, bF int32
	var f9, ga, gb, gc, gd, ge, gf, gg, bG, bH, bI, gh, gi, gj, bJ, bK int32
	var bL, bM, gk, gl, bN, gm, gn, gp, bO, bP, bQ, aw, N, gq, gr, gs int32
	var w, O, bR, gt, bS, gu, ax, bT, bU, gv, gw, bV, gx, gy, gz, gA int32
	var bW, gB, gC, gD, bX, bY, bZ, ay, P, gE, gF, gG, x, Q, b0, gH int32
	var b1, gI, az, b2, b3, gJ, gK, b4, gL, gM, gN, y, gO, b5, gP, gQ int32
	var gR, gS, gT, b6, b7, b8, aA, R, gU, gV, gW, z, S, b9, gX, ca int32
	var gY, aB, cb, cc, gZ, g0, cd, g1, g2, g3, g4, g5, g6, aC, ce, g7 int32
	var g8, g9, cf, cg, ch, aD, T, ha, hb, hc, A, U, ci, hd, cj, he int32
	var aE, ck, cl, hf, hg, cm, hh, hi, hj, hk, cn, co, cp, aF, V, hl int32
	var hm, hn, B, W, cq, ho, cr, hp, aG, cs, ct, hq, hr, cu, hs, ht int32
	var X, aH, hu, hv, hw, hx, hy, cv, cw, cx, aI, Y, hz, hA, hB, C int32
	var Z, cy, hC, cz, hD, aJ, cA, cB, hE, hF, cC, hG, hH, hI, hJ, cD int32
	var cE, cF, aK, aa, hK, hL, hM, D, ab, cG, hN, cH, hO, aL, cI, cJ int32
	var hP, hQ, cK, hR, hS, hT, hU, cL, cM, cN, aM, ac, hV, hW, hX, E int32
	var ad, cO, hY, cP, hZ, aN, cQ, cR, h0, h1, cS, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie int32
	var c, ig, ih, ii, ij, ik, cT, cU, il, im, aO, cV, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, cW int64
	var cX, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, cY, cZ, c0 int64
	var c1, c2, c3, c4, ae, c5, q, c6, c7, c8, iS, d, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, c9, da, i7, i8, db, dc int64
	var F, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, jq, jr, js, dd, de, df, dg, dh, af, di, dj, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, aP, aQ, dk, dl, jE, jF, jG, jH int64
	var dm, dn, do, dp, dq, dr, ds, ag, dt, du, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, j6, j7, j8, aR, aS, dv, dw, j9, ka, kb, kc, kd, ke, dx int64
	var kf, kg, kh, dy, dz, ki, kj, kk, kl, km, dA, kn, ko, kp, kq, kr int64
	var ks, kt, ku, kv, aT, aU, dB, dC, kw, kx, dD, dE, dF, dG, dH, dI int64
	var dJ, ah, dK, dL, ky, kz, kA, kB, kC, kD, kE, kF, kG, dM, dN, dO int64
	var dP, kH, kI, kJ, kK, kL, kM, kN, kO, aV, aW, dQ, dR, kP, kQ, kR int64
	var kS, dS, dT, dU, dV, dW, dX, dY, ai, dZ, d0, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, k3, d1, d2, d3, d4, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, d5, d6, le, lf, d7, d8, lg, lh, li, lj, lk, ll int64
	var lm, ln, lo, lp, lq, lr, d9, ea, eb, ec, ed, aj, ee, ef, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, eg, eh, lD, lE, lF, lG, lH int64
	var lI, lJ, lK, lL, lM, ei, ej, lN, lO, lP, lQ, lR, lS, lT, lU, aX int64
	var aY, lV, lW, lX, lY, lZ, l6, l7, l8, ek, el, em, en, eo, ak, ep int64
	var eq, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, aZ, a0, er, es int64
	var mk, ml, mm, mn, et, eu, ev, ew, ex, ey, ez, al, eA, eB, mo, mp int64
	var mq, mr, ms, mt, mu, mv, mw, mx, my, eC, eD, mz, mA, eE, eF, mB int64
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, eG, eH, eI, eJ, eK int64
	var am, eL, eM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, a1, a2 int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, eN, eO, eP, eQ, eR, an, eS, eT int64
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, a3, a4, eU, eV, nh int64
	var ni, nj, nk, eW, eX, eY, eZ, e0, e1, e2, ao, e3, e4, nl, nm, nn int64
	var no, np, nq, nr, ns, nt, nu, nv, a5, a6, nw, nx, ny, nz, nA, nB int64
	var nC, nD, nE, nF, a7, a8, e5, e6, nG, nH, nI, nJ, nK, nL, nM, nN int64
	var e7, e8, nO, nP, e9, fa, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int64
	var a9, ba, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, bb, bc, fb, fc int64
	var oa, ob, oc, od, oe, of int64
	var og, oh, oi, fd, fe, e, oj, f, g, r, ff, bd, fg, s, fh, be float64
	var fi, ok, h, ol, i, om, j, on, k, l, oo, n, o, p float64
	fj = m.G0
	b = fj - 5456
	m.G0 = b
	if 33030144 <= uint32(b+3408) {
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(fk-(b+3408)) < 131073 {
		goto p
	}
	Fn390(m, b+3408)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
p:
	c = 0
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
	ig = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ih
	Fn1867(m, b+3392, b+2560, 68192, 1121520)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if ii != 1 {
		goto q
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.F64_ne(og, float64(2)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 5456
	return
a:
	return
P:
	Fn1758(m, 42, 67216)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ij = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ik
	Fn1867(m, b+3184, b+2544, 83160, 1121592)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cT
	il = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = im
	Fn1867(m, b+3184, b+2528, 82880, 1121664)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aO
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aO
	if aO != 1 {
		goto r
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.F64_ne(oh, float64(-1)) != 0 {
		goto r
	}
	in = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iq
	Fn1867(m, b+3344, b+2512, 83904, 1121736)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if fq == 0 {
		goto Q
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iu
	Fn529(m, b+3328, b+2496, 82880, b+2480, 1121808, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if iv != 1 {
		goto R
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_eq(oi, float64(-1)) != 0 {
		goto S
	}
R:
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l5)))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = iB
	Fn354(m, l0, l1, b+2304, b+2288, b+2272, b+2256)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto c
b:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i2
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i1
	Fn354(m, b+3184, l1, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i6
	Fn1867(m, b+3184, b+2064, 80112, 1125912)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = da
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(l4))) = da
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = i8
	Fn1867(m, b+3184, b+2048, 80136, 1125984)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dc
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l2))) = dc
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if F != 72 {
		goto T
	}
	fL = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	oj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bp = ar + base.I32_trunc_sat_f64_u(oj)
	fM = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if fM == fL {
		goto U
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jc
	Fn1867(m, b+3312, b+1888, 68168, 1126056)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jg
	Fn1867(m, b+3280, b+1872, 84352, 1126128)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jj
	Fn1159(m, b+3184, b+1856, b+1840, b+1824)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jo
V:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jz
	fZ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if fZ == 0 {
		goto W
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jD
	Fn1867(m, b+3184, b+1744, 68168, 1126272)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aP
	dk = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dk
	dl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aP
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jE
	Fn1159(m, b+3184, b+1728, b+1712, b+1696)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jH
X:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jO
Y:
	kd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ke
	Fn1867(m, b+3184, b+1632, 82800, 1126344)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dx
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kf
	if dx == 1 {
		bG = b + 3392
		goto Z
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kh
	Fn489(m, b+3184, b+1616)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bG = b + 3184
Z:
	r = *(*float64)(unsafe.Add(a, uint32(bG)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
ab:
	if bI&1 != 0 {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gh == 0 {
		goto P
	}
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dy
	dz = 4680426385884315648
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dz
	ki = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dy
	Fn807(m, b+3264, b+1424, b+1408, 2012170045)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if kk == 1 {
		bJ = b + 3264
		goto ad
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = km
	Fn489(m, b+2912, b+1392)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bJ = b + 2912
ad:
	s = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
af:
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dA
	bM = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_s(bL | bM)
	kn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dA
	Fn529(m, b+3184, b+1376, 82800, b+1360, 1126416, bM)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kr
	if F != 72 {
		goto ag
	}
	gl = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	ok = *(*float64)(unsafe.Add(a, uint32(l3)))
	gm = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(ok))+12))
	if gm == gl {
		goto ah
	}
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kv
	Fn1867(m, b+3184, b+1280, 68168, 1126488)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aU
	dB = 4680619350174990336
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dB
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aT
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kw
	Fn1159(m, b+3296, b+1264, b+1248, b+1232)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
ai:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kC
	y = b + 3312
d:
	k8 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = k9
	if F != 72 {
		goto aj
	}
	gO = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	om = *(*float64)(unsafe.Add(a, uint32(l3)))
	gP = *(*int32)(unsafe.Add(a, uint32(b5+base.I32_trunc_sat_f64_u(om))+12))
	if gP == gO {
		goto ak
	}
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ld
	Fn1867(m, b+3184, b+1088, 68168, 1126632)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d5
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lf
	Fn1867(m, b+3184, b+1072, 85192, 1126704)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d8
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = li
	Fn1159(m, b+3184, b+1056, b+1040, b+1024)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ll
al:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ly
am:
	ei = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ei
	ej = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ej
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ej
	Fn1172(m, b+3184, b+944, b+928)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = lQ
	if F != 72 {
		goto an
	}
	g6 = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	on = *(*float64)(unsafe.Add(a, uint32(l3)))
	ce = aC + base.I32_trunc_sat_f64_u(on)
	g7 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if g7 == g6 {
		goto ao
	}
	lR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lU
	Fn1867(m, b+3184, b+576, 68168, 1126848)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	lV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lY
	Fn1159(m, b+3184, b+560, b+544, b+528)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = l6
ap:
	me = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mf
	hi = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if hi == 0 {
		goto aq
	}
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mj
	Fn1867(m, b+3184, b+464, 68168, 1126920)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aZ
	er = 4680634743337779200
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = er
	es = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	mk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mk
	Fn1159(m, b+3184, b+448, b+432, b+416)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mn
ar:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mu
	ht = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	oo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = X + base.I32_trunc_sat_f64_u(oo)
	hu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if hu == ht {
		goto as
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = my
	Fn1867(m, b+3184, b+352, 68168, 1126992)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eC
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mA
	Fn1867(m, b+3184, b+336, 82976, 1127064)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eF
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mD
	Fn1159(m, b+3184, b+320, b+304, b+288)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mG
at:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mT
	hH = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if hH == 0 {
		goto au
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mX
	Fn1867(m, b+3184, b+208, 68168, 1127208)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m1
	Fn1159(m, b+3184, b+192, b+176, b+160)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = m3
av:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nc
	hS = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if hS == 0 {
		goto aw
	}
	nd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ng
	Fn1867(m, b+3184, b+96, 68168, 1127280)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a3
	eU = 4680635293093593088
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eU
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	nh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ni = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nh
	Fn1159(m, b+3184, b+80, b+64, b+48)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nk
ax:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nr
ay:
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
	goto c
S:
	fx = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = 72
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[2]))))
	ap = bi * 12
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	fy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if uint32(fy) <= uint32(G) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = G + bj
	fz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(G)>>4)))) = uint8(bh)
	t = G
aA:
	H = fx + t
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cY = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cY
	bk = b + 2464
	e = *(*float64)(unsafe.Add(a, uint32(bk)))
	c0 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto e
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aB
	}
	c2 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(c2) {
		goto aC
	}
	c3 = c2
aD:
	ae = c3
s:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = fE + t
	*(*int32)(unsafe.Add(a, uint32(bo))) = 1
	if ae == 0 {
		goto aE
	}
	c5 = ae
aF:
	*(*int64)(unsafe.Add(a, uint32(bo+fD)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q
	c6 = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = q
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(t)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c8
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iS
	Fn214(m, b+3312, b+2448, b+2432, b+2416, b+2400)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iU
	Fn471(m, b+3088, b+2384, b+2368, b+2352, b+2336)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iW
	Fn1756(m, b+2320)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1758(m, 42, 67216)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iF
	Fn1867(m, b+3344, b+2240, 83904, 1125840)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if cX != 1 {
		goto aG
	}
	if cW != 1 {
		goto b
	}
	if base.F64_ne(fd, fe) != 0 {
		goto b
	}
t:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l5)))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iP
	Fn354(m, l0, l1, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
aG:
	bf = base.I32_wrap_i64(cW)
	bg = base.I32_wrap_i64(cX)
	if bg&-129 != 67 {
		goto aH
	}
	if bf&-129 == 67 {
		goto aI
	}
aH:
	if bg != bf {
		goto b
	}
	if base.I32_trunc_sat_f64_u(fd) == base.I32_trunc_sat_f64_u(fe) {
		goto t
	}
	goto b
aI:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iJ
	fu = Fn1850(m, b+2224, b+2208)
	a = m.M
	if fu == 0 {
		goto b
	}
	goto t
az:
	fA = Fn1760(m, bj, bh)
	a = m.M
	t = fA
	goto aA
e:
	ae = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
aB:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
aJ:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	bn = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aK:
	ae = base.I64_extend_i32_u(bn) | -2212217395085312
	goto s
aC:
	c3 = 9221120237041090560
	goto aD
u:
	fB = 0
	bl = Fn1738(m, fB, 4)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bl + fC
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(e, float64(0))
	if uint64(c4) < 4294967296 {
		goto aL
	}
	bm = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bm
	bn = bl
	goto aK
aL:
	bm = 1
	goto aM
aE:
	c5 = -2243003720663040
	goto aF
T:
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jS
	Fn1867(m, b+3248, b+2032, 68168, 1266672)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jW
	Fn1867(m, b+3216, b+2016, 84352, 1266744)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jZ
	Fn1159(m, b+3184, b+2000, b+1984, b+1968)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j8
	Fn1867(m, b+3184, b+1952, 68168, 1266816)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aR
	dv = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aR
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = j9
	Fn1159(m, b+3184, b+1936, b+1920, b+1904)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = kc
	goto Y
U:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jq
	Fn1867(m, b+3328, b+1808, 84352, 1126200)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	br = 72
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[2]))))
	as = bq * 12
	I = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	fR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	if uint32(fR) <= uint32(I) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3]))) = I + bs
	fS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(I)>>4)))) = uint8(br)
	u = I
aO:
	J = ar + u
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = js
	bt = b + 1792
	f = *(*float64)(unsafe.Add(a, uint32(bt)))
	dd = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto f
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aP
	}
	df = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(df) {
		goto aQ
	}
	dg = df
aR:
	af = dg
v:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = fX + u
	*(*int32)(unsafe.Add(a, uint32(bx))) = 1
	if af == 0 {
		goto aS
	}
	di = af
aT:
	*(*int64)(unsafe.Add(a, uint32(bx+fW)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	dj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(u)
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jt
	Fn804(m, b+3184, b+1776, b+1760)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jx
	goto V
aN:
	fT = Fn1760(m, bs, br)
	a = m.M
	u = fT
	goto aO
f:
	af = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto v
aP:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
aU:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	bw = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aV:
	af = base.I64_extend_i32_u(bw) | -2212217395085312
	goto v
aQ:
	dg = 9221120237041090560
	goto aR
w:
	fU = 0
	bu = Fn1738(m, fU, 4)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bu + fV
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(f, float64(0))
	if uint64(dh) < 4294967296 {
		goto aW
	}
	bv = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bv
	bw = bu
	goto aV
aW:
	bv = 1
	goto aX
aS:
	di = -2243003720663040
	goto aT
W:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bz = 72
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[2]))))
	au = by * 12
	K = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	f2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	if uint32(f2) <= uint32(K) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3]))) = K + bA
	f3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(K)>>4)))) = uint8(bz)
	v = K
aZ:
	L = ar + v
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	dm = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dm
	bB = b + 1680
	g = *(*float64)(unsafe.Add(a, uint32(bB)))
	do = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto g
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a0
	}
	dq = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(dq) {
		goto a1
	}
	dr = dq
a2:
	ag = dr
x:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = f8 + v
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	if ag == 0 {
		goto a3
	}
	dt = ag
a4:
	*(*int64)(unsafe.Add(a, uint32(bF+f7)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(v)
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jI
	Fn804(m, b+3184, b+1664, b+1648)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jM
	goto X
aY:
	f4 = Fn1760(m, bA, bz)
	a = m.M
	v = f4
	goto aZ
g:
	ag = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto x
a0:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
a5:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	bE = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a6:
	ag = base.I64_extend_i32_u(bE) | -2212217395085312
	goto x
a1:
	dr = 9221120237041090560
	goto a2
y:
	f5 = 0
	bC = Fn1738(m, f5, 4)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	av = bC + f6
	ds = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(g, float64(0))
	if uint64(ds) < 4294967296 {
		goto a7
	}
	bD = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bD
	bE = bC
	goto a6
a7:
	bD = 1
	goto a8
a3:
	dt = -2243003720663040
	goto a4
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bH = 0
		goto a9
	}
	ff = float64(4.294967296e+09)
	bd = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), ff)), r)
	if base.F64_lt(bd, float64(0)) != 0 {
		goto ba
	}
	fg = bd
bb:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fg))
a9:
	bI = bH
	goto ab
ba:
	fg = base.F64_add(bd, ff)
	goto bb
ac:
	if F != 72 {
		goto bc
	}
	gA = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	ol = *(*float64)(unsafe.Add(a, uint32(l3)))
	gB = *(*int32)(unsafe.Add(a, uint32(bW+base.I32_trunc_sat_f64_u(ol))+12))
	if gB == gA {
		goto bd
	}
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kO
	Fn1867(m, b+3184, b+1536, 68168, 1126560)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aV
	dQ = 4680633643826151424
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dQ
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aV
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kP
	Fn1159(m, b+3184, b+1520, b+1504, b+1488)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kS
be:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kZ
	y = b + 3328
	goto d
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bK = 0
		goto bf
	}
	fh = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), fh)), s)
	if base.F64_lt(be, float64(0)) != 0 {
		goto bg
	}
	fi = be
bh:
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fi))
bf:
	bL = bK
	goto af
bg:
	fi = base.F64_add(be, fh)
	goto bh
ag:
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kG
	Fn1867(m, b+3232, b+1344, 68168, 1266888)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dN
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dO
	dP = 4680619350174990336
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dM
	kH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kH
	Fn1159(m, b+3184, b+1328, b+1312, b+1296)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kK
	y = b + 3312
	goto d
ah:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bP = 72
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[2]))))
	aw = bO * 12
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	gq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	if uint32(gq) <= uint32(N) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3]))) = N + bQ
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(N)>>4)))) = uint8(bP)
	w = N
bj:
	O = bN + w
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	dD = 4680619350174990336
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dD
	bR = b + 1216
	h = *(*float64)(unsafe.Add(a, uint32(bR)))
	dF = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto h
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bk
	}
	dH = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(dH) {
		goto bl
	}
	dI = dH
bm:
	ah = dI
z:
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = gw + w
	*(*int32)(unsafe.Add(a, uint32(bV))) = 1
	if ah == 0 {
		goto bn
	}
	dK = ah
bo:
	*(*int64)(unsafe.Add(a, uint32(bV+gv)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dL
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(w)
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ky
	Fn804(m, b+3296, b+1200, b+1184)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto ai
bi:
	gs = Fn1760(m, bQ, bP)
	a = m.M
	w = gs
	goto bj
h:
	ah = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
bk:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
bp:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	bU = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bq:
	ah = base.I64_extend_i32_u(bU) | -2212217395085312
	goto z
bl:
	dI = 9221120237041090560
	goto bm
A:
	gt = 0
	bS = Fn1738(m, gt, 4)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bS + gu
	dJ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(h, float64(0))
	if uint64(dJ) < 4294967296 {
		goto br
	}
	bT = 2
bs:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bT
	bU = bS
	goto bq
br:
	bT = 1
	goto bs
bn:
	dK = -2243003720663040
	goto bo
bc:
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = k3
	Fn1867(m, b+3232, b+1600, 68168, 1266960)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d2
	d3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d3
	d4 = 4680633643826151424
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d1
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k4
	Fn1159(m, b+3184, b+1584, b+1568, b+1552)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = k7
	y = b + 3328
	goto d
bd:
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	bY = 72
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[2]))))
	ay = bX * 12
	P = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3])))
	gE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	if uint32(gE) <= uint32(P) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3]))) = P + bZ
	gF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(P)>>4)))) = uint8(bY)
	x = P
bu:
	Q = bW + x
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	dS = 4680633643826151424
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dS
	b0 = b + 1472
	i = *(*float64)(unsafe.Add(a, uint32(b0)))
	dU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	dV = dU + -1
	if 3 < uint64(dV) {
		goto i
	}
	switch base.I32_wrap_i64(dV) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bv
	}
	dW = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dW) {
		goto bw
	}
	dX = dW
bx:
	ai = dX
B:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = gK + x
	*(*int32)(unsafe.Add(a, uint32(b4))) = 1
	if ai == 0 {
		goto by
	}
	dZ = ai
bz:
	*(*int64)(unsafe.Add(a, uint32(b4+gJ)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d0
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(x)
	kT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kU = *(*int64)(unsafe.Add(a, uint32(l3)))
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kT
	Fn804(m, b+3184, b+1456, b+1440)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kX
	goto be
bt:
	gG = Fn1760(m, bZ, bY)
	a = m.M
	x = gG
	goto bu
i:
	ai = dU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto B
bv:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
bA:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	b3 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bB:
	ai = base.I64_extend_i32_u(b3) | -2212217395085312
	goto B
bw:
	dX = 9221120237041090560
	goto bx
C:
	gH = 0
	b1 = Fn1738(m, gH, 4)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	az = b1 + gI
	dY = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(i, float64(0))
	if uint64(dY) < 4294967296 {
		goto bC
	}
	b2 = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b2
	b3 = b1
	goto bB
bC:
	b2 = 1
	goto bD
by:
	dZ = -2243003720663040
	goto bz
aj:
	lz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lC
	Fn1867(m, b+3184, b+1168, 68168, 1267032)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eg
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lE
	Fn1867(m, b+3200, b+1152, 85192, 1267104)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lH
	Fn1159(m, b+3184, b+1136, b+1120, b+1104)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = lM
	goto am
ak:
	lm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ln
	Fn1867(m, b+3184, b+1008, 85192, 1126776)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lp
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	b7 = 72
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[2]))))
	aA = b6 * 12
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	gU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	if uint32(gU) <= uint32(R) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3]))) = R + b8
	gV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(gV+int32(uint32(R)>>4)))) = uint8(b7)
	z = R
bF:
	S = b5 + z
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lr
	b9 = b + 992
	j = *(*float64)(unsafe.Add(a, uint32(b9)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	ea = d9 + -1
	if 3 < uint64(ea) {
		goto j
	}
	switch base.I32_wrap_i64(ea) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bG
	}
	eb = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eb) {
		goto bH
	}
	ec = eb
bI:
	aj = ec
D:
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = g0 + z
	*(*int32)(unsafe.Add(a, uint32(cd))) = 1
	if aj == 0 {
		goto bJ
	}
	ee = aj
bK:
	*(*int64)(unsafe.Add(a, uint32(cd+gZ)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ef
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(z)
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lt = *(*int64)(unsafe.Add(a, uint32(l3)))
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ls
	Fn804(m, b+3184, b+976, b+960)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lw
	goto al
bE:
	gW = Fn1760(m, b8, b7)
	a = m.M
	z = gW
	goto bF
j:
	aj = d9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto D
bG:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
bL:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cc = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bM:
	aj = base.I64_extend_i32_u(cc) | -2212217395085312
	goto D
bH:
	ec = 9221120237041090560
	goto bI
E:
	gX = 0
	ca = Fn1738(m, gX, 4)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = ca + gY
	ed = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(j, float64(0))
	if uint64(ed) < 4294967296 {
		goto bN
	}
	cb = 2
bO:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cb
	cc = ca
	goto bM
bN:
	cb = 1
	goto bO
bJ:
	ee = -2243003720663040
	goto bK
an:
	ns = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nv
	Fn1867(m, b+3184, b+912, 68168, 1267176)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	nw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nz
	Fn1159(m, b+3184, b+896, b+880, b+864)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nF
	Fn1867(m, b+3184, b+848, 68168, 1267248)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a7
	e5 = 4680634743337779200
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = e5
	e6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	nG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nG
	Fn1159(m, b+3184, b+832, b+816, b+800)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nN
	Fn1867(m, b+3184, b+784, 68168, 1267320)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = e7
	nO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nP
	Fn1867(m, b+3184, b+768, 82976, 1267392)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fa
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nS
	Fn1159(m, b+3184, b+752, b+736, b+720)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nZ
	Fn1867(m, b+3184, b+704, 68168, 1267464)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	n0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n3
	Fn1159(m, b+3184, b+688, b+672, b+656)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n9
	Fn1867(m, b+3184, b+640, 68168, 1267536)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bb
	fb = 4680635293093593088
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fb
	fc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	oa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ob = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ob
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = oa
	Fn1159(m, b+3184, b+624, b+608, b+592)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = od
	goto ay
ao:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cg = 72
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[2]))))
	aD = cf * 12
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	if uint32(ha) <= uint32(T) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3]))) = T + ch
	hb = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hb+int32(uint32(T)>>4)))) = uint8(cg)
	A = T
bQ:
	U = aC + A
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l8
	ci = b + 512
	k = *(*float64)(unsafe.Add(a, uint32(ci)))
	ek = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	el = ek + -1
	if 3 < uint64(el) {
		goto k
	}
	switch base.I32_wrap_i64(el) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bR
	}
	em = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(em) {
		goto bS
	}
	en = em
bT:
	ak = en
F:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = hg + A
	*(*int32)(unsafe.Add(a, uint32(cm))) = 1
	if ak == 0 {
		goto bU
	}
	ep = ak
bV:
	*(*int64)(unsafe.Add(a, uint32(cm+hf)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eq
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(A)
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l9
	Fn804(m, b+3184, b+496, b+480)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = md
	goto ap
bP:
	hc = Fn1760(m, ch, cg)
	a = m.M
	A = hc
	goto bQ
k:
	ak = ek<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto F
bR:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
bW:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	cl = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bX:
	ak = base.I64_extend_i32_u(cl) | -2212217395085312
	goto F
bS:
	en = 9221120237041090560
	goto bT
G:
	hd = 0
	cj = Fn1738(m, hd, 4)
	a = m.M
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = cj + he
	eo = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(k, float64(0))
	if uint64(eo) < 4294967296 {
		goto bY
	}
	ck = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ck
	cl = cj
	goto bX
bY:
	ck = 1
	goto bZ
bU:
	ep = -2243003720663040
	goto bV
aq:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	co = 72
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[2]))))
	aF = cn * 12
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	if uint32(hl) <= uint32(V) {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3]))) = V + cp
	hm = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hm+int32(uint32(V)>>4)))) = uint8(co)
	B = V
b1:
	W = aC + B
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	et = 4680634743337779200
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = et
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = et
	cq = b + 400
	l = *(*float64)(unsafe.Add(a, uint32(cq)))
	ev = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	ew = ev + -1
	if 3 < uint64(ew) {
		goto l
	}
	switch base.I32_wrap_i64(ew) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto b2
	}
	ex = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ex) {
		goto b3
	}
	ey = ex
b4:
	al = ey
H:
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = hr + B
	*(*int32)(unsafe.Add(a, uint32(cu))) = 1
	if al == 0 {
		goto b5
	}
	eA = al
b6:
	*(*int64)(unsafe.Add(a, uint32(cu+hq)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eB
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(B)
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l3)))
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mo
	Fn804(m, b+3184, b+384, b+368)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ms
	goto ar
b0:
	hn = Fn1760(m, cp, co)
	a = m.M
	B = hn
	goto b1
l:
	al = ev<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto H
b2:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto l
	}
b7:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	ct = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
b8:
	al = base.I64_extend_i32_u(ct) | -2212217395085312
	goto H
b3:
	ey = 9221120237041090560
	goto b4
I:
	ho = 0
	cr = Fn1738(m, ho, 4)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cr + hp
	ez = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(l, float64(0))
	if uint64(ez) < 4294967296 {
		goto b9
	}
	cs = 2
ca:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cs
	ct = cr
	goto b8
b9:
	cs = 1
	goto ca
b5:
	eA = -2243003720663040
	goto b6
as:
	mH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mI
	Fn1867(m, b+3184, b+272, 82976, 1127136)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mK
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cw = 72
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[2]))))
	aI = cv * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	hz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if uint32(hz) <= uint32(Y) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3]))) = Y + cx
	hA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hA+int32(uint32(Y)>>4)))) = uint8(cw)
	C = Y
cc:
	Z = X + C
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mM
	cy = b + 256
	n = *(*float64)(unsafe.Add(a, uint32(cy)))
	eG = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto m
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cd
	}
	eI = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(eI) {
		goto ce
	}
	eJ = eI
cf:
	am = eJ
J:
	hE = 0
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = hF + C
	*(*int32)(unsafe.Add(a, uint32(cC))) = 1
	if am == 0 {
		goto cg
	}
	eL = am
ch:
	*(*int64)(unsafe.Add(a, uint32(cC+hE)+16)) = eL
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	eM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eM
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(C)
	mN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	mO = *(*int64)(unsafe.Add(a, uint32(l3)))
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mN
	Fn804(m, b+3184, b+240, b+224)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mR
	goto at
cb:
	hB = Fn1760(m, cx, cw)
	a = m.M
	C = hB
	goto cc
m:
	am = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto J
cd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
ci:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	cB = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cj:
	am = base.I64_extend_i32_u(cB) | -2212217395085312
	goto J
ce:
	eJ = 9221120237041090560
	goto cf
K:
	hC = 0
	cz = Fn1738(m, hC, 4)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cz + hD
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(n, float64(0))
	if uint64(eK) < 4294967296 {
		goto ck
	}
	cA = 2
cl:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cA
	cB = cz
	goto cj
ck:
	cA = 1
	goto cl
cg:
	eL = -2243003720663040
	goto ch
au:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cE = 72
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[2]))))
	aK = cD * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	hK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if uint32(hK) <= uint32(aa) {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3]))) = aa + cF
	hL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(aa)>>4)))) = uint8(cE)
	D = aa
cn:
	ab = X + D
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m5
	cG = b + 144
	o = *(*float64)(unsafe.Add(a, uint32(cG)))
	eN = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	eO = eN + -1
	if 3 < uint64(eO) {
		goto n
	}
	switch base.I32_wrap_i64(eO) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto co
	}
	eP = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(eP) {
		goto cp
	}
	eQ = eP
cq:
	an = eQ
L:
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = hQ + D
	*(*int32)(unsafe.Add(a, uint32(cK))) = 1
	if an == 0 {
		goto cr
	}
	eS = an
cs:
	*(*int64)(unsafe.Add(a, uint32(cK+hP)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	eT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(D)
	m6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	m7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m6
	Fn804(m, b+3184, b+128, b+112)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = na
	goto av
cm:
	hM = Fn1760(m, cF, cE)
	a = m.M
	D = hM
	goto cn
n:
	an = eN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto L
co:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto n
	}
ct:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cu:
	an = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto L
cp:
	eQ = 9221120237041090560
	goto cq
M:
	hN = 0
	cH = Fn1738(m, hN, 4)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = cH + hO
	eR = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(o, float64(0))
	if uint64(eR) < 4294967296 {
		goto cv
	}
	cI = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cI
	cJ = cH
	goto cu
cv:
	cI = 1
	goto cw
cr:
	eS = -2243003720663040
	goto cs
aw:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	cM = 72
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[2]))))
	aM = cL * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	hV = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	if uint32(hV) <= uint32(ac) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3]))) = ac + cN
	hW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(ac)>>4)))) = uint8(cM)
	E = ac
cy:
	ad = X + E
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	eW = 4680635293093593088
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eW
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eW
	cO = b + 32
	p = *(*float64)(unsafe.Add(a, uint32(cO)))
	eY = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	eZ = eY + -1
	if 3 < uint64(eZ) {
		goto o
	}
	switch base.I32_wrap_i64(eZ) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cz
	}
	e0 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(e0) {
		goto cA
	}
	e1 = e0
cB:
	ao = e1
N:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = h1 + E
	*(*int32)(unsafe.Add(a, uint32(cS))) = 1
	if ao == 0 {
		goto cC
	}
	e3 = ao
cD:
	*(*int64)(unsafe.Add(a, uint32(cS+h0)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e4
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(E)
	nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nm = *(*int64)(unsafe.Add(a, uint32(l3)))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nl
	Fn804(m, b+3184, b+16, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = np
	goto ax
cx:
	hX = Fn1760(m, cN, cM)
	a = m.M
	E = hX
	goto cy
o:
	ao = eY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto N
cz:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cE
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto o
	}
cE:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	cR = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cF:
	ao = base.I64_extend_i32_u(cR) | -2212217395085312
	goto N
cA:
	e1 = 9221120237041090560
	goto cB
O:
	hY = 0
	cP = Fn1738(m, hY, 4)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = cP + hZ
	e2 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(p, float64(0))
	if uint64(e2) < 4294967296 {
		goto cG
	}
	cQ = 2
cH:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cQ
	cR = cP
	goto cF
cG:
	cQ = 1
	goto cH
cC:
	e3 = -2243003720663040
	goto cD
}
func Fn1925(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3 <= 63 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}

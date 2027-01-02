package p84

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p83"
	"unsafe"
)

func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e9, b, fa, fb, c, o, e, aE, aF, fc, fd, fe, ff, fg, fh, fi int32
	var fj, aG, aH, fk, fl, fm, fn, fo, aI, p, aJ, fp, l, aK, ac, fq int32
	var fr, aL, fs, aM, q, ft, r, ad, fu, aN, aO, aP, fv, fw, fx, s int32
	var fy, aQ, fz, fA, fB, t, fC, aR, fD, fE, u, v, aS, fF, fG, w int32
	var fH, aT, fI, fJ, fK, aU, aV, aW, x, fL, y, ae, fM, aX, aY, aZ int32
	var fN, fO, fP, fQ, fR, a0, z, fS, A, af, fT, a1, a2, a3, fU, fV int32
	var fW, fX, fY, fZ, a4, a5, ag, a6, a7, a8, f0, f1, B, f2, C, ah int32
	var f3, a9, ba, bb, f4, bc, bd, be, bf, f5, f6, f7, f8, f9, ga, bg int32
	var gb, gc, gd, ge, gf, bh, ai, f, bi, gg, gh, bj, gi, aj, gj, gk int32
	var gl, bk, bl, gm, gn, gp, gq, gr, bm, bn, gs, gt, gu, gv, bo, bp int32
	var gw, gx, bq, br, gy, gz, gA, gB, bs, bt, gC, gD, gE, gF, bu, D int32
	var gG, E, ak, gH, bv, bw, bx, gI, by, bz, bA, F, gJ, G, al, gK int32
	var bB, bC, bD, gL, gM, gN, gO, gP, bE, H, gQ, I, am, gR, bF, bG int32
	var bH, gS, bI, bJ, bK, J, gT, K, an, gU, bL, bM, bN, gV, gW, gX int32
	var gY, gZ, g0, g, n, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, bO, L, hg, hh, hi, hj, hk, bP, bQ, hl, hm, hn int32
	var ho, bR, N, hp, hq, hr, hs, ht, hu, bS, bT, hv, hw, hx, hy int32
	var d, bU, bV, hz, hA, hB, bW, hC, hD, bX, bY, bZ, b0, hE, hF, hG int64
	var hH, b1, b2, b3, b4, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, b5, h, hU, hV, hW, hX, hY, b6, hZ, h0, h1, h2, i, b7, b8 int64
	var h3, b9, h4, h5, h6, h7, h8, h9, ia, ib, ic, ca, id, cb, cc, ie int64
	var ig, ih, ii, ij, cd, ik, il, im, in, io, ip, iq, ir, is, it, iu int64
	var iv, iw, ix, ce, iy, iz, iA, iB, iC, cf, iD, iE, iF, iG, iH, iI int64
	var iJ, cg, ch, iK, iL, iM, iN, iO, ci, iP, iQ, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, ao, ap, i6, i7, i8, i9 int64
	var cj, ck, cl, cm, cn, co, cp, cq, ja, jb, jc, jd, je, jf, jg, jh int64
	var ji, jj, jk, jl, cr, cs, jm, jn, ct, O, jo, jp, jq, jr, aq, ar int64
	var js, jt, cu, cv, cw, cx, ju, cy, jv, jw, P, cz, jx, jy, jz, cA int64
	var cB, Q, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, cC, cD, jK, R int64
	var cE, jL, jM, jN, jO, jP, cF, cG, jQ, jR, jS, jT, cH, cI, jU, jV int64
	var cJ, cK, jW, jX, jY, jZ, as, at, cL, cM, cN, j0, j1, j2, j3, j4 int64
	var j5, j6, cO, cP, j7, j8, cQ, cR, j9, cS, ka, kb, cT, cU, j, kc int64
	var kd, ke, kf, k, cV, cW, kg, kh, ki, kj, kk, kl, km, cX, cY, kn int64
	var ko, kp, kq, kr, au, ks, kt, cZ, ku, av, aw, c0, c1, kv, kw, c2 int64
	var c3, c4, c5, c6, c7, c8, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var ax, kH, kI, c9, kJ, ay, az, da, db, kK, kL, dc, dd, de, df, dg int64
	var dh, di, kM, kN, kO, kP, kQ, kR, kS, kT, kU, dj, kV, kW, dk, dl int64
	var dm, dn, kX, kY, do, kZ, k0, k1, k2, k3, k4, k5, k6, dp, dq, k7 int64
	var k8, k9, la, lb, dr, ds, S, lc, ld, dt, du, le, lf, lg, lh, dv int64
	var li, lj, dw, dx, dy, dz, lk, ll, lm, ln, lo, lp, lq, lr, dA, dB int64
	var ls, lt, lu, lv, lw, dC, dD, T, dE, dF, lx, ly, dG, dH, lz, lA int64
	var lB, lC, dI, dJ, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, dK, dL int64
	var lN, dM, lO, lP, lQ, U, V, dN, dO, lR, lS, dP, lT, lU, dQ, dR int64
	var dS, dT, dU, lV, lW, lX, lY, lZ, dV, l5, l6, dW, dX, aA, aB, dY int64
	var dZ, l7, l8, d0, l9, ma, mb, mc, d1, d2, d3, d4, d5, d6, md, me int64
	var mf, mg, d7, d8, mh, mi, d9, ea, eb, ec, ed, mj, ee, W, mk, ml int64
	var mm, X, mn, mo, mp, mq, ef, eg, eh, ei, mr, ms, mt, mu, ej, ek int64
	var aC, aD, el, em, mv, mw, mx, my, mz, mA, mB, en, eo, Y, mC, mD int64
	var mE, mF, ep, eq, mG, mH, er, es, et, eu, ev, mI, ew, mJ, Z, mK int64
	var mL, mM, mN, mO, mP, ex, ey, aa, ez, eA, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, m0, m1, eB, eC, eD, eE, m2, m3, m4, eF, eG, eH int64
	var eI, ab, m5, m6, eJ, eK, m7, m8, m9, na int64
	var nb, nc, eL, eM, eN, eO, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm float64
	var nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, eP, eQ, nz, eR float64
	var eS, nA, nB, eT, eU, nC, nD, eV, eW, eX, eY, nE, nF, nG, nH, nI float64
	var eZ, e0, nJ, nK, nL, nM, nN, e1, e2, e3, e4, e5, e6, e7, nO, nP float64
	var nQ, e8, nR, nS, nT float64
	e9 = m.G0
	b = e9 - 6512
	m.G0 = b
	if 33030144 <= uint32(b+4464) {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fa-(b+4464)) < 131073 {
		goto r
	}
	Fn8678(m, b+4464)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	o = Fn10114(m, l1, 1)
	a = m.M
	e = c + o
	nb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = nb
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bU)
	if uint32(base.I32_wrap_i64(bU)) < 3 {
		goto L
	}
	Fn10056(m, o)
	a = m.M
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(aE)
	aF = c + aE
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	nc = *(*float64)(unsafe.Add(a, uint32(aF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bV
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hz
	Fn10157(m, b+4416, b+3296, 455016, 4082352)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if fd != 6 {
		goto M
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hB
	Fn8778(m, b+3968, b+3216)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if 1 < uint64(bW+-1) {
		goto N
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto s
	}
t:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hP
	Fn9881(m, b+3952, b+3120, b+3104)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = hR
O:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hT
P:
	aG = 0
	aH = Fn10106(m, aG, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aH))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(aH)
	fk = *(*int32)(unsafe.Add(a, _consts[48]))
	fl = Fn10113(m, fk+3539, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(fl)
	b5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b5
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	fm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = h
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hY
	Fn623(m, b+4304, b+3088, fm, b+3072, b+3056, b+3040, b+3024)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if 1 < uint64(b6+-1) {
		goto Q
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) == 1 {
		goto u
	}
v:
	a0 = 0
	np = *(*float64)(unsafe.Add(a, uint32(l3)))
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ji == 7 {
		goto R
	}
	z = a0
S:
	if z == 0 {
		A = a0
		goto T
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fS
T:
	if A == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[49])))
	if int32(uint32(af)>>16) != A {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a1 = c + fT
	a2 = af & 65535
	a3 = a2 << 3
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jj
	nq = *(*float64)(unsafe.Add(a, uint32(a1+a3+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nq
U:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cr
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jn
	Fn9881(m, b+4224, b+2512, b+2496)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if ct == 0 {
		goto V
	}
	if ct != 7 {
		goto x
	}
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if base.I32_trunc_sat_f64_u(nr) != 0 {
		goto x
	}
V:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = O
W:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	cy = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cy
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(a4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jv
	a5 = c + a4
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+304)))
	ns = *(*float64)(unsafe.Add(a, uint32(a5)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = jw
	ag = 0
	a6 = Fn10106(m, ag, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+a6))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(a7)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = P
	a8 = c + a7
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+320)))
	nt = *(*float64)(unsafe.Add(a, uint32(a8)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = P
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jz
	Fn9870(m, b+3952, b+2416, b+2400, b+2384)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cB
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Q
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cA
	Fn9876(m, b+4176, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jF
	nu = *(*float64)(unsafe.Add(a, uint32(l3)))
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jG == 7 {
		goto X
	}
	B = 0
Y:
	if B == 0 {
		C = ag
		goto Z
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = f2
Z:
	if C == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[50])))
	if int32(uint32(ah)>>16) != C {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a9 = c + f3
	ba = ah & 65535
	bb = ba << 3
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jH
	nv = *(*float64)(unsafe.Add(a, uint32(a9+bb+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nv
aa:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(bc)
	bd = c + bc
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jK
	nw = *(*float64)(unsafe.Add(a, uint32(bd)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nw
	be = 0
	bf = Fn10106(m, be, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bf))) = be
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(bf)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cE
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = R
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cE
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jP
	Fn9876(m, b+3952, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cG
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jS
	Fn9870(m, b+3952, b+2224, b+2208, b+2192)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cH
	cI = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cI
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cI
	Fn9900(m, b+4160, b+2176, b+2160)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cJ
	cK = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cJ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jX
	Fn9900(m, b+4448, b+2144, b+2128)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jZ
	Fn10157(m, b+3952, b+2112, 268120, 4084656)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = as
	Fn10157(m, b+3952, b+2096, 435160, 4084728)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cL
	bg = *(*int32)(unsafe.Add(a, _consts[48]))
	gb = Fn10113(m, bg+3537, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(gb)
	cN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cN
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = j4
	Fn9870(m, b+3952, b+2080, b+2064, b+2048)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j6
	Fn10157(m, b+3952, b+2032, 456752, 4085016)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cO
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j8
	Fn9881(m, b+4144, b+2016, b+2000)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cR
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j9
	cS = cR & 4294967295
	if cS == 72 {
		goto ab
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kb
	Fn9115(m, b+3952, b+1984)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cT
	Fn10116(m, b+1968)
	a = m.M
ab:
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	bh = base.I32_trunc_sat_f64_u(nx)
	ai = c + bh
	f = 0
b:
	if cS != 72 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bi <= f {
		goto f
	}
	if uint32(bi) <= uint32(f) {
		goto g
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(gg) <= uint32(f) {
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+gh+f<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = j
h:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dL
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lN
	if base.I32_wrap_i64(dL) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(bh)
	dM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dM
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lO
	Fn9424(m, b+3952, b+1056, f)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lQ
ae:
	g = f + 1
	n = b + 4384
i:
	U = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U
	V = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	Fn10157(m, b+3952, b+1040, 102664, 4085088)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dN
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lS
	Fn9881(m, b+3680, b+1024, b+1008)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(dP+-1) {
		goto af
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) != 1 {
		f = g
		goto b
	}
ag:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dQ
	Fn10157(m, b+3952, b+976, 453176, 4085160)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dS
	g5 = Fn10113(m, bg+3538, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(g5)
	dU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lZ
	Fn9870(m, b+4112, b+960, b+944, b+928)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if 1 < uint64(dV+-1) {
		goto ah
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) == 1 {
		goto z
	}
A:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eB
	Fn10157(m, b+3952, b+128, 435256, 4085952)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 37
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.F64_convert_i32_u(bS)
	bT = c + bS
	m2 = int64(*(*uint8)(unsafe.Add(a, uint32(bT)+352)))
	nT = *(*float64)(unsafe.Add(a, uint32(bT)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m4
	Fn10157(m, b+3952, b+112, 214592, 4086024)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	Fn10157(m, b+3952, b+96, 133880, 4086096)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eI
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	Fn9870(m, b+3952, b+80, b+64, b+48)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = eK
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = na
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	Fn9870(m, b+3952, b+32, b+16, b)
	a = m.M
	hy = m.ExcPending
	if hy == 0 {
		f = g
		goto b
	}
a:
	return
M:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = b1
	Fn10157(m, b+4272, b+3280, 96720, 6231840)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = b4
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = hL
	Fn9870(m, b+4400, b+3264, b+3248, b+3232)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto P
s:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bX
	Fn10157(m, b+4352, b+3184, 96720, 4082424)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b0
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hH
	Fn9870(m, b+4384, b+3168, b+3152, b+3136)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto O
N:
	if bW == 0 {
		goto t
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hD
	fe = Fn10003(m, b+3200)
	a = m.M
	if fe == 0 {
		goto t
	}
	goto s
d:
	m.G0 = b + 6512
	return
u:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h2
	nd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	aI = base.I32_trunc_sat_f64_u(nd)
	p = c + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ < 1 {
		goto ai
	}
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	l = 0
	aK = aJ
	ac = c
aj:
	if uint32(aK) <= uint32(l) {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(fq) <= uint32(l) {
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ac+fr)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = i
k:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = b8
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h3
	if base.I32_wrap_i64(b8) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(aI)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b9
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h4
	Fn9424(m, b+3952, b+2992, l)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h6
al:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h8
	aM = 0
	ne = *(*float64)(unsafe.Add(a, uint32(l3)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h9 == 7 {
		goto am
	}
	q = aM
an:
	if q == 0 {
		r = aM
		goto ao
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ft
ao:
	if r == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4083936+r<<2&28)))
	if int32(uint32(ad)>>16) != r {
		goto B
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aN = c + fu
	aO = ad & 65535
	aP = aO << 3
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ia
	nf = *(*float64)(unsafe.Add(a, uint32(aN+aP+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nf
ap:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ca
	id = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = id
	if base.I32_wrap_i64(ca) != 72 {
		goto aq
	}
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	fw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ng))+12))
	if fw == 0 {
		goto ar
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cb
	Fn10157(m, b+4336, b+2864, 111680, 4084008)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ii
	Fn9120(m, b+4240, 2)
	a = m.M
	nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	s = c + base.I32_trunc_sat_f64_u(nh)
	ni = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = ni
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ij)
	fy = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fy)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if aQ != 0 {
		goto as
	}
	fz = Fn10115(m, 456656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(fz)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cd
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = im
	Fn9394(m, b+3952, b+2848, 2270544, b+2832)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
at:
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = is
	Fn9870(m, b+4368, b+2816, b+2800, b+2784)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
au:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iJ
av:
	aU = l + 1
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU < aV {
		l = aU
		aK = aV
		ac = ac + 8
		goto aj
	}
ai:
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i1
	aW = 0
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i2 == 7 {
		goto aw
	}
	x = aW
ax:
	if x == 0 {
		y = aW
		goto ay
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fL
ay:
	if y == 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[53])))
	if int32(uint32(ae)>>16) != y {
		goto C
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aX = c + fM
	aY = ae & 65535
	aZ = aY << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = i3
	no = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = no
az:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ao
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i9
	Fn9870(m, b+3952, b+2672, b+2656, b+2640)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cl
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cj
	Fn9878(m, b+3952, b+2624, b+2608)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = co
	cp = 4683471483337441280
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cn
	Fn9900(m, b+3952, b+2592, b+2576)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jb
	fR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fR == 0 {
		goto aA
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jf
	Fn10004(m, l0, b+2560, b+2544)
	a = m.M
	goto d
Q:
	if b6 == 0 {
		goto v
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h0
	fo = Fn10003(m, b+3008)
	a = m.M
	if fo == 0 {
		goto v
	}
	goto u
j:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = b7
	goto k
ak:
	if i&4398046511104 != 0 {
		aL = b + 3952
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
am:
	q = base.I32_trunc_sat_f64_u(ne)
	goto an
B:
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ic
	Fn9162(m, b+3952, b+2976, 268120, 4083936)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto ap
aq:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cg
	Fn10157(m, b+4256, b+2960, 111680, 6231984)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = iN
	Fn9120(m, b+4064, 2)
	a = m.M
	nl = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	w = c + base.I32_trunc_sat_f64_u(nl)
	nm = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = nm
	iO = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(iO)
	fH = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(fH)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if aT != 0 {
		goto aB
	}
	fI = Fn10115(m, 904712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(fI)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ci
	iP = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iR
	Fn9394(m, b+3952, b+2944, 4084080, b+2928)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
aC:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iX
	Fn9870(m, b+3952, b+2912, b+2896, b+2880)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iZ
	goto av
ar:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iu
	Fn9120(m, b+3952, 2)
	a = m.M
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iw
	nj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	t = c + base.I32_trunc_sat_f64_u(nj)
	nk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = nk
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(ix)
	fC = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fC)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if aR != 0 {
		goto aD
	}
	fD = Fn10115(m, 456680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(fD)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ce
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iA
	Fn9394(m, b+3952, b+2768, 2270616, b+2752)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
aE:
	u = Fn10049(m, fp, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iC
	Fn10109(m, u, aS, b+2736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(u)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cf
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iF
	Fn9301(m, b+3952, b+2720, b+2704)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iH
	goto au
as:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aQ)
	goto at
aD:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aR)
	goto aE
aB:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aT)
	goto aC
aw:
	x = base.I32_trunc_sat_f64_u(nn)
	goto ax
C:
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = i5
	Fn9162(m, b+3952, b+2688, 435256, 4084152)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto az
aA:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jh
	goto d
R:
	z = base.I32_trunc_sat_f64_u(np)
	goto S
w:
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jl
	Fn9162(m, b+3952, b+2528, 433000, 4084224)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto U
x:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jp
	Fn10157(m, b+4432, b+2480, 214592, 4084296)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jr
	Fn10157(m, b+3952, b+2464, 135208, 4084368)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aq
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jt
	Fn10157(m, b+3952, b+2448, 214592, 4084440)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cu
	Fn10157(m, b+3952, b+2432, 135192, 4084512)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cw
	goto W
X:
	B = base.I32_trunc_sat_f64_u(nu)
	goto Y
y:
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jJ
	Fn9162(m, b+3952, b+2304, 435256, 4084584)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto aa
g:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = dK
	goto h
f:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if ki != 0 {
		goto aF
	}
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(nz) == 0 {
		goto aG
	}
aF:
	Fn10117(m)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kk
	Fn9116(m, b+3952, b+1920)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
aG:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = km
	Fn10157(m, b+3952, b+1904, 456824, 4086168)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cX
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ko
	Fn9881(m, b+3952, b+1888, b+1872)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kr
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = au
	if 1 < uint64(au+-1) {
		goto aH
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto D
	}
l:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kG
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	if 1 < uint64(ax+-1) {
		goto aI
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) == 1 {
		goto E
	}
m:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = kU
	dj = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if 1 < uint64(dj+-1) {
		goto aJ
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto F
	}
c:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if 1 < uint64(dv+-1) {
		goto aK
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto G
	}
n:
	dI = 4691592613659148288
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dJ
	lD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dJ
	Fn9900(m, b+3952, b+1120, b+1104)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lG
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gZ == 0 {
		goto aL
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lK
	Fn10004(m, l0, b+1088, b+1072)
	a = m.M
	goto d
ac:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kd
	Fn9207(m, b+3952, b+1952)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = kf
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	aj = c + base.I32_trunc_sat_f64_u(ny)
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(gj) < 3 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(gk) <= 2 {
		goto o
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+gl)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = k
p:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if 1 < uint64(cW+-1) {
		goto aN
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) != 1 {
		g = f
		n = b + 4272
		goto i
	}
	goto f
ad:
	if j&4398046511104 != 0 {
		bj = b + 3952
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
o:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cV
	goto p
aM:
	if k&4398046511104 != 0 {
		bk = b + 3696
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
aN:
	bl = b + 4272
	if cW == 0 {
		g = f
		n = bl
		goto i
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kh
	gm = Fn10003(m, b+1936)
	a = m.M
	if gm == 0 {
		g = f
		n = bl
		goto i
	}
	goto f
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(bm)
	bn = c + bm
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+128)))
	nA = *(*float64)(unsafe.Add(a, uint32(bn)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cZ
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ku
	Fn10157(m, b+3952, b+1840, 6328, 4086240)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = av
	Fn10157(m, b+3952, b+1824, 456856, 4086312)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c0
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kw
	Fn10157(m, b+3952, b+1808, 214592, 4086384)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c2
	Fn10157(m, b+3952, b+1792, 127048, 4086456)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(bo)
	bp = c + bo
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+416)))
	nB = *(*float64)(unsafe.Add(a, uint32(bp)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c6
	c7 = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c8
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c6
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kB
	Fn9933(m, b+3952, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kD
	goto l
aH:
	if au == 0 {
		goto l
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kt
	gr = Fn10003(m, b+1856)
	a = m.M
	if gr == 0 {
		goto l
	}
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(bq)
	br = c + bq
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(br)+128)))
	nC = *(*float64)(unsafe.Add(a, uint32(br)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c9
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kJ
	Fn10157(m, b+3952, b+1680, 6328, 4086528)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ay
	Fn10157(m, b+3952, b+1664, 456856, 4086600)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = da
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kL
	Fn10157(m, b+3952, b+1648, 214592, 4086672)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dc
	Fn10157(m, b+3952, b+1632, 127048, 4086744)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(bs)
	bt = c + bs
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+416)))
	nD = *(*float64)(unsafe.Add(a, uint32(bt)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dg
	dh = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = di
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dg
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kQ
	Fn9933(m, b+3952, b+1616, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kS
	goto m
aI:
	if ax == 0 {
		goto m
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kI
	gx = Fn10003(m, b+1696)
	a = m.M
	if gx == 0 {
		goto m
	}
	goto E
F:
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dk
	dl = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dl
	dm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dm
	dn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dn
	kX = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dn
	Fn9901(m, b+3952, b+1520, b+1504, b+1488)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(do+-1) {
		goto aO
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) != 1 {
		goto q
	}
	goto c
aJ:
	if dj == 0 {
		goto c
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kW
	gD = Fn10003(m, b+1536)
	a = m.M
	if gD == 0 {
		goto c
	}
	goto F
q:
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k2
	bu = 0
	nE = *(*float64)(unsafe.Add(a, uint32(l3)))
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k3 == 7 {
		goto aP
	}
	D = bu
aQ:
	if D == 0 {
		E = bu
		goto aR
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = gG
aR:
	if E == 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[56])))
	if int32(uint32(ak)>>16) != E {
		goto H
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bv = c + gH
	bw = ak & 65535
	bx = bw << 3
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = k4
	nF = *(*float64)(unsafe.Add(a, uint32(bv+bx+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nF
aS:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(by)
	bz = c + by
	k7 = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k7
	nG = *(*float64)(unsafe.Add(a, uint32(bz)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nG
	bA = 0
	nH = *(*float64)(unsafe.Add(a, uint32(l3)))
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k8 == 7 {
		goto aT
	}
	F = bA
aU:
	if F == 0 {
		G = bA
		goto aV
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = gJ
aV:
	if G == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[57])))
	if int32(uint32(al)>>16) != G {
		goto I
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bB = c + gK
	bC = al & 65535
	bD = bC << 3
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = k9
	nI = *(*float64)(unsafe.Add(a, uint32(bB+bD+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nI
aW:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ds
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = S
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	Fn9870(m, b+3952, b+1424, b+1408, b+1392)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = du
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lg
	Fn9870(m, b+3952, b+1376, b+1360, b+1344)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto c
aO:
	if do == 0 {
		goto q
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k0
	gF = Fn10003(m, b+1472)
	a = m.M
	if gF != 0 {
		goto c
	}
	goto q
aP:
	D = base.I32_trunc_sat_f64_u(nE)
	goto aQ
H:
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k6
	Fn9162(m, b+3952, b+1456, 435256, 4086816)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto aS
aT:
	F = base.I32_trunc_sat_f64_u(nH)
	goto aU
I:
	la = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lb
	Fn9162(m, b+3952, b+1440, 214592, 4086888)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto aW
G:
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dw
	dx = 4683885174587392000
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dx
	dy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dy
	dz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dz
	lk = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dz
	Fn9901(m, b+3952, b+1312, b+1296, b+1280)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ln
	bE = 0
	nJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lo == 7 {
		goto aX
	}
	H = bE
aY:
	if H == 0 {
		I = bE
		goto aZ
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gQ
aZ:
	if I == 0 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[58])))
	if int32(uint32(am)>>16) != I {
		goto J
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bF = c + gR
	bG = am & 65535
	bH = bG << 3
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = lp
	nK = *(*float64)(unsafe.Add(a, uint32(bF+bH+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nK
a0:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(bI)
	bJ = c + bI
	ls = int64(*(*uint8)(unsafe.Add(a, uint32(bJ)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ls
	nL = *(*float64)(unsafe.Add(a, uint32(bJ)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nL
	bK = 0
	nM = *(*float64)(unsafe.Add(a, uint32(l3)))
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lt == 7 {
		goto a1
	}
	J = bK
a2:
	if J == 0 {
		K = bK
		goto a3
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gT
a3:
	if K == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[59])))
	if int32(uint32(an)>>16) != K {
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bL = c + gU
	bM = an & 65535
	bN = bM << 3
	lu = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = lu
	nN = *(*float64)(unsafe.Add(a, uint32(bL+bN+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = nN
a4:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dD
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = T
	dE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dE
	dF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dF
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dE
	Fn9876(m, b+3952, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dH
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lB
	Fn9870(m, b+3952, b+1168, b+1152, b+1136)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto n
aK:
	if dv == 0 {
		goto n
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lj
	gO = Fn10003(m, b+1328)
	a = m.M
	if gO == 0 {
		goto n
	}
	goto G
aX:
	H = base.I32_trunc_sat_f64_u(nJ)
	goto aY
J:
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lr
	Fn9162(m, b+3952, b+1264, 435256, 4086960)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto a0
a1:
	J = base.I32_trunc_sat_f64_u(nM)
	goto a2
K:
	lv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lw
	Fn9162(m, b+3952, b+1248, 214592, 4087032)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto a4
aL:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lM
	goto d
af:
	if dP == 0 {
		f = g
		goto b
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lU
	g3 = Fn10003(m, b+992)
	a = m.M
	if g3 == 0 {
		f = g
		goto b
	}
	goto ag
z:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dW
	Fn10157(m, b+3952, b+896, 434584, 4085304)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aB
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dY
	dZ = 4691590964391706624
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l8
	Fn9870(m, b+4096, b+880, b+864, b+848)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if 1 < uint64(d0+-1) {
		goto a5
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	e6 = float64(0)
	if base.F64_gt(e5, e6)|base.F64_lt(e5, e6) != 1 {
		goto e
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(bP)
	bQ = c + bP
	mz = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+384)))
	nQ = *(*float64)(unsafe.Add(a, uint32(bQ)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mB
	Fn10157(m, b+3952, b+816, 368, 4085664)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eo
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eo
	Fn9870(m, b+3952, b+800, b+784, b+768)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mF
a7:
	ep = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ep
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eq
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eq
	Fn9900(m, b+3952, b+384, b+368)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = er
	Fn10157(m, b+3952, b+352, 435256, 4085736)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = eu
	ev = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ev
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e8
	N = c + bR
	mI = int64(*(*uint8)(unsafe.Add(a, uint32(N)+400)))
	nR = *(*float64)(unsafe.Add(a, uint32(N)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ev
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(N)+368)))
	nS = *(*float64)(unsafe.Add(a, uint32(N)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mJ
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mL
	Fn9870(m, b+3952, b+336, b+320, b+304)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mP
	Fn10157(m, b+3952, b+288, 214592, 4085808)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	Fn10157(m, b+4048, b+272, 133880, 4085880)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aa
	ez = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ez
	eA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mV
	Fn9933(m, b+4032, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m1
	Fn9870(m, b+3952, b+176, b+160, b+144)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	f = g
	goto b
ah:
	if dV == 0 {
		goto A
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l6
	g7 = Fn10003(m, b+912)
	a = m.M
	if g7 == 0 {
		goto A
	}
	goto z
e:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mc
	Fn10157(m, b+3952, b+752, 268120, 4085376)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d1
	Fn10157(m, b+3952, b+736, 433696, 4085448)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = d4
	d5 = 4691591651586473984
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d5
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d3
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = me
	Fn9870(m, b+3952, b+720, b+704, b+688)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mg
	d7 = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mi
	Fn9900(m, b+3952, b+672, b+656)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d9
	Fn10157(m, b+3952, b+640, 434760, 4085520)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ec
	ed = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ed
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	e7 = base.F64_convert_i32_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e7
	L = c + bO
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(L)+352)))
	nO = *(*float64)(unsafe.Add(a, uint32(L)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ed
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(L)+368)))
	nP = *(*float64)(unsafe.Add(a, uint32(L)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ee
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = W
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mk
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mm
	Fn9870(m, b+4080, b+624, b+608, b+592)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mq
	Fn9870(m, b+3952, b+576, b+560, b+544)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eg
	eh = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eh
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ei
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	Fn9876(m, b+3952, b+528, b+512, b+496, b+480)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	Fn10157(m, b+3952, b+464, 434568, 4085592)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aD
	el = 4691590964391706624
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = my
	Fn9876(m, b+3952, b+448, b+432, b+416, b+400)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto a7
a5:
	if d0 == 0 {
		goto e
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ma
	ha = Fn10003(m, b+832)
	a = m.M
	if ha != 0 {
		goto a6
	}
	goto e
	goto e
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d7, b, d8, d9, ea, eb, ec, ax, n, o, ed, p, Z, ee, ay, az int32
	var aA, ef, eg, eh, ei, i, c, e, ej, ek, el, aB, aa, em, en, eo int32
	var aC, ep, eq, aD, aE, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var aF, aG, eC, aH, q, eD, r, ab, eE, aI, aJ, aK, eF, eG, aL, eH int32
	var aM, s, eI, t, ac, eJ, aN, aO, aP, eK, aQ, u, eL, v, ad, eM int32
	var aR, aS, aT, eN, eO, eP, eQ, eR, eS, eT, eU, aU, w, eV, x, ae int32
	var eW, aV, aW, aX, eX, eY, eZ, e0, aY, y, e1, z, af, e2, aZ, a0 int32
	var a1, e3, e4, e5, e6, e7, e8, e9, fa, fb, a2, A, fc, B, ag, fd int32
	var a3, a4, a5, fe, ff, fg, fh, a6, C, fi, D, ah, fj, a7, a8, a9 int32
	var fk, fl, fm, fn, ba, E, fo, F, ai, fp, bb, bc, bd, fq, fr, fs int32
	var ft, be, G, fu, H, aj, fv, bf, bg, bh, fw, fx, fy, bi, I, fz int32
	var J, ak, fA, bj, bk, bl, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, bm, K, fR, L, al, fS, bn, bo, bp, fT int32
	var fU, fV, fW, fX, bq, N, fY, O, am, fZ, br, bs, bt, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bu, an, f, bv, ga, gb, gc, ao, gd int32
	var ge, gf, bw, bx, gg, gh, gi, k, l, gj, by, P, gk, Q, ap, gl int32
	var bz, bA, bB, gm, gn, gp, gq, gr, bC, R, gs, S, aq, gt, bD, bE int32
	var bF, gu, gv, gw, gx, gy, gz, gA, bG, T, gB, U, ar, gC, bH, bI int32
	var bJ, gD, gE, gF, bK, V, gG, W, as, gH, bL, bM, bN, gI, gJ, gK int32
	var gL, bO, X, gM, Y, at, gN, bP, bQ, bR, gO, gP, gQ, gR, gS, bS int32
	var gT, gU, gV, gW, gX, gY int32
	var d, bT, gZ, g0, bU, g1, g2, g3, g4, g5, g6, g7, bV, bW, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bX, bY, hk, hl, bZ, b0 int64
	var hm, hn, b1, b2, ho, hp, b3, hq, hr, hs, ht, hu, hv, hw, hx, b4 int64
	var b5, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, b6, b7, hO, hP, b8, b9, hQ, hR, hS, hT, hU, hV, ca, hW, hX int64
	var cb, hY, hZ, h0, h1, cc, h2, h3, cd, h4, h5, h6, h7, ce, h8, h9 int64
	var cf, ia, ib, ic, id, ie, ig, cg, ch, ih, ii, ci, cj, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ck, cl, ix, iy, cm int64
	var cn, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, co, cp, iR, iS, cq, cr, iT, iU, cs, ct, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, cu, cv, i9, ja, cw int64
	var cx, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, jH, jI, jJ, jK, cy, cz, jL, jM, cA, cB, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, cC, cD, j5 int64
	var j6, cE, cF, j7, j8, cG, cH, j9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, cI, cJ, kn, ko, cK, cL, kp, kq, kr, ks, kt int64
	var ku, cM, kv, kw, cN, kx, ky, kz, kA, kB, kC, cO, cP, kD, kE, cQ int64
	var cR, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, cS, cT, kR int64
	var kS, cU, cV, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, cW int64
	var k5, k6, cX, k7, k8, k9, la, lb, lc, ld, le, cY, cZ, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, c0, c1, lv int64
	var lw, c2, c3, lx, ly, lz, lA, lB, lC, lD, lE, c4, c5, lF, lG, c6 int64
	var c7, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV int64
	var lW, lX, lY, c8, c9, lZ, l5, da, db, l6, l7, l8, l9, ma, mb, mc int64
	var md, me, mf, mg, mh, mi, mj, dc, dd, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, de, mu, mv, df, mw, mx, my, mz, mA, mB, mC, mD, dg int64
	var dh, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, di int64
	var dj, mS, dk, mT, mU, mV, mW, g, mX, mY, h, dl, dm, mZ, m0, m1 int64
	var m2, m3, dn, do, m4, dp, m5, m6, m7, au, av, dq, m8, m9, na, nb int64
	var nc, nd, ne, dr, ds, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, aw, dt, nx, ny, nz, nA, nB, nC, du int64
	var dv, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, dw, nN, nO, dx, dy int64
	var nP, nQ, dz, dA, nR, nS, dB, nT, nU, nV, nW, nX, nY, dC, dD, nZ int64
	var n0, dE, dF, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, dG int64
	var dH, od, oe, dI, dJ, of, og, oh, oi, oj, ok, dK, ol, om, dL, on int64
	var oo, op, oq, or, os, dM, dN, ot, ou, dO, dP, ov, ow, ox, oy, oz int64
	var oA, dQ, dR, dS, oB, oC, oD, oE, oF, dT, dU, dV, dW, dX, dY, dZ int64
	var j, d0, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, d1, d2, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, d3 int64
	var o2, o3, o4, o5, o6, d4, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg float64
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw float64
	var px, py, d5, d6, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK float64
	var pL float64
	d7 = m.G0
	b = d7 - 6192
	m.G0 = b
	if 33030144 <= uint32(b+4080) {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d8-(b+4080)) < 131073 {
		goto j
	}
	Fn8678(m, b+4080)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bT == d {
		goto k
	}
	if bT != 7 {
		goto H
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(o2) == 0 {
		goto k
	}
H:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = g0
	Fn10157(m, b+6176, b+3552, 622144, 5918856)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = o3
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bU
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = g1
	Fn10157(m, b+6176, b+3536, 111736, 5918928)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if ec != 7 {
		goto I
	}
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if base.I32_trunc_sat_f64_u(o4) == 0 {
		goto J
	}
I:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = g3
	ax = 0
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	o5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto K
	}
	o = ax
L:
	if o == 0 {
		p = ax
		goto M
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = ed
M:
	if p == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[62])))
	if int32(uint32(Z)>>16) != p {
		goto l
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	ay = n + ee
	az = Z & 65535
	aA = az << 3
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = g5
	o6 = *(*float64)(unsafe.Add(a, uint32(ay+aA+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = o6
N:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bV
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g9
	Fn10157(m, b+4000, b+3504, 111736, 5919072)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	he = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hc
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hh
	Fn9876(m, b+6176, b+3488, b+3472, b+3456, b+3440)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
J:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = hj
	Fn10157(m, b+6176, b+3424, 139696, 5919144)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bX
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d4
	i = base.I32_wrap_i64(bX)
	if i|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	e = c + base.I32_trunc_sat_f64_u(d4)
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ej + -2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	case 3:
		goto Q
	case 4:
		goto R
	case 6:
		goto S
	}
b:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	Fn10157(m, b+6176, b+96, 139696, 5923968)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dS
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = oB
	if dS&4294967167 != 67 {
		goto T
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = oD
m:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dU
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = 4693594068419084288
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = 4681425292198150144
	bS = b + 6176
	Fn10143(m, bS, 3, b+3568)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dX
	dY = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = dZ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = j
	d0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, bS, b+64, b+48, b+32, b+16)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b))) = oH
	Fn10015(m, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	m.G0 = b + 6192
	return
U:
	oI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oL
	Fn10155(m, b+4032, b+256, 871976, 5919432, 1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oP
	Fn10157(m, b+6176, b+240, 111736, 5919504)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d1
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oR
	Fn10157(m, b+3952, b+224, 3152, 5919576)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oV = *(*int64)(unsafe.Add(a, uint32(l2)))
	oW = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oU
	o0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o1
	Fn9933(m, b+6176, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto c
V:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dK
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = om
	dL = 4683786218540892160
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	gL = Fn10130(m, b+672, b+656)
	a = m.M
	if gL == 0 {
		goto b
	}
	on = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = oo
	bO = 0
	pK = *(*float64)(unsafe.Add(a, uint32(l2)))
	op = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if op == 7 {
		goto W
	}
	X = bO
X:
	if X == 0 {
		Y = bO
		goto Y
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = gM
Y:
	if Y == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[69])))
	if int32(uint32(at)>>16) != Y {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	bP = c + gN
	bQ = at & 65535
	bR = bQ << 3
	oq = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oq
	pL = *(*float64)(unsafe.Add(a, uint32(bP+bR+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pL
Z:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dM
	ot = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ou
	Fn10157(m, b+6176, b+624, 142488, 5923608)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dP
	ov = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ox
	oz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oA
	Fn9876(m, b+6176, b+608, b+592, b+576, b+560)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto c
aa:
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dA
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nS
	dB = 4683241685407236096
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dA
	gA = Fn10130(m, b+3040, b+3024)
	a = m.M
	if gA == 0 {
		goto b
	}
	nT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = nU
	bG = 0
	pG = *(*float64)(unsafe.Add(a, uint32(l2)))
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nV == 7 {
		goto ab
	}
	T = bG
ac:
	if T == 0 {
		U = bG
		goto ad
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = gB
ad:
	if U == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[70])))
	if int32(uint32(ar)>>16) != U {
		goto o
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bH = c + gC
	bI = ar & 65535
	bJ = bI << 3
	nW = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nW
	pH = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pH
ae:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dC
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = n0
	Fn10157(m, b+6176, b+2992, 142488, 5923752)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dF
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = n3
	n5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = n6
	Fn9876(m, b+6176, b+2976, b+2960, b+2944, b+2928)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = n8
	bK = 0
	pI = *(*float64)(unsafe.Add(a, uint32(l2)))
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n9 == 7 {
		goto af
	}
	V = bK
ag:
	if V == 0 {
		W = bK
		goto ah
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = gG
ah:
	if W == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[71])))
	if int32(uint32(as)>>16) != W {
		goto p
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	bL = c + gH
	bM = as & 65535
	bN = bM << 3
	oa = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = oa
	pJ = *(*float64)(unsafe.Add(a, uint32(bL+bN+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pJ
ai:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dG
	od = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oe
	Fn10157(m, b+6176, b+2896, 142504, 5923896)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dJ
	of = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oh
	oj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ok
	Fn9876(m, b+6176, b+2880, b+2864, b+2848, b+2832)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto c
aj:
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dy
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nQ
	dz = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dy
	gz = Fn10130(m, b+288, b+272)
	a = m.M
	if gz != 0 {
		goto U
	}
	goto b
ak:
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dw
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nO
	dx = 4683233988825841664
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dw
	gy = Fn10130(m, b+704, b+688)
	a = m.M
	if gy == 0 {
		goto b
	}
	goto c
k:
	Fn10017(m, 42, 96968)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o = base.I32_trunc_sat_f64_u(o5)
	goto L
l:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g7
	Fn9162(m, b+6176, b+3520, 871928, 5919000)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto N
al:
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = de
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = mv
	df = 4683239486383980544
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = de
	f3 = Fn10130(m, b+2288, b+2272)
	a = m.M
	if f3 == 0 {
		goto b
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mz
	Fn10155(m, b+4032, b+2256, 871976, 5922744, 1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = mD
	Fn10157(m, b+6176, b+2240, 111736, 5922816)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dg
	mE = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mF
	Fn10157(m, b+3952, b+2224, 97168, 5922888)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	mK = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mI
	mO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mP
	Fn9933(m, b+6176, b+2208, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mR
	Fn10157(m, b+4048, b+2128, 142104, 5922960)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dj
	mS = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mS
	dk = dj & 4294967295
	if dk == 72 {
		goto am
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mU
	Fn9115(m, b+4016, b+2112)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mW
	Fn10116(m, b+2096)
	a = m.M
am:
	px = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	bu = base.I32_trunc_sat_f64_u(px)
	an = c + bu
	f = 0
q:
	if dk != 72 {
		goto an
	}
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if bv <= f {
		goto d
	}
	if uint32(bv) <= uint32(f) {
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(ga) <= uint32(f) {
		goto e
	}
	gb = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+gb+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = g
f:
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = do
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = m4
	if base.I32_wrap_i64(do) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(bu)
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dp
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = m5
	Fn9424(m, b+6176, b+2032, f)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = m7
ap:
	k = b + 3952
	l = f + 1
g:
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = au
	Fn10157(m, b+6176, b+2016, 97168, 5923032)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = dq
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = m8
	if base.I32_wrap_i64(dq) != 7 {
		goto aq
	}
	pA = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	if base.I32_trunc_sat_f64_u(pA) == 0 {
		goto ar
	}
aq:
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = na
	by = 0
	pB = *(*float64)(unsafe.Add(a, uint32(l2)))
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nb == 7 {
		goto as
	}
	P = by
at:
	if P == 0 {
		Q = by
		goto au
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = gk
au:
	if Q == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+5923104+Q<<2&28)))
	if int32(uint32(ap)>>16) != Q {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bz = c + gl
	bA = ap & 65535
	bB = bA << 3
	nc = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nc
	pC = *(*float64)(unsafe.Add(a, uint32(bz+bB+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pC
av:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dr
	nf = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ng
	Fn10157(m, b+3888, b+1984, 111736, 5923176)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = nk
	Fn10157(m, b+3856, b+1968, 97168, 5923248)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	no = *(*int64)(unsafe.Add(a, uint32(l2)))
	np = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nn
	nt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nu
	Fn9933(m, b+6176, b+1952, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
ar:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nw
	Fn10157(m, b+6176, b+1872, 142488, 5923320)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aw
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = dt
	if base.I32_wrap_i64(aw) != 0 {
		goto aw
	}
	pD = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.I32_trunc_sat_f64_u(pD) == 0 {
		f = l
		goto q
	}
aw:
	nx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ny
	bC = 0
	pE = *(*float64)(unsafe.Add(a, uint32(l2)))
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nz == 7 {
		goto ax
	}
	R = bC
ay:
	if R == 0 {
		S = bC
		goto az
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = gs
az:
	if S == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+5923392+S<<2&28)))
	if int32(uint32(aq)>>16) != S {
		goto s
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bD = c + gt
	bE = aq & 65535
	bF = bE << 3
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = nA
	pF = *(*float64)(unsafe.Add(a, uint32(bD+bF+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pF
aA:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = du
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = nE
	Fn10157(m, b+3872, b+1840, 142488, 5923464)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nH
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = nM
	Fn9876(m, b+6176, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	f = l
	goto q
t:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c4
	lF = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lG
	Fn10157(m, b+6176, b+3360, 111736, 5922240)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c6
	lH = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lI
	Fn10157(m, b+3952, b+3344, 97168, 5922312)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	lN = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lL
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lS
	Fn9933(m, b+6176, b+3328, b+3312, b+3296, b+3280, b+3264)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = lU
	bm = 0
	ps = *(*float64)(unsafe.Add(a, uint32(l2)))
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lV == 7 {
		goto aB
	}
	K = bm
aC:
	if K == 0 {
		L = bm
		goto aD
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fR
aD:
	if L == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[72])))
	if int32(uint32(al)>>16) != L {
		goto u
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bn = c + fS
	bo = al & 65535
	bp = bo << 3
	lW = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lW
	pt = *(*float64)(unsafe.Add(a, uint32(bn+bp+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pt
aE:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c8
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = l5
	Fn10157(m, b+6176, b+3232, 127032, 5922456)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = db
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = l8
	ma = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mb
	Fn9876(m, b+6176, b+3216, b+3200, b+3184, b+3168)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = md
	Fn10157(m, b+4048, b+3152, 127056, 5922528)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if fX != 7 {
		goto aF
	}
	pu = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.I32_trunc_sat_f64_u(pu) == 0 {
		goto c
	}
aF:
	me = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mf
	bq = 0
	pv = *(*float64)(unsafe.Add(a, uint32(l2)))
	mg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mg == 7 {
		goto aG
	}
	N = bq
aH:
	if N == 0 {
		O = bq
		goto aI
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fY
aI:
	if O == 0 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[73])))
	if int32(uint32(am)>>16) != O {
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	br = c + fZ
	bs = am & 65535
	bt = bs << 3
	mh = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = mh
	pw = *(*float64)(unsafe.Add(a, uint32(br+bt+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pw
aJ:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dc
	mk = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ml
	Fn10157(m, b+3968, b+3120, 127056, 5922672)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mo
	ms = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = mt
	Fn9876(m, b+6176, b+3104, b+3088, b+3072, b+3056)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto c
w:
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lE
	Fn9162(m, b+6176, b+3376, 871976, 5922168)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto t
aK:
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cW
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k6
	cX = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	fF = Fn10130(m, b+544, b+528)
	a = m.M
	if fF == 0 {
		goto b
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = la
	Fn10155(m, b+4032, b+512, 872024, 5921808, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = le
	Fn10157(m, b+6176, b+496, 111736, 5921880)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cY
	lf = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lg
	Fn10157(m, b+3952, b+480, 97168, 5921952)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lk = *(*int64)(unsafe.Add(a, uint32(l2)))
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lj
	lp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lq
	Fn9933(m, b+6176, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lu
	Fn10155(m, b+6176, b+384, 692704, 5922024, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c0
	lv = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lw
	Fn10157(m, b+6176, b+368, 615224, 5922096)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c3
	lx = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lz
	lB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lC
	Fn9876(m, b+6176, b+352, b+336, b+320, b+304)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto c
aL:
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cM
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kw
	cN = 4693550294112403456
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cM
	ft = Fn10130(m, b+960, b+944)
	a = m.M
	if ft == 0 {
		goto b
	}
	kx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ky
	be = 0
	po = *(*float64)(unsafe.Add(a, uint32(l2)))
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kz == 7 {
		goto aM
	}
	G = be
aN:
	if G == 0 {
		H = be
		goto aO
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = fu
aO:
	if H == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[74])))
	if int32(uint32(aj)>>16) != H {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bf = c + fv
	bg = aj & 65535
	bh = bg << 3
	kA = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kA
	pp = *(*float64)(unsafe.Add(a, uint32(bf+bh+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pp
aP:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cO
	kD = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kE
	Fn10157(m, b+6176, b+912, 615224, 5921520)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cR
	kF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kH
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kK
	Fn9876(m, b+6176, b+896, b+880, b+864, b+848)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = kM
	bi = 0
	pq = *(*float64)(unsafe.Add(a, uint32(l2)))
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kN == 7 {
		goto aQ
	}
	I = bi
aR:
	if I == 0 {
		J = bi
		goto aS
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fz
aS:
	if J == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[75])))
	if int32(uint32(ak)>>16) != J {
		goto y
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bj = c + fA
	bk = ak & 65535
	bl = bk << 3
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kO
	pr = *(*float64)(unsafe.Add(a, uint32(bj+bl+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pr
aT:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cS
	kR = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kS
	Fn10157(m, b+6176, b+816, 111736, 5921664)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cU
	kT = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kU
	Fn10157(m, b+3952, b+800, 97168, 5921736)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kX
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k4
	Fn9933(m, b+6176, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto c
aU:
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = jG
	a2 = 0
	pi = *(*float64)(unsafe.Add(a, uint32(l2)))
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jH == 7 {
		goto aV
	}
	A = a2
aW:
	if A == 0 {
		B = a2
		goto aX
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = fc
aX:
	if B == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[76])))
	if int32(uint32(ag)>>16) != B {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a3 = c + fd
	a4 = ag & 65535
	a5 = a4 << 3
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = jI
	pj = *(*float64)(unsafe.Add(a, uint32(a3+a5+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pj
aY:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cy
	jL = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jM
	Fn10157(m, b+6176, b+1712, 111736, 5920584)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cA
	jN = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jO
	Fn10157(m, b+3952, b+1696, 127168, 5920656)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	jT = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jR
	jX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jY
	Fn9933(m, b+6176, b+1680, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = j0
	a6 = 0
	pk = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto aZ
	}
	C = a6
a0:
	if C == 0 {
		D = a6
		goto a1
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = fi
a1:
	if D == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[77])))
	if int32(uint32(ah)>>16) != D {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a7 = c + fj
	a8 = ah & 65535
	a9 = a8 << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = j2
	pl = *(*float64)(unsafe.Add(a, uint32(a7+a9+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pl
a2:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cC
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j6
	Fn10157(m, b+6176, b+1584, 111736, 5920800)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cE
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j8
	Fn10157(m, b+6176, b+1568, 97168, 5920872)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cH
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	kd = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cH
	kf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kg
	Fn9933(m, b+6176, b+1552, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ki
	ba = 0
	pm = *(*float64)(unsafe.Add(a, uint32(l2)))
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kj == 7 {
		goto a3
	}
	E = ba
a4:
	if E == 0 {
		F = ba
		goto a5
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = fo
a5:
	if F == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[78])))
	if int32(uint32(ai)>>16) != F {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bb = c + fp
	bc = ai & 65535
	bd = bc << 3
	kk = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = kk
	pn = *(*float64)(unsafe.Add(a, uint32(bb+bd+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pn
a6:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cI
	kn = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ko
	Fn10157(m, b+6176, b+1456, 615224, 5921016)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cL
	kp = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kr
	kt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ku
	Fn9876(m, b+6176, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto c
C:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ck
	ix = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iy
	Fn10157(m, b+6176, b+2768, 111736, 5919720)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cm
	iz = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iA
	Fn10157(m, b+3952, b+2752, 127168, 5919792)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iD
	iJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iK
	Fn9933(m, b+6176, b+2736, b+2720, b+2704, b+2688, b+2672)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = iM
	aU = 0
	pd = *(*float64)(unsafe.Add(a, uint32(l2)))
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iN == 7 {
		goto a7
	}
	w = aU
a8:
	if w == 0 {
		x = aU
		goto a9
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = eV
a9:
	if x == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[79])))
	if int32(uint32(ae)>>16) != x {
		goto D
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aV = c + eW
	aW = ae & 65535
	aX = aW << 3
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iO
	pe = *(*float64)(unsafe.Add(a, uint32(aV+aX+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pe
ba:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = co
	iR = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iS
	Fn10157(m, b+6176, b+2640, 111736, 5919936)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cq
	iT = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iU
	Fn10157(m, b+6176, b+2624, 97168, 5920008)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = ct
	iV = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ct
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i2
	Fn9933(m, b+6176, b+2608, b+2592, b+2576, b+2560, b+2544)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = i4
	aY = 0
	pf = *(*float64)(unsafe.Add(a, uint32(l2)))
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i5 == 7 {
		goto bb
	}
	y = aY
bc:
	if y == 0 {
		z = aY
		goto bd
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = e1
bd:
	if z == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[80])))
	if int32(uint32(af)>>16) != z {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aZ = c + e2
	a0 = af & 65535
	a1 = a0 << 3
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i6
	pg = *(*float64)(unsafe.Add(a, uint32(aZ+a1+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pg
be:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cu
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ja
	Fn10157(m, b+6176, b+2512, 615224, 5920152)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cx
	jb = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jd
	jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jg
	Fn9876(m, b+6176, b+2496, b+2480, b+2464, b+2448)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ji
	Fn10157(m, b+4048, b+2432, 134776, 5920224)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if e7 != 7 {
		goto bf
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.I32_trunc_sat_f64_u(ph) == 0 {
		goto c
	}
bf:
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jm
	Fn10155(m, b+4016, b+2416, 872024, 5920296, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jq
	Fn10157(m, b+3968, b+2400, 111736, 5920368)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ju
	Fn10157(m, b+3936, b+2384, 134776, 5920440)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jx
	jD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jE
	Fn9933(m, b+6176, b+2368, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto c
F:
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
	Fn9162(m, b+6176, b+2784, 872024, 5919648)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto C
bg:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ce
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h9
	cf = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ce
	eK = Fn10130(m, b+1120, b+1104)
	a = m.M
	if eK == 0 {
		goto b
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ib
	aQ = 0
	pb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ic == 7 {
		goto bh
	}
	u = aQ
bi:
	if u == 0 {
		v = aQ
		goto bj
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = eL
bj:
	if v == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[81])))
	if int32(uint32(ad)>>16) != v {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aR = c + eM
	aS = ad & 65535
	aT = aS << 3
	id = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = id
	pc = *(*float64)(unsafe.Add(a, uint32(aR+aT+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pc
bk:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cg
	ih = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ii
	Fn10157(m, b+6176, b+1072, 111736, 5919288)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ci
	ij = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ik
	Fn10157(m, b+3952, b+1056, 3152, 5919360)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = in
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iu
	Fn9933(m, b+6176, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto c
O:
	if i != 195 {
		goto bl
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aL = eF
bm:
	if aL != 105 {
		goto b
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cc
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = h3
	cd = 4683238936628166656
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cc
	eH = Fn10130(m, b+3408, b+3392)
	a = m.M
	if eH == 0 {
		goto b
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = h5
	aM = 0
	o9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h6 == 7 {
		goto bn
	}
	s = aM
bo:
	if s == 0 {
		t = aM
		goto bp
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eI
bp:
	if t == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[82])))
	if int32(uint32(ac)>>16) != t {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aN = c + eJ
	aO = ac & 65535
	aP = aO << 3
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h7
	pa = *(*float64)(unsafe.Add(a, uint32(aN+aP+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = pa
	goto t
P:
	if i != 195 {
		goto bq
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aF = eA
br:
	aG = aF & 65535
	if aG == 116 {
		goto aa
	}
	if aG != 102 {
		goto b
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ca
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hX
	cb = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ca
	eC = Fn10130(m, b+2816, b+2800)
	a = m.M
	if eC == 0 {
		goto b
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = hZ
	aH = 0
	o7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h0 == 7 {
		goto bs
	}
	q = aH
bt:
	if q == 0 {
		r = aH
		goto bu
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = eD
bu:
	if r == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[83])))
	if int32(uint32(ab)>>16) != r {
		goto F
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aI = c + eE
	aJ = ab & 65535
	aK = aJ << 3
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = h1
	o8 = *(*float64)(unsafe.Add(a, uint32(aI+aK+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = o8
	goto C
R:
	if i != 195 {
		goto bv
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aD = ep
bw:
	aE = aD & 65535
	switch aE + -114 {
	case 0:
		goto bg
	case 1:
		goto al
	default:
	}
	if aE != 102 {
		goto b
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b0
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hn
	b1 = 4687011086145159168
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
	er = Fn10130(m, b+1760, b+1744)
	a = m.M
	if er != 0 {
		goto aU
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = b2
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hp
	b3 = 4687010536389345280
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b2
	es = Fn10130(m, b+1376, b+1360)
	a = m.M
	if es == 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ht
	Fn10155(m, b+4032, b+1344, 872024, 5921088, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hx
	Fn10157(m, b+6176, b+1328, 111736, 5921160)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = b4
	hy = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hz
	Fn10157(m, b+3952, b+1312, 127168, 5921232)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hC
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hJ
	Fn9933(m, b+6176, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hN
	Fn10155(m, b+6176, b+1216, 692704, 5921304, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b6
	hO = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hP
	Fn10157(m, b+6176, b+1200, 615224, 5921376)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = b9
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hS
	hU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hV
	Fn9876(m, b+6176, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto c
S:
	if i != 195 {
		goto bx
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aC = en
by:
	switch aC&65535 + -99 {
	case 0:
		goto ak
	case 1:
		goto aL
	default:
		goto b
	}
Q:
	if i != 195 {
		goto bz
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aB = ek
bA:
	aa = aB & 65535
	switch aa + -116 {
	case 0:
		goto aj
	case 1, 2:
		goto b
	case 3:
		goto aK
	default:
	}
	if aa == 108 {
		goto V
	}
	if aa != 98 {
		goto b
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bY
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hl
	bZ = 4683231240046772224
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	em = Fn10130(m, b+128, b+112)
	a = m.M
	if em == 0 {
		goto b
	}
	goto c
bz:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aB = el
	goto bA
bx:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aC = eo
	goto by
bv:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aD = eq
	goto bw
bq:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aF = eB
	goto br
bs:
	q = base.I32_trunc_sat_f64_u(o7)
	goto bt
bl:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aL = eG
	goto bm
bn:
	s = base.I32_trunc_sat_f64_u(o9)
	goto bo
bh:
	u = base.I32_trunc_sat_f64_u(pb)
	goto bi
G:
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ig
	Fn9162(m, b+6176, b+1088, 871976, 5919216)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto bk
a7:
	w = base.I32_trunc_sat_f64_u(pd)
	goto a8
D:
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iQ
	Fn9162(m, b+6176, b+2656, 872024, 5919864)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto ba
bb:
	y = base.I32_trunc_sat_f64_u(pf)
	goto bc
E:
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = i8
	Fn9162(m, b+6176, b+2528, 692704, 5920080)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto be
aV:
	A = base.I32_trunc_sat_f64_u(pi)
	goto aW
z:
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jK
	Fn9162(m, b+6176, b+1728, 872024, 5920512)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto aY
aZ:
	C = base.I32_trunc_sat_f64_u(pk)
	goto a0
A:
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j4
	Fn9162(m, b+6176, b+1600, 872024, 5920728)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto a2
a3:
	E = base.I32_trunc_sat_f64_u(pm)
	goto a4
B:
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = km
	Fn9162(m, b+6176, b+1472, 692704, 5920944)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto a6
aM:
	G = base.I32_trunc_sat_f64_u(po)
	goto aN
x:
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kC
	Fn9162(m, b+6176, b+928, 692704, 5921448)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto aP
aQ:
	I = base.I32_trunc_sat_f64_u(pq)
	goto aR
y:
	kP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kQ
	Fn9162(m, b+6176, b+832, 872024, 5921592)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto aT
aB:
	K = base.I32_trunc_sat_f64_u(ps)
	goto aC
u:
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lY
	Fn9162(m, b+6176, b+3248, 692704, 5922384)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto aE
aG:
	N = base.I32_trunc_sat_f64_u(pv)
	goto aH
v:
	mi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = mj
	Fn9162(m, b+6176, b+3136, 692704, 5922600)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto aJ
e:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = dn
	goto f
d:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if m1 != 0 {
		goto bB
	}
	pz = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	if base.I32_trunc_sat_f64_u(pz) == 0 {
		goto c
	}
bB:
	Fn10117(m)
	a = m.M
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = m3
	Fn9116(m, b+6176, b+2048)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto c
an:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mY
	Fn9207(m, b+3920, b+2080)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	py = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	ao = c + base.I32_trunc_sat_f64_u(py)
	gd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(gd) < 3 {
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(ge) <= 2 {
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+gf)+16))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h
i:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(dm+-1) {
		goto bD
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) != 1 {
		k = b + 3920
		l = f
		goto g
	}
	goto d
ao:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
h:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dl
	goto i
bC:
	if h&4398046511104 != 0 {
		bw = b + 3616
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
bD:
	bx = b + 3920
	if dm == 0 {
		k = bx
		l = f
		goto g
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = m0
	gg = Fn10003(m, b+2064)
	a = m.M
	if gg == 0 {
		k = bx
		l = f
		goto g
	}
	goto d
as:
	P = base.I32_trunc_sat_f64_u(pB)
	goto at
r:
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ne
	Fn9162(m, b+6176, b+2000, 871976, 5923104)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto av
ax:
	R = base.I32_trunc_sat_f64_u(pE)
	goto ay
s:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nC
	Fn9162(m, b+6176, b+1856, 692704, 5923392)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto aA
ab:
	T = base.I32_trunc_sat_f64_u(pG)
	goto ac
o:
	nX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = nY
	Fn9162(m, b+6176, b+3008, 692704, 5923680)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto ae
af:
	V = base.I32_trunc_sat_f64_u(pI)
	goto ag
p:
	ob = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = oc
	Fn9162(m, b+6176, b+2912, 692704, 5923824)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto ai
W:
	X = base.I32_trunc_sat_f64_u(pK)
	goto X
n:
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = os
	Fn9162(m, b+6176, b+640, 692704, 5923536)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto Z
T:
	oE = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oF
	Fn9072(m, b+6176, b+80)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dm, b, dn, do, dp, d, e, c, dq, dr, ds, C, t, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, D, E, dJ int32
	var dK, dL, F, G, dM, dN, dO, dP, dQ, dR, H, dS, dT, dU, I, J int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, K, d6, d7, u, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, N, eh, ei, ej, ek, el, O int32
	var v, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var P, eB, eC, eD, eE, eF, eG, Q, w, eH, eI, eJ, eK, eL, eM, R int32
	var eN, eO, eP, S, eQ, eR, eS, eT, T, U, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, x, V, e5, e6, e7, y, W, e8, e9, fa, fb int32
	var fc, fd, fe, ff, X, fg, fh, fi, fj, fk, fl, z, Y, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, A, Z, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, B, aa int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var f, hD, hE, ab, hF, hG, ac, hH, hI, ad, ae, af, hJ, hK, ag, hL int64
	var hM, ah, ai, hN, hO, aj, ak, hP, hQ, al, am, hR, hS, an, hT, hU int64
	var ao, ap, aq, hV, hW, hX, hY, hZ, h0, ar, as, at, h1, h2, au, h3 int64
	var h4, av, aw, h5, h6, ax, g, h7, h8, ay, h9, ia, az, aA, ib, ic int64
	var aB, aC, id, ie, aD, aE, ig, ih, aF, aG, ii, ij, aH, aI, ik, il int64
	var aJ, im, in, aK, aL, aM, io, ip, iq, ir, is, it, aN, aO, iu, h int64
	var iv, iw, aP, ix, iy, aQ, iz, iA, aR, iB, iC, iD, iE, iF, iG, iH int64
	var iI, aS, aT, aU, iJ, iK, iL, iM, iN, iO, aV, aW, iP, i, iQ, iR int64
	var aX, iS, iT, aY, aZ, a0, iU, iV, a1, iW, iX, a2, iY, iZ, a3, a4 int64
	var a5, i0, i1, a6, i2, i3, a7, a8, i4, i5, a9, i6, i7, ba, bb, bc int64
	var i8, i9, ja, jb, jc, jd, bd, be, je, j, jf, jg, jh, ji, bf, bg int64
	var jj, k, jk, jl, bh, jm, jn, bi, jo, jp, bj, bk, bl, jq, jr, bm int64
	var js, jt, bn, bo, ju, jv, bp, bq, jw, jx, br, bs, jy, jz, bt, bu int64
	var jA, jB, bv, bw, jC, jD, bx, by, jE, jF, bz, bA, jG, jH, bB, jI int64
	var jJ, bC, bD, bE, jK, jL, jM, jN, jO, jP, bF, bG, bH, jQ, jR, jS int64
	var jT, jU, jV, bI, bJ, bK, jW, jX, jY, jZ, j0, j1, bL, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, bM, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int64
	var bN, bO, kk, l, kl, km, kn, ko, bP, bQ, kp, n, kq, kr, bR, ks int64
	var kt, bS, bT, ku, kv, bU, kw, kx, bV, bW, bX, ky, kz, kA, kB, kC int64
	var kD, bY, kE, kF, kG, kH, kI, kJ, bZ, kK, kL, b0, kM, kN, b1, b2 int64
	var kO, o, kP, kQ, b3, kR, kS, b4, kT, kU, b5, b6, kV, p, kW, kX int64
	var kY, kZ, b7, k0, k1, k2, k3, k4, k5, k6, k7, b8, b9, ca, k8, k9 int64
	var la, lb, lc, ld, cb, cc, cd, le, lf, lg, lh, li, lj, ce, cf, cg int64
	var lk, ll, ch, lm, ln, ci, lo, lp, cj, ck, cl, lq, lr, ls, lt, lu int64
	var lv, cm, cn, lw, q, lx, ly, lz, lA, co, cp, cq, lB, lC, lD, lE int64
	var cr, cs, ct, lF, lG, cu, lH, lI, cv, lJ, lK, cw, cx, cy, lL, lM int64
	var lN, lO, cz, cA, cB, lP, lQ, lR, lS, lT, lU, cC, cD, cE, lV, lW int64
	var lX, lY, lZ, l3, cF, cG, l4, r, l5, l6, l7, l8, cH, cI, l9, s int64
	var ma, mb, mc, md, me, mf, cJ, mg, mh, mi, mj, mk, ml, mm, mn, cK int64
	var cL, cM, mo, mp, mq, mr, ms, mt, cN, cO, cP, mu, mv, cQ, mw, mx int64
	var cR, my, mz, cS, cT, cU, mA, mB, mC, mD, cV, cW, cX, mE, mF, mG int64
	var mH, cY, cZ, c0, mI, mJ, mK, mL, mM, mN, c1, c2, c3, mO, mP, c4 int64
	var mQ, mR, c5, mS, mT, c6, c7, c8, mU, mV, mW, mX, mY, mZ, m0, m1 int64
	var c9, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, da, nc, nd, db, ne int64
	var nf, dc, dd, de, ng, nh, ni, nj, nk, nl, df, dg, dh, nm, nn, no int64
	var np, nq, nr, di, dj, dk, ns, nt, dl int64
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ float64
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ float64
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of float64
	var og, oh float64
	dm = m.G0
	b = dm - 7040
	m.G0 = b
	if 33030144 <= uint32(b+4992) {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dn-(b+4992)) < 131073 {
		goto i
	}
	Fn8678(m, b+4992)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = f
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hE
	Fn10157(m, b+4976, b+3616, 97528, 3626592)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if d|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	c = e + base.I32_trunc_sat_f64_u(nu)
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dq + -8 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 14:
		goto Y
	case 18:
		goto Z
	case 20:
		goto aa
	case 21:
		goto ab
	}
b:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	m.G0 = b + 7040
	return
a:
	return
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96824)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn10017(m, 42, 96824)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10017(m, 42, 96824)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn10017(m, 42, 96824)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn10017(m, 42, 96824)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn10017(m, 42, 96824)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn10017(m, 42, 96824)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn10017(m, 42, 96824)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn10017(m, 42, 96824)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10017(m, 42, 96824)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = da
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nd
	db = 4682320844418973696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = da
	gE = Fn10130(m, b+3440, b+3424)
	a = m.M
	if gE == 0 {
		goto b
	}
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = nf
	Fn10157(m, b+4336, b+3408, 123784, 3633504)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if dc == 0 {
		goto a2
	}
	if dc != 7 {
		goto j
	}
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(of) != 0 {
		goto j
	}
a2:
	gG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gG == 0 {
		goto ae
	}
	dd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dd
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = de
	ng = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ng
	Fn9166(m, b+4336, b+3392, 123784, b+3376, 3633576, 1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = nj
j:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nl
	Fn10157(m, b+4336, b+3360, 123896, 3633648)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if df == 0 {
		goto a3
	}
	if df != 7 {
		goto k
	}
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(og) != 0 {
		goto k
	}
a3:
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gJ == 0 {
		goto ad
	}
	dg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dg
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dh
	nm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nm
	Fn9166(m, b+4336, b+3344, 123896, b+3328, 3633720, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = np
k:
	nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = nr
	Fn10157(m, b+4336, b+3312, 177440, 3633792)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if di == 0 {
		goto a4
	}
	if di != 7 {
		goto b
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(oh) != 0 {
		goto b
	}
a4:
	gM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gM == 0 {
		goto ac
	}
	dj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dj
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dk
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ns
	Fn9166(m, b+4336, b+3296, 177440, b+3280, 3633864, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto b
a5:
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c4
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mR
	c5 = 4681588019919060992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	gt = Fn10130(m, b+1024, b+1008)
	a = m.M
	if gt == 0 {
		goto b
	}
	mS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mT
	Fn10157(m, b+4336, b+992, 135424, 3633144)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if c6 == 0 {
		goto a6
	}
	if c6 != 7 {
		goto l
	}
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(od) != 0 {
		goto l
	}
a6:
	gv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gv == 0 {
		goto ag
	}
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c7
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c8
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mU
	Fn9166(m, b+4336, b+976, 135424, b+960, 3633216, 1)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mX
l:
	gx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gx != 9 {
		goto a7
	}
	mY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mZ
	Fn8842(m, b+4336, b+928)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
m:
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if c9 == 0 {
		goto a8
	}
	if c9 != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(oe) != 0 {
		goto b
	}
a8:
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = m5
	Fn10157(m, b+4944, b+912, 139696, 3633360)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = m7
	gB = Fn10129(m, b+896, 175624, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_s(gB)
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if gC == 0 {
		goto af
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nb
	Fn9166(m, b+4336, b+880, 175624, b+864, 3633432, 1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto b
a9:
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mH
	Fn10157(m, b+4336, b+1824, 175952, 3632280)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cY == 0 {
		goto ba
	}
	if cY != 7 {
		goto n
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(ob) != 0 {
		goto n
	}
ba:
	gn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gn == 0 {
		goto am
	}
	cZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cZ
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c0
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mI
	Fn9166(m, b+4336, b+1808, 175952, b+1792, 3632352, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mL
n:
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mN
	Fn10157(m, b+4336, b+1776, 149184, 3632424)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if c1 == 0 {
		goto bb
	}
	if c1 != 7 {
		goto b
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(oc) != 0 {
		goto b
	}
bb:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gr == 0 {
		goto al
	}
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c2
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c3
	mO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mO
	Fn9166(m, b+4336, b+1760, 149184, b+1744, 3632496, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto b
bc:
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mD
	Fn10157(m, b+4336, b+1904, 130528, 3632136)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cV == 0 {
		goto bd
	}
	if cV != 7 {
		goto b
	}
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(oa) != 0 {
		goto b
	}
bd:
	gk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gk == 0 {
		goto an
	}
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cW
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cX
	mE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mE
	Fn9166(m, b+4336, b+1888, 130528, b+1872, 3632208, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
o:
	my = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mz
	Fn10157(m, b+4336, b+1408, 135424, 3631560)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cS == 0 {
		goto be
	}
	if cS != 7 {
		goto b
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n9) != 0 {
		goto b
	}
be:
	gh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gh == 0 {
		goto ar
	}
	cT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cT
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cU
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mA
	Fn9166(m, b+4336, b+1392, 135424, b+1376, 3631632, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto b
bf:
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cQ
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mx
	cR = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cQ
	gf = Fn10130(m, b+1440, b+1424)
	a = m.M
	if gf == 0 {
		goto b
	}
	goto o
d:
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = l8
	Fn10157(m, b+4336, b+2288, 149920, 3629976)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cH == 0 {
		goto bg
	}
	if cH != 7 {
		goto p
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n5) != 0 {
		goto p
	}
bg:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cI
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = l9
	if base.I32_wrap_i64(cI) == 0 {
		goto aC
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = s
	ma = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = s
	Fn9166(m, b+4336, b+2272, 149920, b+2256, 3630048, 1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = md
p:
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = mf
	Fn10157(m, b+4336, b+2240, 136208, 3630120)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cJ == 0 {
		goto bh
	}
	if cJ != 7 {
		goto q
	}
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n6) != 0 {
		goto q
	}
bh:
	mg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mh
	B = 0
	aa = Fn10106(m, B, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(aa)
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if f7 == B {
		goto aB
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ml
	Fn9166(m, b+4928, b+2224, 136208, b+2208, 3630192, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
q:
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mn
	Fn10157(m, b+4336, b+2192, 149944, 3630264)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cK == 0 {
		goto bi
	}
	if cK != 7 {
		goto r
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n7) != 0 {
		goto r
	}
bi:
	ga = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ga == 0 {
		goto aA
	}
	cL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cL
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cM
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mo
	Fn9166(m, b+4336, b+2176, 149944, b+2160, 3630336, 1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = mr
r:
	ms = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mt
	Fn10157(m, b+4336, b+2144, 128088, 3630408)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cN == 0 {
		goto bj
	}
	if cN != 7 {
		goto b
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n8) != 0 {
		goto b
	}
bj:
	gd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gd == 0 {
		goto az
	}
	cO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cO
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cP
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mu
	Fn9166(m, b+4336, b+2128, 128088, b+2112, 3630480, 1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto b
f:
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = lK
	Fn10157(m, b+4336, b+2480, 135424, 3629400)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cw == 0 {
		goto bk
	}
	if cw != 7 {
		goto s
	}
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n1) != 0 {
		goto s
	}
bk:
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fU == 0 {
		goto aG
	}
	cx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cx
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = cy
	lL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cx
	Fn9166(m, b+4960, b+2464, 135424, b+2448, 3629472, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
s:
	lN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lO
	Fn10157(m, b+4336, b+2432, 143928, 3629544)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cz == 0 {
		goto bl
	}
	if cz != 7 {
		goto t
	}
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n2) != 0 {
		goto t
	}
bl:
	fX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fX == 0 {
		goto aF
	}
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cA
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cB
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lP
	Fn9166(m, b+4336, b+2416, 143928, b+2400, 3629616, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lS
t:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lU
	Fn10157(m, b+4336, b+2384, 153848, 3629688)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cC == 0 {
		goto bm
	}
	if cC != 7 {
		goto u
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n3) != 0 {
		goto u
	}
bm:
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 0 {
		goto aE
	}
	cD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cD
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = cE
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lV
	Fn9166(m, b+4336, b+2368, 153848, b+2352, 3629760, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lY
u:
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = l3
	Fn10157(m, b+4336, b+2336, 127912, 3629832)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cF == 0 {
		goto bn
	}
	if cF != 7 {
		goto d
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n4) != 0 {
		goto d
	}
bn:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cG
	l4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = l4
	if base.I32_wrap_i64(cG) == 0 {
		goto aD
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = r
	l5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = r
	Fn9166(m, b+4944, b+2320, 127912, b+2304, 3629904, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto d
bo:
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = cu
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lI
	cv = 4687661447272988672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cu
	fS = Fn10130(m, b+2512, b+2496)
	a = m.M
	if fS == 0 {
		goto b
	}
	goto f
g:
	lu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lv
	Fn10157(m, b+4336, b+512, 149920, 3628968)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cm == 0 {
		goto bp
	}
	if cm != 7 {
		goto v
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nY) != 0 {
		goto v
	}
bp:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = cn
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lw
	if base.I32_wrap_i64(cn) == 0 {
		goto aJ
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = q
	lx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	Fn9166(m, b+4944, b+496, 149920, b+480, 3629040, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
v:
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lA
	Fn10157(m, b+4336, b+464, 153848, 3629112)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if co == 0 {
		goto bq
	}
	if co != 7 {
		goto w
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nZ) != 0 {
		goto w
	}
bq:
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fN == 0 {
		goto aI
	}
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cq
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	Fn9166(m, b+4960, b+448, 153848, b+432, 3629184, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
w:
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lE
	Fn10157(m, b+4336, b+416, 124360, 3629256)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cr == 0 {
		goto br
	}
	if cr != 7 {
		goto b
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(n0) != 0 {
		goto b
	}
br:
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 0 {
		goto aH
	}
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = cs
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ct
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lF
	Fn9166(m, b+4336, b+400, 124360, b+384, 3629328, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto b
x:
	lo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lp
	Fn10157(m, b+4336, b+560, 128088, 3628824)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cj == 0 {
		goto bs
	}
	if cj != 7 {
		goto g
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nX) != 0 {
		goto g
	}
bs:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fI == 0 {
		goto aK
	}
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cl
	lq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lq
	Fn9166(m, b+4336, b+544, 128088, b+528, 3628896, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lt
	goto g
bt:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = b3
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kS
	b4 = 4681984393860874240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b3
	fr = Fn10130(m, b+1328, b+1312)
	a = m.M
	if fr == 0 {
		goto bu
	}
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kU
	Fn10157(m, b+4336, b+1296, 149920, 3627456)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if b5 == 0 {
		goto bv
	}
	if b5 != 7 {
		goto y
	}
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nS) != 0 {
		goto y
	}
bv:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b6
	kV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kV
	if base.I32_wrap_i64(b6) == 0 {
		goto aU
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = p
	kW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	Fn9166(m, b+4944, b+1280, 149920, b+1264, 3627528, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
y:
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kZ
	Fn10157(m, b+4336, b+1248, 136208, 3627600)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if b7 == 0 {
		goto bw
	}
	if b7 != 7 {
		goto z
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nT) != 0 {
		goto z
	}
bw:
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = k1
	A = 0
	Z = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+Z))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(Z)
	fv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if fv == A {
		goto aT
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k5
	Fn9166(m, b+4928, b+1232, 136208, b+1216, 3627672, 1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
z:
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k7
	Fn10157(m, b+4336, b+1200, 149944, 3627744)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if b8 == 0 {
		goto bx
	}
	if b8 != 7 {
		goto A
	}
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nU) != 0 {
		goto A
	}
bx:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fy == 0 {
		goto aS
	}
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ca
	k8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k8
	Fn9166(m, b+4336, b+1184, 149944, b+1168, 3627816, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lb
A:
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ld
	Fn10157(m, b+4336, b+1152, 153848, 3627888)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if cb == 0 {
		goto by
	}
	if cb != 7 {
		goto B
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nV) != 0 {
		goto B
	}
by:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fB == 0 {
		goto aR
	}
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cc
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cd
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = le
	Fn9166(m, b+4336, b+1136, 153848, b+1120, 3627960, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = lh
B:
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lj
	Fn10157(m, b+4336, b+1104, 124360, 3628032)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ce == 0 {
		goto bz
	}
	if ce != 7 {
		goto b
	}
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nW) != 0 {
		goto b
	}
bz:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fE == 0 {
		goto aQ
	}
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cf
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cg
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lk
	Fn9166(m, b+4336, b+1088, 124360, b+1072, 3628104, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
bA:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bZ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kL
	b0 = 4681793628593455104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bZ
	fo = Fn10130(m, b+848, b+832)
	a = m.M
	if fo == 0 {
		goto b
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kN
	Fn10157(m, b+4336, b+816, 181432, 3626808)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if b1 == 0 {
		goto bB
	}
	if b1 != 7 {
		goto b
	}
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nR) != 0 {
		goto b
	}
bB:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b2
	kO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kO
	if base.I32_wrap_i64(b2) == 0 {
		goto aZ
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = o
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	Fn9166(m, b+4944, b+800, 181432, b+784, 3626880, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto b
Y:
	if d != 195 {
		goto bC
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	X = fe
bD:
	if X != 84 {
		goto b
	}
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bR
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kt
	bS = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bR
	fg = Fn10130(m, b+3600, b+3584)
	a = m.M
	if fg != 0 {
		goto o
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bT
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kv
	bU = 4681604512593477632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bT
	fh = Fn10130(m, b+3568, b+3552)
	a = m.M
	if fh == 0 {
		goto b
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kx
	Fn10157(m, b+4336, b+3536, 135424, 3632568)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bV == 0 {
		goto bE
	}
	if bV != 7 {
		goto C
	}
	nP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nP) != 0 {
		goto C
	}
bE:
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fj == 0 {
		goto ak
	}
	bW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bX
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ky
	Fn9166(m, b+4336, b+3520, 135424, b+3504, 3632640, 1)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kB
C:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = kD
	Fn10157(m, b+4336, b+3488, 123848, 3632712)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bY == 0 {
		goto bF
	}
	if bY != 7 {
		goto b
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nQ) != 0 {
		goto b
	}
bF:
	kE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kF
	z = 0
	Y = Fn10106(m, z, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(Y)
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if fm == z {
		goto aj
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = kJ
	Fn9166(m, b+4928, b+3472, 123848, b+3456, 3632784, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
h:
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jP
	Fn10157(m, b+4336, b+3056, 146256, 3630696)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bF == 0 {
		goto bG
	}
	if bF != 7 {
		goto D
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nJ) != 0 {
		goto D
	}
bG:
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 0 {
		goto ax
	}
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bG
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bH
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jQ
	Fn9166(m, b+4336, b+3040, 146256, b+3024, 3630768, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jT
D:
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jV
	Fn10157(m, b+4336, b+3008, 135424, 3630840)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bI == 0 {
		goto bH
	}
	if bI != 7 {
		goto E
	}
	nK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nK) != 0 {
		goto E
	}
bH:
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 0 {
		goto aw
	}
	bJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bK
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jW
	Fn9166(m, b+4336, b+2992, 135424, b+2976, 3630912, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jZ
E:
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j1
	Fn10157(m, b+4336, b+2960, 136208, 3630984)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bL == 0 {
		goto bI
	}
	if bL != 7 {
		goto F
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nL) != 0 {
		goto F
	}
bI:
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = j3
	x = 0
	V = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+V))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(V)
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if e5 == x {
		goto av
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = j7
	Fn9166(m, b+4928, b+2944, 136208, b+2928, 3631056, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
F:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = j9
	Fn10157(m, b+4336, b+2912, 124256, 3631128)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bM == 0 {
		goto bJ
	}
	if bM != 7 {
		goto G
	}
	nM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nM) != 0 {
		goto G
	}
bJ:
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kb
	y = 0
	W = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+W))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(W)
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if e8 == y {
		goto au
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kf
	Fn9166(m, b+4336, b+2896, 124256, b+2880, 3631200, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = kh
G:
	ki = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kj
	Fn10157(m, b+4336, b+2864, 309984, 3631272)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bN == 0 {
		goto bK
	}
	if bN != 7 {
		goto H
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nN) != 0 {
		goto H
	}
bK:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = bO
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kk
	if base.I32_wrap_i64(bO) == 0 {
		goto at
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = l
	kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = l
	Fn9166(m, b+4944, b+2848, 309984, b+2832, 3631344, 1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
H:
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ko
	Fn10157(m, b+4336, b+2816, 127936, 3631416)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bP == 0 {
		goto bL
	}
	if bP != 7 {
		goto b
	}
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nO) != 0 {
		goto b
	}
bL:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = bQ
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kp
	if base.I32_wrap_i64(bQ) == 0 {
		goto as
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = n
	kq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = n
	Fn9166(m, b+4336, b+2800, 127936, b+2784, 3631488, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto b
T:
	if d != 195 {
		goto bM
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	T = eS
bN:
	U = T & 65535
	if U == 84 {
		goto a1
	}
	if U != 67 {
		goto b
	}
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bA
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jH
	bB = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bA
	eU = Fn10130(m, b+3264, b+3248)
	a = m.M
	if eU == 0 {
		goto b
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jJ
	Fn10157(m, b+4336, b+3232, 111736, 3630552)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bC == 0 {
		goto bO
	}
	if bC != 7 {
		goto h
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nI) != 0 {
		goto h
	}
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eW == 0 {
		goto ay
	}
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bE
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jK
	Fn9166(m, b+4336, b+3216, 111736, b+3200, 3630624, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jN
	goto h
Z:
	if d != 195 {
		goto bP
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	S = eO
bQ:
	if S != 84 {
		goto b
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bw
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jD
	bx = 4687665570441592832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bw
	eQ = Fn10130(m, b+3184, b+3168)
	a = m.M
	if eQ != 0 {
		goto f
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = by
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jF
	bz = 4689064561548984320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = by
	eR = Fn10130(m, b+3152, b+3136)
	a = m.M
	if eR != 0 {
		goto d
	}
	goto b
aa:
	if d != 195 {
		goto bR
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	R = eL
bS:
	if R != 84 {
		goto b
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bu
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jB
	bv = 4689068547278635008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bu
	eN = Fn10130(m, b+3120, b+3104)
	a = m.M
	if eN != 0 {
		goto f
	}
	goto b
U:
	if d != 195 {
		goto bT
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Q = eF
bU:
	w = Q & 65535
	switch w + -65 {
	case 0:
		goto bV
	case 1:
		goto b
	case 2:
		goto bW
	default:
	}
	if w == 77 {
		goto bX
	}
	if w != 84 {
		goto b
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bm
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jt
	bn = 4682221338616659968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bm
	eH = Fn10130(m, b+2704, b+2688)
	a = m.M
	if eH != 0 {
		goto g
	}
	goto b
O:
	if d != 195 {
		goto bY
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	P = ez
bZ:
	if P != 80 {
		goto b
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bh
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jn
	bi = 4683932453587386368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bh
	eB = Fn10130(m, b+2672, b+2656)
	a = m.M
	if eB == 0 {
		goto b
	}
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jp
	Fn10157(m, b+4336, b+2640, 128088, 3628680)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bj == 0 {
		goto b0
	}
	if bj != 7 {
		goto b
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nH) != 0 {
		goto b
	}
b0:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eD == 0 {
		goto aL
	}
	bk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bl
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jq
	Fn9166(m, b+4336, b+2624, 128088, b+2608, 3628752, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
c:
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i7
	Fn10157(m, b+4336, b+736, 135424, 3628248)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ba == 0 {
		goto b1
	}
	if ba != 7 {
		goto I
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nE) != 0 {
		goto I
	}
b1:
	et = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if et == 0 {
		goto aO
	}
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bc
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i8
	Fn9166(m, b+4336, b+720, 135424, b+704, 3628320, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jb
I:
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jd
	Fn10157(m, b+4336, b+688, 127960, 3628392)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bd == 0 {
		goto b2
	}
	if bd != 7 {
		goto J
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nF) != 0 {
		goto J
	}
b2:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = be
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = je
	if base.I32_wrap_i64(be) == 0 {
		goto aN
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	Fn9166(m, b+4944, b+672, 127960, b+656, 3628464, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
J:
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ji
	Fn10157(m, b+4336, b+640, 127936, 3628536)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if bf == 0 {
		goto b3
	}
	if bf != 7 {
		goto b
	}
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nG) != 0 {
		goto b
	}
b3:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = bg
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jj
	if base.I32_wrap_i64(bg) == 0 {
		goto aM
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = k
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	Fn9166(m, b+4336, b+624, 127936, b+608, 3628608, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
W:
	if d != 195 {
		goto b4
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	O = ek
b5:
	v = O & 65535
	switch v + -67 {
	case 0:
		goto b6
	case 1, 2:
		goto b
	case 3:
		goto b7
	default:
	}
	if v == 80 {
		goto bo
	}
	if v != 86 {
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = a1
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iX
	a2 = 4682107539163185152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a1
	em = Fn10130(m, b+2592, b+2576)
	a = m.M
	if em == 0 {
		goto b
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iZ
	Fn10157(m, b+4336, b+2560, 143928, 3631704)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if a3 == 0 {
		goto b8
	}
	if a3 != 7 {
		goto b
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nD) != 0 {
		goto b
	}
b8:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eo == 0 {
		goto aq
	}
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = a5
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i0
	Fn9166(m, b+4336, b+2544, 143928, b+2528, 3631776, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
ab:
	if d != 195 {
		goto b9
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = ef
ca:
	if N != 84 {
		goto b
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aX
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iT
	aY = 4689067860083867648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aX
	eh = Fn10130(m, b+2032, b+2016)
	a = m.M
	if eh == 0 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ei == 0 {
		goto aP
	}
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a0
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iU
	Fn9166(m, b+4336, b+2000, 127048, b+1984, 3628176, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto c
e:
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iA
	Fn10157(m, b+4336, b+208, 136208, 3627024)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aR == 0 {
		goto cb
	}
	if aR != 7 {
		goto K
	}
	nA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nA) != 0 {
		goto K
	}
cb:
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iC
	u = 0
	L = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+L))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = base.F64_convert_i32_u(L)
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if d8 == u {
		goto aX
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iG
	Fn9166(m, b+4928, b+192, 136208, b+176, 3627096, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
K:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iI
	Fn10157(m, b+4336, b+160, 128088, 3627168)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aS == 0 {
		goto cc
	}
	if aS != 7 {
		goto L
	}
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nB) != 0 {
		goto L
	}
cc:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eb == 0 {
		goto aW
	}
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aU
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iJ
	Fn9166(m, b+4336, b+144, 128088, b+128, 3627240, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iM
L:
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iO
	Fn10157(m, b+4336, b+112, 127912, 3627312)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aV == 0 {
		goto cd
	}
	if aV != 7 {
		goto b
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nC) != 0 {
		goto b
	}
cd:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aW
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iP
	if base.I32_wrap_i64(aW) == 0 {
		goto aV
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn9166(m, b+4944, b+96, 127912, b+80, 3627384, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
S:
	if d != 195 {
		goto ce
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = d4
cf:
	if K != 79 {
		goto b
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aP
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iy
	aQ = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aP
	d6 = Fn10130(m, b+1968, b+1952)
	a = m.M
	if d6 == 0 {
		goto b
	}
	goto e
R:
	if d != 195 {
		goto cg
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = dT
ch:
	J = I & 65535
	if J == 84 {
		goto ci
	}
	if J != 65 {
		goto b
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = aC
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ie
	aD = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aC
	dV = Fn10130(m, b+1600, b+1584)
	a = m.M
	if dV != 0 {
		goto e
	}
	goto b
P:
	if d != 195 {
		goto cj
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = dQ
ck:
	if H != 73 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = aA
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ic
	aB = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aA
	dS = Fn10130(m, b+1568, b+1552)
	a = m.M
	if dS != 0 {
		goto e
	}
	goto b
Q:
	if d != 195 {
		goto cl
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = dK
cm:
	G = F & 65535
	if G == 67 {
		goto cn
	}
	if G != 82 {
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aw
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h6
	ax = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aw
	dM = Fn10130(m, b+1504, b+1488)
	a = m.M
	if dM == 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dN == 0 {
		goto aY
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = g
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g
	Fn9166(m, b+4336, b+1472, 3152, b+1456, 3626952, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto e
X:
	if d != 195 {
		goto co
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = dH
cp:
	E = D & 65535
	switch E + -69 {
	case 0:
		goto bA
	case 1:
		goto cq
	default:
	}
	switch E + -84 {
	case 0:
		goto bt
	default:
		goto b
	case 2:
		goto bf
	}
V:
	if d != 195 {
		goto cr
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = dr
cs:
	t = C & 65535
	if t == 65 {
		goto ct
	}
	if t == 84 {
		goto cu
	}
	if t != 73 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ab
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hG
	ac = 4681608910639988736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	dt = Fn10130(m, b+64, b+48)
	a = m.M
	if dt == 0 {
		goto b
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hI
	Fn10157(m, b+4336, b+32, 148520, 3626664)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ad == 0 {
		goto cv
	}
	if ad != 7 {
		goto b
	}
	nv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nv) != 0 {
		goto b
	}
cv:
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dv == 0 {
		goto a0
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = af
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hJ
	Fn9166(m, b+4336, b+16, 148520, b, 3626736, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
cr:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	C = ds
	goto cs
cu:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ai
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hO
	aj = 4681612209174872064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	dy = Fn10130(m, b+768, b+752)
	a = m.M
	if dy != 0 {
		goto c
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ak
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hQ
	al = 4682248276651540480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	dz = Fn10130(m, b+592, b+576)
	a = m.M
	if dz != 0 {
		goto x
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = am
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hS
	an = 4681613858442313728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	dA = Fn10130(m, b+368, b+352)
	a = m.M
	if dA == 0 {
		goto b
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hU
	Fn10157(m, b+4336, b+336, 123784, 3631848)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ao == 0 {
		goto cw
	}
	if ao != 7 {
		goto M
	}
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nw) != 0 {
		goto M
	}
cw:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dC == 0 {
		goto ap
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aq
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hV
	Fn9166(m, b+4336, b+320, 123784, b+304, 3631920, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hY
M:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h0
	Fn10157(m, b+4336, b+288, 135424, 3631992)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ar == 0 {
		goto cx
	}
	if ar != 7 {
		goto b
	}
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nx) != 0 {
		goto b
	}
cx:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dF == 0 {
		goto ao
	}
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = as
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = at
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h1
	Fn9166(m, b+4336, b+272, 135424, b+256, 3632064, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
ct:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ag
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hM
	ah = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	dx = Fn10130(m, b+240, b+224)
	a = m.M
	if dx != 0 {
		goto e
	}
	goto b
co:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = dI
	goto cp
cq:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = au
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h4
	av = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	dJ = Fn10130(m, b+1360, b+1344)
	a = m.M
	if dJ != 0 {
		goto c
	}
	goto b
cl:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = dL
	goto cm
cn:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ay
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ia
	az = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ay
	dP = Fn10130(m, b+1536, b+1520)
	a = m.M
	if dP != 0 {
		goto c
	}
	goto b
cj:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	H = dR
	goto ck
cg:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = dU
	goto ch
ci:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = aE
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ih
	aF = 4682198798628290560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aE
	dW = Fn10130(m, b+1936, b+1920)
	a = m.M
	if dW != 0 {
		goto bc
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = aG
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ij
	aH = 4682218589837590528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aG
	dX = Fn10130(m, b+1856, b+1840)
	a = m.M
	if dX != 0 {
		goto a9
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = aI
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = il
	aJ = 4682245527872471040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aI
	dY = Fn10130(m, b+1728, b+1712)
	a = m.M
	if dY == 0 {
		goto b
	}
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = in
	Fn10157(m, b+4336, b+1696, 128088, 3632856)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aK == 0 {
		goto cy
	}
	if aK != 7 {
		goto N
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(ny) != 0 {
		goto N
	}
cy:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 0 {
		goto ai
	}
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aM
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = io
	Fn9166(m, b+4336, b+1680, 128088, b+1664, 3632928, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ir
N:
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = it
	Fn10157(m, b+4336, b+1648, 153848, 3633000)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aN == 0 {
		goto cz
	}
	if aN != 7 {
		goto b
	}
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if base.I32_trunc_sat_f64_u(nz) != 0 {
		goto b
	}
cz:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aO
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = iu
	if base.I32_wrap_i64(aO) == 0 {
		goto ah
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = h
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h
	Fn9166(m, b+4944, b+1632, 153848, b+1616, 3633072, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
ce:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	K = d5
	goto cf
b9:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = eg
	goto ca
b4:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	O = el
	goto b5
b6:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = a8
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i5
	a9 = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a8
	er = Fn10130(m, b+2096, b+2080)
	a = m.M
	if er == 0 {
		goto b
	}
	goto c
b7:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = a6
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i3
	a7 = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a6
	eq = Fn10130(m, b+2064, b+2048)
	a = m.M
	if eq != 0 {
		goto c
	}
	goto b
bY:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	P = eA
	goto bZ
bT:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Q = eG
	goto bU
bW:
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = bs
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jz
	bt = 4681539091651624960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bs
	eK = Fn10130(m, b+3088, b+3072)
	a = m.M
	if eK != 0 {
		goto h
	}
	goto b
bX:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = bq
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jx
	br = 4687658973371826176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bq
	eJ = Fn10130(m, b+2768, b+2752)
	a = m.M
	if eJ != 0 {
		goto d
	}
	goto b
bV:
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = bo
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jv
	bp = 4687666669953220608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bo
	eI = Fn10130(m, b+2736, b+2720)
	a = m.M
	if eI != 0 {
		goto f
	}
	goto b
bR:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	R = eM
	goto bS
bP:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	S = eP
	goto bQ
bM:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	T = eT
	goto bN
bC:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	X = ff
	goto bD
bu:
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = ch
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ln
	ci = 4682280162488745984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ch
	fG = Fn10130(m, b+1056, b+1040)
	a = m.M
	if fG == 0 {
		goto a5
	}
	goto x
a7:
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = m1
	Fn10157(m, b+4336, b+944, 175624, 3633288)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, o, Z int32
	var aa, ab, ac, ad int32
	var c, p, ae, af, q, ag, ah, r, ai, aj, s, i, ak, t, u, al int64
	var am, an, ao, ap, aq, ar, as, v, at, au, av, aw, ax, w, x, y int64
	var z, A, ay, j, B, C, D, az, k, E, F, l, G, aA, aB, H int64
	var h, I, J, K, aC, n, aD, aE, aF, aG, aH, aI int64
	var aJ, e, d, f, aK, g float64
	L = m.G0
	b = L - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+400)) < 131073 {
		goto f
	}
	Fn8678(m, b+400)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p == c {
		goto g
	}
	if p != 7 {
		goto m
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto g
	}
m:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn10157(m, b+304, b+216, 96504, 4322184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	Fn10157(m, b+304, b+200, 368, 4322256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	d = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	Fn10157(m, b+304, b+184, 3152, 4322328)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	if S != 0 {
		goto n
	}
	T = Fn10115(m, 479576)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(T)
	U = Fn10115(m, 479632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9552(m, b+304, b+168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn9136(m, b+304, b+152, b+136, b+120, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn9552(m, b+304, b+104)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, _consts[150])) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, _consts[151])) = as
n:
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	o = Y + l1
	aK = *(*float64)(unsafe.Add(a, uint32(o)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aK
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn10157(m, b+352, b+88, 125840, 4322400)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn10157(m, b+336, b+72, 133880, 4322472)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn10157(m, b+320, b+56, 317152, 4322544)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	g = *(*float64)(unsafe.Add(a, _consts[151]))
	x = *(*int64)(unsafe.Add(a, _consts[150]))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	j = A
h:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	B = q + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	C = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(C) {
		goto s
	}
	D = C
t:
	k = D
i:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	E = r + -1
	if 3 < uint64(E) {
		goto j
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto u
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto v
	}
	l = F
w:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	h = l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	I = s + -1
	if 3 < uint64(I) {
		goto e
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto x
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto y
	}
	K = J
z:
	n = K
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn9895(m, l0, b+40, b+24, b+8, 5, b+232)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		m.G0 = b + 2448
		return
	}
a:
	return
j:
	H = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	h = H
	goto d
g:
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
A:
	ay = Fn9997(m, g)
	a = m.M
	j = ay
	goto h
p:
	A = 9221120237041090560
	goto q
c:
	k = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	az = Fn9997(m, e)
	a = m.M
	k = az
	goto i
s:
	D = 9221120237041090560
	goto t
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	G = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2216615441596416
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	h = G
	goto d
v:
	l = 9221120237041090560
	goto w
l:
	aA = Fn9997(m, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = Fn9997(m, d)
	a = m.M
	h = aB
	goto d
e:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
C:
	aC = Fn9997(m, f)
	a = m.M
	n = aC
	goto k
y:
	K = 9221120237041090560
	goto z
}
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var dU, a, dV, dW, aH, e, aI, dX, d, aJ, al, v, f, aK, dY, dZ int32
	var d0, am, d1, d2, d3, d4, d5, h, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, z, A, aL, ef, eg, eh, ei, ej, ek, el, em, en, B, C, aM int32
	var eo, ep, eq, er, es, et, eu, ev, aN, an, j, aO, ew, ex, ey, ao int32
	var ez, eA, eB, aP, eC, eD, eE, l, eF, eG, eH, aQ, D, aR, aS, x int32
	var ap, eI, eJ, eK, aT, eL, eM, aU, aV, n, aW, aq, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, aX, w, aY, eW, eX, eY, eZ, e0, E, F, aZ int32
	var e1, e2, e3, a0, a1, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, G, H, a2, fh, fi, fj, fk, fl, fm, ar, fn, fo, fp, fq int32
	var fr, fs, as, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, I, J, a3, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, K int32
	var L, a4, fS, fT, fU, fV, fW, a5, a6, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, N, O, a7, f7, a8, at, f8, f9, ga, gb, gc, gd, ge int32
	var gf int32
	var c, a9, ba, gg, gh, gi, gj, o, gk, gl, gm, gn, p, bb, bc, gp int64
	var gq, bd, be, gr, bf, gs, au, av, bg, gt, P, gu, gv, gw, gx, bh int64
	var gy, gz, bi, gA, aw, ax, Q, gB, gC, bj, gD, gE, bk, bl, bm, bn int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, bo, gN, gO, gP, gQ, gR, bp, gS int64
	var bq, br, R, gT, gU, bs, gV, gW, bt, bu, bv, bw, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, bx, g9, ha, hb, by, hc, ay, az int64
	var S, hd, he, bz, hf, hg, hh, hi, hj, hk, hl, hm, aA, bA, bB, bC int64
	var hn, ho, hp, hq, q, hr, hs, ht, hu, r, bD, bE, hv, hw, hx, hy int64
	var hz, bF, bG, hA, bH, hB, bI, bJ, bK, hC, T, bL, bM, hD, hE, hF int64
	var hG, hH, hI, hJ, bN, s, bO, bP, hK, bQ, hL, hM, hN, aB, hO, hP int64
	var U, hQ, hR, hS, hT, bR, hU, hV, hW, t, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, bS, bT, id, bU, ie, ig int64
	var ih, V, ii, ij, ik, il, im, in, io, ip, bV, iq, ir, is, it, iu int64
	var iv, iw, ix, iy, iz, iA, iB, iC, bW, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, aC, iU, iV, iW, iX, iY int64
	var bX, bY, bZ, b0, b1, iZ, b2, b3, i0, i1, b4, b5, i2, i3, b6, b7 int64
	var W, b8, b9, i4, i5, i6, i7, ca, cb, i8, i9, ja, jb, jc, jd, cc int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, X, cd, ce, jn, jo, jp, jq int64
	var jr, js, jt, ju, jv, jw, cf, jx, jy, jz, jA, jB, cg, jC, ch, ci int64
	var Y, jD, jE, cj, jF, jG, jH, jI, ck, jJ, jK, jL, jM, jN, jO, jP int64
	var Z, cl, jQ, jR, jS, jT, jU, jV, jW, cm, jX, cn, co, aa, jY, jZ int64
	var j0, j1, j2, j3, aD, j4, j5, j6, j7, j8, j9, cp, cq, ab, cr, ka int64
	var kb, kc, kd, ke, kf, kg, cs, kh, ct, cu, ac, ki, kj, cv, kk, kl int64
	var cw, km, kn, ko, kp, cx, cy, cz, cA, cB, kq, kr, ks, kt, ku, cC int64
	var cD, ad, kv, kw, kx, ky, kz, kA, cE, cF, kB, kC, kD, kE, kF, kG int64
	var cG, kH, cH, cI, kI, kJ, cJ, cK, ae, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, kT, cL, kU, kV, kW, kX, kY, cM, kZ, af, cN, cO, k0, k1 int64
	var cP, k2, k3, k4, k5, k6, cQ, cR, ag, k7, k8, k9, la, cS, lb, lc int64
	var cT, cU, cV, cW, cX, cY, ld, le, lf, lg, lh, li, lj, lk, cZ, ll int64
	var lm, ln, lo, lp, c0, lq, aE, aF, ah, lr, ls, c1, lt, lu, lv, lw int64
	var lx, ly, c2, c3, lz, lA, lB, lC, lD, lE, lF, lG, lH, c4, c5, lI int64
	var lJ, c6, lK, ai, lL, lM, c7, c8, lN, lO, lP, lQ, lR, lS, c9, lT int64
	var da, db, aj, lU, lV, dc, lW, lX, lY, lZ, l7, dd, u, de, df, l8 int64
	var dg, l9, ma, mb, mc, md, me, mf, mg, mh, dh, mi, di, dj, ak, mj int64
	var mk, ml, mm, mn, mo, mp, mq, mr, ms int64
	var mt, g, i, mu, dk, dl, mv, dm, dn, k, mw, do, dp, mx, my, dq float64
	var dr, mz, mA, ds, dt, mB, mC, du, dv, mD, mE, dw, mF, dx, y, mG float64
	var mH, mI, mJ, mK, mL, dy, dz, dA, mM, mN, mO, mP, dB, dC, dD, dE float64
	var mQ, mR, dF, dG, mS, mT, dH, dI, dJ, dK, mU, mV, mW, mX, dL, dM float64
	var mY, dN, dO, mZ, m0, dP, dQ, dR, dS, aG, m1, dT, m2, m3, m4, m5 float64
	var m6 float64
	dU = m.G0
	a = dU - 6848
	m.G0 = a
	if 33030144 <= uint32(a+4800) {
		goto z
	}
	dV = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dV-(a+4800)) < 131073 {
		goto z
	}
	Fn8678(m, a+4800)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	aH = 0
	e = *(*int32)(unsafe.Add(b, _consts[47]))
	aI = Fn10106(m, aH, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+aI))) = aH
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = base.F64_convert_i32_u(aI)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	a9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = a9
	mt = *(*float64)(unsafe.Add(b, uint32(l5)))
	ba = int64(*(*uint32)(unsafe.Add(b, uint32(l5)+8)))
	if ba == a9 {
		goto V
	}
	gg = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = gh
	Fn9115(m, a+4768, a+3328)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = gj
	Fn10116(m, a+3312)
	b = m.M
V:
	d = e + l2
	aJ = base.I32_trunc_sat_f64_u(mt)
	al = e + aJ
	v = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	g = base.F64_convert_i32_u(l2)
	i = float64(1)
	f = 0
c:
	if ba != 72 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(b, uint32(al)))
	if aK <= f {
		goto g
	}
	if uint32(aK) <= uint32(f) {
		goto h
	}
	dY = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(dY) <= uint32(f) {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(al)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+dZ+f<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = o
i:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = be
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = gr
	if base.I32_wrap_i64(be) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = base.F64_convert_i32_u(aJ)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bf
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = gs
	Fn9424(m, a+4704, a+3264, f)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
Y:
	h = f + 1
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = av
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = g
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	mv = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = mv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bg
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gt
	Fn10157(m, a+4656, a+3248, 100824, 2941584)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = P
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = gx
	Fn9870(m, a+4080, a+3232, a+3216, a+3200)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if 1 < uint64(bh+-1) {
		goto Z
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto k
	}
	k = i
A:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = g
	bi = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	mw = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = mw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bi
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = gA
	Fn10157(m, a+4128, a+3168, 101728, 2941656)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = ax
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aw
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gC
	Fn9870(m, a+4048, a+3152, a+3136, a+3120)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if 1 < uint64(bj+-1) {
		goto aa
	}
	do = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto B
	}
C:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 37
	my = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = my
	bp = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bp
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gS
	Fn10157(m, a+4128, a+2960, 102664, 2941728)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = br
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bq
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = gU
	Fn9870(m, a+3984, a+2944, a+2928, a+2912)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if 1 < uint64(bs+-1) {
		goto ab
	}
	dq = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto D
	}
E:
	by = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	mA = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = by
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hc
	Fn10157(m, a+4128, a+2720, 111328, 2941944)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = az
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ay
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = he
	Fn9870(m, a+3920, a+2704, a+2688, a+2672)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if 1 < uint64(bz+-1) {
		goto ac
	}
	ds = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto F
	}
G:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = 37
	mP = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = mP
	cg = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cg
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = jC
	Fn10157(m, a+4128, a+1600, 104192, 2943024)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = ci
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ch
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = jE
	Fn9870(m, a+3680, a+1584, a+1568, a+1552)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if 1 < uint64(cj+-1) {
		goto ad
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = g
	cM = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	mX = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = mX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cM
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = kZ
	Fn10157(m, a+4416, a+800, 98624, 2943888)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = af
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cN
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k1
	Fn9870(m, a+3536, a+784, a+768, a+752)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if 1 < uint64(cP+-1) {
		goto ae
	}
	dL = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g
	c0 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	m0 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c0
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = lq
	Fn10157(m, a+4128, a+496, 100824, 2944032)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aF
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aE
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ls
	Fn9870(m, a+3456, a+480, a+464, a+448)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if 1 < uint64(c1+-1) {
		goto af
	}
	dP = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) != 1 {
		goto b
	}
ag:
	lv = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ly
	Fn9879(m, a+3424, a+416, a+400)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if c2 != 1 {
		goto ah
	}
	a5 = base.F64_eq(dR, float64(0))
ai:
	if a5 != 0 {
		goto aj
	}
	dS = k
ak:
	i = dS
	f = h
	goto c
a:
	return
L:
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	if lz != 0 {
		goto al
	}
	m1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	if base.I32_trunc_sat_f64_u(m1) == 0 {
		goto am
	}
al:
	Fn10117(m)
	b = m.M
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = lB
	Fn9116(m, a+4128, a+384)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
am:
	if a6 == 0 {
		goto an
	}
	fY = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fY == 0 {
		goto ao
	}
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = lF
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 6848
	return
g:
	a6 = 0
	aG = i
	goto L
ap:
	c3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c3
	a6 = 1
	aG = k
	goto L
h:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bd
	goto i
W:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = gl
	Fn9207(m, a+4128, a+3296)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = gn
	mu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	am = e + base.I32_trunc_sat_f64_u(mu)
	d1 = *(*int32)(unsafe.Add(b, uint32(am)))
	if uint32(d1) < 3 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if uint32(d2) <= 2 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(am)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+d3)+16))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = p
m:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	if 1 < uint64(bc+-1) {
		goto ar
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto g
	}
	h = f
	goto j
X:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
l:
	bb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bb
	goto m
aq:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
ar:
	if bc == 0 {
		h = f
		goto j
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = gq
	d4 = Fn10003(m, a+3280)
	b = m.M
	if d4 != 0 {
		goto g
	}
	h = f
	goto j
k:
	k = float64(0)
	goto A
Z:
	if bh == 0 {
		goto k
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gz
	d8 = Fn10003(m, a+3184)
	b = m.M
	if d8 != 0 {
		k = i
		goto A
	}
	goto k
B:
	mx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	ec = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mx))+12))
	if ec == 0 {
		goto as
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = bl
	bm = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bn
	Fn9303(m, a+4592, a+3088, a+3072, -378767545)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gK
	Fn9870(m, a+4624, a+3056, a+3040, a+3024)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	i = k
	f = h
	goto c
aa:
	if bj == 0 {
		goto C
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gE
	eb = Fn10003(m, a+3104)
	b = m.M
	if eb == 0 {
		goto C
	}
	goto B
as:
	z = Fn10049(m, v, 72)
	b = m.M
	A = e + z
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = z + 16
	aL = 0
	*(*int32)(unsafe.Add(b, uint32(A))) = aL
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gM
	Fn10109(m, z, aL, a+3008)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(A))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(z)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bo
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gP
	Fn9301(m, a+4128, a+2992, a+2976)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = gR
	i = k
	f = h
	goto c
D:
	mz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	ej = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mz))+12))
	if ej == 0 {
		goto at
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bu
	bv = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bv
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bw
	Fn9303(m, a+4560, a+2880, a+2864, -378767545)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = gY
	Fn10157(m, a+4544, a+2848, 133880, 2941800)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = g4
	Fn9870(m, a+4128, a+2832, a+2816, a+2800)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i = k
	f = h
	goto c
ab:
	if bs == 0 {
		goto E
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gW
	ei = Fn10003(m, a+2896)
	b = m.M
	if ei == 0 {
		goto E
	}
	goto D
at:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = g6
	Fn10157(m, a+4576, a+2784, 133880, 2941872)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	B = Fn10049(m, v, 72)
	b = m.M
	C = e + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + 16
	aM = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aM
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = g8
	Fn10109(m, B, aM, a+2768)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(B)
	bx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bx
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hb
	Fn9301(m, a+4128, a+2752, a+2736)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	i = k
	f = h
	goto c
b:
	goto ap
F:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hi
	Fn10157(m, a+4528, a+2640, 139696, 2942016)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hk
	et = Fn10129(m, a+2624, 123776, 3)
	b = m.M
	if et == 0 {
		goto b
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hm
	Fn10157(m, a+4128, a+2608, 143416, 2942088)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = aA
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = bA
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = bA
	bC = aA & 4294967295
	if bC == 72 {
		goto au
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ho
	Fn9115(m, a+4496, a+2592)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hq
	Fn10116(m, a+2576)
	b = m.M
au:
	mB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	aN = base.I32_trunc_sat_f64_u(mB)
	an = e + aN
	j = 0
e:
	if bC != 72 {
		goto av
	}
	aO = *(*int32)(unsafe.Add(b, uint32(an)))
	if aO <= j {
		goto n
	}
	if uint32(aO) <= uint32(j) {
		goto o
	}
	ew = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(ew) <= uint32(j) {
		goto o
	}
	ex = *(*int32)(unsafe.Add(b, uint32(an)+4))
	q = *(*int64)(unsafe.Add(b, uint32(e+ex+j<<3)))
	if q == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(q) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = q
p:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = bG
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = hA
	if base.I32_wrap_i64(bG) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3888)) = base.F64_convert_i32_u(aN)
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bH
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hB
	Fn9424(m, a+4464, a+2512, j)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
ax:
	l = j + 1
q:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = bJ
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = g
	bK = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	mE = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = mE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = bK
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hC
	Fn10157(m, a+4400, a+2496, 6328, 2942160)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = T
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bL
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hE
	Fn9870(m, a+4432, a+2480, a+2464, a+2448)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hG
	Fn9551(m, a+4128, a+2432)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = hI
	dw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	mF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	aQ = base.I32_trunc_sat_f64_u(mF)
	D = e + aQ
	aR = *(*int32)(unsafe.Add(b, uint32(D)))
	if aR < 1 {
		dy = dw
		goto ay
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	aS = aR
	x = 0
	dx = dw
	bN = hJ
	ap = e
az:
	if uint32(aS) <= uint32(x) {
		goto r
	}
	eI = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(eI) <= uint32(x) {
		goto r
	}
	eJ = *(*int32)(unsafe.Add(b, uint32(D)+4))
	s = *(*int64)(unsafe.Add(b, uint32(ap+eJ)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = s
s:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = bP
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hK
	if base.I32_wrap_i64(bP) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = base.F64_convert_i32_u(aQ)
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bQ
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hL
	Fn9424(m, a+4128, a+2416, x)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = hN
aB:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = aB
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = hP
	U = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = U
	if U == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	mG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	aT = base.I32_trunc_sat_f64_u(mG)
	if U != 7 {
		goto aC
	}
	if aT == 0 {
		goto M
	}
aC:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hR
	Fn10157(m, a+4368, a+2400, 139696, 2942232)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hT
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	mH = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mH
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bR
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = hU
	Fn10157(m, a+4304, a+2384, 6328, 2942304)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hW
	aU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	if aU != 72 {
		goto aD
	}
	if aB != 1 {
		goto t
	}
	if base.F64_gt(y, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto N
	}
	n = base.I32_trunc_sat_f64_u(y)
aE:
	if 2147483646 < uint32(n) {
		goto O
	}
	if base.F64_ne(y, base.F64_convert_i32_u(n)) != 0 {
		goto O
	}
	mI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	aW = base.I32_trunc_sat_f64_u(mI)
	aq = e + aW
	eN = *(*int32)(unsafe.Add(b, uint32(aq)))
	if uint32(eN) <= uint32(n) {
		goto u
	}
	eO = *(*int32)(unsafe.Add(b, uint32(aq)+8))
	if uint32(eO) <= uint32(n) {
		goto u
	}
	eP = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	t = *(*int64)(unsafe.Add(b, uint32(e+eP+n<<3)))
	if t == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(t) {
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = t
v:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bT
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = id
	if base.I32_wrap_i64(bT) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(aW)
	bU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bU
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ie
	Fn9424(m, a+4256, a+2272, n)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
aG:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ih
w:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = V
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = V
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = il
	Fn9870(m, a+4128, a+2256, a+2240, a+2224)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = in
	aX = 2
	Fn9120(m, a+4240, aX)
	b = m.M
	mJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	w = e + base.I32_trunc_sat_f64_u(mJ)
	mK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(w)+24)) = mK
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(b, uint32(w)+16)) = uint8(io)
	mL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(w)+32)) = mL
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(b, uint32(w)+17)) = uint8(ip)
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[152])))
	if aY != 0 {
		goto aH
	}
	eW = Fn10115(m, 216416)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(eW)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bV
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = is
	Fn9394(m, a+4128, a+2208, 2193432, a+2192)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
aI:
	if base.I32_wrap_i64(U) != 72 {
		goto aJ
	}
	eY = *(*int32)(unsafe.Add(b, uint32(e+aT)+12))
	if eY == 0 {
		goto aK
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = iu
	Fn10157(m, a+4192, a+2112, 111680, 2942376)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = iA
	Fn9870(m, a+4208, a+2096, a+2080, a+2064)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
aL:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = iJ
aM:
	a0 = x + 1
	a1 = *(*int32)(unsafe.Add(b, uint32(D)))
	if a0 < a1 {
		aS = a1
		x = a0
		dx = g
		bN = 37
		ap = ap + 8
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 37
	dy = g
ay:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dy
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = iT
	Fn10157(m, a+4128, a+2000, 127168, 2942448)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = aC
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = iU
	if 1 < uint64(aC+-1) {
		goto aN
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		j = l
		goto e
	}
aO:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = iY
	mM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	e6 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mM))+12))
	if e6 == 0 {
		goto aP
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bX
	Fn10157(m, a+4128, a+1968, 111680, 2942520)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = b0
	b1 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	mN = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = mN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = b1
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = iZ
	Fn10157(m, a+4128, a+1952, 178848, 2942592)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = b2
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = i1
	Fn10157(m, a+4128, a+1936, 111736, 2942664)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = b4
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = i3
	Fn10157(m, a+4128, a+1920, 127168, 2942736)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = b7
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = W
	b8 = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = b8
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = b7
	Fn9933(m, a+4128, a+1904, a+1888, a+1872, a+1856, a+1840)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = cb
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ca
	Fn9870(m, a+4128, a+1824, a+1808, a+1792)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jd
	j = l
	goto e
ac:
	if bz == 0 {
		goto G
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hg
	er = Fn10003(m, a+2656)
	b = m.M
	if er == 0 {
		goto G
	}
	goto F
o:
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bF
	goto p
n:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	if hx != 0 {
		goto aQ
	}
	mD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	if base.I32_trunc_sat_f64_u(mD) == 0 {
		i = float64(1)
		f = h
		goto c
	}
aQ:
	Fn10117(m)
	b = m.M
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hz
	Fn9116(m, a+4128, a+2528)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	i = float64(1)
	f = h
	goto c
av:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hs
	Fn9207(m, a+4128, a+2560)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = hu
	mC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[147])))
	ao = e + base.I32_trunc_sat_f64_u(mC)
	ez = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(ez) < 3 {
		goto x
	}
	eA = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(eA) <= 2 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	r = *(*int64)(unsafe.Add(b, uint32(e+eB)+16))
	if r == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(r) {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = r
y:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	if 1 < uint64(bE+-1) {
		goto aS
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		l = j
		goto q
	}
	goto n
aw:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto p
x:
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = bD
	goto y
aR:
	if r&4398046511104 != 0 {
		aP = a + 3872
		*(*int64)(unsafe.Add(b, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto y
aS:
	if bE == 0 {
		l = j
		goto q
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hw
	eC = Fn10003(m, a+2544)
	b = m.M
	if eC == 0 {
		l = j
		goto q
	}
	goto n
r:
	bO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bO
	goto s
aA:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
u:
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bS
	goto v
M:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bN
	Fn10017(m, 42, 97192)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ia
	Fn9878(m, a+4128, a+2336, a+2320)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ic
	goto w
aD:
	if aU&-129 != 67 {
		goto t
	}
	if aB != 1 {
		goto t
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = h4
	Fn9060(m, a+4128, a+2368, a+2352)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = h6
	goto w
N:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aT
	}
	aV = 0
aU:
	n = aV
	goto aE
aT:
	aV = -1
	goto aU
O:
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = h0
	Fn9878(m, a+4272, a+2304, a+2288)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto w
aF:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto v
aH:
	*(*uint16)(unsafe.Add(b, uint32(w)+6)) = uint16(aY)
	goto aI
aJ:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = iL
	Fn10157(m, a+4144, a+2176, 111680, 6195048)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = iR
	Fn9870(m, a+4224, a+2160, a+2144, a+2128)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto aM
aK:
	E = Fn10049(m, v, 72)
	b = m.M
	F = e + E
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = E + 16
	aZ = 0
	*(*int32)(unsafe.Add(b, uint32(F))) = aZ
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = iC
	Fn10109(m, E, aZ, a+2048)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(F))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(E)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bW
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = iF
	Fn9301(m, a+4128, a+2032, a+2016)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = iH
	goto aL
aN:
	if aC == 0 {
		j = l
		goto e
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = iW
	e5 = Fn10003(m, a+1984)
	b = m.M
	if e5 == 0 {
		j = l
		goto e
	}
	goto aO
aP:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g
	cc = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	mO = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = mO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cc
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = je
	Fn10157(m, a+4352, a+1776, 178848, 2942808)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ji
	Fn10157(m, a+4320, a+1760, 111736, 2942880)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jm
	Fn10157(m, a+4288, a+1744, 127168, 2942952)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = X
	cd = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = cd
	ce = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ce
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = js
	Fn9933(m, a+4128, a+1728, a+1712, a+1696, a+1680, a+1664)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ju
	G = Fn10049(m, v, 72)
	b = m.M
	H = e + G
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(H)+4)) = G + 16
	a2 = 0
	*(*int32)(unsafe.Add(b, uint32(H))) = a2
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = jw
	Fn10109(m, G, a2, a+1648)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(H))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(G)
	cf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cf
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = jz
	Fn9301(m, a+4128, a+1632, a+1616)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = jB
	j = l
	goto e
H:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = jI
	Fn10157(m, a+4480, a+1520, 127032, 2943096)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	if 1 < uint64(ck+-1) {
		goto aV
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto P
	}
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	cm = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	mR = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = mR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cm
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = jX
	Fn10157(m, a+4128, a+1392, 207232, 2943240)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = co
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cn
	Fn9881(m, a+4128, a+1376, a+1360)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = jZ
aW:
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = j3
	Fn10157(m, a+4128, a+1344, 127056, 2943312)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = aD
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = j4
	if 1 < uint64(aD+-1) {
		goto aX
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	cs = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	mT = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = mT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cs
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = kh
	Fn10157(m, a+4128, a+1216, 207232, 2943456)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cu
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ct
	Fn9881(m, a+4128, a+1200, a+1184)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = kj
aY:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	if 1 < uint64(cv+-1) {
		goto aZ
	}
	dH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto T
	}
	goto b
ad:
	if cj == 0 {
		goto I
	}
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = jG
	fk = Fn10003(m, a+1536)
	b = m.M
	if fk == 0 {
		goto I
	}
	goto H
P:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	jL = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = jL
	mQ = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = mQ
	ar = Fn10106(m, 0, 2)
	b = m.M
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = jN
	Fn10157(m, a+4384, a+1488, 127032, 2943168)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = jP
	Fn10112(m, ar, 0, a+1472)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+ar))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(ar)
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = Z
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cl
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = jS
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Z
	jT = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = jU
	Fn9876(m, a+4128, a+1456, a+1440, a+1424, a+1408)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = jW
	goto aW
aV:
	if ck == 0 {
		goto Q
	}
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = jK
	fm = Fn10003(m, a+1504)
	b = m.M
	if fm == 0 {
		goto Q
	}
	goto P
R:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	j7 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = j7
	mS = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = mS
	as = Fn10106(m, 0, 2)
	b = m.M
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = j9
	Fn10157(m, a+4128, a+1312, 127056, 2943384)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cp
	Fn10112(m, as, 0, a+1296)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+as))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = base.F64_convert_i32_u(as)
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = ab
	cr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cr
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = kc
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ab
	kd = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ke
	Fn9876(m, a+4128, a+1280, a+1264, a+1248, a+1232)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = kg
	goto aY
aX:
	if aD == 0 {
		goto S
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j6
	fs = Fn10003(m, a+1328)
	b = m.M
	if fs == 0 {
		goto S
	}
	goto R
T:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	if 1 < uint64(cw+-1) {
		goto a0
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) != 1 {
		goto b
	}
a1:
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = kp
	mU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[145])))
	fz = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mU))+12))
	if fz == 0 {
		goto a2
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cx
	Fn10157(m, a+4128, a+1136, 111680, 2943528)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cA
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	mV = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = mV
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cB
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = kq
	Fn10157(m, a+4336, a+1120, 180392, 2943600)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ku
	Fn10157(m, a+4128, a+1104, 97168, 2943672)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cD
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ad
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cD
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = kA
	Fn9933(m, a+4128, a+1088, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = cF
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = kE
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cE
	Fn9870(m, a+4128, a+1008, a+992, a+976)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = kG
	i = k
	f = h
	goto c
aZ:
	if cv == 0 {
		goto b
	}
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = kl
	fx = Fn10003(m, a+1168)
	b = m.M
	if fx == 0 {
		goto b
	}
	goto T
a0:
	if cw == 0 {
		goto b
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = kn
	fy = Fn10003(m, a+1152)
	b = m.M
	if fy == 0 {
		goto b
	}
	goto a1
a2:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = g
	cG = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	mW = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[8]))) = mW
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = kH
	Fn10157(m, a+4128, a+960, 180392, 2943744)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = kJ
	Fn10157(m, a+4128, a+944, 97168, 2943816)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cK
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ae
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = kL
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cK
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = kP
	Fn9933(m, a+4128, a+928, a+912, a+896, a+880, a+864)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = kR
	I = Fn10049(m, v, 72)
	b = m.M
	J = e + I
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = I + 16
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(J))) = a3
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = kT
	Fn10109(m, I, a3, a+848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(J))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(I)
	cL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cL
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = kW
	Fn9301(m, a+4128, a+832, a+816)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = kY
	i = k
	f = h
	goto c
J:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = g
	k4 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = k4
	mY = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = mY
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = k6
	Fn10157(m, a+4128, a+720, 127048, 2943960)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cR
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cR
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = la
	Fn9876(m, a+4160, a+704, a+688, a+672, a+656)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if 1 < uint64(cS+-1) {
		goto a3
	}
	dN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto b
	}
a4:
	mZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	fP = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mZ))+12))
	if fP == 0 {
		goto a5
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[11]))) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[12]))) = cU
	cV = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = cV
	cW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cW
	Fn9303(m, a+4128, a+624, a+608, -378767545)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cX
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = lg
	Fn9870(m, a+4128, a+592, a+576, a+560)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = li
	i = k
	f = h
	goto c
ae:
	if cP == 0 {
		goto K
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = k3
	fL = Fn10003(m, a+736)
	b = m.M
	if fL == 0 {
		goto K
	}
	goto J
a3:
	if cS == 0 {
		goto b
	}
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = lc
	fO = Fn10003(m, a+640)
	b = m.M
	if fO == 0 {
		goto b
	}
	goto a4
a5:
	K = Fn10049(m, v, 72)
	b = m.M
	L = e + K
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = K + 16
	a4 = 0
	*(*int32)(unsafe.Add(b, uint32(L))) = a4
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = lk
	Fn10109(m, K, a4, a+544)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(L))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = base.F64_convert_i32_u(K)
	cZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cZ
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ln
	Fn9301(m, a+4128, a+528, a+512)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[10]))) = lp
	i = k
	f = h
	goto c
af:
	if c1 == 0 {
		goto b
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = lu
	fV = Fn10003(m, a+432)
	b = m.M
	if fV == 0 {
		goto b
	}
	goto ag
ah:
	if base.I32_wrap_i64(c2) != 1 {
		i = k
		f = h
		goto c
	}
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(dR) == 0)
	goto ai
aj:
	dS = float64(1)
	goto ak
an:
	dT = float64(0)
	if base.F64_gt(aG, dT)|base.F64_lt(aG, dT) != 1 {
		goto U
	}
	m2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	fZ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(m2))+12))
	if fZ == 0 {
		goto a6
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c4
	Fn10157(m, a+4720, a+368, 111680, 2944104)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = g
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = lJ
	c6 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	m3 = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = m3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = c6
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = lK
	Fn10157(m, a+4640, a+352, 207232, 2944176)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ai
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = lM
	Fn9881(m, a+4128, a+336, a+320)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = c8
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = lQ
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c7
	Fn9870(m, a+4128, a+304, a+288, a+272)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = lS
U:
	m5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	a8 = base.I32_trunc_sat_f64_u(m5)
	at = e + a8
	f8 = *(*int32)(unsafe.Add(b, uint32(at)))
	if f8 != 1 {
		goto a7
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(at)+8))
	if f9 != 0 {
		goto a8
	}
	dd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dd
f:
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = df
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = l8
	if base.I32_wrap_i64(df) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = base.F64_convert_i32_u(a8)
	dg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dg
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l9
	Fn9424(m, a+4128, a+64, 0)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = mb
a9:
	gc = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if gc == 0 {
		goto ba
	}
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = md
	me = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = mf
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto d
ao:
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = lH
	goto d
a6:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = g
	c9 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	m4 = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = m4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c9
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = lT
	Fn10157(m, a+4128, a+256, 207232, 2944248)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = db
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = da
	Fn9881(m, a+4672, a+240, a+224)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	N = Fn10049(m, f6, 72)
	b = m.M
	O = e + N
	*(*int64)(unsafe.Add(b, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = N + 16
	a7 = 0
	*(*int32)(unsafe.Add(b, uint32(O))) = a7
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = lV
	Fn10109(m, N, a7, a+208)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(O))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = base.F64_convert_i32_u(N)
	dc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dc
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = lY
	Fn9301(m, a+4128, a+192, a+176)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = lZ
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = l7
	goto U
a7:
	dh = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	m6 = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = m6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = mi
	Fn10157(m, a+4736, a+160, 188448, 2944320)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = dj
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = di
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = mk
	Fn9870(m, a+4128, a+144, a+128, a+112)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = mm
	gf = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if gf == 0 {
		goto bb
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = mq
	Fn10004(m, l0, a+96, a+80)
	b = m.M
	goto d
a8:
	ga = *(*int32)(unsafe.Add(b, uint32(at)+4))
	u = *(*int64)(unsafe.Add(b, uint32(e+ga)))
	if u == 0 {
		de = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = de
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = de
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = u
		goto f
	}
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
ba:
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = mh
	goto d
bb:
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ms
	goto d
}

package p31

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p30"
	"unsafe"
)

func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dX, b, dY, dZ, af, ag, D, v, d0, d1, d2, d3, f, d4, ah, d5 int32
	var ai, d6, d7, d8, d9, ea, eb, ec, t, d, h, ed, ee, ef, aj, eg int32
	var eh, ei, u, ej, ek, E, el, em, en, ak, eo, ep, eq, al, er, es int32
	var o, et, eu, ev, ew, ex, F, ey, ez, eA, am, eB, eC, G, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, an, eM, eN, g, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, ao, ap, eX, aq, ar, as, eY, at, au, eZ, e0, e1 int32
	var e2, e3, e4, av, e5, e6, e7, e8, e9, fa, fb, fc, fd, aw, fe, ff int32
	var ax, fg, fh, ay, az, w, aA, fi, aB, aC, aD, fj, aE, aF, fk, fl int32
	var fm, fn, aG, fo, fp, aH, aI, fq, aJ, aK, aL, fr, aM, aN, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, aO, aP, fC, fD, aQ, aR, aS, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, aT, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, aU, aV, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var aW, f8, aX, f9, ga, aY, gb, aZ, gc, gd, ge, gf, gg, gh, gi, a0 int32
	var a1, gj, a2, a3, a4, gk, a5, a6, gl, gm, gn, gp, gq, gr, gs, gt int32
	var a7, a8, gu, gv, a9, i, gw, ba, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, H, gO, gP, I, gQ, gR, gS int32
	var gT int32
	var c, gU, gV, bb, gW, gX, gY, gZ, g0, bc, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, bd, g9, ha, be, hb, hc, hd, he, bf, bg, hf, hg, hh, hi int64
	var bh, hj, hk, bi, bj, hl, hm, bk, bl, hn, ho, bm, hp, hq, bn, bo int64
	var hr, hs, ht, hu, hv, hw, bp, bq, hx, br, bs, hy, hz, bt, bu, hA int64
	var hB, bv, hC, hD, bw, bx, hE, hF, by, hG, hH, bz, hI, hJ, bA, hK int64
	var hL, bB, hM, hN, hO, hP, hQ, hR, bC, hS, hT, hU, hV, hW, hX, bD int64
	var bE, bF, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, bG int64
	var bH, ib, ic, bI, bJ, id, ie, ig, ih, bK, ii, ij, ik, il, bL, im int64
	var bM, bN, in, io, ip, iq, ir, is, it, bO, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, bP, bQ, bR, iD, iE, iF, iG, iH, iI, iJ, bS, bT, iK int64
	var iL, bU, bV, iM, iN, iO, iP, J, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, bW, bX, bY, iZ, i0, i1, i2, i3, i4, i5, bZ, b0, i6, i7, b1 int64
	var b2, b3, i8, i9, ja, jb, jc, K, jd, je, jf, jg, jh, b4, b5, ji int64
	var jj, b6, jk, b7, b8, jl, jm, jn, jo, jp, jq, jr, b9, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, ca int64
	var jK, jL, jM, L, jN, jO, jP, jQ, cb, cc, x, jR, jS, jT, jU, cd int64
	var ce, jV, jW, jX, jY, y, cf, jZ, j0, j1, j2, cg, ch, j3, j4, N int64
	var O, ci, cj, j5, j6, j7, j8, ck, cl, cm, j9, ka, kb, cn, co, kc int64
	var kd, ke, kf, kg, kh, P, Q, cp, cq, ki, kj, kk, kl, km, kn, ko int64
	var kp, cr, cs, kq, kr, ct, ks, kt, ku, z, cu, kv, kw, kx, ky, kz int64
	var kA, kB, kC, A, cv, kD, kE, kF, kG, cw, cx, R, S, cy, cz, kH int64
	var kI, kJ, kK, cA, cB, cC, kL, kM, kN, T, B, cD, cE, cF, kO, kP int64
	var kQ, kR, kS, kT, kU, cG, cH, kV, kW, kX, kY, kZ, k0, cI, k1, cJ int64
	var cK, k2, k3, k4, k5, k6, k7, k8, cL, k9, la, lb, lc, ld, le, lf int64
	var cM, cN, lg, lh, li, lj, lk, ll, lm, ln, cO, cP, lo, lp, lq, lr int64
	var ls, lt, lu, cQ, cR, lv, lw, cS, cT, lx, ly, cU, cV, lz, lA, lB int64
	var lC, C, lD, lE, lF, lG, lH, lI, lJ, lK, lL, U, lM, lN, lO, lP int64
	var lQ, cW, cX, V, W, cY, cZ, lR, lS, c0, c1, c2, c3, lT, lU, lV int64
	var lW, lX, lY, c4, c5, lZ, l5, l6, l7, l8, l9, ma, mb, c6, c7, mc int64
	var md, c8, me, c9, da, mf, mg, mh, mi, mj, mk, db, dc, ml, mm, dd int64
	var de, mn, mo, mp, mq, mr, ms, df, dg, mt, mu, dh, di, e, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD, dj, dk, mE, dl, dm, dn, p, do, X float64
	var dp, mF, j, dq, Y, dr, mG, ds, dt, mH, du, dv, q, dw, Z, dx float64
	var mI, k, dy, aa, dz, mJ, dA, dB, dC, r, dD, ab, dE, mK, l, dF float64
	var ac, dG, mL, mM, dH, dI, mN, dJ, dK, mO, mP, dL, dM, dN, dO, mQ float64
	var dP, dQ, s, dR, ad, dS, mR, n, dT, ae, dU, mS, mT, mU, mV, dV float64
	var dW, mW, mX float64
	dX = m.G0
	b = dX - 8016
	m.G0 = b
	if 33030144 <= uint32(b+3872) {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dY-(b+3872)) < 131073 {
		goto r
	}
	Fn1427(m, b+3872)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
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
	af = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[1]))))
	D = af * 12
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	if uint32(d0) <= uint32(v) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))) = v + ag
	d1 = *(*int32)(unsafe.Add(a, _consts[4]))
	d2 = 37
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(v)>>4)))) = uint8(d2)
	f = v
L:
	d4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d4+f))) = l1
	ah = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = d5 + f + ah
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(ah)
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d6+f)+4)) = 1
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gV
	Fn3806(m, b+5968, b+3072, 89080, 1273112)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mx
	if base.I32_wrap_i64(bb) != 1 {
		goto M
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gX
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	my = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_add(my, float64(1))
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = g0
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bc
	if base.I32_wrap_i64(bc) == 0 {
		goto O
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = g4
	Fn1559(m, b+3824, b+3040, 89080, b+3024, 1273184, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = g6
	Fn3806(m, b+5968, b+3008, 149408, 1273256)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if eb != 7 {
		goto s
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(mz) != 0 {
		goto s
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g8
	Fn3806(m, b+3856, b+2672, 86568, 1273328)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+3864))
	if t|128 != 195 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	h = d + base.I32_trunc_sat_f64_u(mA)
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ed + -4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	case 6:
		goto S
	}
b:
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = md
	Fn3806(m, b+5968, b+208, 86568, 1277720)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c8
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = me
	H = base.I32_wrap_i64(c8)
	if H < 6 {
		goto d
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mW) == 0) != 0 {
		goto d
	}
	if H|128 == 195 {
		goto d
	}
	c9 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = da
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn1765(m, b+5968, b+192, b+176)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mi
T:
	db = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = db
	dc = 4685125423703523328
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mm
	Fn1710(m, b+3792, b+160, b+144)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+3800))
	if I < 6 {
		goto e
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mX) == 0) != 0 {
		goto e
	}
	if I|128 == 195 {
		goto e
	}
	dd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dd
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = de
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	Fn1765(m, b+5968, b+128, b+112)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = mq
U:
	df = 4685127897604685824
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dg
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	Fn1710(m, b+5968, b+96, b+80)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = di
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn1509(m, b+3168, b+64, b+48, b+32, b+16)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b))) = mw
	Fn3692(m, b)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
K:
	d3 = Fn3696(m, ag, 37)
	a = m.M
	f = d3
	goto L
M:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gZ
	Fn1514(m, b+5952, b+3056)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto N
V:
	Fn3694(m, 42, 85048)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 8016
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 37
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(a7)
	a8 = d + a7
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+32)))
	mS = *(*float64)(unsafe.Add(a, uint32(a8)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = lo
	Fn1511(m, b+3792, 2)
	a = m.M
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lu
	Fn3806(m, b+5968, b+608, 121080, 1273616)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cQ
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lw
	Fn3806(m, b+5968, b+592, 99472, 1273688)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cS
	a9 = 4
	Fn1511(m, b+3664, a9)
	a = m.M
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	i = d + base.I32_trunc_sat_f64_u(mT)
	mU = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = mU
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(lx)
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = mV
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ly)
	gw = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(gw)
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = cU
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if ba != 0 {
		goto W
	}
	gx = Fn3774(m, 170976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(gx)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lB
	Fn2020(m, b+5968, b+576, 1069136, b+560)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
X:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lC
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = C
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lJ
	Fn3633(m, b+3680, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lL
	Fn3806(m, b+3840, b+464, 156784, 1273760)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = U
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = lM
	if 1 < uint64(U+-1) {
		goto Y
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) != 1 {
		goto g
	}
t:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cW
	Fn3806(m, b+5968, b+432, 91008, 1273832)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = V
	cY = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lS
	Fn2464(m, b+5968, b+416, b+400, b+384)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c1
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	Fn329(m, b+5968, gE, b+368)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c2 = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c3
	gG = *(*int32)(unsafe.Add(a, uint32(u)))
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c3
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lW
	Fn55(m, b+5968, gG, b+352, b+336, b+320)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lY
	Fn3806(m, b+5968, b+304, 99472, 1274624)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c5
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l7
	Fn346(m, b+5968, b+288, b+272, b+256)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gK == 0 {
		goto V
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mb
	Fn1559(m, b+5968, b+240, 149408, b+224, 1274696, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto c
h:
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	kq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kr
	Fn338(m, b+3808, fW, b+1536)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 37
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(aU)
	aV = d + aU
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[12]))))
	mP = *(*float64)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ct
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ku
	Fn2481(m, b+5968, b+1520, b+1504)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = z
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = z
	if 1 < uint64(z+-1) {
		goto Z
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto u
	}
i:
	kB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kC
	Fn3806(m, b+5968, b+1440, 156784, 1275848)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = A
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = A
	if 1 < uint64(A+-1) {
		goto aa
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto j
	}
v:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cw
	Fn3806(m, b+5968, b+1408, 91008, 1275920)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = R
	cy = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = R
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kI
	Fn2464(m, b+5968, b+1392, b+1376, b+1360)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kK
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 33030144 <= uint32(b+5968) {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(f6-(b+5968)) < 131073 {
		goto w
	}
	Fn1427(m, b+5968)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
w:
	aW = d + f5
	mQ = *(*float64)(unsafe.Add(a, uint32(aW)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mQ
	cA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cA
	cB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cB
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cC
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cB
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kN
	Fn2466(m, b+5920, b+1344, b+1328, b+1312)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	T = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = dP
	aX = base.I32_wrap_i64(T)
	if uint32(aX) < 3 {
		goto ab
	}
	Fn3723(m, f)
	a = m.M
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = dP
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = Fn3674(m, f9, 6)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = aY + gb
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga + 1066
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(aY)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = B
	cD = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = B
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cE
	cF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kO
	Fn1862(m, b+3792, b+1296, b+1280, b+1264)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if aX == 0 {
		goto ac
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kS
	Fn1559(m, b+5968, b+1248, 171208, b+1232, 1276136, 1)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kU
	cG = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cH
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kY
	Fn55(m, b+5968, ge, b+1216, b+1200, b+1184)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k0
	Fn3806(m, b+5968, b+1168, 162200, 1276208)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cI
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = k1
	if base.I32_wrap_i64(cI) == 0 {
		goto ad
	}
	cJ = 4685121025657012224
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cK
	gh = *(*int32)(unsafe.Add(a, uint32(g)))
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cK
	Fn1777(m, b+3664, b+1152, b+1136, 775144822)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	a0 = d + gh
	dQ = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = dQ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(a1) & 255
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if k4 == 1 {
		a2 = b + 3664
		goto ae
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k6
	Fn1523(m, b+5952, b+1120)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	a2 = b + 5952
ae:
	s = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ag:
	if a1&255 == 1 {
		n = dQ
		goto ah
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k8
	Fn1523(m, b+5936, b+1104)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	n = mR
ah:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_s(a6 | a4)
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cL
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cL
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lb
	Fn1559(m, b+5968, b+1088, 171160, b+1072, 1276280, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lf
	Fn3806(m, b+5968, b+1056, 99472, 1276352)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cN
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cM
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lj
	Fn346(m, b+5968, b+1040, b+1024, b+1008)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gp == 0 {
		goto ak
	}
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ln
	Fn1559(m, b+5968, b+992, 149408, b+976, 1276424, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cP
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto c
k:
	jI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 37
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(aO)
	aP = d + aO
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[12]))))
	mM = *(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ca
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jM
	Fn2481(m, b+5968, b+2336, b+2320)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = L
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jN
	if 1 < uint64(L+-1) {
		goto al
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto x
	}
l:
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jY
	Fn3806(m, b+5968, b+2192, 156784, 1277360)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = y
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = y
	if 1 < uint64(y+-1) {
		goto am
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) != 1 {
		goto m
	}
y:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cg
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j4
	Fn3806(m, b+5968, b+2160, 91008, 1277432)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = N
	ci = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = N
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j6
	Fn2464(m, b+5968, b+2144, b+2128, b+2112)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j8
	fK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 33030144 <= uint32(b+5968) {
		goto z
	}
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fL-(b+5968)) < 131073 {
		goto z
	}
	Fn1427(m, b+5968)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
z:
	aT = d + fK
	mO = *(*float64)(unsafe.Add(a, uint32(aT)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mO
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ck
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cl
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cm
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cl
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kb
	Fn2466(m, b+5920, b+2096, b+2080, b+2064)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cn = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = co
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = co
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kf
	Fn55(m, b+5968, fO, b+2048, b+2032, b+2016)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kh
	Fn3806(m, b+5968, b+2000, 148928, 1277504)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = P
	Fn3806(m, b+3792, b+1984, 162680, 1277576)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cp
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kl
	Fn2464(m, b+5968, b+1968, b+1952, b+1936)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fT == 0 {
		goto an
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kp
	Fn1559(m, b+5968, b+1920, 149408, b+1904, 1277648, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto c
ao:
	Fn3694(m, 42, 85048)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3694(m, 42, 85048)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn3694(m, 42, 85048)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn3694(m, 42, 85048)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3694(m, 42, 85048)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i5
	Fn3806(m, b+5968, b+2992, 86568, 1277792)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bZ
	ax = Fn3786(m, b+2976, 162120, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_s(ax)
	if ax == 0 {
		goto at
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i7
	Fn3806(m, b+5968, b+2960, 162200, 1277864)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b1
	Fn3806(m, b+3792, b+2944, 171160, 1277936)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	b3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b3
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+f)))
	du = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = du
	w = ay + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[18]))))
	dv = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = base.I64_extend_i32_u(aA) & 255
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if i8 == 1 {
		aB = b + 3792
		goto au
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ja
	Fn1523(m, b+5968, b+2928)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	aB = b + 5968
au:
	q = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aw:
	if aA&255 == 1 {
		k = dv
		goto ax
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jc
	Fn1523(m, b+5952, b+2912)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	k = mI
ax:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
az:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 2
	mJ = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.B2i32(fk == 1) & base.F64_eq(mJ, base.F64_convert_i32_s(aF&aD)))
at:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = K
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jd
	if 1 < uint64(K+-1) {
		goto aA
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto A
	}
n:
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jG
	Fn3806(m, b+5968, b+2688, 149408, 1278296)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	mL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jH
	*(*float64)(unsafe.Add(a, uint32(l0))) = mL
	goto c
B:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bS
	bT = 4685124599069802496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bS
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iL
	Fn1710(m, b+3296, b+2512, b+2496)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bV
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bV
	Fn2464(m, b+5968, b+2480, b+2464, b+2448)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = J
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = iQ
	if 1 < uint64(J+-1) {
		goto aB
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto C
	}
	goto k
o:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iJ
	goto B
aC:
	h3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h4
	Fn3806(m, b+3840, b+1856, 121080, 1274768)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	g = d + f
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h6
	Fn336(m, b+3680, eO, b+1840)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ia
	Fn3806(m, b+5968, b+1824, 170760, 1274840)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bG
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ic
	Fn337(m, b+5968, b+1808)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bJ
	id = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ig
	Fn2464(m, b+3648, b+1792, b+1776, b+1760)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 1 < uint64(bK+-1) {
		goto aD
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto D
	}
	goto h
E:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bw
	bx = 4685112229563990016
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bw
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hF
	Fn1710(m, b+3728, b+848, b+832)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+3736))
	if G < 6 {
		goto p
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mD) == 0) != 0 {
		goto p
	}
	if G|128 == 195 {
		goto p
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = by
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hH
	bz = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	Fn1765(m, b+3712, b+816, b+800)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aE:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bA
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hL
	bB = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	Fn1710(m, b+3696, b+784, b+768)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hO
	Fn2464(m, b+3808, b+752, b+736, b+720)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if 1 < uint64(bC+-1) {
		goto aF
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto F
	}
	goto f
q:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hD
	goto E
P:
	if t != 195 {
		goto aG
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	am = ez
aH:
	if am != 118 {
		goto b
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bu
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hB
	bv = 4685111954686083072
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bu
	eB = Fn3787(m, b+2656, b+2640)
	a = m.M
	if eB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
R:
	if t != 195 {
		goto aI
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	al = ep
aJ:
	if al != 115 {
		goto b
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bl
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ho
	bm = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bl
	er = Fn3787(m, b+2624, b+2608)
	a = m.M
	if er == 0 {
		goto b
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hq
	Fn3806(m, b+5968, b+2592, 121856, 1276496)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = bo
	o = d + f
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bo
	Fn343(m, b+5968, et, b+2576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hw
	Fn3806(m, b+5968, b+2560, 170760, 1276568)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bp
	mC = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 33030144 <= uint32(b+5968) {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ew-(b+5968)) < 131073 {
		goto G
	}
	Fn1427(m, b+5968)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
G:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = br
	F = base.I32_wrap_i64(hx)
	if F < 6 {
		goto o
	}
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mC) == 0) != 0 {
		goto o
	}
	if F|128 == 195 {
		goto o
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bs
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hz
	bt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bs
	Fn1765(m, b+5952, b+2544, b+2528)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto B
S:
	if t != 195 {
		goto aK
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ak = em
aL:
	if ak != 115 {
		goto b
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bj
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hm
	bk = 4684810413622165504
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bj
	eo = Fn3787(m, b+1888, b+1872)
	a = m.M
	if eo != 0 {
		goto aC
	}
	goto b
Q:
	if t != 195 {
		goto aM
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aj = ee
aN:
	if aj != 115 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bd
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ha
	be = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bd
	eg = Fn3787(m, b+960, b+944)
	a = m.M
	if eg == 0 {
		goto b
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = he
	Fn3806(m, b+5968, b+928, 170760, 1273400)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bf
	hf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hg
	Fn3806(m, b+3776, b+912, 121080, 1273472)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	u = d + f
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hi
	Fn330(m, b+3760, ej, b+896)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+3768))
	if E < 6 {
		goto q
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mB) == 0) != 0 {
		goto q
	}
	if E|128 == 195 {
		goto q
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bh
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hk
	bi = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bh
	Fn1765(m, b+3744, b+880, b+864)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto E
aM:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	aj = ef
	goto aN
aK:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	ak = en
	goto aL
aI:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	al = eq
	goto aJ
aG:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	am = eA
	goto aH
p:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = hJ
	goto aE
F:
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eH == 0 {
		goto as
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hX
	Fn1559(m, b+3840, b+688, 149408, b+672, 1273544, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 33030144 <= uint32(b+5968) {
		goto H
	}
	eK = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(eK-(b+5968)) < 131073 {
		goto H
	}
	Fn1427(m, b+5968)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
H:
	an = d + eJ
	mE = *(*float64)(unsafe.Add(a, uint32(an)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mE
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bD
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bE
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(an)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bF
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h0
	Fn2466(m, b+5920, b+656, b+640, b+624)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h2
	goto c
aF:
	if bC == 0 {
		goto f
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hT
	eG = Fn3680(m, b+704)
	a = m.M
	if eG == 0 {
		goto f
	}
	goto F
D:
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = il
	Fn3806(m, b+5968, b+1728, 162200, 1274912)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bL
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = im
	if base.I32_wrap_i64(bL) == 0 {
		goto ar
	}
	bM = 4685121025657012224
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bN
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	in = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bN
	Fn1777(m, b+3664, b+1712, b+1696, 775144822)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ao = d + eV
	dn = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = dn
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(ap) & 255
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if ip == 1 {
		aq = b + 3664
		goto aO
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ir
	Fn1523(m, b+5952, b+1680)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aq = b + 5952
aO:
	p = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aQ:
	if ap&255 == 1 {
		j = dn
		goto aR
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = it
	Fn1523(m, b+5936, b+1664)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	mF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	j = mF
aR:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_s(au | as)
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bO
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bO
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iw
	Fn1559(m, b+5968, b+1648, 171160, b+1632, 1274984, 1)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = iy
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e0 == 0 {
		goto aq
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iC
	Fn1559(m, b+3792, b+1616, 149408, b+1600, 1275056, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 33030144 <= uint32(b+5968) {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(e3-(b+5968)) < 131073 {
		goto I
	}
	Fn1427(m, b+5968)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
I:
	av = d + e2
	mG = *(*float64)(unsafe.Add(a, uint32(av)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mG
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bP
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bQ
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(av)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bR
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bQ
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iF
	Fn2466(m, b+5920, b+1584, b+1568, b+1552)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
	goto c
aD:
	if bK == 0 {
		goto h
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ij
	eT = Fn3680(m, b+1744)
	a = m.M
	if eT == 0 {
		goto h
	}
	goto D
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ar = 0
		goto aU
	}
	do = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), do)), p)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aV
	}
	dp = X
aW:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
aU:
	as = ar
	goto aQ
aV:
	dp = base.F64_add(X, do)
	goto aW
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		at = 0
		goto aX
	}
	dq = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dq)), j)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aY
	}
	dr = Y
aZ:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
aX:
	au = at
	goto aT
aY:
	dr = base.F64_add(Y, dq)
	goto aZ
C:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e9 == 0 {
		goto ap
	}
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = iW
	Fn1559(m, b+5968, b+2416, 149408, b+2400, 1276640, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = iY
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 33030144 <= uint32(b+5968) {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fc-(b+5968)) < 131073 {
		goto J
	}
	Fn1427(m, b+5968)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
J:
	aw = d + fb
	mH = *(*float64)(unsafe.Add(a, uint32(aw)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mH
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bW
	bX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bX
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bX
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = i1
	Fn2466(m, b+5920, b+2384, b+2368, b+2352)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i3
	goto c
aB:
	if J == 0 {
		goto k
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iS
	e8 = Fn3680(m, b+2432)
	a = m.M
	if e8 == 0 {
		goto k
	}
	goto C
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aC = 0
		goto a0
	}
	dw = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), dw)), q)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto a1
	}
	dx = Z
a2:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dx))
a0:
	aD = aC
	goto aw
a1:
	dx = base.F64_add(Z, dw)
	goto a2
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aE = 0
		goto a3
	}
	dy = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), dy)), k)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto a4
	}
	dz = aa
a5:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dz))
a3:
	aF = aE
	goto az
a4:
	dz = base.F64_add(aa, dy)
	goto a5
A:
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jh
	Fn3806(m, b+5968, b+2880, 149408, 1278008)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b4
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jj
	Fn3806(m, b+5968, b+2864, 162200, 1278080)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b6
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jk
	if base.I32_wrap_i64(b6) == 0 {
		goto ao
	}
	b7 = 4685121025657012224
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b8
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	fo = *(*int32)(unsafe.Add(a, uint32(aG+f)))
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b8
	Fn1777(m, b+3664, b+2848, b+2832, 775144822)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aH = aG + fo
	dC = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = dC
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = base.I64_extend_i32_u(aI) & 255
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if jn == 1 {
		aJ = b + 3664
		goto a6
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jp
	Fn1523(m, b+5952, b+2816)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aJ = b + 5952
a6:
	r = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a8:
	if aI&255 == 1 {
		l = dC
		goto a9
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jr
	Fn1523(m, b+5936, b+2800)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	l = mK
a9:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_s(aN | aL)
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b9
	js = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b9
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ju
	Fn1559(m, b+5968, b+2784, 171160, b+2768, 1278152, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jy
	Fn3806(m, b+3744, b+2752, 99472, 1278224)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jE
	Fn346(m, b+5968, b+2736, b+2720, b+2704)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto n
aA:
	if K == 0 {
		goto n
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jf
	fl = Fn3680(m, b+2896)
	a = m.M
	if fl == 0 {
		goto n
	}
	goto A
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aK = 0
		goto bc
	}
	dD = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dD)), r)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bd
	}
	dE = ab
be:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
bc:
	aL = aK
	goto a8
bd:
	dE = base.F64_add(ab, dD)
	goto be
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aM = 0
		goto bf
	}
	dF = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), dF)), l)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bg
	}
	dG = ac
bh:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dG))
bf:
	aN = aM
	goto bb
bg:
	dG = base.F64_add(ac, dF)
	goto bh
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 37
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(aQ)
	aR = d + aQ
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+32)))
	mN = *(*float64)(unsafe.Add(a, uint32(aR)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jQ
	aS = b + 5968
	Fn1511(m, aS, 2)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cc
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cc
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jU
	Fn2469(m, aS, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cd
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jW
	Fn347(m, b+5968, b+2224, b+2208)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto l
al:
	if L == 0 {
		goto l
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jP
	fD = Fn3680(m, b+2304)
	a = m.M
	if fD == 0 {
		goto l
	}
	goto x
m:
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = j2
	goto y
am:
	if y == 0 {
		goto m
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = j0
	fH = Fn3680(m, b+2176)
	a = m.M
	if fH != 0 {
		goto y
	}
	goto m
an:
	Fn3694(m, 42, 85048)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kA
	Fn339(m, b+5968, b+1472, b+1456)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto i
Z:
	if z == 0 {
		goto i
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kw
	fZ = Fn3680(m, b+1488)
	a = m.M
	if fZ == 0 {
		goto i
	}
	goto u
j:
	kF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kG
	goto v
aa:
	if A == 0 {
		goto j
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kE
	f2 = Fn3680(m, b+1424)
	a = m.M
	if f2 != 0 {
		goto v
	}
	goto j
ak:
	Fn3694(m, 42, 85048)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn3694(m, 42, 85048)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn3694(m, 42, 85048)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		a3 = 0
		goto bi
	}
	dR = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dR)), s)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bj
	}
	dS = ad
bk:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dS))
bi:
	a4 = a3
	goto ag
bj:
	dS = base.F64_add(ad, dR)
	goto bk
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		a5 = 0
		goto bl
	}
	dT = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), dT)), n)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto bm
	}
	dU = ae
bn:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dU))
bl:
	a6 = a5
	goto aj
bm:
	dU = base.F64_add(ae, dT)
	goto bn
W:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ba)
	goto X
g:
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = lQ
	goto t
Y:
	if U == 0 {
		goto g
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lO
	gB = Fn3680(m, b+448)
	a = m.M
	if gB != 0 {
		goto t
	}
	goto g
d:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mk
	goto T
e:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ms
	goto U
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cz, b, cA, cB, aa, ab, w, r, cC, cD, cE, cF, n, cG, ac, cH int32
	var ad, cI, e, d, ae, af, cJ, cK, ag, ah, x, cL, cM, cN, cO, cP int32
	var y, cQ, cR, z, cS, cT, cU, cV, cW, cX, cY, cZ, c0, A, c1, c2 int32
	var B, c3, c4, c5, f, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, C, dq, dr, D, ds, dt, du int32
	var g, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, E, dN, dO, F, dP, dQ, dR, h, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, G, ea, eb int32
	var H, ec, ed, ee, i, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, j, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ai, aj, eR, eS int32
	var ak, al, eT, eU, eV, eW, am, k, eX, an, eY, eZ, e0, ao, ap, e1 int32
	var e2, l, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, aq, fl, fm, fn, fo, ar, fp, fq, fr, I, fs, ft int32
	var fu, fv, fw, fx, fy, fz, as, at, au, fA, fB, fC, av, fD, aw, fE int32
	var fF, fG, fH, fI, fJ, fK, ax, fL, fM, fN, fO, fP, fQ, fR int32
	var c, ay, fS, az, aA, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aB int64
	var f3, f4, aC, f5, f6, f7, f8, aD, f9, ga, aE, gb, gc, aF, aG, gd int64
	var ge, aH, gf, aI, gg, gh, aJ, gi, gj, aK, gk, gl, aL, gm, gn, aM int64
	var gp, gq, gr, gs, J, gt, gu, gv, gw, gx, aN, aO, aP, gy, aQ, gz int64
	var gA, aR, gB, gC, aS, aT, gD, gE, aU, gF, gG, aV, gH, gI, aW, gJ int64
	var gK, aX, aY, aZ, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, o int64
	var gW, gX, gY, a0, gZ, g0, g1, g2, a1, g3, g4, a2, g5, g6, a3, a4 int64
	var g7, g8, a5, g9, ha, a6, hb, hc, a7, hd, he, a8, a9, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, s, ba, bb, hq, hr, bc, hs, bd int64
	var be, ht, hu, hv, hw, hx, hy, bf, bg, hz, hA, bh, hB, bi, bj, hC int64
	var hD, hE, hF, hG, hH, bk, bl, hI, hJ, K, hK, bm, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, t, hY, hZ, bn, h0, bo, bp int64
	var h1, h2, h3, h4, h5, h6, bq, br, h7, h8, bs, h9, bt, bu, ia, ib int64
	var ic, id, ie, ig, bv, bw, ih, ii, L, ij, bx, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, u, by, ix, iy, p, bz, iz, iA int64
	var iB, iC, iD, iE, iF, iG, iH, iI, bA, iJ, iK, iL, bB, iM, iN, iO int64
	var iP, iQ, bC, iR, iS, iT, iU, N, iV, iW, iX, bD, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, bE, i8, i9, ja, jb, v, jc, jd, je, jf int64
	var jg, bF, jh, ji, jj, jk, jl, jm, jn, bG, bH, jo, jp, jq, jr, js int64
	var jt, ju, bI, bJ, bK, bL, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, O, jH, jI, jJ, jK, jL, bM, bN, jM, jN, jO, bO, bP, jP int64
	var jQ, bQ, jR, jS, bR, bS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, bT, j5, j6, bU, bV, P, Q, bW, bX, j7, j8, bY, bZ, b0 int64
	var j9, ka, kb, kc, kd, ke, b1, b2, b3, kf, kg, kh, b4, b5, ki, kj int64
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, b6, b7, b8, ku, kv, kw int64
	var kx, ky, R, S, T, U, kz, kA, kB, kC, kD, kE, b9 int64
	var kF, kG, ca, cb, cc, cd, ce, cf, kH, kI, cg, ch, ci, cj, kJ, kK float64
	var kL, kM, V, ck, kN, kO, kP, W, cl, cm, kQ, kR, kS, kT, X, kU float64
	var kV, kW, kX, Y, cn, q, kY, co, cp, kZ, cq, cr, cs, ct, k0, k1 float64
	var k2, k3, k4, Z, cu, cv, cw, k5, cx, cy, k6, k7, k8 float64
	cz = m.G0
	b = cz - 7216
	m.G0 = b
	if 33030144 <= uint32(b+3072) {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(cA-(b+3072)) < 131073 {
		goto w
	}
	Fn1427(m, b+3072)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[1]))))
	w = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	if uint32(cC) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))) = r + ab
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	cE = 37
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(r)>>4)))) = uint8(cE)
	n = r
R:
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cG+n))) = l1
	ac = 0
	cH = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = cH + n + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(ac)
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cI+n)+4)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	d = n + e
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(ae)
	af = e + ae
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[23]))))
	kF = *(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ay
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fS
	Fn3806(m, b+3024, b+2240, 96400, 1446488)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aA
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = az
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f0
	Fn3633(m, b+5168, b+2224, b+2208, b+2192, b+2176, b+2160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	ah = e + ag
	kG = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = kG
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto S
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto x
	}
b:
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fP == 0 {
		goto T
	}
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kE
U:
	m.G0 = b + 7216
	return
a:
	return
Q:
	cF = Fn3696(m, ab, 37)
	a = m.M
	n = cF
	goto R
V:
	Fn3694(m, 42, 85048)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn3694(m, 42, 85048)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aB+-1) {
		goto X
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto y
	}
	goto b
S:
	if x&255 == 0 {
		goto b
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f2
	cL = Fn3680(m, b+2144)
	a = m.M
	if cL == 0 {
		goto b
	}
	goto x
y:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aC+-1) {
		goto Y
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l5)))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto z
	}
	goto b
X:
	if aB == 0 {
		goto b
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f4
	cM = Fn3680(m, b+2128)
	a = m.M
	if cM == 0 {
		goto b
	}
	goto y
z:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f8
	Fn330(m, b+3056, cO, b+2096)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if y < 6 {
		goto e
	}
	kH = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kH) == 0) != 0 {
		goto e
	}
	if y|128 == 195 {
		goto e
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aD
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ga
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	Fn1765(m, b+3040, b+2080, b+2064)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
Z:
	aF = 4686058359319691264
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aG
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ge
	Fn1710(m, b+5168, b+2048, b+2032)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aH
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gf
	z = base.I32_wrap_i64(aH)
	if z < 6 {
		goto f
	}
	kI = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kI) == 0) != 0 {
		goto f
	}
	if z|128 == 195 {
		goto f
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aI
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gh
	aJ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aI
	Fn1765(m, b+3008, b+2016, b+2000)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
aa:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aK
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gl
	aL = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aK
	Fn1710(m, b+2976, b+1984, b+1968)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gn
	cU = Fn3786(m, b+1952, 101736, 5)
	a = m.M
	if cU == 0 {
		goto ab
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aM+-1) {
		goto ac
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l6)))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto A
	}
d:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hZ
	Fn330(m, b+5168, d8, b+1424)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bn
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h0
	G = base.I32_wrap_i64(bn)
	if G < 6 {
		goto g
	}
	kU = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kU) == 0) != 0 {
		goto g
	}
	if G|128 == 195 {
		goto g
	}
	bo = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bp
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bp
	Fn1765(m, b+5168, b+1408, b+1392)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h4
ad:
	bq = 4686061108098760704
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = br
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h8
	Fn1710(m, b+5168, b+1376, b+1360)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bs
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = h9
	H = base.I32_wrap_i64(bs)
	if H < 6 {
		goto h
	}
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kV) == 0) != 0 {
		goto h
	}
	if H|128 == 195 {
		goto h
	}
	bt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bu
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bu
	Fn1765(m, b+5168, b+1344, b+1328)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = id
ae:
	bv = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bw
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bw
	Fn1710(m, b+5168, b+1312, b+1296)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = L
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ij
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if bx&4294967167 != 67 {
		goto af
	}
	if L&4294967167 != 67 {
		goto i
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = in
	Fn3780(m, b+5168, b+1248, b+1232)
	a = m.M
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ip
B:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iw
	u = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = u
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if u&-129 != 67 {
		goto C
	}
	i = base.I32_trunc_sat_f64_u(Y)
	ef = *(*int32)(unsafe.Add(a, _consts[29]))
	if ef != i {
		goto ag
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = eg
ag:
	eh = *(*int32)(unsafe.Add(a, _consts[31]))
	if eh != i {
		goto ah
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ei
ah:
	ej = *(*int32)(unsafe.Add(a, _consts[33]))
	if ej != i {
		goto ai
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ek
ai:
	el = *(*int32)(unsafe.Add(a, _consts[35]))
	if el != i {
		goto aj
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = em
aj:
	en = *(*int32)(unsafe.Add(a, _consts[37]))
	if en != i {
		goto ak
	}
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = eo
ak:
	ep = *(*int32)(unsafe.Add(a, _consts[39]))
	if ep != i {
		goto al
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = eq
al:
	er = *(*int32)(unsafe.Add(a, _consts[41]))
	if er != i {
		goto am
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = es
am:
	et = *(*int32)(unsafe.Add(a, _consts[43]))
	if et != i {
		goto C
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = eu
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = Y
	by = u
	cn = Y
an:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iy
	p = by
	q = cn
ao:
	bz = p & -129
	if bz != 67 {
		goto D
	}
	j = base.I32_trunc_sat_f64_u(q)
	ev = *(*int32)(unsafe.Add(a, _consts[29]))
	if ev != j {
		goto ap
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ew
ap:
	ex = *(*int32)(unsafe.Add(a, _consts[31]))
	if ex != j {
		goto aq
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ey
aq:
	ez = *(*int32)(unsafe.Add(a, _consts[33]))
	if ez != j {
		goto ar
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = eA
ar:
	eB = *(*int32)(unsafe.Add(a, _consts[35]))
	if eB != j {
		goto as
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = eC
as:
	eD = *(*int32)(unsafe.Add(a, _consts[37]))
	if eD != j {
		goto at
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = eE
at:
	eF = *(*int32)(unsafe.Add(a, _consts[39]))
	if eF != j {
		goto au
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = eG
au:
	eH = *(*int32)(unsafe.Add(a, _consts[41]))
	if eH != j {
		goto av
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = eI
av:
	eJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if eJ != j {
		goto D
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = eK
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = q
	iz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iA
	eL = Fn3786(m, b+1008, 99032, 5)
	a = m.M
	if eL != 0 {
		goto aw
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iC
	eM = Fn3786(m, b+976, 99048, 6)
	a = m.M
	if eM == 0 {
		goto E
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iE
	Fn343(m, b+5168, eN, b+960)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iG
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(ai)
	aj = e + ai
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[12]))))
	kY = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bA
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iL
	Fn2483(m, b+2352, b+944, b+928)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bB+-1) {
		goto ax
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) != 1 {
		goto j
	}
	goto b
Y:
	if aC == 0 {
		goto b
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f6
	cN = Fn3680(m, b+2112)
	a = m.M
	if cN == 0 {
		goto b
	}
	goto z
e:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gc
	goto Z
f:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gj
	goto aa
ab:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hr
	Fn330(m, b+5168, dL, b+1216)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bc
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hs
	E = base.I32_wrap_i64(bc)
	if E < 6 {
		goto k
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kQ) == 0) != 0 {
		goto k
	}
	if E|128 == 195 {
		goto k
	}
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = be
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = be
	Fn1765(m, b+5168, b+1200, b+1184)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hw
ay:
	bf = 4686061108098760704
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bg
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hA
	Fn1710(m, b+5168, b+1168, b+1152)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bh
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hB
	F = base.I32_wrap_i64(bh)
	if F < 6 {
		goto l
	}
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kR) == 0) != 0 {
		goto l
	}
	if F|128 == 195 {
		goto l
	}
	bi = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
	Fn1765(m, b+5168, b+1136, b+1120)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hF
az:
	bk = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bl
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bl
	Fn1710(m, b+5168, b+1104, b+1088)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = K
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hK
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if bm&4294967167 != 67 {
		goto aA
	}
	if K&4294967167 != 67 {
		goto m
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hO
	Fn3780(m, b+5168, b+1040, b+1024)
	a = m.M
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hQ
F:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hX
	t = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = t
	X = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if t&-129 != 67 {
		goto G
	}
	h = base.I32_trunc_sat_f64_u(X)
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	if dS != h {
		goto aB
	}
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = dT
aB:
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	if dU != h {
		goto aC
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dV
aC:
	dW = *(*int32)(unsafe.Add(a, _consts[33]))
	if dW != h {
		goto aD
	}
	dX = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = dX
aD:
	dY = *(*int32)(unsafe.Add(a, _consts[35]))
	if dY != h {
		goto aE
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = dZ
aE:
	d0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d0 != h {
		goto aF
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = d1
aF:
	d2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if d2 != h {
		goto aG
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = d3
aG:
	d4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if d4 != h {
		goto aH
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = d5
aH:
	d6 = *(*int32)(unsafe.Add(a, _consts[43]))
	if d6 != h {
		goto G
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = d7
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = X
	p = t
	q = X
	goto ao
A:
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gs
	Fn3806(m, b+5168, b+1920, 100512, 1446560)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = J
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gt
	if 1 < uint64(J+-1) {
		goto aI
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) != 1 {
		goto d
	}
aJ:
	gw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gx
	Fn3806(m, b+5168, b+1888, 100512, 1446632)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aO
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aO
	Fn330(m, b+5168, cZ, b+1872)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aP
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gy
	A = base.I32_wrap_i64(aP)
	if A < 6 {
		goto n
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kJ) == 0) != 0 {
		goto n
	}
	if A|128 == 195 {
		goto n
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aQ
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gA
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aQ
	Fn1765(m, b+2960, b+1856, b+1840)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
aK:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aS
	aT = 4686059458831319040
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aS
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gE
	Fn1710(m, b+2944, b+1824, b+1808)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if B < 6 {
		goto o
	}
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kK) == 0) != 0 {
		goto o
	}
	if B|128 == 195 {
		goto o
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aU
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gG
	aV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aU
	Fn1765(m, b+2928, b+1792, b+1776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
aL:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aW
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gK
	aX = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aW
	Fn1710(m, b+2912, b+1760, b+1744)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if aZ&4294967167 != 67 {
		goto aM
	}
	if aY&4294967167 != 67 {
		goto p
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gO
	Fn3780(m, b+2896, b+1696, b+1680)
	a = m.M
H:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gV
	o = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = o
	V = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if o&-129 != 67 {
		goto I
	}
	f = base.I32_trunc_sat_f64_u(V)
	c6 = *(*int32)(unsafe.Add(a, _consts[29]))
	if c6 != f {
		goto aN
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = c7
aN:
	c8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c8 != f {
		goto aO
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = c9
aO:
	da = *(*int32)(unsafe.Add(a, _consts[33]))
	if da != f {
		goto aP
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = db
aP:
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
	if dc != f {
		goto aQ
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = dd
aQ:
	de = *(*int32)(unsafe.Add(a, _consts[37]))
	if de != f {
		goto aR
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = df
aR:
	dg = *(*int32)(unsafe.Add(a, _consts[39]))
	if dg != f {
		goto aS
	}
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = dh
aS:
	di = *(*int32)(unsafe.Add(a, _consts[41]))
	if di != f {
		goto aT
	}
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = dj
aT:
	dk = *(*int32)(unsafe.Add(a, _consts[43]))
	if dk != f {
		goto I
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = dl
I:
	gW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gX
	Fn3806(m, b+2880, b+1664, 100528, 1446704)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	a0 = gY & 4294967167
	if a0 == 67 {
		goto aU
	}
	if a0 == 67 {
		goto aV
	}
	ck = float64(0)
aW:
	ba = o
	bb = 2
	cl = V
	cm = ck
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cm
	by = ba
	cn = cl
	goto an
ac:
	if aM == 0 {
		goto d
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gq
	cV = Fn3680(m, b+1936)
	a = m.M
	if cV == 0 {
		goto d
	}
	goto A
aI:
	if J == 0 {
		goto d
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gv
	cX = Fn3680(m, b+1904)
	a = m.M
	if cX == 0 {
		goto d
	}
	goto aJ
n:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gC
	goto aK
o:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gI
	goto aL
p:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gS
	Fn1593(m, b+5168, b+1728, b+1712)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gU
	goto H
aM:
	if aZ != 1 {
		goto p
	}
	if aY != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_add(kL, kM)
	goto H
aU:
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g0
	Fn3806(m, b+2864, b+1648, 100528, 1446776)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g2
	Fn330(m, b+2848, do, b+1632)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if C < 6 {
		goto q
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kN) == 0) != 0 {
		goto q
	}
	if C|128 == 195 {
		goto q
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a1
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g4
	a2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	Fn1765(m, b+2832, b+1616, b+1600)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
aY:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a3
	a4 = 4686060283465039872
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a3
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g8
	Fn1710(m, b+2816, b+1584, b+1568)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if D < 6 {
		goto r
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kO) == 0) != 0 {
		goto r
	}
	if D|128 == 195 {
		goto r
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a5
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ha
	a6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a5
	Fn1765(m, b+2800, b+1552, b+1536)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
aZ:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a7
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = he
	a8 = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a7
	Fn1710(m, b+2784, b+1520, b+1504)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if o&4294967167 != 67 {
		goto a0
	}
	if a9&4294967167 != 67 {
		goto s
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hi
	Fn3780(m, b+2768, b+1456, b+1440)
	a = m.M
J:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hp
	s = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = s
	W = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if s&-129 != 67 {
		goto K
	}
	g = base.I32_trunc_sat_f64_u(W)
	dv = *(*int32)(unsafe.Add(a, _consts[29]))
	if dv != g {
		goto a1
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = dw
a1:
	dx = *(*int32)(unsafe.Add(a, _consts[31]))
	if dx != g {
		goto a2
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dy
a2:
	dz = *(*int32)(unsafe.Add(a, _consts[33]))
	if dz != g {
		goto a3
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = dA
a3:
	dB = *(*int32)(unsafe.Add(a, _consts[35]))
	if dB != g {
		goto a4
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = dC
a4:
	dD = *(*int32)(unsafe.Add(a, _consts[37]))
	if dD != g {
		goto a5
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = dE
a5:
	dF = *(*int32)(unsafe.Add(a, _consts[39]))
	if dF != g {
		goto a6
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = dG
a6:
	dH = *(*int32)(unsafe.Add(a, _consts[41]))
	if dH != g {
		goto a7
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = dI
a7:
	dJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if dJ != g {
		goto K
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = dK
K:
	ba = s
	bb = s
	cl = W
	cm = W
	goto aX
aV:
	ck = float64(1)
	goto aW
q:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = g6
	goto aY
r:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hc
	goto aZ
s:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hm
	Fn1593(m, b+5168, b+1488, b+1472)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ho
	goto J
a0:
	if o != 1 {
		goto s
	}
	if a9 != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_add(V, kP)
	goto J
k:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hy
	goto ay
l:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hH
	goto az
m:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hU
	Fn1593(m, b+5168, b+1072, b+1056)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hW
	goto F
aA:
	if bm != 1 {
		goto m
	}
	if K != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(kS, kT)
	goto F
g:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h6
	goto ad
h:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ig
	goto ae
i:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = it
	Fn1593(m, b+5168, b+1280, b+1264)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iv
	goto B
af:
	if bx != 1 {
		goto i
	}
	if L != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	kX = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(kW, kX)
	goto B
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iI
	Fn336(m, b+2752, eP, b+992)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(ak)
	al = e + ak
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(al)+32)))
	kZ = *(*float64)(unsafe.Add(a, uint32(al)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iQ
	eT = Fn3786(m, b+896, 101736, 5)
	a = m.M
	if eT == 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bC+-1) {
		goto a8
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l6)))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto L
	}
c:
	iY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iZ
a9:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i3
	am = 3
	Fn1511(m, b+5168, am)
	a = m.M
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = i5
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	k = e + base.I32_trunc_sat_f64_u(k0)
	eX = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681628701849288704
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = k1
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(i6)
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = k2
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(i7)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if an != 0 {
		goto ba
	}
	eY = Fn3774(m, 198536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(eY)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ja
	Fn2020(m, b+5168, b+832, 1076840, b+816)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
bb:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jb
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = v
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jg
	Fn2469(m, l4, b+800, b+784, b+768, b+752)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(ao)
	ap = e + ao
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[12]))))
	k3 = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bF
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jl
	Fn2484(m, b+5168, b+736, b+720, b+704)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jn
	Fn3806(m, b+5168, b+688, 170760, 1446920)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bG
	if bz != 67 {
		goto M
	}
	l = base.I32_trunc_sat_f64_u(q)
	e3 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e3 != l {
		goto bc
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = e4
bc:
	e5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if e5 != l {
		goto bd
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = e6
bd:
	e7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if e7 != l {
		goto be
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = e8
be:
	e9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e9 != l {
		goto bf
	}
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = fa
bf:
	fb = *(*int32)(unsafe.Add(a, _consts[37]))
	if fb != l {
		goto bg
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fc
bg:
	fd = *(*int32)(unsafe.Add(a, _consts[39]))
	if fd != l {
		goto bh
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = fe
bh:
	ff = *(*int32)(unsafe.Add(a, _consts[41]))
	if ff != l {
		goto bi
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = fg
bi:
	fh = *(*int32)(unsafe.Add(a, _consts[43]))
	if fh != l {
		goto M
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = fi
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	js = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = js
	Fn2464(m, b+2304, b+672, b+656, b+640)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 2
	fk = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	Z = base.F64_convert_i32_u(base.B2i32(fk != 7) | base.B2i32(base.I32_trunc_sat_f64_u(k4) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = Z
	cu = float64(0)
	if base.F64_gt(Z, cu)|base.F64_lt(Z, cu) != 0 {
		goto bj
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ju
	aq = Fn3786(m, b+624, 99032, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_s(aq)
	if aq == 0 {
		goto bk
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	Fn3806(m, b+5168, b+608, 170760, 1446992)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bK
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jw
	Fn337(m, b+2720, b+592)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jC
	Fn2464(m, b+5168, b+576, b+560, b+544)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jE
bk:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jG
bj:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = O
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jH
	if 1 < uint64(O+-1) {
		goto bl
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		goto t
	}
N:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(bT+-1) {
		goto bm
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) != 1 {
		goto u
	}
	goto b
ax:
	if bB == 0 {
		goto j
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iN
	eS = Fn3680(m, b+912)
	a = m.M
	if eS != 0 {
		goto b
	}
	goto j
L:
	iT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iU
	Fn3806(m, b+5168, b+864, 100512, 1446848)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = N
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iV
	if 1 < uint64(N+-1) {
		goto bn
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto c
	}
bo:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bD
	goto a9
a8:
	if bC == 0 {
		goto c
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iS
	eU = Fn3680(m, b+880)
	a = m.M
	if eU == 0 {
		goto c
	}
	goto L
bn:
	if N == 0 {
		goto c
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iX
	eW = Fn3680(m, b+848)
	a = m.M
	if eW == 0 {
		goto c
	}
	goto bo
ba:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(an)
	goto bb
t:
	jK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jL
	ar = Fn3786(m, b+512, 99048, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_s(ar)
	if ar == 0 {
		goto bp
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	Fn3806(m, b+2736, b+496, 170760, 1447064)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jN
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 33030144 <= uint32(b+5168) {
		goto O
	}
	fq = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fq-(b+5168)) < 131073 {
		goto O
	}
	Fn1427(m, b+5168)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
O:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bO
	I = base.I32_wrap_i64(jO)
	if I < 6 {
		goto v
	}
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k5) == 0) != 0 {
		goto v
	}
	if I|128 == 195 {
		goto v
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bP
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jQ
	bQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn1765(m, b+5152, b+480, b+464)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
bq:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bR
	bS = 4685124599069802496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jU
	Fn1710(m, b+2704, b+448, b+432)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j0
	Fn2464(m, b+5168, b+416, b+400, b+384)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = j2
bp:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j4
	goto N
bl:
	if O == 0 {
		goto t
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jJ
	fo = Fn3680(m, b+528)
	a = m.M
	if fo != 0 {
		goto N
	}
	goto t
v:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jS
	goto bq
u:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	Fn3806(m, b+5168, b+352, 91008, 1447136)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Q
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j8
	Fn2464(m, b+2688, b+336, b+320, b+304)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = k6
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bY)
	if uint32(base.I32_wrap_i64(bY)) < 3 {
		goto br
	}
	Fn3723(m, n)
	a = m.M
br:
	bZ = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b0
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	kb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kc
	Fn55(m, b+5168, fy, b+288, b+272, b+256)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ke
	as = Fn3786(m, b+240, 99032, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_s(as)
	if as == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(at)
	au = e + at
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(au)+1328)))
	k7 = *(*float64)(unsafe.Add(a, uint32(au)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = k7
	b2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b2
	b3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = b1
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kh
	Fn2466(m, b+5168, b+224, b+208, b+192)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = b5
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[16]))
	av = Fn3674(m, fB, 6)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = av + fD
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(aw))) = fC + 1363
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(av)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if fE == 0 {
		goto W
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kl
	Fn1559(m, b+5168, b+176, 171232, b+160, 1447208, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kn
	fG = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if fG == 0 {
		goto V
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kr
	Fn1559(m, b+5168, b+144, 171216, b+128, 1447280, 1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kt
bs:
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33030144 <= uint32(b+5168) {
		goto P
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fJ-(b+5168)) < 131073 {
		goto P
	}
	Fn1427(m, b+5168)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
P:
	ax = e + fI
	k8 = *(*float64)(unsafe.Add(a, uint32(ax)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = k8
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = b6
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b7
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = b8
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kw
	Fn2466(m, b+5120, b+112, b+96, b+80)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ky
	Fn3806(m, b+5168, b+64, 148928, 1447352)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn3806(m, b+5168, b+48, 162680, 1447424)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b))) = kC
	Fn2464(m, b+5168, b+32, b+16, b)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
bm:
	if bT == 0 {
		goto u
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j6
	fv = Fn3680(m, b+368)
	a = m.M
	if fv != 0 {
		goto b
	}
	goto u
T:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto U
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var dH, b, dI, dJ, dK, dL, g, d, aK, dM, dN, x, dO, dP, dQ, dR int32
	var L, aL, aM, h, N, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, aN, aO, aP, d7, aQ, aR, aS, d8, d9, ea, eb, ec int32
	var aT, ed, aU, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aV, aW int32
	var aX, aY, aZ, ep, eq, er, es, et, eu, a0, a1, ev, y, ew, ex, a2 int32
	var a3, ey, z, ez, eA, eB, a4, a5, eC, A, eD, eE, eF, a6, a7, eG int32
	var B, eH, eI, eJ, a8, a9, ba, eK, eL, eM, eN, eO, O, eP, eQ, eR int32
	var eS, eT, bb, bc, eU, C, eV, eW, bd, be, eX, D, P, eY, eZ, e0 int32
	var bf, bg, bh, e1, e2, e3, e4, bi, bj, bk, e5, e6, e7, e8, e9, bl int32
	var bm, bn, bo, fa, Q, fb, fc, bp, fd, fe, ff, fg, fh, fi, bq, br int32
	var bs, fj, bt, bu, bv, bw, R, E, fk, fl, fm, fn, w, fo, bx, F int32
	var by, fp, fq, G, fr, fs, ft, S, fu, fv, bz, fw, fx, fy, fz, T int32
	var fA, fB, bA, fC, fD, bB, bC, U, H, fE, fF, fG, i, I, bD, fH int32
	var fI, fJ, V, fK, fL, bE, fM, fN, fO, fP, fQ, fR, fS, W, X, Y int32
	var fT int32
	var c, bF, Z, fU, fV, fW, fX, fY, fZ, f0, aa, f1, f2, f3, f4, ab int64
	var f5, f6, f7, f8, f9, j, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, bG, gq, gr, gs, bH, gt, gu, gv, bI, gw, bJ int64
	var gx, gy, bK, bL, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, bM, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, f, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, bN, hi, hj, bO, bP, bQ, ac, hk, bR, hl, hm, bS, bT int64
	var hn, ho, hp, hq, ad, hr, hs, ht, hu, hv, bU, hw, hx, k, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, ae, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bV, bW, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, bX, bY, h9, ia, ib, ic, af, id, ie, ig int64
	var ih, ii, ij, ik, il, im, ag, bZ, in, io, ip, iq, ah, ir, is, it int64
	var iu, iv, J, iw, ix, iy, b0, iz, iA, iB, iC, iD, iE, ai, iF, iG int64
	var iH, b1, b2, iI, iJ, iK, iL, iM, b3, iN, iO, iP, iQ, iR, iS, iT int64
	var aj, iU, iV, iW, iX, iY, ak, iZ, i0, i1, i2, i3, i4, i5, b4, b5 int64
	var i6, i7, b6, b7, i8, i9, al, ja, b8, jb, jc, jd, je, jf, jg, K int64
	var jh, ji, jj, am, jk, jl, jm, jn, jo, jp, jq, jr, an, js, jt, ju int64
	var jv, b9, ca, jw, jx, cb, jy, jz, jA, cc, jB, jC, jD, jE, jF, cd int64
	var ce, cf, jG, jH, cg, jI, jJ, jK, ch, jL, jM, jN, jO, jP, l, jQ int64
	var jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, ci, cj, j3, j4 int64
	var j5, j6, j7, j8, ck, cl, j9, ka, cm, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, km, kn, ao, ko, kp, kq, kr, ks, kt, ku, kv, kw int64
	var kx, ky, kz, kA, kB, ap, kC, kD, kE, kF, kG, cn, co, kH, kI, kJ int64
	var cp, cq, kK, kL, kM, kN, cr, cs, kO, kP, kQ, kR, kS, kT, kU, kV int64
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int64
	var ct, cu, lc, ld, le, lf, lg, lh, cv, cw, li, lj, cx, lk, ll, lm int64
	var ln, lo, lp, aq, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, cy, lA int64
	var lB, lC, lD, lE, lF, lG, cz, cA, lH, cB, cC, lI, lJ, lK, lL, cD int64
	var cE, lM, lN, lO, lP, lQ, lR, lS, lT, ar, lU, lV, lW, lX, lY, lZ int64
	var ma, mb, mc, md, me, mf, mg, mh, cF, mi, mj, mk, ml, mm, mn, cG int64
	var as, mo, mp, mq, mr, ms, mt, mu, mv int64
	var mw, e, mx, my, mz, mA, at, mB, n, mC, mD, mE, mF, cH, cI, o float64
	var cJ, au, cK, p, cL, av, cM, cN, cO, mG, cP, cQ, cR, cS, cT, q float64
	var cU, aw, cV, cW, cX, mH, mI, mJ, cY, cZ, ax, c0, c1, c2, c3, c4 float64
	var ay, c5, c6, c7, az, c8, c9, da, r, db, aA, dc, dd, de, aB, df float64
	var mK, dg, dh, aC, di, aD, dj, dk, dl, s, dm, aE, dn, t, do, aF float64
	var dp, u, dq, aG, dr, mL, mM, ds, mN, dt, du, v, dv, aH, dw, dx float64
	var dy, mO, dz, dA, dB, mP, mQ, mR, dC, mS, mT, mU, mV, dD, mW, mX float64
	var aI, mY, mZ, m0, dE, m1, m2, aJ, m3, m4, dF, dG, m5 float64
	_, _ = dK, e6
	dH = m.G0
	b = dH - 5328
	m.G0 = b
	if 33030144 <= uint32(b+3264) {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dI-(b+3264)) < 131073 {
		goto B
	}
	Fn1427(m, b+3264)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
B:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if bF != 7 {
		goto am
	}
	mw = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(mw) == 0 {
		goto an
	}
am:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	d = g + l2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	e = base.F64_convert_i32_u(l2)
	Z = bF
C:
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fV
	Fn3806(m, b+5312, b+2480, 86328, 1501136)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if fW != 1 {
		goto D
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if base.F64_ne(mx, float64(5)) != 0 {
		goto D
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fY
	Fn3806(m, b+3216, b+2464, 147208, 1501208)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = f0
	my = *(*float64)(unsafe.Add(a, uint32(l10)))
	x = base.I32_trunc_sat_f64_u(my)
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l10)+8)))
	if aa != 7 {
		goto ao
	}
	if x == 0 {
		goto E
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = f1
	mz = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = mz
	if aa != 72 {
		goto ap
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g+x)))
	at = base.F64_convert_i32_u(dO)
	ab = 1
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = at
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if f5 != 1 {
		goto F
	}
	if ab != 1 {
		goto F
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_lt(mB, at) != 0 {
		goto G
	}
E:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if cd == 0 {
		goto ar
	}
	ce = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cf
	jG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cf
	Fn1777(m, b+5312, b+1392, b+1376, -1554927784)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cg
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jI
	if cg == 1 {
		bi = b + 3008
		goto as
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jK
	Fn1523(m, b+2784, b+1360)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bi = b + 2784
as:
	t = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
au:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_s(bk | 32)
	jL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ch
	Fn1559(m, b+5312, b+1344, 48512, b+1328, 1503008, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jP
	l = cd
c:
	e6 = base.B2i32(l != 9)
	if l != 9 {
		goto av
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jR
	Fn1996(m, b+5312, b+1296)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jT
aw:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if jY == 1 {
		bl = b + 3216
		goto ax
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j0
	Fn1523(m, b+5312, b+1280)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bl = b + 5312
ax:
	u = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	bo = int32(uint32(bn)>>2) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(bo)
	if bo == 0 {
		goto aA
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	if fa != 1 {
		goto H
	}
	mL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if base.F64_ne(mL, float64(0)) != 0 {
		goto H
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = j2
I:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kn
	Fn628(m, b+5312, l2, b+1168, b+1152, b+1136)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
aA:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ao
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ko
	if 1 < uint64(ao+-1) {
		goto aB
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) == 1 {
		goto J
	}
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ap
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kC
	if 1 < uint64(ap+-1) {
		goto aC
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto g
	}
h:
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cF
	m3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = m3
	if cF != 1 {
		goto aD
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = mj
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	dF = base.F64_add(m4, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dF
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = uint8(fQ)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = dF
b:
	mm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mn
	Fn3806(m, b+5312, b+32, 149136, 1503800)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cG
	*(*float64)(unsafe.Add(a, uint32(l6))) = dG
	as = cG & 4294967295
	if as != 7 {
		Z = as
		goto C
	}
	if base.I32_trunc_sat_f64_u(dG) != 0 {
		Z = as
		goto C
	}
an:
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS == 0 {
		goto aF
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mr
	W = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X < 6 {
		goto K
	}
	if X&2147483519 == 67 {
		goto K
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(m5) != 0) != 0 {
		Y = W
		goto aG
	}
K:
	Y = b
aG:
	ms = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mt
aH:
	m.G0 = b + 5328
	return
a:
	return
ar:
	Fn3694(m, 42, 85048)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cP
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ho
	Fn627(m, b+3152, b, b+2288)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hq
	Fn3806(m, b+5312, b+2272, 135792, 1501280)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ad
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hr
	if 1 < uint64(ad+-1) {
		goto aI
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = 4607182418800017408
k:
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if k != 9 {
		goto aJ
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hz
	Fn1996(m, b+5312, b+2192)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hB
aK:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if hG == 1 {
		aV = b + 3216
		goto aL
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hI
	Fn1523(m, b+5312, b+2176)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aV = b + 5312
aL:
	q = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	aY = int32(uint32(aX) >> 2)
	aZ = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u((aY ^ -1) & aZ)
	if aY&aZ != 0 {
		goto M
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hK
	Fn3806(m, b+5312, b+2160, 122328, 1501496)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ae
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hL
	if 1 < uint64(ae+-1) {
		goto aO
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto N
	}
O:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hP
	Fn3806(m, b+5312, b+2128, 206552, 1501568)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hQ
	mH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = mH
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hS
	Fn3806(m, b+5312, b+2112, 206552, 1501640)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hT
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = mI
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hV
	Fn3806(m, b+5312, b+2096, 124744, 1501712)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hW
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = mJ
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hY
	Fn3806(m, b+3104, b+2080, 124744, 1501784)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if bW != 1 {
		goto aP
	}
	y = base.B2i32(bV != 1) | base.F64_ne(cY, cZ)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	ax = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ax
	c0 = float64(0)
	if base.F64_gt(ax, c0)|base.F64_lt(ax, c0) != 0 {
		goto aQ
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h4
	Fn3806(m, b+3072, b+2032, 124520, 1501856)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h8
	Fn3806(m, b+3040, b+2016, 124520, 1501928)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if bY != 1 {
		goto aR
	}
	z = base.B2i32(bX != 1) | base.F64_ne(c1, c2)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(z)
aQ:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = af
	id = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = id
	if 1 < uint64(af+-1) {
		goto aS
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto n
	}
P:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ah
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ir
	if 1 < uint64(ah+-1) {
		goto aT
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) != 1 {
		goto o
	}
Q:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iE
M:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ai
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iF
	if 1 < uint64(ai+-1) {
		goto aU
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto R
	}
p:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iT
	Fn3806(m, b+5312, b+1712, 46032, 1502360)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aj
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iU
	if 1 < uint64(aj+-1) {
		goto aV
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto S
	}
T:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i2
	Fn3806(m, b+5312, b+1648, 206552, 1502504)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = i3
	mK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = mK
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i5
	Fn3806(m, b+5312, b+1632, 206552, 1502576)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = b4
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i7
	Fn3806(m, b+5312, b+1616, 121056, 1502648)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b6
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i9
	Fn3806(m, b+5312, b+1600, 121056, 1502720)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = al
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ja
	dg = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if b8 != 1 {
		goto aW
	}
	C = base.B2i32(al != 1) | base.F64_ne(dg, dh)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	aC = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aC
	di = float64(0)
	if base.F64_gt(aC, di)|base.F64_lt(aC, di) != 0 {
		goto aX
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jg
	Fn3806(m, b+5312, b+1552, 122000, 1502792)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = K
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jj
	aD = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	Fn3806(m, b+5312, b+1536, 122000, 1502864)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = am
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aD
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if K != 1 {
		goto aY
	}
	D = base.B2i32(am != 1) | base.F64_ne(aD, dj)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(D)
aX:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jq
	P = b + 3056
aZ:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jr
	an = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = an
	js = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jt
	if 1 < uint64(an+-1) {
		goto a0
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto U
	}
	l = k
	goto c
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ac
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hk
	if base.I32_wrap_i64(ac) != 0 {
		bS = ac
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(x)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bR
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hl
	Fn2157(m, b+3168, b+2304, h)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	bS = hm
a1:
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bT = bS
	cP = mG
	goto L
s:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bQ
	goto d
D:
	gn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gp
	Fn3806(m, b+5312, b+416, 86328, 1503440)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bG
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gq
	if bG != 1 {
		goto V
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_ne(mD, float64(22)) != 0 {
		goto V
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gs
	Fn3806(m, b+5312, b+400, 149152, 1503512)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bH
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gt
	if base.I32_wrap_i64(bH) != 7 {
		goto b
	}
	mE = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(mE) != 0 {
		goto b
	}
V:
	gu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gv
	Fn3806(m, b+5312, b+384, 86328, 1503584)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bI
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gw
	if bI != 1 {
		goto e
	}
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_ne(mF, float64(30)) != 0 {
		goto e
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	if 1 < uint64(bJ+-1) {
		goto a2
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l11)))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto W
	}
e:
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gZ
	Fn3806(m, b+5312, b+224, 146088, 1503728)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = g1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if eb == 6 {
		goto a3
	}
	ec = 0
	aT = Fn3674(m, ec, 6)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = aT + ed
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aU))) = dL + 793
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(aT)
a3:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	Fn631(m, b+3088, b+208, l2, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bN+-1) {
		goto a4
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto X
	}
	goto b
ap:
	f2 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f3
	Fn2465(m, b+5312, b+2448)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	mA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	at = mA
	ab = f4
	goto aq
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	n = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(L) & 255
	aL = base.I32_wrap_i64(aa)
	if aL != 72 {
		goto a5
	}
	if L&255 != 1 {
		goto t
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	h = base.I32_trunc_sat_f64_u(n)
a6:
	if 2147483646 < uint32(h) {
		goto Z
	}
	if base.F64_ne(n, base.F64_convert_i32_u(h)) != 0 {
		goto Z
	}
	N = g + x
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(dS) <= uint32(h) {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dT) <= uint32(h) {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+dU+h<<3)))
	if j == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(j) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = j
	goto d
F:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f9
	dQ = Fn3800(m, b+2432, b+2416)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != -1 {
		goto E
	}
	goto G
u:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	mC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bT = gm
	cP = mC
	goto L
t:
	gi = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gl
	Fn2471(m, b+5312, b+2368, b+2352)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto u
a5:
	if aL&-129 != 67 {
		goto t
	}
	if L&255 != 1 {
		goto t
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gh
	Fn1679(m, b+5312, b+2400, b+2384)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto u
Y:
	if base.F64_gt(n, float64(0)) != 0 {
		goto a8
	}
	aM = 0
a9:
	h = aM
	goto a6
a8:
	aM = -1
	goto a9
Z:
	ga = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gd
	Fn2471(m, b+5312, b+2336, b+2320)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto u
a7:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if d2 == 0 {
		goto ba
	}
	bK = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bL
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	Fn1777(m, b+5312, b+352, b+336, -1554927784)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gC
	if Z != 9 {
		goto bb
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gE
	Fn1996(m, b+5312, b+304)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gG
bc:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if gL == 1 {
		aN = b + 2944
		goto bd
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gN
	Fn1523(m, b+2784, b+288)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aN = b + 2784
bd:
	o = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bf:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if gO == 1 {
		aQ = b + 2928
		goto bg
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gQ
	Fn1523(m, b+2528, b+272)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aQ = b + 2528
bg:
	p = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bi:
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(aS&32 | aP)
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	Fn1559(m, b+5312, b+256, 48512, b+240, 1503656, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gV
	goto b
a2:
	if bJ == 0 {
		goto e
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gy
	d1 = Fn3680(m, b+368)
	a = m.M
	if d1 == 0 {
		goto e
	}
	goto W
ba:
	Fn3694(m, 42, 85048)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gI
	Fn3806(m, b+5312, b+320, 48512, 1694816)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gK
	goto bc
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aO = 0
		goto bj
	}
	cJ = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cJ)), o)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bk
	}
	cK = au
bl:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
bj:
	aP = aO
	goto bf
bk:
	cK = base.F64_add(au, cJ)
	goto bl
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aR = 0
		goto bm
	}
	cL = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cL)), p)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bn
	}
	cM = av
bo:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
bm:
	aS = aR
	goto bi
bn:
	cM = base.F64_add(av, cL)
	goto bo
X:
	bO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bO
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bO
	goto b
a4:
	if bN == 0 {
		goto b
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hj
	ef = Fn3680(m, b+48)
	a = m.M
	if ef == 0 {
		goto b
	}
	goto X
i:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hv
	Fn3806(m, b+3200, b+2240, 135792, 1501352)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(bU+-1) {
		goto bp
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto j
	}
	goto k
aI:
	if ad == 0 {
		goto i
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ht
	ej = Fn3680(m, b+2256)
	a = m.M
	if ej != 0 {
		goto j
	}
	goto i
bp:
	if bU == 0 {
		goto k
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hx
	el = Fn3680(m, b+2224)
	a = m.M
	if el == 0 {
		goto k
	}
	goto j
aJ:
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hD
	Fn3806(m, b+5312, b+2208, 48512, 1501424)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hF
	goto aK
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aW = 0
		goto bq
	}
	cU = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cU)), q)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto br
	}
	cV = aw
bs:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bq:
	aX = aW
	goto aN
br:
	cV = base.F64_add(aw, cU)
	goto bs
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4607182418800017408
	goto M
aO:
	if ae == 0 {
		goto O
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hN
	eq = Fn3680(m, b+2144)
	a = m.M
	if eq == 0 {
		goto O
	}
	goto N
aP:
	a0 = base.I32_wrap_i64(bV)
	a1 = base.I32_wrap_i64(bW)
	if a1&-129 != 67 {
		goto bt
	}
	if a0&-129 == 67 {
		hZ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h0
		h1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = h1
		h2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = h2
		ev = Fn3787(m, b+2064, b+2048)
		a = m.M
		y = base.B2i32(ev == 0)
		goto l
	}
bt:
	if a1 != a0 {
		y = 1
		goto l
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(cY) != base.I32_trunc_sat_f64_u(cZ))
	goto l
aR:
	a2 = base.I32_wrap_i64(bX)
	a3 = base.I32_wrap_i64(bY)
	if a3&-129 != 67 {
		goto bu
	}
	if a2&-129 == 67 {
		h9 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h9
		ia = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ia
		ib = *(*int64)(unsafe.Add(a, uint32(b)+3040))
		*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ib
		ic = *(*int64)(unsafe.Add(a, uint32(b)+3048))
		*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ic
		ey = Fn3787(m, b+2000, b+1984)
		a = m.M
		z = base.B2i32(ey == 0)
		goto m
	}
bu:
	if a3 != a2 {
		z = 1
		goto m
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(c1) != base.I32_trunc_sat_f64_u(c2))
	goto m
n:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ii
	Fn3806(m, b+3056, b+1952, 121056, 1502000)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = im
	Fn3806(m, b+5312, b+1936, 121056, 1502072)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ay
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if bZ != 1 {
		goto bv
	}
	A = base.B2i32(ag != 1) | base.F64_ne(c5, ay)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(A)
	goto P
aS:
	if af == 0 {
		goto n
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ig
	ez = Fn3680(m, b+1968)
	a = m.M
	if ez != 0 {
		goto P
	}
	goto n
bv:
	a4 = base.I32_wrap_i64(ag)
	a5 = base.I32_wrap_i64(bZ)
	if a5&-129 != 67 {
		goto bw
	}
	if a4&-129 == 67 {
		in = *(*int64)(unsafe.Add(a, uint32(b)+3064))
		*(*int64)(unsafe.Add(a, uint32(b)+1928)) = in
		io = *(*int64)(unsafe.Add(a, uint32(b)+3056))
		*(*int64)(unsafe.Add(a, uint32(b)+1920)) = io
		ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ip
		iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iq
		eC = Fn3787(m, b+1920, b+1904)
		a = m.M
		A = base.B2i32(eC == 0)
		goto v
	}
bw:
	if a5 != a4 {
		A = 1
		goto v
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(c5) != base.I32_trunc_sat_f64_u(ay))
	goto v
o:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iv
	Fn3806(m, b+5312, b+1872, 122000, 1502144)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = J
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iy
	az = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	Fn3806(m, b+3024, b+1856, 122000, 1502216)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = az
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if J != 1 {
		goto bx
	}
	B = base.B2i32(b0 != 1) | base.F64_ne(az, c8)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(B)
	goto Q
aT:
	if ah == 0 {
		goto o
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = it
	eD = Fn3680(m, b+1888)
	a = m.M
	if eD != 0 {
		goto Q
	}
	goto o
bx:
	a6 = base.I32_wrap_i64(b0)
	a7 = base.I32_wrap_i64(J)
	if a7&-129 != 67 {
		goto by
	}
	if a6&-129 == 67 {
		iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iA
		iB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
		*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iB
		iC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
		*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iC
		eG = Fn3787(m, b+1840, b+1824)
		a = m.M
		B = base.B2i32(eG == 0)
		goto w
	}
by:
	if a7 != a6 {
		B = 1
		goto w
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(az) != base.I32_trunc_sat_f64_u(c8))
	goto w
bz:
	Fn3694(m, 42, 85048)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if k == 0 {
		goto bz
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b1
	b2 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = b2
	iI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b1
	Fn1777(m, b+3008, b+1792, b+1776, -1554927784)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if iK == 1 {
		a8 = b + 3008
		goto bA
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iM
	Fn1523(m, b+2784, b+1760)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a8 = b + 2784
bA:
	r = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bB
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bC:
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_s(ba | 4)
	iN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b3
	Fn1559(m, b+5312, b+1744, 48512, b+1728, 1502288, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iR
	goto p
aU:
	if ai == 0 {
		goto p
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iH
	eH = Fn3680(m, b+1808)
	a = m.M
	if eH == 0 {
		goto p
	}
	goto R
bB:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		a9 = 0
		goto bD
	}
	db = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), db)), r)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bE
	}
	dc = aA
bF:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
bD:
	ba = a9
	goto bC
bE:
	dc = base.F64_add(aA, db)
	goto bF
S:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iY
	Fn3806(m, b+5312, b+1680, 46032, 1502432)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aB
	if 1 < uint64(ak+-1) {
		goto bG
	}
	df = float64(0)
	O = base.F64_gt(aB, df) | base.F64_lt(aB, df) ^ 1
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(O)
	P = b + 3152
	goto aZ
aV:
	if aj == 0 {
		goto T
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iW
	eM = Fn3680(m, b+1696)
	a = m.M
	if eM == 0 {
		goto T
	}
	goto S
bG:
	if base.B2i32(ak == 0) != 0 {
		O = 1
		goto aa
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i0
	eO = Fn3680(m, b+1664)
	a = m.M
	O = base.B2i32(eO == 0)
	goto aa
aW:
	bb = base.I32_wrap_i64(al)
	bc = base.I32_wrap_i64(b8)
	if bc&-129 != 67 {
		goto bH
	}
	if bb&-129 == 67 {
		jb = *(*int64)(unsafe.Add(a, uint32(b)+3112))
		*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jb
		jc = *(*int64)(unsafe.Add(a, uint32(b)+3104))
		*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jc
		jd = *(*int64)(unsafe.Add(a, uint32(b)+3072))
		*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jd
		je = *(*int64)(unsafe.Add(a, uint32(b)+3080))
		*(*int64)(unsafe.Add(a, uint32(b)+1576)) = je
		eU = Fn3787(m, b+1584, b+1568)
		a = m.M
		C = base.B2i32(eU == 0)
		goto q
	}
bH:
	if bc != bb {
		C = 1
		goto q
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(dg) != base.I32_trunc_sat_f64_u(dh))
	goto q
aY:
	bd = base.I32_wrap_i64(am)
	be = base.I32_wrap_i64(K)
	if be&-129 != 67 {
		goto bI
	}
	if bd&-129 == 67 {
		jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
		*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(b)+3032))
		*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jo
		eX = Fn3787(m, b+1520, b+1504)
		a = m.M
		D = base.B2i32(eX == 0)
		goto r
	}
bI:
	if be != bd {
		D = 1
		goto r
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aD) != base.I32_trunc_sat_f64_u(dj))
	goto r
U:
	if k == 0 {
		goto bJ
	}
	b9 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ca
	jw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ca
	Fn1777(m, b+5312, b+1472, b+1456, -1554927784)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cb
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jy
	if cb == 1 {
		bf = b + 3008
		goto bK
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jA
	Fn1523(m, b+2784, b+1440)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bf = b + 2784
bK:
	s = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bM:
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_s(bh | 32)
	jB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cc
	Fn1559(m, b+5312, b+1424, 48512, b+1408, 1502936, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jF
	l = k
	goto c
a0:
	if an == 0 {
		l = k
		goto c
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jv
	eY = Fn3680(m, b+1488)
	a = m.M
	if eY == 0 {
		l = k
		goto c
	}
	goto U
bJ:
	Fn3694(m, 42, 85048)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bg = 0
		goto bN
	}
	dm = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dm)), s)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bO
	}
	dn = aE
bP:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
bN:
	bh = bg
	goto bM
bO:
	dn = base.F64_add(aE, dm)
	goto bP
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bj = 0
		goto bQ
	}
	do = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), do)), t)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bR
	}
	dp = aF
bS:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
bQ:
	bk = bj
	goto au
bR:
	dp = base.F64_add(aF, do)
	goto bS
av:
	jU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jV
	Fn3806(m, b+5312, b+1312, 48512, 1503080)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jX
	goto aw
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bm = 0
		goto bT
	}
	dq = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dq)), u)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto bU
	}
	dr = aG
bV:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
bT:
	bn = bm
	goto az
bU:
	dr = base.F64_add(aG, dq)
	goto bV
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if Q < 6 {
		goto x
	}
	mM = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mM) == 0) != 0 {
		goto x
	}
	if Q|128 == 195 {
		goto x
	}
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ci
	cj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cj
	j3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	j4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j3
	Fn1765(m, b+5312, b+1264, b+1248)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j6
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = e
	ck = 4684815361424490496
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cl
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cl
	Fn1710(m, b+5312, b+1232, b+1216)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cm
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kb
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	ds = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = base.I64_extend_i32_u(bp) & 255
	if cm != 1 {
		goto ab
	}
	if bp&255 != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 1
	mN = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_add(ds, mN)
	goto I
x:
	j7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j8
	goto bW
ab:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kf
	Fn1974(m, b+5312, b+1200, b+1184)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kh
	goto I
J:
	if l != 9 {
		goto bX
	}
	kr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ks
	Fn1996(m, b+5312, b+1088)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ku
bY:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if kz == 1 {
		bq = b + 3200
		goto bZ
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kB
	Fn1523(m, b+5312, b+1072)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bq = b + 5312
bZ:
	v = *(*float64)(unsafe.Add(a, uint32(bq)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto b0
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(int32(uint32(bs)>>2) & 1)
	goto f
aB:
	if ao == 0 {
		goto f
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kq
	ff = Fn3680(m, b+1120)
	a = m.M
	if ff == 0 {
		goto f
	}
	goto J
bX:
	kv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kw
	Fn3806(m, b+5312, b+1104, 48512, 1503152)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ky
	goto bY
b0:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		br = 0
		goto b2
	}
	dv = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dv)), v)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto b3
	}
	dw = aH
b4:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dw))
b2:
	bs = br
	goto b1
b3:
	dw = base.F64_add(aH, dv)
	goto b4
g:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	if bt == 7 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
	G = bt
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	dB = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(G) & 255
	if G&255 != 72 {
		goto b6
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(dB))+12))
	if fr == 0 {
		goto b7
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cn
	Fn3806(m, b+5312, b+832, 88560, 1503224)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kH
	mP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = mP
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	if ft != 1 {
		goto ad
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if base.F64_ne(mQ, float64(0)) != 0 {
		goto ad
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kJ
ae:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kY
	Fn3806(m, b+2960, b+720, 159616, 1503296)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k8
	Fn3633(m, b+5312, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = la
b8:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lG
	goto h
aC:
	if ap == 0 {
		goto g
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kE
	fj = Fn3680(m, b+1056)
	a = m.M
	if fj != 0 {
		goto h
	}
	goto g
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	mO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	bu = base.I32_trunc_sat_f64_u(mO)
	if bu != 0 {
		goto b9
	}
	dz = float64(1)
ca:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = dz
	if bu != 0 {
		G = 7
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = e
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[1]))))
	R = bv * 12
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	fk = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	if uint32(fk) <= uint32(E) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))) = E + bw
	fl = *(*int32)(unsafe.Add(a, _consts[4]))
	fm = 72
	*(*uint8)(unsafe.Add(a, uint32(fl+int32(uint32(E)>>4)))) = uint8(fm)
	w = E
cc:
	fo = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	F = bx + w
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = fo
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	by = w + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, bx+by, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = 0
	dA = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dA
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 72
	fp = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = uint8(fp)
	Fn3723(m, l2)
	a = m.M
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kG
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	G = fq
	goto ac
b9:
	dz = float64(0)
	goto ca
cb:
	fn = Fn3696(m, bw, 72)
	a = m.M
	w = fn
	goto cc
b6:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cz
	Fn3806(m, b+2928, b+1040, 88560, 1694672)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	if fJ != 1 {
		goto af
	}
	mY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if base.F64_ne(mY, float64(0)) != 0 {
		goto af
	}
	lH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	mZ = *(*float64)(unsafe.Add(a, uint32(l8)))
	ar = lH
	aJ = mZ
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aJ
	lU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lV
	Fn3806(m, b+2880, b+928, 159616, 1694744)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mf
	Fn3633(m, b+5312, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mh
	goto h
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = e
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	if fz != 1 {
		goto ah
	}
	mT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if base.F64_ne(mT, float64(0)) != 0 {
		goto ah
	}
	lb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	mU = *(*float64)(unsafe.Add(a, uint32(l8)))
	aq = lb
	aI = mU
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = aI
	lq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lr
	Fn3806(m, b+5312, b+528, 159616, 1503368)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lt
	bB = 72
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[1]))))
	U = aK * 12
	H = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	fE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if uint32(fE) <= uint32(H) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = H + bC
	fF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(H)>>4)))) = uint8(bB)
	i = H
ce:
	I = g + i
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i + 16
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lv
	Fn3768(m, i, bD, b+512)
	a = m.M
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lx
	Fn3768(m, i, 1, b+496)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lz
	Fn3768(m, i, 2, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(i)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cy
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lC
	Fn1774(m, b+5312, b+464, b+448)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lE
	goto b8
ad:
	S = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if S < 6 {
		goto y
	}
	mR = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mR) == 0) != 0 {
		goto y
	}
	if S|128 == 195 {
		goto y
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cp
	cq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cq
	kK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cp
	Fn1765(m, b+2976, b+816, b+800)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	cr = 4684815361424490496
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cs
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	Fn1710(m, b+2944, b+784, b+768)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	dC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(bz) & 255
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if kQ != 1 {
		goto aj
	}
	if bz&255 != 1 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	mS = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(dC, mS)
	goto ae
y:
	kM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kN
	goto cf
aj:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kU
	Fn1974(m, b+2992, b+752, b+736)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto ae
ah:
	T = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if T < 6 {
		goto z
	}
	mV = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mV) == 0) != 0 {
		goto z
	}
	if T|128 == 195 {
		goto z
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ct
	cu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cu
	lc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ld = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lc
	Fn1765(m, b+5312, b+624, b+608)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lf
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = e
	cv = 4684815361424490496
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cw
	li = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	Fn1710(m, b+5312, b+592, b+576)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cx
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = lk
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(bA) & 255
	if cx != 1 {
		goto ak
	}
	if bA&255 != 1 {
		goto ak
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	aq = 1
	aI = base.F64_add(dD, mW)
	goto ai
z:
	lg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lh
	goto cg
ak:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lo
	Fn1974(m, b+5312, b+560, b+544)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	mX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	aq = lp
	aI = mX
	goto ai
cd:
	fG = Fn3696(m, bC, bB)
	a = m.M
	i = fG
	goto ce
af:
	V = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if V < 6 {
		goto A
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m0) == 0) != 0 {
		goto A
	}
	if V|128 == 195 {
		goto A
	}
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cB
	cC = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cC
	lI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cB
	Fn1765(m, b+2896, b+1024, b+1008)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	cD = 4684815361424490496
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cE
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cE
	Fn1710(m, b+2864, b+992, b+976)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = dE
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = base.I64_extend_i32_u(bE) & 255
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if lO != 1 {
		goto al
	}
	if bE&255 != 1 {
		goto al
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	ar = 1
	aJ = base.F64_add(dE, m1)
	goto ag
A:
	lK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lL
	goto ch
al:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lS
	Fn1974(m, b+5312, b+960, b+944)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	ar = lT
	aJ = m2
	goto ag
aD:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ml
	Fn1514(m, b+5312, b+432)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto aE
aF:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto aH
}
func Fn1431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, cO, b, l, a1, d, e, f, c, a2, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, I, a3, a4, av, ah, cY, cZ, c0, X, a5, J, ai, c1 int32
	var c2, a6, a7, aw, aj, c3, c4, c5, Y, ak, a8, c6, c7, a9, ba, ax int32
	var al, c8, c9, da, Z, am, bb, db, dc, dd, de, bc, df, bd, dg, dh int32
	var be, di, bf, dj, dk, bg, dl, bh, dm, dn, do, dp, dq, dr, ay, bi int32
	var ds, dt, bj, du, az, bk, bl, dv, dw, dx, dy, dz, dA, bm, bn, dB int32
	var dC, bo, aA, aB, aa, bp, dD, dE, bq, dF, br, dG, bs, bt, bu, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aC, bv, dR, dS, bw, dT, aD int32
	var bx, by, dU, dV, dW, dX, dY, bz, an, ao, dZ, j, d0, d1, d2, d3 int32
	var bA, bB, aE, ap, d4, d5, d6, ab, aq, bC, d7, aF, y, K, bD, aG int32
	var d8, d9, ea, bE, eb, ec, ed, ee, ac, ef, eg, eh, ei, n, bF, ar int32
	var bG, bH, aH, bI, L, q, bJ, ej, ek, bK, el, aI, N, z, em, en int32
	var eo, bL, ep, eq, er, es, O, et, bM, bN, g, eu, ev, ew, ex, ey int32
	var bO, as, bP, P, r, i, bQ, ez, eA, bR, eB, ad, eC, aJ, Q, A int32
	var bS, aK, eD, eE, eF, bT, eG, eH, eI, eJ, k, ae, bU, eK, aL, R int32
	var B, bV, aM, eL, eM, eN, bW, eO, eP, eQ, eR, af, eS, aN, bX, bY int32
	var S, T, U, V, eT, eU, aO, aP, aQ, aR, eV, eW, eX, bZ, b0, aS int32
	var b1, b2, eY, aT, eZ, e0, e1, e2, e3, e4 int32
	var h, e5, e6, b3, e7, e8, e9, fa, fb, fc, fd, b4, fe, ff, fg, fh int64
	var u, b5, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, v, b6, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, w, b7, fC, fD, fE, fF, fG, fH int64
	var b8, b9, ca, cb, cc, aU, fI, fJ, fK, fL, fM, fN, fO, fP, aV, fQ int64
	var fR, fS, fT, fU, fV, fW, cd, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var ce, cf, cg, ch, ci, aW, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, x, cj, gr, gs, gt, C int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var ck, cl, gK, cm, gL, gM, gN, gO, gP, gQ, gR, gS, gT, cn, co, gU int64
	var gV, D, cp, cq, gW, cr, gX, at, cs, gY, gZ, E, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, ct, cu, hg, cv int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, cw, cx, hu int64
	var hv, F, cy, cz, hw, cA, hx, hy, hz, au, hA, G, hB, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, cB, cC, hR, cD int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, H, h5, aX int64
	var cE, h6, h7, aY, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, iE, iF, cF int64
	var cG, iG, cH, iH, iI, iJ, iK, cI, iL, s, iM, cJ, iN, iO, iP, cK float64
	var iQ, t, iR, o, iS, iT, iU, iV, iW, iX, ag, iY, cL, p, iZ, cM float64
	var aZ, i0, i1, cN, i2, a0 float64
	_, _, _, _, _, _, _, _, _ = dv, dC, dD, dI, dU, dZ, eg, eC, eT
	W = 0
	cO = m.G0
	b = cO - 23056
	m.G0 = b
	l = 33030144
	a1 = -1
	d = W
	e = W
	f = W
	c = W
	a2 = W
ab:
	if a1 == 1 {
		bu = a2
		goto w
	}
	if uint32(l) <= uint32(b+2560) {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(cP-(b+2560)) < 131073 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+2560)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
x:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = h
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = cR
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
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e6
	cS = *(*int32)(unsafe.Add(a, _consts[64]))
	if cS != 0 {
		cG = float64(73720)
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	cT = Fn1810(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cG = base.F64_convert_i32_u(cT)
ac:
	b3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b3
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b3
	Fn1556(m, b+2312, b+1392, b+1376)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	if base.F64_eq(iG, float64(0)) != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fa = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fd
	Fn2481(m, b+2280, b+1360, b+1344)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2280))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	if base.I32_wrap_i64(b4) != 0 {
		goto ae
	}
	if base.I32_trunc_sat_f64_u(cH) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*float64)(unsafe.Add(a, uint32(l0))) = cH
d:
	m.G0 = b + 23056
	return
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if e4 != 2 {
		goto ai
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iF
	goto d
a:
	eX = int32(m.ExcTag)
	iD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eX == 0 {
		goto aj
	}
	m.ExcPending = 1
ak:
	return
w:
	if bu != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fT = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fW
	Fn2481(m, b+2008, b+976, b+960)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cJ
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cd
	if base.I32_wrap_i64(cd) != 0 {
		goto am
	}
	if base.I32_trunc_sat_f64_u(cJ) == 0 {
		goto an
	}
am:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = dJ + -1
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = iN
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	aO = d
	aP = e
	aQ = f
	aR = c
y:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, _consts[67])) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, _consts[68])) = iA
	eV = *(*int32)(unsafe.Add(a, uint32(b)+2492))
	if eV != 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aR
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iC
	Fn3692(m, b+240)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto ag
ad:
	aV = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aV
	fQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fQ
	if aV == 0 {
		goto ao
	}
	if aV != 7 {
		goto z
	}
	iM = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.I32_trunc_sat_f64_u(iM) != 0 {
		goto z
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1426(m, b+2024)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, _consts[67])) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, _consts[68])) = fS
z:
	dA = 0
	bm = *(*int32)(unsafe.Add(a, _consts[69]))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = dA
	dB = *(*int32)(unsafe.Add(a, _consts[70]))
	if bm < dB {
		br = bn
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	dC = 0
	bo = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	if bo <= aA {
		bp = aA
		goto ap
	}
	aB = aA
aq:
	if aB != 0 {
		goto ar
	}
	aa = 8
as:
	if aa < bo {
		aB = aa
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = aa
	bp = aa
ap:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[71]))
	bq = Fn1423(m, dE, bp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[71])) = bq
	if bq != 0 {
		goto at
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ff
	Fn3806(m, b+2528, b+1328, 368, 1050552)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	I = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	a3 = 72
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[1]))))
	av = I * 12
	ah = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	cY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	if uint32(cY) <= uint32(ah) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2]))) = ah + a4
	cZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(ah)>>4)))) = uint8(a3)
	X = ah
av:
	a5 = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = J + X
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fh
	Fn3768(m, X, a5, b+1312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = u
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(X)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = u
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b5
	Fn1657(m, b+2264, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2272)))
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	fm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fn
	Fn3806(m, b+2200, b+1232, 392, 1050624)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[1]))))
	aw = I * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	if uint32(c3) <= uint32(aj) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2]))) = aj + a7
	c4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(aj)>>4)))) = uint8(a6)
	Y = aj
ax:
	ak = J + Y
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = Y + 16
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fr
	Fn3768(m, Y, a8, b+1216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = v
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2136)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b6
	Fn1657(m, b+2184, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2192)))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fx
	Fn3806(m, b+2120, b+1136, 81168, 1050696)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	a9 = 72
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[1]))))
	ax = I * 12
	al = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	if uint32(c8) <= uint32(al) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2]))) = al + ba
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(al)>>4)))) = uint8(a9)
	Z = al
az:
	am = J + Z
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Z + 16
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fB
	Fn3768(m, Z, bb, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = w
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2056)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b7
	Fn1657(m, b+2104, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2112)))
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2104))
	if uint32(l) <= uint32(b+4608) {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dc-(b+4608)) < 131073 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+4608)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
B:
	de = 4
	bc = J + base.I32_trunc_sat_f64_u(iH)
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, _consts[73])) = df
	if fl == 195 {
		goto aA
	}
	bd = 5
aB:
	*(*int32)(unsafe.Add(a, _consts[74])) = bd
	*(*float64)(unsafe.Add(a, _consts[75])) = base.F64_convert_i32_u(bc + 4)
	if uint32(l) <= uint32(b+6656) {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dg-(b+6656)) < 131073 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+6656)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
C:
	be = J + base.I32_trunc_sat_f64_u(iI)
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, _consts[76])) = di
	if fv == 195 {
		goto aC
	}
	bf = 5
aD:
	*(*int32)(unsafe.Add(a, _consts[77])) = bf
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(be + 4)
	if uint32(l) <= uint32(b+8704) {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dj-(b+8704)) < 131073 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+8704)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
D:
	bg = J + base.I32_trunc_sat_f64_u(iJ)
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, _consts[79])) = dl
	if fF == 195 {
		goto aE
	}
	bh = 5
aF:
	*(*int32)(unsafe.Add(a, _consts[80])) = bh
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(bg + 4)
	iK = *(*float64)(unsafe.Add(a, _consts[82]))
	if uint32(l) <= uint32(b+10752) {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dm-(b+10752)) < 131073 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+10752)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(iK), int32(3))
	a = m.M
	if uint32(l) <= uint32(b+12800) {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(do-(b+12800)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+12800)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	cI = *(*float64)(unsafe.Add(a, _consts[75]))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cI
	iL = *(*float64)(unsafe.Add(a, _consts[83]))
	if uint32(l) <= uint32(b+14848) {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dq-(b+14848)) < 131073 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+14848)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fH
	ay = base.I32_trunc_sat_f64_u(cI)
	bi = b + 1040
	ds = base.I32_trunc_sat_f64_u(iL)
	Fn3822(m, ay)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(bi)))
	b8 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto e
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aG
	}
	ca = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(ca) {
		goto aH
	}
	cb = ca
aI:
	aU = cb
H:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(dw+ay<<3))) = aU
	dx = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*uint8)(unsafe.Add(a, uint32(dx+ay))) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fI = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fI
	fJ = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fL = *(*int64)(unsafe.Add(a, uint32(l1)))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fK
	Fn2484(m, b+2040, b+1024, b+1008, b+992)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto d
au:
	c0 = Fn3696(m, a4, a3)
	a = m.M
	X = c0
	goto av
aw:
	c5 = Fn3696(m, a7, a6)
	a = m.M
	Y = c5
	goto ax
ay:
	da = Fn3696(m, ba, a9)
	a = m.M
	Z = da
	goto az
aA:
	bd = de
	goto aB
aC:
	bf = 4
	goto aD
aE:
	bh = 4
	goto aF
e:
	aU = b8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto H
aG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto e
	}
aJ:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
aK:
	aU = base.I64_extend_i32_u(bl) | -2212217395085312
	goto H
aH:
	cb = 9221120237041090560
	goto aI
I:
	dt = 0
	bj = Fn3674(m, dt, 4)
	a = m.M
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	az = bj + du
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(s, float64(0))
	if uint64(cc) < 4294967296 {
		goto aL
	}
	bk = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bk
	bl = bj
	goto aK
aL:
	bk = 1
	goto aM
A:
	dG = *(*int32)(unsafe.Add(a, _consts[71]))
	bs = dG + br*164 + -164
	bt = b + 1412
	if bt == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = 0
	goto w
at:
	dF = *(*int32)(unsafe.Add(a, _consts[69]))
	br = dF
	goto A
ar:
	aa = aB << 1
	goto as
aN:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = eU + -1
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 2
	aO = S
	aP = T
	aQ = U
	aR = V
	goto y
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gV
	Fn2041(m, b+2544, b+848)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bF = base.I32_trunc_sat_f64_u(iW)
	ar = n + bF
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bG < 1 {
		g = f
		goto aP
	}
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = base.I32_trunc_sat_f64_u(iX)
	aH = n + bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = 0
	q = f
	bJ = bG
aQ:
	if uint32(bJ) <= uint32(L) {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(ej) <= uint32(L) {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	D = *(*int64)(unsafe.Add(a, uint32(n+ek+L<<3)))
	if D == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(D) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
g:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cq
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gW
	if base.I32_wrap_i64(cq) != 0 {
		goto aS
	}
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+1800)) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gX
	Fn2157(m, b+2424, b+832, L)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
aS:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = at
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cs
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = at
	if bI != 72 {
		goto aT
	}
	if at != 1 {
		goto h
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	if base.F64_gt(ag, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) == 0 {
		goto J
	}
	N = q
	z = base.I32_trunc_sat_f64_u(ag)
aU:
	if 2147483646 < uint32(z) {
		goto K
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(z)) != 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(em) <= uint32(z) {
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(en) <= uint32(z) {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	E = *(*int64)(unsafe.Add(a, uint32(n+eo+z<<3)))
	if E == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(E) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = E
j:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cu
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hg
	if base.I32_wrap_i64(cu) != 0 {
		goto aW
	}
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hh
	Fn2157(m, b+1768, b+720, z)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hj
aW:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hl
	O = N
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hr
	Fn1432(m, b+1704, b+704, b+688, b+672)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bM = L + 1
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bM < bN {
		L = bM
		q = O
		bJ = bN
		goto aQ
	}
	g = O
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ht
	Fn1711(m, b+2328, b+656)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	ev = Fn1830(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+2336))
	if ex != 7 {
		goto aX
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2328))
	if ev == base.I32_trunc_sat_f64_u(iY) {
		S = d
		T = e
		U = g
		V = c
		goto b
	}
aX:
	cw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cw
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cw
	ey = Fn3804(m, b+640, b+624)
	a = m.M
	if ey != 0 {
		S = d
		T = e
		U = g
		V = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	bO = Fn3774(m, 81184)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 72
	cL = base.F64_convert_i32_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cL
	as = n + bO
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if bP < 1 {
		S = d
		T = e
		U = g
		V = c
		goto b
	}
	P = 0
	r = d
	i = e
	bQ = bP
aY:
	if uint32(bQ) <= uint32(P) {
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(ez) <= uint32(P) {
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	F = *(*int64)(unsafe.Add(a, uint32(n+eA+P<<3)))
	if F == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(F) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = F
m:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cz
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hw
	if base.I32_wrap_i64(cz) != 0 {
		goto a0
	}
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cA
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hx
	Fn2157(m, b+1656, b+608, P)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hz
a0:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = au
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hA
	p = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = base.B2i32(ad != 72)
	if ad != 72 {
		goto a1
	}
	if au != 1 {
		goto n
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto L
	}
	Q = r
	A = base.I32_trunc_sat_f64_u(p)
a2:
	if 2147483646 < uint32(A) {
		goto M
	}
	if base.F64_ne(p, base.F64_convert_i32_u(A)) != 0 {
		goto M
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = base.I32_trunc_sat_f64_u(iZ)
	aK = n + bS
	eD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(eD) <= uint32(A) {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(eE) <= uint32(A) {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	G = *(*int64)(unsafe.Add(a, uint32(n+eF+A<<3)))
	if G == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(G) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = G
p:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cC
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hR
	if base.I32_wrap_i64(cC) != 0 {
		goto a4
	}
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hS
	Fn2157(m, b+1608, b+496, A)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hU
a4:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hW
	k = Q
	ae = 1
q:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+2416))
	if bU != 33 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hY
	Fn1896(m, b+1544, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h0
	eK = Fn3786(m, b+464, 81240, 8)
	a = m.M
	aZ = base.F64_convert_i32_s(eK)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2392)) = aZ
	if base.F64_eq(aZ, float64(0)) != 0 {
		aN = i
		goto a7
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h4
	if ad != 72 {
		goto a8
	}
	if ae == 0 {
		goto N
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto O
	}
	R = i
	B = base.I32_trunc_sat_f64_u(p)
a9:
	if 2147483646 < uint32(B) {
		goto P
	}
	if base.F64_ne(p, base.F64_convert_i32_u(B)) != 0 {
		goto P
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = base.I32_trunc_sat_f64_u(i0)
	aM = n + bV
	eL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(eL) <= uint32(B) {
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(eM) <= uint32(B) {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	H = *(*int64)(unsafe.Add(a, uint32(n+eN+B<<3)))
	if H == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(H) {
		goto ba
	}
	a0 = base.F64_reinterpret_i64(H)
	aY = 1
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2344)) = a0
	af = R
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iw
	Fn1432(m, b+1432, b+336, b+320, b+304)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aN = af
a7:
	bX = P + 1
	bY = *(*int32)(unsafe.Add(a, uint32(as)))
	if bX < bY {
		P = bX
		r = k
		i = aN
		bQ = bY
		goto aY
	}
	S = k
	T = aN
	U = g
	V = c
	goto b
al:
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = eh + -1
	cn = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 1
	aO = d
	aP = e
	aQ = f
	aR = c
	goto y
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fZ
	Fn1707(m, b+1992, b+944)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto bb
	}
	f0 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f0
	f1 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f1
bc:
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if uint32(l) <= uint32(b+16896) {
		goto R
	}
	dL = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dL-(b+16896)) < 131073 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+16896)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	m.Host.Op(m, base.I32_trunc_sat_f64_u(iP), int32(0))
	a = m.M
	if uint32(l) <= uint32(b+18944) {
		goto S
	}
	dN = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dN-(b+18944)) < 131073 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+18944)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 1
	cK = *(*float64)(unsafe.Add(a, _consts[75]))
	*(*float64)(unsafe.Add(a, uint32(b)+2440)) = cK
	iQ = *(*float64)(unsafe.Add(a, _consts[83]))
	if uint32(l) <= uint32(b+20992) {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(dP-(b+20992)) < 131073 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	Fn1427(m, b+20992)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f5
	aC = base.I32_trunc_sat_f64_u(cK)
	bv = b + 928
	dR = base.I32_trunc_sat_f64_u(iQ)
	Fn3822(m, aC)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(bv)))
	ce = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	cf = ce + -1
	if 3 < uint64(cf) {
		goto s
	}
	switch base.I32_wrap_i64(cf) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bd
	}
	cg = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cg) {
		goto be
	}
	ch = cg
bf:
	aW = ch
U:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(dV+aC<<3))) = aW
	dW = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*uint8)(unsafe.Add(a, uint32(dW+aC))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	f6 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	Fn2484(m, b+1976, b+912, b+896, b+880)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gd
	Fn1707(m, b+1960, b+864)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto aO
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = base.B2i32(ao != 72)
	j = c
	o = float64(0)
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = o
	if ao != 72 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	iS = *(*float64)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(iS))))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(d0)
bi:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if gg != 1 {
		goto V
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if gh != 1 {
		goto V
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_lt(iT, iU) != 0 {
		goto W
	}
	S = d
	T = e
	U = f
	V = j
	goto b
bb:
	f2 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = f2
	f3 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f3
	goto bc
s:
	aW = ce<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto U
bd:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto s
	}
bj:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bk:
	aW = base.I64_extend_i32_u(by) | -2212217395085312
	goto U
be:
	ch = 9221120237041090560
	goto bf
X:
	dS = 0
	bw = Fn3674(m, dS, 4)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = bw + dT
	ci = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(t, float64(0))
	if uint64(ci) < 4294967296 {
		goto bl
	}
	bx = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bx
	by = bw
	goto bk
bl:
	bx = 1
	goto bm
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gf
	Fn2465(m, b+2528, b+288)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto bi
W:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	bA = 72
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[1]))))
	aE = bz * 12
	ap = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	if uint32(d4) <= uint32(ap) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2]))) = ap + bB
	d5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(ap)>>4)))) = uint8(bA)
	ab = ap
bo:
	aq = an + ab
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ab + 16
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gq
	Fn3768(m, ab, bC, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = x
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	Fn1657(m, b+2392, b+208, b+192, b+176, b+160)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2376)) = o
	if ao != 72 {
		goto bp
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	y = base.I32_trunc_sat_f64_u(o)
	K = j
bq:
	if 2147483646 < uint32(y) {
		goto Z
	}
	if base.F64_ne(o, base.F64_convert_i32_u(y)) != 0 {
		goto Z
	}
	iV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = base.I32_trunc_sat_f64_u(iV)
	aG = an + bD
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(d8) <= uint32(y) {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(d9) <= uint32(y) {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	C = *(*int64)(unsafe.Add(a, uint32(an+ea+y<<3)))
	if C == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(C) {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = C
u:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cl
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gK
	if base.I32_wrap_i64(cl) != 0 {
		goto bs
	}
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gL
	Fn2157(m, b+2344, b+48, y)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
bs:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gN
	ac = K
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ac
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gT
	Fn1432(m, b+1832, b+32, b+16, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	j = ac
	o = base.F64_add(o, float64(1))
	goto bg
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gl
	d2 = Fn3800(m, b+272, b+256)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != -1 {
		S = d
		T = e
		U = f
		V = j
		goto b
	}
	goto W
bn:
	d6 = Fn3696(m, bB, bA)
	a = m.M
	ab = d6
	goto bo
t:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ck
	goto u
bp:
	if ao&-129 != 67 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gB
	Fn1679(m, b+1864, b+112, b+96)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gD
	ac = j
	goto v
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	if base.F64_gt(o, float64(0)) != 0 {
		goto bu
	}
	aF = 0
bv:
	y = aF
	K = aF
	goto bq
bu:
	aF = -1
	goto bv
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = K
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gx
	Fn2471(m, b+2360, b+80, b+64)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ac = K
	goto v
br:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = K
		bE = b + 1896
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1896)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = j
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gH
	Fn2471(m, b+1848, b+144, b+128)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gJ
	ac = j
	goto v
f:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cp
	goto g
aR:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
		bK = b + 1816
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto g
i:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ct
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	ha = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hd
	Fn2471(m, b+1720, b+784, b+768)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hf
	O = q
	goto k
aT:
	if bI&-129 != 67 {
		goto h
	}
	if at != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g7
	Fn1679(m, b+1736, b+816, b+800)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g9
	O = q
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	if base.F64_gt(ag, float64(0)) != 0 {
		goto bw
	}
	aI = 0
bx:
	N = aI
	z = aI
	goto aU
bw:
	aI = -1
	goto bx
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g3
	Fn2471(m, b+2376, b+752, b+736)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	O = N
	goto k
aV:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = N
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
		bL = b + 1784
		*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1784)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
l:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cy
	goto m
aZ:
	if F&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
		bR = b + 1672
		*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto m
o:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cB
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hO
	Fn2471(m, b+1560, b+560, b+544)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hQ
	k = r
	ae = base.B2i32(au == 1)
	goto q
a1:
	if ad&-129 != 67 {
		goto n
	}
	if au != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hI
	Fn1679(m, b+1576, b+592, b+576)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hK
	k = r
	ae = 1
	goto q
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	if base.F64_gt(p, float64(0)) != 0 {
		goto by
	}
	aJ = 0
bz:
	Q = aJ
	A = aJ
	goto a2
by:
	aJ = -1
	goto bz
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hE
	Fn2471(m, b+2408, b+528, b+512)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	k = Q
	ae = 1
	goto q
a3:
	if G&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
		bT = b + 1624
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto p
a5:
	if bU == 6 {
		goto bA
	}
	cM = float64(0)
bB:
	aZ = cM
	goto a6
bA:
	cM = float64(1)
	goto bB
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	il = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = io
	Fn2471(m, b+1448, b+416, b+400)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iq
	af = i
	goto r
a8:
	if base.B2i32(ad&-129 == 67)&ae != 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ii
	Fn1679(m, b+1464, b+448, b+432)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ik
	af = i
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	if base.F64_gt(p, float64(0)) != 0 {
		goto bC
	}
	aL = 0
bD:
	R = aL
	B = aL
	goto a9
bC:
	aL = -1
	goto bD
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ib
	Fn2471(m, b+1480, b+384, b+368)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = id
	af = R
	goto r
c:
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = base.F64_convert_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h6
	Fn2157(m, b+1512, b+352, B)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+1512))
	a0 = i2
	aY = h7
	goto Q
ba:
	if H&4398046511104 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	bW = b + 1528
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	cN = i1
	aX = h5
bF:
	if base.I32_wrap_i64(aX) != 0 {
		a0 = cN
		aY = aX
		goto Q
	}
	goto c
bE:
	cN = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	aX = int64(uint64(H)>>43) & 255
	goto bF
aj:
	bZ = int32(iD)
	m.G0 = b
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = b + 1412
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b2 == 0 {
		goto aa
	}
	if b1 == 0 {
		goto aa
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eY == b1 {
		goto bG
	}
	aT = 0
bH:
	if aT != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		e0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
		e1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
		a1 = aT
		d = e1
		e = e2
		f = e0
		c = eZ
		a2 = b0
		goto ab
	}
	Fn21(m, aS, b0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	aT = b2
	goto bH
ai:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto d
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(l-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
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
	Fn1433(m, b+2144, b+48)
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
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(p-(b+2144)) < 131073 {
		goto c
	}
	Fn1427(m, b+2144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[75])) = H
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.B2i32(33030144 <= uint32(b+2144))
	if 33030144 <= uint32(b+2144) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(s-(b+2144)) < 131073 {
		goto d
	}
	Fn1427(m, b+2144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	d = u + base.I32_trunc_sat_f64_u(I)
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[76])) = v
	if E == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(d + 4)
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
	Fn1434(m, b+2144, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, _consts[92]))
	if 33030144 <= uint32(b+2144) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(x-(b+2144)) < 131073 {
		goto e
	}
	Fn1427(m, b+2144)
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
	Fn1435(m, b+2144, b)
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
func Fn1433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, d, z, f, g, A, B, C, D, E, F, G int32
	var c, h, H, I, J, K, i, j, L, N, O, P, Q, R, S, T int64
	var k, U, V, W, X, l, n, o, p, Y, Z, aa, ab, q, r, ac int64
	var ad, ae, af, ag, ah int64
	var ai, e, s, t, u, v float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(x-(b+384)) < 131073 {
		goto e
	}
	Fn1427(m, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto a
	}
f:
	d = base.I32_wrap_i64(h)
	if d != 33 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn1896(m, b+320, b+224)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	z = Fn3786(m, b+208, 26712, 6)
	a = m.M
	e = base.F64_convert_i32_s(z)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	if base.F64_eq(e, float64(0)) != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*int64)(unsafe.Add(a, _consts[93]))
	t = *(*float64)(unsafe.Add(a, _consts[94]))
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto i
	}
	if i != 1 {
		goto c
	}
	if base.F64_eq(s, t) != 0 {
		goto a
	}
c:
	Q = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn2483(m, b+304, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(k+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn1431(m, b+368, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn1511(m, b+352, 2)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	p = 4692296850856738816
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn1777(m, b+288, b+96, b+80, 132808088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn1786(m, b+256, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = 4692296850856738816
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn2509(m, l0, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
k:
	m.G0 = b + 2432
	return
b:
	return
a:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto k
g:
	e = base.F64_convert_i32_u(base.B2i32(2 < uint32(d&-5)) & base.B2i32(d&-129 != 67))
	goto h
i:
	f = base.I32_wrap_i64(i)
	g = base.I32_wrap_i64(j)
	if g&-129 != 67 {
		goto l
	}
	if f&-129 == 67 {
		goto m
	}
l:
	if g != f {
		goto c
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto c
	}
	goto a
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	A = Fn3787(m, b+192, b+176)
	a = m.M
	if A != 0 {
		goto a
	}
	goto c
j:
	if k == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	C = Fn3680(m, b+128)
	a = m.M
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2246(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var da, a, db, dc, dd, de, df, c, K, dg, ay, az, dh, di, dj, dk int32
	var aA, i, aB, W, dl, dm, dn, do, dp, dq, dr, ds, dt, aC, j, aD int32
	var X, du, dv, dw, dx, dy, aE, aF, dz, aG, k, aH, Y, dA, dB, dC int32
	var dD, dE, dF, dG, Z, dH, dI, dJ, aI, aJ, aa, N, dK, dL, dM, dN int32
	var H, dO, aK, O, aL, ab, aM, aN, aO, ac, P, dP, dQ, dR, dS, L int32
	var dT, aP, Q, aQ, aR, dU, dV, dW, dX, dY, dZ, d0, aS, aT, l, aU int32
	var ad, d1, d2, d3, d4, d5, d6, d7, aV, aW, ae, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, aX, aY, af, R, em, en, eo int32
	var ep, I, aZ, eq, S, er, a0, a1, n, a2, ag, es, et, eu, ev, ew int32
	var ex, ey, a3, a4, ah, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, T, a5, U, a6, o, eT, eU int32
	var eV, eW, eX, a7, a8, ai, eY, eZ, e0, e1, e2, e3, aj, e4, e5, e6 int32
	var a9, p, ba, ak, e7, e8, e9, fa, fb, bb, bc, al, fc, fd, fe, ff int32
	var fg, fh, bd, fi, be, q, bf, am, fj, fk, fl, fm, fn, bg, bh, an int32
	var fo, fp, fq, fr, fs, ft, fu, bi, r, bj, ao, fv, fw, fx, fy, fz int32
	var bk, bl, ap, fA, fB, fC, fD, fE, fF, aq, fG, fH, fI, bm, bn, fJ int32
	var h, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ int32
	var f, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, s, gg, gh, gi, gj, gk, gl, gm, gn, bo, bp, bq, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, br, bs, bt, gy, gz, gA, gB, gC, bu, bv int64
	var gD, bw, gE, gF, gG, gH, gI, t, gJ, gK, gL, gM, bx, by, gN, bz int64
	var gO, gP, gQ, bA, bB, gR, gS, gT, gU, u, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, bC, bD, hd, bE int64
	var he, hf, hg, hh, hi, bF, bG, hj, hk, hl, hm, hn, ho, bH, bI, hp int64
	var hq, bJ, bK, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, bL, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, bM int64
	var hS, v, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, h9, ia, bN, bO, ib, bP, ic, id, ie, ig, ih, w, bQ, bR int64
	var ii, ij, ik, il, bS, bT, im, in, io, ip, bU, bV, iq, bW, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, bX, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, bY, iO, x, iP, iQ, iR, iS, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, bZ, b0, i7, b1, i8 int64
	var i9, ja, y, jb, ar, b2, jc, jd, as, b3, b4, je, jf, jg, jh, b5 int64
	var b6, ji, jj, jk, jl, jm, jn, V, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, b7, b8, jE, b9, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, z, jP, jQ, jR, jS, jT, jU, ca, cb, jV int64
	var cc, jW, jX, jY, jZ, j0, A, cd, ce, j1, j2, j3, j4, cf, cg, j5 int64
	var j6, j7, j8, ch, ci, j9, cj, ka, kb, kc, kd, ke, ck, cl, kf, kg int64
	var kh, ki, kj, kk, cm, cn, kl, km, at, kn, co, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, B, kC, kD, kE, kF, kG, kH int64
	var cp, cq, kI, cr, kJ, kK, kL, kM, kN, C, cs, ct, kO, kP, kQ, kR int64
	var cu, cv, kS, kT, kU, kV, cw, cx, kW, cy, kX, kY, kZ, k0, k1, k2 int64
	var k3, D, k4, k5, k6, k7, k8, k9, cz, cA, la, cB, lb, lc, ld, le int64
	var lf, E, cC, cD, lg, lh, li, lj, cE, cF, lk, ll, lm, ln, cG, cH int64
	var lo, cI, lp, lq, lr, ls, lt, lu, lv, F, lw, lx, ly, lz, lA, lB int64
	var cJ, cK, lC, cL, lD, lE, lF, lG, lH, G, cM, cN, lI, lJ, lK, lL int64
	var cO, cP, lM, lN, lO, lP, cQ, cR, lQ, cS, lR, lS, lT, lU, lV, cT int64
	var cU, lW, lX, lY, lZ, l2, l3, cV, cW, l4, l5, au, l6, cX, l7, l8 int64
	var l9, ma, mb, mc, md, me, mf, cY, cZ int64
	var e, mg, mh, mi, mj, c0, c1, J, mk, c2, c3, ml, mm, mn, mo, c4 float64
	var c5, g, mp, mq, mr, ms, mt, mu, mv, mw, mx, c6, my, av, mz, mA float64
	var mB, d, aw, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, c7 float64
	var ax, c8, c9 float64
	_, _ = dg, dU
	da = m.G0
	a = da - 7120
	m.G0 = a
	if 33030144 <= uint32(a+2944) {
		goto Q
	}
	db = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(db-(a+2944)) < 131073 {
		goto Q
	}
	Fn1427(m, a+2944)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
Q:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = 4690119680394788864
	f0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = f1
	Fn3806(m, a+2896, a+2192, 371152, 1707560)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = f3
	Fn2473(m, a+2880, a+2176)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = f5
	Fn2325(m, a+2912, a+2160)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[5]))
	K = *(*int32)(unsafe.Add(b, uint32(a)+2920))
	dg = base.B2i32(K != 72)
	ay = K & -129
	az = 67
	e = float64(0)
az:
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = e
	if K != 72 {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 1
	mg = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	dh = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(mg))))
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(dh)
aB:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if ga != 1 {
		goto R
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if gb != 1 {
		goto R
	}
	mh = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	mi = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	if base.F64_lt(mh, mi) != 0 {
		goto S
	}
aC:
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(aI<<1)+uint32(_consts[1]))))
	aa = aI * 12
	N = *(*int32)(unsafe.Add(b, uint32(aa)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(b, uint32(aa)+uint32(_consts[3])))
	if uint32(dK) <= uint32(N) {
		goto aD
	}
	*(*int32)(unsafe.Add(b, uint32(aa)+uint32(_consts[2]))) = N + aJ
	dL = *(*int32)(unsafe.Add(b, _consts[4]))
	dM = 72
	*(*uint8)(unsafe.Add(b, uint32(dL+int32(uint32(N)>>4)))) = uint8(dM)
	H = N
aE:
	dO = 0
	aK = *(*int32)(unsafe.Add(b, _consts[5]))
	O = aK + H
	*(*int32)(unsafe.Add(b, uint32(O)+12)) = dO
	*(*int32)(unsafe.Add(b, uint32(O)+8)) = 4
	aL = H + 16
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = aL
	*(*int32)(unsafe.Add(b, uint32(O))) = 0
	base.MemoryFill(m, aK+aL, int32(0), int32(32))
	ab = c + H
	aM = 0
	*(*int32)(unsafe.Add(b, uint32(ab))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 72
	c4 = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = c4
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(aN<<1)+uint32(_consts[1]))))
	ac = aN * 12
	P = *(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[2])))
	dP = *(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[3])))
	if uint32(dP) <= uint32(P) {
		goto aF
	}
	*(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[2]))) = P + aO
	dQ = *(*int32)(unsafe.Add(b, _consts[4]))
	dR = 72
	*(*uint8)(unsafe.Add(b, uint32(dQ+int32(uint32(P)>>4)))) = uint8(dR)
	L = P
aG:
	dT = 0
	aP = *(*int32)(unsafe.Add(b, _consts[5]))
	Q = aP + L
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = dT
	*(*int32)(unsafe.Add(b, uint32(Q)+8)) = 4
	aQ = L + 16
	*(*int32)(unsafe.Add(b, uint32(Q)+4)) = aQ
	*(*int32)(unsafe.Add(b, uint32(Q))) = aM
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	aR = c + L
	*(*int32)(unsafe.Add(b, uint32(aR))) = 0
	c5 = base.F64_convert_i32_u(L)
	dU = base.B2i32(33030144 <= uint32(a+5072))
	g = float64(0)
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = g
	hF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = hG
	Fn3806(m, a+5072, a+2096, 371168, 1707632)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bL
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = hH
	if base.I32_wrap_i64(bL) != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	mp = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	dW = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(mp))))
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(dW)
aJ:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if hK != 1 {
		goto T
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if hL != 1 {
		goto T
	}
	mq = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	mr = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_lt(mq, mr) != 0 {
		goto U
	}
aK:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = jO
	Fn2326(m, a+5072, a+2032)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 0
	eS = *(*int32)(unsafe.Add(b, uint32(ab)))
	if eS == 0 {
		goto aL
	}
	T = ab
	d = float64(0)
	a5 = H
	aw = c4
aM:
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = d
	U = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if U != 1 {
		goto aN
	}
	o = base.I32_trunc_sat_f64_u(d)
aO:
	if 2147483646 < uint32(o) {
		goto V
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto V
	}
	eT = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(eT) <= uint32(o) {
		goto d
	}
	eU = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(eU) <= uint32(o) {
		goto d
	}
	eV = *(*int32)(unsafe.Add(b, uint32(T)+4))
	z = *(*int64)(unsafe.Add(b, uint32(c+eV+o<<3)))
	if z == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(z) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = z
e:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cb
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jV
	if base.I32_wrap_i64(cb) != 0 {
		goto aQ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(a5)
	cc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cc
	jW = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = jW
	Fn2157(m, a+5072, a+1984, o)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jY
aQ:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = j0
aR:
	a7 = *(*int32)(unsafe.Add(b, uint32(a)+2872))
	if a7 != 72 {
		goto aS
	}
	mC = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	a8 = base.I32_trunc_sat_f64_u(mC)
	ai = c + a8
	eY = *(*int32)(unsafe.Add(b, uint32(ai)))
	if eY == 0 {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if eZ == 0 {
		goto f
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	A = *(*int64)(unsafe.Add(b, uint32(c+e0)))
	if A == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(A) {
		goto aT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = A
g:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ci
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = j9
	if base.I32_wrap_i64(ci) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(a8)
	cj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cj
	ka = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ka
	Fn2157(m, a+5072, a+1904, 0)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kc
aU:
	kd = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ke
W:
	aj = *(*int32)(unsafe.Add(b, uint32(a)+2856))
	if aj < 6 {
		goto h
	}
	mD = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.B2i32(aj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mD) == 0) != 0 {
		goto h
	}
	if aj|128 == 195 {
		goto h
	}
	ck = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ck
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cl
	kf = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cl
	Fn1765(m, a+5072, a+1888, a+1872)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ki
aV:
	cm = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cm
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cn
	kl = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = km
	Fn1710(m, a+5072, a+1856, a+1840)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = at
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = kn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if co&4294967167 != 67 {
		goto aW
	}
	if at&4294967167 != 67 {
		goto i
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = kr
	Fn3780(m, a+5072, a+1792, a+1776)
	b = m.M
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = kt
X:
	kA = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = kB
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = d
	if U == 0 {
		goto aX
	}
	p = base.I32_trunc_sat_f64_u(d)
aY:
	if 2147483646 < uint32(p) {
		goto Y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto Y
	}
	ba = base.I32_trunc_sat_f64_u(aw)
	ak = c + ba
	e7 = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(e7) <= uint32(p) {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(e8) <= uint32(p) {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	B = *(*int64)(unsafe.Add(b, uint32(c+e9+p<<3)))
	if B == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(B) {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = B
k:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cq
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = kI
	if base.I32_wrap_i64(cq) != 0 {
		goto a0
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(ba)
	cr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cr
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = kJ
	Fn2157(m, a+5072, a+1728, p)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = kL
a0:
	kM = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = kN
a1:
	bb = *(*int32)(unsafe.Add(b, uint32(a)+2872))
	if bb != 72 {
		goto a2
	}
	mG = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	bc = base.I32_trunc_sat_f64_u(mG)
	al = c + bc
	fc = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(fc) < 2 {
		goto l
	}
	fd = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(fd) <= 1 {
		goto l
	}
	fe = *(*int32)(unsafe.Add(b, uint32(al)+4))
	C = *(*int64)(unsafe.Add(b, uint32(c+fe)+8))
	if C == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(C) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = C
m:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cx
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kW
	if base.I32_wrap_i64(cx) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(bc)
	cy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cy
	kX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = kX
	Fn2157(m, a+5072, a+1648, 1)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kZ
a4:
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = k1
Z:
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = k3
	bd = 0
	fi = Fn3786(m, a+1632, bd, bd)
	b = m.M
	if fi != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = d
	if U == 0 {
		goto a5
	}
	q = base.I32_trunc_sat_f64_u(d)
a6:
	if 2147483646 < uint32(q) {
		goto ab
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto ab
	}
	bf = base.I32_trunc_sat_f64_u(aw)
	am = c + bf
	fj = *(*int32)(unsafe.Add(b, uint32(am)))
	if uint32(fj) <= uint32(q) {
		goto n
	}
	fk = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if uint32(fk) <= uint32(q) {
		goto n
	}
	fl = *(*int32)(unsafe.Add(b, uint32(am)+4))
	D = *(*int64)(unsafe.Add(b, uint32(c+fl+q<<3)))
	if D == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(D) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = D
o:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cA
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = la
	if base.I32_wrap_i64(cA) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(bf)
	cB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cB
	lb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = lb
	Fn2157(m, a+5072, a+1584, q)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ld
a8:
	le = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = lf
a9:
	bg = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if bg != 72 {
		goto ba
	}
	mH = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	bh = base.I32_trunc_sat_f64_u(mH)
	an = c + bh
	fo = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(fo) < 2 {
		goto p
	}
	fp = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(fp) <= 1 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(b, uint32(an)+4))
	E = *(*int64)(unsafe.Add(b, uint32(c+fq)+8))
	if E == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(E) {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = E
q:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cH
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lo
	if base.I32_wrap_i64(cH) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(bh)
	cI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cI
	lp = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = lp
	Fn2157(m, a+5072, a+1504, 1)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lr
bc:
	ls = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lt
ac:
	lu = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = lv
	fu = Fn3786(m, a+1488, 560, 4)
	b = m.M
	if fu != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = d
	if U == 0 {
		goto bd
	}
	r = base.I32_trunc_sat_f64_u(d)
be:
	if 2147483646 < uint32(r) {
		goto ad
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto ad
	}
	mI = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	bj = base.I32_trunc_sat_f64_u(mI)
	ao = c + bj
	fv = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(fv) <= uint32(r) {
		goto r
	}
	fw = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(fw) <= uint32(r) {
		goto r
	}
	fx = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	F = *(*int64)(unsafe.Add(b, uint32(c+fx+r<<3)))
	if F == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(F) {
		goto bf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = F
s:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cK
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lC
	if base.I32_wrap_i64(cK) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(bj)
	cL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cL
	lD = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = lD
	Fn2157(m, a+5072, a+1440, r)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lF
bg:
	lG = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = lH
bh:
	bk = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if bk != 72 {
		goto bi
	}
	mJ = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	bl = base.I32_trunc_sat_f64_u(mJ)
	ap = c + bl
	fA = *(*int32)(unsafe.Add(b, uint32(ap)))
	if uint32(fA) < 2 {
		goto t
	}
	fB = *(*int32)(unsafe.Add(b, uint32(ap)+8))
	if uint32(fB) <= 1 {
		goto t
	}
	fC = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	G = *(*int64)(unsafe.Add(b, uint32(c+fC)+8))
	if G == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(G) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = G
u:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cR
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lQ
	if base.I32_wrap_i64(cR) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(bl)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cS
	lR = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = lR
	Fn2157(m, a+5072, a+1360, 1)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lT
bk:
	lU = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lV
ae:
	aq = *(*int32)(unsafe.Add(b, uint32(a)+2808))
	if aq < 6 {
		goto v
	}
	mK = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	if base.B2i32(aq == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mK) == 0) != 0 {
		goto v
	}
	if aq|128 == 195 {
		goto v
	}
	cT = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cT
	cU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cU
	lW = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = lX
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cU
	Fn1765(m, a+5072, a+1344, a+1328)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = lZ
bl:
	cV = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cV
	cW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cW
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l5
	Fn1710(m, a+5072, a+1312, a+1296)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = au
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = l6
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if cX&4294967167 != 67 {
		goto bm
	}
	if au&4294967167 != 67 {
		goto w
	}
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ma
	Fn3780(m, a+5072, a+1248, a+1232)
	b = m.M
bn:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	mN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	cY = mf
	c7 = mN
bo:
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = cY
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = c7
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	ax = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = ax
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	bm = base.I32_trunc_sat_f64_u(c8)
	bn = c + bm
	fJ = *(*int32)(unsafe.Add(b, uint32(bn)))
	if base.F64_lt(ax, base.F64_convert_i32_u(fJ)) != 0 {
		T = bn
		d = ax
		a5 = bm
		aw = c8
		goto aM
	}
aL:
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if cZ&-129 != 67 {
		goto af
	}
	h = base.I32_trunc_sat_f64_u(c9)
	fK = *(*int32)(unsafe.Add(b, _consts[29]))
	if fK != h {
		goto bp
	}
	fL = 0
	*(*int32)(unsafe.Add(b, _consts[30])) = fL
bp:
	fM = *(*int32)(unsafe.Add(b, _consts[31]))
	if fM != h {
		goto bq
	}
	fN = 0
	*(*int32)(unsafe.Add(b, _consts[32])) = fN
bq:
	fO = *(*int32)(unsafe.Add(b, _consts[33]))
	if fO != h {
		goto br
	}
	fP = 0
	*(*int32)(unsafe.Add(b, _consts[34])) = fP
br:
	fQ = *(*int32)(unsafe.Add(b, _consts[35]))
	if fQ != h {
		goto bs
	}
	fR = 0
	*(*int32)(unsafe.Add(b, _consts[36])) = fR
bs:
	fS = *(*int32)(unsafe.Add(b, _consts[37]))
	if fS != h {
		goto bt
	}
	fT = 0
	*(*int32)(unsafe.Add(b, _consts[38])) = fT
bt:
	fU = *(*int32)(unsafe.Add(b, _consts[39]))
	if fU != h {
		goto bu
	}
	fV = 0
	*(*int32)(unsafe.Add(b, _consts[40])) = fV
bu:
	fW = *(*int32)(unsafe.Add(b, _consts[41]))
	if fW != h {
		goto bv
	}
	fX = 0
	*(*int32)(unsafe.Add(b, _consts[42])) = fX
bv:
	fY = *(*int32)(unsafe.Add(b, _consts[43]))
	if fY != h {
		goto af
	}
	fZ = 0
	*(*int32)(unsafe.Add(b, _consts[44])) = fZ
af:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cZ
	*(*float64)(unsafe.Add(b, uint32(l0))) = c9
	m.G0 = a + 7120
	return
a:
	return
aA:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f7
	Fn2465(m, a+5072, a+2144)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = f9
	goto aB
S:
	if base.F64_eq(e, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = e
	if K != 72 {
		goto bw
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	i = base.I32_trunc_sat_f64_u(e)
bx:
	if 2147483646 < uint32(i) {
		goto ah
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto ah
	}
	mj = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	aB = base.I32_trunc_sat_f64_u(mj)
	W = c + aB
	dl = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(dl) <= uint32(i) {
		goto x
	}
	dm = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(dm) <= uint32(i) {
		goto x
	}
	dn = *(*int32)(unsafe.Add(b, uint32(W)+4))
	s = *(*int64)(unsafe.Add(b, uint32(c+dn+i<<3)))
	if s == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(s) {
		goto by
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = s
y:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bv
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gD
	if base.I32_wrap_i64(bv) != 0 {
		goto bz
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(aB)
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bw
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gE
	Fn2157(m, a+2832, a+320, i)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
bz:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = gG
bA:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gI
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 1
	c1 = float64(-1)
	J = base.F64_add(e, c1)
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = J
	if base.F64_gt(J, c1) == 0 {
		goto ai
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	j = base.I32_trunc_sat_f64_u(J)
bB:
	if 2147483646 < uint32(j) {
		goto aj
	}
	if base.F64_ne(J, base.F64_convert_i32_u(j)) != 0 {
		goto aj
	}
	mk = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	aD = base.I32_trunc_sat_f64_u(mk)
	X = c + aD
	du = *(*int32)(unsafe.Add(b, uint32(X)))
	if uint32(du) <= uint32(j) {
		goto z
	}
	dv = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(dv) <= uint32(j) {
		goto z
	}
	dw = *(*int32)(unsafe.Add(b, uint32(X)+4))
	t = *(*int64)(unsafe.Add(b, uint32(c+dw+j<<3)))
	if t == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(t) {
		goto bC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = t
A:
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = by
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gN
	if base.I32_wrap_i64(by) != 0 {
		goto bD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(aD)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bz
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gO
	Fn2157(m, a+2784, a+272, j)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
bD:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gQ
B:
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if bB != 1 {
		goto bE
	}
	if bA != 1 {
		goto b
	}
	if base.F64_ne(c2, c3) != 0 {
		goto b
	}
C:
	e = base.F64_add(e, float64(1))
	goto az
R:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = gf
	dj = Fn3800(m, a+2128, a+2112)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != -1 {
		goto aC
	}
	goto S
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = e
	if K != 72 {
		goto bF
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	k = base.I32_trunc_sat_f64_u(e)
bG:
	if 2147483646 < uint32(k) {
		goto al
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto al
	}
	ml = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	aH = base.I32_trunc_sat_f64_u(ml)
	Y = c + aH
	dA = *(*int32)(unsafe.Add(b, uint32(Y)))
	if uint32(dA) <= uint32(k) {
		goto D
	}
	dB = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(dB) <= uint32(k) {
		goto D
	}
	dC = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	u = *(*int64)(unsafe.Add(b, uint32(c+dC+k<<3)))
	if u == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(u) {
		goto bH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = u
E:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bD
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hd
	if base.I32_wrap_i64(bD) != 0 {
		goto bI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(aH)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	he = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = he
	Fn2157(m, a+5072, a+128, k)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hg
bI:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = hi
F:
	Z = *(*int32)(unsafe.Add(b, uint32(a)+2856))
	if Z < 6 {
		goto G
	}
	mm = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mm) == 0) != 0 {
		goto G
	}
	if Z|128 == 195 {
		goto G
	}
	bF = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bG
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn1765(m, a+5072, a+112, a+96)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hm
bJ:
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bH
	bI = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bH
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hq
	Fn1710(m, a+2816, a+80, a+64)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if bK&4294967167 != 67 {
		goto bK
	}
	if bJ&4294967167 != 67 {
		goto H
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a))) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hu
	Fn3780(m, a+5072, a+16, a)
	b = m.M
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hw
am:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = hE
	goto C
x:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bu
	goto y
bw:
	c0 = base.F64_add(e, float64(-1))
	if ay == az {
		goto bL
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gn
	Fn2471(m, a+5072, a+480, a+464)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = c0
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bp
	bq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bq
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gr
	Fn2471(m, a+5072, a+448, a+432)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gt
	goto B
ag:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bM
	}
	aA = 0
bN:
	i = aA
	goto bx
bM:
	aA = -1
	goto bN
ah:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gj
	Fn2471(m, a+2848, a+352, a+336)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto bA
by:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto y
bL:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gx
	Fn1679(m, a+5072, a+416, a+400)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = c0
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bs
	bt = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bt
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gA
	Fn1679(m, a+5072, a+384, a+368)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gC
	goto B
ai:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bO
	}
	aC = 0
bP:
	j = aC
	goto bB
bO:
	aC = -1
	goto bP
z:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bx
	goto A
aj:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gM
	Fn2471(m, a+2800, a+304, a+288)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto B
bC:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto A
bE:
	aE = base.I32_wrap_i64(bA)
	aF = base.I32_wrap_i64(bB)
	if aF&-129 != 67 {
		goto bQ
	}
	if aE&-129 == 67 {
		goto bR
	}
bQ:
	if aF != aE {
		goto b
	}
	if base.I32_trunc_sat_f64_u(c2) != base.I32_trunc_sat_f64_u(c3) {
		goto b
	}
	goto C
bR:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = gU
	dz = Fn3787(m, a+256, a+240)
	b = m.M
	if dz != 0 {
		goto C
	}
	goto b
D:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bC
	goto E
bF:
	if ay != az {
		goto bS
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g4
	Fn1679(m, a+5072, a+192, a+176)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = g6
	goto F
ak:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bT
	}
	aG = 0
bU:
	k = aG
	goto bG
bT:
	aG = -1
	goto bU
al:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = gY
	Fn2471(m, a+5072, a+160, a+144)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = g0
	goto F
bH:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto E
bS:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ha
	Fn2471(m, a+5072, a+224, a+208)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = hc
	goto F
G:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ho
	goto bJ
H:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hA
	Fn1593(m, a+5072, a+48, a+32)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hC
	goto am
bK:
	if bK != 1 {
		goto H
	}
	if bJ != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	mn = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	mo = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_add(mn, mo)
	goto am
aD:
	dN = Fn3696(m, aJ, 72)
	b = m.M
	H = dN
	goto aE
aF:
	dS = Fn3696(m, aO, 72)
	b = m.M
	L = dS
	goto aG
aI:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = hJ
	Fn2465(m, a+2864, a+2080)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto aJ
U:
	hQ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hR
	Fn3806(m, a+5072, a+1216, 371168, 1707704)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bM
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = g
	aS = base.I32_wrap_i64(bM)
	if aS != 72 {
		goto bV
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto an
	}
	l = base.I32_trunc_sat_f64_u(g)
bW:
	if 2147483646 < uint32(l) {
		goto ao
	}
	if base.F64_ne(g, base.F64_convert_i32_u(l)) != 0 {
		goto ao
	}
	ms = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	aU = base.I32_trunc_sat_f64_u(ms)
	ad = c + aU
	d1 = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(d1) <= uint32(l) {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(d2) <= uint32(l) {
		goto I
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	v = *(*int64)(unsafe.Add(b, uint32(c+d3+l<<3)))
	if v == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(v) {
		goto bX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = v
J:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bO
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ib
	if base.I32_wrap_i64(bO) != 0 {
		goto bY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(aU)
	bP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bP
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ic
	Fn2157(m, a+5072, a+1104, l)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ie
bY:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ih
K:
	aV = *(*int32)(unsafe.Add(b, uint32(a)+2824))
	if aV != 72 {
		goto bZ
	}
	mt = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	aW = base.I32_trunc_sat_f64_u(mt)
	ae = c + aW
	d8 = *(*int32)(unsafe.Add(b, uint32(ae)))
	if d8 == 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if d9 == 0 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	w = *(*int64)(unsafe.Add(b, uint32(c+ea)))
	if w == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(w) {
		goto b0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = w
M:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bV
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = iq
	if base.I32_wrap_i64(bV) != 0 {
		goto b1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(aW)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bW
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ir
	Fn2157(m, a+5072, a+1024, 0)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = it
b1:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = iv
ap:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c5
	if 33030144 <= uint32(a+5072) {
		goto aq
	}
	ee = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(ee-(a+5072)) < 131073 {
		goto aq
	}
	Fn1427(m, a+5072)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
aq:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iz
	Fn2268(m, a+5056, a+1008, a+992)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	if iA != 1 {
		goto ar
	}
	mu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	if base.F64_ne(mu, float64(-1)) != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c5
	if 33030144 <= uint32(a+5072) {
		goto as
	}
	eh = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(eh-(a+5072)) < 131073 {
		goto as
	}
	Fn1427(m, a+5072)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
as:
	ej = *(*int32)(unsafe.Add(b, uint32(aR)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = base.F64_convert_i32_u(ej)
	bX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = bX
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bX
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = iF
	Fn2466(m, a+5040, a+976, a+960, a+944)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = iH
	el = 2
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(aX<<1)+uint32(_consts[1]))))
	af = aX * 12
	R = *(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[2])))
	em = *(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[3])))
	if uint32(em) <= uint32(R) {
		goto b2
	}
	*(*int32)(unsafe.Add(b, uint32(af)+uint32(_consts[2]))) = R + aY
	en = *(*int32)(unsafe.Add(b, _consts[4]))
	eo = 72
	*(*uint8)(unsafe.Add(b, uint32(en+int32(uint32(R)>>4)))) = uint8(eo)
	I = R
b3:
	aZ = 0
	eq = *(*int32)(unsafe.Add(b, _consts[5]))
	S = eq + I
	*(*int32)(unsafe.Add(b, uint32(S)+12)) = aZ
	*(*int32)(unsafe.Add(b, uint32(S)+8)) = el
	*(*int32)(unsafe.Add(b, uint32(S)+4)) = I + 16
	*(*int32)(unsafe.Add(b, uint32(S))) = aZ
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = iJ
	Fn3768(m, I, 0, a+928)
	b = m.M
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = iN
	Fn3806(m, a+5072, a+912, 371168, 1707848)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bY
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = iO
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = g
	a0 = base.I32_wrap_i64(bY)
	if a0 != 72 {
		goto b4
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto at
	}
	n = base.I32_trunc_sat_f64_u(g)
b5:
	if 2147483646 < uint32(n) {
		goto au
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto au
	}
	mv = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	a2 = base.I32_trunc_sat_f64_u(mv)
	ag = c + a2
	es = *(*int32)(unsafe.Add(b, uint32(ag)))
	if uint32(es) <= uint32(n) {
		goto N
	}
	et = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(et) <= uint32(n) {
		goto N
	}
	eu = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	x = *(*int64)(unsafe.Add(b, uint32(c+eu+n<<3)))
	if x == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(x) {
		goto b6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = x
O:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = b0
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = i7
	if base.I32_wrap_i64(b0) != 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(a2)
	b1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b1
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = i8
	Fn2157(m, a+2752, a+800, n)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
b7:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ja
P:
	a3 = *(*int32)(unsafe.Add(b, uint32(a)+2792))
	if a3 != 72 {
		goto b8
	}
	mw = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	a4 = base.I32_trunc_sat_f64_u(mw)
	ah = c + a4
	ez = *(*int32)(unsafe.Add(b, uint32(ah)))
	if uint32(ez) < 2 {
		goto c
	}
	eA = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if uint32(eA) < 2 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	y = *(*int64)(unsafe.Add(b, uint32(c+eB)+8))
	if y == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(y) {
		goto b9
	}
	as = 1
	av = base.F64_reinterpret_i64(y)
av:
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = as
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = av
aw:
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = jn
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = V
	jo = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jo
	jp = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = jp
	Fn2475(m, a+5056, a+704, a+688)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = jr
	Fn3806(m, a+5040, a+672, 370928, 1707776)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jv
	Fn2471(m, a+5072, a+656, a+640)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	if eI != 0 {
		goto ca
	}
	mz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	if base.I32_trunc_sat_f64_u(mz) == 0 {
		goto ax
	}
ca:
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jz
	Fn2471(m, a+5008, a+624, a+608)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	if eK != 0 {
		goto cb
	}
	mA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if base.I32_trunc_sat_f64_u(mA) == 0 {
		goto ax
	}
cb:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = jD
	Fn2471(m, a+4992, a+592, a+576)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ax:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = b7
	Fn3771(m, I, 1, a+560)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = base.F64_convert_i32_u(I)
	mB = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	jE = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2856)))
	if 33030144 <= uint32(a+5072) {
		goto ay
	}
	eM = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(eM-(a+5072)) < 131073 {
		goto ay
	}
	Fn1427(m, a+5072)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
ay:
	b9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = b9
	if jE != 72 {
		goto cc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = 1
	eO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(mB))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = base.F64_convert_i32_u(eO)
cd:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jM
	Fn2466(m, a+5040, a+528, a+512, a+496)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
ar:
	g = base.F64_add(g, float64(1))
	goto aH
T:
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = hP
	dY = Fn3800(m, a+2064, a+2048)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != -1 {
		goto aK
	}
	goto U
I:
	bN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bN
	goto J
bV:
	if aS&-129 != 67 {
		goto ce
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = h2
	Fn1679(m, a+5072, a+1168, a+1152)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = h4
	goto K
an:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cf
	}
	aT = 0
cg:
	l = aT
	goto bW
cf:
	aT = -1
	goto cg
ao:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hW
	Fn2471(m, a+5072, a+1136, a+1120)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = hY
	goto K
bX:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto J
ce:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = h8
	Fn2471(m, a+5072, a+1200, a+1184)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ia
	goto K
L:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bU
	goto M
bZ:
	if aV&-129 != 67 {
		goto ch
	}
	bQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bR
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bR
	Fn1679(m, a+5072, a+1056, a+1040)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = il
	goto ap
b0:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto M
ch:
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bS
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bT
	im = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = in
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bT
	Fn2471(m, a+5072, a+1088, a+1072)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ip
	goto ap
b2:
	ep = Fn3696(m, aY, 72)
	b = m.M
	I = ep
	goto b3
N:
	bZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bZ
	goto O
b4:
	if a0&-129 != 67 {
		goto ci
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = iY
	Fn1679(m, a+5072, a+864, a+848)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = i0
	goto P
at:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cj
	}
	a1 = 0
ck:
	n = a1
	goto b5
cj:
	a1 = -1
	goto ck
au:
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = iS
	Fn2471(m, a+5072, a+832, a+816)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = iU
	goto P
b6:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto O
ci:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i4
	Fn2471(m, a+5072, a+896, a+880)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = i6
	goto P
b8:
	if a3&-129 != 67 {
		goto cl
	}
	b3 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = b4
	je = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b4
	Fn1679(m, a+5072, a+752, a+736)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jh
	goto aw
c:
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(a4)
	b2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = b2
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jc
	Fn2157(m, a+5072, a+720, 1)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	my = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	as = jd
	av = my
	goto av
b9:
	if y&4398046511104 == 0 {
		goto cm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	mx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	ar = jb
	c6 = mx
cn:
	if base.I32_wrap_i64(ar) != 0 {
		as = ar
		av = c6
		goto av
	}
	goto c
cm:
	ar = int64(uint64(y)>>43) & 255
	c6 = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto cn
cl:
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = b6
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = b6
	Fn2471(m, a+5072, a+784, a+768)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jl
	goto aw
cc:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jG
	Fn2465(m, a+5056, a+544)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto cd
aN:
	if base.F64_gt(d, float64(0)) != 0 {
		goto co
	}
	a6 = 0
cp:
	o = a6
	goto aO
co:
	a6 = -1
	goto cp
d:
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ca
	goto e
V:
	jP = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = jS
	Fn1759(m, a+5072, a+2016, a+2000)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jU
	goto aR
aP:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
f:
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ch
	goto g
aS:
	if a7&-129 != 67 {
		goto cq
	}
	cd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = cd
	ce = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ce
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = j2
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ce
	Fn1679(m, a+5072, a+1936, a+1920)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = j4
	goto W
aT:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto g
cq:
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = cf
	cg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cg
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = j6
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cg
	Fn2471(m, a+5072, a+1968, a+1952)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = j8
	goto W
h:
	kj = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = kk
	goto aV
i:
	ku = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = kx
	Fn1593(m, a+5072, a+1824, a+1808)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = kz
	goto X
aW:
	if co != 1 {
		goto i
	}
	if at != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	mE = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	mF = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_add(mE, mF)
	goto X
aX:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cr
	}
	a9 = 0
cs:
	p = a9
	goto aY
cr:
	a9 = -1
	goto cs
j:
	cp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cp
	goto k
Y:
	kC = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = kF
	Fn1759(m, a+5072, a+1760, a+1744)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = kH
	goto a1
aZ:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto k
l:
	cw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cw
	goto m
a2:
	if bb&-129 != 67 {
		goto ct
	}
	cs = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cs
	ct = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ct
	kO = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = kP
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ct
	Fn1679(m, a+5072, a+1680, a+1664)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = kR
	goto Z
a3:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
ct:
	cu = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cu
	cv = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cv
	kS = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cv
	Fn2471(m, a+5072, a+1712, a+1696)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = kV
	goto Z
a5:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cu
	}
	be = 0
cv:
	q = be
	goto a6
cu:
	be = -1
	goto cv
n:
	cz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cz
	goto o
ab:
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = k7
	Fn1759(m, a+5072, a+1616, a+1600)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = k9
	goto a9
a7:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto o
p:
	cG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cG
	goto q
ba:
	if bg&-129 != 67 {
		goto cw
	}
	cC = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = cC
	cD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = cD
	lg = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = lh
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cD
	Fn1679(m, a+5072, a+1536, a+1520)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lj
	goto ac
bb:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto q
cw:
	cE = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cE
	cF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cF
	lk = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cF
	Fn2471(m, a+5072, a+1568, a+1552)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = ln
	goto ac
bd:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cx
	}
	bi = 0
cy:
	r = bi
	goto be
cx:
	bi = -1
	goto cy
r:
	cJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cJ
	goto s
ad:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = lz
	Fn1759(m, a+5072, a+1472, a+1456)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = lB
	goto bh
bf:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto s
t:
	cQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cQ
	goto u
bi:
	if bk&-129 != 67 {
		goto cz
	}
	cM = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cM
	cN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cN
	lI = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = lJ
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cN
	Fn1679(m, a+5072, a+1392, a+1376)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lL
	goto ae
bj:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto u
cz:
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cO
	cP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cP
	lM = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = lN
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cP
	Fn2471(m, a+5072, a+1424, a+1408)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = lP
	goto ae
v:
	l2 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = l2
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = l3
	goto bl
w:
	mb = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = me
	Fn1593(m, a+5072, a+1280, a+1264)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bn
bm:
	if cX != 1 {
		goto w
	}
	if au != 1 {
		goto w
	}
	mL = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	mM = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	cY = 1
	c7 = base.F64_add(mL, mM)
	goto bo
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	e = Fn3653(m, l0, l1, l2)
	c = m.M
	m.G0 = a + b
	return e
}

package p98

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p97"
	"unsafe"
)

func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var d4, b, d5, d6, d7, d8, d9, aO, c, r, ea, s, ad, eb, aP, aQ int32
	var aR, ec, ed, ee, aS, t, ef, u, ae, eg, aT, aU, aV, eh, ei, ej int32
	var ek, el, aW, v, em, w, af, en, aX, aY, aZ, eo, ep, eq, er, es int32
	var et, a0, x, eu, y, ag, ev, a1, a2, a3, ew, a4, ex, z, ey, a5 int32
	var ez, eA, eB, a6, A, eC, B, ah, eD, a7, a8, a9, eE, ba, eF, eG int32
	var eH, bb, C, eI, D, ai, eJ, bc, bd, be, eK, eL, eM, eN, eO, eP int32
	var eQ, bf, eR, eS, eT, eU, eV, eW, bg, eX, eY, E, eZ, e0, e1, e2 int32
	var bh, e3, e4, e5, e6, e7, e8, e9, fa, fb, bi, fc, bj, bk, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, F, fm, bl, fn, fo, fp, fq, aj, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, G, fB, bm, fC, fD, H, fE int32
	var fF, fG, bn, ak, e, bo, fH, fI, fJ, al, fK, fL, fM, bp, fN, fO int32
	var fP, i, fQ, bq, I, fR, J, am, fS, br, bs, bt, fT, fU, fV, fW int32
	var fX, K, L, N, O, P, Q, R, fY, fZ int32
	var d, bu, bv, j, bw, bx, an, by, bz, ao, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ap, aq, ga, gb, gc, gd, bA, ge, gf, gg, gh, gi int64
	var gj, gk, gl, ar, as, gm, gn, gp, gq, bB, gr, gs, gt, gu, bC, gv int64
	var gw, gx, gy, gz, gA, gB, gC, bD, bE, gD, gE, gF, gG, bF, bG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, bH, bI, gP, gQ, gR, gS, gT, gU, bJ int64
	var bK, bL, gV, gW, gX, gY, gZ, g0, bM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bN, bO, bP, hk int64
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var at, au, hB, hC, hD, hE, hF, hG, hH, hI, bQ, hJ, hK, hL, hM, bR int64
	var hN, hO, hP, hQ, hR, hS, bS, hT, hU, hV, hW, hX, hY, hZ, h0, bT int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, bU, bV, ie int64
	var ig, ih, ii, ij, ik, bW, il, im, in, io, ip, iq, ir, is, it, bX int64
	var S, iu, iv, iw, av, ix, iy, iz, bY, bZ, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, b0, b1, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, b2, b3, i0, i1, i2, i3, i4, i5, b4, i6 int64
	var i7, i8, i9, b5, ja, jb, b6, b7, jc, jd, b8, je, jf, jg, jh, b9 int64
	var ca, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, cb, cc, ju int64
	var jv, cd, jw, jx, ce, cf, cg, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, ch, ci, jL, jM, jN, jO, jP, jQ, jR, jS, jT, cj int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, ck, kc, kd, ke, cl, cm, T, kf, kg, kh, ki, kj, kk, cn int64
	var co, kl, km, kn, ko, kp, kq, U, kr, ks, kt, ku, kv, kw, cp, cq int64
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var kN, kO, cr, kP, kQ, kR, cs, ct, kS, kT, kU, kV, kW, kX, cu, kY int64
	var cv, cw, kZ, k0, cx, cy, aw, ax, g, k1, k2, k3, h, cz, cA, k4 int64
	var k5, k6, k7, k8, cB, cC, k9, cD, la, lb, lc, ld, le, lf, k, ay int64
	var lg, lh, li, lj, lk, ll, lm, ln, cE, cF, cG, cH, cI, lo, az, cJ int64
	var cK, cL, cM, lp, aA, cN, cO, cP, lq, aB, cQ, cR, cS, lr, aC, cT int64
	var cU, cV, ls, aD, cW, cX, cY, cZ, lt, aE, lu, lv, lw, lx, ly, lz int64
	var c0, lA, lB, lC, lD, lE, lF, c1, c2, c3, lG, lH, c4, c5, c6, c7 int64
	var lI, aF, lJ, lK, c8, c9, da, db, lL, aG, lM, lN, dc, dd, de, df int64
	var lO, aH, lP, lQ, dg, dh, di, dj, lR, aI, lS, lT, dk, dl, dm, dn int64
	var lU, aJ, lV, lW, do, dp, dq, dr, lX, aK, lY, lZ, ds, dt, du, dv int64
	var ma, aL, mb, mc, md, me, mf, mg, mh, mi, mj, mk, dw int64
	var ml, mm, dx, dy, mn, mo, dz, dA, dB, dC, mp, mq, mr, ms, mt, mu float64
	var mv, dD, mw, mx, my, mz, mA, mB, dE, dF, dG, dH, mC, mD, dI, mE float64
	var dJ, dK, V, dL, aM, dM, dN, dO, mF, aN, dP, dQ, dR, mG, mH, mI float64
	var mJ, mK, mL, mM, mN, mO, mP, dS, dT, mQ, f, dU, mR, mS, l, n float64
	var o, p, q, dV, dW, W, mT, dX, X, mU, dY, Y, mV, dZ, Z, mW float64
	var d0, aa, mX, d1, ab, mY, d2, ac, mZ, d3 float64
	d4 = m.G0
	b = d4 - 5232
	m.G0 = b
	if 33030144 <= uint32(b+3168) {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d5-(b+3168)) < 131073 {
		goto y
	}
	Fn8678(m, b+3168)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
y:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(bu) != 0 {
		j = bu
		goto au
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4634204016564240384
	j = bv
au:
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(bw) != 0 {
		an = bw
		goto av
	}
	bx = 2
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	an = bx
av:
	by = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(by) != 0 {
		ao = by
		goto aw
	}
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	ao = bz
aw:
	d7 = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if d7 != 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
ax:
	d8 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	if d8 != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
ay:
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f1
	Fn10157(m, b+3136, b+2432, 97528, 3111432)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f5
	aO = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ml = *(*float64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 7 {
		goto az
	}
	r = aO
aA:
	if r == 0 {
		s = aO
		goto aB
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ea
aB:
	if s == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[2])))
	if int32(uint32(ad)>>16) != s {
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aP = c + eb
	aQ = ad & 65535
	aR = aQ << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f7
	mm = *(*float64)(unsafe.Add(a, uint32(aP+aR+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mm
aC:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aq
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gd
	Fn9870(m, b+2848, b+2400, b+2384, b+2368)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(bA+-1) {
		goto aD
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto e
	}
b:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	m.G0 = b + 5232
	return
a:
	return
az:
	r = base.I32_trunc_sat_f64_u(ml)
	goto aA
z:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f9
	Fn9162(m, b+5216, b+2416, 106192, 3111504)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aC
e:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = gh
	aS = 0
	mn = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto aE
	}
	t = aS
aF:
	if t == 0 {
		u = aS
		goto aG
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ef
aG:
	if u == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[5])))
	if int32(uint32(ae)>>16) != u {
		goto A
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aT = c + eg
	aU = ae & 65535
	aV = aU << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gj
	mo = *(*float64)(unsafe.Add(a, uint32(aT+aV+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mo
aH:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = as
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gq
	Fn9870(m, b+3088, b+2320, b+2304, b+2288)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bB+-1) {
		goto aI
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		goto f
	}
B:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bC+-1) {
		goto aJ
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto C
	}
c:
	dD = *(*float64)(unsafe.Add(a, uint32(l5)))
	if j != 1 {
		goto aK
	}
	if base.F64_ne(dD, float64(64)) != 0 {
		goto g
	}
	goto b
aD:
	if bA == 0 {
		goto e
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gf
	ee = Fn10003(m, b+2352)
	a = m.M
	if ee != 0 {
		goto b
	}
	goto e
aE:
	t = base.I32_trunc_sat_f64_u(mn)
	goto aF
A:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gl
	Fn9162(m, b+5216, b+2336, 106520, 3111576)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto aH
aL:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hu
	eH = Fn10129(m, b+1840, 102208, 10)
	a = m.M
	if eH == 0 {
		goto aM
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hw
	bb = 0
	mz = *(*float64)(unsafe.Add(a, uint32(l2)))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hx == 7 {
		goto aN
	}
	C = bb
aO:
	if C == 0 {
		D = bb
		goto aP
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eI
aP:
	if D == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[6])))
	if int32(uint32(ai)>>16) != D {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bc = c + eJ
	bd = ai & 65535
	be = bd << 3
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hy
	mA = *(*float64)(unsafe.Add(a, uint32(bc+be+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mA
aQ:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = au
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hI
	Fn9933(m, b+5216, b+1808, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 0 {
		goto E
	}
	if bQ != 7 {
		goto aR
	}
	mB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(mB) == 0 {
		goto E
	}
aR:
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hK
	Fn10157(m, b+5216, b+1728, 368, 3112296)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hM
	bR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bR+-1) {
		goto aS
	}
	dE = *(*float64)(unsafe.Add(a, uint32(l6)))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto F
	}
	goto b
f:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gu
	ek = Fn10129(m, b+2256, 101888, 16)
	a = m.M
	if ek == 0 {
		goto aL
	}
	goto B
aI:
	if bB == 0 {
		goto f
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gs
	ej = Fn10003(m, b+2272)
	a = m.M
	if ej != 0 {
		goto B
	}
	goto f
C:
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = gy
	aW = 0
	mp = *(*float64)(unsafe.Add(a, uint32(l2)))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gz == 7 {
		goto aT
	}
	v = aW
aU:
	if v == 0 {
		w = aW
		goto aV
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = em
aV:
	if w == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[7])))
	if int32(uint32(af)>>16) != w {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aX = c + en
	aY = af & 65535
	aZ = aY << 3
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gA
	mq = *(*float64)(unsafe.Add(a, uint32(aX+aZ+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mq
aW:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bD
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gE
	Fn10157(m, b+3072, b+2208, 128032, 3111720)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gG
	Fn10157(m, b+3056, b+2192, 128016, 3111792)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bF
	bG = 4688382589461856256
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bF
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gJ
	Fn9876(m, b+5216, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gO
	Fn10157(m, b+5216, b+2112, 97528, 3111864)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bH
	et = Fn10129(m, b+2096, 97912, 20)
	a = m.M
	if et != 0 {
		goto c
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gQ
	a0 = 0
	mr = *(*float64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gR == 7 {
		goto aX
	}
	x = a0
aY:
	if x == 0 {
		y = a0
		goto aZ
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eu
aZ:
	if y == 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[8])))
	if int32(uint32(ag)>>16) != y {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a1 = c + ev
	a2 = ag & 65535
	a3 = a2 << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gS
	ms = *(*float64)(unsafe.Add(a, uint32(a1+a3+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ms
a0:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l1)
	a4 = c + l1
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+144)))
	mt = *(*float64)(unsafe.Add(a, uint32(a4)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bL
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gV
	Fn10157(m, b+3024, b+2064, 235752, 3112008)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gZ
	mu = *(*float64)(unsafe.Add(a, uint32(l4)))
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+2976, 2)
	a = m.M
	mv = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	z = c + base.I32_trunc_sat_f64_u(mv)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(g0)
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = mu
	ey = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ey)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if a5 != 0 {
		goto a1
	}
	ez = Fn10115(m, 270056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(ez)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bM
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g3
	Fn9394(m, b+5216, b+2048, 2215032, b+2032)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
a2:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g6
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hd
	Fn9933(m, b+5216, b+2016, b+2000, b+1984, b+1968, b+1952)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto c
aJ:
	if bC == 0 {
		goto c
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gw
	el = Fn10003(m, b+2240)
	a = m.M
	if el == 0 {
		goto c
	}
	goto C
aT:
	v = base.I32_trunc_sat_f64_u(mp)
	goto aU
G:
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gC
	Fn9162(m, b+5216, b+2224, 265360, 3111648)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aW
aX:
	x = base.I32_trunc_sat_f64_u(mr)
	goto aY
H:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gU
	Fn9162(m, b+5216, b+2080, 245448, 3111936)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto a0
a1:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(a5)
	goto a2
g:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hf
	a6 = 0
	mw = *(*float64)(unsafe.Add(a, uint32(l2)))
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hg == 7 {
		goto a3
	}
	A = a6
a4:
	if A == 0 {
		B = a6
		goto a5
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eC
a5:
	if B == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[10])))
	if int32(uint32(ah)>>16) != B {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a7 = c + eD
	a8 = ah & 65535
	a9 = a8 << 3
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hh
	mx = *(*float64)(unsafe.Add(a, uint32(a7+a9+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mx
a6:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(l1)
	ba = c + l1
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+144)))
	my = *(*float64)(unsafe.Add(a, uint32(ba)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bP
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hk
	Fn10157(m, b+3040, b+1920, 235928, 3112152)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hn
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hs
	Fn9876(m, b+5216, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
aK:
	if base.I32_wrap_i64(j) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dD) == 64 {
		goto b
	}
	goto g
a3:
	A = base.I32_trunc_sat_f64_u(mw)
	goto a4
I:
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hj
	Fn9162(m, b+5216, b+1936, 245448, 3112080)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a6
h:
	mh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = mk
	Fn9887(m, b+5216, b+1552, b+1536)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto b
a7:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(c0+-1) {
		goto a8
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) == 1 {
		goto J
	}
	goto b
E:
	Fn10017(m, 42, 96968)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ib
	eT = Fn10129(m, b+1520, 104024, 11)
	a = m.M
	if eT == 0 {
		goto K
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = id
	Fn10157(m, b+5216, b+1504, 97528, 3112512)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bU
	eV = Fn10129(m, b+1488, 98424, 11)
	a = m.M
	if eV == 0 {
		goto K
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ii
	Fn10155(m, b+3120, b+1472, 245448, 3112584, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(l1)
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ik
	bg = c + l1
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+144)))
	mD = *(*float64)(unsafe.Add(a, uint32(bg)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bW
	il = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = il
	Fn10157(m, b+3040, b+1456, 238352, 3112656)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = io
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = it
	Fn9876(m, b+5216, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	dI = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dI
	E = c + l1
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(E)+880)))
	mE = *(*float64)(unsafe.Add(a, uint32(E)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = mE
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iw
	Fn9870(m, b+2960, b+1376, b+1360, b+1344)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = av
	ix = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ix
	if 1 < uint64(av+-1) {
		goto a9
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l9)))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) != 1 {
		goto i
	}
L:
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iZ
	Fn10155(m, b+5216, b+1152, 245320, 3113088, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b2
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i5
	b4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(b4+-1) {
		goto ba
	}
	dN = *(*float64)(unsafe.Add(a, uint32(l8)))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto j
	}
M:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(b8+-1) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	aN = float64(0)
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bj = base.F64_gt(dP, aN) | base.F64_lt(dP, aN)
	if bj != 0 {
		goto bc
	}
	dQ = float64(1)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = dQ
	if bj == 0 {
		goto k
	}
N:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jk
	jo = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jt
	Fn9924(m, b+2944, b+1040, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cb
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cb
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jv
	fg = Fn10154(m, b+944, b+928)
	a = m.M
	if fg != 0 {
		goto b
	}
	cd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cd
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jx
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cd
	fh = Fn10154(m, b+912, b+896)
	a = m.M
	if fh == 0 {
		goto be
	}
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cf
	cg = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cg
	jy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cf
	fi = Fn10154(m, b+880, b+864)
	a = m.M
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(E)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jA
	mG = *(*float64)(unsafe.Add(a, uint32(E)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = mG
	if fi == 0 {
		goto bf
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jC
	Fn10157(m, b+3072, b+848, 235712, 3113376)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = dI
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jK
	Fn10155(m, b+5216, b+816, 245448, 3113520, 1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ch
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jQ
	Fn9120(m, b+5216, 2)
	a = m.M
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jS
	mH = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	F = c + base.I32_trunc_sat_f64_u(mH)
	mI = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = mI
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(jT)
	fm = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(fm)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if bl != 0 {
		goto bh
	}
	fn = Fn10115(m, 270104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(fn)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jW
	Fn9394(m, b+5216, b+800, 2215104, b+784)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
bi:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jZ
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j6
	Fn9933(m, b+5216, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
aN:
	C = base.I32_trunc_sat_f64_u(mz)
	goto aO
D:
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hA
	Fn9162(m, b+5216, b+1824, 270080, 3112224)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aQ
F:
	hP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hS
	Fn9886(m, b+2800, b+1696, b+1680)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(bS+-1) {
		goto bj
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto O
	}
	goto h
aS:
	if bR == 0 {
		goto b
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hO
	eN = Fn10003(m, b+1712)
	a = m.M
	if eN == 0 {
		goto b
	}
	goto F
O:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hY
	Fn10155(m, b+3120, b+1648, 245448, 3112368, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(l1)
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = h0
	bf = c + l1
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+144)))
	mC = *(*float64)(unsafe.Add(a, uint32(bf)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bT
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h1
	Fn10157(m, b+3040, b+1632, 236768, 3112440)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h4
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h9
	Fn9876(m, b+5216, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto b
bj:
	if bS == 0 {
		goto h
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hU
	eP = Fn10003(m, b+1664)
	a = m.M
	if eP == 0 {
		goto h
	}
	goto O
i:
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bY
	bZ = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bZ
	iA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bY
	e1 = Fn10154(m, b+1312, b+1296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	if e1 != 0 {
		goto bk
	}
	V = float64(1)
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = V
	dL = float64(0)
	if base.F64_gt(V, dL)|base.F64_lt(V, dL) != 0 {
		goto bm
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iD
	Fn10157(m, b+3104, b+1280, 97528, 3112728)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iF
	bh = Fn10129(m, b+1264, 98904, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_s(bh)
	if bh == 0 {
		goto bn
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iH
	Fn10157(m, b+3056, b+1248, 129200, 3112800)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iJ
	Fn10157(m, b+5216, b+1232, 97528, 3112872)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b0
	e5 = Fn10129(m, b+1216, 102504, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	aM = base.F64_convert_i32_s(e5)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = aM
	dM = float64(0)
	if base.F64_gt(aM, dM)|base.F64_lt(aM, dM) != 0 {
		goto bo
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iL
	Fn10157(m, b+3008, b+1200, 129200, 3112944)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iN
	Fn10157(m, b+2992, b+1184, 97528, 3113016)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iP
	e8 = Fn10129(m, b+1168, 102424, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_s(e8)
bo:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iR
bn:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iT
bm:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l9))) = iV
	goto L
a9:
	if av == 0 {
		goto i
	}
	iy = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iz
	e0 = Fn10003(m, b+1328)
	a = m.M
	if e0 != 0 {
		goto L
	}
	goto i
bk:
	V = float64(0)
	goto bl
j:
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i9
	Fn10157(m, b+3024, b+1120, 207456, 3113160)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if b5 != 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 0
P:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jd
	goto M
ba:
	if b4 == 0 {
		goto j
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i7
	fa = Fn10003(m, b+1136)
	a = m.M
	if fa != 0 {
		goto M
	}
	goto j
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	bi = base.B2i32(b5 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(mF) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bi)
	if bi != 1 {
		goto P
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jb
	Fn10157(m, b+5216, b+1104, 244688, 3113232)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = b6
	goto P
k:
	jg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jh
	Fn10157(m, b+5216, b+1072, 97528, 3113304)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
	fe = Fn10129(m, b+1056, 97912, 20)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_s(fe)
	goto N
bb:
	if b8 != 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 4607182418800017408
	goto k
bc:
	dQ = aN
	goto bd
bq:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jf
	bk = Fn10003(m, b+1088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	if bk != 0 {
		goto br
	}
	dR = float64(1)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = dR
	if bk != 0 {
		goto N
	}
	goto k
br:
	dR = float64(0)
	goto bs
be:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if j7&4294967167 != 67 {
		goto bt
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kb
	fq = Fn10129(m, b+480, 102344, 23)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_s(fq)
Q:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kH
	fz = Fn10129(m, b+464, 97744, 12)
	a = m.M
	if fz != 0 {
		goto bu
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kJ
	fA = Fn10129(m, b+448, 104040, 13)
	a = m.M
	if fA == 0 {
		H = l4
		goto R
	}
bu:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kL
	Fn9120(m, b+5216, 2)
	a = m.M
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kN
	mK = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	G = c + base.I32_trunc_sat_f64_u(mK)
	mL = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = mL
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(kO)
	fB = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(fB)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if bm != 0 {
		goto bv
	}
	fC = Fn10115(m, 270128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(fC)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kR
	Fn9394(m, b+5216, b+432, 2215176, b+416)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	H = b + 3104
R:
	cs = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ct
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kS
	Fn9878(m, b+2864, b+400, b+384)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kX
	Fn8719(m, b+5216, b+368)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	mM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_eq(mM, float64(0)) != 0 {
		goto a7
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cu
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kY
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cv
	cw = cu & 4294967295
	if cw == 72 {
		goto bw
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k0
	Fn9115(m, b+5216, b+160)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	Fn10116(m, b+144)
	a = m.M
bw:
	aw = 43
	ax = -2251799813685248
	mN = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	bn = base.I32_trunc_sat_f64_u(mN)
	ak = c + bn
	e = 0
d:
	if cw != 72 {
		goto bx
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bo <= e {
		goto l
	}
	if uint32(bo) <= uint32(e) {
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(fH) <= uint32(e) {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+fI+e<<3)))
	if g == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(g) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
n:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cC
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = k9
	if base.I32_wrap_i64(cC) != 0 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(bn)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	la = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = la
	Fn9424(m, b+5216, b+80, e)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lc
bz:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = le
	i = e + 1
bA:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lf
	k = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	ay = k + -1
	if 1 < uint64(ay) {
		goto bB
	}
	dU = float64(0)
	if base.F64_gt(f, dU)|base.F64_lt(f, dU) != 1 {
		e = i
		goto d
	}
bC:
	li = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lj
	bq = 0
	mR = *(*float64)(unsafe.Add(a, uint32(l2)))
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lk == 7 {
		goto bD
	}
	I = bq
bE:
	if I == 0 {
		J = bq
		goto bF
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fR
bF:
	if J == 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3113592+J<<2&28)))
	if int32(uint32(am)>>16) != J {
		goto S
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	br = c + fS
	bs = am & 65535
	bt = bs << 3
	ll = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ll
	mS = *(*float64)(unsafe.Add(a, uint32(br+bt+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mS
bG:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cE
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cG
	if 3 < uint64(ay) {
		goto o
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bH
	}
	cH = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cH) {
		goto bI
	}
	cI = cH
bJ:
	az = cI
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = az
	l = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	cK = cJ + -1
	if 3 < uint64(cK) {
		goto p
	}
	switch base.I32_wrap_i64(cK) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bK
	}
	cL = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cL) {
		goto bL
	}
	cM = cL
bM:
	aA = cM
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aA
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	cN = j + -1
	if 3 < uint64(cN) {
		goto q
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bN
	}
	cO = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cO) {
		goto bO
	}
	cP = cO
bP:
	aB = cP
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aB
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	cQ = an + -1
	if 3 < uint64(cQ) {
		goto r
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bQ
	}
	cR = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cR) {
		goto bR
	}
	cS = cR
bS:
	aC = cS
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aC
	p = *(*float64)(unsafe.Add(a, uint32(l7)))
	cT = ao + -1
	if 3 < uint64(cT) {
		goto s
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bT
	}
	cU = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cU) {
		goto bU
	}
	cV = cU
bV:
	aD = cV
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aD
	q = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cX = cW + -1
	if 3 < uint64(cX) {
		goto t
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bW
	}
	cY = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cY) {
		goto bX
	}
	cZ = cY
bY:
	aE = cZ
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aE
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lx = *(*int64)(unsafe.Add(a, uint32(l2)))
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lw
	Fn9895(m, b+5216, b+32, b+16, b, 7, b+2520)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	e = i
	goto d
bf:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jE
	Fn10157(m, b+3072, b+832, 235728, 3113448)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bg
bh:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(bl)
	goto bi
bt:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ck
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	aj = base.I32_wrap_i64(kc)
	if uint32(aj+-80) < 12 {
		goto u
	}
	if aj == 72 {
		goto u
	}
	if aj == 195 {
		goto u
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ke
	Fn9115(m, b+5216, b+688)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cl
	Fn10116(m, b+672)
	a = m.M
u:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = T
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	fs = Fn10154(m, b+656, b+640)
	a = m.M
	if fs != 0 {
		goto bZ
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ki
	Fn9207(m, b+5216, b+592)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kk
b0:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kq
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = U
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	fv = Fn10154(m, b+576, b+560)
	a = m.M
	if fv != 0 {
		goto b1
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ku
	Fn9207(m, b+5216, b+512)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kw
b2:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if kD != 0 {
		goto b3
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(mJ) == 0 {
		goto Q
	}
b3:
	Fn10117(m)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kF
	Fn9116(m, b+5216, b+496)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto Q
bZ:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = co
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	Fn9878(m, b+5216, b+624, b+608)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ko
	goto b0
b1:
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cp
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cq
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	Fn9878(m, b+5216, b+544, b+528)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kA
	goto b2
bv:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bm)
	H = b + 3104
	goto R
m:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cB
	goto n
l:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if k6 != 0 {
		goto b4
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.I32_trunc_sat_f64_u(mQ) == 0 {
		goto b
	}
b4:
	Fn10117(m)
	a = m.M
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k8
	Fn9116(m, b+5216, b+96)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
bx:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k2
	Fn9207(m, b+5216, b+128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	mO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	mP = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	al = c + base.I32_trunc_sat_f64_u(mP)
	fK = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(fK) < 3 {
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(fL) <= 2 {
		goto v
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+fM)+16))
	if h == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(h) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = h
w:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(cA+-1) {
		goto b6
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) != 1 {
		goto x
	}
	goto l
by:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto n
v:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cz
	goto w
b5:
	if h&4398046511104 != 0 {
		bp = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = k3
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = mO
	i = e
	goto bA
b6:
	if cA == 0 {
		goto x
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k5
	fN = Fn10003(m, b+112)
	a = m.M
	if fN != 0 {
		goto l
	}
	goto x
bB:
	if k == 0 {
		e = i
		goto d
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lh
	fQ = Fn10003(m, b+64)
	a = m.M
	if fQ == 0 {
		e = i
		goto d
	}
	goto bC
bD:
	I = base.I32_trunc_sat_f64_u(mR)
	goto bE
S:
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ln
	Fn9162(m, b+5216, b+48, 270008, 3113592)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto bG
o:
	az = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto T
bH:
	if base.F64_ge(f, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto o
	}
b7:
	lo = Fn9997(m, f)
	a = m.M
	az = lo
	goto T
bI:
	cI = 9221120237041090560
	goto bJ
p:
	aA = cJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto U
bK:
	if base.F64_ge(l, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto p
	}
b8:
	lp = Fn9997(m, l)
	a = m.M
	aA = lp
	goto U
bL:
	cM = 9221120237041090560
	goto bM
q:
	aB = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | (j<<(uint(aw)%64) | ax)
	goto V
bN:
	if base.F64_ge(n, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto q
	}
b9:
	lq = Fn9997(m, n)
	a = m.M
	aB = lq
	goto V
bO:
	cP = 9221120237041090560
	goto bP
r:
	aC = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | (an<<(uint(aw)%64) | ax)
	goto W
bQ:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto r
	}
ca:
	lr = Fn9997(m, o)
	a = m.M
	aC = lr
	goto W
bR:
	cS = 9221120237041090560
	goto bS
s:
	aD = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | (ao<<(uint(aw)%64) | ax)
	goto X
bT:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cb
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto s
	}
cb:
	ls = Fn9997(m, p)
	a = m.M
	aD = ls
	goto X
bU:
	cV = 9221120237041090560
	goto bV
t:
	aE = cW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto Y
bW:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto t
	}
cc:
	lt = Fn9997(m, q)
	a = m.M
	aE = lt
	goto Y
bX:
	cZ = 9221120237041090560
	goto bY
J:
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lF
	Fn10155(m, b+5216, b+336, 270008, 3113664, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c2
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c1
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lH
	K = b + 320
	c4 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	c5 = c4 + -1
	if 3 < uint64(c5) {
		goto Z
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto cd
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18444492273895866367 < uint64(c6) {
		goto ce
	}
	c7 = c6
cf:
	aF = c7
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aF
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lK
	L = b + 304
	c8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto ab
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto cg
	}
	da = *(*int64)(unsafe.Add(a, uint32(L)))
	if 18444492273895866367 < uint64(da) {
		goto ch
	}
	db = da
ci:
	aG = db
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aG
	lM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lN
	N = b + 288
	dc = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto ad
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto cj
	}
	de = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18444492273895866367 < uint64(de) {
		goto ck
	}
	df = de
cl:
	aH = df
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aH
	lP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lQ
	O = b + 272
	dg = *(*int64)(unsafe.Add(a, uint32(O)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto af
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto cm
	}
	di = *(*int64)(unsafe.Add(a, uint32(O)))
	if 18444492273895866367 < uint64(di) {
		goto cn
	}
	dj = di
co:
	aI = dj
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aI
	lS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lT
	P = b + 256
	dk = *(*int64)(unsafe.Add(a, uint32(P)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto ah
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto cp
	}
	dm = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(dm) {
		goto cq
	}
	dn = dm
cr:
	aJ = dn
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aJ
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lW
	Q = b + 240
	do = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto aj
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto cs
	}
	dq = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18444492273895866367 < uint64(dq) {
		goto ct
	}
	dr = dq
cu:
	aK = dr
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aK
	lY = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lZ
	R = b + 224
	ds = *(*int64)(unsafe.Add(a, uint32(R)+8))
	dt = ds + -1
	if 3 < uint64(dt) {
		goto al
	}
	switch base.I32_wrap_i64(dt) {
	default:
	case 1, 2:
		goto al
	case 3:
		goto cv
	}
	du = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(du) {
		goto cw
	}
	dv = du
cx:
	aL = dv
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aL
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = md
	Fn9895(m, b+5216, b+208, b+192, b+176, 7, b+2448)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto b
a8:
	if c0 == 0 {
		goto b
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lB
	fW = Fn10003(m, b+352)
	a = m.M
	if fW == 0 {
		goto b
	}
	goto J
an:
	aF = c4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dX)) | -2251799813685248
	goto aa
Z:
	mT = *(*float64)(unsafe.Add(a, uint32(K)))
	dX = mT
	goto an
cd:
	W = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_ge(W, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		dX = W
		goto an
	}
cy:
	lI = Fn9997(m, W)
	a = m.M
	aF = lI
	goto aa
ce:
	c7 = 9221120237041090560
	goto cf
ao:
	aG = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dY)) | -2251799813685248
	goto ac
ab:
	mU = *(*float64)(unsafe.Add(a, uint32(L)))
	dY = mU
	goto ao
cg:
	X = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_ge(X, float64(0)) == 0 {
		goto cz
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		dY = X
		goto ao
	}
cz:
	lL = Fn9997(m, X)
	a = m.M
	aG = lL
	goto ac
ch:
	db = 9221120237041090560
	goto ci
ap:
	aH = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(dZ)) | -2251799813685248
	goto ae
ad:
	mV = *(*float64)(unsafe.Add(a, uint32(N)))
	dZ = mV
	goto ap
cj:
	Y = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto cA
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		dZ = Y
		goto ap
	}
cA:
	lO = Fn9997(m, Y)
	a = m.M
	aH = lO
	goto ae
ck:
	df = 9221120237041090560
	goto cl
aq:
	aI = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d0)) | -2251799813685248
	goto ag
af:
	mW = *(*float64)(unsafe.Add(a, uint32(O)))
	d0 = mW
	goto aq
cm:
	Z = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_ge(Z, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		d0 = Z
		goto aq
	}
cB:
	lR = Fn9997(m, Z)
	a = m.M
	aI = lR
	goto ag
cn:
	dj = 9221120237041090560
	goto co
ar:
	aJ = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d1)) | -2251799813685248
	goto ai
ah:
	mX = *(*float64)(unsafe.Add(a, uint32(P)))
	d1 = mX
	goto ar
cp:
	aa = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_ge(aa, float64(0)) == 0 {
		goto cC
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		d1 = aa
		goto ar
	}
cC:
	lU = Fn9997(m, aa)
	a = m.M
	aJ = lU
	goto ai
cq:
	dn = 9221120237041090560
	goto cr
as:
	aK = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d2)) | -2251799813685248
	goto ak
aj:
	mY = *(*float64)(unsafe.Add(a, uint32(Q)))
	d2 = mY
	goto as
cs:
	ab = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_ge(ab, float64(0)) == 0 {
		goto cD
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		d2 = ab
		goto as
	}
cD:
	lX = Fn9997(m, ab)
	a = m.M
	aK = lX
	goto ak
ct:
	dr = 9221120237041090560
	goto cu
at:
	aL = ds<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d3)) | -2251799813685248
	goto am
al:
	mZ = *(*float64)(unsafe.Add(a, uint32(R)))
	d3 = mZ
	goto at
cv:
	ac = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(ac, float64(0)) == 0 {
		goto cE
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		d3 = ac
		goto at
	}
cE:
	ma = Fn9997(m, ac)
	a = m.M
	aL = ma
	goto am
cw:
	dv = 9221120237041090560
	goto cx
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ck, a, cl, cm, cn, f, e, d, co, cp, cq, Y, cr, cs, ct, cu int32
	var Z, cv, cw, cx, cy, aa, cz, cA, cB, cC, ab, cD, cE, cF, cG, ac int32
	var cH, cI, cJ, cK, cL, cM, ad, ae, cN, cO, cP, cQ, af, cR, ag, ah int32
	var cS, cT, cU, cV, ai, cW, cX, cY, aj, cZ, c0, c1, c2, c3, c4, c5 int32
	var ak, al, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, am, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var an, ao, dz, dA, dB, dC, dD, dE, dF, ap, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, aq, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var c, eg, eh, ar, ei, ej, as, ek, el, em, en, eo, at, ep, eq, au int64
	var av, er, es, aw, ax, et, eu, ay, ev, ew, az, aA, ex, ey, aB, ez int64
	var eA, D, eB, aC, eC, eD, aD, eE, eF, aE, aF, eG, eH, aG, eI, eJ int64
	var eK, aH, eL, eM, aI, eN, eO, aJ, eP, eQ, eR, aK, eS, eT, aL, aM int64
	var eU, eV, eW, p, aN, aO, eX, eY, eZ, e0, e1, e2, e3, aP, e4, e5 int64
	var aQ, e6, e7, aR, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, q, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, aS, aT, E, fr, fs, ft, fu, fv int64
	var fw, F, fx, fy, fz, fA, aU, aV, fB, fC, r, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, aW, aX, aY, fM, fN, fO, fP, fQ, fR, aZ, a0, a1 int64
	var fS, fT, a2, a3, fU, fV, a4, fW, fX, fY, fZ, f0, a5, a6, a7, f1 int64
	var f2, a8, a9, f3, f4, ba, f5, f6, f7, f8, f9, bb, bc, bd, ga, gb int64
	var be, bf, gc, gd, bg, ge, gf, gg, gh, gi, bh, bi, bj, gj, gk, gl int64
	var gm, gn, gp, gq, G, gr, gs, gt, gu, gv, gw, gx, gy, gz, bk, bl int64
	var gA, gB, bm, bn, bo, gC, gD, bp, bq, gE, gF, br, bs, bt, gG, gH int64
	var bu, gI, gJ, bv, gK, gL, gM, gN, gO, bw, bx, by, gP, gQ, gR, s int64
	var bz, bA, gS, gT, gU, gV, gW, gX, gY, gZ, g0, bB, bC, bD, H, g1 int64
	var g2, g3, g4, g5, I, g6, g7, g8, bE, bF, bG, bH, g9, ha, g, bI int64
	var bJ, t, hb, bK, hc, hd, he, hf, h, hg, u, hh, hi, hj, hk, hl int64
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, bL int64
	var bM, i, v, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, j, h1, w int64
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, bN, bO, x int64
	var J, iw, ix, iy, iz, iA, iB, K, iC, iD, iE, iF, iG, L, iH, iI int64
	var iJ, bP, bQ, bR, bS, iK, iL, k, bT, bU, y, iM, bV, iN, iO, iP int64
	var iQ, l, iR, z, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, jl, jm, jn, jo, jp, jq, jr, bW, bX, n, A, js, jt, ju, jv int64
	var jw, jx, jy, jz, jA, jB, o, jC, B, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, bY, bZ, C, N, j6, j7, j8, j9, ka, kb int64
	var kc, b0, b1, b2, b3, kd, ke, kf, b4, b5, b6, kg, kh, b7, ki, b8 float64
	var b9, kj, ca, cb, O, cc, cd, P, Q, R, S, ce, cf, kk, cg, ch float64
	var T, ci, cj, U, V, W, X float64
	ck = m.G0
	a = ck - 5824
	m.G0 = a
	if 33030144 <= uint32(a+3760) {
		goto g
	}
	cl = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cl-(a+3760)) < 131073 {
		goto g
	}
	Fn8678(m, a+3760)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	eg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eh
	Fn10157(m, a+3744, a+1936, 125304, 5714016)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3752))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	kc = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	d = e + base.I32_trunc_sat_f64_u(kc)
	co = *(*int32)(unsafe.Add(b, uint32(d)))
	switch co + -7 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 10:
		goto M
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695096482338963456
c:
	m.G0 = a + 5824
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = ce
	K = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = K
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = 4695092702767742976
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iG
	dW = Fn10130(m, a+768, a+752)
	b = m.M
	if dW != 0 {
		cf = float64(796928)
		goto N
	}
	cf = float64(796952)
N:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = cf
	L = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = L
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iJ
	Fn10157(m, a+5808, a+736, 747848, 5714520)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bP
	Fn1880(m, a+3552, l1, a+720)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if bR == 0 {
		goto O
	}
	if bR != 7 {
		goto i
	}
	kk = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	if base.I32_trunc_sat_f64_u(kk) != 0 {
		goto i
	}
O:
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bS
	y = L
	T = float64(796968)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = y
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = iM
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if 1 < uint64(bV+-1) {
		goto P
	}
	ci = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto k
	}
l:
	jA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = jB
	Fn10157(m, a+5808, a+544, 747848, 5714808)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = o
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = jC
	if o == 0 {
		goto Q
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if o != 7 {
		B = o
		X = W
		goto m
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		B = o
		X = W
		goto m
	}
Q:
	B = 67
	X = float64(796976)
m:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = B
	if B&4294967167 != 67 {
		goto R
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jE
S:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jK
	Fn10157(m, a+3680, a+512, 724936, 5714880)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jM
	Fn9896(m, a+3664, a+496)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if jN&4294967167 != 67 {
		goto T
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jP
U:
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if jU&4294967167 != 67 {
		goto V
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jW
W:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if j1&4294967167 != 67 {
		goto X
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = j3
n:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = bZ
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = C
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = N
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4695093252523556864
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = j9
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4676634170280116224
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = N
	Fn10143(m, l0, 9, a+2736)
	b = m.M
	goto c
o:
	ce = float64(796912)
	goto h
p:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = b8
	H = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = H
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = 4695093458681987072
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = g5
	dC = Fn10130(m, a+1168, a+1152)
	b = m.M
	if dC != 0 {
		b9 = float64(796928)
		goto Y
	}
	b9 = float64(796952)
Y:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = b9
	I = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = I
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = g8
	Fn10157(m, a+5808, a+1136, 747848, 5715024)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bE
	Fn1880(m, a+3488, l1, a+1120)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if bG == 0 {
		goto Z
	}
	if bG != 7 {
		goto q
	}
	kj = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	if base.I32_trunc_sat_f64_u(kj) != 0 {
		goto q
	}
Z:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bH
	t = I
	O = float64(796968)
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = t
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hb
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	if 1 < uint64(bK+-1) {
		goto aa
	}
	cc = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto s
	}
t:
	hZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h0
	Fn10157(m, a+5808, a+944, 747848, 5715312)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = j
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = h1
	if j == 0 {
		goto ab
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if j != 7 {
		w = j
		S = R
		goto u
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		w = j
		S = R
		goto u
	}
ab:
	w = 67
	S = float64(796976)
u:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = w
	if w&4294967167 != 67 {
		goto ac
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = h3
ad:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h9
	Fn10157(m, a+3680, a+912, 725136, 5715384)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ib
	Fn9896(m, a+3664, a+896)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if ic&4294967167 != 67 {
		goto ae
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ie
af:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if ik&4294967167 != 67 {
		goto ag
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = im
ah:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if ir&4294967167 != 67 {
		goto ai
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = it
aj:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = bO
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = x
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = J
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 4695093596120940544
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = 4676634170280116224
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = J
	Fn10143(m, l0, 9, a+2416)
	b = m.M
	goto c
v:
	b8 = float64(797008)
	goto p
d:
	by = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = by
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = by
	an = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(an)
	ao = e + an
	gP = int64(*(*uint8)(unsafe.Add(b, uint32(ao)+uint32(_consts[15]))))
	ki = *(*float64)(unsafe.Add(b, uint32(ao)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = ki
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gR
	Fn10157(m, a+3680, a+368, 473728, 5714376)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = s
	bz = 4695092221731405824
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bz
	bA = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bz
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gV
	Fn9876(m, a+3664, a+352, a+336, a+320, a+304)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if gW&4294967167 != 67 {
		goto ak
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = gY
al:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bC
	bD = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = 4695092015572975616
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = 4695092359170359296
	Fn10143(m, l0, 3, a+3056)
	b = m.M
	goto c
am:
	gI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gJ
	Fn10157(m, a+5808, a+1696, 747848, 5716392)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bv
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = gK
	if bv&4294967167 != 67 {
		goto an
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = gM
ao:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4695096619777916928
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = 0
	Fn10143(m, l0, 3, a+1952)
	b = m.M
	goto c
ap:
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = bt
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gH
	bu = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bt
	dw = Fn10130(m, a+1728, a+1712)
	b = m.M
	if dw != 0 {
		goto am
	}
	goto b
w:
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 4695096276180533248
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = 0
	Fn10143(m, l0, 3, a+2000)
	b = m.M
	goto c
aq:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gF
	Fn9072(m, a+5808, a+1872)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto w
x:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 4695096001302626304
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = 0
	Fn10143(m, l0, 3, a+2048)
	b = m.M
	goto c
ar:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gD
	Fn9072(m, a+5808, a+1744)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto x
y:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bn
	bo = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = 4695095588985765888
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4695095795144196096
	Fn10143(m, l0, 3, a+2128)
	b = m.M
	goto c
as:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gB
	Fn9072(m, a+5808, a+1616)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto y
at:
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fT
	Fn10157(m, a+5808, a+1504, 444352, 5715600)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = a2
	de = Fn10129(m, a+1488, 722592, 9)
	b = m.M
	if de == 0 {
		goto au
	}
	fU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fV
	Fn10157(m, a+5808, a+1472, 722640, 5715672)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = a4
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = fW
	if a4&4294967167 != 67 {
		goto av
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fY
aw:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = a6
	a7 = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4695093870998847488
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4695094352035184640
	Fn10143(m, l0, 3, a+2320)
	b = m.M
	goto c
z:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = a0
	a1 = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4695093870998847488
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4695094077157277696
	Fn10143(m, l0, 3, a+2368)
	b = m.M
	goto c
ax:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fR
	Fn9072(m, a+5808, a+1520)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto z
e:
	b8 = float64(797016)
	goto p
ay:
	if D == 0 {
		goto e
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fP
	db = Fn10003(m, a+1184)
	b = m.M
	if db != 0 {
		goto v
	}
	goto e
f:
	ce = float64(796920)
	goto h
az:
	if az == 0 {
		goto f
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fN
	da = Fn10003(m, a+784)
	b = m.M
	if da != 0 {
		goto o
	}
	goto f
aA:
	ft = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fu
	Fn10157(m, a+3728, a+400, 473728, 5714232)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(a)+3736))
	if c3 != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 1
	kf = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	c4 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(kf))))
	b4 = base.F64_convert_i32_u(c4)
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = b4
	b6 = b4
aC:
	if base.F64_eq(b6, float64(1)) != 0 {
		goto A
	}
	goto d
B:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = fe
	aj = e + l1
	ff = int64(*(*uint8)(unsafe.Add(b, uint32(aj)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ff
	ke = *(*float64)(unsafe.Add(b, uint32(aj)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = ke
	fg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fh
	Fn10157(m, a+3664, a+64, 45304, 5714160)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fl
	Fn9870(m, a+3648, a+48, a+32, a+16)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if fm&4294967167 != 67 {
		goto aD
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fo
aE:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = aT
	E = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4695090847341871104
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4695091190939254784
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4695091397097684992
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = E
	Fn10143(m, l0, 5, a+3216)
	b = m.M
	goto c
aF:
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fc
	Fn9072(m, a+5808, a+80)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto B
H:
	if f != 195 {
		goto aG
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	ai = cU
aH:
	if ai != 105 {
		goto b
	}
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aP
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = e5
	aQ = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aP
	cW = Fn10130(m, a+1920, a+1904)
	b = m.M
	if cW == 0 {
		goto b
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = e7
	Fn10157(m, a+5808, a+1888, 747848, 5716320)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aR
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = e8
	if aR&4294967167 != 67 {
		goto aq
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fa
	goto w
M:
	if f != 195 {
		goto aI
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	af = cP
aJ:
	if af != 117 {
		goto b
	}
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aK
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eT
	aL = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aK
	cR = Fn10130(m, a+1856, a+1840)
	b = m.M
	if cR == 0 {
		goto b
	}
	aM = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aM
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aM
	ag = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(ag)
	ah = e + ag
	eU = int64(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[15]))))
	kd = *(*float64)(unsafe.Add(b, uint32(ah)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = kd
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eW
	Fn10157(m, a+3680, a+1824, 212688, 5716248)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = p
	aN = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aN
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = e0
	Fn9876(m, a+3664, a+1808, a+1792, a+1776, a+1760)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if e1&4294967167 != 67 {
		goto ar
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = e3
	goto x
L:
	if f != 195 {
		goto aK
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	ad = cL
aL:
	ae = ad & 65535
	if ae == 105 {
		goto ap
	}
	if ae != 110 {
		goto b
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aH
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eM
	aI = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aH
	cN = Fn10130(m, a+1664, a+1648)
	b = m.M
	if cN == 0 {
		goto b
	}
	eN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eO
	Fn10157(m, a+5808, a+1632, 748272, 5716176)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aJ
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = eP
	if aJ&4294967167 != 67 {
		goto as
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = eR
	goto y
K:
	if f != 195 {
		goto aM
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	ac = cF
aN:
	if ac != 105 {
		goto b
	}
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aC
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eD
	aD = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aC
	cH = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cH == 0 {
		goto b
	}
	eE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eF
	Fn10157(m, a+5808, a+1568, 444352, 5715456)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aE
	cJ = Fn10129(m, a+1552, 726216, 11)
	b = m.M
	if cJ == 0 {
		goto at
	}
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eH
	Fn10157(m, a+5808, a+1536, 142880, 5715528)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aG
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = eI
	if aG&4294967167 != 67 {
		goto ax
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = eK
	goto z
G:
	if f != 195 {
		goto aO
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	ab = cB
aP:
	if ab != 116 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aA
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ey
	aB = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aA
	cD = Fn10130(m, a+1232, a+1216)
	b = m.M
	if cD == 0 {
		goto b
	}
	ez = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eA
	Fn10157(m, a+5808, a+1200, 723208, 5714952)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = D
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = eB
	if 1 < uint64(D+-1) {
		goto ay
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) != 1 {
		goto e
	}
	goto v
F:
	if f != 195 {
		goto aQ
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	aa = cx
aR:
	if aa != 116 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ax
	et = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eu
	ay = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ax
	cz = Fn10130(m, a+832, a+816)
	b = m.M
	if cz == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ew
	Fn10157(m, a+3728, a+800, 723208, 5714448)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	if 1 < uint64(az+-1) {
		goto az
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto f
	}
	goto o
J:
	if f != 195 {
		goto aS
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	Z = ct
aT:
	if Z != 105 {
		goto b
	}
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = at
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eq
	au = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = at
	cv = Fn10130(m, a+432, a+416)
	b = m.M
	if cv != 0 {
		goto aA
	}
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = av
	er = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = es
	aw = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	cw = Fn10130(m, a+160, a+144)
	b = m.M
	if cw == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695096482338963456
	goto c
I:
	if f != 195 {
		goto aU
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	Y = cp
aV:
	if Y != 105 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ar
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ej
	as = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ar
	cr = Fn10130(m, a+128, a+112)
	b = m.M
	if cr == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = el
	Fn10157(m, a+3728, a+96, 232304, 5714088)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	if em&4294967167 != 67 {
		goto aF
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = eo
	goto B
aU:
	cq = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	Y = cq
	goto aV
aS:
	cu = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	Z = cu
	goto aT
aQ:
	cy = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	aa = cy
	goto aR
aO:
	cC = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	ab = cC
	goto aP
aM:
	cG = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	ac = cG
	goto aN
aK:
	cM = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	ad = cM
	goto aL
aI:
	cQ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	af = cQ
	goto aJ
aG:
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	ai = cV
	goto aH
aD:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a))) = fq
	Fn9072(m, a+5808, a)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aE
A:
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = 37
	ak = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(ak)
	al = e + ak
	fy = int64(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[17]))))
	kg = *(*float64)(unsafe.Add(b, uint32(al)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = kg
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fA
	Fn10157(m, a+3648, a+272, 473728, 5714304)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aU
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aU
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fC
	Fn9878(m, a+3632, a+256, a+240)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fG
	Fn9870(m, a+3616, a+224, a+208, a+192)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if fH&4294967167 != 67 {
		goto aW
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fJ
aX:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = aX
	aY = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4695091534536638464
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 4695091809414545408
	Fn10143(m, l0, 3, a+3136)
	b = m.M
	goto c
aY:
	if base.I32_wrap_i64(F) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b5) != 1 {
		goto d
	}
	goto A
aB:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fw
	Fn9872(m, a+5808, a+384)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = F
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = fx
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	if F != 1 {
		goto aY
	}
	b6 = b5
	goto aC
aW:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fL
	Fn9072(m, a+5808, a+176)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aX
au:
	f1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = f2
	Fn10157(m, a+5808, a+1440, 444352, 5715744)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a8
	di = Fn10129(m, a+1424, 206696, 8)
	b = m.M
	if di == 0 {
		goto aZ
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = f4
	Fn10157(m, a+5808, a+1408, 206696, 5715816)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ba
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = f5
	if ba&4294967167 != 67 {
		goto a0
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = f7
a1:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = bc
	bd = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = 4695093870998847488
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4695094626913091584
	Fn10143(m, l0, 3, a+2272)
	b = m.M
	goto c
av:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = f0
	Fn9072(m, a+5808, a+1456)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aw
aZ:
	ga = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gb
	Fn10157(m, a+5808, a+1376, 444352, 5715888)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = be
	dm = Fn10129(m, a+1360, 244120, 5)
	b = m.M
	if dm == 0 {
		goto a2
	}
	gc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gd
	Fn10157(m, a+5808, a+1344, 137896, 5715960)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bg
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = ge
	if bg&4294967167 != 67 {
		goto a3
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = gg
a4:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = bi
	bj = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = 4695094901790998528
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4695095176668905472
	Fn10143(m, l0, 3, a+2224)
	b = m.M
	goto c
a0:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = f9
	Fn9072(m, a+5808, a+1392)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a1
a2:
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = base.F64_convert_i32_u(l1)
	am = e + l1
	gj = int64(*(*uint8)(unsafe.Add(b, uint32(am)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = gj
	kh = *(*float64)(unsafe.Add(b, uint32(am)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = kh
	gk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gl
	Fn10157(m, a+3696, a+1312, 444352, 5716032)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gq
	Fn9878(m, a+5808, a+1296, a+1280)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	if G == 0 {
		goto C
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if G != 7 {
		goto a5
	}
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto C
	}
a5:
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = b7
a6:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if gv&4294967167 != 67 {
		goto a7
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = gx
a8:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4695095451546812416
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 0
	Fn10143(m, l0, 3, a+2176)
	b = m.M
	goto c
a3:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gi
	Fn9072(m, a+5808, a+1328)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto a4
C:
	gr = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gs
	Fn10157(m, a+3664, a+1264, 444352, 5716104)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = gu
	goto a6
a7:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gz
	Fn9072(m, a+5808, a+1248)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto a8
an:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gO
	Fn9072(m, a+5808, a+1680)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ao
ak:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g0
	Fn9072(m, a+5808, a+288)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto al
q:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ha
	Fn10157(m, a+5808, a+1104, 760424, 5715096)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = g
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bI
	if base.B2i32(g == 0) != 0 {
		t = 67
		O = float64(796968)
		goto r
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	ap = base.B2i32(g != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ca) != 0)
	if ap != 0 {
		goto a9
	}
	bJ = 67
ba:
	if ap != 0 {
		goto bb
	}
	cb = float64(796968)
bc:
	t = bJ
	O = cb
	goto r
a9:
	bJ = g
	goto ba
bb:
	cb = ca
	goto bc
s:
	he = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hf
	Fn10157(m, a+5808, a+1072, 747848, 5715168)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = h
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = hg
	if h == 0 {
		goto bd
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if h != 7 {
		u = h
		Q = P
		goto D
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		u = h
		Q = P
		goto D
	}
bd:
	u = 67
	Q = float64(796976)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = u
	if u&4294967167 != 67 {
		goto be
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hi
bf:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ho
	Fn10157(m, a+3680, a+1040, 725136, 5715240)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hq
	Fn9896(m, a+3664, a+1024)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if hr&4294967167 != 67 {
		goto bg
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ht
bh:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	if hy&4294967167 != 67 {
		goto bi
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hA
bj:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	if hF&4294967167 != 67 {
		goto bk
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hH
bl:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if hM&4294967167 != 67 {
		goto bm
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hO
bn:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bM
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = i
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = v
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 4695093596120940544
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = v
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = 4676634170280116224
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hY
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = v
	Fn10143(m, l0, 11, a+2560)
	b = m.M
	goto c
aa:
	if bK == 0 {
		goto t
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hd
	dG = Fn10003(m, a+1088)
	b = m.M
	if dG == 0 {
		goto t
	}
	goto s
be:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hk
	Fn9072(m, a+5808, a+1056)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto bf
bg:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hv
	Fn9072(m, a+5808, a+1008)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto bh
bi:
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hC
	Fn9072(m, a+5808, a+992)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bj
bk:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hJ
	Fn9072(m, a+5808, a+976)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto bl
bm:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hQ
	Fn9072(m, a+5808, a+960)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bn
ac:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h5
	Fn9072(m, a+5808, a+928)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ad
ae:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ih
	Fn9072(m, a+5808, a+880)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto af
ag:
	in = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = io
	Fn9072(m, a+5808, a+864)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto ah
ai:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iv
	Fn9072(m, a+5808, a+848)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aj
i:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iL
	Fn10157(m, a+5808, a+704, 760424, 5714592)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = k
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bT
	if base.B2i32(k == 0) != 0 {
		y = 67
		T = float64(796968)
		goto j
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	aq = base.B2i32(k != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cg) != 0)
	if aq != 0 {
		goto bo
	}
	bU = 67
bp:
	if aq != 0 {
		goto bq
	}
	ch = float64(796968)
br:
	y = bU
	T = ch
	goto j
bo:
	bU = k
	goto bp
bq:
	ch = cg
	goto br
k:
	iP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iQ
	Fn10157(m, a+5808, a+672, 747848, 5714664)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = l
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = iR
	if l == 0 {
		goto bs
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+3728))
	if l != 7 {
		z = l
		V = U
		goto E
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		z = l
		V = U
		goto E
	}
bs:
	z = 67
	V = float64(796976)
E:
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = z
	if z&4294967167 != 67 {
		goto bt
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iT
bu:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iZ
	Fn10157(m, a+3680, a+640, 724936, 5714736)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = i1
	Fn9896(m, a+3664, a+624)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	if i2&4294967167 != 67 {
		goto bv
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = i4
bw:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if i9&4294967167 != 67 {
		goto bx
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jb
by:
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if jg&4294967167 != 67 {
		goto bz
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ji
bA:
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if jn&4294967167 != 67 {
		goto bB
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jp
bC:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bX
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = n
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = A
	js = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jt
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4695093252523556864
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = A
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = 4676634170280116224
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = jz
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = A
	Fn10143(m, l0, 11, a+2880)
	b = m.M
	goto c
P:
	if bV == 0 {
		goto l
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iO
	d0 = Fn10003(m, a+688)
	b = m.M
	if d0 == 0 {
		goto l
	}
	goto k
bt:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iV
	Fn9072(m, a+5808, a+656)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto bu
bv:
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i6
	Fn9072(m, a+5808, a+608)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto bw
bx:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jd
	Fn9072(m, a+5808, a+592)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto by
bz:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = jk
	Fn9072(m, a+5808, a+576)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto bA
bB:
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = jr
	Fn9072(m, a+5808, a+560)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto bC
R:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jG
	Fn9072(m, a+5808, a+528)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto S
T:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jR
	Fn9072(m, a+5808, a+480)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto U
V:
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jY
	Fn9072(m, a+5808, a+464)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto W
X:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j5
	Fn9072(m, a+5808, a+448)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dG, b, dH, dI, aG, dJ, dK, dL, c, aH, t, dM, u, T, dN, aI int32
	var aJ, aK, dO, aL, v, dP, w, U, dQ, aM, aN, aO, dR, aP, dS, dT int32
	var aQ, h, dU, x, V, dV, aR, aS, aT, aU, dW, dX, dY, dZ, aV, d0 int32
	var d1, d2, d3, d4, aW, y, d5, z, W, d6, aX, aY, aZ, d7, d8, d9 int32
	var ea, a0, A, eb, B, X, ec, a1, a2, a3, ed, Y, ee, ef, eg, eh int32
	var a4, i, ei, C, Z, ej, a5, a6, a7, a8, ek, a9, j, el, D, aa int32
	var em, ba, bb, bc, bd, en, be, E, eo, F, ab, ep, bf, bg, bh, eq int32
	var er, es, et, eu, ev, ew, ac, ex, ey, ez, eA, bi, k, eB, G, ad int32
	var eC, bj, bk, bl, bm, eD, bn, bo, bp, H, eE, I, ae, eF, bq, br int32
	var bs, eG, eH, eI, eJ, eK, af, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, bt, J, eY, K, ag, eZ, bu, bv, bw, e0, e1, e2 int32
	var e3, e4, e5, bx, L, e6, N, ah, e7, by, bz, bA, e8, e9, fa, fb int32
	var fc, fd, bB, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, bC int32
	var O, fq, P, ai, fr, bD, bE, bF, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, bG, fE, bH, aj, fF, fG, fH, fI, fJ, fK int32
	var d, bI, fL, fM, fN, fO, fP, fQ, fR, fS, bJ, bK, fT, fU, fV, fW int64
	var bL, bM, fX, fY, bN, fZ, f0, bO, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, ak, bP, gb, gc, bQ, bR, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, bS, gn, gp, gq, gr, gs, gt, gu, gv, gw, bT, gx, gy, gz int64
	var bU, bV, gA, gB, gC, gD, gE, gF, gG, gH, bW, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, bX, bY, gT, gU, gV, gW, gX, bZ, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, b0, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, b1, b2, hi, hj, al, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, b3, b4, hv, hw, hx, hy, hz, hA, hB, b5, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, b6, hK, hL, hM, hN, hO, hP, hQ, b7, hR, hS int64
	var b8, hT, hU, b9, hV, hW, ca, cb, hX, hY, am, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, cc, cd, id, ie, ig, ih, ii int64
	var ij, ik, il, ce, im, in, an, io, ip, iq, l, ir, is, it, iu, iv int64
	var Q, n, iw, ix, iy, cf, cg, iz, iA, iB, iC, ao, iD, iE, iF, ch int64
	var iG, R, iH, iI, iJ, iK, ci, iL, S, iM, iN, iO, iP, cj, ck, iQ int64
	var iR, cl, cm, iS, iT, cn, iU, iV, iW, iX, ap, aq, co, cp, cq, cr int64
	var cs, ct, cu, iY, ar, cv, cw, cx, cy, iZ, as, cz, cA, cB, i0, at int64
	var cC, cD, cE, i1, au, cF, cG, cH, i2, av, cI, cJ, cK, i3, aw, i4 int64
	var i5, i6, i7, i8, i9, cL, cM, ax, ja, jb, jc, cN, cO, ay, cP, jd int64
	var je, cQ, cR, cS, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var cT, cU, jr, js, jt, ju, jv, cV, jw, jx, cW, jy, jz, jA, jB, jC int64
	var jD, cX, jE, cY, jF, jG, cZ, jH, c0, c1, c2, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, c3, jQ, jR, jS, jT, jU, jV, az, aA, c4, c5, jW, c6 int64
	var aB, c7, c8, c9, jX, aC, da, db, dc, dd, jY, aD, de, df, jZ, aE int64
	var j0, j1, j2, j3, j4, j5, dg, dh, j6, j7, j8, j9, ka, kb, di, dj int64
	var kc, kd, ke, kf, dk, dl, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int64
	var dm, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, dn, do int64
	var kD, kE, kF, kG, kH, kI, kJ, kK, dp int64
	var kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 float64
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, la, aF, dq, dr, ds, lb, lc float64
	var ld, dt, du, dv, dw, dx, dy, le, lf, lg, o, f, g, e, lh, li float64
	var dz, dA, dB, dC, dD, lj, lk, p, q, ll, lm, ln, lo, lp, lq, lr float64
	var ls, dE, dF, lt, lu, r, s, lv, lw, lx, ly float64
	dG = m.G0
	b = dG - 4704
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dH-(b+2624)) < 131073 {
		goto t
	}
	Fn8678(m, b+2624)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
t:
	d = 0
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
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(bI) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	kL = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(kL))))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(dJ)
	c = aG
aq:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fO
	aH = 0
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fP == 7 {
		goto ar
	}
	t = aH
as:
	if t == 0 {
		u = aH
		goto at
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dM
at:
	if u == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[19])))
	if int32(uint32(T)>>16) != u {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aI = c + dN
	aJ = T & 65535
	aK = aJ << 3
	fQ = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fQ
	kN = *(*float64)(unsafe.Add(a, uint32(aI+aK+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kN
au:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bJ
	aL = 0
	kO = *(*float64)(unsafe.Add(a, uint32(l2)))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fT == 7 {
		goto av
	}
	v = aL
aw:
	if v == 0 {
		w = aL
		goto ax
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dP
ax:
	if w == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[22])))
	if int32(uint32(U)>>16) != w {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aM = c + dQ
	aN = U & 65535
	aO = aN << 3
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fU
	kP = *(*float64)(unsafe.Add(a, uint32(aM+aO+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kP
ay:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(l1)
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fY
	aP = c + l1
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+32)))
	kQ = *(*float64)(unsafe.Add(a, uint32(aP)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bN
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fZ
	Fn10157(m, b+2512, b+1840, 441336, 3779448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if dT == 0 {
		goto az
	}
	aQ = 0
	kR = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto aA
	}
	h = aQ
aB:
	if h == 0 {
		x = aQ
		goto aC
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	x = dU
aC:
	if x == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[23])))
	if int32(uint32(V)>>16) != x {
		goto w
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	dV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aR = c + dV
	aS = V & 65535
	aT = 3
	aU = aS << (uint(aT) % 32)
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(aR+aU+V&65528)+8)) = kS
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aU&524224))) = uint8(bO)
	if uint32(base.I32_wrap_i64(bO)) < uint32(aT) {
		goto x
	}
	Fn10056(m, h)
	a = m.M
x:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f8
	Fn10157(m, b+2544, b+1792, 441488, 3779592)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ga
	Fn9067(m, b+4688, b+1776)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ak
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ak
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gc
	if base.I32_wrap_i64(ak) != 4 {
		goto aD
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bQ
	bR = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	Fn9085(m, b+2496, b+1760)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	aV = base.B2i32(gd == 1)
aE:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if ge != 1 {
		goto y
	}
	if aV == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_add(kT, kU)
aF:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if d1 == 0 {
		goto aG
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gm
	Fn9166(m, b+2464, b+1712, 441488, b+1696, 3779664, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4661225614328463360
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bS
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if gn != bS {
		goto aH
	}
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_gt(kV, float64(4096)) != 0 {
		goto z
	}
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ev == 0 {
		goto aJ
	}
	b1 = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b2
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b2
	Fn8916(m, b+4688, b+1648, b+1632, -1489460235, 3780096)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = al
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hk
	ac = base.I32_wrap_i64(al)
	if ac == 58 {
		goto A
	}
	if ac == 195 {
		goto A
	}
	if ac != 67 {
		goto aK
	}
A:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ho
	Fn9281(m, b+2352, b+1616, b+1600)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
B:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if ez != 58 {
		goto aL
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b3
	b4 = 4691328181112668160
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b4
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hv
	Fn9241(m, b+4688, b+1520, b+1504, -1489460235, b+1488, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hA
aM:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hJ
aN:
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(b6+-1) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	aF = float64(0)
	dq = *(*float64)(unsafe.Add(a, uint32(l5)))
	bn = base.F64_gt(dq, aF) | base.F64_lt(dq, aF)
	if bn != 0 {
		goto aP
	}
	dr = float64(1)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dr
	if bn == 0 {
		goto f
	}
C:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hS
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(b8+-1) {
		goto aR
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) != 1 {
		goto g
	}
h:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if ce == 0 {
		goto aS
	}
	if ce != 7 {
		goto D
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(lg) != 0 {
		goto D
	}
aS:
	Fn10017(m, 42, 96968)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ap:
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fM
	Fn9872(m, b+2592, b+1888)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	c = dL
	goto aq
ar:
	t = base.I32_trunc_sat_f64_u(kM)
	goto as
u:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fS
	Fn9162(m, b+4688, b+1872, 441576, 3779304)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto au
av:
	v = base.I32_trunc_sat_f64_u(kO)
	goto aw
v:
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fW
	Fn9162(m, b+4688, b+1856, 441624, 3779376)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto ay
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	m.G0 = b + 4704
	return
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	h = base.I32_trunc_sat_f64_u(kR)
	goto aB
w:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	Fn9166(m, b+4688, b+1824, 441504, b+1808, 3779520, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto x
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4607182418800017408
	aV = 1
	goto aE
y:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gi
	Fn9558(m, b+2480, b+1744, b+1728)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto aF
z:
	aW = 0
	kW = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto aW
	}
	y = aW
aX:
	if y == 0 {
		z = aW
		goto aY
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = d5
aY:
	if z == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[24])))
	if int32(uint32(W)>>16) != z {
		goto E
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aX = c + d6
	aY = W & 65535
	aZ = aY << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gu
	kX = *(*float64)(unsafe.Add(a, uint32(aX+aZ+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kX
aZ:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bT
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gx
	if base.I32_wrap_i64(bT) == 1 {
		goto a0
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gz
	Fn9062(m, b+4688, b+1456)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
a0:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 0 {
		goto aV
	}
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bU
	bV = 4691328043673714688
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bV
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bU
	Fn8916(m, b+2368, b+1440, b+1424, -1794876606, 3779808)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a0 = 0
	kY = *(*float64)(unsafe.Add(a, uint32(l2)))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gC == 7 {
		goto a1
	}
	A = a0
a2:
	if A == 0 {
		B = a0
		goto a3
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eb
a3:
	if B == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[25])))
	if int32(uint32(X)>>16) != B {
		goto F
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a1 = c + ec
	a2 = X & 65535
	a3 = a2 << 3
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gD
	kZ = *(*float64)(unsafe.Add(a, uint32(a1+a3+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kZ
a4:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gH
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	Y = base.I32_wrap_i64(bW)
	if Y == 58 {
		goto G
	}
	if Y == 195 {
		goto G
	}
	if Y != 67 {
		goto a5
	}
G:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gL
	Fn9281(m, b+2336, b+1392, b+1376)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
H:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if eg != 58 {
		goto a6
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bX
	bY = 4691328043673714688
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bY
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bX
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gW
	Fn9241(m, b+2320, b+1296, b+1280, -1794876606, b+1264, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
a7:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g5
	a9 = 0
	k4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g6 == 7 {
		goto a8
	}
	j = a9
a9:
	if j == 0 {
		D = a9
		goto ba
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	D = el
ba:
	if D == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[26])))
	if int32(uint32(aa)>>16) != D {
		goto I
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	em = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ba = c + em
	bb = aa & 65535
	bc = 3
	bd = bb << (uint(bc) % 32)
	k5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ba+bd+aa&65528)+8)) = k5
	*(*uint8)(unsafe.Add(a, uint32(ba+bb+bd&524224))) = uint8(b0)
	if uint32(base.I32_wrap_i64(b0)) < uint32(bc) {
		goto J
	}
	Fn10056(m, j)
	a = m.M
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 0
	be = 0
	k6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hb == 7 {
		goto bb
	}
	E = be
bc:
	if E == 0 {
		F = be
		goto bd
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eo
bd:
	if F == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[29])))
	if int32(uint32(ab)>>16) != F {
		goto K
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bf = c + ep
	bg = ab & 65535
	bh = bg << 3
	*(*int64)(unsafe.Add(a, uint32(bf+bh+ab&65528)+8)) = 0
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))) = uint8(eq)
be:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hh
	goto aN
aH:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gs
	d3 = Fn10149(m, b+1680, b+1664)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 1 {
		goto aI
	}
	goto z
aW:
	y = base.I32_trunc_sat_f64_u(kW)
	goto aX
E:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gw
	Fn9162(m, b+4688, b+1472, 441480, 3779736)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto aZ
a1:
	A = base.I32_trunc_sat_f64_u(kY)
	goto a2
F:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gF
	Fn9162(m, b+4688, b+1408, 441480, 6217224)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto a4
a5:
	if bW != 1 {
		goto bf
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if gM == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
		k0 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
		k1 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
		*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(k0, k1)
		goto H
	}
bf:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gQ
	Fn9558(m, b+4688, b+1360, b+1344)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gS
	goto H
a6:
	a4 = 0
	k2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gX == 7 {
		goto bg
	}
	i = a4
bh:
	if i == 0 {
		C = a4
		goto bi
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	C = ei
bi:
	if C == 0 {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[30])))
	if int32(uint32(Z)>>16) != C {
		goto L
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	ej = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	a5 = c + ej
	a6 = Z & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(a5+a8+Z&65528)+8)) = k3
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(bZ)
	if uint32(base.I32_wrap_i64(bZ)) < uint32(a7) {
		goto M
	}
	Fn10056(m, i)
	a = m.M
M:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g3
	goto a7
bg:
	i = base.I32_trunc_sat_f64_u(k2)
	goto bh
L:
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g1
	Fn9166(m, b+4688, b+1328, 441472, b+1312, 3779880, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto M
a8:
	j = base.I32_trunc_sat_f64_u(k4)
	goto a9
I:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ha
	Fn9166(m, b+4688, b+1248, 441480, b+1232, 3779952, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto J
bb:
	E = base.I32_trunc_sat_f64_u(k6)
	goto bc
K:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hf
	Fn9166(m, b+4688, b+1216, 441488, b+1200, 3780024, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto be
aK:
	if al != 1 {
		goto bj
	}
	if bI == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
		k7 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
		k8 = *(*float64)(unsafe.Add(a, uint32(l3)))
		*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(k7, k8)
		goto B
	}
bj:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	Fn9558(m, b+4688, b+1584, b+1568)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hu
	goto B
aL:
	bi = 0
	k9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hB == 7 {
		goto bk
	}
	k = bi
bl:
	if k == 0 {
		G = bi
		goto bm
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	G = eB
bm:
	if G == 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[31])))
	if int32(uint32(ad)>>16) != G {
		goto N
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	eC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bj = c + eC
	bk = ad & 65535
	bl = 3
	bm = bk << (uint(bl) % 32)
	la = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(bj+bm+ad&65528)+8)) = la
	*(*uint8)(unsafe.Add(a, uint32(bj+bk+bm&524224))) = uint8(b5)
	if uint32(base.I32_wrap_i64(b5)) < uint32(bl) {
		goto O
	}
	Fn10056(m, k)
	a = m.M
O:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hH
	goto aM
bk:
	k = base.I32_trunc_sat_f64_u(k9)
	goto bl
N:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hF
	Fn9166(m, b+4688, b+1552, 441480, b+1536, 3780168, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto O
f:
	bp = 0
	lb = *(*float64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hM == 7 {
		goto bn
	}
	H = bp
bo:
	if H == 0 {
		I = bp
		goto bp
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eE
bp:
	if I == 0 {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[32])))
	if int32(uint32(ae)>>16) != I {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bq = c + eF
	br = ae & 65535
	bs = br << 3
	hN = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = hN
	lc = *(*float64)(unsafe.Add(a, uint32(bq+bs+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lc
bq:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hQ
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(ld) != 0 {
		goto br
	}
	dt = float64(0)
bs:
	if base.I32_wrap_i64(b7) == 7 {
		goto bt
	}
	du = float64(1)
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = du
	goto C
aO:
	if b6 != 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4607182418800017408
	goto f
aP:
	dr = aF
	goto aQ
bv:
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hL
	bo = Fn10003(m, b+1184)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if bo != 0 {
		goto bw
	}
	ds = float64(1)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ds
	if bo != 0 {
		goto C
	}
	goto f
bw:
	ds = float64(0)
	goto bx
bn:
	H = base.I32_trunc_sat_f64_u(lb)
	goto bo
P:
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hP
	Fn9162(m, b+4688, b+1168, 440760, 3780240)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto bq
br:
	dt = float64(1)
	goto bs
bt:
	du = dt
	goto bu
g:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(b9+-1) {
		goto by
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto h
	}
Q:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if eJ == 0 {
		goto aU
	}
	ca = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cb
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	Fn8916(m, b+4688, b+160, b+144, 1607568847, 3780312)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = am
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hZ
	af = base.I32_wrap_i64(am)
	if af == 58 {
		goto R
	}
	if af == 195 {
		goto R
	}
	if af != 67 {
		goto bz
	}
R:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h3
	Fn9281(m, b+4688, b+128, b+112)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h5
S:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if eN != 58 {
		goto bA
	}
	cc = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cd
	id = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ih
	Fn9241(m, b+4688, b+32, b+16, 1607568847, b, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto c
aR:
	if b8 == 0 {
		goto g
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hU
	eH = Fn10003(m, b+1152)
	a = m.M
	if eH != 0 {
		goto h
	}
	goto g
by:
	if b9 == 0 {
		goto Q
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hW
	eI = Fn10003(m, b+1136)
	a = m.M
	if eI != 0 {
		goto h
	}
	goto Q
bz:
	if am != 1 {
		goto bB
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if h6 == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
		le = *(*float64)(unsafe.Add(a, uint32(b)+2368))
		lf = *(*float64)(unsafe.Add(a, uint32(b)+2608))
		*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(le, lf)
		goto S
	}
bB:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ia
	Fn9558(m, b+4688, b+96, b+80)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ic
	goto S
bA:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = il
	Fn9166(m, b+4688, b+64, 222240, b+48, 3780384, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto c
D:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = in
	Fn10157(m, b+4688, b+1120, 222240, 3780456)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = an
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iq
	o = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	Fn10157(m, b+4688, b+1104, 222320, 3780528)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = l
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = it
	f = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	Fn10157(m, b+2528, b+1088, 441648, 3780600)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iv
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	g = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	Fn10157(m, b+4688, b+1072, 222304, 3780672)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = n
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iy
	e = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	Fn10157(m, b+4688, b+1056, 222232, 3780744)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cf
	if l == 0 {
		goto bC
	}
	if l != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto i
	}
bC:
	if Q == 0 {
		goto d
	}
	if Q != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto d
	}
i:
	bt = 0
	lh = *(*float64)(unsafe.Add(a, uint32(l2)))
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iz == 7 {
		goto bD
	}
	J = bt
bE:
	if J == 0 {
		K = bt
		goto bF
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eY
bF:
	if K == 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[33])))
	if int32(uint32(ag)>>16) != K {
		goto T
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bu = c + eZ
	bv = ag & 65535
	bw = bv << 3
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iA
	li = *(*float64)(unsafe.Add(a, uint32(bu+bw+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = li
bG:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ao
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iD
	if 1 < uint64(ao+-1) {
		goto bH
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto U
	}
d:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cj
	ck = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ck
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	Fn9879(m, b+2400, b+944, b+928)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cm
	if uint64(cm) < uint64(cl+-1) {
		goto bI
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto V
	}
e:
	cL = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cL) {
		goto bJ
	}
	cM = cL
W:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ax
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ja
	if ax == 1 {
		goto bK
	}
	if base.I32_wrap_i64(ax) != 1 {
		goto X
	}
bL:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if fA == 0 {
		goto aT
	}
	di = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dj
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dj
	Fn8916(m, b+4688, b+816, b+800, 1607568847, 3781536)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kf
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if base.I32_wrap_i64(dk) == 4 {
		goto bM
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if dl&4294967295 != 4 {
		goto bN
	}
bM:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kj
	Fn9070(m, b+4688, 1, b+752, b+736)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kl
bO:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aj = base.I32_wrap_i64(dm)
	if aj == 58 {
		goto Y
	}
	if aj == 195 {
		goto Y
	}
	if aj != 67 {
		goto bP
	}
Y:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kt
	Fn9281(m, b+4688, b+720, b+704)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kv
Z:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if fH != 58 {
		goto bQ
	}
	dn = 4686876121092849664
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = do
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = do
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kG
	Fn9241(m, b+4688, b+624, b+608, 1607568847, b+592, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto c
bR:
	Fn10017(m, 42, 96824)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn10017(m, 42, 96824)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn10017(m, 42, 96824)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn10017(m, 42, 96824)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	J = base.I32_trunc_sat_f64_u(lh)
	goto bE
T:
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iC
	Fn9162(m, b+4688, b+1040, 441520, 3780816)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto bG
U:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ch
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iG
	if base.I32_wrap_i64(ch) == 0 {
		goto bU
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = R
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	Fn9166(m, b+4688, b+1008, 222320, b+992, 3780888, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iK
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ci
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iL
	if base.I32_wrap_i64(ci) == 0 {
		goto bT
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = S
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = S
	Fn9166(m, b+4688, b+976, 441648, b+960, 3780960, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iP
	goto d
bH:
	if ao == 0 {
		goto d
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iF
	e1 = Fn10003(m, b+1024)
	a = m.M
	if e1 == 0 {
		goto d
	}
	goto U
V:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if cn != 1 {
		goto bV
	}
	if base.F64_ne(dD, float64(0)) != 0 {
		goto j
	}
	goto e
bI:
	if cl == 0 {
		goto e
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iT
	e5 = Fn10003(m, b+912)
	a = m.M
	if e5 == 0 {
		goto e
	}
	goto V
j:
	bx = 0
	lj = *(*float64)(unsafe.Add(a, uint32(l2)))
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iU == 7 {
		goto bW
	}
	L = bx
bX:
	if L == 0 {
		N = bx
		goto bY
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = e6
bY:
	if N == 0 {
		goto aa
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[34])))
	if int32(uint32(ah)>>16) != N {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	by = c + e7
	bz = ah & 65535
	bA = bz << 3
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iV
	lk = *(*float64)(unsafe.Add(a, uint32(by+bA+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lk
bZ:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	Fn10157(m, b+4688, b+880, 441008, 3781104)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cp
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = co
	p = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	cs = cr + -1
	if 3 < uint64(cs) {
		goto k
	}
	switch base.I32_wrap_i64(cs) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto b0
	}
	ct = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ct) {
		goto b1
	}
	cu = ct
b2:
	ar = cu
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ar
	q = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	cw = cv + -1
	if 3 < uint64(cw) {
		goto l
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto b3
	}
	cx = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cx) {
		goto b4
	}
	cy = cx
b5:
	as = cy
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = as
	cz = an + -1
	if 3 < uint64(cz) {
		goto m
	}
	switch base.I32_wrap_i64(cz) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto b6
	}
	cA = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cA) {
		goto b7
	}
	cB = cA
b8:
	at = cB
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = at
	cC = l + -1
	if 3 < uint64(cC) {
		goto n
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto b9
	}
	cD = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cD) {
		goto ca
	}
	cE = cD
cb:
	au = cE
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = au
	cF = Q + -1
	if 3 < uint64(cF) {
		goto o
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cc
	}
	cG = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cG) {
		goto cd
	}
	cH = cG
ce:
	av = cH
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = av
	cI = n + -1
	if 3 < uint64(cI) {
		goto p
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cf
	}
	cJ = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cJ) {
		goto cg
	}
	cK = cJ
ch:
	aw = cK
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aw
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i9
	Fn9895(m, b+4688, b+864, b+848, b+832, 6, b+2096)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto e
bV:
	if base.I32_wrap_i64(cn) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(dD) == 0 {
		goto e
	}
	goto j
bW:
	L = base.I32_trunc_sat_f64_u(lj)
	goto bX
aa:
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iX
	Fn9162(m, b+4688, b+896, 440760, 3781032)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bZ
k:
	ar = cr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ab
b0:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ci
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
ci:
	iY = Fn9997(m, p)
	a = m.M
	ar = iY
	goto ab
b1:
	cu = 9221120237041090560
	goto b2
l:
	as = cv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ac
b3:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cj
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
cj:
	iZ = Fn9997(m, q)
	a = m.M
	as = iZ
	goto ac
b4:
	cy = 9221120237041090560
	goto b5
m:
	at = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto ad
b6:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto m
	}
ck:
	i0 = Fn9997(m, o)
	a = m.M
	at = i0
	goto ad
b7:
	cB = 9221120237041090560
	goto b8
n:
	au = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ae
b9:
	if base.F64_ge(f, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto n
	}
cl:
	i1 = Fn9997(m, f)
	a = m.M
	au = i1
	goto ae
ca:
	cE = 9221120237041090560
	goto cb
o:
	av = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto af
cc:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto o
	}
cm:
	i2 = Fn9997(m, g)
	a = m.M
	av = i2
	goto af
cd:
	cH = 9221120237041090560
	goto ce
p:
	aw = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ag
cf:
	if base.F64_ge(e, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto p
	}
cn:
	i3 = Fn9997(m, e)
	a = m.M
	aw = i3
	goto ag
cg:
	cK = 9221120237041090560
	goto ch
bJ:
	cM = 9221120237041090560
	goto W
X:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jc
	Fn10157(m, b+4688, b+576, 222232, 3781176)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cN
	Fn9067(m, b+4688, b+560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ay
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cP
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ay
	if base.I32_wrap_i64(ay) != 4 {
		goto co
	}
	cQ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cR
	Fn9085(m, b+4688, b+544)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cS
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jf
	bB = base.B2i32(cS == 1)
cp:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if jg != 1 {
		goto ah
	}
	if bB == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_add(lm, ln)
cq:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if ff == 0 {
		goto bS
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jq
	Fn9166(m, b+2448, b+496, 222232, b+480, 3781248, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if fh == 0 {
		goto bR
	}
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cT
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cU
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cU
	Fn9166(m, b+4688, b+464, 222240, b+448, 3781320, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if jv != 1 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	lo = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_add(lo, float64(1))
cs:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if jy != 1 {
		goto ai
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if jz != 1 {
		goto ai
	}
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.F64_lt(lp, lq) != 0 {
		goto aj
	}
b:
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dg
	dh = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dh
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j6
	Fn9890(m, b+4688, b+208, b+192, b+176)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kb
	goto W
bK:
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.F64_eq(ll, float64(-1)) != 0 {
		goto bL
	}
	goto X
co:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4607182418800017408
	bB = 1
	goto cp
ah:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jk
	Fn9558(m, b+4688, b+528, b+512)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jm
	goto cq
cr:
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cV
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jx
	cW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	Fn9558(m, b+2384, b+432, b+416)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto cs
aj:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cX
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jE
	if base.I32_wrap_i64(cX) != 0 {
		goto ct
	}
	lr = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(lr) == 0 {
		goto b
	}
ct:
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2424)))
	if cY == 1 {
		c0 = cY
		goto cu
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jG
	Fn9067(m, b+4688, b+368)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cZ
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jH
	c0 = cZ & 4294967295
cu:
	if base.I32_wrap_i64(c0) != 4 {
		goto cv
	}
	c1 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c2
	Fn9085(m, b+2032, b+352)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jL
	Fn9070(m, b+4688, 0, b+336, b+320)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jN
cw:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jP
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(c3+-1) {
		goto cx
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto ak
	}
	goto b
ai:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jD
	fk = Fn10149(m, b+400, b+384)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk != -1 {
		goto b
	}
	goto aj
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	ls = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_add(ls, float64(1))
	goto cw
ak:
	bC = 0
	lt = *(*float64)(unsafe.Add(a, uint32(l2)))
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jS == 7 {
		goto cy
	}
	O = bC
cz:
	if O == 0 {
		P = bC
		goto cA
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = fq
cA:
	if P == 0 {
		goto al
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+3781392+P<<2&28)))
	if int32(uint32(ai)>>16) != P {
		goto al
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bD = c + fr
	bE = ai & 65535
	bF = bE << 3
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jT
	lu = *(*float64)(unsafe.Add(a, uint32(bD+bF+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lu
cB:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn10157(m, b+4688, b+272, 441008, 3781464)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c5
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jW
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c4
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aB
	r = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	c7 = aB + -1
	if 3 < uint64(c7) {
		goto q
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cC
	}
	c8 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(c8) {
		goto cD
	}
	c9 = c8
cE:
	aC = c9
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aC
	s = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	da = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	db = da + -1
	if 3 < uint64(db) {
		goto r
	}
	switch base.I32_wrap_i64(db) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cF
	}
	dc = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(dc) {
		goto cG
	}
	dd = dc
cH:
	aD = dd
an:
	de = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aD
	df = n + -1
	if 3 < uint64(df) {
		goto s
	}
	switch base.I32_wrap_i64(df) {
	default:
		aE = cM
	case 1, 2:
		goto s
	case 3:
		goto cI
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aE
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j5
	Fn9895(m, b+4688, b+256, b+240, b+224, 6, b+1952)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto b
cx:
	if c3 == 0 {
		goto b
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jR
	fp = Fn10003(m, b+304)
	a = m.M
	if fp == 0 {
		goto b
	}
	goto ak
cy:
	O = base.I32_trunc_sat_f64_u(lt)
	goto cz
al:
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jV
	Fn9162(m, b+4688, b+288, 440760, 3781392)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto cB
q:
	aC = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto am
cC:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto q
	}
cJ:
	jX = Fn9997(m, r)
	a = m.M
	aC = jX
	goto am
cD:
	c9 = 9221120237041090560
	goto cE
r:
	aD = da<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto an
cF:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cK
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto r
	}
cK:
	jY = Fn9997(m, s)
	a = m.M
	aD = jY
	goto an
cG:
	dd = 9221120237041090560
	goto cH
s:
	aE = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ao
cI:
	if base.F64_ge(e, float64(0))&base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto s
	}
	jZ = Fn9997(m, e)
	a = m.M
	aE = jZ
	goto ao
bN:
	if dk == 1 {
		bG = b + 2608
		goto cL
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kn
	Fn9067(m, b+4688, b+784)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bG = b + 4688
cL:
	lv = *(*float64)(unsafe.Add(a, uint32(bG)))
	if dl == 1 {
		bH = b + 2384
		goto cM
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kp
	Fn9067(m, b+4672, b+768)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	bH = b + 4672
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	lw = *(*float64)(unsafe.Add(a, uint32(bH)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_sub(lv, lw)
	goto bO
bP:
	if dm != 1 {
		goto cN
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if kw == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
		lx = *(*float64)(unsafe.Add(a, uint32(b)+2368))
		ly = *(*float64)(unsafe.Add(a, uint32(b)+2352))
		*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_add(lx, ly)
		goto Z
	}
cN:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kA
	Fn9558(m, b+4688, b+688, b+672)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kC
	goto Z
bQ:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kK
	Fn9166(m, b+4688, b+656, 222240, b+640, 3781608, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, ed, b, j, ao, aJ, bu, aK, e, d, s, c, aL, bv, ee, bw int32
	var x, Y, bx, by, aM, ef, eg, ap, eh, ei, ej, Z, bz, aN, ek, bA int32
	var bB, bC, el, em, en, bD, eo, ep, bE, eq, er, es, aO, bF, bG, et int32
	var bH, bI, bJ, eu, aP, aQ, ev, bK, aq, ew, bL, aR, ex, ey, ez, bM int32
	var eA, ar, eB, bN, eC, eD, eE, eF, bO, bP, eG, bQ, bR, bS, eH, aS int32
	var aT, eI, aU, v, eJ, as, aV, eK, eL, eM, bT, eN, eO, aa, eP, bU int32
	var bV, eQ, eR, bW, aW, aX, ab, bX, eS, eT, bY, eU, bZ, eV, b0, b1 int32
	var q, u, b2, eW, b3, b4, b5, eX, eY, eZ, aY, b6, b7, e0, b8, b9 int32
	var ca, e1, aZ, a0, e2, e3, e4, e5, e6, S, cb, a1, T, cc, e7, e8 int32
	var cd, A, a2, e9, U, a3, fa, fb, fc, ce, fd, fe, ff, a4, V, cf int32
	var fg, fh, cg, ch, fi, fj, ci, cj, fk, fl, ck, ac, cl, a5, fm, fn int32
	var fo, cm, at, fp, cn, co, fq, fr, cp, a6, a7, ad, cq, fs, ft, cr int32
	var fu, cs, fv, ct, cu, k, o, cv, fw, cw, cx, cy, fx, fy, fz, a8 int32
	var cz, cA, fA, cB, cC, cD, fB, a9, ba, fC, fD, fE, fF, fG, y, ae int32
	var cE, bb, W, cF, fH, fI, cG, cH, cI, fJ, fK, cJ, bc, fL, fM, w int32
	var bd, fN, z, be, fO, fP, fQ, cK, fR, fS, fT, bf, X, cL, fU, fV int32
	var cM, cN, af, cO, cP, fW, fX, cQ, bg, fY, cR, cS, fZ, f0, f1, f2 int32
	var ag, ah, B, C, D, E, K, bh, f3, cT, f4, f5, f6, cU, f7, f8 int32
	var cV, f9, ga, gb, cW, cX, bi, cY, cZ, gc, bj, gd, ge, gf, gg, gh int32
	var gi, gj, gk, ai, gl, c0, gm, c1, c2, gn, gp int32
	var c3, h, f, p, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, au, gA int64
	var gB, c4, gC, av, c5, gD, gE, gF, gG, gH, c6, c7, c8, gI, gJ, gK int64
	var c9, gL, gM, gN, gO, L, da, db, gP, gQ, gR, gS, gT, gU, dc, gV int64
	var aw, gW, gX, gY, gZ, g0, g1, dd, de, df, g2, g3, g4, N, g5, g6 int64
	var g7, g8, aj, O, dg, dh, g9, ha, hb, hc, ak, t, di, ax, dj, hd int64
	var he, hf, dk, hg, hh, hi, hj, hk, hl, hm, hn, ho, dl, hp, hq, hr int64
	var dm, hs, ht, hu, hv, bk, P, dn, do, hw, hx, dp, hy, hz, hA, dq int64
	var ay, az, dr, ds, hB, dt, aA, n, du, dv, aB, hC, hD, hE, hF, hG int64
	var dw, hH, hI, hJ, hK, hL, hM, dx, dy, hN, hO, hP, dz, hQ, hR, hS int64
	var dA, hT, hU, aC, dB, hV, hW, hX, hY, hZ, h0, h1, bl, Q, dC, dD int64
	var h2, h3, dE, h4, h5, h6, dF, h7, h8, h9, dG, ia, aD, ib, ic, id int64
	var ie, F, G, dH, ig, bm, ih, ii, dI, ij, dJ, dK, dL, ik, dM, dN int64
	var il, im, in, aE, io, ip, iq, ir, is, it, iu, iv, iw, ix, dO int64
	var dP, i, g, bn, al, dQ, aF, bo, dR, iy, iz, dS, iA, dT, iB, dU float64
	var dV, iC, dW, iD, H, am, iE, dX, dY, dZ, an, r, d0, iF, iG, iH float64
	var d1, iI, bp, iJ, d2, d3, d4, iK, iL, aG, l, d5, iM, iN, iO, d6 float64
	var iP, bq, d7, iQ, br, iR, d8, d9, ea, iS, bs, eb, iT, iU, I, J float64
	var aH, iV, bt, ec, iW, iX, iY, iZ, aI float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ei, eP, eR, eS, e3, e6, fe, fi, fk, fp, fr, fs, fD, fG, fS, f1
	_ = gj
	R = 0
	c3 = 0
	dP = float64(0)
	ed = m.G0
	b = ed - 1840
	m.G0 = b
	j = l1 + 140
	ao = l1 + 48
	aJ = l1 + 64
	bu = -1
	aK = R
	e = R
	h = c3
	i = dP
	d = R
	f = c3
	g = dP
	s = R
	c = R
	aL = R
S:
	switch bu + -1 {
	case 0:
		q = aK
		t = f
		r = g
		u = s
		b2 = aL
		goto t
	case 1:
		k = aK
		n = h
		l = i
		o = s
		cv = aL
		goto u
	default:
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = p
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bv != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bw = Fn10114(m, ee, 2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = x + bw
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	by = x + bx
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	bn = *(*float64)(unsafe.Add(a, uint32(by)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(aM) & 255
	al = base.F64_convert_i32_u(bw)
	if 1 < uint32((aM+-1)&255) {
		goto U
	}
	dQ = float64(0)
	if base.F64_gt(bn, dQ)|base.F64_lt(bn, dQ) == 1 {
		goto v
	}
V:
	ej = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ej
W:
	bz = x + Z
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+32)))
	bo = *(*float64)(unsafe.Add(a, uint32(bz)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = base.I64_extend_i32_u(aN) & 255
	if 1 < uint32((aN+-1)&255) {
		goto X
	}
	dR = float64(0)
	if base.F64_gt(bo, dR)|base.F64_lt(bo, dR) == 1 {
		bB = Z
		goto w
	}
	ar = Z
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ar)
	eB = *(*int32)(unsafe.Add(a, uint32(x+ar)))
	bN = x + eB
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dc
	iC = *(*float64)(unsafe.Add(a, uint32(bN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gV
	Fn10157(m, b+1632, b+744, 484224, 4340688)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	Fn9881(m, b+1408, b+728, b+712)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gZ
	Fn9115(m, b+1424, b+696)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g1
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dd
	de = 37
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if eF != 2 {
		aU = 0
		v = s
		H = al
		N = de
		goto Y
	}
	dW = al
	df = de
Z:
	bO = s
aa:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bP
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if eG == bP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if g2 == 38 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
ad:
	aS = aJ
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	g3 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g4
	aT = *(*int32)(unsafe.Add(a, _consts[35]))
	eI = *(*int32)(unsafe.Add(a, uint32(j)))
	if eI == 2 {
		bO = aT
		goto aa
	}
	aU = aT
	v = aT
	H = dW
	N = df
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g8
	Fn9150(m, b+1376, b+680, b+664, aU)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aV = as + base.I32_trunc_sat_f64_u(iE)
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(eK) < 3 {
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if uint32(eL) <= 2 {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O = *(*int64)(unsafe.Add(a, uint32(as+eM)+16))
	if O == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(O) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = O
g:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(dh+-1) {
		goto ag
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 2
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aj
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = am
	aI = H
	aE = N
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aE
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = aI
	io = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = iv
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if ai == 0 {
		goto i
	}
	gl = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if c0 == gl {
		goto i
	}
	if uint32(ai) < uint32(c0) {
		goto ah
	}
	gm = *(*int32)(unsafe.Add(a, _consts[37]))
	c1 = int32(uint32(ai) >> 5)
	c2 = gm + c1&134217472 + c1&224
	iw = *(*int64)(unsafe.Add(a, uint32(c2)))
	ix = *(*int64)(unsafe.Add(a, uint32(c2)+16))
	if iw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(ai)>>4)))%64))&(ix^-1) == 0 {
		goto i
	}
ah:
	gn = *(*int32)(unsafe.Add(a, _consts[38]))
	gp = 1
	*(*uint8)(unsafe.Add(a, uint32(gn+int32(uint32(ai)>>9)))) = uint8(gp)
i:
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
b:
	m.G0 = b + 1840
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bl
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = br
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = gk + -1
	aI = l
	aE = n
	goto h
k:
	goto ai
a:
	gb = int32(m.ExcTag)
	il = int64(m.ExcVals[0])
	m.ExcPending = 0
	if gb == 0 {
		goto aj
	}
	m.ExcPending = 1
ak:
	return
d:
	bh = K + base.I32_trunc_sat_f64_u(aH)
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	cT = K + f3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dH
	iV = *(*float64)(unsafe.Add(a, uint32(cT)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ig
	Fn10157(m, b+960, b+72, 485184, 4340832)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bt
	if 1 < uint64(bm+-1) {
		goto al
	}
	ec = float64(0)
	if base.F64_gt(bt, ec)|base.F64_lt(bt, ec) == 1 {
		goto A
	}
B:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	cV = K + f8
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dL
	iX = *(*float64)(unsafe.Add(a, uint32(cV)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ik
	Fn10157(m, b+928, b+24, 3152, 4340976)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	Fn10015(m, b+8)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto j
u:
	if cv != 0 {
		goto am
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if fw == 4 {
		goto an
	}
	du = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+base.I32_trunc_sat_f64_u(l))))
	d5 = base.F64_convert_i32_u(cx)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d5
	cy = cw + cx
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(cy)+64)))
	iM = *(*float64)(unsafe.Add(a, uint32(cy)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dv
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	Fn9881(m, b+1168, b+456, b+440)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hE
	Fn9115(m, b+1184, b+424)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hG
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	fz = *(*int32)(unsafe.Add(a, uint32(k)))
	if fz != 4 {
		w = e
		bd = 0
		goto ao
	}
an:
	a8 = l1 + 64
	cz = e
ap:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fA == cA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	hH = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if hH == 38 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
as:
	a9 = a8
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hI = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hJ
	ba = *(*int32)(unsafe.Add(a, _consts[35]))
	fC = *(*int32)(unsafe.Add(a, uint32(k)))
	if fC == 4 {
		cz = ba
		goto ap
	}
	w = ba
	bd = ba
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h1
	Fn9150(m, b+1136, b+408, b+392, bd)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	br = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	be = z + base.I32_trunc_sat_f64_u(iR)
	fO = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(fO) < 3 {
		goto l
	}
	fP = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if uint32(fP) <= 2 {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(z+fQ)+16))
	if Q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(Q) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
m:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(dD+-1) {
		goto av
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto C
	}
	goto k
n:
	fp = 0
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
	co = cn + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = co
	fq = *(*int32)(unsafe.Add(a, _consts[40]))
	if cn < fq {
		cs = co
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	fr = 0
	cp = *(*int32)(unsafe.Add(a, _consts[39]))
	a6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if cp <= a6 {
		cq = a6
		goto aw
	}
	a7 = a6
ax:
	if a7 != 0 {
		goto ay
	}
	ad = 8
az:
	if ad < cp {
		a7 = ad
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ad
	cq = ad
aw:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[41]))
	cr = Fn8674(m, ft, cq*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[41])) = cr
	if cr != 0 {
		goto aA
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ck = base.I32_trunc_sat_f64_u(H)
	ac = as + ck
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+32)) = uint8(cl)
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = ay
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(a5)
	fm = *(*int32)(unsafe.Add(a, _consts[42]))
	fn = Fn10113(m, fm+4145, ck)
	a = m.M
	az = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = az
	dr = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dr
	ds = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(fn)
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = az
	Fn8718(m, b+1552, b+616, b+600, b+584)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cm = as + a5
	iL = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(cm)+24)) = iL
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(cm)+32)) = uint8(dt)
	if uint32(base.I32_wrap_i64(dt)) < 3 {
		at = v
		aG = H
		aA = N
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	Fn10056(m, a5)
	a = m.M
	at = v
	aG = H
	aA = N
	goto n
t:
	if b2 != 0 {
		goto aB
	}
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if eW == 3 {
		goto aC
	}
	di = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = di
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(r))))
	d0 = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = di
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d0
	b5 = b3 + b4
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(b5)+64)))
	iF = *(*float64)(unsafe.Add(a, uint32(b5)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dj
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9881(m, b+1344, b+200, b+184)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	he = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hf
	Fn9115(m, b+1536, b+168)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dk
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if eZ != 3 {
		A = d
		a2 = 0
		goto aD
	}
aC:
	aY = l1 + 64
	b6 = d
aE:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if e0 == b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if hg == 38 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
aH:
	aZ = aY
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hh = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hi
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e2 == 3 {
		b6 = a0
		goto aE
	}
	A = a0
	a2 = a0
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hv
	Fn9150(m, b+1312, b+152, b+136, a2)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	a3 = U + base.I32_trunc_sat_f64_u(iJ)
	fa = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fa) < 3 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(fb) <= 2 {
		goto o
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	P = *(*int64)(unsafe.Add(a, uint32(U+fc)+16))
	if P == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(P) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
p:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(do+-1) {
		goto aK
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bk
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = bp
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fl + -1
	aI = r
	aE = t
	goto h
e:
	eP = 0
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	bV = bU + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bV
	eQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if bU < eQ {
		bZ = bV
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	eR = 0
	bW = *(*int32)(unsafe.Add(a, _consts[39]))
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	if bW <= aW {
		bX = aW
		goto aL
	}
	aX = aW
aM:
	if aX != 0 {
		goto aN
	}
	ab = 8
aO:
	if ab < bW {
		aX = ab
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ab
	bX = ab
aL:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[41]))
	bY = Fn8674(m, eT, bX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[41])) = bY
	if bY != 0 {
		goto aP
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gO
	Fn9150(m, b+1536, b+792, b+776, bK)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aR = bL + base.I32_trunc_sat_f64_u(iB)
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(ex) < 3 {
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(ey) <= 2 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	L = *(*int64)(unsafe.Add(a, uint32(bL+ez)+16))
	if L == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(L) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = L
r:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(db+-1) {
		goto aR
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto J
	}
K:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = gU
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aI = dT
	aE = c9
	goto h
L:
	aO = l1 + 64
	bF = c
aS:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bG
	et = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if et == bG {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if gI == 38 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
aV:
	aP = aO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gJ = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gK
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if ev == 1 {
		bF = aQ
		goto aS
	}
	bK = aQ
	aq = aQ
	dT = dS
	c9 = c8
	goto I
T:
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gz
	au = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	switch bv + -1 {
	case 0:
		dS = aF
		c8 = au
		goto L
	case 1:
		dW = aF
		df = au
		goto Z
	case 2:
		aa = s
		an = aF
		ak = au
		goto e
	case 3:
		at = s
		aG = aF
		aA = au
		goto n
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	eg = m.G0
	ap = eg - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(ap))) = 33554836
	eh = *(*int32)(unsafe.Add(a, _consts[43]))
	ei = Fn9991(m, eh, 33554854, ap)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	B = j
	C = e
	F = h
	I = i
	D = d
	G = f
	J = g
	E = s
	K = x
	aH = al
	goto d
U:
	if aM&255 == 0 {
		Z = bx
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gr
	ef = Fn10003(m, b+904)
	a = m.M
	if ef == 0 {
		goto V
	}
	goto v
w:
	bC = x + bB
	el = 2
	*(*uint8)(unsafe.Add(a, uint32(bC)+48)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(bC)+40)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	en = *(*int32)(unsafe.Add(a, uint32(x+em)))
	bD = x + en
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c4
	iy = *(*float64)(unsafe.Add(a, uint32(bD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c4
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gC
	Fn10157(m, b+1616, b+872, 484304, 4340616)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	ep = *(*int32)(unsafe.Add(a, uint32(Y)))
	bE = x + ep
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c5
	iz = *(*float64)(unsafe.Add(a, uint32(bE)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = iz
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	Fn9870(m, b+1472, b+856, b+840, b+824)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gH
	Fn9115(m, b+1568, b+808)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c6
	c7 = 37
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if es != 1 {
		bK = 0
		aq = c
		dT = al
		c9 = c7
		goto I
	}
	dS = al
	c8 = c7
	goto L
X:
	if aN&255 == 0 {
		ar = Z
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gB
	ek = Fn10003(m, b+888)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ek == 0 {
		ar = bA
		goto x
	}
	bB = bA
	goto w
aT:
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = eu
	goto aV
aU:
	iA = *(*float64)(unsafe.Add(a, uint32(aO)))
	bH = base.I32_trunc_sat_f64_u(iA)
	if bH != 0 {
		goto aX
	}
	bI = 2
aY:
	*(*int32)(unsafe.Add(a, _consts[35])) = bI
	if bH != 0 {
		goto aZ
	}
	bJ = ao
a0:
	aP = bJ
	goto aW
aX:
	bI = 1
	goto aY
aZ:
	bJ = aO
	goto a0
q:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = da
	goto r
aQ:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1832)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
		bM = b + 1440
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto r
J:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto b
aR:
	if db == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gQ
	eA = Fn10003(m, b+760)
	a = m.M
	if eA == 0 {
		goto K
	}
	goto J
ab:
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = eH
	goto ad
ac:
	iD = *(*float64)(unsafe.Add(a, uint32(aJ)))
	bQ = base.I32_trunc_sat_f64_u(iD)
	if bQ != 0 {
		goto a1
	}
	bR = 2
a2:
	*(*int32)(unsafe.Add(a, _consts[35])) = bR
	if bQ != 0 {
		goto a3
	}
	bS = ao
a4:
	aS = bS
	goto ae
a1:
	bR = 1
	goto a2
a3:
	bS = aJ
	goto a4
f:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dg
	goto g
af:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
		bT = b + 1360
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto g
y:
	if aU != 2 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	goto b
ag:
	if dh == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ha
	eN = Fn10003(m, b+648)
	a = m.M
	if eN == 0 {
		goto z
	}
	goto y
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aj
	if 1 < uint64(aj+-1) {
		goto a6
	}
	dZ = float64(0)
	if base.F64_gt(am, dZ)|base.F64_lt(am, dZ) != 1 {
		aa = v
		an = H
		ak = N
		goto e
	}
	goto E
a6:
	if aj == 0 {
		aa = v
		an = H
		ak = N
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = j
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hc
	eO = Fn10003(m, b+632)
	a = m.M
	if eO != 0 {
		goto E
	}
	aa = v
	an = H
	ak = N
	goto e
H:
	eV = *(*int32)(unsafe.Add(a, _consts[41]))
	b0 = eV + bZ*164 + -164
	b1 = b + 924
	if b1 == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	q = j
	t = ak
	r = an
	u = aa
	b2 = 0
	goto t
aP:
	eU = *(*int32)(unsafe.Add(a, _consts[39]))
	bZ = eU
	goto H
aN:
	ab = aX << 1
	goto aO
a7:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	B = q
	C = e
	F = h
	I = i
	D = ci
	G = t
	J = r
	E = u
	K = cj
	aH = r
	goto d
aB:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = e4 + -1
	hj = *(*int64)(unsafe.Add(a, _consts[44]))
	if hj != 38 {
		goto N
	}
	iH = *(*float64)(unsafe.Add(a, _consts[45]))
	if base.I32_trunc_sat_f64_u(iH) != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hk = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hk
	hl = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hl
	Fn10015(m, b+216)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto j
aF:
	e1 = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = e1
	goto aH
aG:
	iG = *(*float64)(unsafe.Add(a, uint32(aY)))
	b8 = base.I32_trunc_sat_f64_u(iG)
	if b8 != 0 {
		goto a8
	}
	b9 = 2
a9:
	*(*int32)(unsafe.Add(a, _consts[35])) = b9
	if b8 != 0 {
		goto ba
	}
	ca = ao
bb:
	aZ = ca
	goto aI
a8:
	b9 = 1
	goto a9
ba:
	ca = aY
	goto bb
N:
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	e6 = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(r))))
	hm = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hm
	hn = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hn
	a1 = 2
	Fn9120(m, b+1552, a1)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	T = S + base.I32_trunc_sat_f64_u(d1)
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = 0
	iI = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(T)+32)) = iI
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(T)+17)) = uint8(ho)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(a1)
	cc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	if cc != 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	e7 = Fn10115(m, 485224)
	a = m.M
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(e7)
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	Fn9394(m, b+1232, b+248, 2296824, b+232)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bd:
	cd = S + cb
	*(*float64)(unsafe.Add(a, uint32(cd)+8)) = d1
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(cd)+16)) = uint8(dm)
	if uint32(base.I32_wrap_i64(dm)) < 3 {
		ci = d
		cj = S
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	Fn10056(m, cb)
	a = m.M
	B = q
	C = e
	F = h
	I = i
	D = d
	G = t
	J = r
	E = u
	K = S
	aH = r
	goto d
bc:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(cc)
	goto bd
o:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dn
	goto p
aJ:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
		*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
		ce = b + 1296
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto p
F:
	if a2 != 2 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*float64)(unsafe.Add(a, uint32(l0))) = bp
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ff + -1
	goto b
aK:
	if do == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hx
	fd = Fn10003(m, b+120)
	a = m.M
	if fd == 0 {
		goto G
	}
	goto F
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	a4 = 2
	Fn9120(m, b+1504, a4)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	V = U + base.I32_trunc_sat_f64_u(d4)
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(V)+17)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(V)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(a4)
	cf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	if cf != 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	fg = Fn10115(m, 485192)
	a = m.M
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(fg)
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	Fn9394(m, b+1264, b+104, 2296752, b+88)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
bg:
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cg = base.I32_trunc_sat_f64_u(iK)
	ch = U + cg
	*(*float64)(unsafe.Add(a, uint32(ch)+8)) = d4
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(ch)+16)) = uint8(dq)
	if uint32(base.I32_wrap_i64(dq)) < 3 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = q
	Fn10056(m, cg)
	a = m.M
bh:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fj + -1
	ci = A
	cj = U
	goto M
bf:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(cf)
	goto bg
D:
	fv = *(*int32)(unsafe.Add(a, _consts[41]))
	ct = fv + cs*164 + -164
	cu = b + 924
	if cu == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	k = j
	n = aA
	l = aG
	o = at
	cv = 0
	goto u
aA:
	fu = *(*int32)(unsafe.Add(a, _consts[39]))
	cs = fu
	goto D
ay:
	ad = a7 << 1
	goto az
bi:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = k
	C = ag
	F = n
	I = l
	D = d
	G = f
	J = g
	E = o
	K = ah
	aH = l
	goto d
am:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fE + -1
	hK = *(*int64)(unsafe.Add(a, _consts[44]))
	if hK != 38 {
		goto O
	}
	iO = *(*float64)(unsafe.Add(a, _consts[45]))
	if base.I32_trunc_sat_f64_u(iO) != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hL = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hM
	Fn10015(m, b+472)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto j
aq:
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = fB
	goto as
ar:
	iN = *(*float64)(unsafe.Add(a, uint32(a8)))
	cB = base.I32_trunc_sat_f64_u(iN)
	if cB != 0 {
		goto bj
	}
	cC = 2
bk:
	*(*int32)(unsafe.Add(a, _consts[35])) = cC
	if cB != 0 {
		goto bl
	}
	cD = ao
bm:
	a9 = cD
	goto at
bj:
	cC = 1
	goto bk
bl:
	cD = a8
	goto bm
O:
	dx = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dx
	fG = 0
	dy = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = y + base.I32_trunc_sat_f64_u(l)
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	bb = 2
	Fn9120(m, b+1040, bb)
	a = m.M
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hO
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	W = y + base.I32_trunc_sat_f64_u(d6)
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = 0
	iP = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(W)+32)) = iP
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(W)+17)) = uint8(hP)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bb)
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	if cF != 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	fH = Fn10115(m, 485288)
	a = m.M
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dz
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(fH)
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dz
	Fn9394(m, b+1008, b+568, 2296968, b+552)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
bo:
	cG = y + cE
	*(*float64)(unsafe.Add(a, uint32(cG)+8)) = d6
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(cG)+16)) = uint8(dA)
	if uint32(base.I32_wrap_i64(dA)) < 3 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	Fn10056(m, cE)
	a = m.M
bp:
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	cI = y + cH
	fJ = 7
	*(*uint8)(unsafe.Add(a, uint32(cI)+32)) = uint8(fJ)
	*(*int64)(unsafe.Add(a, uint32(cI)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	Fn10056(m, cH)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(ae)))
	cJ = y + fK
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+48)))
	bq = *(*float64)(unsafe.Add(a, uint32(cJ)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = base.I64_extend_i32_u(bc) & 255
	if 1 < uint32((bc+-1)&255) {
		goto bq
	}
	d7 = float64(0)
	if base.F64_gt(bq, d7)|base.F64_lt(bq, d7) == 1 {
		goto P
	}
	ag = e
	ah = y
	goto c
bn:
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(cF)
	goto bo
P:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dB
	iQ = *(*float64)(unsafe.Add(a, uint32(ae)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hX
	Fn9870(m, b+976, b+520, b+504, b+488)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ag = e
	ah = y
	goto c
bq:
	if bc&255 == 0 {
		ag = e
		ah = y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hU
	fL = Fn10003(m, b+536)
	a = m.M
	if fL == 0 {
		ag = e
		ah = y
		goto c
	}
	goto P
l:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dC
	goto m
au:
	if Q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
		*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
		cK = b + 1120
		*(*int64)(unsafe.Add(a, uint32(cK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto m
C:
	if bd != 2 {
		goto br
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fT + -1
	goto b
av:
	if dD == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h3
	fR = Fn10003(m, b+376)
	a = m.M
	if fR == 0 {
		goto k
	}
	goto C
br:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	bf = 2
	Fn9120(m, b+1504, bf)
	a = m.M
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	X = z + base.I32_trunc_sat_f64_u(ea)
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(X)+17)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(X)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bf)
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	if cL != 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	fU = Fn10115(m, 485256)
	a = m.M
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dE
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dE
	Fn9394(m, b+1088, b+360, 2296896, b+344)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
bt:
	iS = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	cM = base.I32_trunc_sat_f64_u(iS)
	cN = z + cM
	*(*float64)(unsafe.Add(a, uint32(cN)+8)) = ea
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(cN)+16)) = uint8(dF)
	if uint32(base.I32_wrap_i64(dF)) < 3 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	Fn10056(m, cM)
	a = m.M
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	af = z + base.I32_trunc_sat_f64_u(l)
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	cP = z + cO
	fW = 7
	*(*uint8)(unsafe.Add(a, uint32(cP)+32)) = uint8(fW)
	*(*int64)(unsafe.Add(a, uint32(cP)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	Fn10056(m, cO)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	cQ = z + fX
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+48)))
	bs = *(*float64)(unsafe.Add(a, uint32(cQ)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = base.I64_extend_i32_u(bg) & 255
	if 1 < uint32((bg+-1)&255) {
		goto bv
	}
	eb = float64(0)
	if base.F64_gt(bs, eb)|base.F64_lt(bs, eb) == 1 {
		goto Q
	}
s:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = f2 + -1
	ag = w
	ah = z
	goto c
bs:
	*(*uint16)(unsafe.Add(a, uint32(X)+6)) = uint16(cL)
	goto bt
Q:
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h9
	iT = *(*float64)(unsafe.Add(a, uint32(af)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(cR)
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	cS = z + cR
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	iU = *(*float64)(unsafe.Add(a, uint32(cS)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dG
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ia
	Fn10157(m, b+1520, b+312, 3152, 4340760)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	id = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ie
	Fn9870(m, b+1056, b+296, b+280, b+264)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto s
bv:
	if bg&255 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = k
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h8
	fY = Fn10003(m, b+328)
	a = m.M
	if fY == 0 {
		goto s
	}
	goto Q
A:
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	cU = K + f6
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dI
	iW = *(*float64)(unsafe.Add(a, uint32(cU)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ij
	Fn10157(m, b+944, b+40, 3152, 4340904)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto b
al:
	if bm == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1780)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1804)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1816)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1828)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1836)) = B
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ii
	f5 = Fn10003(m, b+56)
	a = m.M
	if f5 == 0 {
		goto B
	}
	goto A
aj:
	cW = int32(il)
	m.G0 = b
	cX = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = b + 924
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cZ == 0 {
		goto R
	}
	if cY == 0 {
		goto R
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gc == cY {
		goto bw
	}
	bj = 0
bx:
	if bj != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(b)+1836))
		ge = *(*int32)(unsafe.Add(a, uint32(b)+1832))
		gf = *(*int32)(unsafe.Add(a, uint32(b)+1828))
		iY = *(*float64)(unsafe.Add(a, uint32(b)+1816))
		im = *(*int64)(unsafe.Add(a, uint32(b)+1808))
		gg = *(*int32)(unsafe.Add(a, uint32(b)+1804))
		iZ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
		in = *(*int64)(unsafe.Add(a, uint32(b)+1784))
		gh = *(*int32)(unsafe.Add(a, uint32(b)+1780))
		bu = bj
		aK = gd
		e = gh
		h = in
		i = iZ
		d = gg
		f = im
		g = iY
		s = gf
		c = ge
		aL = cX
		goto S
	}
	Fn66(m, bi, cX)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bj = cZ
	goto bx
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ea, b, eb, ec, a1, c, J, ed, K, ab, ee, a2, a3, a4, ef, eg int32
	var eh, ei, a5, y, ej, L, ac, ek, a6, a7, a8, a9, el, em, en, eo int32
	var ep, eq, er, es, et, v, ad, ba, bb, bc, bd, i, eu, ev, be, ew int32
	var ex, ey, bf, N, ez, O, ae, eA, bg, bh, bi, eB, eC, z, af, bj int32
	var ag, eD, bk, ah, P, eE, eF, eG, eH, bl, bm, ai, Q, eI, eJ, eK int32
	var eL, w, bn, eM, R, eN, eO, S, eP, eQ, bo, eR, eS, eT, bp, eU int32
	var eV, eW, bq, br, eX, eY, eZ, e0, e1, bs, aj, e, bt, e2, e3, e4 int32
	var ak, e5, e6, e7, bu, bv, e8, e9, fa, A, B, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, bw, bx, fk, by, T, fl, U, al, fm, bz, bA, bB int32
	var fn, fo, fp, fq, bC, am, g, bD, fr, fs, ft, an, fu, fv, fw, bE int32
	var bF, fx, fy, fz, fA, bG, ao, f, bH, fB, fC, fD, ap, fE, fF, fG int32
	var bI, bJ, fH, fI, fJ, bK, fK, aq, ar, bL, as, h, bM, fL, fM, fN int32
	var fO, fP, fQ, bN, bO, fR, fS, fT, C, V, fU, fV, fW, fX, D, E int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, F, W, ga, gb int32
	var gc, bP, X, bQ, bR, G, at, gd, ge, gf, gg, gh, gi, gj, gk, bS int32
	var bT, j, bU, au, gl, gm, gn, gp, gq, gr, gs, gt, bV, bW, gu, gv int32
	var gw int32
	var d, gx, gy, gz, gA, bX, bY, gB, gC, x, bZ, gD, gE, gF, b0, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, av, gQ, gR, gS, gT, gU, b1 int64
	var b2, gV, gW, gX, gY, b3, gZ, g0, g1, g2, aw, g3, g4, g5, g6, g7 int64
	var ax, b4, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, b5, hi, hj, Y int64
	var b6, hk, hl, hm, b7, b8, hn, b9, ho, hp, hq, hr, hs, ca, ht, cb int64
	var hu, hv, hw, hx, hy, cc, hz, hA, cd, ce, cf, hB, hC, hD, hE, hF int64
	var hG, hH, cg, hI, hJ, hK, hL, ay, ch, ci, cj, hM, hN, ck, cl, k int64
	var hO, hP, l, cm, cn, hQ, hR, hS, hT, hU, co, cp, hV, cq, hW, az int64
	var cr, hX, hY, cs, hZ, h0, ct, cu, aA, aB, h1, h2, cv, cw, h3, h4 int64
	var cx, cy, cz, h5, h6, cA, cB, h7, h8, h9, ia, ib, cC, cD, cE, cF int64
	var ic, id, ie, ig, ih, ii, cG, cH, aC, aD, cI, cJ, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, cK, ix, cL, cM, iy, iz int64
	var cN, cO, n, iA, iB, iC, iD, o, cP, cQ, iE, iF, iG, iH, iI, iJ int64
	var iK, cR, iL, cS, cT, iM, iN, cU, cV, p, iO, iP, iQ, iR, q, cW int64
	var cX, iS, iT, iU, iV, iW, iX, iY, cY, iZ, cZ, c0, i0, i1, c1, c2 int64
	var r, i2, i3, i4, i5, s, c3, c4, i6, i7, i8, i9, ja, c5, c6, jb int64
	var c7, jc, jd, je, aE, aF, aG, aH, aI, aJ, jf, jg, jh, ji, c8, c9 int64
	var jj, da, jk, jl, jm, aK, aL, aM, aN, db, dc, jn, jo, dd, de, df int64
	var dg, jp, jq, jr, js, dh, jt, ju, di, dj, dk, dl, jv, jw, jx, jy int64
	var dm, dn, do, dp, jz, jA, dq, dr, jB, jC, jD, jE, ds, dt, jF, du int64
	var jG, jH, jI, Z, aa, dv, dw, jJ, jK, jL, jM, jN, jO, t, dx, dy int64
	var jP, dz, jQ, jR, jS, aO, jT, jU, jV, aP, aQ, aR, aS, jW, jX, jY int64
	var jZ, dA, j0, j1, dB, dC, dD, dE, u, j2, aT, dF, j3, j4, aU, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn, ko, kp, kq, kr, ks, aV, aW, aX, aY, kt, ku, kv, kw, dG int64
	var kx, ky, kz, kA, dH, dI, dJ, dK, dL, dM, dN, dO, dP, kB, kC, H float64
	var dQ, kD, dR, dS, aZ, kE, kF, kG, kH, kI, kJ, dT, dU, kK, kL, dV float64
	var dW, kM, dX, dY, kN, kO, kP, kQ, kR, dZ, d0, kS, kT, kU, d1, d2 float64
	var kV, kW, kX, d3, d4, d5, d6, kY, I, d7, d8, kZ, k0, d9, k1, a0 float64
	ea = m.G0
	b = ea - 4928
	m.G0 = b
	if 33030144 <= uint32(b+2848) {
		goto L
	}
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eb-(b+2848)) < 131073 {
		goto L
	}
	Fn8678(m, b+2848)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
L:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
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
	a1 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	kx = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gx == 7 {
		goto af
	}
	J = a1
ag:
	if J == 0 {
		K = a1
		goto ah
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ed
ah:
	if K == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[50])))
	if int32(uint32(ab)>>16) != K {
		goto M
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	a2 = c + ee
	a3 = ab & 65535
	a4 = a3 << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gy
	ky = *(*float64)(unsafe.Add(a, uint32(a2+a4+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ky
ai:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bX
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gC
	Fn3774(m, b+4912, b+2176)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = x
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = x
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = x
	Fn9311(m, b+2800, b+2160, b+2144)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if ei == 0 {
		goto aj
	}
	a5 = 0
	kz = *(*float64)(unsafe.Add(a, uint32(l2)))
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gF == 7 {
		goto ak
	}
	y = a5
al:
	if y == 0 {
		L = a5
		goto am
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	L = ej
am:
	if L == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[53])))
	if int32(uint32(ac)>>16) != L {
		goto N
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	ek = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a6 = c + ek
	a7 = ac & 65535
	a8 = 3
	a9 = a7 << (uint(a8) % 32)
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(a6+a9+ac&65528)+8)) = kA
	*(*uint8)(unsafe.Add(a, uint32(a6+a7+a9&524224))) = uint8(b0)
	if uint32(base.I32_wrap_i64(b0)) < uint32(a8) {
		goto O
	}
	Fn10056(m, y)
	a = m.M
O:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gN
P:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gP
	Fn10157(m, b+4912, b+2096, 433384, 3729192)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = av
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gQ
	if 1 < uint64(av+-1) {
		goto an
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) != 1 {
		goto e
	}
f:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	m.G0 = b + 4928
	return
a:
	return
af:
	J = base.I32_trunc_sat_f64_u(kx)
	goto ag
M:
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gA
	Fn9162(m, b+4912, b+2192, 430584, 3728688)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto ai
b:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cG
	Fn10157(m, b+4912, b+1216, 217536, 3730056)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aD
	cI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cI
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(bw)
	bx = c + bw
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+736)))
	kO = *(*float64)(unsafe.Add(a, uint32(bx)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cJ
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = in
	Fn9876(m, b+4912, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 0
	by = 0
	kP = *(*float64)(unsafe.Add(a, uint32(l2)))
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if io == 7 {
		goto ao
	}
	T = by
ap:
	if T == 0 {
		U = by
		goto aq
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = fl
aq:
	if U == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[56])))
	if int32(uint32(al)>>16) != U {
		goto Q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bz = c + fm
	bA = al & 65535
	bB = bA << 3
	*(*int64)(unsafe.Add(a, uint32(bz+bB+al&65528)+8)) = 0
	fn = 2
	*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))) = uint8(fn)
ar:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iw
	Fn10157(m, b+4912, b+1104, 433160, 2255496)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cK
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ix
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cL
	cM = cK & 4294967295
	if cM == 72 {
		goto as
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iz
	Fn9115(m, b+4912, b+1088)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cN
	Fn10116(m, b+1072)
	a = m.M
as:
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bC = base.I32_trunc_sat_f64_u(kQ)
	am = c + bC
	g = 0
at:
	if cM != 72 {
		goto au
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if bD <= g {
		goto g
	}
	if uint32(bD) <= uint32(g) {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(fr) <= uint32(g) {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+fs+g<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = n
i:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dt
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jF
	if base.I32_wrap_i64(dt) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(bC)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = du
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jG
	Fn9424(m, b+4912, b+432, g)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jI
aw:
	F = b + 2704
	W = g + 1
j:
	Z = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	Fn10157(m, b+4912, b+416, 217416, 3730200)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dv
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jK
	Fn9881(m, b+2512, b+400, b+384)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jM
	Fn9551(m, b+4912, b+368)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jO
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bP = base.I32_trunc_sat_f64_u(kY)
	X = c + bP
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if bQ < 1 {
		goto ax
	}
	bR = bQ
	G = 0
	at = c
ay:
	if uint32(bR) <= uint32(G) {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(gd) <= uint32(G) {
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(X)+4))
	t = *(*int64)(unsafe.Add(a, uint32(at+ge)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = t
l:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dy
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jP
	if base.I32_wrap_i64(dy) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(bP)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jQ
	Fn9424(m, b+4912, b+352, G)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jS
aA:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aO
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jV
	I = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	Fn10157(m, b+4912, b+336, 268120, 3730272)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn10157(m, b+4912, b+320, 433120, 3730344)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jZ
	Fn9870(m, b+2288, b+304, b+288, b+272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(dA+-1) {
		goto aB
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) != 1 {
		goto m
	}
R:
	bV = G + 1
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if bV < bW {
		bR = bW
		G = bV
		at = at + 8
		goto ay
	}
ax:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ks
	Fn10157(m, b+4912, b+64, 268120, 3730488)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn10157(m, b+4912, b+48, 434320, 3730560)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b))) = kw
	Fn9870(m, b+4912, b+32, b+16, b)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	g = W
	goto at
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	y = base.I32_trunc_sat_f64_u(kz)
	goto al
N:
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gJ
	Fn9166(m, b+4912, b+2128, 433376, b+2112, 3729048, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto O
aC:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g7
	v = 0
	ad = 2
	ba = Fn10106(m, v, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ba))) = v
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ax
	dN = base.F64_convert_i32_u(ba)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = dN
	bb = Fn10106(m, v, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bb))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ax
	dO = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = dO
	bc = Fn10106(m, v, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bc))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ax
	dP = base.F64_convert_i32_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = dP
	bd = 3
	Fn9120(m, b+2720, bd)
	a = m.M
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	i = c + base.I32_trunc_sat_f64_u(kB)
	eu = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(eu)
	ev = 18504
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(ev)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dN
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dO
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dP
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if be != 0 {
		goto aD
	}
	ew = Fn10115(m, 434632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ew)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b4
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ha
	Fn9394(m, b+4912, b+1952, 2255352, b+1936)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
aE:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hc
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ey == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 4607182418800017408
	bf = 0
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hd == 7 {
		goto aG
	}
	N = bf
aH:
	if N == 0 {
		O = bf
		goto aI
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = ez
aI:
	if O == 0 {
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[58])))
	if int32(uint32(ae)>>16) != O {
		goto S
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bg = c + eA
	bh = ae & 65535
	bi = bh << 3
	*(*int64)(unsafe.Add(a, uint32(bg+bi+ae&65528)+8)) = 4607182418800017408
	eB = 2
	*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))) = uint8(eB)
aJ:
	b5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b5
	H = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = H
	z = c + l1
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	dQ = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = dQ
	bj = c + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+736)))
	kD = *(*float64)(unsafe.Add(a, uint32(bj)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto aK
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) != 1 {
		goto T
	}
n:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hA
	Fn10157(m, b+4912, b+1712, 97528, 3729768)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cd
	eW = Fn10129(m, b+1696, 98256, 7)
	a = m.M
	if eW != 0 {
		goto b
	}
	cf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cf
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(bq)
	br = c + bq
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(br)+736)))
	kJ = *(*float64)(unsafe.Add(a, uint32(br)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hD
	Fn10157(m, b+2704, b+1680, 97528, 3729840)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hH
	Fn9878(m, b+2544, b+1664, b+1648)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(cg+-1) {
		goto aL
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto U
	}
	goto b
e:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gU
	Fn10157(m, b+4912, b+2064, 430584, 3729264)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b1
	Fn10157(m, b+2784, b+2048, 106808, 3729336)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gY
	Fn9881(m, b+2448, b+2032, b+2016)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(b3+-1) {
		goto aM
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) != 1 {
		goto o
	}
c:
	goto aC
an:
	if av == 0 {
		goto e
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gS
	en = Fn10003(m, b+2080)
	a = m.M
	if en != 0 {
		goto f
	}
	goto e
o:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g2
	Fn10157(m, b+2816, b+1984, 317016, 3729120)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aw
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = g3
	if 1 < uint64(aw+-1) {
		goto aN
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto P
	}
	goto c
aM:
	if b3 == 0 {
		goto o
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g0
	er = Fn10003(m, b+2000)
	a = m.M
	if er != 0 {
		goto c
	}
	goto o
aN:
	if aw == 0 {
		goto c
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g5
	et = Fn10003(m, b+1968)
	a = m.M
	if et != 0 {
		goto P
	}
	goto c
aD:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(be)
	goto aE
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	N = base.I32_trunc_sat_f64_u(kC)
	goto aH
S:
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hh
	Fn9166(m, b+4912, b+1920, 433384, b+1904, 3729408, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aJ
V:
	Y = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aZ
	P = c + ah
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+752)))
	kE = *(*float64)(unsafe.Add(a, uint32(P)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b6
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hk
	Fn10157(m, b+2640, b+1872, 6328, 3729480)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hm
	Fn10157(m, b+2624, b+1856, 434672, 3729552)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b7
	Fn10157(m, b+4912, b+1840, 221328, 3729624)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hn
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = kF
	eH = 2
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[60]))))
	ai = bl * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[61])))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	if uint32(eI) <= uint32(Q) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[61]))) = Q + bm
	eJ = *(*int32)(unsafe.Add(a, _consts[63]))
	eK = 72
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(Q)>>4)))) = uint8(eK)
	w = Q
aP:
	bn = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	R = eM + w
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	eN = *(*int32)(unsafe.Add(a, _consts[42]))
	eO = Fn10113(m, eN+2703, l1)
	a = m.M
	Fn9120(m, b+2576, 2)
	a = m.M
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	S = c + base.I32_trunc_sat_f64_u(kG)
	eP = 6
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(eP)
	*(*float64)(unsafe.Add(a, uint32(S)+24)) = base.F64_convert_i32_u(eO)
	eQ = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(eQ)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if bo != 0 {
		goto aQ
	}
	eR = Fn10115(m, 434688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(eR)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b9
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hq
	Fn9394(m, b+4912, b+1824, 2255424, b+1808)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
aR:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hs
	Fn10112(m, w, 0, b+1792)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = c + eT
	kH = *(*float64)(unsafe.Add(a, uint32(bp)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = kH
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ca
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ht
	Fn10112(m, w, 1, b+1776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(w)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cb
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hy
	Fn9870(m, b+4912, b+1760, b+1744, b+1728)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	kI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(P)+736)) = uint8(cc)
	*(*float64)(unsafe.Add(a, uint32(P)+728)) = kI
	if uint32(base.I32_wrap_i64(cc)) < 3 {
		goto n
	}
	Fn10056(m, ah)
	a = m.M
	goto n
T:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = bk
	aZ = base.F64_convert_i32_u(bk)
	goto V
aK:
	if ag&255 == 0 {
		ah = af
		aZ = dQ
		goto V
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hj
	eD = Fn10003(m, b+1888)
	a = m.M
	if eD != 0 {
		goto n
	}
	goto T
aO:
	eL = Fn10019(m, bm, 72)
	a = m.M
	w = eL
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(bo)
	goto aR
U:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hL
	Fn10157(m, b+4912, b+1616, 214544, 3729912)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ay
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ch
	cj = ay & 4294967295
	if cj == 72 {
		goto aS
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hN
	Fn9115(m, b+4912, b+1600)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ck
	Fn10116(m, b+1584)
	a = m.M
aS:
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	bs = base.I32_trunc_sat_f64_u(kK)
	aj = c + bs
	e = 0
W:
	if cj != 72 {
		goto aT
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt <= e {
		goto p
	}
	if uint32(bt) <= uint32(e) {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(e2) <= uint32(e) {
		goto q
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+e3+e<<3)))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
r:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cp
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hV
	if base.I32_wrap_i64(cp) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(bs)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cq
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hW
	Fn9424(m, b+2672, b+1520, e)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
aV:
	A = e + 1
	B = b + 2672
s:
	az = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = az
	cr = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = az
	if base.I32_wrap_i64(az) != 6 {
		goto aW
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hY
	Fn8778(m, b+2352, b+1408)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(cs+-1) {
		goto aX
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto X
	}
Y:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cF
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cE
	Fn9876(m, b+4912, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ig
aY:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ii
	e = A
	goto W
aL:
	if cg == 0 {
		goto b
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hJ
	eZ = Fn10003(m, b+1632)
	a = m.M
	if eZ == 0 {
		goto b
	}
	goto U
q:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = co
	goto r
p:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if hS != 0 {
		goto aZ
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(kM) == 0 {
		goto b
	}
aZ:
	Fn10117(m)
	a = m.M
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hU
	Fn9116(m, b+4912, b+1536)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto b
aT:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hP
	Fn9207(m, b+2592, b+1568)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	ak = c + base.I32_trunc_sat_f64_u(kL)
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(e5) < 3 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(e6) <= 2 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+e7)+16))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = l
u:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(cn+-1) {
		goto a1
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) != 1 {
		A = e
		B = b + 2592
		goto s
	}
	goto p
aU:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
t:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cm
	goto u
a0:
	if l&4398046511104 != 0 {
		bu = b + 2368
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto u
a1:
	bv = b + 2592
	if cn == 0 {
		A = e
		B = bv
		goto s
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hR
	e8 = Fn10003(m, b+1552)
	a = m.M
	if e8 == 0 {
		A = e
		B = bv
		goto s
	}
	goto p
aW:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cx
	Fn10157(m, b+4912, b+1504, 96720, 6214776)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = kN
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cz
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h6
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cB
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cA
	Fn9933(m, b+4912, b+1488, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ib
	e = A
	goto W
X:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ct
	Fn10157(m, b+4912, b+1376, 96720, 3729984)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h2
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cw
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cv
	Fn9933(m, b+2656, b+1360, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto aY
aX:
	if cs == 0 {
		goto Y
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h0
	fb = Fn10003(m, b+1392)
	a = m.M
	if fb == 0 {
		goto Y
	}
	goto X
ao:
	T = base.I32_trunc_sat_f64_u(kP)
	goto ap
Q:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = is
	Fn9166(m, b+4912, b+1136, 433384, b+1120, 3730128, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto ar
h:
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ds
	goto i
g:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if iG != 0 {
		goto a2
	}
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(kS) == 0 {
		goto a3
	}
a2:
	Fn10117(m)
	a = m.M
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = iI
	Fn9116(m, b+4912, b+1024)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
a3:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iK
	Fn10157(m, b+4912, b+1008, 431216, 2255568)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cR
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iL
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cS
	cT = cR & 4294967295
	if cT == 72 {
		goto a4
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iN
	Fn9115(m, b+4912, b+992)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cU
	Fn10116(m, b+976)
	a = m.M
a4:
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bG = base.I32_trunc_sat_f64_u(kT)
	ao = c + bG
	f = 0
Z:
	if cT != 72 {
		goto a5
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bH <= f {
		goto v
	}
	if uint32(bH) <= uint32(f) {
		goto w
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(fB) <= uint32(f) {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+fC+f<<3)))
	if p == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(p) {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = p
x:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c9
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jj
	if base.I32_wrap_i64(c9) != 0 {
		goto a7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(bG)
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = da
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jk
	Fn9424(m, b+4912, b+720, f)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jm
a7:
	D = b + 2704
	E = f + 1
y:
	aK = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	Fn10157(m, b+4912, b+704, 268120, 3730632)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	Fn10157(m, b+4912, b+688, 433120, 3730704)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = db
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jo
	Fn10157(m, b+4912, b+672, 214592, 3730776)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dd
	Fn10157(m, b+4912, b+656, 368, 3730848)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dg
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	Fn9870(m, b+2496, b+640, b+624, b+608)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(dh+-1) {
		goto a8
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) == 1 {
		goto aa
	}
ab:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dm
	Fn10157(m, b+4912, b+512, 434416, 3730992)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = do
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jA
	Fn10157(m, b+4912, b+496, 214592, 3731064)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dr
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dq
	Fn9870(m, b+4912, b+480, b+464, b+448)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f = E
	goto Z
au:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iB
	Fn9207(m, b+4912, b+1056)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iD
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	an = c + base.I32_trunc_sat_f64_u(kR)
	fu = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fu) < 3 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(fv) <= 2 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+fw)+16))
	if o == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(o) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = o
A:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(cQ+-1) {
		goto ba
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) != 1 {
		F = b + 2592
		W = g
		goto j
	}
	goto g
av:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
z:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cP
	goto A
a9:
	if o&4398046511104 != 0 {
		bE = b + 2320
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto A
ba:
	bF = b + 2592
	if cQ == 0 {
		F = bF
		W = g
		goto j
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iF
	fx = Fn10003(m, b+1040)
	a = m.M
	if fx == 0 {
		F = bF
		W = g
		goto j
	}
	goto g
w:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c8
	goto x
v:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if iU != 0 {
		goto bb
	}
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(kV) == 0 {
		goto bc
	}
bb:
	Fn10117(m)
	a = m.M
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iW
	Fn9116(m, b+4912, b+928)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
bc:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iY
	Fn10157(m, b+4912, b+912, 431136, 2255640)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iZ
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cZ
	bK = 0
	c0 = cY & 4294967295
	if c0 == 72 {
		aq = bK
		goto bd
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i1
	Fn9115(m, b+4912, b+896)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c1
	Fn10116(m, b+880)
	a = m.M
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	aq = base.I32_trunc_sat_f64_u(kW)
bd:
	ar = c + aq
	kX = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bL = base.I32_trunc_sat_f64_u(kX)
	as = c + bL
	h = bK
be:
	if c0 != 72 {
		goto bf
	}
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if bM <= h {
		goto B
	}
	if uint32(bM) <= uint32(h) {
		goto C
	}
	fL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(fL) <= uint32(h) {
		goto C
	}
	fM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+fM+h<<3)))
	if r == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(r) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
D:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c6
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jb
	if base.I32_wrap_i64(c6) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(bL)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c7
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jc
	Fn9424(m, b+4912, b+816, h)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = je
bh:
	C = b + 2704
	V = h + 1
E:
	aE = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	Fn10157(m, b+4912, b+800, 268120, 3731136)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aG
	Fn10157(m, b+4912, b+784, 434320, 3731208)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ji
	Fn9870(m, b+4912, b+768, b+752, b+736)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	h = V
	goto be
a5:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iP
	Fn9207(m, b+4912, b+960)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iR
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ap = c + base.I32_trunc_sat_f64_u(kU)
	fE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(fE) < 3 {
		goto F
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(fF) <= 2 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+fG)+16))
	if q == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(q) {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = q
G:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(cX+-1) {
		goto bj
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		D = b + 2592
		E = f
		goto y
	}
	goto v
a6:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto x
F:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cW
	goto G
bi:
	if q&4398046511104 != 0 {
		bI = b + 2240
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto G
bj:
	bJ = b + 2592
	if cX == 0 {
		D = bJ
		E = f
		goto y
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iT
	fH = Fn10003(m, b+944)
	a = m.M
	if fH == 0 {
		D = bJ
		E = f
		goto y
	}
	goto v
C:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c5
	goto D
B:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if i8 != 0 {
		goto bk
	}
	if aq == 0 {
		goto f
	}
bk:
	Fn10117(m)
	a = m.M
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ja
	Fn9116(m, b+4912, b+832)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto f
bf:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i3
	Fn9207(m, b+4912, b+864)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = i5
	fO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(fO) < 3 {
		goto H
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(fP) <= 2 {
		goto H
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+fQ)+16))
	if s == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(s) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = s
I:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(c4+-1) {
		goto bm
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) != 1 {
		C = b + 2592
		V = h
		goto E
	}
	goto B
bg:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto D
H:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c3
	goto I
bl:
	if s&4398046511104 != 0 {
		bN = b + 2208
		*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto I
bm:
	bO = b + 2592
	if c4 == 0 {
		C = bO
		V = h
		goto E
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i7
	fR = Fn10003(m, b+848)
	a = m.M
	if fR == 0 {
		C = bO
		V = h
		goto E
	}
	goto B
aa:
	di = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	Fn10157(m, b+2688, b+576, 431352, 3730920)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dk
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jy
	Fn9870(m, b+4912, b+560, b+544, b+528)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f = E
	goto Z
a8:
	if dh == 0 {
		goto ab
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ju
	f3 = Fn10003(m, b+592)
	a = m.M
	if f3 == 0 {
		goto ab
	}
	goto aa
k:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dx
	goto l
az:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dB
	Fn10157(m, b+4912, b+240, 434416, 3730416)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dD
	bS = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if bS != 72 {
		goto bn
	}
	if aO != 1 {
		goto J
	}
	if base.F64_gt(I, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	j = base.I32_trunc_sat_f64_u(I)
bo:
	if 2147483646 < uint32(j) {
		goto ad
	}
	if base.F64_ne(I, base.F64_convert_i32_u(j)) != 0 {
		goto ad
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	bU = base.I32_trunc_sat_f64_u(kZ)
	au = c + bU
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(gl) <= uint32(j) {
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(gm) <= uint32(j) {
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+gn+j<<3)))
	if u == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(u) {
		goto bp
	}
	aU = 1
	a0 = base.F64_reinterpret_i64(u)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = a0
K:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kq
	Fn9870(m, b+4912, b+112, b+96, b+80)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto R
aB:
	if dA == 0 {
		goto m
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j1
	gj = Fn10003(m, b+256)
	a = m.M
	if gj != 0 {
		goto R
	}
	goto m
J:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ki
	Fn9878(m, b+4912, b+192, b+176)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kk
	goto K
bn:
	if bS&-129 != 67 {
		goto J
	}
	if aO != 1 {
		goto J
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kc
	Fn9060(m, b+4912, b+224, b+208)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ke
	goto K
ac:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bq
	}
	bT = 0
br:
	j = bT
	goto bo
bq:
	bT = -1
	goto br
ad:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j8
	Fn9878(m, b+2608, b+160, b+144)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto K
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(bU)
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j3
	Fn9424(m, b+4912, b+128, j)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	aU = j4
	a0 = k1
	goto ae
bp:
	if u&4398046511104 == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	aT = j2
	d9 = k0
bt:
	if base.I32_wrap_i64(aT) != 0 {
		aU = aT
		a0 = d9
		goto ae
	}
	goto d
bs:
	aT = int64(uint64(u)>>43) & 255
	d9 = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto bt
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, n, c, e, J, f, i, K, o, p, q, L, N int32
	var O, P, r, g, Q, h, j, R, s, t, u, S, T, v, U, V int32
	var w, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, k, l, ag, ah, ai, aj, ak, al, x int64
	var am, an, ao, ap, aq, ar, as, at, y, z, A, au, av, aw, ax, ay int64
	var az, aA, aB, aC, B, aD, aE, aF, C, D, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP int64
	var aQ, aR, E, F, aS, aT, aU, aV float64
	G = m.G0
	b = G - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + K
	p = i & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	aR = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aR
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn9870(m, b+352, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn10157(m, b+448, b+240, 128088, 3589800)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(x+-1) {
		goto l
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	w = c + l1
	aV = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aV
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn10157(m, b+416, b+112, 376, 3590016)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn8763(m, b+336, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	D = 4687663371418337280
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn9218(m, b+400, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto i
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn9162(m, b+352, b+304, 309440, 3589728)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	r = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto m
	}
	g = r
n:
	if g == 0 {
		h = r
		goto o
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
o:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + R
	t = j & 65535
	u = t << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	aT = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aT
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	T = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	v = c + T
	aU = *(*float64)(unsafe.Add(a, uint32(v)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aU
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn10157(m, b+368, b+192, 301344, 3589944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn9876(m, b+352, b+176, b+160, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	if x == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	P = Fn10003(m, b+224)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
m:
	g = base.I32_trunc_sat_f64_u(aS)
	goto n
f:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn9162(m, b+352, b+208, 245448, 3589872)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}

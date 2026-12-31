package p15

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p14"
	"math"
	"unsafe"
)

func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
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
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fz-(b+1120)) < 131073 {
		goto A
	}
	Fn390(m, b+1120)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
A:
	e8 = 4678110814396219392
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
	Fn988(m, b+1104, b+1024, b+1008, b+992)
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aA = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[2])))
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
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	if bt == fF {
		goto o
	}
	if uint32(g) < uint32(bt) {
		goto aq
	}
	fG = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = int32(uint32(g) >> 5)
	bv = fG + bu&134217472 + bu&224
	jr = *(*int64)(unsafe.Add(a, uint32(bv)))
	js = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if jr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(js^-1) == 0 {
		goto o
	}
aq:
	fH = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aB = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[6])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[7])))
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
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if bF == fQ {
		goto b
	}
	if uint32(h) < uint32(bF) {
		goto ay
	}
	fR = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = int32(uint32(h) >> 5)
	bH = fR + bG&134217472 + bG&224
	jD = *(*int64)(unsafe.Add(a, uint32(bH)))
	jE = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if jD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(jE^-1) == 0 {
		goto b
	}
ay:
	fS = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aD = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[8])))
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
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	if bN == fX {
		goto c
	}
	if uint32(i) < uint32(bN) {
		goto aC
	}
	fY = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = int32(uint32(i) >> 5)
	bP = fY + bO&134217472 + bO&224
	jK = *(*int64)(unsafe.Add(a, uint32(bP)))
	jL = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if jK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(jL^-1) == 0 {
		goto c
	}
aC:
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aE = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[9])))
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
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	if bV == f4 {
		goto d
	}
	if uint32(j) < uint32(bV) {
		goto aG
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[4]))
	bW = int32(uint32(j) >> 5)
	bX = f5 + bW&134217472 + bW&224
	jR = *(*int64)(unsafe.Add(a, uint32(bX)))
	jS = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if jR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(jS^-1) == 0 {
		goto d
	}
aG:
	f6 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aF = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[10])))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b5 == gb {
		goto e
	}
	if uint32(d) < uint32(b5) {
		goto aO
	}
	gc = *(*int32)(unsafe.Add(a, _consts[4]))
	b6 = int32(uint32(d) >> 5)
	b7 = gc + b6&134217472 + b6&224
	jX = *(*int64)(unsafe.Add(a, uint32(b7)))
	jY = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if jX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(jY^-1) == 0 {
		goto e
	}
aO:
	gd = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aG = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[11])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[12])))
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
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	if cg == gn {
		goto p
	}
	if uint32(k) < uint32(cg) {
		goto aW
	}
	gp = *(*int32)(unsafe.Add(a, _consts[4]))
	ch = int32(uint32(k) >> 5)
	ci = gp + ch&134217472 + ch&224
	j9 = *(*int64)(unsafe.Add(a, uint32(ci)))
	ka = *(*int64)(unsafe.Add(a, uint32(ci)+16))
	if j9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(ka^-1) == 0 {
		goto p
	}
aW:
	gq = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aI = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[13])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[14])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[15])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[16])))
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
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	if cy == gH {
		goto f
	}
	if uint32(d) < uint32(cy) {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, _consts[4]))
	cz = int32(uint32(d) >> 5)
	cA = gI + cz&134217472 + cz&224
	ku = *(*int64)(unsafe.Add(a, uint32(cA)))
	kv = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if ku&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kv^-1) == 0 {
		goto f
	}
ba:
	gJ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aM = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[17])))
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
	cF = *(*int32)(unsafe.Add(a, _consts[3]))
	if cF == gP {
		goto q
	}
	if uint32(l) < uint32(cF) {
		goto be
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[4]))
	cG = int32(uint32(l) >> 5)
	cH = gQ + cG&134217472 + cG&224
	kB = *(*int64)(unsafe.Add(a, uint32(cH)))
	kC = *(*int64)(unsafe.Add(a, uint32(cH)+16))
	if kB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(kC^-1) == 0 {
		goto q
	}
be:
	gR = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aN = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[18])))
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
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	if cL == gX {
		goto r
	}
	if uint32(d) < uint32(cL) {
		goto bh
	}
	gY = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = int32(uint32(d) >> 5)
	cN = gY + cM&134217472 + cM&224
	kH = *(*int64)(unsafe.Add(a, uint32(cN)))
	kI = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if kH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(kI^-1) == 0 {
		goto r
	}
bh:
	gZ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aO = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[19])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[20])))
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
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	if cX == g8 {
		goto g
	}
	if uint32(n) < uint32(cX) {
		goto bp
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = int32(uint32(n) >> 5)
	cZ = g9 + cY&134217472 + cY&224
	kT = *(*int64)(unsafe.Add(a, uint32(cZ)))
	kU = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if kT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(kU^-1) == 0 {
		goto g
	}
bp:
	ha = *(*int32)(unsafe.Add(a, _consts[5]))
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(ha+int32(uint32(n)>>9)))) = uint8(hb)
g:
	c0 = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[22]))))
	aQ = c1 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23])))
	hd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24])))
	if uint32(hd) <= uint32(Z) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23]))) = Z + c2
	he = *(*int32)(unsafe.Add(a, _consts[25]))
	hf = 72
	*(*uint8)(unsafe.Add(a, uint32(he+int32(uint32(Z)>>4)))) = uint8(hf)
	t = Z
br:
	hh = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aR = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[26])))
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
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	if c9 == hl {
		goto s
	}
	if uint32(d) < uint32(c9) {
		goto bt
	}
	hm = *(*int32)(unsafe.Add(a, _consts[4]))
	da = int32(uint32(d) >> 5)
	db = hm + da&134217472 + da&224
	kZ = *(*int64)(unsafe.Add(a, uint32(db)))
	k0 = *(*int64)(unsafe.Add(a, uint32(db)+16))
	if kZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(k0^-1) == 0 {
		goto s
	}
bt:
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aS = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[27])))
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
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	if dg == ht {
		goto t
	}
	if uint32(o) < uint32(dg) {
		goto bx
	}
	hu = *(*int32)(unsafe.Add(a, _consts[4]))
	dh = int32(uint32(o) >> 5)
	di = hu + dh&134217472 + dh&224
	k6 = *(*int64)(unsafe.Add(a, uint32(di)))
	k7 = *(*int64)(unsafe.Add(a, uint32(di)+16))
	if k6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(k7^-1) == 0 {
		goto t
	}
bx:
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(hv+int32(uint32(o)>>9)))) = uint8(hw)
t:
	dj = 0
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[22]))))
	aT = dk * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	hy = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	if uint32(hy) <= uint32(ad) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23]))) = ad + dl
	hz = *(*int32)(unsafe.Add(a, _consts[25]))
	hA = 72
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(ad)>>4)))) = uint8(hA)
	u = ad
bz:
	hC = 0
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aU = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[28])))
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
	ds = *(*int32)(unsafe.Add(a, _consts[3]))
	if ds == hG {
		goto u
	}
	if uint32(d) < uint32(ds) {
		goto bB
	}
	hH = *(*int32)(unsafe.Add(a, _consts[4]))
	dt = int32(uint32(d) >> 5)
	du = hH + dt&134217472 + dt&224
	lc = *(*int64)(unsafe.Add(a, uint32(du)))
	ld = *(*int64)(unsafe.Add(a, uint32(du)+16))
	if lc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ld^-1) == 0 {
		goto u
	}
bB:
	hI = *(*int32)(unsafe.Add(a, _consts[5]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(d)>>9)))) = uint8(hJ)
u:
	dv = 0
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[22]))))
	aV = dw * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	hL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	if uint32(hL) <= uint32(ag) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23]))) = ag + dx
	hM = *(*int32)(unsafe.Add(a, _consts[25]))
	hN = 72
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(ag)>>4)))) = uint8(hN)
	v = ag
bD:
	hP = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aW = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[29])))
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
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	if dE == hT {
		goto v
	}
	if uint32(d) < uint32(dE) {
		goto bF
	}
	hU = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = int32(uint32(d) >> 5)
	dG = hU + dF&134217472 + dF&224
	li = *(*int64)(unsafe.Add(a, uint32(dG)))
	lj = *(*int64)(unsafe.Add(a, uint32(dG)+16))
	if li&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lj^-1) == 0 {
		goto v
	}
bF:
	hV = *(*int32)(unsafe.Add(a, _consts[5]))
	hW = 1
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(d)>>9)))) = uint8(hW)
v:
	dH = 0
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1)+uint32(_consts[22]))))
	aX = dI * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	hY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	if uint32(hY) <= uint32(aj) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23]))) = aj + dJ
	hZ = *(*int32)(unsafe.Add(a, _consts[25]))
	h0 = 72
	*(*uint8)(unsafe.Add(a, uint32(hZ+int32(uint32(aj)>>4)))) = uint8(h0)
	w = aj
bH:
	h2 = 0
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aY = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[30])))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if dQ == h6 {
		goto w
	}
	if uint32(d) < uint32(dQ) {
		goto bJ
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[4]))
	dR = int32(uint32(d) >> 5)
	dS = h7 + dR&134217472 + dR&224
	lo = *(*int64)(unsafe.Add(a, uint32(dS)))
	lp = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if lo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lp^-1) == 0 {
		goto w
	}
bJ:
	h8 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[31])))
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
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	if dX == ie {
		goto x
	}
	if uint32(p) < uint32(dX) {
		goto bN
	}
	ig = *(*int32)(unsafe.Add(a, _consts[4]))
	dY = int32(uint32(p) >> 5)
	dZ = ig + dY&134217472 + dY&224
	lv = *(*int64)(unsafe.Add(a, uint32(dZ)))
	lw = *(*int64)(unsafe.Add(a, uint32(dZ)+16))
	if lv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(lw^-1) == 0 {
		goto x
	}
bN:
	ih = *(*int32)(unsafe.Add(a, _consts[5]))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[32])))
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
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if d3 == in {
		goto y
	}
	if uint32(d) < uint32(d3) {
		goto bQ
	}
	io = *(*int32)(unsafe.Add(a, _consts[4]))
	d4 = int32(uint32(d) >> 5)
	d5 = io + d4&134217472 + d4&224
	lB = *(*int64)(unsafe.Add(a, uint32(d5)))
	lC = *(*int64)(unsafe.Add(a, uint32(d5)+16))
	if lB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lC^-1) == 0 {
		goto y
	}
bQ:
	ip = *(*int32)(unsafe.Add(a, _consts[5]))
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
	m5 = *(*float64)(unsafe.Add(a, uint32(d6)+1688))
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(d6)+1696)))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c+ao<<2&28)+uint32(_consts[33])))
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
	eb = *(*int32)(unsafe.Add(a, _consts[3]))
	if eb == iu {
		goto h
	}
	if uint32(d) < uint32(eb) {
		goto bT
	}
	iv = *(*int32)(unsafe.Add(a, _consts[4]))
	ec = int32(uint32(d) >> 5)
	ed = iv + ec&134217472 + ec&224
	lI = *(*int64)(unsafe.Add(a, uint32(ed)))
	lJ = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	if lI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lJ^-1) == 0 {
		goto h
	}
bT:
	iw = *(*int32)(unsafe.Add(a, _consts[5]))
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
	lO = int64(*(*uint8)(unsafe.Add(a, uint32(ee)+1120)))
	a2 = ee + 1112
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[34])))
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
	ej = *(*int32)(unsafe.Add(a, _consts[3]))
	if ej == iB {
		goto i
	}
	if uint32(d) < uint32(ej) {
		goto bW
	}
	iC = *(*int32)(unsafe.Add(a, _consts[4]))
	ek = int32(uint32(d) >> 5)
	el = iC + ek&134217472 + ek&224
	lP = *(*int64)(unsafe.Add(a, uint32(el)))
	lQ = *(*int64)(unsafe.Add(a, uint32(el)+16))
	if lP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lQ^-1) == 0 {
		goto i
	}
bW:
	iD = *(*int32)(unsafe.Add(a, _consts[5]))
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
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(em)+1120)))
	a4 = em + 1112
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
	a5 = *(*int32)(unsafe.Add(a, uint32(c+aq<<2&28)+uint32(_consts[35])))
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
	er = *(*int32)(unsafe.Add(a, _consts[3]))
	if er == iI {
		goto j
	}
	if uint32(d) < uint32(er) {
		goto bZ
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[4]))
	es = int32(uint32(d) >> 5)
	et = iJ + es&134217472 + es&224
	lW = *(*int64)(unsafe.Add(a, uint32(et)))
	lX = *(*int64)(unsafe.Add(a, uint32(et)+16))
	if lW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(lX^-1) == 0 {
		goto j
	}
bZ:
	iK = *(*int32)(unsafe.Add(a, _consts[5]))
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
	m8 = *(*float64)(unsafe.Add(a, uint32(eu)+1112))
	mc = int64(*(*uint8)(unsafe.Add(a, uint32(eu)+1120)))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[36])))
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
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	if ez == iP {
		goto k
	}
	if uint32(d) < uint32(ez) {
		goto b2
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[4]))
	eA = int32(uint32(d) >> 5)
	eB = iQ + eA&134217472 + eA&224
	md = *(*int64)(unsafe.Add(a, uint32(eB)))
	me = *(*int64)(unsafe.Add(a, uint32(eB)+16))
	if md&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(me^-1) == 0 {
		goto k
	}
b2:
	iR = *(*int32)(unsafe.Add(a, _consts[5]))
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
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(eC)+1120)))
	a7 = eC + 1112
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
	a8 = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[37])))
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
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	if eH == iW {
		goto l
	}
	if uint32(d) < uint32(eH) {
		goto b5
	}
	iX = *(*int32)(unsafe.Add(a, _consts[4]))
	eI = int32(uint32(d) >> 5)
	eJ = iX + eI&134217472 + eI&224
	mk = *(*int64)(unsafe.Add(a, uint32(eJ)))
	ml = *(*int64)(unsafe.Add(a, uint32(eJ)+16))
	if mk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ml^-1) == 0 {
		goto l
	}
b5:
	iY = *(*int32)(unsafe.Add(a, _consts[5]))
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
	mq = int64(*(*uint8)(unsafe.Add(a, uint32(eK)+1120)))
	a9 = eK + 1112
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
	ba = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[38])))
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
	eP = *(*int32)(unsafe.Add(a, _consts[3]))
	if eP == i3 {
		goto m
	}
	if uint32(d) < uint32(eP) {
		goto b8
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[4]))
	eQ = int32(uint32(d) >> 5)
	eR = i4 + eQ&134217472 + eQ&224
	mr = *(*int64)(unsafe.Add(a, uint32(eR)))
	ms = *(*int64)(unsafe.Add(a, uint32(eR)+16))
	if mr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ms^-1) == 0 {
		goto m
	}
b8:
	i5 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bb = *(*int32)(unsafe.Add(a, uint32(c+au<<2&28)+uint32(_consts[39])))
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
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	if eW == jb {
		goto z
	}
	if uint32(q) < uint32(eW) {
		goto cd
	}
	jc = *(*int32)(unsafe.Add(a, _consts[4]))
	eX = int32(uint32(q) >> 5)
	eY = jc + eX&134217472 + eX&224
	my = *(*int64)(unsafe.Add(a, uint32(eY)))
	mz = *(*int64)(unsafe.Add(a, uint32(eY)+16))
	if my&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(mz^-1) == 0 {
		goto z
	}
cd:
	jd = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bc = *(*int32)(unsafe.Add(a, uint32(c+av<<2&28)+uint32(_consts[40])))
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
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if e5 == ji {
		goto n
	}
	if uint32(r) < uint32(e5) {
		goto cl
	}
	jj = *(*int32)(unsafe.Add(a, _consts[4]))
	e6 = int32(uint32(r) >> 5)
	e7 = jj + e6&134217472 + e6&224
	mE = *(*int64)(unsafe.Add(a, uint32(e7)))
	mF = *(*int64)(unsafe.Add(a, uint32(e7)+16))
	if mE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(r)>>4)))%64))&(mF^-1) == 0 {
		goto n
	}
cl:
	jk = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn1758(m, 42, 67216)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1758(m, 42, 67216)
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
	Fn529(m, b+3200, b+976, 82280, b+960, 1151112, 1)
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
	Fn529(m, b+3200, b+944, 82240, b+928, 1151184, 1)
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
	Fn529(m, b+3200, b+912, 80112, b+896, 1151256, 1)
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
	Fn529(m, b+3200, b+880, 80136, b+864, 1151328, 1)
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
	Fn529(m, b+3200, b+848, 93704, b+832, 1151400, 1)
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
	Fn529(m, b+3200, b+816, 84256, b+800, 1151472, 1)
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
	Fn529(m, b+3200, b+784, 68192, b+768, 1151544, 1)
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
	Fn529(m, b+3200, b+752, 93728, b+736, 1151616, 1)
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
	Fn529(m, b+3200, b+720, 93744, b+704, 1151688, 1)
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
	Fn529(m, b+3200, b+688, 82888, b+672, 1151760, 1)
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
	Fn529(m, b+3200, b+656, 83192, b+640, 1151832, 1)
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
	Fn529(m, b+3200, b+624, 82296, b+608, 1151904, 1)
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
	Fn529(m, b+3200, b+592, 82320, b+576, 1151976, 1)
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
	Fn529(m, b+3200, b+560, 82344, b+544, 1152048, 1)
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
	Fn529(m, b+3200, b+528, 82376, b+512, 1152120, 1)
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
	Fn529(m, b+3200, b+496, 93760, b+480, 1152192, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto g
bq:
	hg = Fn1760(m, c2, 72)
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
	Fn529(m, b+3200, b+464, 82264, b+448, 1152264, 1)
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
	Fn529(m, b+3200, b+432, 93784, b+416, 1152336, 1)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto t
by:
	hB = Fn1760(m, dl, 72)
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
	Fn529(m, b+3200, b+400, 84304, b+384, 1152408, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto u
bC:
	hO = Fn1760(m, dx, 72)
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
	Fn529(m, b+3200, b+368, 83800, b+352, 1152480, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto v
bG:
	h1 = Fn1760(m, dJ, 72)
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
	Fn529(m, b+3200, b+336, 84016, b+320, 1152552, 1)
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
	Fn529(m, b+3200, b+304, 83216, b+288, 1152624, 1)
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
	Fn529(m, b+3200, b+272, 91096, b+256, 1152696, 1)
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
	Fn529(m, b+3200, b+240, 83672, b+224, 1153488, 1)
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
	Fn529(m, b+3200, b+208, 83648, b+192, 1153560, 1)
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
	Fn529(m, b+3200, b+176, 84040, b+160, 1153632, 1)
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
	Fn529(m, b+3200, b+144, 83784, b+128, 1153704, 1)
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
	Fn529(m, b+3200, b+112, 93848, b+96, 1153776, 1)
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
	Fn529(m, b+3200, b+80, 93864, b+64, 1153848, 1)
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
	Fn529(m, b+3200, b+48, 91168, b+32, 1153920, 1)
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
	Fn529(m, b+3200, b+16, 93008, b, 1153992, 1)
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
func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, i, t, R, u, v, S, w, x, j, f, T, U int32
	var V, W, g, X, Y, h, y, z, A, c, B, C, Z, D, aa, ab int32
	var d, ac, e, k, E, l, ad, ae, af, n, o, p, ag, ah, F, G int32
	var ai, aj, q, r, s int32
	var H, ak, I, J, al, K, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw int64
	var ax, ay, L, az, N, aA float64
	O = m.G0
	b = O - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = i + l1
	ax = *(*float64)(unsafe.Add(a, uint32(t)+360))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+368)))
	ay = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	L = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = b + 96
	S = 3
	w = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[22]))))
	j = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if uint32(T) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = f + x
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(V)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(g)
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Y + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	y = g + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto f
	}
	A = z
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	az = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = i + base.I32_trunc_sat_f64_u(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	B = u | base.I32_trunc_sat_f64_u(L)
	if B != 0 {
		goto h
	}
	C = 7
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ay
	if B != 0 {
		goto j
	}
	N = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = N
	Z = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	if D != 0 {
		goto l
	}
	aa = 0
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	k = Fn1828(m, e, e)
	a = m.M
	E = e << 3
	if E == aa {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ad, l+69728, E)
m:
	if e < 1 {
		goto n
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 69728
	o = ae
	p = af
o:
	I = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if I&-8796093022208 != -1618481116086272 {
		F = p
		goto p
	}
	ag = Fn1837(m, base.I32_wrap_i64(I))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ag)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	Fn1834(m, k, o, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ah
p:
	G = o + 1
	if e != G {
		n = n + 8
		o = G
		p = F
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	am = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn721(m, b+64, b+48, 1053840, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		s = q
		goto s
	}
c:
	s = b
s:
	at = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
t:
	m.G0 = b + 2160
	return
b:
	return
d:
	W = Fn1760(m, x, 7)
	a = m.M
	g = W
	goto e
f:
	A = y
	goto g
h:
	C = u
	goto i
j:
	N = L
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto q
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto t
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ed, b, ee, ef, ad, q, eg, eh, d, aR, ae, ei, ej, ek, aS, aT int32
	var aU, aV, af, el, ag, ah, em, en, eo, ep, eq, er, w, es, et, aW int32
	var aX, ai, B, eu, ev, ew, ex, r, ey, aY, C, aZ, a0, ez, a1, eA int32
	var aj, a2, a3, eB, eC, a4, n, eD, eE, eF, ak, eG, eH, al, eI, eJ int32
	var am, eK, eL, a5, a6, a7, an, D, eM, eN, eO, s, E, a8, eP, a9 int32
	var eQ, ao, ba, bb, eR, eS, bc, bd, eT, be, eU, ap, bf, bg, eV, bh int32
	var bi, bj, bk, aq, F, eW, eX, eY, t, u, bl, eZ, bm, e0, ar, bn int32
	var bo, e1, bp, bq, e2, br, e3, as, bs, bt, e4, bu, e5, e6, e7, at int32
	var e8, e9, au, fa, fb, av, fc, fd, fe, aw, ff, fg, ax, fh, fi, bv int32
	var bw, bx, ay, G, fj, fk, fl, x, y, by, fm, bz, fn, az, bA, bB int32
	var fo, bC, bD, bE, bF, aA, H, fp, fq, fr, z, o, bG, fs, bH, ft int32
	var aB, bI, bJ, fu, bK, fv, fw, aC, fx, fy, aD, fz, fA, fB, fC, bL int32
	var bM, bN, aE, I, fD, fE, fF, A, J, bO, fG, bP, fH, aF, bQ, bR int32
	var fI, fJ, bS, fK, fL, fM, fN, bT, aG, fO, fP, fQ, K, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aH, aI, aJ int32
	var c, bU, f7, f8, bV, p, bW, bX, f9, ga, gb, gc, gd, bY, ge, gf int64
	var gg, gh, gi, bZ, b0, gj, gk, b1, b2, b3, b4, b5, L, b6, v, b7 int64
	var b8, gl, b9, ca, gm, gn, aK, gp, cb, cc, gq, gr, cd, gs, gt, ce int64
	var gu, gv, cf, cg, gw, gx, ch, gy, gz, ci, gA, gB, cj, ck, gC, gD int64
	var cl, gE, gF, cm, gG, gH, cn, gI, gJ, co, gK, gL, cp, cq, cr, cs int64
	var ct, N, cu, gM, gN, cv, cw, cx, cy, cz, O, cA, gO, gP, cB, cC int64
	var cD, cE, cF, P, cG, gQ, gR, cH, cI, cJ, cK, cL, Q, cM, R, S int64
	var cN, cO, gS, gT, gU, gV, gW, gX, gY, gZ, cP, cQ, g0, g1, g2, g3 int64
	var cR, g4, g5, cS, g6, g7, cT, cU, g8, g9, cV, ha, hb, cW, hc, hd int64
	var cX, cY, he, hf, cZ, hg, hh, c0, hi, hj, c1, hk, hl, c2, T, c3 int64
	var c4, hm, hn, ho, hp, hq, hr, hs, ht, c5, c6, hu, hv, hw, hx, hy int64
	var hz, c7, c8, hA, hB, c9, hC, da, hD, hE, db, hF, hG, dc, dd, hH int64
	var hI, hJ, hK, hL, hM, de, df, dg, dh, di, U, dj, dk, hN, hO, dl int64
	var dm, dn, do, dp, V, dq, W, X, Y, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, dr, ds, dt, du, hX, hY, hZ, h0, h1, h2, dv, dw, h3, h4, dx int64
	var h5, h6, dy, h7, h8, dz, h9, ia, dA, Z, aa, dB, dC, ib, ic, id int64
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, dD, dE, dF, dG, dH int64
	var ab, dI, dJ, iq, ir, is, it, iu, iv, iw, dK, dL, ix, iy, dM, dN int64
	var iz, iA, iB, iC, dO, iD, iE, dP, iF, iG, aL, dQ, dR, dS, dT, iH int64
	var iI, dU, dV, dW, dX, iJ, iK, iL, iM, iN, iO, iP, iQ, dY, dZ, d0 int64
	var d1, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var i6, aM, aN, aO, aP, i7, i8, i9, ja, jb, jc, d2, d3, d4, d5, jd int64
	var je, jf, jg, jh, ji, jj, jk, ac, jl, jm, d6, d7, jn, jo, jp, jq int64
	var jr, js, jt, d8, ju, e, jv, jw, jx, f, g, h, i, jy, jz, jA float64
	var jB, jC, j, k, jD, jE, l, jF, d9, ea, eb, ec, aQ, jG float64
	ed = m.G0
	b = ed - 4976
	m.G0 = b
	if 33030144 <= uint32(b+2928) {
		goto y
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ee-(b+2928)) < 131073 {
		goto y
	}
	Fn390(m, b+2928)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
y:
	c = 0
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
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = base.I32_wrap_i64(bU)
	if ad != 33 {
		goto T
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f8
	q = b + 2672
	eg = 0
	eh = m.G0
	d = eh - 48
	m.G0 = d
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	jr = *(*float64)(unsafe.Add(a, uint32(b+1952)))
	ae = aR + base.I32_trunc_sat_f64_u(jr)
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ei == eg {
		goto U
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ej != 0 {
		goto V
	}
U:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bV
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bV
b:
	bX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
	f9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f9
	aS = base.I32_wrap_i64(bX)
	if aS == 33 {
		goto W
	}
	if aS != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665131079630323712
z:
	m.G0 = d + 48
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gd
	aT = b + 1936
	aU = 7664
	aV = 6
	bY = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bY&-129 == 67 {
		goto Y
	}
	w = 0
c:
	d8 = base.F64_convert_i32_s(w)
Z:
	if base.F64_eq(d8, float64(0)) != 0 {
		goto d
	}
	if bU&4294967295 != 7 {
		goto aa
	}
	ju = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ju) == 0 {
		goto d
	}
aa:
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gf
	Fn1867(m, b+2912, b+1920, 93800, 1152768)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if gg&4294967167 != 67 {
		goto d
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gi
	Fn1867(m, b+2656, b+1904, 93800, 1152840)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bZ
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[22]))))
	ai = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if uint32(eu) <= uint32(B) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23]))) = B + aX
	ev = *(*int32)(unsafe.Add(a, _consts[25]))
	ew = 72
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(B)>>4)))) = uint8(ew)
	r = B
ac:
	ey = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aY + r
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aZ = r + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aY+aZ, int32(0), int32(32))
	gj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gk
	a0 = b + 1888
	e = *(*float64)(unsafe.Add(a, uint32(a0)))
	b1 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto e
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ad
	}
	b3 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b3) {
		goto ae
	}
	b4 = b3
af:
	L = b4
A:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = eC + r
	*(*int32)(unsafe.Add(a, uint32(a4))) = 1
	if L == 0 {
		goto ag
	}
	b6 = L
ah:
	*(*int64)(unsafe.Add(a, uint32(a4+eB)+16)) = b6
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(r+n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(r)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = v
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b8
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = v
	Fn990(m, l4, b+1872, b+1856, b+1840)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ca
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = b9
	Fn1160(m, b+2608, b+1824, b+1808)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if gp&4294967167 != 67 {
		goto ai
	}
	if aK != 72 {
		goto aj
	}
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cc
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cb
	Fn1160(m, b+2864, b+976, b+960)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if ak < 6 {
		goto f
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.B2i32(ak == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jv) == 0) != 0 {
		goto f
	}
	if ak|128 == 195 {
		goto f
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cd
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gt
	ce = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	Fn795(m, b+2848, b+944, b+928)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
ak:
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cf
	cg = 4681183949395853312
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	Fn740(m, b+2832, b+912, b+896)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if al < 6 {
		goto g
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jw) == 0) != 0 {
		goto g
	}
	if al|128 == 195 {
		goto g
	}
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ch
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gz
	ci = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	Fn795(m, b+2816, b+880, b+864)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
al:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cj
	ck = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gD
	Fn740(m, b+2800, b+848, b+832)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if am < 6 {
		goto h
	}
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jx) == 0) != 0 {
		goto h
	}
	if am|128 == 195 {
		goto h
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cl
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gF
	cm = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	Fn795(m, b+2784, b+816, b+800)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
am:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cn
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gJ
	co = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	Fn740(m, b+2768, b+784, b+768)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[22]))))
	an = a5 * 12
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	eM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	if uint32(eM) <= uint32(D) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23]))) = D + a7
	eN = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(D)>>4)))) = uint8(a6)
	s = D
ao:
	E = n + s
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gL
	a8 = b + 752
	f = *(*float64)(unsafe.Add(a, uint32(a8)))
	cp = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto i
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ap
	}
	cr = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cr) {
		goto aq
	}
	cs = cr
ar:
	N = cs
B:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = eS + s
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	if N == 0 {
		goto as
	}
	cu = N
at:
	*(*int64)(unsafe.Add(a, uint32(bc+eR)+16)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gN
	bd = b + 736
	g = *(*float64)(unsafe.Add(a, uint32(bd)))
	cv = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	cw = cv + -1
	if 3 < uint64(cw) {
		goto j
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto au
	}
	cx = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cx) {
		goto av
	}
	cy = cx
aw:
	O = cy
C:
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = eV + s
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	if O == 0 {
		goto ax
	}
	cA = O
ay:
	*(*int64)(unsafe.Add(a, uint32(bh+8)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bj = 72
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[22]))))
	aq = bi * 12
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[24])))
	if uint32(eW) <= uint32(F) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23]))) = F + bk
	eX = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(F)>>4)))) = uint8(bj)
	t = F
aA:
	u = n + t
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gP
	bl = b + 720
	h = *(*float64)(unsafe.Add(a, uint32(bl)))
	cB = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto k
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aB
	}
	cD = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cD) {
		goto aC
	}
	cE = cD
aD:
	P = cE
D:
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = e1 + t
	*(*int32)(unsafe.Add(a, uint32(bp))) = 3
	if P == 0 {
		goto aE
	}
	cG = P
aF:
	*(*int64)(unsafe.Add(a, uint32(bp+16)+16)) = cG
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gR
	bq = b + 704
	i = *(*float64)(unsafe.Add(a, uint32(bq)))
	cH = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	cI = cH + -1
	if 3 < uint64(cI) {
		goto l
	}
	switch base.I32_wrap_i64(cI) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aG
	}
	cJ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(cJ) {
		goto aH
	}
	cK = cJ
aI:
	Q = cK
E:
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = e4 + t
	*(*int32)(unsafe.Add(a, uint32(bu))) = 4
	if Q == 0 {
		goto aJ
	}
	cM = Q
aK:
	*(*int64)(unsafe.Add(a, uint32(bu+24)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(u))) = 4
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = S
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cN
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(t)
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	Fn994(m, b+2880, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
m:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ij
	if aK != 72 {
		goto aL
	}
	ik = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ik
	il = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = il
	Fn1867(m, b+2656, b+528, 67864, 1152912)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = in
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bM = 72
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[22]))))
	aE = bL * 12
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	fD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	if uint32(fD) <= uint32(I) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23]))) = I + bN
	fE = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fE+int32(uint32(I)>>4)))) = uint8(bM)
	A = I
aN:
	J = n + A
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	io = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ip
	bO = b + 512
	l = *(*float64)(unsafe.Add(a, uint32(bO)))
	dD = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	dE = dD + -1
	if 3 < uint64(dE) {
		goto n
	}
	switch base.I32_wrap_i64(dE) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aO
	}
	dF = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dF) {
		goto aP
	}
	dG = dF
aQ:
	ab = dG
F:
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = fJ + A
	*(*int32)(unsafe.Add(a, uint32(bS))) = 1
	if ab == 0 {
		goto aR
	}
	dI = ab
aS:
	*(*int64)(unsafe.Add(a, uint32(bS+fI)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(A)
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	is = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iq
	Fn995(m, b+2656, b+496, b+480)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(l1)
	bT = n + l1
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(bT)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dO
	jF = *(*float64)(unsafe.Add(a, uint32(bT)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = jF
	if dO != 6 {
		goto aU
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	Fn993(m, b+2000, b+352)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(dP+-1) {
		goto aV
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto G
	}
H:
	jb = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jb
	jc = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jc
	Fn1867(m, b+2656, b+208, 67864, 1153200)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d2
	Fn1867(m, b+2656, b+192, 67664, 1153272)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d5
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jg
	Fn1005(m, b+2656, b+176, b+160, b+144)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ji
aW:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jk
aX:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ac
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn1170(m, b+2656, b+128, b+112)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
aY:
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 0 {
		goto aZ
	}
	d6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d6
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jo
	aH = b + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI < 6 {
		goto I
	}
	if aI&2147483519 == 67 {
		goto I
	}
	jG = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(aI != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jG) != 0) != 0 {
		aJ = aH
		goto a0
	}
I:
	aJ = b
a0:
	jp = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jq
a1:
	m.G0 = b + 4976
	return
a:
	return
T:
	d8 = base.F64_convert_i32_u(base.B2i32(2 < uint32(ad&-5)) & base.B2i32(ad&-129 != 67))
	goto Z
V:
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aR+ek)))
	if p == 0 {
		bW = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bW
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bW
		goto b
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto b
	}
	if p&4398046511104 != 0 {
		Fn1739(m, d+32, p)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665148671816368128
	goto z
W:
	ga = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gb
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	js = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(js))
	goto z
Y:
	jt = *(*float64)(unsafe.Add(a, uint32(aT)))
	af = base.I32_trunc_sat_f64_u(jt)
	if aU == af {
		w = 1
		goto c
	}
	el = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + af
	em = *(*int32)(unsafe.Add(a, uint32(ah)))
	if em != aV {
		goto a2
	}
	if bY == 195 {
		goto a3
	}
	en = Fn1848(m, aU, af, aV)
	a = m.M
	w = en
	goto c
a2:
	w = el
	goto c
a3:
	eo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	eq = *(*int32)(unsafe.Add(a, uint32(ah+6)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	w = base.B2i32(eo == ep) & base.B2i32(eq == er)
	goto c
d:
	i5 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i6
	Fn1867(m, b+2656, b+96, 67864, 1153344)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn1867(m, b+2656, b+80, 67664, 1153416)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aO
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ja
	Fn1159(m, b+2656, b+64, b+48, b+32)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto aY
ab:
	ex = Fn1760(m, aX, 72)
	a = m.M
	r = ex
	goto ac
e:
	L = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto A
ad:
	if base.F64_ge(e, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
a4:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	a3 = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
a5:
	L = base.I64_extend_i32_u(a3) | -2212217395085312
	goto A
ae:
	b4 = 9221120237041090560
	goto af
J:
	ez = 0
	a1 = Fn1738(m, ez, 4)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = a1 + eA
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(e, float64(0))
	if uint64(b5) < 4294967296 {
		goto a6
	}
	a2 = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a2
	a3 = a1
	goto a5
a6:
	a2 = 1
	goto a7
ag:
	b6 = -2243003720663040
	goto ah
ai:
	if aK != 72 {
		goto a8
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if aw < 6 {
		goto o
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jB) == 0) != 0 {
		goto o
	}
	if aw|128 == 195 {
		goto o
	}
	c5 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c6
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c6
	Fn795(m, b+2656, b+1552, b+1536)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hx
a9:
	c7 = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c8
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hB
	Fn740(m, b+2656, b+1520, b+1504)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c9
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hC
	ax = base.I32_wrap_i64(c9)
	if ax < 6 {
		goto p
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jC) == 0) != 0 {
		goto p
	}
	if ax|128 == 195 {
		goto p
	}
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = da
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hE
	db = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = da
	Fn795(m, b+2832, b+1488, b+1472)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
ba:
	dc = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dd
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dd
	Fn740(m, b+2656, b+1456, b+1440)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hK
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bw = 72
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[22]))))
	ay = bv * 12
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	fj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	if uint32(fj) <= uint32(G) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23]))) = G + bx
	fk = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(G)>>4)))) = uint8(bw)
	x = G
bc:
	y = n + x
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = -536561674260848
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hM
	by = b + 1424
	j = *(*float64)(unsafe.Add(a, uint32(by)))
	de = *(*int64)(unsafe.Add(a, uint32(by)+8))
	df = de + -1
	if 3 < uint64(df) {
		goto q
	}
	switch base.I32_wrap_i64(df) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bd
	}
	dg = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dg) {
		goto be
	}
	dh = dg
bf:
	U = dh
K:
	fo = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = fo + x
	*(*int32)(unsafe.Add(a, uint32(bC))) = 2
	if U == 0 {
		goto bg
	}
	dj = U
bh:
	*(*int64)(unsafe.Add(a, uint32(bC+8)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bE = 72
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[22]))))
	aA = bD * 12
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	fp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	if uint32(fp) <= uint32(H) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23]))) = H + bF
	fq = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(H)>>4)))) = uint8(bE)
	z = H
bj:
	o = n + z
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = -536561674260848
	dk = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dk
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dk
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hO
	bG = b + 1408
	k = *(*float64)(unsafe.Add(a, uint32(bG)))
	dl = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	dm = dl + -1
	if 3 < uint64(dm) {
		goto r
	}
	switch base.I32_wrap_i64(dm) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bk
	}
	dn = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dn) {
		goto bl
	}
	do = dn
bm:
	V = do
L:
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = fu + z
	*(*int32)(unsafe.Add(a, uint32(bK))) = 4
	if V == 0 {
		goto bn
	}
	dq = V
bo:
	*(*int64)(unsafe.Add(a, uint32(bK+24)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(z)
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = W
	Fn994(m, b+2880, b+1392, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto m
aj:
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gZ
	Fn1867(m, b+2848, b+1312, 100752, 1273800)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cP
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cQ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g2
	Fn1160(m, b+2816, b+1296, b+1280)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if at < 6 {
		goto s
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.B2i32(at == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jy) == 0) != 0 {
		goto s
	}
	if at|128 == 195 {
		goto s
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cR
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g5
	cS = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cR
	Fn795(m, b+2800, b+1264, b+1248)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bp:
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cT
	cU = 4681183949395853312
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cT
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g9
	Fn740(m, b+2784, b+1232, b+1216)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if au < 6 {
		goto t
	}
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.B2i32(au == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jz) == 0) != 0 {
		goto t
	}
	if au|128 == 195 {
		goto t
	}
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cV
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hb
	cW = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cV
	Fn795(m, b+2768, b+1200, b+1184)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
bq:
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cX
	cY = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cX
	he = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hf
	Fn740(m, b+2752, b+1168, b+1152)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if av < 6 {
		goto u
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(av == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jA) == 0) != 0 {
		goto u
	}
	if av|128 == 195 {
		goto u
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cZ
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hh
	c0 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cZ
	Fn795(m, b+2736, b+1136, b+1120)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
br:
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c1
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hl
	c2 = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	Fn740(m, b+2720, b+1104, b+1088)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = T
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c3
	c4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = T
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ho
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ht
	Fn1697(m, b+2880, b+1072, b+1056, b+1040, b+1024, b+1008, b+992)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto m
f:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gv
	goto ak
g:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gB
	goto al
h:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gH
	goto am
an:
	eO = Fn1760(m, a7, a6)
	a = m.M
	s = eO
	goto ao
i:
	N = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
ap:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
bs:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bt:
	N = base.I64_extend_i32_u(bb) | -2212217395085312
	goto B
aq:
	cs = 9221120237041090560
	goto ar
M:
	eP = 0
	a9 = Fn1738(m, eP, 4)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = a9 + eQ
	ct = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(f, float64(0))
	if uint64(ct) < 4294967296 {
		goto bu
	}
	ba = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ba
	bb = a9
	goto bt
bu:
	ba = 1
	goto bv
as:
	cu = -2243003720663040
	goto at
j:
	O = cv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto C
au:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
bw:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bx:
	O = base.I64_extend_i32_u(bg) | -2212217395085312
	goto C
av:
	cy = 9221120237041090560
	goto aw
N:
	eT = 0
	be = Fn1738(m, eT, 4)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = be + eU
	cz = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.F64_lt(g, float64(0))
	if uint64(cz) < 4294967296 {
		goto by
	}
	bf = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bf
	bg = be
	goto bx
by:
	bf = 1
	goto bz
ax:
	cA = -2243003720663040
	goto ay
az:
	eY = Fn1760(m, bk, bj)
	a = m.M
	t = eY
	goto aA
k:
	P = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto D
aB:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
bA:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bo = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bB:
	P = base.I64_extend_i32_u(bo) | -2212217395085312
	goto D
aC:
	cE = 9221120237041090560
	goto aD
O:
	eZ = 0
	bm = Fn1738(m, eZ, 4)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bm + e0
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(h, float64(0))
	if uint64(cF) < 4294967296 {
		goto bC
	}
	bn = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bn
	bo = bm
	goto bB
bC:
	bn = 1
	goto bD
aE:
	cG = -2243003720663040
	goto aF
l:
	Q = cH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto E
aG:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto l
	}
bE:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bt = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bF:
	Q = base.I64_extend_i32_u(bt) | -2212217395085312
	goto E
aH:
	cK = 9221120237041090560
	goto aI
P:
	e2 = 0
	br = Fn1738(m, e2, 4)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	as = br + e3
	cL = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(i, float64(0))
	if uint64(cL) < 4294967296 {
		goto bG
	}
	bs = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bs
	bt = br
	goto bF
bG:
	bs = 1
	goto bH
aJ:
	cM = -2243003720663040
	goto aK
s:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = g7
	goto bp
t:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hd
	goto bq
u:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hj
	goto br
a8:
	hT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hW
	Fn1867(m, b+2656, b+1792, 100752, 1273872)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dr
	aC = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if aC < 6 {
		goto v
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jD) == 0) != 0 {
		goto v
	}
	if aC|128 == 195 {
		goto v
	}
	dt = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dt
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = du
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = du
	Fn795(m, b+2656, b+1776, b+1760)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h0
bI:
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dv
	dw = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h4
	Fn740(m, b+2800, b+1744, b+1728)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if aD < 6 {
		goto w
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jE) == 0) != 0 {
		goto w
	}
	if aD|128 == 195 {
		goto w
	}
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dx
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h6
	dy = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dx
	Fn795(m, b+2784, b+1712, b+1696)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
bJ:
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dz
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ia
	dA = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dz
	Fn740(m, b+2768, b+1680, b+1664)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Z
	dB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dB
	dC = 4681185048907481088
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dC
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dC
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ih
	Fn1697(m, b+2880, b+1648, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto m
o:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hz
	goto a9
p:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hG
	goto ba
bb:
	fl = Fn1760(m, bx, bw)
	a = m.M
	x = fl
	goto bc
q:
	U = de<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto K
bd:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
bK:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bB = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bL:
	U = base.I64_extend_i32_u(bB) | -2212217395085312
	goto K
be:
	dh = 9221120237041090560
	goto bf
Q:
	fm = 0
	bz = Fn1738(m, fm, 4)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bz + fn
	di = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(j, float64(0))
	if uint64(di) < 4294967296 {
		goto bM
	}
	bA = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bA
	bB = bz
	goto bL
bM:
	bA = 1
	goto bN
bg:
	dj = -2243003720663040
	goto bh
bi:
	fr = Fn1760(m, bF, bE)
	a = m.M
	z = fr
	goto bj
r:
	V = dl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto L
bk:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto r
	}
bO:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bP:
	V = base.I64_extend_i32_u(bJ) | -2212217395085312
	goto L
bl:
	do = 9221120237041090560
	goto bm
R:
	fs = 0
	bH = Fn1738(m, fs, 4)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = bH + ft
	dp = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(k, float64(0))
	if uint64(dp) < 4294967296 {
		goto bQ
	}
	bI = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bI
	bJ = bH
	goto bP
bQ:
	bI = 1
	goto bR
bn:
	dq = -2243003720663040
	goto bo
v:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h2
	goto bI
w:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h8
	goto bJ
aL:
	it = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iw
	Fn1867(m, b+2656, b+608, 100768, 1273944)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dK
	ix = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ix
	iy = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iy
	Fn1867(m, b+2656, b+592, 67864, 1274016)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dN
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iB
	Fn1159(m, b+2656, b+576, b+560, b+544)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto aT
aM:
	fF = Fn1760(m, bN, bM)
	a = m.M
	A = fF
	goto aN
n:
	ab = dD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto F
aO:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto n
	}
bS:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bR = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bT:
	ab = base.I64_extend_i32_u(bR) | -2212217395085312
	goto F
aP:
	dG = 9221120237041090560
	goto aQ
S:
	fG = 0
	bP = Fn1738(m, fG, 4)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bP + fH
	dH = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(l, float64(0))
	if uint64(dH) < 4294967296 {
		goto bU
	}
	bQ = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bQ
	bR = bP
	goto bT
bU:
	bQ = 1
	goto bV
aR:
	dI = -2243003720663040
	goto aS
aU:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dY
	Fn1867(m, b+2656, b+464, 7544, 1274088)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d0
	iR = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iS
	Fn1867(m, b+2704, b+448, 67864, 1274160)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iU
	Fn1867(m, b+2688, b+432, 67664, 1274232)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i2
	Fn1166(m, b+2656, b+416, b+400, b+384, b+368)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = i4
	goto aX
G:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	Fn1867(m, b+2656, b+320, 7544, 1152984)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dS
	iH = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iH
	iI = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iI
	Fn1867(m, b+2656, b+304, 67864, 1153056)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dU
	Fn1867(m, b+2656, b+288, 67664, 1153128)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dX
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iO
	Fn1166(m, b+2656, b+272, b+256, b+240, b+224)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iQ
	goto aW
aV:
	if dP == 0 {
		goto H
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iG
	aG = b + 336
	aL = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if aL != 1 {
		goto bW
	}
	eb = *(*float64)(unsafe.Add(a, uint32(aG)))
	ec = float64(0)
	K = base.F64_gt(eb, ec) | base.F64_lt(eb, ec)
x:
	if K == 0 {
		goto H
	}
	goto G
bW:
	aQ = *(*float64)(unsafe.Add(a, uint32(aG)))
	if aL&-129 == 67 {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[1]))
		fQ = *(*int32)(unsafe.Add(a, uint32(fP+base.I32_trunc_sat_f64_u(aQ))))
		K = base.B2i32(fQ != fO)
		goto x
	}
	if aL == 4 {
		K = base.F64_ne(aQ, float64(0))
		goto x
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aQ) != 0)
	goto x
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a1
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dI, b, dJ, dK, a3, dL, dM, ag, dN, dO, dP, a4, a5, a6, ah, D int32
	var dQ, dR, dS, u, E, a7, dT, a8, dU, ai, a9, ba, dV, dW, bb, dX int32
	var dY, dZ, d0, e, bc, v, bd, F, d1, d2, d3, d4, d5, d6, G, d7 int32
	var d8, d9, ea, eb, ec, ed, be, aj, H, ak, ee, bf, bg, j, k, al int32
	var am, ef, eg, eh, ei, ej, ek, el, em, an, en, eo, ep, I, ao, eq int32
	var er, es, J, et, eu, ev, ew, ex, ap, ey, ez, eA, K, aq, eB, eC int32
	var eD, eE, eF, eG, f, bh, bi, eH, ar, eI, bj, bk, bl, l, bm, as int32
	var eJ, eK, eL, eM, eN, eO, eP, bn, bo, bp, at, eQ, au, av, eR, eS int32
	var w, bq, br, bs, aw, eT, bt, bu, eU, eV, ax, ay, az, bv, bw, bx int32
	var by, aA, L, eW, bz, eX, eY, eZ, e0, bA, bB, bC, aB, N, e1, e2 int32
	var e3, O, P, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, Q, r int32
	var s, ff, fg, d, bD, aC, fh, fi, fj, bE, bF, bG, bH, aD, fk, aE int32
	var aF, fl, fm, x, bI, aG, fn, fo, fp, R, aH, fq, fr, fs, S, aI int32
	var ft, fu, fv, T, bJ, fw, fx, fy, fz, fA, fB, bK, bL, bM, aJ, U int32
	var fC, fD, fE, y, V, bN, fF, bO, fG, aK, bP, bQ, fH, fI, bR, fJ int32
	var fK, fL, fM, bS, fN, fO, fP, fQ, bT, bU, bV, aL, W, fR, fS, fT int32
	var z, X, bW, fU, bX, fV, aM, bY, bZ, fW, fX, b0, fY, fZ, f0, f1 int32
	var f2 int32
	var c, Y, f3, b1, b2, f4, f5, f6, f7, b3, b4, f8, f9, ga, gb, gc int64
	var gd, b5, b6, b7, b8, b9, Z, ca, cb, ge, gf, gg, gh, gi, gj, gk int64
	var gl, cc, cd, gm, gn, gp, gq, aN, ce, gr, cf, cg, gs, gt, gu, gv int64
	var gw, gx, n, ch, ci, gy, gz, gA, gB, gC, gD, cj, gE, gF, aO, gG int64
	var gH, ck, gI, gJ, cl, gK, gL, aP, cm, cn, gM, co, cp, gN, gO, gP int64
	var gQ, gR, cq, cr, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, cs, ct int64
	var g2, g3, g4, g5, g6, g7, g8, g9, cu, ha, hb, aQ, hc, hd, A, cv int64
	var he, hf, hg, hh, hi, hj, o, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, cw, cx, hD, cy, hE, hF int64
	var hG, hH, hI, hJ, hK, cz, hL, hM, cA, hN, hO, hP, hQ, hR, hS, cB int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, cC, cD int64
	var cE, h7, h8, h9, ia, ib, cF, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, in, cG, cH, cI, cJ, io, ip, iq, ir, is, it, iu, iv, cK, iw int64
	var ix, iy, iz, iA, cL, cM, iB, iC, iD, iE, cN, aa, iF, iG, cO, p int64
	var cP, cQ, iH, iI, iJ, iK, iL, cR, iM, iN, iO, iP, iQ, cS, cT, aR int64
	var iR, iS, iT, aS, B, iU, iV, aT, t, iW, iX, aU, ab, iY, cU, cV int64
	var iZ, i0, i1, i2, i3, i4, cW, cX, i5, i6, cY, cZ, i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, c0, c1, c2, c3, c4, ac int64
	var c5, c6, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, ad, jG, c7, c8, jH, jI, aV, aW, jJ int64
	var jK, jL, jM, jN, jO, c9, da, db, dc, dd, ae, de, df, jP, jQ, jR int64
	var jS, jT, dg, dh, jU, jV, jW, jX int64
	var jY, g, jZ, j0, j1, j2, di, dj, dk, dl, aX, j3, dm, dn, do, dp float64
	var aY, dq, dr, ds, dt, aZ, j4, j5, j6, du, j7, C, j8, j9, ka, kb float64
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, dv, dw, dx, dy, dz, a0, kl float64
	var dA, km, q, dB, dC, dD, a1, kn, af, dE, dF, dG, dH, a2, ko, kp float64
	var h, kq, i float64
	_, _ = d3, ea
	dI = m.G0
	b = dI - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dJ-(b+2048)) < 131073 {
		goto B
	}
	Fn390(m, b+2048)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
B:
	c = 0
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
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Y
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f3
	if Y == c {
		goto C
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	a3 = base.I32_trunc_sat_f64_u(jY)
	if Y != 7 {
		goto aa
	}
	if a3 == 0 {
		goto C
	}
aa:
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b1
	b2 = 4681273009837703168
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b1
	Fn223(m, b+2016, l1, b+1552)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if base.I32_wrap_i64(Y) != 72 {
		goto ab
	}
	dM = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = *(*int32)(unsafe.Add(a, uint32(ag+a3)+12))
	if dN == dM {
		goto ac
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f7
	Fn1867(m, b+1968, b+1472, 68168, 1175088)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b3
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f8
	Fn1159(m, b+4096, b+1456, b+1440, b+1424)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
ad:
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = jZ
	e = ag
ae:
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aN
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ce
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gr
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cf
	bc = 0
	cg = cf & 4294967295
	if cg != aN {
		G = bc
		goto k
	}
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	v = base.I32_trunc_sat_f64_u(j0)
	bd = e + v
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	if F == 0 {
		G = v
		goto k
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gt
	d1 = Fn826(m, b+1360)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		G = v
		goto k
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*int32)(unsafe.Add(a, _consts[50]))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+d5+F*24)+22)))
	if d6 == 0 {
		goto af
	}
	G = v
k:
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gv
	Fn846(m, b+4096, b+1344)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gx
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	d8 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(j1))))
	be = bc
	aj = G
	H = 65536
	ak = d8
ag:
	ee = *(*int32)(unsafe.Add(a, _consts[51]))
	if ak == 0 {
		goto ah
	}
	bf = e + l1
	bg = e + aj
	j = be + e + 9
	k = 0
	al = e
ai:
	if H != 65536 {
		goto aj
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	am = e + base.I32_trunc_sat_f64_u(j2)
	ef = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(ef) <= uint32(k) {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(eg) <= uint32(k) {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n = *(*int64)(unsafe.Add(a, uint32(al+eh)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = n
m:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gz
al:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if H == ek {
		goto d
	}
	if cg != 7 {
		goto am
	}
	el = *(*int32)(unsafe.Add(a, _consts[51]))
	if el == ee {
		goto d
	}
am:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gD
	Fn713(m, b+1760, b+1328, b+1312)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(cj+-1) {
		goto an
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto d
	}
b:
	bz = k + 1
	if ak != bz {
		j = j + 12
		k = bz
		al = al + 8
		goto ai
	}
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eX != 72 {
		goto ao
	}
	kc = *(*float64)(unsafe.Add(a, uint32(l2)))
	eY = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(kc))+12))
	if eY == 0 {
		goto ap
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h6
	Fn1867(m, b+4096, b+752, 68168, 1175232)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = kd
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cD
	cE = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h8
	Fn1159(m, b+4096, b+736, b+720, b+704)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ib
aq:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ij
ar:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ir
	Fn737(m, b+4096, b+656)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if base.F64_ne(ke, float64(0)) != 0 {
		goto as
	}
	Q = b + 1936
D:
	cN = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cN
	aa = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cN
	r = base.I32_wrap_i64(aa)
	if r != 33 {
		goto at
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iG
	s = b + 1648
	ff = 0
	fg = m.G0
	d = fg - 48
	m.G0 = d
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	kh = *(*float64)(unsafe.Add(a, uint32(b+560)))
	aC = bD + base.I32_trunc_sat_f64_u(kh)
	fh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fh == ff {
		goto au
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if fi != 0 {
		goto av
	}
au:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cO
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cO
e:
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cQ
	iH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iH
	bE = base.I32_wrap_i64(cQ)
	if bE == 33 {
		goto aw
	}
	if bE != 6 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665131079630323712
E:
	m.G0 = d + 48
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iL
	bF = b + 544
	bG = 7648
	bH = 8
	cR = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	if cR&-129 == 67 {
		goto ay
	}
	x = 0
f:
	bI = base.B2i32(x == 0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(bI)
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iQ
	cS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cS
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_eq(kk, float64(0)) != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 2
	if r != 5 {
		goto aB
	}
	dv = float64(0)
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = dv
aA:
	cT = aa & 4294967295
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aR
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iR
	if 1 < uint64(aR+-1) {
		goto aD
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto F
	}
G:
	km = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	q = km
aE:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = q
	if 1 < uint64(B+-1) {
		goto aF
	}
	dB = float64(0)
	if base.F64_gt(q, dB)|base.F64_lt(q, dB) == 1 {
		goto H
	}
	t = B
	af = q
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = t
	if 1 < uint64(t+-1) {
		goto aG
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto I
	}
g:
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jF
	Fn125(m, b+4096, l1, b+224, b+208, b+192)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ad
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jG
	if ad == 0 {
		goto J
	}
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	bS = base.I32_trunc_sat_f64_u(kq)
	if ad != 7 {
		goto aH
	}
	if bS == 0 {
		goto J
	}
aH:
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c7
	c8 = 4681273009837703168
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	Fn244(m, b+2016, l1, b+176)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if base.I32_wrap_i64(ad) != 72 {
		goto aI
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e+bS)+12))
	if fO == 0 {
		goto aJ
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jI
	Fn1867(m, b+4096, b+96, 68168, 1175376)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jM
	Fn1159(m, b+4096, b+80, b+64, b+48)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 4112
	return
a:
	return
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 0
	Q = b + 2000
	goto D
C:
	Fn1758(m, 42, 68032)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gl
	Fn1867(m, b+1888, b+1536, 68168, 1278120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cd
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gm
	Fn1159(m, b+2000, b+1520, b+1504, b+1488)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d0
	goto ae
ac:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	a5 = 72
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[22]))))
	ah = a4 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	if uint32(dQ) <= uint32(D) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23]))) = D + a6
	dR = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(D)>>4)))) = uint8(a5)
	u = D
aL:
	E = ag + u
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gd
	a7 = b + 1408
	g = *(*float64)(unsafe.Add(a, uint32(a7)))
	b5 = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto o
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aM
	}
	b7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b7) {
		goto aN
	}
	b8 = b7
aO:
	Z = b8
M:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = dW + u
	*(*int32)(unsafe.Add(a, uint32(bb))) = 1
	if Z == 0 {
		goto aP
	}
	ca = Z
aQ:
	*(*int64)(unsafe.Add(a, uint32(bb+dV)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(u)
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ge
	Fn804(m, b+4096, b+1392, b+1376)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto ad
aK:
	dS = Fn1760(m, a6, a5)
	a = m.M
	u = dS
	goto aL
o:
	Z = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto M
aM:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto o
	}
aR:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	ba = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aS:
	Z = base.I64_extend_i32_u(ba) | -2212217395085312
	goto M
aN:
	b8 = 9221120237041090560
	goto aO
N:
	dT = 0
	a8 = Fn1738(m, dT, 4)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = a8 + dU
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(g, float64(0))
	if uint64(b9) < 4294967296 {
		goto aT
	}
	a9 = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a9
	ba = a8
	goto aS
aT:
	a9 = 1
	goto aU
aP:
	ca = -2243003720663040
	goto aQ
af:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*int32)(unsafe.Add(a, _consts[50]))
	ed = *(*int32)(unsafe.Add(a, uint32(eb+ec+F*24)+8))
	be = ed + 8
	aj = v
	H = F
	ak = d9
	goto ag
l:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ci
	goto m
aj:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if ei&4 == 0 {
		goto b
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ch == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ch
	ej = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(ej)
	goto al
ak:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
d:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gH
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ck
	j3 = *(*float64)(unsafe.Add(a, uint32(bf)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = j3
	if ck != 6 {
		goto aV
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gJ
	Fn993(m, b+1744, b+1200)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(cl+-1) {
		goto aW
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto O
	}
P:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g2
	Fn1159(m, b+4096, b+1088, b+1072, b+1056)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g7
aX:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g9
aY:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(cu+-1) {
		goto aZ
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto Q
	}
	goto b
an:
	if cj == 0 {
		goto b
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gF
	an = b + 1296
	aO = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aO != 1 {
		goto a0
	}
	dk = *(*float64)(unsafe.Add(a, uint32(an)))
	dl = float64(0)
	I = base.F64_gt(dk, dl) | base.F64_lt(dk, dl)
p:
	if I == 0 {
		goto b
	}
	goto d
a0:
	aX = *(*float64)(unsafe.Add(a, uint32(an)))
	if aO&-129 == 67 {
		en = 0
		eo = *(*int32)(unsafe.Add(a, _consts[1]))
		ep = *(*int32)(unsafe.Add(a, uint32(eo+base.I32_trunc_sat_f64_u(aX))))
		I = base.B2i32(ep != en)
		goto p
	}
	if aO == 4 {
		I = base.F64_ne(aX, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(aX) != 0)
	goto p
aV:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cq
	Fn1867(m, b+1840, b+1280, 66696, 1278192)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gW
	Fn1166(m, b+4096, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g1
	goto aY
O:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cm
	Fn1867(m, b+1872, b+1168, 66696, 1175160)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gM
	co = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cp
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gR
	Fn1166(m, b+1952, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aX
aW:
	if cl == 0 {
		goto P
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gL
	ao = b + 1184
	aP = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if aP != 1 {
		goto a1
	}
	do = *(*float64)(unsafe.Add(a, uint32(ao)))
	dp = float64(0)
	J = base.F64_gt(do, dp) | base.F64_lt(do, dp)
q:
	if J == 0 {
		goto P
	}
	goto O
a1:
	aY = *(*float64)(unsafe.Add(a, uint32(ao)))
	if aP&-129 == 67 {
		eq = 0
		er = *(*int32)(unsafe.Add(a, _consts[1]))
		es = *(*int32)(unsafe.Add(a, uint32(er+base.I32_trunc_sat_f64_u(aY))))
		J = base.B2i32(es != eq)
		goto q
	}
	if aP == 4 {
		J = base.F64_ne(aY, float64(0))
		goto q
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aY) != 0)
	goto q
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 72 {
		goto a2
	}
	if aq != 7 {
		goto a3
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if aj != base.I32_trunc_sat_f64_u(j4) {
		goto c
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+6)))
	if H != eB {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if eC != base.I32_trunc_sat_f64_u(j5) {
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eD != eE {
		goto c
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if eF&1 != 0 {
		goto c
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hd
	eG = m.G0
	f = eG - 48
	m.G0 = f
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	j6 = *(*float64)(unsafe.Add(a, uint32(b+976)))
	bi = bh + base.I32_trunc_sat_f64_u(j6)
	eH = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ar = bh + eH
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+6)))
	if eI != 0 {
		goto a4
	}
	bj = ar + k*20
	du = *(*float64)(unsafe.Add(a, uint32(bj)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+17)))
	if A != 58 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = du
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	cv = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(f))) = cv
	Fn1847(m, f+32, f)
	a = m.M
	he = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = he
	hf = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = hf
R:
	m.G0 = f + 48
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hi
a6:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if cz == 0 {
		goto b
	}
	if cz != 7 {
		goto a7
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(j9) == 0 {
		goto b
	}
a7:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hM
	bn = b + 896
	bo = 69144
	bp = 8
	cA = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if cA&-129 == 67 {
		goto a8
	}
	w = 0
h:
	if w != 0 {
		goto a9
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hS
	bq = b + 880
	br = 80520
	bs = 23
	cB = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	if cB&-129 == 67 {
		goto ba
	}
	L = 0
r:
	if L == 0 {
		goto bb
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hU
	goto b
aZ:
	if cu == 0 {
		goto b
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hb
	ap = b + 1040
	aQ = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aQ != 1 {
		goto bc
	}
	ds = *(*float64)(unsafe.Add(a, uint32(ap)))
	dt = float64(0)
	K = base.F64_gt(ds, dt) | base.F64_lt(ds, dt)
s:
	if K == 0 {
		goto b
	}
	goto Q
bc:
	aZ = *(*float64)(unsafe.Add(a, uint32(ap)))
	if aQ&-129 == 67 {
		ey = 0
		ez = *(*int32)(unsafe.Add(a, _consts[1]))
		eA = *(*int32)(unsafe.Add(a, uint32(ez+base.I32_trunc_sat_f64_u(aZ))))
		K = base.B2i32(eA != ey)
		goto s
	}
	if aQ == 4 {
		K = base.F64_ne(aZ, float64(0))
		goto s
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto s
i:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hK
	goto a6
j:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cx
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hD
	if base.I32_wrap_i64(cx) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(bm)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cy
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hE
	Fn1040(m, b+4096, b+992, l)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hG
bd:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hI
	goto i
t:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cw
	goto j
c:
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hA
	Fn1160(m, b+4096, b+960, b+944)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hC
	goto i
a3:
	if aq&-129 != 67 {
		goto c
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if hq != 1 {
		goto c
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hu
	Fn584(m, b+4096, b+928, b+912)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hw
	goto i
a2:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if hj != 1 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto S
	}
	l = base.I32_trunc_sat_f64_u(C)
be:
	if 2147483646 < uint32(l) {
		goto T
	}
	if base.F64_ne(C, base.F64_convert_i32_u(l)) != 0 {
		goto T
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bm = base.I32_trunc_sat_f64_u(j8)
	as = e + bm
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(eJ) <= uint32(l) {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(eK) <= uint32(l) {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(as)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+eL+l<<3)))
	if o == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(o) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = o
	goto j
a4:
	bk = k << 3
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(ar+k+bk&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hg
	j7 = *(*float64)(unsafe.Add(a, uint32(ar+bk+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = j7
	goto R
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = du
	goto R
S:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bg
	}
	bl = 0
bh:
	l = bl
	goto be
bg:
	bl = -1
	goto bh
T:
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hn
	Fn1160(m, b+4096, b+1024, b+1008)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hp
	goto i
bf:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
a9:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h2
	goto b
a8:
	ka = *(*float64)(unsafe.Add(a, uint32(bn)))
	at = base.I32_trunc_sat_f64_u(ka)
	if bo == at {
		w = 1
		goto h
	}
	eQ = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = au + at
	eR = *(*int32)(unsafe.Add(a, uint32(av)))
	if eR != bp {
		goto bi
	}
	if cA == 195 {
		goto bj
	}
	eS = Fn1848(m, bo, at, bp)
	a = m.M
	w = eS
	goto h
bi:
	w = eQ
	goto h
bj:
	hN = *(*int64)(unsafe.Add(a, uint32(av+4)))
	hO = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	hP = *(*int64)(unsafe.Add(a, uint32(av+4)))
	hQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	w = base.B2i32(hN == hO) & base.B2i32(hP == hQ)
	goto h
bb:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h0
	Fn221(m, b+4096, l1, b+864, b+848, b+832)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
ba:
	kb = *(*float64)(unsafe.Add(a, uint32(bq)))
	aw = base.I32_trunc_sat_f64_u(kb)
	if br == aw {
		L = 1
		goto r
	}
	eT = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = bt + aw
	eU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eU != bs {
		aA = eT
		goto u
	}
	if cB == 195 {
		goto bk
	}
	eV = Fn1848(m, br, aw, bs)
	a = m.M
	L = eV
	goto r
u:
	L = aA
	goto r
bk:
	ax = bu + 4
	ay = bt + 80524
	az = 22
bl:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bx = base.B2i32(bv == bw)
	if bv != bw {
		aA = bx
		goto u
	}
	by = 1
	if az != 0 {
		ax = ax + by
		ay = ay + by
		az = az + -1
		goto bl
	}
	aA = bx
	goto u
ao:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = in
	Fn1867(m, b+4096, b+816, 68168, 1278264)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cI
	cJ = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = io
	Fn1159(m, b+2032, b+800, b+784, b+768)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto ar
ap:
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bB = 72
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[22]))))
	aB = bA * 12
	N = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[24])))
	if uint32(e1) <= uint32(N) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23]))) = N + bC
	e2 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(N)>>4)))) = uint8(bB)
	O = N
bn:
	P = e + O
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = -536561674272240
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(O)
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ic
	Fn804(m, b+4096, b+688, b+672)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ih
	goto aq
bm:
	e3 = Fn1760(m, bC, bB)
	a = m.M
	O = e3
	goto bn
as:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if e8 != 72 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	e9 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(kf))))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(e9)
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 4611686018427387904
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cK
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if iw != cK {
		goto bq
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	if base.F64_lt(kg, float64(2)) != 0 {
		goto U
	}
	goto L
bo:
	is = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = it
	Fn1167(m, b+4096, b+640)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iv
	goto bp
U:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cL
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cM
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cM
	Fn1160(m, b+4096, b+592, b+576)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iE
	Q = b + 2000
	goto D
bq:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iA
	fb = Fn1862(m, b+624, b+608)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 1 {
		goto L
	}
	goto U
at:
	bI = base.B2i32(r != 6)
	goto az
av:
	fj = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bD+fj)))
	if p == 0 {
		cP = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cP
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cP
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn1739(m, d+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
ax:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665148671816368128
	goto E
aw:
	iI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iJ
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	ki = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ki))
	goto E
ay:
	kj = *(*float64)(unsafe.Add(a, uint32(bF)))
	aD = base.I32_trunc_sat_f64_u(kj)
	if bG == aD {
		x = 1
		goto f
	}
	fk = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = aE + aD
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fl != bH {
		goto br
	}
	if cR == 195 {
		goto bs
	}
	fm = Fn1848(m, bG, aD, bH)
	a = m.M
	x = fm
	goto f
br:
	x = fk
	goto f
bs:
	iM = *(*int64)(unsafe.Add(a, uint32(aF+4)))
	iN = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[53])))
	iO = *(*int64)(unsafe.Add(a, uint32(aF+4)))
	iP = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[53])))
	x = base.B2i32(iM == iN) & base.B2i32(iO == iP)
	goto f
aB:
	dv = float64(1)
	goto aC
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	kl = *(*float64)(unsafe.Add(a, uint32(l3)))
	dA = base.F64_convert_i32_u(base.B2i32(cT != 7) | base.B2i32(base.I32_trunc_sat_f64_u(kl) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dA
	q = dA
	goto aE
aD:
	if aR == 0 {
		goto G
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iT
	aG = b + 528
	aS = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if aS != 1 {
		goto bt
	}
	dy = *(*float64)(unsafe.Add(a, uint32(aG)))
	dz = float64(0)
	R = base.F64_gt(dy, dz) | base.F64_lt(dy, dz)
v:
	if R == 0 {
		goto G
	}
	goto F
bt:
	a0 = *(*float64)(unsafe.Add(a, uint32(aG)))
	if aS&-129 == 67 {
		fn = 0
		fo = *(*int32)(unsafe.Add(a, _consts[1]))
		fp = *(*int32)(unsafe.Add(a, uint32(fo+base.I32_trunc_sat_f64_u(a0))))
		R = base.B2i32(fp != fn)
		goto v
	}
	if aS == 4 {
		R = base.F64_ne(a0, float64(0))
		goto v
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	goto v
H:
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = 2
	af = base.F64_convert_i32_u(base.B2i32(cT != 0) | base.B2i32(base.I32_trunc_sat_f64_u(kn) != 0))
	goto n
aF:
	if B == 0 {
		t = 0
		af = q
		goto n
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iV
	aH = b + 512
	aT = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if aT != 1 {
		goto bu
	}
	dC = *(*float64)(unsafe.Add(a, uint32(aH)))
	dD = float64(0)
	S = base.F64_gt(dC, dD) | base.F64_lt(dC, dD)
w:
	if S == 0 {
		t = B
		af = q
		goto n
	}
	goto H
bu:
	a1 = *(*float64)(unsafe.Add(a, uint32(aH)))
	if aT&-129 == 67 {
		fq = 0
		fr = *(*int32)(unsafe.Add(a, _consts[1]))
		fs = *(*int32)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(a1))))
		S = base.B2i32(fs != fq)
		goto w
	}
	if aT == 4 {
		S = base.F64_ne(a1, float64(0))
		goto w
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0)
	goto w
J:
	Fn1758(m, 42, 68032)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1758(m, 42, 68032)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ab
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iY
	if ab == 0 {
		goto V
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	bJ = base.I32_trunc_sat_f64_u(ko)
	if ab != 7 {
		goto bv
	}
	if bJ == 0 {
		goto V
	}
bv:
	if r < 6 {
		goto x
	}
	kp = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kp) == 0) != 0 {
		goto x
	}
	if r|128 == 195 {
		goto x
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cU
	cV = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cV
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iZ
	Fn795(m, b+4096, b+480, b+464)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i2
bw:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i6
	Fn740(m, b+4096, b+448, b+432)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cY
	Fn252(m, b+4096, l1, b+416)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i8
	if base.I32_wrap_i64(ab) != 72 {
		goto bx
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e+bJ)+12))
	if fz == 0 {
		goto by
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ja
	Fn1867(m, b+1824, b+336, 68168, 1175304)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jd
	Fn1159(m, b+4096, b+320, b+304, b+288)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ji
bz:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jr
	goto g
aG:
	if t == 0 {
		goto g
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iX
	aI = b + 496
	aU = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if aU != 1 {
		goto bA
	}
	dG = *(*float64)(unsafe.Add(a, uint32(aI)))
	dH = float64(0)
	T = base.F64_gt(dG, dH) | base.F64_lt(dG, dH)
y:
	if T == 0 {
		goto g
	}
	goto I
bA:
	a2 = *(*float64)(unsafe.Add(a, uint32(aI)))
	if aU&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[1]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(a2))))
		T = base.B2i32(fv != ft)
		goto y
	}
	if aU == 4 {
		T = base.F64_ne(a2, float64(0))
		goto y
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)
	goto y
x:
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i4
	goto bw
bx:
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jt
	Fn1867(m, b+1808, b+400, 68168, 1278336)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jw
	Fn1159(m, b+1856, b+384, b+368, b+352)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto g
by:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bL = 72
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[22]))))
	aJ = bK * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[24])))
	if uint32(fC) <= uint32(U) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23]))) = U + bM
	fD = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(U)>>4)))) = uint8(bL)
	y = U
bC:
	V = e + y
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jk
	bN = b + 272
	h = *(*float64)(unsafe.Add(a, uint32(bN)))
	c0 = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto z
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto bD
	}
	c2 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(c2) {
		goto bE
	}
	c3 = c2
bF:
	ac = c3
W:
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = fI + y
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	if ac == 0 {
		goto bG
	}
	c5 = ac
bH:
	*(*int64)(unsafe.Add(a, uint32(bR+fH)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(y)
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jl
	Fn804(m, b+4096, b+256, b+240)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jp
	goto bz
bB:
	fE = Fn1760(m, bM, bL)
	a = m.M
	y = fE
	goto bC
z:
	ac = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto W
bD:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto z
	}
bI:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bJ:
	ac = base.I64_extend_i32_u(bQ) | -2212217395085312
	goto W
bE:
	c3 = 9221120237041090560
	goto bF
X:
	fF = 0
	bO = Fn1738(m, fF, 4)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bO + fG
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(h, float64(0))
	if uint64(c4) < 4294967296 {
		goto bK
	}
	bP = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bP
	bQ = bO
	goto bJ
bK:
	bP = 1
	goto bL
bG:
	c5 = -2243003720663040
	goto bH
aI:
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jT
	Fn1867(m, b+4096, b+160, 68168, 1278408)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jU
	Fn1159(m, b+4096, b+144, b+128, b+112)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto K
aJ:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[22]))))
	aL = bT * 12
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	fR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	if uint32(fR) <= uint32(W) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23]))) = W + bV
	fS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(W)>>4)))) = uint8(bU)
	z = W
bN:
	X = e + z
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jO
	bW = b + 32
	i = *(*float64)(unsafe.Add(a, uint32(bW)))
	c9 = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	da = c9 + -1
	if 3 < uint64(da) {
		goto A
	}
	switch base.I32_wrap_i64(da) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bO
	}
	db = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(db) {
		goto bP
	}
	dc = db
bQ:
	ae = dc
Y:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = fX + z
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if ae == 0 {
		goto bR
	}
	de = ae
bS:
	*(*int64)(unsafe.Add(a, uint32(b0+fW)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(z)
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jP
	Fn804(m, b+4096, b+16, b)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto K
bM:
	fT = Fn1760(m, bV, bU)
	a = m.M
	z = fT
	goto bN
A:
	ae = c9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto Y
bO:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto A
	}
bT:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bU:
	ae = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto Y
bP:
	dc = 9221120237041090560
	goto bQ
Z:
	fU = 0
	bX = Fn1738(m, fU, 4)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = bX + fV
	dd = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(i, float64(0))
	if uint64(dd) < 4294967296 {
		goto bV
	}
	bY = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bY
	bZ = bX
	goto bU
bV:
	bY = 1
	goto bW
bR:
	de = -2243003720663040
	goto bS
}
func Fn449(m *base.Module) {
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
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[22]))))
	ar = ex * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	iX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[24])))
	if uint32(iX) <= uint32(Y) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23]))) = Y + ey
	iY = *(*int32)(unsafe.Add(a, _consts[25]))
	iZ = 37
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(Y)>>4)))) = uint8(iZ)
	Z = Y
ab:
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i1+Z))) = 0
	ez = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[1]))
	eA = i2 + Z + ez
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eA)+16)) = uint8(ez)
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i3+Z)+4)) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	eB = 72
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eC<<1)+uint32(_consts[22]))))
	as = eC * 12
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23])))
	i4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[24])))
	if uint32(i4) <= uint32(aa) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))) = aa + eD
	i5 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(i5+int32(uint32(aa)>>4)))) = uint8(eB)
	B = aa
ad:
	ab = A + B
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	aS = 4679155350442606592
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
	ja = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a1 = 4679165246047256576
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
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn442(m, b+2656, b+1760)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[55])) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[56])) = gz
	eO = 72
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eP<<1)+uint32(_consts[22]))))
	av = eP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	jf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	if uint32(jf) <= uint32(ac) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23]))) = ac + eQ
	jg = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(jg+int32(uint32(ac)>>4)))) = uint8(eO)
	y = ac
ap:
	ad = A + y
	a9 = 3
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ba = 4679155350442606592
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
	jl = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bj = 4679170743605395456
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
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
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
	br = 4679171843117023232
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
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn442(m, b+2656, b+1696)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[58])) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[59])) = gC
	e6 = 72
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(e7<<1)+uint32(_consts[22]))))
	az = e7 * 12
	ae = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	jt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	if uint32(jt) <= uint32(ae) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23]))) = ae + e8
	ju = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(ju+int32(uint32(ae)>>4)))) = uint8(e6)
	w = ae
aG:
	af = A + w
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	bz = 4679155350442606592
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
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bI = 4679170743605395456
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
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bQ = 4679199330907717632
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
	jF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bY = 4679200430419345408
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
	jI = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn442(m, b+2656, b+1616)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[60])) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[61])) = gF
	ft = 72
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu<<1)+uint32(_consts[22]))))
	aE = fu * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	jK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	if uint32(jK) <= uint32(ag) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23]))) = ag + fv
	jL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(jL+int32(uint32(ag)>>4)))) = uint8(ft)
	d = ag
a2:
	ah = A + d
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	b6 = 4679205927977484288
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
	jQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cf = 4679207027489112064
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
	jT = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cn = 4679208127000739840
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
	jW = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cv = 4679209226512367616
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
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cD = 4679210326023995392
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
	j2 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn442(m, b+2656, b+1520)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[63])) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[64])) = gI
	fV = 72
	fW = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(fW<<1)+uint32(_consts[22]))))
	aK = fW * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	if uint32(j4) <= uint32(ai) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23]))) = ai + fX
	j5 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(j5+int32(uint32(ai)>>4)))) = uint8(fV)
	C = ai
bt:
	aj = A + C
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	cL = 4679155350442606592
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
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cU = 4679216923093762048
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
	kd = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn442(m, b+2656, b+1472)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = 8
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[65])) = gK
	kg = 0
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[66])) = gL
	c2 = 4679223520163528704
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c3
	gM = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gM
	gN = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gN
	Fn807(m, b+2784, b+1456, b+1440, 795997144)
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
	Fn807(m, b+2768, b+1424, b+1408, 132808088)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gQ
	gR = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gT
	Fn1157(m, b+2752, b+1392, b+1376)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	kk = Fn663(m)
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
	gW = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gY
	Fn391(m, b+2656, b+1360, b+1344, b+1328)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	c7 = 4679225719186784256
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c8
	gZ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gZ
	g0 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g0
	Fn807(m, b+2656, b+1312, b+1296, -1309052332)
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
	Fn807(m, b+2656, b+1280, b+1264, 132808088)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = de
	df = 4679227918210039808
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dd
	Fn807(m, b+2656, b+1248, b+1232, 1183039982)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = di
	g1 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g1
	g2 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	Fn1157(m, b+2656, b+1216, b+1200)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = 8
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[73])) = g3
	ks = 0
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[74])) = g4
	dj = 4679225719186784256
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dj
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dk
	g5 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g5
	g6 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g6
	Fn807(m, b+2656, b+1184, b+1168, -1309052332)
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
	Fn807(m, b+2656, b+1152, b+1136, 132808088)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dq
	dr = 4679231216744923136
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dr
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dp
	Fn807(m, b+2656, b+1120, b+1104, -475492168)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = du
	g7 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g7
	g8 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	Fn1157(m, b+2656, b+1088, b+1072)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[75])) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[76])) = ha
	kx = 2
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(f8<<1)+uint32(_consts[22]))))
	aN = f8 * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	ky = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
	if uint32(ky) <= uint32(ak) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23]))) = ak + f9
	kz = *(*int32)(unsafe.Add(a, _consts[25]))
	kA = 72
	*(*uint8)(unsafe.Add(a, uint32(kz+int32(uint32(ak)>>4)))) = uint8(kA)
	D = ak
bF:
	ga = 0
	kC = *(*int32)(unsafe.Add(a, _consts[1]))
	al = kC + D
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = kx
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	dv = 4679225719186784256
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dw
	hb = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hb
	hc = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hc
	Fn807(m, b+2656, b+1056, b+1040, -1309052332)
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
	Fn807(m, b+2656, b+1024, b+1008, 132808088)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dC
	dD = 4679227918210039808
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	Fn807(m, b+2656, b+992, b+976, 1183039982)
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
	Fn1834(m, D, kG, b+960)
	a = m.M
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dH
	dI = 4679225719186784256
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dH
	hd = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hd
	he = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = he
	Fn807(m, b+2736, b+944, b+928, -1309052332)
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
	Fn807(m, b+2720, b+912, b+896, 132808088)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dL
	dM = 4679231216744923136
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dL
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hi
	Fn807(m, b+2704, b+880, b+864, -475492168)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hk
	Fn1834(m, D, 1, b+848)
	a = m.M
	kK = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(D)
	kL = 8
	dN = 72
	*(*int64)(unsafe.Add(a, _consts[78])) = dN
	*(*int64)(unsafe.Add(a, _consts[79])) = dN
	hl = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, _consts[80])) = hl
	dO = 4679234515279806464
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
	Fn831(m, b+2656, b+832, b+816)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, _consts[81])) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, _consts[82])) = hn
	kN = Fn659(m)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(kN)
	kP = *(*int32)(unsafe.Add(a, _consts[83]))
	if kP == 0 {
		goto bG
	}
	dQ = 4679264202093756416
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dQ
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dR
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hp
	hq = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hq
	hr = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hr
	Fn810(m, b+2656, b+800, b+784, b+768, 588181694)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ht
	kR = *(*int32)(unsafe.Add(a, _consts[85]))
	if kR != 0 {
		gp = float64(57224)
		goto bH
	}
	kS = Fn653(m)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	gp = base.F64_convert_i32_u(kS)
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gp
	kU = *(*int32)(unsafe.Add(a, _consts[83]))
	if kU == 0 {
		goto bI
	}
	dS = 4679264751849570304
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dT
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hv
	hw = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hx
	Fn810(m, b+2656, b+752, b+736, b+720, 561236152)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hz
	kW = *(*int32)(unsafe.Add(a, _consts[86]))
	if kW != 0 {
		gq = float64(57232)
		goto bJ
	}
	kX = Fn645(m)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	gq = base.F64_convert_i32_u(kX)
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gq
	kZ = *(*int32)(unsafe.Add(a, _consts[83]))
	if kZ == 0 {
		goto bK
	}
	dU = 4679265301605384192
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dU
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hB
	hC = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hC
	hD = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hD
	Fn810(m, b+2656, b+704, b+688, b+672, 1324961726)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hF
	k1 = *(*int32)(unsafe.Add(a, _consts[87]))
	if k1 != 0 {
		gr = float64(57200)
		goto bL
	}
	k2 = Fn643(m)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	gr = base.F64_convert_i32_u(k2)
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = gr
	k4 = *(*int32)(unsafe.Add(a, _consts[83]))
	if k4 == 0 {
		goto bM
	}
	dW = 4679266401117011968
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dW
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hJ
	Fn810(m, b+2656, b+656, b+640, b+624, -1711475521)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hL
	hM = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hM
	hN = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hN
	Fn930(m, b+2656, b+608)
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
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1040(m, b+2656, b+96, z)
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
	*(*int64)(unsafe.Add(a, _consts[88])) = ap
	ld = 8
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[89])) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	hU = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hU
	hV = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hV
	Fn551(m, b+2000, b+80, b+64)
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
	h0 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h0
	h1 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h1
	Fn711(m, b+1984, b+32)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h5
	Fn511(m, b+2656, b+16, b)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
bT:
	z = z + 1
	goto bN
aa:
	i0 = Fn1760(m, ey, 37)
	a = m.M
	Z = i0
	goto ab
ac:
	i6 = Fn1760(m, eD, eB)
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
	eF = Fn1738(m, i7, 4)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	eK = Fn1738(m, jb, 4)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, _consts[1]))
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
	jh = Fn1760(m, eQ, eO)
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
	eS = Fn1738(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	eX = Fn1738(m, jm, 4)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e2 = Fn1738(m, jp, 4)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, _consts[1]))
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
	jv = Fn1760(m, e8, e6)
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
	fa = Fn1738(m, jw, 4)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ff = Fn1738(m, jA, 4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fk = Fn1738(m, jD, 4)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fp = Fn1738(m, jG, 4)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, _consts[1]))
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
	jM = Fn1760(m, fv, ft)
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
	fx = Fn1738(m, jN, 4)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fC = Fn1738(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fH = Fn1738(m, jU, 4)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fM = Fn1738(m, jX, 4)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, _consts[1]))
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
	fR = Fn1738(m, j0, 4)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j6 = Fn1760(m, fX, fV)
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
	fZ = Fn1738(m, j7, 4)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f4 = Fn1738(m, kb, 4)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, _consts[1]))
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
	kB = Fn1760(m, f9, 72)
	a = m.M
	D = kB
	goto bF
cW:
	Fn1758(m, 42, 63776)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn1758(m, 42, 63776)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn1758(m, 42, 63776)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn1758(m, 42, 63776)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn1758(m, 42, 63776)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn1758(m, 42, 63776)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn1758(m, 42, 63776)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn1758(m, 42, 63776)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn1758(m, 42, 63776)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn1758(m, 42, 63776)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn1758(m, 42, 63776)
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
	h6 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h6
	lk = 8
	h7 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h7
	h8 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h8
	h9 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h9
	Fn801(m, b+2656, b+592, b+576)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, _consts[83]))
	if lm == 0 {
		goto c2
	}
	d3 = 4678971732000768000
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d3
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d6
	Fn810(m, b+2656, b+560, b+544, b+528, -199021106)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ib
	lo = *(*int32)(unsafe.Add(a, _consts[83]))
	if lo == 0 {
		goto c1
	}
	d7 = 4679207027489112064
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ea
	Fn810(m, b+2656, b+512, b+496, b+480, -1368812677)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	gc = 0
	ic = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ic
	id = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = id
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	gd = Fn1738(m, gc, 6)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = gd + lq
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(ge))) = an + 60
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gd)
	lr = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lr == 0 {
		goto c0
	}
	eb = 4679268050384453632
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
	Fn810(m, b+2656, b+464, b+448, b+432, 492411378)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ik
	lt = *(*int32)(unsafe.Add(a, _consts[86]))
	if lt != 0 {
		gu = float64(57232)
		goto c3
	}
	lu = Fn645(m)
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
	gg = Fn1738(m, gf, 6)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, _consts[1]))
	gh = gg + lw
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(gh))) = an + 61
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gg)
	ed = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ed
	ee = 4679269699651895296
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
	Fn810(m, b+2656, b+416, b+400, b+384, -723495549)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	gi = 0
	io = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = io
	ip = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ip
	gj = Fn1738(m, gi, 6)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, _consts[1]))
	gk = gj + ly
	*(*int32)(unsafe.Add(a, uint32(gk)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(gk))) = an + 62
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gj)
	lz = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lz == 0 {
		goto cZ
	}
	eg = 4679271348919336960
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
	Fn810(m, b+2656, b+368, b+352, b+336, 280507039)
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
	iw = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
	lC = 8
	ix = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ix
	ei = 4679273547942592512
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ei
	ej = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ej
	iy = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iy
	iz = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iz
	Fn807(m, b+2656, b+320, b+304, 1079421440)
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
	ek = 4679272448430964736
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
	Fn810(m, b+2656, b+288, b+272, b+256, 156637649)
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
	iI = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iI
	iJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iJ
	gm = Fn1738(m, gl, 6)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, _consts[1]))
	gn = gm + lG
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(gn))) = an + 63
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(gm)
	lH = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if lH == 0 {
		goto cX
	}
	em = 4679274097698406400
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
	Fn810(m, b+2656, b+240, b+224, b+208, 2022770350)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iP
	eo = 4679275197210034176
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eo
	ep = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	iQ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iR
	Fn807(m, b+2656, b+192, b+176, 740530769)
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
	lM = *(*int32)(unsafe.Add(a, _consts[83]))
	if lM == 0 {
		goto cW
	}
	et = 4679276296721661952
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
	iU = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iV
	Fn810(m, b+2656, b+144, b+128, b+112, 1387444787)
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
		Fn1739(m, e, x)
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
	lg = Fn1744(m, E)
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
	lL = Fn1744(m, F)
	a = m.M
	aR = lL
	goto Z
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn613(m, b+352, b+64)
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
	Fn584(m, b+320, b+176, b+160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto m
G:
	Fn1758(m, 42, 4240)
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
		cb = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn789(m, b+336, b+256, b+240)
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
	Fn1834(m, aG, 2, b+208)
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
		cl = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn477(m, b+384, b+224)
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
	Fn1834(m, base.I32_trunc_sat_f64_u(bX), aR, b+192)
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
	Fn789(m, b+384, b+112, b+96)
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
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn789(m, b+384, b+144, b+128)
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
		Fn1739(m, g, s)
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
		cE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn489(m, b+384, b+32)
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
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[22]))))
	ah = aX * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	if uint32(cK) <= uint32(J) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23]))) = J + aY
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	cM = 72
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(J)>>4)))) = uint8(cM)
	A = J
av:
	cO = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1834(m, A, 0, b+16)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1834(m, A, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto v
au:
	cN = Fn1760(m, aY, 72)
	a = m.M
	A = cN
	goto av
}
func Fn613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, dl, ah, dm, dn, aA, bi, aB, x, do, y, K, bj, bk, bl int64
	var dp, bm, z, bn, bo, bp, dq, dr, ds, dt, A, du, ai, dv, dw, aC int64
	var bq, br, bs, aj, dx, dy, bt, bu, ak, dz, dA, dB, dC, bv, dD, dE int64
	var bw, dF, dG, L, N, dH, dI, bx, B, by, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, bz, bA, bB, aD, dT, bC, C, bD, bE, dU, dV, dW int64
	var dX, bF, D, bG, bH, E, bI, bJ, dY, dZ, d0, d1, bK, F, bL, bM int64
	var d2, d3, d4, d5, bN, G, bO, bP, d6, d7, d8, d9, ea, eb, ec, bQ int64
	var H, bR, ed, ee, bS, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, bT, bU, bV, aE, er, aF, es, et, bW, eu, ev, ew, bX, I, bY int64
	var bZ, ex, ey, ez, eA, b0, eB, eC, eD, b1, eE, eF, eG, eH, b2, b3 int64
	var b4, b5, b6, eI, eJ, b7, b8, eK int64
	var eL, b, g, h, d, eM, eN, eO, b9, aG, eP, eQ, eR, al, O, eS int32
	var eT, ca, eU, P, eV, eW, cb, cc, cd, ce, cf, eX, aH, eY, eZ, e0 int32
	var cg, e1, e2, e3, e4, ch, aI, e5, e6, e7, am, J, e8, e9, fa, fb int32
	var fc, fd, aJ, fe, ff, fg, ci, cj, ck, f, cl, Q, fh, fi, fj, cm int32
	var l, cn, co, aK, fk, fl, fm, fn, fo, R, cp, fp, fq, cq, aL, cr int32
	var S, i, cs, ct, T, n, cu, aM, fr, fs, ft, fu, o, cv, cw, aN int32
	var fv, fw, fx, cx, cy, aO, cz, U, p, cA, aP, fy, fz, fA, fB, aQ int32
	var cB, V, q, cC, aR, fC, fD, fE, fF, cD, cE, aS, an, fG, fH, fI int32
	var fJ, W, fK, cF, ao, cG, cH, X, r, cI, aT, fL, fM, fN, fO, cJ int32
	var Y, s, cK, aU, fP, fQ, fR, fS, cL, fT, cM, ap, fU, aq, ar, cN int32
	var ac, cO, cP, ad, cQ, aV, fV, cR, aW, as, cS, ae, cT, cU, fW, cV int32
	var at, fX, au, av, cW, af, cX, cY, ag, aX, fY, aY, aZ, fZ, cZ, a0 int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, a1, aw, f0, f1, f2, a2, a3 int32
	var f3, f4, f5, f6, c9, Z, t, da, a4, f7, f8, f9, ga, gb, gc, gd int32
	var ge int32
	var gf, gg, a5, a6, db, dc, dd, a7, a8, gh, u, gi, j, gj, a9, ba float64
	var de, df, dg, bb, bc, gk, k, bd, gl, aa, be, bf, bg, c, dh, gm float64
	var ab, gn, gp, gq, ax, ay, gr, az, v, di, dj, bh, gs, gt, dk, gu float64
	e = 0
	eL = m.G0
	b = eL - 1280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	gf = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(gf)
	d = g + h
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eM) < 3 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eN) < 3 {
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+eO)+16))
	if w == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(w) {
		goto T
	}
	a6 = base.F64_reinterpret_i64(w)
U:
	db = float64(0)
	if base.F64_gt(a6, db)|base.F64_lt(a6, db) == 1 {
		goto A
	}
c:
	a8 = float64(0)
	aB = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 0 {
		goto V
	}
	y = aB
	P = O
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = u
	if uint32(P) < 4 {
		j = a8
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eV) < 4 {
		j = a8
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int64)(unsafe.Add(a, uint32(g+eW)+24))
	if K == 0 {
		j = a8
		goto e
	}
	if 18444492273895866367 < uint64(K) {
		goto W
	}
	j = base.F64_reinterpret_i64(K)
e:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ce = base.I32_trunc_sat_f64_s(j)
X:
	switch ce {
	case 0:
		goto Y
	default:
	case 4:
		goto Z
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	Fn516(m, b+1136, b+80)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e2) < 3 {
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e3) < 3 {
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+e4)+16))
	if A == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(A) {
		goto aa
	}
	ba = base.F64_reinterpret_i64(A)
ab:
	de = float64(0)
	if base.F64_gt(ba, de)|base.F64_lt(ba, de) == 1 {
		goto C
	}
f:
	b3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b3
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	Fn1834(m, h, 2, b+48)
	a = m.M
	b5 = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eJ
	Fn807(m, b+1264, b+32, b+16, 344506837)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	b8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b8
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	Fn1834(m, h, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	*(*float64)(unsafe.Add(a, uint32(l0))) = gu
b:
	m.G0 = b + 1280
	return
A:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
ac:
	if ah == 0 {
		goto c
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	aG = b + 752
	aA = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if aA != 1 {
		goto ad
	}
	dc = *(*float64)(unsafe.Add(a, uint32(aG)))
	dd = float64(0)
	al = base.F64_gt(dc, dd) | base.F64_lt(dc, dd)
t:
	if al == 0 {
		goto c
	}
	goto A
T:
	if w&4398046511104 == 0 {
		goto ae
	}
	b9 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a5 = gg
	ah = dl
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	if 1 < uint64(ah+-1) {
		goto ac
	}
	a6 = a5
	goto U
ae:
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	ah = int64(uint64(w)>>43) & 255
	goto af
ad:
	a7 = *(*float64)(unsafe.Add(a, uint32(aG)))
	if aA&-129 == 67 {
		eP = 0
		eQ = *(*int32)(unsafe.Add(a, _consts[1]))
		eR = *(*int32)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(a7))))
		al = base.B2i32(eR != eP)
		goto t
	}
	if aA == 4 {
		al = base.F64_ne(a7, float64(0))
		goto t
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto t
V:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eS == 0 {
		y = aB
		P = O
		u = float64(0)
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+eT)))
	if base.B2i32(x == 0) != 0 {
		y = aB
		P = O
		u = float64(0)
		goto d
	}
	if !(18444492273895866367 < uint64(x)) {
		y = 1
		P = O
		u = base.F64_reinterpret_i64(x)
		goto d
	}
	if x&4398046511104 != 0 {
		ca = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		eU = *(*int32)(unsafe.Add(a, uint32(d)))
		do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		gh = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		y = do
		P = eU
		u = gh
		goto d
	}
	y = int64(uint64(x)>>43) & 255
	P = O
	u = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
W:
	if K&4398046511104 != 0 {
		cb = b + 1264
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		gi = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		j = gi
		goto e
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto e
B:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ag
	}
	cc = 2147483647
ah:
	if base.F64_ne(j, j) != 0 {
		goto ai
	}
	cd = cc
aj:
	ce = cd
	goto X
ag:
	cc = -2147483648
	goto ah
ai:
	cd = 0
	goto aj
Y:
	J = base.I32_wrap_i64(y)
	if J != 38 {
		goto ak
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	Fn1834(m, h, 2, b+256)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	e8 = Fn1699(m, b+240, b+224, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		goto al
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
Z:
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bj
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	Fn1834(m, h, 2, b+128)
	a = m.M
	cf = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(cf)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	Fn515(m, b+1184, b+112)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aH = g + cf
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(eY) < 3 {
		goto am
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 2 < uint32(eZ) {
		goto an
	}
am:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bm
n:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn1834(m, h, 2, b+96)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dr
	goto b
a:
	return
an:
	e0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	z = *(*int64)(unsafe.Add(a, uint32(g+e0)+16))
	if z == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bn
		goto n
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
		goto n
	}
	if z&4398046511104 != 0 {
		cg = b + 1264
		*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
C:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto b
ao:
	if ai == 0 {
		goto f
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	aI = b + 64
	aC = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if aC != 1 {
		goto ap
	}
	df = *(*float64)(unsafe.Add(a, uint32(aI)))
	dg = float64(0)
	am = base.F64_gt(df, dg) | base.F64_lt(df, dg)
u:
	if am == 0 {
		goto f
	}
	goto C
aa:
	if A&4398046511104 == 0 {
		goto aq
	}
	ch = b + 1264
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a9 = gj
	ai = du
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	if 1 < uint64(ai+-1) {
		goto ao
	}
	ba = a9
	goto ab
aq:
	a9 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	ai = int64(uint64(A)>>43) & 255
	goto ar
ap:
	bb = *(*float64)(unsafe.Add(a, uint32(aI)))
	if aC&-129 == 67 {
		e5 = 0
		e6 = *(*int32)(unsafe.Add(a, _consts[1]))
		e7 = *(*int32)(unsafe.Add(a, uint32(e6+base.I32_trunc_sat_f64_u(bb))))
		am = base.B2i32(e7 != e5)
		goto u
	}
	if aC == 4 {
		am = base.F64_ne(bb, float64(0))
		goto u
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto u
ak:
	bc = float64(0)
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(fe) < 2 {
		k = bc
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ff) < 2 {
		k = bc
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int64)(unsafe.Add(a, uint32(g+fg)+8))
	if L == 0 {
		k = bc
		goto g
	}
	if 18444492273895866367 < uint64(L) {
		goto as
	}
	k = base.F64_reinterpret_i64(L)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto D
	}
	f = base.I32_trunc_sat_f64_s(k)
at:
	if 1 < uint32(J+-11) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	cl = g + base.I32_trunc_sat_f64_u(u)
	Q = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(Q)
	bd = float64(0)
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(fh) < 8 {
		aa = bd
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(fi) < 8 {
		aa = bd
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+fj)+56))
	if N == 0 {
		aa = bd
		goto h
	}
	if 18444492273895866367 < uint64(N) {
		goto av
	}
	aa = base.F64_reinterpret_i64(N)
h:
	if Q == base.I32_trunc_sat_f64_u(aa) {
		R = f
		goto aw
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dI
	l = b + 1152
	cn = 7
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = co + h
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(fk) <= uint32(cn) {
		goto ax
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(cn) < uint32(fl) {
		goto ay
	}
ax:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l))) = bx
o:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dM
	fn = Fn912(m, b+528, b+512, f)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	Fn1834(m, h, 7, b+496)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	R = fn
aw:
	be = base.F64_convert_i32_s(R)
	cp = g + Q
	fp = *(*int32)(unsafe.Add(a, uint32(cp)))
	bf = base.F64_convert_i32_u(fp)
	if base.F64_lt(be, bf) == 0 {
		i = R
		c = be
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = g + fq
	dR = *(*int64)(unsafe.Add(a, uint32(cq+R<<3)))
	if dR != -1 {
		i = R
		c = be
		goto v
	}
	aL = R
az:
	cr = aL + 1
	if cr < aL {
		goto aA
	}
	S = cr
aB:
	bg = base.F64_convert_i32_s(S)
	if base.F64_lt(bg, bf) == 0 {
		i = S
		c = bg
		goto v
	}
	dS = *(*int64)(unsafe.Add(a, uint32(cq+S<<3)))
	if dS == -1 {
		aL = S
		goto az
	}
	i = S
	c = bg
v:
	if base.F64_ge(c, bf) == 0 {
		goto aC
	}
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	Fn1834(m, h, 2, b+480)
	a = m.M
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto b
al:
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bu
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn1834(m, h, 2, b+208)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	Fn1700(m, b+1264, b+192)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	fb = Fn1701(m, b+176)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		goto aD
	}
	aJ = b + 1264
aE:
	dF = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto b
aD:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bv
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	bw = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	Fn807(m, b+1248, b+160, b+144, 344506837)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aJ = b + 1248
	goto aE
as:
	if L&4398046511104 != 0 {
		ci = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ci))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		gk = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		k = gk
		goto g
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto g
D:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aF
	}
	cj = 2147483647
aG:
	if base.F64_ne(k, k) != 0 {
		goto aH
	}
	ck = cj
aI:
	f = ck
	goto at
aF:
	cj = -2147483648
	goto aG
aH:
	ck = 0
	goto aI
au:
	if 11 < uint32(J+-80) {
		goto aJ
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = en
	cL = b + 736
	fT = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	gq = *(*float64)(unsafe.Add(a, uint32(cL)))
	ap = cM + base.I32_trunc_sat_f64_u(gq)
	fU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(cM+(fU-aq)+-4)))
	if fT <= ar {
		goto aK
	}
	as = -1
w:
	if as <= -1 {
		goto aL
	}
aJ:
	cS = base.I32_trunc_sat_f64_u(u)
	ae = g + cS
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cT != -1 {
		a0 = cT
		goto aM
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ep
	cU = b + 720
	ay = float64(0)
	fW = 0
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	gr = *(*float64)(unsafe.Add(a, uint32(cU)))
	at = cV + base.I32_trunc_sat_f64_u(gr)
	fX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(cV+(fX-au)+-4)))
	if av < fW {
		v = ay
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(at)))
	if -1 < cW {
		aZ = cW
		goto E
	}
	eq = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	af = base.I32_wrap_i64(eq)
	if 83 <= af {
		goto aN
	}
	ag = 1
x:
	aX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if -1 < aX {
		goto aO
	}
	if av < au {
		v = ay
		goto p
	}
	az = base.F64_floor(base.F64_div(base.F64_convert_i32_s(av-au), base.F64_convert_i32_u(ag)))
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto F
	}
	aY = base.I32_trunc_sat_f64_s(az)
aP:
	if aY < 0 {
		v = ay
		goto p
	}
	aZ = aY
E:
	v = base.F64_convert_i32_u(aZ)
p:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto G
	}
	cZ = base.I32_trunc_sat_f64_s(v)
aQ:
	a0 = cZ
aM:
	if f < a0 {
		goto aR
	}
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bT
	Fn1834(m, h, 2, b+704)
	a = m.M
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto b
av:
	if N&4398046511104 != 0 {
		cm = b + 1264
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		gl = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		aa = gl
		goto h
	}
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto h
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	B = *(*int64)(unsafe.Add(a, uint32(co+fm+56)))
	if B == 0 {
		by = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = by
		*(*int64)(unsafe.Add(a, uint32(l))) = by
		goto o
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = B
		goto o
	}
	if B&4398046511104 != 0 {
		Fn1739(m, l, B)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto o
aA:
	S = 2147483647
	goto aB
aC:
	cs = 1
	dh = base.F64_convert_i32_s(i + cs)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dh
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	dT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dT
	Fn1834(m, h, cs, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dh
	if J != 11 {
		goto aS
	}
	if -1 < i {
		T = i
		goto aT
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aU
	}
	ct = 0
aV:
	T = ct
aT:
	if 2147483646 < uint32(T) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(T)) != 0 {
		goto H
	}
	n = b + 1264
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = cu + Q
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(fr) <= uint32(T) {
		goto aW
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(T) < uint32(fs) {
		goto aX
	}
aW:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(n))) = bC
i:
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	*(*float64)(unsafe.Add(a, uint32(l0))) = gm
	goto b
aS:
	o = b + 1264
	cv = 6
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cw + h
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(fv) <= uint32(cv) {
		goto aY
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(cv) < uint32(fw) {
		goto aZ
	}
aY:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(o))) = bF
q:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto I
	}
	aO = base.I32_trunc_sat_f64_s(ab)
a0:
	if aO != 1 {
		goto a1
	}
	if -1 < i {
		U = i
		goto a2
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto a3
	}
	cz = 0
a4:
	U = cz
a2:
	if 2147483646 < uint32(U) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(U)) != 0 {
		goto J
	}
	p = b + 1264
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = cA + Q
	fy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(fy) <= uint32(U) {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(U) < uint32(fz) {
		goto a6
	}
a5:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(p))) = bH
j:
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	*(*float64)(unsafe.Add(a, uint32(l0))) = gn
	goto b
aU:
	ct = -1
	goto aV
H:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bE
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	dW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dW
	Fn789(m, b+1264, b+288, b+272)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto i
aX:
	ft = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cu+ft+T<<3)))
	if C == 0 {
		bD = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bD
		goto i
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = C
		goto i
	}
	if C&4398046511104 != 0 {
		Fn1739(m, n, C)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto i
aZ:
	fx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cw+fx+48)))
	if D == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bG
		*(*int64)(unsafe.Add(a, uint32(o))) = bG
		goto q
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto q
	}
	if D&4398046511104 != 0 {
		Fn1739(m, o, D)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
I:
	if base.F64_lt(ab, float64(0)) != 0 {
		goto a7
	}
	cx = 2147483647
a8:
	if base.F64_ne(ab, ab) != 0 {
		goto a9
	}
	cy = cx
ba:
	aO = cy
	goto a0
a7:
	cx = -2147483648
	goto a8
a9:
	cy = 0
	goto ba
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(aQ)
	if aO != 2 {
		goto bb
	}
	if -1 < i {
		V = i
		goto bc
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bd
	}
	cB = 0
be:
	V = cB
bc:
	if 2147483646 < uint32(V) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(V)) != 0 {
		goto K
	}
	q = b + 1264
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cC + aQ
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(fC) <= uint32(V) {
		goto bf
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(V) < uint32(fD) {
		goto bg
	}
bf:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(q))) = bK
k:
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	*(*float64)(unsafe.Add(a, uint32(l0))) = gp
	goto b
a3:
	cz = -1
	goto a4
J:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d0
	Fn789(m, b+1264, b+320, b+304)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto j
a6:
	fA = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cA+fA+U<<3)))
	if E == 0 {
		bI = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bI
		*(*int64)(unsafe.Add(a, uint32(p))) = bI
		goto j
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto j
	}
	if E&4398046511104 != 0 {
		Fn1739(m, p, E)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
bb:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[22]))))
	aS = cD * 12
	an = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	fG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	if uint32(fG) <= uint32(an) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23]))) = an + cE
	fH = *(*int32)(unsafe.Add(a, _consts[25]))
	fI = 72
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(an)>>4)))) = uint8(fI)
	W = an
bi:
	fK = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = cF + W
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 4
	cG = W + 16
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	base.MemoryFill(m, cF+cG, int32(0), int32(32))
	if -1 < i {
		X = i
		goto bj
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bk
	}
	cH = 0
bl:
	X = cH
bj:
	if 2147483646 < uint32(X) {
		goto L
	}
	if base.F64_ne(c, base.F64_convert_i32_u(X)) != 0 {
		goto L
	}
	r = b + 1168
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cI + Q
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(fL) <= uint32(X) {
		goto bm
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(X) < uint32(fM) {
		goto bn
	}
bm:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(r))) = bN
l:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ea
	Fn1834(m, W, 0, b+416)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ec
	if -1 < i {
		Y = i
		goto bo
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bp
	}
	cJ = 0
bq:
	Y = cJ
bo:
	if 2147483646 < uint32(Y) {
		goto M
	}
	if base.F64_ne(c, base.F64_convert_i32_u(Y)) != 0 {
		goto M
	}
	s = b + 1264
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = cK + aQ
	fP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(fP) <= uint32(Y) {
		goto br
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(Y) < uint32(fQ) {
		goto bs
	}
br:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(s))) = bQ
r:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ee
bt:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = el
	Fn1834(m, W, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	goto b
bd:
	cB = -1
	goto be
K:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	Fn789(m, b+1264, b+352, b+336)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto k
bg:
	fE = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cC+fE+V<<3)))
	if F == 0 {
		bL = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
		*(*int64)(unsafe.Add(a, uint32(q))) = bL
		goto k
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = F
		goto k
	}
	if F&4398046511104 != 0 {
		Fn1739(m, q, F)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto k
bh:
	fJ = Fn1760(m, cE, 72)
	a = m.M
	W = fJ
	goto bi
bk:
	cH = -1
	goto bl
L:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	Fn789(m, b+1168, b+448, b+432)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto l
bn:
	fN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cI+fN+X<<3)))
	if G == 0 {
		bO = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = bO
		*(*int64)(unsafe.Add(a, uint32(r))) = bO
		goto l
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = G
		goto l
	}
	if G&4398046511104 != 0 {
		Fn1739(m, r, G)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto l
bp:
	cJ = -1
	goto bq
M:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	eh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eh
	Fn789(m, b+1264, b+400, b+384)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ej
	goto bt
bs:
	fR = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cK+fR+Y<<3)))
	if H == 0 {
		bR = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = bR
		*(*int64)(unsafe.Add(a, uint32(s))) = bR
		goto r
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = H
		goto r
	}
	if H&4398046511104 != 0 {
		Fn1739(m, s, H)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*float64)(unsafe.Add(a, uint32(l0))) = dk
	goto b
O:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	b2 = eH
	dk = gt
	goto N
s:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(f)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eG
	Fn584(m, b+1264, b+576, b+560)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto O
aL:
	Fn1758(m, 42, 4408)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if -1 < cN {
		aW = cN
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if 83 <= ac {
		goto bu
	}
	ad = 1
z:
	cQ = -1
	aV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cQ < aV {
		goto bv
	}
	if ar < aq {
		aW = cQ
		goto y
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ar-aq), base.F64_convert_i32_u(ad)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto P
	}
	as = base.I32_trunc_sat_f64_s(ax)
	goto w
y:
	as = aW
	goto w
bu:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto z
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto z
	}
	if ac == 90 {
		goto bw
	}
	cO = 8
bx:
	if ac == 89 {
		goto by
	}
	cP = cO
bz:
	ad = cP
	goto z
bw:
	cO = 4
	goto bx
by:
	cP = 2
	goto bz
bv:
	if ar < aV*ad+aq {
		goto bA
	}
	cR = aV
bB:
	aW = cR
	goto y
P:
	fV = Fn1747(m, ax)
	a = m.M
	as = fV
	goto w
bA:
	cR = -1
	goto bB
aN:
	if !(85 <= uint32(af)) {
		ag = 2
		goto x
	}
	if !(87 <= uint32(af)) {
		ag = 4
		goto x
	}
	if af == 90 {
		goto bC
	}
	cX = 8
bD:
	if af == 89 {
		goto bE
	}
	cY = cX
bF:
	ag = cY
	goto x
bC:
	cX = 4
	goto bD
bE:
	cY = 2
	goto bF
F:
	fY = Fn1747(m, az)
	a = m.M
	aY = fY
	goto aP
aO:
	if aX*ag+au <= av {
		aZ = aX
		goto E
	}
	v = ay
	goto p
G:
	fZ = Fn1747(m, v)
	a = m.M
	cZ = fZ
	goto aQ
aR:
	c0 = 1
	c1 = f + c0
	di = base.F64_convert_i32_s(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = di
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	er = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = er
	Fn1834(m, h, c0, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = di
	if J != 67 {
		goto Q
	}
	if a0 <= c1 {
		goto Q
	}
	c2 = ae + f<<1
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+4)))
	if c3&64512 != 55296 {
		goto s
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+6)))
	if c4&-1024&65535 != 56320 {
		goto s
	}
	dj = base.F64_convert_i32_s(f + 2)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dj
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	es = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = es
	c5 = 1
	Fn1834(m, h, c5, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dj
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	c7 = 67
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<(uint(c5)%32))+uint32(_consts[22]))))
	a1 = c6 * 12
	aw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[23])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[24])))
	if uint32(f0) <= uint32(aw) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[23]))) = aw + c8
	f1 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(aw)>>4)))) = uint8(c7)
	a2 = aw
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	a3 = g + a2
	*(*uint16)(unsafe.Add(a, uint32(a3)+6)) = uint16(c4)
	*(*uint16)(unsafe.Add(a, uint32(a3)+4)) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(a3))) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a2)
	goto b
Q:
	switch J + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto bI
	case 5:
		goto bJ
	default:
	}
	if J == 195 {
		goto s
	}
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(f)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	eD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eD
	Fn789(m, b+1264, b+608, b+592)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto O
bG:
	f2 = Fn1760(m, c8, c7)
	a = m.M
	a2 = f2
	goto bH
bJ:
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(f3) <= uint32(f) {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(f4) <= uint32(f) {
		goto R
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	et = *(*int64)(unsafe.Add(a, uint32(g+f5+f<<3)))
	if et != 0 {
		goto bK
	}
R:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(f)
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bW
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	ew = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ew
	Fn789(m, l0, b+640, b+624)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto b
bK:
	bh = base.F64_convert_i32_s(f)
	if -1 < f {
		Z = f
		goto bL
	}
	if base.F64_gt(bh, float64(0)) != 0 {
		goto bM
	}
	c9 = 0
bN:
	Z = c9
bL:
	if 2147483646 < uint32(Z) {
		goto S
	}
	if base.F64_ne(bh, base.F64_convert_i32_u(Z)) != 0 {
		goto S
	}
	t = b + 1168
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = da + cS
	f7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(f7) <= uint32(Z) {
		goto bO
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(Z) < uint32(f8) {
		goto bP
	}
bO:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(t))) = bX
m:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	b2 = eA
	dk = gs
	goto N
bM:
	c9 = -1
	goto bN
S:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bh
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bZ
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	ez = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ez
	Fn789(m, b+1168, b+672, b+656)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto m
bP:
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	I = *(*int64)(unsafe.Add(a, uint32(da+f9+Z<<3)))
	if I == 0 {
		bY = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = bY
		*(*int64)(unsafe.Add(a, uint32(t))) = bY
		goto m
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = I
		goto m
	}
	if I&4398046511104 != 0 {
		Fn1739(m, t, I)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto m
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ay, E, bi, bj, eK, eL, F, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, bk, eX, eY, S, eZ, e0, e1, bl, bm, p, bn, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bo, bp, fe, ff, bq, fg int64
	var fh, az, fi, br, bs, bt, fj, fk, bu, bv, fl, fm, bw, fn, fo, bx int64
	var by, bz, fp, fq, fr, fs, ft, fu, fv, fw, bA, bB, bC, fx, fy, fz int64
	var bD, bE, bF, bG, fA, fB, bH, bI, bJ, fC, fD, fE, bK, bL, bM, bN int64
	var fF, fG, fH, fI, n, fJ, bO, fK, fL, fM, fN, bP, bQ, fO, fP, bR int64
	var fQ, fR, fS, bS, bT, q, bU, fT, fU, bV, fV, fW, fX, bW, bX, fY int64
	var fZ, f0, f1, bY, bZ, b0, b1, f2, f3, b2, b3, b4, b5, f4, f5, b6 int64
	var b7, b8, b9, f6, f7, f8, f9, ca, ga, gb, aA, gc, gd, ge, gf, gg int64
	var aB, gh, gi, gj, G, cb, gk, gl, T, cc, cd, gm, gn, gp, ce, cf int64
	var cg, gq, gr, gs, ch, ci, cj, gt, gu, gv, ck, cl, cm, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, cn, co, gF, gG, gH, gI, cp, cq, cr, cs int64
	var gJ, gK, ct, cu, cv, cw, gL, gM, cx, cy, cz, cA, gN, gO, gP, gQ int64
	var gR, b, r, gS, cB, gT, e, gU, gV, gW, gX, aC, U, gY, V, W int32
	var cC, cD, cE, H, aD, cF, cG, aE, aF, cH, cI, cJ, cK, cL, cM, aG int32
	var X, gZ, g0, g1, Y, aH, cN, cO, cP, cQ, cR, v, k, cS, aI, g2 int32
	var g3, g4, g5, g6, Z, g7, g8, g9, ha, hb, hc, aJ, cT, aK, hd, he int32
	var hf, hg, hh, f, hi, hj, cU, cV, aL, cW, w, aa, aM, cX, cY, cZ int32
	var c0, aN, c1, I, aO, c2, c3, c4, c5, ab, aP, J, c6, c7, c8, aQ int32
	var aR, c9, da, db, dc, dd, de, df, dg, aS, ac, hk, hl, hm, ad, aT int32
	var dh, di, dj, hn, ho, hp, hq, hr, aU, ae, dk, dl, hs, dm, af, aV int32
	var ht, dn, aW, do, dp, K, dq, dr, s, ds, g, x, ag, hu, aX, L int32
	var dt, du, dv, dw, ah, dx, hv, hw, dy, dz, N, aY, hx, dA, hy, dB int32
	var dC, hz, dD, ai, hA, aZ, a0, aj, dE, dF, hB, ak, a1, al, hC, dG int32
	var O, dH, dI, hD, dJ, dK, hE, dL, a2, hF, hG, dM, a3, dN, dO, P int32
	var dP, hH, hI, a4, a5, a6, hJ, dQ, hK, y, hL, dR, dS, dT, hM, hN int32
	var hO, am, a7, hP, hQ, dU, dV, dW, dX, dY, dZ, an, hR, a8, a9, hS int32
	var d0, d1, hT, ao, d2, hU, d3, d4, hV, d5, d, d6, d7, ba, ap, z int32
	var hW, hX, hY, d8, d9, ea, bb, aq, hZ, h0, h1, ar, bc, eb, ec, ed int32
	var ee, A, h2, h3, h4, ef, h5, h6, h7, h8, h9, ia, h, ib, eg, bd int32
	var eh, ic, ei, i, as, ej, ek, el, be, at, id, ie, ig, au, bf, em int32
	var en, eo, ep, ih, ii, eq, er, ij, es, ik, il, et, eu, im, ev, ew int32
	var in, ex, ey, ez, io, ip, iq, eA, ir, is, it, iu, iv, iw int32
	var ix, av, iy, aw, l, iz, t, ax, B, j, C, eB, eC, eD, eE, eF float64
	var iA, Q, iB, eG, eH, o, iC, R, D, u, bg, iD, eI, iE, eJ, iF float64
	var iG, bh float64
	_, _ = hb, ia
	c = 0
	gR = m.G0
	b = gR - 2032
	m.G0 = b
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
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == c {
		goto p
	}
	ix = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(ix)
	if ay != 7 {
		goto M
	}
	if r == 0 {
		goto p
	}
M:
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(E) != 7 {
		aw = av
		F = E
		goto q
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		aw = av
		F = E
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = E
	bi = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bj
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eK
	Fn795(m, b+1984, b+1408, b+1392)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aw = iy
	F = eL
q:
	cB = base.I32_wrap_i64(F)
	if cB != 5 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aw
r:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eR
	e = base.I32_wrap_i64(ay)
	if e != 33 {
		goto O
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	Fn533(m, l0, b+16, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
c:
	m.G0 = b + 2032
	return
l:
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cn
	co = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = co
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gI
	Fn810(m, b+2016, b+208, b+192, b+176, 344506837)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	cp = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	Fn810(m, b+2016, b+160, b+144, b+128, 1217607948)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	ct = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cu
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cv
	cw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gM
	Fn810(m, b+2016, b+112, b+96, b+80, -2091850227)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cx = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cy
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cz
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	Fn810(m, b+2016, b+64, b+48, b+32, 378559351)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto c
s:
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gE
	Fn584(m, b+1904, b+304, b+288)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto l
t:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ba = base.I32_trunc_sat_f64_s(u)
P:
	if ba != 0 {
		goto Q
	}
	if f == -1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ap + base.I32_trunc_sat_f64_u(Q)
	hW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(hW) <= uint32(f) {
		goto v
	}
	hX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(hX) <= uint32(f) {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = *(*int64)(unsafe.Add(a, uint32(ap+hY+f<<3)))
	if fS != 0 {
		goto S
	}
v:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
m:
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	ds = base.I32_trunc_sat_f64_u(eH)
	if ds == 0 {
		d = cU
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = g + ds
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if ag != 0 {
		goto T
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = eH
	hu = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = hu * 20
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = aX + L
	if base.I32_wrap_i64(n) != 5 {
		goto U
	}
	if aX < 1 {
		goto g
	}
	du = base.I32_trunc_sat_f64_u(o)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto V
	}
	dw = dv
W:
	ah = L
X:
	dx = g + ah
	hv = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if hv != dw {
		goto Y
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dx+18))))
	if hw&255 == 5 {
		y = ah
		goto d
	}
Y:
	dy = ah + 20
	if dy < dt {
		ah = dy
		goto X
	}
g:
	d = 0
b:
	u = base.F64_convert_i32_s(d)
	goto t
h:
	dq = (int32(uint32(K)>>15) ^ K) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	s = int32(uint32(dr)>>16) ^ dr
	goto m
Z:
	aU = w + aM
	if aM < 4 {
		af = w
		aV = 374761393
		goto aa
	}
	ae = w
	dk = 374761393
ab:
	dl = ae + 4
	hs = *(*int32)(unsafe.Add(a, uint32(aa+4+ae)))
	dm = base.I32_rotl(hs*-1028477379+dk, int32(17)) * 668265263
	if ae+8 <= aU {
		ae = dl
		dk = dm
		goto ab
	}
	af = dl
	aV = dm
aa:
	if aU == af {
		aW = aV
		goto ac
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aa+af)+4))
	dn = -1
	aW = base.I32_rotl(ht&int32(int64(dn<<(uint((aU-af)<<3)%32))^int64(dn))*-1028477379+aV, int32(17)) * 668265263
ac:
	do = (int32(uint32(aW)>>15) ^ aW) * -2048144777
	dp = (int32(uint32(do)>>13) ^ do) * -1028477379
	s = int32(uint32(dp)>>16) ^ dp
	goto m
p:
	Fn1758(m, 42, 6192)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aw
	if cB&-129 == 67 {
		eM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
		*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
		*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eN
		goto r
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eP
	Fn694(m, b+2000, b+1376)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto r
O:
	if 11 < uint32(e+-80) {
		goto ad
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if eW&4294967167 == 67 {
		goto ae
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bk
af:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = S
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eZ
	if base.I32_wrap_i64(S) != 1 {
		goto ag
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = S
	if S == 1 {
		t = l
		goto ah
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e1
	Fn489(m, b+2016, b+320)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	t = iz
ah:
	if base.F64_gt(t, float64(0)) == 0 {
		goto w
	}
	if base.F64_le(t, float64(2.147483647e+09)) == 0 {
		goto w
	}
	if base.F64_eq(t, base.F64_trunc(t)) != 0 {
		goto ai
	}
w:
	if base.F64_ne(base.F64_sub(t, base.F64_trunc(t)), float64(0)) != 0 {
		goto x
	}
ai:
	ax = float64(0)
	gX = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aC + r
	gY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aC+(gY-V)+-4)))
	if W < gX {
		j = ax
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if -1 < cC {
		aF = cC
		goto y
	}
	if 83 <= uint32(e) {
		goto aj
	}
	H = 1
n:
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if -1 < aD {
		goto ak
	}
	if W < V {
		j = ax
		goto i
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(W-V), base.F64_convert_i32_u(H)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aE = base.I32_trunc_sat_f64_s(B)
al:
	if aE < 0 {
		j = ax
		goto i
	}
	aF = aE
y:
	j = base.F64_convert_i32_u(aF)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
am:
	if base.F64_ge(l, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(l, base.F64_convert_i32_s(cJ)) != 0 {
		goto an
	}
x:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto c
B:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	df = 7
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[22]))))
	aS = de * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[24])))
	if uint32(hk) <= uint32(ac) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23]))) = ac + dg
	hl = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(ac)>>4)))) = uint8(df)
	ad = ac
ap:
	aT = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = 281474976841728
	dh = ad + 16
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto aq
	}
	dj = di
ar:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ad)
	bA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bA
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fz
	Fn810(m, b+2016, b+1168, b+1152, b+1136, 344506837)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	bD = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bG
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fB
	Fn810(m, b+2016, b+1120, b+1104, b+1088, 1217607948)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if bz != 1 {
		goto as
	}
	eG = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eG
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bH
	bI = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fE
	Fn810(m, b+2016, b+1072, b+1056, b+1040, -2091850227)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bK = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bM
	bN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bN
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fG
	Fn810(m, b+2016, b+1024, b+1008, b+992, 378559351)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto c
e:
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fq
	Fn797(m, b+2016, b+976)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fs
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hj != 7 {
		u = float64(0)
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fw
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if cV == 5 {
		s = cU
		goto m
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aL = base.I32_trunc_sat_f64_u(iB)
	cW = 2147483647
	if uint32(aL) < uint32(cW) {
		goto au
	}
	w = cW
av:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(aa+aL)))
	if cV != 67 {
		goto Z
	}
	cX = 1
	cY = aM << (uint(cX) % 32)
	if cX <= cY {
		goto aw
	}
	K = 374761393
	goto h
C:
	if e == 36 {
		goto D
	}
	if e == 195 {
		goto D
	}
	if e != 67 {
		goto ax
	}
D:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ+r)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	aK = Fn609(m, b+1280)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if aK == -1 {
		goto ay
	}
	if aK < cT {
		goto az
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = br
j:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1864)))
	if bz != 0 {
		goto B
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(iA) != 0 {
		goto B
	}
ax:
	Q = eD
	f = -1
	goto e
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	eC = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eC
	eD = eC
	goto C
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	C = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = C
	if e != 72 {
		eD = C
		goto C
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fd
	Z = Fn609(m, b+1360)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if base.I32_wrap_i64(bo) != 195 {
		Q = C
		f = Z
		goto e
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eB
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+base.I32_trunc_sat_f64_u(eB))))
	if g9 != 6 {
		Q = C
		f = Z
		goto e
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bp
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ff
	bq = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bp
	ha = Fn1850(m, b+1344, b+1328)
	a = m.M
	if ha == 0 {
		Q = C
		f = Z
		goto e
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fh
	hb = Fn1039(m, b+1312)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Q = C
	f = Z
	goto e
ae:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eY
	Fn1071(m, b+2016, b+1296)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto af
an:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cL = 7
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[22]))))
	aG = cK * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	if uint32(gZ) <= uint32(X) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23]))) = X + cM
	g0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(g0+int32(uint32(X)>>4)))) = uint8(cL)
	Y = X
aB:
	aH = aC + Y
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 281474976841728
	cN = Y + 16
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto aC
	}
	cP = cO
aD:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(Y)
	cQ = e & 255
	switch cQ + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	if cQ == 195 {
		goto s
	}
aE:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
	Fn789(m, b+1904, b+240, b+224)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto l
aj:
	if !(85 <= uint32(e)) {
		H = 2
		goto n
	}
	if !(87 <= uint32(e)) {
		H = 4
		goto n
	}
	if e == 90 {
		goto aG
	}
	cD = 8
aH:
	if e == 89 {
		goto aI
	}
	cE = cD
aJ:
	H = cE
	goto n
aG:
	cD = 4
	goto aH
aI:
	cE = 2
	goto aJ
z:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aK
	}
	cF = 2147483647
aL:
	if base.F64_ne(B, B) != 0 {
		goto aM
	}
	cG = cF
aN:
	aE = cG
	goto al
ak:
	if aD*H+V <= W {
		aF = aD
		goto y
	}
	j = ax
	goto i
aK:
	cF = -2147483648
	goto aL
aM:
	cG = 0
	goto aN
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aO
	}
	cH = 2147483647
aP:
	if base.F64_ne(j, j) != 0 {
		goto aQ
	}
	cI = cH
aR:
	cJ = cI
	goto am
aO:
	cH = -2147483648
	goto aP
aQ:
	cI = 0
	goto aR
aA:
	g1 = Fn1760(m, cM, cL)
	a = m.M
	Y = g1
	goto aB
aC:
	cP = cN
	goto aD
aF:
	if base.F64_gt(l, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto E
	}
	v = base.I32_trunc_sat_f64_u(l)
aS:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(l, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	k = b + 1888
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = cS + r
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(g2) <= uint32(v) {
		goto aT
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(v) < uint32(g3) {
		goto aU
	}
aT:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
f:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	goto l
E:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aV
	}
	cR = 0
aW:
	v = cR
	goto aS
aV:
	cR = -1
	goto aW
F:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn789(m, b+1888, b+272, b+256)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto f
aU:
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	p = *(*int64)(unsafe.Add(a, uint32(cS+g4+v<<3)))
	if p == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bn
		*(*int64)(unsafe.Add(a, uint32(k))) = bn
		goto f
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = p
		goto f
	}
	if p&4398046511104 != 0 {
		Fn1739(m, k, p)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
ay:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eE
	hg = *(*int32)(unsafe.Add(a, uint32(aJ+base.I32_trunc_sat_f64_u(eE))))
	if hg != 6 {
		goto o
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bw
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fo
	bx = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bw
	hh = Fn1850(m, b+1200, b+1184)
	a = m.M
	if hh == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_s(cT)
	goto j
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(r)
	eF = base.F64_convert_i32_s(aK)
	if e != 195 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bt
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bt
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fk
	Fn584(m, b+1856, b+1232, b+1216)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto j
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = eF
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bv
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bv
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fm
	Fn584(m, b+1856, b+1264, b+1248)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto j
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = by
	goto j
au:
	w = aL
	goto av
aw:
	cZ = cY + w
	c0 = 0
	aN = c0
	c1 = c0
	I = w + 2
	aO = 374761393
aY:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+I+2))))
	c3 = int32(int64(c2&255<<(uint(aN)%32)) | int64(c1))
	c4 = aN + 8
	if c4 != 32 {
		ab = c4
		aP = c3
		J = aO
		goto aZ
	}
	c5 = 0
	ab = c5
	aP = c5
	J = base.I32_rotl(c3*-1028477379+aO, int32(17)) * 668265263
aZ:
	c6 = int32(uint32(c2) >> 8)
	if c6 == 0 {
		aQ = ab
		aR = aP
		goto a0
	}
	c7 = int32(int64(c6<<(uint(ab)%32)) | int64(aP))
	c8 = ab + 8
	if c8 == 32 {
		goto a1
	}
	aQ = c8
	aR = c7
a0:
	if cZ <= I {
		goto a2
	}
	db = aQ
	dc = aR
	dd = J
a3:
	aN = db
	c1 = dc
	I = I + 2
	aO = dd
	goto aY
a2:
	if aQ == 0 {
		K = J
		goto h
	}
	K = base.I32_rotl(aR*-1028477379+J, int32(17)) * 668265263
	goto h
a1:
	c9 = base.I32_rotl(c7*-1028477379+J, int32(17)) * 668265263
	da = 0
	if I < cZ {
		db = da
		dc = da
		dd = c9
		goto a3
	}
	K = c9
	goto h
ao:
	hm = Fn1760(m, dg, df)
	a = m.M
	ad = hm
	goto ap
aq:
	dj = dh
	goto ar
as:
	eG = float64(1)
	goto at
T:
	if base.I32_wrap_i64(n) != 5 {
		goto a4
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if dT != 0 {
		goto a5
	}
	d = 0
	goto b
d:
	if y != 0 {
		goto a6
	}
	d = 0
	goto b
U:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dz&8 != 0 {
		goto a7
	}
	if aX < 1 {
		goto g
	}
	N = L
a8:
	aY = g + N
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hx != s {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if dA == base.I32_trunc_sat_f64_u(o) {
		y = N
		goto d
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	hy = Fn1850(m, b+880, b+864)
	a = m.M
	if hy != 0 {
		y = N
		goto d
	}
a9:
	dB = N + 20
	if dB < dt {
		N = dB
		goto a8
	}
	goto g
V:
	dw = du
	goto W
a7:
	if dz&32 == 0 {
		goto ba
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fN
	dC = b + 2016
	hz = 0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	iC = *(*float64)(unsafe.Add(a, uint32(b+928)))
	ai = dD + base.I32_trunc_sat_f64_u(iC)
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aZ = dD + hA
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+19)))
	aj = a0 & 31
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = int32(1) << (uint(a0) % 32)
	if dF < 16 {
		ak = hz
		goto G
	}
	if 15 < uint32(aj) {
		goto bb
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(aj) % 32))
bc:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ak = base.I32_trunc_sat_f64_s(R)
G:
	a1 = int32(int64(aZ) + int64(int32(20)<<(uint(a0)%32)))
	if ak == 0 {
		goto bd
	}
	base.MemoryFill(m, a1, int32(0), ak)
bd:
	if dE < 1 {
		goto be
	}
	al = 0
bf:
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+al*20)))
	dG = hC
bg:
	O = dG & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if dF < 32769 {
		goto bh
	}
	dH = 2
	dI = a1 + int32(uint32(O)>>(uint(dH)%32))*20 + O<<(uint(dH)%32)&12
	hD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hD != 0 {
		goto I
	}
	dJ = al + 1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	a2 = dJ
bi:
	if a2 != dE {
		al = a2
		goto bf
	}
be:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(dC))) = bP
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = bP
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	hG = hF & 223
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(hG)
ba:
	dM = g + L
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+19)))
	dN = int32(int64(dM) + int64(int32(20)<<(uint(a3)%32)))
	dO = s
bj:
	P = dO & int32(int64(int32(2)<<(uint(a3)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a3)%32) < 32769 {
		goto bk
	}
	dP = 2
	hH = *(*int32)(unsafe.Add(a, uint32(dN+int32(uint32(P)>>(uint(dP)%32))*20+P<<(uint(dP)%32)&12)))
	a4 = hH
bl:
	if a4 == 0 {
		goto g
	}
	a5 = L + -20 + a4*20
	a6 = g + a5
	hJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hJ != s {
		goto bm
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if dQ == base.I32_trunc_sat_f64_u(o) {
		y = a5
		goto d
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(dQ)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	hK = Fn1850(m, b+912, b+896)
	a = m.M
	if hK != 0 {
		y = a5
		goto d
	}
bm:
	dO = P + 1
	goto bj
H:
	hB = Fn1747(m, R)
	a = m.M
	ak = hB
	goto G
bb:
	R = base.F64_convert_i32_s(int32(10) << (uint(aj) % 32))
	goto bc
bn:
	dL = al + 1
	*(*uint16)(unsafe.Add(a, uint32(dK))) = uint16(dL)
	a2 = dL
	goto bi
I:
	dG = O + 1
	goto bg
bh:
	dK = a1 + O>>3*20 + O<<1&14
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if hE == 0 {
		goto bn
	}
	goto I
bk:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(dN+P>>3*20+P<<1&14))))
	a4 = hI
	goto bl
a6:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-hL), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto bo
	}
	if base.F64_lt(D, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(D)
		goto b
	}
bo:
	if base.F64_lt(D, float64(0)) != 0 {
		goto bp
	}
	dR = 2147483647
bq:
	if base.F64_ne(D, D) != 0 {
		goto br
	}
	dS = dR
bs:
	d = dS
	goto b
bp:
	dR = -2147483648
	goto bq
br:
	dS = 0
	goto bs
bt:
	d = a7 + 1
	goto b
a4:
	if ag != 1 {
		goto bu
	}
	d = 0
	goto b
a5:
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[50]))
	hO = *(*int32)(unsafe.Add(a, uint32(g+hN+ag*24)+8))
	am = hO + g + 17
	a7 = hM
bv:
	hP = *(*int32)(unsafe.Add(a, uint32(am+-5)))
	if hP != base.I32_trunc_sat_f64_u(o) {
		goto bw
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if hQ&255 == 5 {
		goto bt
	}
bw:
	dU = a7 + 1
	if dT != dU {
		am = am + 12
		a7 = dU
		goto bv
	}
	d = 0
	goto b
bu:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	dX = ag * 24
	dY = dW + dX
	dZ = g + dY
	an = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(an) {
		goto bx
	}
	if an == 0 {
		d = dV
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	a8 = g + hR + 8
	a9 = 0
by:
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hS == s {
		goto bz
	}
	d0 = a9 + 1
	if an != d0 {
		a8 = a8 + 12
		a9 = d0
		goto by
	}
	d = 0
	goto b
J:
	hU = *(*int32)(unsafe.Add(a, uint32(g+d2+dX)+8))
	d3 = g + hU + ao*12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 != base.I32_trunc_sat_f64_u(o) {
		goto bA
	}
	d = ao
	goto b
bz:
	ao = a9 + 1
	d2 = dW
	goto J
bx:
	d1 = Fn942(m, dY, an, s)
	a = m.M
	if d1 == 0 {
		d = dV
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, _consts[50]))
	ao = d1
	d2 = hT
	goto J
bA:
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(d4)
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fR
	hV = Fn1850(m, b+960, b+944)
	a = m.M
	if hV != 0 {
		goto bB
	}
	d5 = 0
bC:
	d = d5
	goto b
bB:
	d5 = ao
	goto bC
u:
	if base.F64_lt(u, float64(0)) != 0 {
		goto bD
	}
	d6 = 2147483647
bE:
	if base.F64_ne(u, u) != 0 {
		goto bF
	}
	d7 = d6
bG:
	ba = d7
	goto P
bD:
	d6 = -2147483648
	goto bE
bF:
	d7 = 0
	goto bG
Q:
	ia = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ib = *(*int32)(unsafe.Add(a, _consts[50]))
	iD = *(*float64)(unsafe.Add(a, uint32(l1)))
	eg = h + base.I32_trunc_sat_f64_u(iD)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+6)))
	if bd != 0 {
		goto bH
	}
	eh = eg + 12
bI:
	ic = *(*int32)(unsafe.Add(a, uint32(eh)))
	if bd != 0 {
		goto bJ
	}
	ei = 20
bK:
	i = ba + -1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+ic+ei*i+16))))
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	ek = 7
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<1)+uint32(_consts[22]))))
	be = ej * 12
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[23])))
	id = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	if uint32(id) <= uint32(at) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[23]))) = at + el
	ie = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(at)>>4)))) = uint8(ek)
	au = at
bM:
	bf = h + au
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 281474976841728
	em = au + 16
	en = 2147483647
	if uint32(em) < uint32(en) {
		goto bN
	}
	eo = en
bO:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eo
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(au)
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gb
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if as&1 == 0 {
		goto bP
	}
	ep = h + base.I32_trunc_sat_f64_u(eI)
	ih = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(ep)+6)))
	if ii != 0 {
		goto bQ
	}
	eq = i*20 + 8
bR:
	er = *(*int32)(unsafe.Add(a, uint32(h+eq+ih)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(er)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 195
	if er != 0 {
		goto bS
	}
	aA = 0
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aA
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ge
	Fn810(m, b+2016, b+848, b+832, b+816, -1892672149)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gg
	iE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	es = h + base.I32_trunc_sat_f64_u(iE)
	ik = *(*int32)(unsafe.Add(a, uint32(es)+12))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(es)+6)))
	if il != 0 {
		goto bU
	}
	et = i*20 + 8
bV:
	eu = *(*int32)(unsafe.Add(a, uint32(h+et+ik)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	if eu != 0 {
		goto bW
	}
	aB = 0
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aB
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gj
	Fn810(m, b+2016, b+800, b+784, b+768, 1512546099)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>2) & 1)
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ch
	ci = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cj
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gv
	Fn810(m, b+2016, b+640, b+624, b+608, -2091850227)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eA = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>(uint(eA)%32)) & eA)
	ck = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ck
	cl = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gy
	Fn810(m, b+2016, b+592, b+576, b+560, 378559351)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto c
R:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto c
S:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	d9 = 7
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[22]))))
	bb = d8 * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	if uint32(hZ) <= uint32(aq) {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23]))) = aq + ea
	h0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(aq)>>4)))) = uint8(d9)
	ar = aq
b0:
	bc = ap + ar
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = 281474976841728
	eb = ar + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto b1
	}
	ed = ec
b2:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(ar)
	bg = base.F64_convert_i32_s(f)
	if -1 < f {
		A = f
		goto b3
	}
	if base.F64_gt(bg, float64(0)) != 0 {
		goto b4
	}
	ee = 0
b5:
	A = ee
b3:
	if 2147483646 < uint32(A) {
		goto K
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(A)) != 0 {
		goto K
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(h2) <= uint32(A) {
		goto b6
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(A) < uint32(h3) {
		goto b7
	}
b6:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bT
k:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fU
b8:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bW
	bX = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f1
	Fn810(m, b+2016, b+512, b+496, b+480, 344506837)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bY = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b0
	b1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f3
	Fn810(m, b+2016, b+464, b+448, b+432, 1217607948)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	b2 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b3
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b4
	b5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f5
	Fn810(m, b+2016, b+416, b+400, b+384, -2091850227)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	b6 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b7
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b8
	b9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f7
	Fn810(m, b+2016, b+368, b+352, b+336, 378559351)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto c
bZ:
	h1 = Fn1760(m, ea, d9)
	a = m.M
	ar = h1
	goto b0
b1:
	ed = eb
	goto b2
b4:
	ee = -1
	goto b5
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bg
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bV
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fX
	Fn789(m, b+1920, b+544, b+528)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto b8
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ap+h4+A<<3)))
	if q == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bU
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bU
		goto k
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2016)) = q
		goto k
	}
	if q&4398046511104 != 0 {
		ef = b + 2016
		*(*int64)(unsafe.Add(a, uint32(ef)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ef))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto k
bH:
	eh = h + ib + bd*24 + 8
	goto bI
bJ:
	ei = 12
	goto bK
bL:
	ig = Fn1760(m, el, ek)
	a = m.M
	au = ig
	goto bM
bN:
	eo = em
	goto bO
bP:
	ev = h + base.I32_trunc_sat_f64_u(eI)
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+6)))
	if in != 0 {
		goto b9
	}
	ex = h + ew + i*20
	eJ = *(*float64)(unsafe.Add(a, uint32(ex)+8))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(ex)+17)))
	if G != 58 {
		bh = eJ
		T = G
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = G
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	Fn1847(m, b+2016, b+752)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bh = iF
	T = gk
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	cc = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cd
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gp
	Fn810(m, b+2016, b+736, b+720, b+704, 344506837)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(int32(uint32(as)>>3) & 1)
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ce
	cf = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gs
	Fn810(m, b+2016, b+688, b+672, b+656, 1217607948)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto bY
bQ:
	eq = i<<3 + i&-8 + 8
	goto bR
bS:
	aA = 6
	goto bT
bU:
	et = i<<3 + i&-8 + 8
	goto bV
bW:
	aB = 6
	goto bX
b9:
	ey = h + ew
	ez = i << 3
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(ey+i+ez&-64))))
	iG = *(*float64)(unsafe.Add(a, uint32(ey+ez+i&-8+8)))
	bh = iG
	T = gl
	goto L
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn800(m, b+1104, b+48, b+32, b+16, b)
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
	Fn1758(m, 42, 4656)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn1758(m, 42, 4816)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn1758(m, 42, 4776)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1758(m, 42, 4736)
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn799(m, b+1088, b+512)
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
	Fn800(m, b+1104, b+480, b+464, b+448, b+432)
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
	Fn797(m, b+1104, b+768)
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
	Fn1758(m, 42, 46560)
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
	Fn794(m, l0, b+752, b+736, b+720)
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
	hO = *(*int32)(unsafe.Add(a, _consts[50]))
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
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	if cN == hS {
		goto h
	}
	cO = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cN) {
		goto aG
	}
	hT = *(*int32)(unsafe.Add(a, _consts[4]))
	cP = int32(uint32(f) >> 5)
	cQ = hT + cP&134217472 + cP&224
	e9 = *(*int64)(unsafe.Add(a, uint32(cQ)))
	fa = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if e9&(int64(1)<<(uint(base.I64_extend_i32_u(cO))%64))&(fa^-1) == 0 {
		goto aH
	}
aG:
	hU = *(*int32)(unsafe.Add(a, _consts[5]))
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(f)>>9)))) = uint8(hV)
aH:
	hW = *(*int32)(unsafe.Add(a, _consts[25]))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(hW+cO))))
	if cR == 7 {
		goto h
	}
	if cR == 246 {
		goto h
	}
	hX = 7
	hY = *(*int32)(unsafe.Add(a, _consts[92]))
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
	hF = *(*int32)(unsafe.Add(a, _consts[50]))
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
	ht = Fn1850(m, b+912, b+896)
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
	hC = Fn1850(m, b+944, b+928)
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
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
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
	hN = Fn1850(m, b+976, b+960)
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
	cB = Fn942(m, cy, aa, l4)
	a = m.M
	if cB == 0 {
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, _consts[50]))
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
	h6 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(h6+int32(uint32(f)>>4)))) = uint8(hX)
	goto h
aJ:
	if f&8191 != 0 {
		goto h
	}
	goto F
aI:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[93]))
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
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ia = Fn1850(m, b+880, b+864)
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
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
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
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fA
	a0 = Fn609(m, b+848)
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
	Fn584(m, b+992, b+832, b+816)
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
	ig = Fn1850(m, b+800, b+784)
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
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	if eH == jQ {
		goto g
	}
	eI = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eH) {
		goto bq
	}
	jR = *(*int32)(unsafe.Add(a, _consts[4]))
	eJ = int32(uint32(j) >> 5)
	eK = jR + eJ&134217472 + eJ&224
	hl = *(*int64)(unsafe.Add(a, uint32(eK)))
	hm = *(*int64)(unsafe.Add(a, uint32(eK)+16))
	if hl&(int64(1)<<(uint(base.I64_extend_i32_u(eI))%64))&(hm^-1) == 0 {
		goto br
	}
bq:
	jS = *(*int32)(unsafe.Add(a, _consts[5]))
	jT = 1
	*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(j)>>9)))) = uint8(jT)
br:
	jU = *(*int32)(unsafe.Add(a, _consts[25]))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(jU+eI))))
	if eL == 7 {
		goto g
	}
	if eL == 246 {
		goto g
	}
	jV = 7
	jW = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn501(m, b+1104, b+128)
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
	jN = Fn502(m, b+80, b+64, l4, 14)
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
	Fn1159(m, b+1104, b+288, b+272, b+256)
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
	jC = *(*int32)(unsafe.Add(a, _consts[50]))
	et = jC
	P = bu + -1
	goto J
bE:
	Fn1758(m, 42, 4656)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn1758(m, 42, 4736)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1758(m, 42, 4704)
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
	jv = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn1159(m, b+1104, b+592, b+576, b+560)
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
	iE = *(*int32)(unsafe.Add(a, _consts[50]))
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
	ip = Fn1850(m, b+624, b+608)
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
	da = *(*int32)(unsafe.Add(a, _consts[1]))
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
	iB = Fn1850(m, b+656, b+640)
	a = m.M
	if iB != 0 {
		s = a9
		goto l
	}
ca:
	dl = I + 1
	goto b7
N:
	is = Fn1747(m, R)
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
	dq = *(*int32)(unsafe.Add(a, _consts[50]))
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
	iM = Fn1850(m, b+704, b+688)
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
	dv = Fn942(m, ds, aj, l4)
	a = m.M
	if dv == 0 {
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn799(m, b+1088, b+544)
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
	Fn797(m, b+1104, b+496)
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
	Fn714(m, b+1104, n)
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
	Fn797(m, b+1104, b+528)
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
	Fn799(m, b+1088, b+240)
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
	Fn800(m, b+1104, b+208, b+192, b+176, b+160)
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
	Fn797(m, b+1008, b+416)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	i2 = Fn1850(m, b+320, b+304)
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
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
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
	je = Fn1850(m, b+352, b+336)
	a = m.M
	if je != 0 {
		v = bo
		goto n
	}
cN:
	d0 = N + 1
	goto cK
Y:
	i5 = Fn1747(m, S)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	jo = Fn1850(m, b+400, b+384)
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
	eb = Fn942(m, d8, as, l4)
	a = m.M
	if eb == 0 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn797(m, b+1104, b+224)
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
	Fn797(m, b+1104, b+144)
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
	Fn797(m, b+1088, b+96)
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
		jI = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j4 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(j)>>4)))) = uint8(jV)
	goto g
bt:
	if j&8191 != 0 {
		goto g
	}
	goto ab
bs:
	jY = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[93]))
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
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, a1, cm, cn, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, ah, gt int64
	var gu, gv, gw, co, cp, gx, gy, gz, cq, gA, cr, gB, gC, cs, gD, gE int64
	var gF, gG, gH, o, gI, gJ, gK, gL, ct, p, cu, gM, gN, gO, gP, cv int64
	var cw, gQ, gR, cx, gS, gT, gU, cy, gV, gW, gX, gY, cz, cA, gZ, g0 int64
	var cB, g1, g2, a2, g3, cC, cD, cE, g4, g5, cF, cG, g6, g7, cH, g8 int64
	var g9, cI, cJ, cK, ha, hb, cL, a3, hc, hd, cM, q, cN, he, hf, hg int64
	var hh, cO, cP, hi, hj, cQ, hk, hl int64
	var hm, b, hn, cR, ho, u, j, hp, hq, cS, hr, hs, ht, ai, a4, cT int32
	var v, aj, a5, cU, cV, cW, cX, a6, cY, F, a7, cZ, c0, c1, c2, ak int32
	var a8, G, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, hu, al, hv, hw int32
	var hx, hy, c, am, bb, db, w, bc, dc, dd, de, df, bd, dg, H, be int32
	var dh, di, dj, dk, an, bf, I, dl, dm, dn, bg, bh, do, dp, dq, dr int32
	var ds, bi, ao, dt, du, hz, dv, ap, bj, hA, dw, bk, dx, dy, J, dz int32
	var dA, r, dB, k, aq, hB, bl, K, dC, dD, dE, dF, ar, dG, hC, hD int32
	var dH, dI, L, bm, hE, dJ, hF, dK, dL, hG, dM, as, hH, bn, bo, at int32
	var dN, dO, hI, au, bp, av, hJ, dP, N, dQ, dR, hK, dS, dT, hL, dU int32
	var bq, hM, hN, dV, br, dW, dX, O, dY, hO, hP, bs, bt, bu, hQ, dZ int32
	var hR, x, hS, d0, d1, bv, d2, hT, hU, hV, aw, bw, hW, hX, d3, d4 int32
	var d5, d6, d7, ax, hY, bx, by, hZ, d8, d9, h0, ay, ea, h1, eb, ec int32
	var h2, P, h3, bz, ed, h4, ee, h5, d, bA, h6, h7, h8, bB, az, ef int32
	var eg, h9, eh, aA, bC, ia, ei, bD, ej, ek, Q, el, em, s, e, l int32
	var aB, ib, bE, R, en, eo, ep, eq, aC, er, ic, id, es, et, S, bF int32
	var ie, eu, ig, ev, ew, ih, ex, aD, ii, bG, bH, aE, ey, ez, ij, aF int32
	var bI, aG, ik, eA, T, eB, eC, il, eD, eE, im, eF, bJ, in, io, eG int32
	var bK, eH, eI, U, eJ, ip, iq, bL, bM, bN, ir, eK, is, y, it, eL int32
	var iu, iv, iw, aH, bO, ix, iy, eM, eN, eO, eP, eQ, aI, iz, bP, bQ int32
	var iA, eR, eS, iB, aJ, eT, iC, eU, eV, iD, eW, eX, bR, aK, iE, bS int32
	var eY, iF, eZ, iG, bT, e0, bU, iH, iI, iJ, iK, iL, iM, e1, e2, iN int32
	var aL, iO, aM, bV, e3, z, aN, bW, e4, e5, e6, e7, bX, e8, V, bY int32
	var e9, fa, fb, fc, aO, bZ, W, fd, fe, ff, b0, b1, fg, fh, fi, fj int32
	var fk, b2, aP, fl, fm, iP, fn, aQ, b3, iQ, fo, b4, fp, fq, X, fr int32
	var fs, t, ft, f, n, aR, iR, b5, Y, fu, fv, fw, fx, aS, fy, iS int32
	var iT, fz, fA, Z, b6, iU, fB, iV, fC, fD, iW, fE, aT, iX, b7, b8 int32
	var aU, fF, fG, iY, aV, b9, aW, iZ, fH, aa, fI, fJ, i0, fK, fL, i1 int32
	var fM, ca, i2, i3, fN, cb, fO, fP, ab, fQ, i4, i5, cc, cd, ce, i6 int32
	var fR, i7, A, i8, fS, fT, i9, ja, jb, aX, cf, jc, jd, fU, fV, fW int32
	var fX, fY, aY, je, cg, ch, jf, fZ, f0, jg, aZ, f1, jh, f2, f3, ji int32
	var f4, ci, ac, jj, cj, f5, jk, f6, jl int32
	var ck, jm, a0, f7, jn, f8, jo, f9, g, ga, h, jp, ad, B, gb, gc float64
	var cl, jq, ae, C, gd, ge, jr, gf, gg, gh, gi, i, js, af, D float64
	ag = 0
	hm = m.G0
	b = hm - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		a0 = ck
		E = a1
		goto u
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		a0 = ck
		E = a1
		goto u
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn795(m, b+784, b+672, b+656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto d
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+784))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a0 = jm
	E = gl
u:
	cR = base.I32_wrap_i64(E)
	if cR != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
v:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto w
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(f7)
	if ah != 7 {
		goto S
	}
	if u == 0 {
		goto w
	}
S:
	j = base.I32_wrap_i64(ah)
	if j != 33 {
		goto T
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn533(m, b+736, b+48, b+32)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if hq != 0 {
		goto x
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cS = base.I32_trunc_sat_f64_u(jn)
	if cS != 0 {
		goto x
	}
	if cS != 0 {
		goto U
	}
	f8 = float64(0)
V:
	f9 = f8
	cq = 2
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*float64)(unsafe.Add(a, uint32(l0))) = f9
e:
	m.G0 = b + 816
	return
d:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a0
	if cR&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
		goto v
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	Fn694(m, b+784, b+640)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto d
	}
	goto v
f:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	Fn797(m, b+800, b+208)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(cM) != 7 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aM = base.I32_wrap_i64(q)
	if aM == 5 {
		t = 0
		goto y
	}
	bV = base.I32_trunc_sat_f64_u(i)
	e3 = 2147483647
	if uint32(bV) < uint32(e3) {
		goto X
	}
	z = e3
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+bV)))
	if aM != 67 {
		goto Z
	}
	e4 = 1
	e5 = bW << (uint(e4) % 32)
	if e4 <= e5 {
		goto aa
	}
	X = 374761393
o:
	fr = (int32(uint32(X)>>15) ^ X) * -2048144777
	fs = (int32(uint32(fr)>>13) ^ fr) * -1028477379
	t = int32(uint32(fs)>>16) ^ fs
y:
	ft = base.I32_trunc_sat_f64_u(gi)
	if ft == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = f + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aR != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = gi
	iR = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = iR * 20
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fu = b5 + Y
	if aM != 5 {
		goto ac
	}
	if b5 < 1 {
		goto a
	}
	fv = base.I32_trunc_sat_f64_u(i)
	fw = 2147483647
	if uint32(fv) < uint32(fw) {
		goto ad
	}
	fx = fw
ae:
	aS = Y
af:
	fy = f + aS
	iS = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	if iS != fx {
		goto ag
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fy+18))))
	if iT&255 == 5 {
		A = aS
		goto g
	}
ag:
	fz = aS + 20
	if fz < fu {
		aS = fz
		goto af
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT+u)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	bU = Fn609(m, b+624)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto d
	}
	if bU == -1 {
		goto ah
	}
	if bU < e0 {
		goto ai
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
l:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if iM != 0 {
		goto aj
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto f
	}
aj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	ha = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	cL = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	gf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	e1 = Fn1863(m, b+512, b+496)
	a = m.M
	if e1 != 2 {
		aL = e1
		goto q
	}
	e2 = 0
	if base.B2i32(a3 != 2)&base.B2i32(a3 != 1) != 0 {
		aL = e2
		goto q
	}
	if a3 == 2 {
		goto ak
	}
	gg = gf
al:
	if base.F64_ne(gg, float64(0)) != 0 {
		aL = e2
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)+304))
	aL = base.B2i32(iN == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if aL != 0 {
		goto am
	}
	gh = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(l0))) = gh
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = e + u
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aB != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f7
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = ib * 20
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = bE + R
	if ai != 5 {
		goto ap
	}
	if bE < 1 {
		goto c
	}
	eo = base.I32_trunc_sat_f64_u(g)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto aq
	}
	eq = ep
ar:
	aC = R
as:
	er = e + aC
	ic = *(*int32)(unsafe.Add(a, uint32(er+4)))
	if ic != eq {
		goto at
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(er+18))))
	if id&255 == 5 {
		y = aC
		goto h
	}
at:
	es = aC + 20
	if es < en {
		aC = es
		goto as
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
m:
	el = (int32(uint32(Q)>>15) ^ Q) * -2048144777
	em = (int32(uint32(el)>>13) ^ el) * -1028477379
	s = int32(uint32(em)>>16) ^ em
	goto r
au:
	bB = a5 + v
	if a5 < 4 {
		aA = v
		bC = 374761393
		goto av
	}
	az = v
	ef = 374761393
aw:
	eg = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(aj+4+az)))
	eh = base.I32_rotl(h9*-1028477379+ef, int32(17)) * 668265263
	if az+8 <= bB {
		az = eg
		ef = eh
		goto aw
	}
	aA = eg
	bC = eh
av:
	if bB == aA {
		bD = bC
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aj+aA)+4))
	ei = -1
	bD = base.I32_rotl(ia&int32(int64(ei<<(uint((bB-aA)<<3)%32))^int64(ei))*-1028477379+bC, int32(17)) * 668265263
ax:
	ej = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	s = int32(uint32(ek)>>16) ^ ek
	goto r
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	al = Fn609(m, b+480)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto d
	}
	if al == -1 {
		goto f
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn797(m, b+800, b+464)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(ct) == 7 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	d = hx
b:
	gb = float64(0)
	bA = d + u
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(h6) <= uint32(al) {
		cl = gb
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(h7) <= uint32(al) {
		cl = gb
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gU = *(*int64)(unsafe.Add(a, uint32(d+h8+al<<3)))
	if gU != 0 {
		goto aA
	}
	gc = float64(0)
aB:
	cl = gc
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto e
aC:
	if j == 195 {
		goto p
	}
	goto f
w:
	Fn1758(m, 42, 41256)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 11 < uint32(j+-80) {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if gA&4294967167 == 67 {
		goto aE
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
aF:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	gD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	if base.I32_wrap_i64(cs) != 1 {
		goto f
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	Fn617(m, l0, b+80, b+64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto d
	}
	goto e
x:
	co = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn807(m, b+800, b+16, b, -2091850227)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f9 = jo
	cq = gz
	goto W
U:
	f8 = float64(1)
	goto V
aD:
	if 66 < j {
		goto aG
	}
	if j == 7 {
		goto aH
	}
	if j != 36 {
		goto f
	}
	goto p
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	Fn1071(m, b+800, b+224)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	goto aF
aH:
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(o)
	if ai == 5 {
		s = 0
		goto r
	}
	a4 = base.I32_trunc_sat_f64_u(g)
	cT = 2147483647
	if uint32(a4) < uint32(cT) {
		goto aI
	}
	v = cT
aJ:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+a4)))
	if ai != 67 {
		goto au
	}
	cU = 1
	cV = a5 << (uint(cU) % 32)
	if cU <= cV {
		goto aK
	}
	Q = 374761393
	goto m
aG:
	switch j + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto ay
	default:
		goto aC
	}
aI:
	v = a4
	goto aJ
aK:
	cW = cV + v
	cX = 0
	a6 = cX
	cY = cX
	F = v + 2
	a7 = 374761393
aL:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F+2))))
	c0 = int32(int64(cZ&255<<(uint(a6)%32)) | int64(cY))
	c1 = a6 + 8
	if c1 != 32 {
		ak = c1
		a8 = c0
		G = a7
		goto aM
	}
	c2 = 0
	ak = c2
	a8 = c2
	G = base.I32_rotl(c0*-1028477379+a7, int32(17)) * 668265263
aM:
	c3 = int32(uint32(cZ) >> 8)
	if c3 == 0 {
		a9 = ak
		ba = a8
		goto aN
	}
	c4 = int32(int64(c3<<(uint(ak)%32)) | int64(a8))
	c5 = ak + 8
	if c5 == 32 {
		goto aO
	}
	a9 = c5
	ba = c4
aN:
	if cW <= F {
		goto aP
	}
	c8 = a9
	c9 = ba
	da = G
aQ:
	a6 = c8
	cY = c9
	F = F + 2
	a7 = da
	goto aL
aP:
	if a9 == 0 {
		Q = G
		goto m
	}
	Q = base.I32_rotl(ba*-1028477379+G, int32(17)) * 668265263
	goto m
aO:
	c6 = base.I32_rotl(c4*-1028477379+G, int32(17)) * 668265263
	c7 = 0
	if F < cW {
		c8 = c7
		c9 = c7
		da = c6
		goto aQ
	}
	Q = c6
	goto m
az:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hy = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	am = base.I32_wrap_i64(p)
	if am == 5 {
		r = hy
		goto A
	}
	bb = base.I32_trunc_sat_f64_u(h)
	db = 2147483647
	if uint32(bb) < uint32(db) {
		goto aR
	}
	w = db
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if am != 67 {
		goto aT
	}
	dc = 1
	dd = bc << (uint(dc) % 32)
	if dc <= dd {
		goto aU
	}
	J = 374761393
s:
	dz = (int32(uint32(J)>>15) ^ J) * -2048144777
	dA = (int32(uint32(dz)>>13) ^ dz) * -1028477379
	r = int32(uint32(dA)>>16) ^ dA
A:
	dB = base.I32_trunc_sat_f64_u(ga)
	if dB == 0 {
		d = c
		goto b
	}
	k = c + dB
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ga
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = hB * 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = bl + K
	if am != 5 {
		goto aW
	}
	if bl < 1 {
		d = c
		goto b
	}
	dD = base.I32_trunc_sat_f64_u(h)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto aX
	}
	dF = dE
aY:
	ar = K
aZ:
	dG = c + ar
	hC = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	if hC != dF {
		goto a0
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dG+18))))
	if hD&255 == 5 {
		x = ar
		goto i
	}
a0:
	dH = ar + 20
	if dC <= dH {
		d = c
		goto b
	}
	ar = dH
	goto aZ
aR:
	w = bb
	goto aS
aT:
	bi = bc + w
	if bc < 4 {
		ap = w
		bj = 374761393
		goto a1
	}
	ao = w
	dt = 374761393
a2:
	du = ao + 4
	hz = *(*int32)(unsafe.Add(a, uint32(c+4+ao)))
	dv = base.I32_rotl(hz*-1028477379+dt, int32(17)) * 668265263
	if ao+8 <= bi {
		ao = du
		dt = dv
		goto a2
	}
	ap = du
	bj = dv
a1:
	if bi == ap {
		bk = bj
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+ap)+4))
	dw = -1
	bk = base.I32_rotl(hA&int32(int64(dw<<(uint((bi-ap)<<3)%32))^int64(dw))*-1028477379+bj, int32(17)) * 668265263
a3:
	dx = (int32(uint32(bk)>>15) ^ bk) * -2048144777
	dy = (int32(uint32(dx)>>13) ^ dx) * -1028477379
	r = int32(uint32(dy)>>16) ^ dy
	goto A
aU:
	de = dd + w
	df = 0
	bd = df
	dg = df
	H = w + 2
	be = 374761393
a4:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H+2))))
	di = int32(int64(dh&255<<(uint(bd)%32)) | int64(dg))
	dj = bd + 8
	if dj != 32 {
		an = dj
		bf = di
		I = be
		goto a5
	}
	dk = 0
	an = dk
	bf = dk
	I = base.I32_rotl(di*-1028477379+be, int32(17)) * 668265263
a5:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		bg = an
		bh = bf
		goto a6
	}
	dm = int32(int64(dl<<(uint(an)%32)) | int64(bf))
	dn = an + 8
	if dn == 32 {
		goto a7
	}
	bg = dn
	bh = dm
a6:
	if de <= H {
		goto a8
	}
	dq = bg
	dr = bh
	ds = I
a9:
	bd = dq
	dg = dr
	H = H + 2
	be = ds
	goto a4
a8:
	if bg == 0 {
		J = I
		goto s
	}
	J = base.I32_rotl(bh*-1028477379+I, int32(17)) * 668265263
	goto s
a7:
	do = base.I32_rotl(dm*-1028477379+I, int32(17)) * 668265263
	dp = 0
	if H < de {
		dq = dp
		dr = dp
		ds = do
		goto a9
	}
	J = do
	goto s
j:
	h3 = *(*int32)(unsafe.Add(a, _consts[50]))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bz != 0 {
		goto ba
	}
	ed = k + 12
bb:
	h4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz != 0 {
		goto bc
	}
	ee = 20
bd:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h4+(P+-1)*ee+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(h5)>>2) & 1)
	goto e
aV:
	if am != 5 {
		goto be
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d2 == 0 {
		d = c
		goto b
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[50]))
	hV = *(*int32)(unsafe.Add(a, uint32(c+hU+aq*24)+8))
	aw = hV + c + 17
	bw = hT
bf:
	hW = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if hW != base.I32_trunc_sat_f64_u(h) {
		goto bg
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hX&255 == 5 {
		goto bh
	}
bg:
	d3 = bw + 1
	if d2 == d3 {
		d = c
		goto b
	}
	aw = aw + 12
	bw = d3
	goto bf
i:
	if x == 0 {
		d = c
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-hS), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto B
	}
	d0 = base.I32_trunc_sat_f64_s(B)
	if d0 == 0 {
		d = c
		goto b
	}
	P = d0
	goto j
aW:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dI&8 != 0 {
		goto bi
	}
	if bl < 1 {
		d = c
		goto b
	}
	L = K
bj:
	bm = c + L
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hE != r {
		goto bk
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dJ == base.I32_trunc_sat_f64_u(h) {
		x = L
		goto i
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gN
	hF = Fn1850(m, b+368, b+352)
	a = m.M
	if hF != 0 {
		x = L
		goto i
	}
bk:
	dK = L + 20
	if dC <= dK {
		d = c
		goto b
	}
	L = dK
	goto bj
aX:
	dF = dD
	goto aY
bi:
	if dI&32 == 0 {
		goto bl
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	dL = b + 800
	hG = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	jp = *(*float64)(unsafe.Add(a, uint32(b+416)))
	as = dM + base.I32_trunc_sat_f64_u(jp)
	hH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bn = dM + hH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	at = bo & 31
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = int32(1) << (uint(bo) % 32)
	if dO < 16 {
		au = hG
		goto C
	}
	if 15 < uint32(at) {
		goto bm
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bn:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto D
	}
	au = base.I32_trunc_sat_f64_s(ad)
C:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if au == 0 {
		goto bo
	}
	base.MemoryFill(m, bp, int32(0), au)
bo:
	if dN < 1 {
		goto bp
	}
	av = 0
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn+av*20)))
	dP = hJ
br:
	N = dP & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if dO < 32769 {
		goto bs
	}
	dQ = 2
	dR = bp + int32(uint32(N)>>(uint(dQ)%32))*20 + N<<(uint(dQ)%32)&12
	hK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hK != 0 {
		goto E
	}
	dS = av + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	bq = dS
bt:
	if bq != dN {
		av = bq
		goto bq
	}
bp:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(dL))) = cv
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = cv
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	hN = hM & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(hN)
bl:
	dV = c + K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+19)))
	dW = int32(int64(dV) + int64(int32(20)<<(uint(br)%32)))
	dX = r
bu:
	O = dX & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto bv
	}
	dY = 2
	hO = *(*int32)(unsafe.Add(a, uint32(dW+int32(uint32(O)>>(uint(dY)%32))*20+O<<(uint(dY)%32)&12)))
	bs = hO
bw:
	if bs == 0 {
		d = c
		goto b
	}
	bt = K + -20 + bs*20
	bu = c + bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hQ != r {
		goto bx
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dZ == base.I32_trunc_sat_f64_u(h) {
		x = bt
		goto i
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	hR = Fn1850(m, b+400, b+384)
	a = m.M
	if hR != 0 {
		x = bt
		goto i
	}
bx:
	dX = O + 1
	goto bu
D:
	hI = Fn1747(m, ad)
	a = m.M
	au = hI
	goto C
bm:
	ad = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bn
by:
	dU = av + 1
	*(*uint16)(unsafe.Add(a, uint32(dT))) = uint16(dU)
	bq = dU
	goto bt
E:
	dP = N + 1
	goto br
bs:
	dT = bp + N>>3*20 + N<<1&14
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hL == 0 {
		goto by
	}
	goto E
bv:
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(dW+O>>3*20+O<<1&14))))
	bs = hP
	goto bw
B:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bz
	}
	d1 = 2147483647
bA:
	if base.F64_ne(B, B) != 0 {
		goto bB
	}
	bv = d1
bC:
	if bv == 0 {
		d = c
		goto b
	}
	P = bv
	goto j
bz:
	d1 = -2147483648
	goto bA
bB:
	bv = 0
	goto bC
bh:
	P = bw + 1
	goto j
be:
	if aq == 1 {
		d = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
	d5 = aq * 24
	d6 = d4 + d5
	d7 = c + d6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if 11 < uint32(ax) {
		goto bD
	}
	if ax == 0 {
		d = c
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	bx = c + hY + 8
	by = 0
bE:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hZ == r {
		goto bF
	}
	d8 = by + 1
	if ax == d8 {
		d = c
		goto b
	}
	bx = bx + 12
	by = d8
	goto bE
F:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ea+d5)+8))
	eb = c + h1 + ay*12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec == base.I32_trunc_sat_f64_u(h) {
		P = ay
		goto j
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(eb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	h2 = Fn1850(m, b+448, b+432)
	a = m.M
	if h2 == 0 {
		d = c
		goto b
	}
	P = ay
	goto j
bF:
	ay = by + 1
	ea = d4
	goto F
bD:
	d9 = Fn942(m, d6, ax, r)
	a = m.M
	if d9 == 0 {
		d = c
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[50]))
	ay = d9
	ea = h0
	goto F
ba:
	ed = c + h3 + bz*24 + 8
	goto bb
bc:
	ee = 12
	goto bd
aA:
	gc = float64(1)
	goto aB
n:
	iE = *(*int32)(unsafe.Add(a, _consts[50]))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bS != 0 {
		goto bG
	}
	eY = l + 12
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bS != 0 {
		goto bI
	}
	eZ = 20
bJ:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e+iF+(aK+-1)*eZ+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(iG)>>2) & 1)
	goto e
bK:
	aK = bO + 1
	goto n
G:
	if bR != 0 {
		aK = bR
		goto n
	}
	goto c
H:
	if base.F64_lt(C, float64(0)) != 0 {
		goto bL
	}
	eW = 2147483647
bM:
	if base.F64_ne(C, C) != 0 {
		goto bN
	}
	eX = eW
bO:
	bR = eX
	goto G
ao:
	if ai != 5 {
		goto bP
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eL == 0 {
		goto c
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[50]))
	iw = *(*int32)(unsafe.Add(a, uint32(e+iv+aB*24)+8))
	aH = iw + e + 17
	bO = iu
bQ:
	ix = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if ix != base.I32_trunc_sat_f64_u(g) {
		goto bR
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iy&255 == 5 {
		goto bK
	}
bR:
	eM = bO + 1
	if eL != eM {
		aH = aH + 12
		bO = eM
		goto bQ
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-it), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bR = base.I32_trunc_sat_f64_s(C)
	goto G
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&8 != 0 {
		goto bS
	}
	if bE < 1 {
		goto c
	}
	S = R
bT:
	bF = e + S
	ie = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ie != s {
		goto bU
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if eu == base.I32_trunc_sat_f64_u(g) {
		y = S
		goto h
	}
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	gV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ig = Fn1850(m, b+256, b+240)
	a = m.M
	if ig != 0 {
		y = S
		goto h
	}
bU:
	ev = S + 20
	if ev < en {
		S = ev
		goto bT
	}
	goto c
aq:
	eq = eo
	goto ar
bS:
	if et&32 == 0 {
		goto bV
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	ew = b + 800
	ih = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	jq = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aD = ex + base.I32_trunc_sat_f64_u(jq)
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bG = ex + ii
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aE = bH & 31
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	ez = int32(1) << (uint(bH) % 32)
	if ez < 16 {
		aF = ih
		goto I
	}
	if 15 < uint32(aE) {
		goto bW
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bX:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aF = base.I32_trunc_sat_f64_s(ae)
I:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aF == 0 {
		goto bY
	}
	base.MemoryFill(m, bI, int32(0), aF)
bY:
	if ey < 1 {
		goto bZ
	}
	aG = 0
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(bG+aG*20)))
	eA = ik
b1:
	T = eA & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if ez < 32769 {
		goto b2
	}
	eB = 2
	eC = bI + int32(uint32(T)>>(uint(eB)%32))*20 + T<<(uint(eB)%32)&12
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	if il != 0 {
		goto K
	}
	eD = aG + 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	bJ = eD
b3:
	if bJ != ey {
		aG = bJ
		goto b0
	}
bZ:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = cz
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = cz
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	io = in & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(io)
bV:
	eG = e + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+19)))
	eH = int32(int64(eG) + int64(int32(20)<<(uint(bK)%32)))
	eI = s
b4:
	U = eI & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto b5
	}
	eJ = 2
	ip = *(*int32)(unsafe.Add(a, uint32(eH+int32(uint32(U)>>(uint(eJ)%32))*20+U<<(uint(eJ)%32)&12)))
	bL = ip
b6:
	if bL == 0 {
		goto c
	}
	bM = R + -20 + bL*20
	bN = e + bM
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ir != s {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eK == base.I32_trunc_sat_f64_u(g) {
		y = bM
		goto h
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	is = Fn1850(m, b+288, b+272)
	a = m.M
	if is != 0 {
		y = bM
		goto h
	}
b7:
	eI = U + 1
	goto b4
J:
	ij = Fn1747(m, ae)
	a = m.M
	aF = ij
	goto I
bW:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bX
b8:
	eF = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eF)
	bJ = eF
	goto b3
K:
	eA = T + 1
	goto b1
b2:
	eE = bI + T>>3*20 + T<<1&14
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if im == 0 {
		goto b8
	}
	goto K
b5:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(eH+U>>3*20+U<<1&14))))
	bL = iq
	goto b6
bP:
	if aB == 1 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[50]))
	eO = aB * 24
	eP = eN + eO
	eQ = e + eP
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if 11 < uint32(aI) {
		goto b9
	}
	if aI == 0 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bP = e + iz + 8
	bQ = 0
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iA == s {
		goto cb
	}
	eR = bQ + 1
	if aI != eR {
		bP = bP + 12
		bQ = eR
		goto ca
	}
	goto c
L:
	iC = *(*int32)(unsafe.Add(a, uint32(e+eT+eO)+8))
	eU = e + iC + aJ*12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == base.I32_trunc_sat_f64_u(g) {
		aK = aJ
		goto n
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(eU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	iD = Fn1850(m, b+336, b+320)
	a = m.M
	if iD == 0 {
		goto c
	}
	aK = aJ
	goto n
cb:
	aJ = bQ + 1
	eT = eN
	goto L
b9:
	eS = Fn942(m, eP, aI, s)
	a = m.M
	if eS == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, _consts[50]))
	aJ = eS
	eT = iB
	goto L
bL:
	eW = -2147483648
	goto bM
bN:
	eX = 0
	goto bO
bG:
	eY = e + iE + bS*24 + 8
	goto bH
bI:
	eZ = 12
	goto bJ
ah:
	if base.I32_wrap_i64(a2) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = gd
	iK = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(gd))))
	if iK != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g9
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	iL = Fn1850(m, b+544, b+528)
	a = m.M
	if iL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(e0)
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(u)
	ge = base.F64_convert_i32_s(bU)
	if j != 195 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn584(m, b+688, b+576, b+560)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	goto l
cc:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn584(m, b+688, b+608, b+592)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto l
t:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	goto l
ak:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto al
am:
	gh = float64(0)
	goto an
k:
	jj = *(*int32)(unsafe.Add(a, _consts[50]))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if cj != 0 {
		goto cd
	}
	f5 = n + 12
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cj != 0 {
		goto cf
	}
	f6 = 20
cg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+jk+(ac+-1)*f6+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jl)>>2) & 1)
	goto e
X:
	z = bV
	goto Y
Z:
	b2 = bW + z
	if bW < 4 {
		aQ = z
		b3 = 374761393
		goto ch
	}
	aP = z
	fl = 374761393
ci:
	fm = aP + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aN+4+aP)))
	fn = base.I32_rotl(iP*-1028477379+fl, int32(17)) * 668265263
	if aP+8 <= b2 {
		aP = fm
		fl = fn
		goto ci
	}
	aQ = fm
	b3 = fn
ch:
	if b2 == aQ {
		b4 = b3
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+aQ)+4))
	fo = -1
	b4 = base.I32_rotl(iQ&int32(int64(fo<<(uint((b2-aQ)<<3)%32))^int64(fo))*-1028477379+b3, int32(17)) * 668265263
cj:
	fp = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fq = (int32(uint32(fp)>>13) ^ fp) * -1028477379
	t = int32(uint32(fq)>>16) ^ fq
	goto y
aa:
	e6 = e5 + z
	e7 = 0
	bX = e7
	e8 = e7
	V = z + 2
	bY = 374761393
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+V+2))))
	fa = int32(int64(e9&255<<(uint(bX)%32)) | int64(e8))
	fb = bX + 8
	if fb != 32 {
		aO = fb
		bZ = fa
		W = bY
		goto cl
	}
	fc = 0
	aO = fc
	bZ = fc
	W = base.I32_rotl(fa*-1028477379+bY, int32(17)) * 668265263
cl:
	fd = int32(uint32(e9) >> 8)
	if fd == 0 {
		b0 = aO
		b1 = bZ
		goto cm
	}
	fe = int32(int64(fd<<(uint(aO)%32)) | int64(bZ))
	ff = aO + 8
	if ff == 32 {
		goto cn
	}
	b0 = ff
	b1 = fe
cm:
	if e6 <= V {
		goto co
	}
	fi = b0
	fj = b1
	fk = W
cp:
	bX = fi
	e8 = fj
	V = V + 2
	bY = fk
	goto ck
co:
	if b0 == 0 {
		X = W
		goto o
	}
	X = base.I32_rotl(b1*-1028477379+W, int32(17)) * 668265263
	goto o
cn:
	fg = base.I32_rotl(fe*-1028477379+W, int32(17)) * 668265263
	fh = 0
	if V < e6 {
		fi = fh
		fj = fh
		fk = fg
		goto cp
	}
	X = fg
	goto o
M:
	if base.F64_lt(D, float64(0)) != 0 {
		goto cq
	}
	f4 = 2147483647
cr:
	if base.F64_ne(D, D) != 0 {
		goto cs
	}
	ci = f4
ct:
	if ci != 0 {
		ac = ci
		goto k
	}
	goto a
ab:
	if aM != 5 {
		goto cu
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fT == 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[50]))
	jb = *(*int32)(unsafe.Add(a, uint32(f+ja+aR*24)+8))
	aX = jb + f + 17
	cf = i9
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jd&255 == 5 {
		goto cx
	}
cw:
	fU = cf + 1
	if fT != fU {
		aX = aX + 12
		cf = fU
		goto cv
	}
	goto a
g:
	if A == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-i8), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto M
	}
	fS = base.I32_trunc_sat_f64_s(D)
	if fS != 0 {
		ac = fS
		goto k
	}
	goto a
ac:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fA&8 != 0 {
		goto cy
	}
	if b5 < 1 {
		goto a
	}
	Z = Y
cz:
	b6 = f + Z
	iU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iU != t {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fB == base.I32_trunc_sat_f64_u(i) {
		A = Z
		goto g
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fB)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	he = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	iV = Fn1850(m, b+112, b+96)
	a = m.M
	if iV != 0 {
		A = Z
		goto g
	}
cA:
	fC = Z + 20
	if fC < fu {
		Z = fC
		goto cz
	}
	goto a
ad:
	fx = fv
	goto ae
cy:
	if fA&32 == 0 {
		goto cB
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	fD = b + 800
	iW = 0
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	js = *(*float64)(unsafe.Add(a, uint32(b+160)))
	aT = fE + base.I32_trunc_sat_f64_u(js)
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	b7 = fE + iX
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aU = b8 & 31
	fF = *(*int32)(unsafe.Add(a, uint32(aT)))
	fG = int32(1) << (uint(b8) % 32)
	if fG < 16 {
		aV = iW
		goto N
	}
	if 15 < uint32(aU) {
		goto cC
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aU) % 32))
cD:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aV = base.I32_trunc_sat_f64_s(af)
N:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aV == 0 {
		goto cE
	}
	base.MemoryFill(m, b9, int32(0), aV)
cE:
	if fF < 1 {
		goto cF
	}
	aW = 0
cG:
	iZ = *(*int32)(unsafe.Add(a, uint32(b7+aW*20)))
	fH = iZ
cH:
	aa = fH & int32(int64(int32(2)<<(uint(aU)%32))+int64(int32(-1)))
	if fG < 32769 {
		goto cI
	}
	fI = 2
	fJ = b9 + int32(uint32(aa)>>(uint(fI)%32))*20 + aa<<(uint(fI)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if i0 != 0 {
		goto P
	}
	fK = aW + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	ca = fK
cJ:
	if ca != fF {
		aW = ca
		goto cG
	}
cF:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(fD))) = cO
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = cO
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(i3)
cB:
	fN = f + Y
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+19)))
	fO = int32(int64(fN) + int64(int32(20)<<(uint(cb)%32)))
	fP = t
cK:
	ab = fP & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cL
	}
	fQ = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fO+int32(uint32(ab)>>(uint(fQ)%32))*20+ab<<(uint(fQ)%32)&12)))
	cc = i4
cM:
	if cc == 0 {
		goto a
	}
	cd = Y + -20 + cc*20
	ce = f + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i6 != t {
		goto cN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR == base.I32_trunc_sat_f64_u(i) {
		A = cd
		goto g
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	i7 = Fn1850(m, b+144, b+128)
	a = m.M
	if i7 != 0 {
		A = cd
		goto g
	}
cN:
	fP = ab + 1
	goto cK
O:
	iY = Fn1747(m, af)
	a = m.M
	aV = iY
	goto N
cC:
	af = base.F64_convert_i32_s(int32(10) << (uint(aU) % 32))
	goto cD
cO:
	fM = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(fM)
	ca = fM
	goto cJ
P:
	fH = aa + 1
	goto cH
cI:
	fL = b9 + aa>>3*20 + aa<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if i1 == 0 {
		goto cO
	}
	goto P
cL:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ab>>3*20+ab<<1&14))))
	cc = i5
	goto cM
cx:
	ac = cf + 1
	goto k
cu:
	if aR == 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[50]))
	fW = aR * 24
	fX = fV + fW
	fY = f + fX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fY)+6)))
	if 11 < uint32(aY) {
		goto cP
	}
	if aY == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	cg = f + je + 8
	ch = 0
cQ:
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jf == t {
		goto cR
	}
	fZ = ch + 1
	if aY != fZ {
		cg = cg + 12
		ch = fZ
		goto cQ
	}
	goto a
Q:
	jh = *(*int32)(unsafe.Add(a, uint32(f+f1+fW)+8))
	f2 = f + jh + aZ*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(i) {
		ac = aZ
		goto k
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	ji = Fn1850(m, b+192, b+176)
	a = m.M
	if ji != 0 {
		ac = aZ
		goto k
	}
	goto a
cR:
	aZ = ch + 1
	f1 = fV
	goto Q
cP:
	f0 = Fn942(m, fX, aY, t)
	a = m.M
	if f0 == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, _consts[50]))
	aZ = f0
	f1 = jg
	goto Q
cq:
	f4 = -2147483648
	goto cr
cs:
	ci = 0
	goto ct
cd:
	f5 = f + jj + cj*24 + 8
	goto ce
cf:
	f6 = 12
	goto cg
}
